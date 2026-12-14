package main

import (
	"image"
	"image/color"
	"testing"
)

func TestRegionDimensions(t *testing.T) {
	for _, text := range []string{"4,4,-2,1", "4,4,1,-2", "4,4,0,1", "4,4,1,0"} {
		if _, err := parseRegion(text); err == nil {
			t.Errorf("accepted invalid dimensions %q", text)
		}
	}
}

func TestComparison(t *testing.T) {
	reference := image.NewRGBA(image.Rect(0, 0, 8, 6))
	actual := image.NewRGBA(reference.Bounds())
	report, _, err := compare(reference, actual, reference.Bounds())
	if err != nil || report.DifferentPixels != 0 || report.ComparedPixels != 48 {
		t.Fatalf("identical images: %+v, %v", report, err)
	}
	actual.Set(4, 3, color.RGBA{R: 255, A: 255})
	report, diff, err := compare(reference, actual, reference.Bounds())
	if err != nil || report.DifferentPixels != 1 || diff.RGBAAt(4, 3).R != 255 {
		t.Fatalf("one changed pixel was not detected: %+v, %v", report, err)
	}
	actual.Set(4, 3, color.RGBA{})
	actual.Set(0, 0, color.RGBA{A: 255})
	report, _, err = compare(reference, actual, image.Rect(1, 1, 8, 6))
	if err != nil || report.DifferentPixels != 0 || report.ComparedPixels != 35 {
		t.Fatalf("excluded pixel affected region: %+v, %v", report, err)
	}
	if _, _, err := compare(reference, image.NewRGBA(image.Rect(0, 0, 7, 6)), reference.Bounds()); err == nil {
		t.Fatal("different image sizes were accepted")
	}
	for _, region := range []image.Rectangle{{}, image.Rect(-1, 0, 8, 6)} {
		if _, _, err := compare(reference, actual, region); err == nil {
			t.Errorf("invalid region %v was accepted", region)
		}
	}
}
