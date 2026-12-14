package settings

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRGBHueConversion(t *testing.T) {
	for _, v := range []struct {
		hex string
		x   hsvColor
	}{{"#FF0000", hsvColor{0, 1, 1}}, {"#00FF00", hsvColor{120, 1, 1}}, {"#0000FF", hsvColor{240, 1, 1}}, {"#804040", hsvColor{0, .5, 128.0 / 255}}} {
		c := s.Hex(v.hex)
		if got := (hsvColor{}).withRGB(c); got != v.x || got.rgb() != c {
			t.Errorf("%s -> %+v -> %s", v.hex, got, colorHex(got.rgb()))
		}
	}
	x := hsvColor{280, .65, .4}
	if gray := x.withRGB(s.Hex("#777777")); gray.h != 280 || gray.s != 0 {
		t.Fatalf("gray lost hue: %+v", gray)
	}
	if black := x.withRGB(s.Hex("#000000")); black.h != 280 || black.s != .65 || black.v != 0 {
		t.Fatalf("black lost hue or saturation: %+v", black)
	}
}

func TestInvalidColorTypedCharacterByCharacterKeepsCommittedValue(t *testing.T) {
	for _, tc := range []struct{ field, invalid string }{{"红", "256"}, {"Hex", "#12345678"}} {
		t.Run(tc.field, func(t *testing.T) {
			st, tt := setup(t)
			click(t, tt, "背景色")
			click(t, tt, "切换颜色格式")
			click(t, tt, "Hex")
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("#203040")
			tt.Key(0, ui.KeyEnter)
			if tc.field == "红" {
				click(t, tt, "切换颜色格式")
			}
			click(t, tt, tc.field)
			tt.Key(ui.Cmd, ui.KeyA)
			for _, char := range tc.invalid {
				tt.Type(string(char))
			}
			tt.Key(0, ui.KeyTab)
			if got := st.Appearance.config.Peek().Options.Colors.Light.Background; got != "#203040" {
				t.Fatalf("invalid %s input saved a valid prefix instead of preserving #203040: %s", tc.field, got)
			}
		})
	}
}

func TestRejectedHueKeepsHandlesAndFields(t *testing.T) {
	ap := newAppearance(noWindow)
	ap.use(failingStore(t))
	tt := ui.NewTester(func() { ap.BindTheme(ui.Current()); ap.colorWell(accentColor) }, 500, 400)
	defer tt.Close()
	click(t, tt, "自定义强调色")
	before, _ := tt.AccessNamed("色相")
	plane, _ := tt.AccessNamed("饱和度与亮度")
	click(t, tt, "色相")
	tt.Key(0, ui.KeyRight)
	if after, _ := tt.AccessNamed("色相"); after.Now != before.Now {
		t.Fatalf("rejected hue moved from %v to %v", before.Now, after.Now)
	}
	if after, _ := tt.AccessNamed("饱和度与亮度"); after.Value != plane.Value {
		t.Fatal("rejected hue moved spectrum")
	}
	click(t, tt, "切换颜色格式")
	field, _ := tt.AccessNamed("Hex")
	well, _ := tt.AccessNamed("自定义强调色")
	if field.Value != well.Value || ap.status.Peek() == "" {
		t.Fatalf("rejected change left Hex %s instead of %s, status %q", field.Value, well.Value, ap.status.Peek())
	}
}

func TestRGBPickerSurfaceAndPill(t *testing.T) {
	st, tt := setup(t)
	click(t, tt, "浅色模式")
	reset := func(disabled bool) {
		t.Helper()
		el, ok := tt.AccessNamed("重置前景色")
		if !ok || el.Disabled != disabled {
			t.Fatalf("reset disabled = %v; want %v", el.Disabled, disabled)
		}
	}
	reset(true)
	rect, ok := tt.Find("#171717")
	if !ok {
		t.Fatal("missing foreground hex on pill")
	}
	tt.ClickAt(rect.Center())
	if _, ok := tt.AccessNamed("红"); !ok {
		t.Fatal("clicking pill text did not open RGB")
	}
	if _, ok := tt.AccessNamed("Hex"); ok {
		t.Fatal("Hex visible in RGB mode")
	}
	plane, ok := tt.Find("饱和度与亮度")
	if !ok || plane.H != 140 || plane.W < 220 || plane.W > 234 {
		t.Fatalf("unexpected plane bounds: %+v", plane)
	}
	pt := plane.Center()
	tt.ClickAt(pt)
	value := func() string { return st.Appearance.config.Peek().Options.Colors.Light.Foreground }
	if value() != "#804040" {
		t.Fatalf("clicked plane midpoint: %s", value())
	}
	reset(false)
	tt.Key(0, ui.KeyUp)
	if value() != "#824141" {
		t.Fatalf("plane Up: %s", value())
	}
	hue, _ := tt.Find("色相")
	tt.ClickAt(hue.Center())
	if value() != "#418282" {
		t.Fatalf("hue midpoint: %s", value())
	}
	tt.Key(0, ui.KeyRight)
	if value() != "#418281" {
		t.Fatalf("hue Right: %s", value())
	}
	tt.Drag(pt, ui.Point{X: plane.X + plane.W + 5, Y: plane.Y + plane.H + 5})
	if value() != "#000000" {
		t.Fatalf("drag below plane: %s", value())
	}
	tt.ClickAt(ui.Point{X: 1350, Y: 90})
	if _, ok := tt.AccessNamed("饱和度与亮度"); ok {
		t.Fatal("outside click left picker open")
	}
	click(t, tt, "重置前景色")
	reset(true)
}
