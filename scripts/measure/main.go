// Command measure prints where a screenshot has ink inside a rectangle: the
// runs of rows that differ from the background, and the horizontal extent of
// each run. It locates text lines, icons and boxes in a reference capture.
//
//	go run ./scripts/measure -in ref/minimax-home.png -rect 0,0,240,901 [-tol 24] [-cols]
package main

import (
	"flag"
	"fmt"
	"image"
	_ "image/png"
	"io"
	"log"
	"os"
)

func main() {
	in := flag.String("in", "", "PNG file")
	rect := flag.String("rect", "", "x0,y0,x1,y1")
	tol := flag.Int("tol", 24, "difference from the background that counts as ink")
	cols := flag.Bool("cols", false, "report column runs instead of row runs")
	flag.Parse()

	f, err := os.Open(*in)
	if err != nil {
		log.Fatal(err)
	}
	img, _, err := image.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	region, err := parseRect(*rect, img.Bounds())
	if err != nil {
		log.Fatal(err)
	}
	x0, y0, x1, y1 := region.Min.X, region.Min.Y, region.Max.X, region.Max.Y

	rgb := func(x, y int) (int, int, int) {
		r, g, b, _ := img.At(x, y).RGBA()
		return int(r >> 8), int(g >> 8), int(b >> 8)
	}
	bg := background(img, region)
	ink := func(x, y int) bool {
		r, g, b := rgb(x, y)
		d := abs(r-bg[0]) + abs(g-bg[1]) + abs(b-bg[2])
		return d > *tol
	}
	fmt.Printf("background #%02X%02X%02X\n", bg[0], bg[1], bg[2])

	outer, inner := [2]int{y0, y1}, [2]int{x0, x1}
	at := func(o, i int) bool { return ink(i, o) }
	if *cols {
		outer, inner = [2]int{x0, x1}, [2]int{y0, y1}
		at = func(o, i int) bool { return ink(o, i) }
	}
	start := -1
	lo, hi := 1<<30, -1
	for o := outer[0]; o <= outer[1]; o++ {
		any := false
		if o < outer[1] {
			for i := inner[0]; i < inner[1]; i++ {
				if at(o, i) {
					any = true
					lo, hi = min(lo, i), max(hi, i)
				}
			}
		}
		switch {
		case any && start < 0:
			start = o
		case !any && start >= 0:
			fmt.Printf("%4d..%-4d (h %3d)  extent %d..%d\n", start, o-1, o-start, lo, hi)
			start, lo, hi = -1, 1<<30, -1
		}
	}
}

func parseRect(text string, bounds image.Rectangle) (image.Rectangle, error) {
	var r image.Rectangle
	var extra string
	n, err := fmt.Sscanf(text, "%d,%d,%d,%d%s", &r.Min.X, &r.Min.Y, &r.Max.X, &r.Max.Y, &extra)
	if n != 4 || err != io.EOF || r.Empty() || !r.In(bounds) {
		return image.Rectangle{}, fmt.Errorf("invalid rectangle %q for image bounds %v", text, bounds)
	}
	return r, nil
}

// Ties go to the first color in top-to-bottom order in the first column.
func background(img image.Image, region image.Rectangle) [3]int {
	counts := map[[3]int]int{}
	var order [][3]int
	for y := region.Min.Y; y < region.Max.Y; y++ {
		r, g, b, _ := img.At(region.Min.X, y).RGBA()
		c := [3]int{int(r >> 8), int(g >> 8), int(b >> 8)}
		if counts[c] == 0 {
			order = append(order, c)
		}
		counts[c]++
	}
	bg := order[0]
	for _, c := range order[1:] {
		if counts[c] > counts[bg] {
			bg = c
		}
	}
	return bg
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
