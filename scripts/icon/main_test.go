package main

import (
	"encoding/json"
	"image/color"
	"os"
	"testing"
)

func TestPiGIcon(t *testing.T) {
	data, err := os.ReadFile("../../internal/assets/pig.json")
	if err != nil {
		t.Fatal(err)
	}
	var s sprite
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	img, err := render(s, 1024)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		x, y  int
		color color.NRGBA
	}{
		{0, 0, color.NRGBA{}},
		{3 * 64, 2 * 64, color.NRGBA{0x18, 0x14, 0x1e, 255}},
		{4 * 64, 3 * 64, color.NRGBA{0xff, 0x90, 0xa4, 255}},
		{6 * 64, 4 * 64, color.NRGBA{0xff, 0xa8, 0xb7, 255}},
		{7 * 64, 8 * 64, color.NRGBA{0xe8, 0x83, 0x96, 255}},
	} {
		if got := img.NRGBAAt(test.x, test.y); got != test.color {
			t.Errorf("pixel (%d,%d): got %v, want %v", test.x, test.y, got, test.color)
		}
	}
	for _, size := range []int{0, 15, 1000} {
		if _, err := render(s, size); err == nil {
			t.Errorf("invalid square size %d accepted", size)
		}
	}
}
