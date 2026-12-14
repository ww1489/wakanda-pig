package assets

import (
	"bytes"
	"encoding/json"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestIdentityMatchesPackaging(t *testing.T) {
	root := filepath.Join("..", "..")
	data, err := os.ReadFile(filepath.Join(root, "mygo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ Name, Slug, Identifier, Icon string }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if AppName != "Wakanda PiG" {
		t.Fatalf("unexpected app name: %q", AppName)
	}
	if config.Name != AppName {
		t.Fatalf("window and packaged name must agree: %q / %q", AppName, config.Name)
	}
	if config.Slug != "wakanda-pig" || config.Identifier != "com.wakanda.pig" {
		t.Fatalf("unexpected app identity: %+v", config)
	}
	packagedIcon, err := os.ReadFile(filepath.Join(root, config.Icon))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(iconPNG, packagedIcon) {
		t.Fatal("window logo and executable icon do not use the same artwork")
	}
	icon, err := png.Decode(bytes.NewReader(iconPNG))
	if err != nil {
		t.Fatal(err)
	}
	if icon.Bounds().Dx() != 1024 || icon.Bounds().Dy() != 1024 {
		t.Fatalf("application icon must be square 1024x1024, got %v", icon.Bounds())
	}
	if got := color.NRGBAModel.Convert(icon.At(6*64, 4*64)); got != (color.NRGBA{0xff, 0xa8, 0xb7, 255}) {
		t.Fatalf("icon does not contain PiG's original pink body color: %v", got)
	}
}
