package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/appearance"
	"wakanda-pig/internal/widget"
)

type colorSetting struct {
	key, label string
	token      s.Color
	field      func(*appearance.ColorOverrides) *string
}

var (
	accentColor     = colorSetting{"accent", "自定义强调色", s.Palette.Accent, func(c *appearance.ColorOverrides) *string { return &c.Accent }}
	foregroundColor = colorSetting{"foreground", "前景色", s.Palette.Text, func(c *appearance.ColorOverrides) *string { return &c.Foreground }}
	backgroundColor = colorSetting{"background", "背景色", s.Palette.Background, func(c *appearance.ColorOverrides) *string { return &c.Background }}
)

func (ap *Appearance) setColor(color colorSetting, value string) bool {
	dark := ui.Current().Theme().Dark
	return ap.change(func(c *appearance.Config) { *color.field(c.Options.Colors.Scheme(dark)) = value })
}

func (ap *Appearance) activeColors() appearance.ColorOverrides {
	colors := ap.config.Get().Options.Colors
	return *colors.Scheme(ui.Current().Theme().Dark)
}

func (ap *Appearance) colorWell(setting colorSetting) {
	c := ui.Current()
	current := func() s.Color { return c.Theme().Resolve(setting.token) }
	value := func() string { return colorHex(current()) }
	open := ui.NewSignal(false)
	trigger := ui.Button("").Label(setting.label).Role(ui.RoleColorWell).Key("color-"+setting.key).Value(value).Style(widget.CompactButtonStyle, s.Direction(s.Horizontal), s.Height(28), s.Gap(5), s.Padding(0, 8), s.Background(s.Palette.SurfaceHover)).OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
		ui.Box().Style(s.Width(17), s.Height(17), s.Radius(9), s.Background(current), s.BorderWidth(1), s.BorderColor(widget.Line))
		ui.Text(value).Style(widget.FontSize(11))
	})
	ap.colorEditor(setting, trigger, open)
}

func (ap *Appearance) colorControl(setting colorSetting) {
	ui.Button("重置").Label("重置"+setting.label).Key("reset-"+setting.key).Style(widget.CompactButtonStyle, s.Height(28), s.MinWidth(58), widget.FontSize(12), s.Background(s.Palette.SurfaceHover)).Disabled(func() bool { colors := ap.activeColors(); return *setting.field(&colors) == "" }).OnClick(func() { ap.setColor(setting, "") })
	ap.colorWell(setting)
}

func (ap *Appearance) colorEditor(setting colorSetting, anchor ui.Element, open *ui.Signal[bool]) {
	c := ui.Current()
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Label(setting.label+"颜色编辑器").Style(s.Width(234), s.Padding(0), s.Gap(0), s.Radius(2), s.Overflow(s.Clip), s.Background(s.Palette.Background))
		current := func() s.Color { return c.Theme().Resolve(setting.token) }
		picker := newRGBPicker(s.RGB(0, 0, 0), func(color s.Color) bool { return ap.setColor(setting, colorHex(color)) })
		ui.Watch(current, func(color, _ s.Color) {
			if color != picker.hsv.Peek().rgb() {
				picker.show(color)
			}
		})
		picker.controls()
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 1})
}
