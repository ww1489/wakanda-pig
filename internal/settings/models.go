package settings

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/backend/wakanda"
	"wakanda-pig/internal/widget"
)

type modelPage struct {
	window          func() *mygo.Window
	store           *wakanda.ModelStore
	state           *ui.Signal[*wakanda.ModelSettings]
	catalog         *ui.Signal[*modelCatalog]
	loading, busy   *ui.Signal[bool]
	status, problem *ui.Signal[string]
	edit            *ui.Signal[*providerEditor]
	account         *ui.Signal[*wakanda.Subscription]
	jev             *ui.Signal[bool]
	remove          *ui.Signal[*wakanda.Provider]
	importing       *ui.Signal[bool]
}

type modelCatalog struct {
	providers []wakanda.Provider
	count     int
}

func newModelPage(window func() *mygo.Window) *modelPage {
	return &modelPage{
		window: window, state: ui.NewSignal(&wakanda.ModelSettings{}), catalog: ui.NewSignal[*modelCatalog](nil),
		busy: ui.NewSignal(false), loading: ui.NewSignal(false), status: ui.NewSignal(""), problem: ui.NewSignal(""),
		edit: ui.NewSignal[*providerEditor](nil), remove: ui.NewSignal[*wakanda.Provider](nil), importing: ui.NewSignal(false),
		account: ui.NewSignal[*wakanda.Subscription](nil), jev: ui.NewSignal(false),
	}
}

// LoadModels reads just the saved choices. The SDK catalog is loaded on first use.
func (st *Settings) LoadModels() {
	dir, err := preferencesDir()
	if err != nil {
		st.models.problem.Set("找不到模型配置目录")
		return
	}
	store, err := wakanda.OpenModels(dir)
	if err != nil {
		st.models.problem.Set(err.Error())
		return
	}
	st.models.store = store
	st.models.problem.Set("")
	state := store.Snapshot()
	st.models.state.Set(&state)
}

func (st *Settings) ModelSettings() *wakanda.ModelSettings { return st.models.state.Get() }

var (
	modelButton  = s.Of(widget.CompactButtonStyle, s.Gap(6), s.Padding(0, 12), s.Radius(9), widget.FontSize(13), s.Background(s.Palette.Surface))
	modelPrimary = s.Of(modelButton, s.Background(widget.Ink), s.TextColor(s.Palette.Background), s.Hover(s.Background(widget.Ink.Alpha(.84))), s.Pressed(s.Background(widget.Ink.Alpha(.72))))
	modelSurface = widget.Ink.Alpha(.035)
	modelCard    = s.Of(s.Width(s.Fill), s.Background(modelSurface), s.Radius(12), s.Padding(12, 14), s.Gap(10))
	modelCaption = s.Of(widget.FontSize(12), s.TextColor(widget.Muted))
)

func action(label, icon, key string, style s.Attr, fn func()) ui.Element {
	return ui.Button("").Label(label).Key(key).Style(style).OnClick(fn).Children(func() {
		widget.Icon(icon, 14)
		ui.Text(label).Style(s.SingleLine(true))
	})
}

var monogramStyle = s.Of(s.Width(28), s.Height(28), s.NoShrink(true), s.Radius(14), s.Background(s.Palette.Background),
	s.BorderColor(widget.Ink.Alpha(.06)), s.BorderWidth(1), s.TextColor(widget.Muted), s.Align(s.Center), s.Justify(s.Center))

func monogram(name string) {
	letter := "?"
	for _, ch := range name {
		letter = strings.ToUpper(string(ch))
		break
	}
	ui.Box().Style(monogramStyle).Children(func() {
		ui.Text(letter).Style(widget.FontSize(12), s.FontWeight(s.Medium))
	})
}

func (p *modelPage) view() {
	ui.ScrollView().Key("models-scroll").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(6, 32, 32, 32)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(720), s.Gap(20)).Children(func() {
				ui.Row().Style(s.MinHeight(38), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text("模型配置").Label("设置页面标题").Style(widget.FontSize(26), s.FontWeight(s.Bold))
					if p.store != nil {
						ui.Spacer()
						action("从其他工具导入", "download", "models-import", modelButton, func() { p.importing.Set(true) }).Disabled(p.busy)
						action("添加服务", "plus", "provider-add", modelPrimary, p.add).Disabled(p.busy)
					}
				})
				if p.store == nil {
					ui.Text(p.problem).Key("models-error").Style(widget.FontSize(13), s.TextColor(s.Palette.Danger), s.MaxLines(3))
					ui.Text("检查配置目录后，重新进入模型页面。现有配置不会被覆盖。").Style(modelCaption)
					return
				}
				ui.Column().Style(s.Gap(7)).Children(func() {
					ui.Dynamic(func() {
						providers := p.state.Get().Providers
						if len(providers) == 0 {
							ui.Column().Key("providers-empty").Style(modelCard, s.Padding(24), s.Align(s.Center), s.Gap(8)).Children(func() {
								widget.Icon("cloud-plus", 22)
								ui.Text("还没有添加 AI 服务").Style(widget.FontSize(14), s.FontWeight(s.Medium))
								ui.Text("选择服务商或自定义 API 地址，添加要使用的模型。").Style(modelCaption)
							})
						}
						for i, v := range providers {
							p.serviceRow(v, i, len(providers))
						}
					})
				})
				ui.Row().Style(modelCard, s.Align(s.Center), s.Padding(8, 12)).Children(func() {
					ui.Text(p.catalogStatus).Key("catalog-status").Style(modelCaption, s.Grow(1), s.MinWidth(0), s.MaxLines(2))
					action("更新模型目录", "refresh", "catalog-refresh", widget.CompactButtonStyle, func() { p.loadCatalog(true) }).Style(widget.FontSize(12), s.Gap(5)).Disabled(func() bool { return p.loading.Get() || p.busy.Get() })
				})
				ui.Dynamic(func() { p.imageChoices(p.state.Get()) })
				ui.Show(func() bool { return p.problem.Get() != "" }, func() {
					ui.Text(p.problem).Key("models-error").Style(widget.FontSize(13), s.TextColor(s.Palette.Danger), s.MaxLines(3))
				})
				ui.Show(func() bool { return p.status.Get() != "" }, func() { ui.Text(p.status).Key("models-status").Style(modelCaption) })
			})
		})
	})
	ui.DialogFor(p.edit, p.editor)
	ui.DialogFor(p.account, p.accountDialog)
	ui.Dialog(p.jev, p.jevDialog)
	ui.DialogFor(p.remove, p.confirmDelete)
	ui.Dialog(p.importing, p.importDialog)
}

func (p *modelPage) add() {
	p.edit.Set(newEditor(wakanda.Provider{Enabled: true, API: wakanda.Completions}, true))
}

func (p *modelPage) serviceRow(v wakanda.Provider, index, total int) {
	u, _ := url.Parse(v.BaseURL)
	detail := u.Host
	edit := func() { p.edit.Set(newEditor(v, false)) }
	if v.Subscription {
		detail = "已登录"
		edit = func() { p.account.Set(&wakanda.Subscription{ID: v.ID, Name: v.Name}) }
	}
	ui.Row().Group().Key("provider-"+v.ID).Style(modelCard, s.Align(s.Center), s.Padding(3, 10, 3, 4), s.Gap(3), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
		ui.Button("").Label("编辑服务 "+v.Name).Key("provider-edit-"+v.ID).Style(widget.Plain, s.Grow(1), s.MinWidth(0), s.Height(48), s.Padding(4, 7), s.Gap(10), s.Justify(s.Start)).OnClick(edit).Disabled(p.busy).Children(func() {
			monogram(v.Name)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(v.Name).Style(widget.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(widget.Ink.Alpha(.85)), s.SingleLine(true))
				ui.Text(fmt.Sprintf("%s · %d 个模型", detail, len(v.Models))).Style(modelCaption, s.TextColor(widget.Ink.Alpha(.47)), s.SingleLine(true))
			})
		})
		on := ui.NewSignal(v.Enabled)
		ui.SwitchBase(on).Label("启用服务 "+v.Name).Key("provider-toggle-"+v.ID).Disabled(p.busy).Style(
			s.Width(32), s.Height(19), s.Padding(2.5), s.NoShrink(true), s.Radius(10), s.Background(widget.Muted.Alpha(.38)),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Checked(s.Background(widget.Ink), s.Justify(s.End)),
		).OnChange(func() {
			enabled := on.Peek()
			on.Set(v.Enabled)
			p.change(func() error { return p.store.Enable(v.ID, enabled) })
		}).Children(func() { ui.Box().Style(s.Width(14), s.Height(14), s.Radius(7), s.Background(s.Palette.Background)) })
		m := ui.MenuBase(ui.NewSignal(false))
		m.Trigger.Label("更多操作 "+v.Name).Key("provider-menu-"+v.ID).Style(widget.IconButtonStyle, s.TextColor(widget.Muted), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1))).Disabled(p.busy).Children(func() { widget.Icon("more", 16) })
		m.Popup(func(panel ui.Element) {
			panel.Style(widget.PopupStyle, s.Width(158))
			item := func(text string, fn func()) ui.Element {
				return m.Item().Label(text).Style(widget.PopupRow).OnClick(fn).Children(func() { ui.Text(text) })
			}
			if v.Subscription {
				item("管理订阅", edit)
			} else {
				item("编辑服务", edit)
				item("测试连接", func() { p.testConnection(v) })
				item("复制服务", func() {
					copy := v
					copy.ID, copy.Name, copy.HasKey, copy.Enabled = "", v.Name+" 副本", false, true
					p.edit.Set(newEditor(copy, false))
				})
			}
			if index > 0 {
				item("上移", func() { p.change(func() error { return p.store.Move(v.ID, -1) }) })
			}
			if index < total-1 {
				item("下移", func() { p.change(func() error { return p.store.Move(v.ID, 1) }) })
			}
			if !v.Subscription {
				widget.MenuDivider()
				item("删除服务", func() { p.remove.Set(&v) }).Style(s.TextColor(s.Palette.Danger))
			}
		})
	})
}

func (p *modelPage) imageChoices(state *wakanda.ModelSettings) {
	var items []choice[wakanda.ModelRef]
	status := "暂无可用的生图模型。请在服务商的模型设置中选择「设为生图模型」。"
	for _, v := range state.Providers {
		for _, m := range v.Models {
			if !m.Image {
				continue
			}
			if !v.Enabled {
				if len(items) == 0 {
					status = "暂不可用"
				}
				continue
			}
			ref := wakanda.ModelRef{ProviderID: v.ID, ModelID: m.ID}
			label := v.Name + " · " + m.ID
			if len(items) == 0 {
				status = "未配置"
			}
			if ref == state.Image {
				status = label
			}
			items = append(items, choice[wakanda.ModelRef]{ref, label})
		}
	}
	ui.Row().Key("image-models").Style(modelCard, s.Align(s.Center), s.Padding(14, 16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
			ui.Text("生图模型").Style(widget.FontSize(14), s.FontWeight(s.Medium))
			ui.Text(status).Key("image-status").Style(widget.FontSize(13), s.TextColor(widget.Ink.Alpha(.72)), s.LineHeight(1.45), s.MaxLines(3))
		})
		if len(items) > 1 || len(items) == 1 && state.Image != items[0].value {
			choiceMenu("默认生图模型", "image-default", func() wakanda.ModelRef { return p.state.Get().Image }, items, func(ref wakanda.ModelRef) { p.change(func() error { return p.store.ChooseImage(ref) }) })
		}
	})
}

func (p *modelPage) catalogStatus() string {
	if p.loading.Get() {
		return "正在加载模型目录…"
	}
	cat := p.catalog.Get()
	if cat == nil {
		return "模型目录暂不可用"
	}
	updated := "从未获取"
	source := "内置快照"
	if at := p.state.Get().UpdatedAt; !at.IsZero() {
		source = "本地缓存"
		updated = at.Local().Format("2006-01-02 15:04")
	}
	return fmt.Sprintf("目录：%s · %d 个模型 · 更新于 %s", source, cat.count, updated)
}

func (p *modelPage) loadCatalog(refresh bool) {
	if p.store == nil || p.loading.Peek() {
		return
	}
	c := ui.Current()
	p.loading.Set(true)
	if refresh {
		p.problem.Set("")
		p.status.Set("")
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		list, err := p.store.Catalog(ctx, refresh)
		cat := &modelCatalog{providers: list}
		for _, v := range list {
			cat.count += len(v.Models)
		}
		c.Post(func() {
			p.loading.Set(false)
			if err != nil {
				p.problem.Set(err.Error())
				return
			}
			p.catalog.Set(cat)
			if refresh {
				p.publish()
				p.status.Set("模型目录已更新")
			}
		})
	}()
}

func (p *modelPage) publish() { state := p.store.Snapshot(); p.state.Set(&state) }

func (p *modelPage) change(save func() error) {
	if p.busy.Peek() || p.store == nil {
		return
	}
	c := ui.Current()
	p.busy.Set(true)
	p.status.Set("")
	p.problem.Set("")
	editor := p.edit.Peek()
	go func() {
		err := save()
		c.Post(func() {
			p.busy.Set(false)
			if err != nil {
				if editor != nil && p.edit.Peek() == editor {
					editor.problem.Set(err.Error())
				} else {
					p.problem.Set(err.Error())
				}
				return
			}
			p.publish()
			if p.edit.Peek() == editor {
				p.edit.Set(nil)
			}
		})
	}()
}

func (p *modelPage) testConnection(v wakanda.Provider) {
	c := ui.Current()
	p.busy.Set(true)
	p.status.Set("正在测试连接…")
	p.problem.Set("")
	go func() {
		list, err := p.store.Discover(context.Background(), v, nil)
		c.Post(func() {
			p.busy.Set(false)
			p.status.Set("")
			if err != nil {
				p.problem.Set(err.Error())
				return
			}
			p.status.Set(fmt.Sprintf("%s 连接成功，获取到 %d 个模型", v.Name, len(list)))
		})
	}()
}

func (p *modelPage) confirmDelete(v *wakanda.Provider, panel ui.Element) {
	panel.Label("删除服务").Style(s.Width(408), s.Padding(22), s.Gap(16))
	ui.Text("删除服务？").Style(widget.FontSize(19), s.FontWeight(s.Semibold))
	ui.Text("将移除「"+v.Name+"」及其模型和已保存的 API Key。其他服务不受影响。").Style(widget.FontSize(14), s.MaxLines(4))
	ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
		ui.Button("取消").Style(widget.CompactButtonStyle).OnClick(func() { p.remove.Set(nil) })
		ui.Button("确认删除").Key("provider-delete-confirm").Style(modelButton, s.TextColor(s.Palette.Danger)).OnClick(func() { p.remove.Set(nil); p.change(func() error { return p.store.Delete(v.ID) }) })
	})
}
