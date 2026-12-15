package widget

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Glyph returns the icon of the given name. A misspelled name is a
// programming error, so it panics instead of drawing nothing.
func Glyph(name string) *ui.SVG {
	svg, ok := icons[name]
	if !ok {
		panic("unknown icon " + name)
	}
	return svg
}

// Icon draws the named icon at size.
func Icon(name string, size float32) { DrawIcon(Glyph(name), size) }

// DrawIcon draws icon at size.
func DrawIcon(icon *ui.SVG, size float32) {
	ui.Icon(icon).Style(s.Width(size), s.Height(size), s.NoShrink(true))
}

// IconButton is a square button showing only an icon, named and described
// by label.
func IconButton(label, name string) ui.Element {
	return ui.Button("").Label(label).Tooltip(label).Style(IconButtonStyle).Children(func() { Icon(name, 16) })
}

func MenuDivider() {
	ui.Box().Role(ui.RoleSeparator).Style(s.Height(1), s.Background(Line), s.Margin(4, 7))
}

// ChoiceContent is a menu row of a single choice: a check when selected
// holds value, then the label.
func ChoiceContent[T comparable](selected *ui.Signal[T], value T, label string) {
	ui.Box().Style(s.Width(16), s.Height(20), s.NoShrink(true), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
		ui.Show(func() bool { return selected.Get() == value }, func() { Icon("check", 16) })
	})
	ui.Text(label).Style(s.SingleLine(true))
}

// WindowControls replaces the hidden system title bar buttons. window
// returns the native window, nil until it exists.
func WindowControls(window func() *mygo.Window) {
	IconButton("最小化", "minimize").Key("window-minimize").Style(s.Width(46), s.Height(38), s.Radius(0)).OnClick(func() {
		if w := window(); w != nil {
			w.Minimize()
		}
	})
	IconButton("最大化或还原", "maximize").Key("window-maximize").MaximizeButton().Style(s.Width(46), s.Height(38), s.Radius(0)).OnClick(func() {
		if w := window(); w != nil {
			w.ToggleMaximize()
		}
	})
	IconButton("关闭窗口", "close").Key("window-close").Style(s.Width(46), s.Height(38), s.Radius(0), s.Hover(s.Background(s.Palette.Danger), s.TextColor(s.Hex("#FFFFFF")))).OnClick(func() {
		if w := window(); w != nil {
			w.Close()
		}
	})
}
