package workbench

import (
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/assets"
)

func TestHomeLogoPresentation(t *testing.T) {
	_, tt := setup(t)
	if _, ok := tt.AccessByRole(ui.RoleImage, assets.AppName); !ok {
		t.Fatal("the home view does not show the Wakanda PiG logo as an image")
	}
	r, ok := tt.Find(assets.AppName)
	if !ok {
		t.Fatal("homepage pig logo is missing")
	}
	if r.W < 64 || r.H < 64 {
		t.Errorf("homepage pig logo is too small: got %.0fx%.0f, want at least 64x64", r.W, r.H)
	}
	img := tt.Image()
	white := color.RGBA{255, 255, 255, 255}
	left, top := int(math.Floor(float64(r.X))), int(math.Floor(float64(r.Y)))
	right, bottom := int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H)))
	for y := top - 6; y < bottom+6; y++ {
		for x := left - 6; x < right+6; x++ {
			if x >= left && x < right && y >= top && y < bottom {
				continue
			}
			if got := img.RGBAAt(x, y); got != white {
				t.Fatalf("pig logo has a frame or shadow at (%d,%d): got %v, want background %v", x, y, got, white)
			}
		}
	}
}

func TestSidebarLogoPresentation(t *testing.T) {
	_, tt := setup(t)
	r, ok := tt.Find(assets.AppName + " 侧栏标志")
	if !ok {
		t.Fatal("sidebar pig logo is missing")
	}
	if r.W != 22 || r.H != 22 {
		t.Errorf("sidebar pig logo must keep its original size: got %.0fx%.0f, want 22x22", r.W, r.H)
	}
	img := tt.Image()
	background := color.RGBA{250, 250, 250, 255}
	left, top := int(r.X), int(r.Y)
	right, bottom := left+int(r.W), top+int(r.H)
	for y := top - 1; y <= bottom; y++ {
		for x := left - 1; x <= right; x++ {
			if x > left && x < right && y > top && y < bottom {
				continue
			}
			if got := img.RGBAAt(x, y); got != background {
				t.Fatalf("sidebar pig logo has a visible background or frame at (%d,%d): got %v, want %v", x, y, got, background)
			}
		}
	}
}

func TestHomeLogoPixelsStayCrisp(t *testing.T) {
	_, tt := setup(t)
	img := tt.Image()
	palette := map[color.RGBA]bool{
		{0xfa, 0xfa, 0xfa, 255}: true,
		{0x18, 0x14, 0x1e, 255}: true,
		{0xff, 0xa8, 0xb7, 255}: true,
		{0xff, 0xc4, 0xce, 255}: true,
		{0xe8, 0x83, 0x96, 255}: true,
		{0xff, 0x86, 0x9a, 255}: true,
		{0xff, 0xff, 0xff, 255}: true,
		{0xff, 0x90, 0xa4, 255}: true,
	}
	for _, test := range []struct {
		label      string
		background color.RGBA
	}{
		{assets.AppName, color.RGBA{255, 255, 255, 255}},
	} {
		t.Run(test.label, func(t *testing.T) {
			r, ok := tt.Find(test.label)
			if !ok {
				t.Fatal("pig logo is missing")
			}
			left, top := int(math.Round(float64(r.X))), int(math.Round(float64(r.Y)))
			for y := range int(r.H) {
				for x := range int(r.W) {
					if got := img.RGBAAt(left+x, top+y); !palette[got] {
						t.Fatalf("pig logo has a blended edge at (%d,%d): %v is neither original artwork nor background", x, y, got)
					}
				}
			}
			if got := img.RGBAAt(left, top); got != test.background {
				t.Fatalf("transparent logo corner: got %v, want background %v", got, test.background)
			}
		})
	}
}
