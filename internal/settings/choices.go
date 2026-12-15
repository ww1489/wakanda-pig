package settings

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/appearance"
	"wakanda-pig/internal/widget"
)

type choice[T comparable] struct {
	value T
	label string
}

func fontChoices(fonts []appearance.Font) []choice[string] {
	choices := make([]choice[string], len(fonts))
	for i, f := range fonts {
		choices[i] = choice[string]{f.ID, f.Label}
	}
	return choices
}

var (
	themeModes = []choice[appearance.Mode]{{appearance.ModeLight, "浅色模式"}, {appearance.ModeDark, "深色模式"}, {appearance.ModeSystem, "跟随系统"}}
	uiFonts    = fontChoices(appearance.UIFonts)
	codeFonts  = fontChoices(appearance.CodeFonts)
	// Imported sizes between these presets show as their number.
	uiSizes   = []choice[int]{{13, "小号"}, {14, "标准"}, {15, "大号"}, {16, "超大号"}}
	codeSizes = []choice[int]{{11, "小号"}, {12, "标准"}, {14, "大号"}, {17, "超大号"}}
	accents   = []choice[string]{{"", "默认"}, {"#0099FF", "蓝色"}, {"#00A8A8", "青色"}, {"#10B981", "绿色"}, {"#EAB308", "黄色"}, {"#F97316", "橙色"}, {"#A855F7", "紫色"}}

	choiceTrigger = s.Of(widget.CompactButtonStyle, s.Height(30), s.Gap(7), s.Background(s.Palette.SurfaceHover), widget.FontSize(12))
	choiceRow     = s.Of(widget.Plain, s.Height(32), s.Padding(6, 12), s.Gap(7), s.Justify(s.Start), s.Radius(6), widget.FontSize(12),
		s.Checked(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.SurfaceHover)))
	choicePanel = s.Of(widget.PopupStyle, s.Padding(4), s.Radius(12), widget.FontSize(12))

	// The look of MiniMax Code's selects: a gray pill over a menu of 14 px
	// rows, the chosen one bold on a wash.
	selectRow = s.Of(widget.Plain, s.Height(32), s.Padding(0, 12), s.Justify(s.Start), s.Radius(8), widget.FontSize(14),
		s.Checked(s.Background(widget.Ink.Alpha(.05)), s.FontWeight(s.Semibold)), s.Focused(s.Background(widget.Ink.Alpha(.05))))
	selectPanel = s.Of(choicePanel, s.Gap(2), widget.FontSize(14))
)

func choiceMenu[T comparable](label, key string, get func() T, choices []choice[T], set func(T), trigger ...s.Attr) {
	pickMenu(label, key, get, choices, set, s.Of(choiceTrigger, s.Of(trigger...)), choicePanel, choiceRow, func(*ui.Signal[bool]) {
		ui.Icon(widget.Glyph("chevron")).Style(s.Width(10), s.Height(10), s.NoShrink(true), s.TextColor(widget.Muted))
	})
}

// selectMenu is choiceMenu with the look of MiniMax Code's selects,
// ending in a thin faint chevron.
func selectMenu[T comparable](label, key string, get func() T, choices []choice[T], set func(T), trigger ...s.Attr) {
	pickMenu(label, key, get, choices, set, s.Of(choiceTrigger, selectStyle, s.Of(trigger...)), selectPanel, selectRow, func(*ui.Signal[bool]) { selectChevron() })
}

// searchSelectMenu is selectMenu for MiniMax's searchable selects, whose
// 12 px filled caret turns into a magnifier while the options are open.
func searchSelectMenu[T comparable](label, key string, get func() T, choices []choice[T], set func(T), trigger ...s.Attr) {
	pickMenu(label, key, get, choices, set, s.Of(choiceTrigger, selectStyle, s.Padding(0, 9, 0, 12), s.Gap(7), s.Of(trigger...)), selectPanel, selectRow, func(open *ui.Signal[bool]) {
		ui.Icon(func() *ui.SVG {
			if open.Get() {
				return widget.Glyph("search")
			}
			return widget.Glyph("caret-down")
		}).Style(s.Width(12), s.Height(12), s.NoShrink(true), s.TextColor(secondary))
	})
}

// selectChevron is the chevron at the end of a MiniMax select.
func selectChevron() {
	ui.Icon(widget.Glyph("chevron-down")).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(faint))
}

// pickMenu is a select of choices showing the one get returns, set
// called with the one picked, its trigger ending in chevron.
func pickMenu[T comparable](label, key string, get func() T, choices []choice[T], set func(T), trigger, panelStyle, rowStyle s.Attr, chevron func(open *ui.Signal[bool])) {
	var zero T
	value, open := ui.NewSignal(zero), ui.NewSignal(false)
	ui.Watch(get, func(v, _ T) { value.Set(v) })
	menu := ui.SelectBaseOpen(value, open)
	menu.Trigger.Label(label).Key(key).Style(trigger).OnChange(func() {
		set(value.Peek())
		value.Set(get())
	}).Children(func() {
		ui.Text(func() string {
			for _, c := range choices {
				if c.value == get() {
					return c.label
				}
			}
			return fmt.Sprint(get())
		})
		chevron(open)
	})
	menu.Popup(func(panel ui.Element) {
		panel.Label(label + "选项").Key(key + "-options").Style(panelStyle)
		for _, c := range choices {
			menu.Item(c.value).Label(c.label).Style(rowStyle).FocusRing(false).Children(func() {
				ui.Text(c.label).Style(s.SingleLine(true))
			})
		}
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
}

func (ap *Appearance) themePackPicker() {
	menu := ui.MenuBase(ui.NewSignal(false))
	menu.Trigger.Label("主题预设").Key("theme-pack").Style(choiceTrigger, s.Height(38), s.Padding(3, 7, 3, 3)).Children(func() {
		ui.Dynamic(func() {
			for _, pack := range appearance.ThemePacks {
				if pack.ID == ap.config.Get().ThemePackID {
					themePackSample(pack.Light, 80, 30)
					break
				}
			}
		})
		widget.Icon("chevron", 10)
	})
	menu.Popup(func(panel ui.Element) {
		panel.Label("主题预设选项").Key("theme-pack-options").Style(choicePanel, s.Padding(5))
		menu.Group(func(group ui.Element) {
			group.Label("主题预设列表").Style(s.Gap(4))
			for _, pack := range appearance.ThemePacks {
				selected := func() bool { return ap.config.Get().ThemePackID == pack.ID }
				menu.Item().Label(pack.Label).Role(ui.RoleMenuItemRadio).Checked(selected).Style(widget.Plain,
					s.Width(86), s.Padding(2), s.Gap(4), s.Direction(s.Vertical), s.Radius(8),
					s.Checked(s.Background(s.Palette.Surface)), s.Focused(s.Background(s.Palette.SurfaceHover)),
				).FocusRing(false).OnClick(func() {
					ap.change(func(c *appearance.Config) {
						c.ThemePackID = pack.ID
						c.Options.Colors = appearance.Colors{}
					})
				}).Children(func() {
					themePackSample(pack.Light, 82, 36).Style(s.When(selected, s.BorderWidth(2), s.BorderColor(s.Palette.Accent)))
					ui.Text(pack.Label).Style(widget.FontSize(12), s.TextColor(widget.Muted))
				})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4})
}

func themePackSample(palette appearance.Palette, width, height float32) ui.Element {
	background, foreground := s.Hex(palette.Background), s.Hex(palette.Foreground)
	return ui.Column().Style(s.Width(width), s.Height(height), s.NoShrink(true), s.Padding(4), s.Gap(3), s.Radius(6),
		s.Background(background), s.BorderWidth(1), s.BorderColor(background.Mix(foreground, .08)),
	).AccessHidden(true).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Radius(3), s.Background(background.Mix(foreground, .045)))
		ui.Box().Style(s.Width(s.Percent(50)), s.Height(10), s.Radius(3), s.Background(s.Hex(palette.Accent)))
	})
}

func (ap *Appearance) accentMenu() {
	presetOpen := ui.NewSignal(false)
	customOpen := ui.NewSignal(false)
	ui.Watch(presetOpen.Get, func(open, _ bool) {
		if open {
			customOpen.Set(false)
		}
	})
	menu := ui.MenuBase(presetOpen)
	menu.Trigger.Label("强调色预设").Key("accent-preset").Style(choiceTrigger).Children(func() {
		ui.Text(func() string {
			for _, accent := range accents {
				if accent.value == ap.activeColors().Accent {
					return accent.label
				}
			}
			return "自定义"
		})
		widget.Icon("chevron", 10)
	})
	menu.Popup(func(panel ui.Element) {
		panel.Label("强调色选项").Key("accent-options").Style(choicePanel)
		for _, accent := range accents {
			menu.Item().Label(accent.label).Role(ui.RoleMenuItemRadio).Checked(func() bool { return ap.activeColors().Accent == accent.value }).Style(choiceRow).FocusRing(false).OnClick(func() {
				ap.setColor(accentColor, accent.value)
			}).Children(func() {
				color := s.Palette.Text
				if accent.value != "" {
					color = s.Hex(accent.value)
				}
				ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true), s.Radius(8), s.Background(color)).AccessHidden(true)
				ui.Text(accent.label)
			})
		}
		menu.Item().Label("自定义").Key("accent-custom").Style(choiceRow).FocusRing(false).OnClick(func() {
			customOpen.Set(true)
		}).Children(func() { ui.Text("自定义") })
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
	ap.colorEditor(accentColor, menu.Trigger, customOpen)
}
