// Command compare compares matching physical-pixel regions without resizing either image.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

type comparison struct {
	ReferenceWidth  int `json:"reference_width"`
	ReferenceHeight int `json:"reference_height"`
	ActualWidth     int `json:"actual_width"`
	ActualHeight    int `json:"actual_height"`
	ComparedPixels  int `json:"compared_pixels"`
	DifferentPixels int `json:"different_pixels"`
}

func compare(reference, actual image.Image, region image.Rectangle) (comparison, *image.RGBA, error) {
	rb, ab := reference.Bounds(), actual.Bounds()
	report := comparison{ReferenceWidth: rb.Dx(), ReferenceHeight: rb.Dy(), ActualWidth: ab.Dx(), ActualHeight: ab.Dy()}
	if rb != ab {
		return report, nil, fmt.Errorf("image bounds differ: reference %v, actual %v; capture at matching dimensions", rb, ab)
	}
	if region.Empty() || !region.In(rb) {
		return report, nil, fmt.Errorf("comparison region %v is empty or outside image bounds %v", region, rb)
	}
	diff := image.NewRGBA(image.Rect(0, 0, region.Dx(), region.Dy()))
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			r := color.NRGBAModel.Convert(reference.At(x, y)).(color.NRGBA)
			a := color.NRGBAModel.Convert(actual.At(x, y)).(color.NRGBA)
			report.ComparedPixels++
			if r != a {
				report.DifferentPixels++
				diff.Set(x-region.Min.X, y-region.Min.Y, color.RGBA{255, 40, 100, 255})
			} else {
				diff.Set(x-region.Min.X, y-region.Min.Y, color.RGBA{a.R / 3, a.G / 3, a.B / 3, 255})
			}
		}
	}
	return report, diff, nil
}

func load(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func parseRegion(text string) (image.Rectangle, error) {
	var x, y, w, h int
	if _, err := fmt.Sscanf(text, "%d,%d,%d,%d", &x, &y, &w, &h); err != nil {
		return image.Rectangle{}, fmt.Errorf("region: %w", err)
	}
	if w <= 0 || h <= 0 {
		return image.Rectangle{}, fmt.Errorf("region dimensions must be positive: %dx%d", w, h)
	}
	return image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+w, y+h)}, nil
}

func run() error {
	referencePath := flag.String("reference", "", "preserved reference PNG")
	actualPath := flag.String("actual", "", "current app PNG")
	regionText := flag.String("region", "", "optional x,y,width,height; defaults to full image")
	output := flag.String("out", "", "optional diff PNG path")
	flag.Parse()
	reference, err := load(*referencePath)
	if err != nil {
		return fmt.Errorf("reference: %w", err)
	}
	actual, err := load(*actualPath)
	if err != nil {
		return fmt.Errorf("actual: %w", err)
	}
	region := reference.Bounds()
	if *regionText != "" {
		region, err = parseRegion(*regionText)
		if err != nil {
			return err
		}
	}
	report, diff, err := compare(reference, actual, region)
	if encodeErr := json.NewEncoder(os.Stdout).Encode(report); encodeErr != nil {
		return encodeErr
	}
	if err != nil {
		return err
	}
	if *output != "" {
		f, err := os.Create(*output)
		if err != nil {
			return err
		}
		err = png.Encode(f, diff)
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	if report.DifferentPixels != 0 {
		return fmt.Errorf("visual differences remain: %d of %d pixels", report.DifferentPixels, report.ComparedPixels)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
