package workbench

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

func visibleControlInsets(t *testing.T, tt *ui.Tester, label string) [4]int {
	t.Helper()
	if err := tt.Hover(label); err != nil {
		t.Fatal(err)
	}
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("control is missing: %s", label)
	}
	img := tt.Image()
	left, right := int(math.Round(float64(r.X))), int(math.Round(float64(r.X+r.W)))-1
	top, bottom := int(math.Round(float64(r.Y))), int(math.Round(float64(r.Y+r.H)))-1
	inkLeft, inkRight, inkTop, inkBottom := right+1, left-1, bottom+1, top-1
	for y := top; y <= bottom; y++ {
		for x := left; x <= right; x++ {
			c := img.RGBAAt(x, y)
			if c.R < 160 && c.G < 160 && c.B < 160 {
				inkLeft, inkRight = min(inkLeft, x), max(inkRight, x)
				inkTop, inkBottom = min(inkTop, y), max(inkBottom, y)
			}
		}
	}
	if inkRight < inkLeft {
		t.Fatalf("control has no visible icon or label: %s", label)
	}
	return [4]int{inkLeft - left, right - inkRight, inkTop - top, bottom - inkBottom}
}

func TestExecutionLocationHoverSpacing(t *testing.T) {
	for _, location := range []location{local, cloud} {
		t.Run(string(location), func(t *testing.T) {
			wb, tt := setup(t)
			wb.location.Set(location)
			tt.Frame()
			insets := visibleControlInsets(t, tt, "切换执行位置")
			left, right, top, bottom := insets[0], insets[1], insets[2], insets[3]
			// Glyph edges can round by one pixel even when their layout is centered.
			if left < 8 || right < 8 || max(left, right)-min(left, right) > 1 || max(top, bottom)-min(top, bottom) > 1 {
				t.Errorf("gray location button needs balanced whitespace: left=%d right=%d top=%d bottom=%d", left, right, top, bottom)
			}
		})
	}
}

func TestSquareAndCircularIconButtonsHaveEvenInsets(t *testing.T) {
	for _, test := range []struct {
		name   string
		radius float32
	}{
		{"square", 6},
		{"circle", 15},
	} {
		t.Run(test.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				widget.IconButton("图标按钮", "maximize").Style(s.Margin(20), s.Radius(test.radius))
			}, 70, 70)
			t.Cleanup(tt.Close)
			insets := visibleControlInsets(t, tt, "图标按钮")
			if max(insets[0], insets[1], insets[2], insets[3])-min(insets[0], insets[1], insets[2], insets[3]) > 1 {
				t.Errorf("icon is not centered on all four sides: %v", insets)
			}
		})
	}
}
