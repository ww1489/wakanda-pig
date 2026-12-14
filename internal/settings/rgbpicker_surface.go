package settings

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A pointer drag stays captured by MyGo until release, including outside the
// control. Map the captured coordinates into the surface's closed interval.
func colorSurface(el ui.Element, p *rgbPicker, point func(hsvColor, ui.Rect, ui.PointerEvent) hsvColor, arrow func(hsvColor, float64, float64) hsvColor, paint func(*ui.Painter, ui.Rect, hsvColor)) {
	el.OnPointer(func(ev ui.PointerEvent) {
		r := el.Bounds()
		if ev.Kind != ui.PointerCancel && ev.Button == 0 && r.W > 0 && r.H > 0 {
			p.choose(point(p.hsv.Peek(), r, ev))
		}
	})
	el.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		var dx, dy float64
		switch k.Key {
		case ui.KeyRight:
			dx = 1
		case ui.KeyLeft:
			dx = -1
		case ui.KeyUp:
			dy = 1
		case ui.KeyDown:
			dy = -1
		default:
			return false
		}
		p.choose(arrow(p.hsv.Peek(), dx, dy))
		return true
	})
	el.Draw(func(d *ui.Painter, r ui.Rect) { paint(d, r, p.hsv.Peek()) })
	ui.Effect(func() { p.hsv.Get(); el.Repaint() })
}

func (p *rgbPicker) spectrum() {
	el := ui.Box().Focusable().Role(ui.RoleSlider).Style(s.Cursor(s.CursorCrosshair), s.Width(s.Fill), s.Height(140), s.Overflow(s.Clip)).Key("color-spectrum").Label("饱和度与亮度").Range(0, 100, func() float64 { return math.Round(p.hsv.Get().s * 100) }).Step(1).Value(func() string { x := p.hsv.Get(); return fmt.Sprintf("%.0f%%, %.0f%%", x.s*100, x.v*100) })
	colorSurface(el, p, func(x hsvColor, r ui.Rect, ev ui.PointerEvent) hsvColor {
		x.s = float64(max(0, min(1, ev.X/r.W)))
		x.v = 1 - float64(max(0, min(1, ev.Y/r.H)))
		return x
	}, func(x hsvColor, dx, dy float64) hsvColor {
		x.s = max(0, min(1, x.s+dx*.01))
		x.v = max(0, min(1, x.v+dy*.01))
		return x
	}, func(d *ui.Painter, r ui.Rect, x hsvColor) {
		d.FillGradient(r, ui.LinearGradient{From: s.RGB(255, 255, 255), To: hsvColor{x.h, 1, 1}.rgb(), Angle: 90}, 0)
		d.FillGradient(r, ui.LinearGradient{From: s.RGBA(0, 0, 0, 0), To: s.RGB(0, 0, 0), Angle: 180}, 0)
		pickerRing(d, r.X+r.W*float32(x.s), r.Y+r.H*float32(1-x.v))
	})
}

func (p *rgbPicker) hueSlider() {
	const inset = 6
	el := ui.Box().Focusable().Role(ui.RoleSlider).Direction(ui.RightToLeft).Key("color-hue").Label("色相").Style(s.Grow(1), s.Height(22), s.Cursor(s.CursorCrosshair)).Range(0, 360, func() float64 { return p.hsv.Get().h }).Step(1)
	colorSurface(el, p, func(x hsvColor, r ui.Rect, ev ui.PointerEvent) hsvColor {
		x.h = 360 - 360*float64(max(0, min(1, (ev.X-inset)/max(1, r.W-2*inset))))
		return x
	}, func(x hsvColor, dx, dy float64) hsvColor { x.h = max(0, min(360, x.h-dx+dy)); return x }, func(d *ui.Painter, r ui.Rect, x hsvColor) {
		bar := ui.Rect{X: r.X + inset, Y: r.Y + (r.H-10)/2, W: r.W - 2*inset, H: 10}
		d.Clip(bar, 3, func() {
			for i := range 6 {
				part := bar
				part.W = bar.W/6 + 0.5
				part.X += float32(i) * bar.W / 6
				d.FillGradient(part, ui.LinearGradient{From: hsvColor{float64((6 - i) * 60), 1, 1}.rgb(), To: hsvColor{float64((5 - i) * 60), 1, 1}.rgb(), Angle: 90}, 0)
			}
		})
		pickerRing(d, bar.X+bar.W*float32(1-x.h/360), r.Y+r.H/2)
	})
}
func pickerRing(d *ui.Painter, cx, cy float32) {
	d.Border(ui.Rect{X: cx - 6, Y: cy - 6, W: 12, H: 12}, s.RGBA(0, 0, 0, .6), 3, 6)
	d.Border(ui.Rect{X: cx - 5, Y: cy - 5, W: 10, H: 10}, s.RGB(255, 255, 255), 1.5, 5)
}
