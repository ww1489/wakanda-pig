// Package assets holds the product name and the images compiled into
// Wakanda PiG.
package assets

import (
	_ "embed"

	"github.com/egoist/mygo/ui"
)

// AppName is the product name: the window title and the logo's label.
const AppName = "Wakanda PiG"

// iconPNG is the application icon, generated from pig.json. mygo.json
// packages the same file as the executable icon.
//
//go:generate go run ../../scripts/icon -source pig.json -out icon.png
//go:embed icon.png
var iconPNG []byte

//go:embed bunny-avatar.png
var bunnyPNG []byte

var (
	// Logo is the application icon drawn with hard pixel edges, as the
	// pixel art it is.
	Logo = mustBitmap(iconPNG).Pixelated()
	// BunnyAvatar is the avatar of MiniMax Code's Bunny entry.
	BunnyAvatar = mustBitmap(bunnyPNG)
)

func mustBitmap(data []byte) *ui.Bitmap {
	bitmap, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return bitmap
}
