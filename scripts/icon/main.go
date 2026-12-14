package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
)

type sprite struct {
	Rows    []string          `json:"rows"`
	Palette map[string]string `json:"palette"`
}

func render(s sprite, size int) (*image.NRGBA, error) {
	if len(s.Rows) != 14 || size < 16 || size%16 != 0 {
		return nil, fmt.Errorf("expected 16x14 sprite and a square size divisible by 16")
	}
	palette := make(map[byte]color.NRGBA, len(s.Palette))
	for symbol, hex := range s.Palette {
		if len(symbol) != 1 || len(hex) != 7 || hex[0] != '#' {
			return nil, fmt.Errorf("invalid palette entry %q: %q", symbol, hex)
		}
		var r, g, b uint8
		if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
			return nil, err
		}
		palette[symbol[0]] = color.NRGBA{r, g, b, 255}
	}
	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := size / 16
	for y, row := range s.Rows {
		if len(row) != 16 {
			return nil, fmt.Errorf("row %d has %d pixels, expected 16", y, len(row))
		}
		for x := range len(row) {
			if row[x] == '.' {
				continue
			}
			c, ok := palette[row[x]]
			if !ok {
				return nil, fmt.Errorf("unknown pixel symbol %q", row[x])
			}
			r := image.Rect(x*scale, (y+1)*scale, (x+1)*scale, (y+2)*scale)
			draw.Draw(out, r, image.NewUniform(c), image.Point{}, draw.Src)
		}
	}
	return out, nil
}

func run() error {
	source := flag.String("source", "internal/assets/pig.json", "PiG pixel-art source")
	output := flag.String("out", "internal/assets/icon.png", "generated square application icon")
	flag.Parse()
	data, err := os.ReadFile(*source)
	if err != nil {
		return err
	}
	var s sprite
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	img, err := render(s, 1024)
	if err != nil {
		return err
	}
	f, err := os.Create(*output)
	if err != nil {
		return err
	}
	encodeErr := png.Encode(f, img)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	fmt.Printf("Generated %s: 1024x1024, original PiG pink pixels on transparent background\n", *output)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
