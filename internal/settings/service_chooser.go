package settings

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/backend/wakanda"
	"wakanda-pig/internal/widget"
)

type serviceTile struct {
	key, label, name, detail, aliases string
	pick                              func()
}

type serviceGrid struct {
	field  ui.Element
	rows   [][]ui.Element
	target serviceTile
}

func (p *modelPage) chooser(d *providerEditor) {
	search := ui.NewSignal("")
	var grid serviceGrid
	ui.Row().Style(s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.Text("添加 AI 服务").Style(widget.FontSize(16), s.FontWeight(s.Semibold))
		ui.Spacer()
		ui.Button("取消").Key("provider-cancel").Style(widget.CompactButtonStyle, s.Height(34), widget.FontSize(13), s.TextColor(widget.Muted)).OnClick(func() { p.edit.Set(nil) })
	})
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Padding(0, 11), s.Height(44), s.Radius(10), s.NoShrink(true),
		s.Background(s.Palette.Surface), s.BorderWidth(2), s.BorderColor(s.Transparent), s.TextColor(widget.Muted),
		s.FocusWithin(s.BorderColor(widget.Ink.Alpha(.22)), s.Background(s.Palette.Background))).Children(func() {
		widget.Icon("search", 14)
		grid.field = ui.TextInput(search).Placeholder("筛选服务").OnSubmit(func() { grid.target.pick() }).Label("搜索服务商").Key("provider-search").AutoFocus().FocusRing(false).
			Style(s.Grow(1), s.MinWidth(0), s.Padding(0), s.BorderWidth(0), s.TextColor(widget.Ink), s.Background(s.Transparent), widget.FontSize(14)).
			OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyDown && k.Mods == 0 && len(grid.rows) > 0 {
					grid.rows[0][0].Focus()
					return true
				}
				return false
			})
	})
	var subscriptions []serviceTile
	for _, v := range wakanda.Subscriptions() {
		detail := v.Detail
		if p.state.Peek().SignedIn(v.ID) {
			detail = strings.TrimPrefix(detail+" · 已有 1 个", " · ")
		}
		subscriptions = append(subscriptions, serviceTile{"subscription-" + v.ID, "登录 " + v.Name, v.Name, detail, v.ID + " " + v.Detail, func() { p.account.Set(&v) }})
	}
	keys := d.apiKeyTiles()
	classifiers := []serviceTile{{"classifier-jev", "配置 Jev 结构化分类器", "Jev 结构化分类器", "api.typesafe.ai/v1/systemone", "classifier https://api.typesafe.ai/v1/systemone", func() { p.jev.Set(true) }}}
	list := ui.ScrollView().Key("provider-options").Style(s.Grow(1), s.MinHeight(0))
	ui.Watch(search.Get, func(_, _ string) { list.ScrollTo(0, 0) })
	list.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(2, 9, 2, 2), s.Gap(16)).Children(func() {
			ui.Dynamic(func() {
				query := strings.ToLower(strings.TrimSpace(search.Get()))
				login, api, jev := matchingTiles(subscriptions, query), matchingTiles(keys, query), matchingTiles(classifiers, query)
				grid.rows = nil
				// Enter prefers an API key over leaving the form to sign in.
				grid.target = serviceTile{pick: keys[0].pick}
				if query != "" {
					for _, group := range [][]serviceTile{api, jev, login} {
						if len(group) > 0 {
							grid.target = group[0]
							break
						}
					}
				}
				grid.group("用订阅登录", login)
				grid.group("用 API Key 连接", api)
				grid.group("分类器", jev)
				if len(grid.rows) == 0 {
					ui.Column().Style(modelCard, s.Align(s.Center), s.Padding(28, 12)).Children(func() {
						ui.Text("没有匹配的服务。").Style(modelCaption)
						ui.Button("使用自定义端点").Key("provider-custom").Style(modelButton, s.Background(s.Palette.SurfaceHover)).OnClick(keys[0].pick)
					})
				}
			})
		})
	})
}

func (d *providerEditor) apiKeyTiles() []serviceTile {
	choose := func(name, endpoint, api string) {
		d.name.Set(name)
		d.endpoint.Set(endpoint)
		d.api.Set(api)
		d.key.Set("")
		d.query.Set("")
		d.chosen.Set(nil)
		d.found.Set(nil)
		d.problem.Set("")
		d.info.Set("")
		d.choosing.Set(false)
	}
	custom := func() { choose("", "", wakanda.Completions) }
	keys := []serviceTile{{"provider-custom", "自定义服务", "自定义端点", "任意 OpenAI 或 Anthropic 兼容地址", "custom endpoint", custom}}
	for _, v := range servicePresets {
		url := "https://" + v.endpoint
		keys = append(keys, serviceTile{"preset-" + v.id, "选择 " + v.name, v.name, v.endpoint, v.id + " " + v.aliases + " " + url, func() { choose(v.name, url, v.api) }})
	}
	return keys
}

func matchingTiles(options []serviceTile, query string) []serviceTile {
	if query == "" {
		return options
	}
	var matches []serviceTile
	for _, option := range options {
		if strings.Contains(strings.ToLower(option.name+" "+option.aliases), query) {
			matches = append(matches, option)
		}
	}
	return matches
}

var tileWidth = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(10))

func (g *serviceGrid) group(title string, options []serviceTile) {
	if len(options) == 0 {
		return
	}
	const columns = 4
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(title).Style(modelCaption, s.FontWeight(s.Semibold), s.Margin(0, 0, 2, 0))
		for row := range slices.Chunk(options, columns) {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Stretch)).Children(func() {
				r := len(g.rows)
				var buttons []ui.Element
				for col, option := range row {
					button := option.button(option.key == g.target.key)
					button.OnKey(func(k ui.KeyEvent) bool { return g.move(k, r, col) })
					buttons = append(buttons, button)
				}
				g.rows = append(g.rows, buttons)
				for j := len(row); j < columns; j++ {
					ui.Box().Style(tileWidth)
				}
			})
		}
	})
}

func (v serviceTile) button(active bool) ui.Element {
	style := s.Of(widget.Plain, tileWidth, s.Justify(s.Start), s.Gap(10), s.Radius(12), s.TextColor(widget.Ink.Alpha(.85)),
		s.MinHeight(50), s.Height(s.Auto), s.Background(modelSurface), s.FocusVisible(s.Background(s.Palette.SurfaceHover)))
	if active {
		style = s.Of(style, s.Background(s.Palette.SurfaceHover))
	}
	return ui.Button("").Key(v.key).Label(v.label).Style(style).Tooltip(v.name + "\n" + v.detail).OnClick(v.pick).Children(func() {
		if v.key == "provider-custom" {
			ui.Box().Style(monogramStyle).Children(func() { widget.Icon("plus", 14) })
		} else {
			monogram(v.name)
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(v.name).Style(widget.FontSize(13), s.FontWeight(s.Semibold), s.LineHeight(1.2), s.SingleLine(true))
			if v.detail != "" {
				ui.Text(v.detail).Style(widget.FontSize(11.5), s.TextColor(widget.Muted), s.LineHeight(1.2), s.MaxLines(4))
			}
		})
	})
}

func (g *serviceGrid) move(k ui.KeyEvent, row, col int) bool {
	if k.Mods != 0 {
		return false
	}
	switch k.Key {
	case ui.KeyLeft:
		col--
		if col < 0 && row > 0 {
			row--
			col = len(g.rows[row]) - 1
		}
	case ui.KeyRight:
		col++
		if col == len(g.rows[row]) {
			row++
			col = 0
		}
	case ui.KeyUp:
		row--
	case ui.KeyDown:
		row++
	default:
		return false
	}
	if row < 0 {
		g.field.Focus()
	} else if row < len(g.rows) && col >= 0 {
		target := g.rows[row][min(col, len(g.rows[row])-1)]
		target.Focus()
		target.ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
	return true
}
