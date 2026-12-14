// Package widget is the look every view of Wakanda PiG shares: palette
// tokens, button and popup styles, icons, and small controls. Colors are
// theme palette tokens, so they follow the appearance settings.
package widget

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	Ink   = s.Palette.Text
	Muted = s.Palette.TextMuted
	Line  = s.Palette.Border

	// Plain is a borderless control that fills on hover and press.
	Plain = s.Of(s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.Shadow(s.BoxShadow{}), s.Radius(6), s.TextColor(Ink), s.Align(s.Center), s.Justify(s.Center),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)))
	IconButtonStyle    = s.Of(Plain, s.Width(30), s.Height(30), s.Padding(7), s.NoShrink(true))
	CompactButtonStyle = s.Of(Plain, s.Height(32), s.Padding(0, 8))
	MenuOptions        = ui.PopoverMenuButtonOptions{
		Panel: s.Of(s.Background(s.Palette.Background), s.Radius(12), s.Padding(5), s.BorderColor(Line)),
		Item:  s.Of(s.Padding(6, 10), s.MinHeight(30)),
	}
	PopupStyle = s.Of(s.Padding(5), s.Radius(13), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(Line),
		s.Shadow(s.BoxShadow{Y: 5, Blur: 22, Color: s.RGBA(0, 0, 0, 0.10)}), FontSize(13), s.TextColor(Ink))
	PopupRow = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Width(s.Fill), s.Height(32), s.NoShrink(true),
		s.Padding(0, 8), s.Gap(8), s.Radius(5), s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)))
)

// FontSize scales a size given for the default 14 px interface font with
// the configured font size.
func FontSize(base float32) s.Attr {
	return s.FontSize(func() float32 { return ui.Current().Theme().Rem(base / 14) })
}
