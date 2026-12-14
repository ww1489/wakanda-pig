package settings

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/appearance"
	"wakanda-pig/internal/widget"
)

// Saturation and value are fractions; hue is in degrees. RGB cannot carry
// the previous hue of a gray, or the previous saturation of black.
type hsvColor struct{ h, s, v float64 }

func (x hsvColor) withRGB(c s.Color) hsvColor {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	d := hi - lo
	x.v = hi
	if hi > 0 {
		x.s = d / hi
	}
	if d == 0 {
		return x
	}
	switch hi {
	case r:
		x.h = (g - b) / d
	case g:
		x.h = (b-r)/d + 2
	default:
		x.h = (r-g)/d + 4
	}
	x.h = math.Mod(x.h*60+360, 360)
	return x
}

func (x hsvColor) rgb() s.Color {
	component := func(n float64) uint8 {
		k := math.Mod(n+x.h/60, 6)
		return uint8(math.Round(255 * x.v * (1 - x.s*max(0, min(k, 4-k, 1)))))
	}
	return s.RGB(component(5), component(3), component(1))
}

type rgbPicker struct {
	hsv     *ui.Signal[hsvColor]
	hex     *ui.Signal[string]
	channel [3]*ui.Signal[string]
	save    func(s.Color) bool
}

func newRGBPicker(c s.Color, save func(s.Color) bool) *rgbPicker {
	p := &rgbPicker{hsv: ui.NewSignal(hsvColor{h: 360}.withRGB(c)), hex: ui.NewSignal(colorHex(c)), save: save}
	for i, v := range components(c) {
		p.channel[i] = ui.NewSignal(strconv.Itoa(int(v)))
	}
	return p
}

func components(c s.Color) [3]uint8 { return [3]uint8{c.R, c.G, c.B} }

func (p *rgbPicker) fields(c s.Color) {
	p.hex.Set(colorHex(c))
	for i, v := range components(c) {
		p.channel[i].Set(strconv.Itoa(int(v)))
	}
}

func (p *rgbPicker) show(c s.Color) { p.hsv.Set(p.hsv.Peek().withRGB(c)); p.fields(c) }

// Editing gray's hue moves its handle without inventing an RGB change.
// For a visible change, don't move either handle until the save succeeds.
func (p *rgbPicker) choose(x hsvColor) bool {
	old := p.hsv.Peek().rgb()
	c := x.rgb()
	if c != old && !p.save(c) {
		p.fields(old)
		return false
	}
	p.hsv.Set(x)
	p.fields(c)
	return true
}

func (p *rgbPicker) controls() {
	hexMode := ui.NewSignal(false)
	p.spectrum()
	ui.Column().Style(s.Width(s.Fill), s.Padding(8, 10), s.Gap(7)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(9), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(30), s.Height(30), s.Radius(15), s.BorderWidth(1), s.BorderColor(widget.Line), s.Background(func() s.Color { return p.hsv.Get().rgb() }))
			p.hueSlider()
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4)).Children(func() {
			ui.Show(hexMode.Get, p.hexField, func() {
				for i, label := range []string{"红", "绿", "蓝"} {
					p.channelField(i, label)
				}
			})
			ui.Button("↕").Key("color-format").Label("切换颜色格式").Style(widget.Plain, s.Width(22), s.Height(28)).OnClick(func() { hexMode.Set(!hexMode.Peek()) })
		})
		ui.Show(func() bool {
			v, err := appearance.ParseColor(p.hex.Get())
			return hexMode.Get() && (err != nil || v == "")
		}, func() {
			ui.Text("请输入 #RGB 或 #RRGGBB 颜色。").Key("color-error").Style(widget.FontSize(11), s.TextColor(s.Palette.Danger))
		})
	})
}

func pickerField(caption string, field func()) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center)).Children(func() { field(); ui.Text(caption).Style(widget.FontSize(10)) })
}

func rgbFieldStyle() s.Attr {
	return s.Of(s.Width(s.Fill), s.Height(28), s.MinWidth(0), s.Padding(2, 4), s.Radius(2), s.TextAlign(s.Center), widget.FontSize(12))
}

func (p *rgbPicker) hexField() {
	commit := func() {
		v, err := appearance.ParseColor(p.hex.Peek())
		if err == nil && v != "" {
			p.choose(p.hsv.Peek().withRGB(s.Hex(v)))
		}
	}
	pickerField("HEX", func() {
		ui.TextInput(p.hex).OnSubmit(commit).Label("Hex").Key("color-hex").Style(rgbFieldStyle()).OnFocus(func(on bool) {
			if !on {
				commit()
			}
		})
	})
}

func (p *rgbPicker) channelField(i int, label string) {
	value := func() int { return int(components(p.hsv.Peek().rgb())[i]) }
	edit := func(n int) {
		rgb := components(p.hsv.Peek().rgb())
		rgb[i] = uint8(n)
		p.choose(p.hsv.Peek().withRGB(s.RGB(rgb[0], rgb[1], rgb[2])))
	}
	commit := func() {
		if n, err := strconv.ParseUint(p.channel[i].Peek(), 10, 8); err == nil {
			edit(int(n))
		} else {
			p.channel[i].Set(strconv.Itoa(value()))
		}
	}
	pickerField([]string{"R", "G", "B"}[i], func() {
		ui.TextInput(p.channel[i]).OnSubmit(commit).Label(label).Key("color-channel-" + strconv.Itoa(i)).Style(rgbFieldStyle()).OnFocus(func(on bool) {
			if !on {
				commit()
			}
		}).OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || (k.Key != ui.KeyUp && k.Key != ui.KeyDown) {
				return false
			}
			n := value()
			if draft, err := strconv.ParseUint(p.channel[i].Peek(), 10, 8); err == nil {
				n = int(draft)
			}
			if k.Key == ui.KeyUp {
				edit(min(255, n+1))
			} else {
				edit(max(0, n-1))
			}
			return true
		})
	})
}
