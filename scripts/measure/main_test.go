package main

import (
	"image"
	"image/color"
	"testing"
)

func TestRectangle(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 4)
	if r, err := parseRect("0,0,3,4", bounds); r != bounds || err != nil {
		t.Fatalf("full rectangle: %v, %v", r, err)
	}
	for _, text := range []string{"0,0,4,4", "-1,0,2,4", "1,1,1,2", "2,2,1,1", "0,0,2", "0,0,2,2!"} {
		if _, err := parseRect(text, bounds); err == nil {
			t.Errorf("accepted invalid rectangle %q", text)
		}
	}
}

func TestBackgroundTieUsesFirstColor(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 1, 4))
	for y, gray := range []uint8{240, 10, 10, 240} {
		img.SetGray(0, y, color.Gray{Y: gray})
	}
	if got := background(img, img.Bounds()); got != [3]int{240, 240, 240} {
		t.Fatalf("tie picked %v", got)
	}
}
