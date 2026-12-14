package settings

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/appearance"
)

// nativeTheme turns config into the MyGo theme of the light or dark scheme.
func nativeTheme(config appearance.Config, dark bool) *ui.Theme {
	theme := *ui.LightTheme()
	if dark {
		theme = *ui.DarkTheme()
	}
	palette := config.Palette(dark)
	theme.Background, theme.Text, theme.Accent = s.Hex(palette.Background), s.Hex(palette.Foreground), s.Hex(palette.Accent)
	contrast := float32(config.Options.Contrast / 100)
	theme.Surface = theme.Background.Mix(theme.Text, .01+.024*contrast)
	theme.SurfaceHover = theme.Background.Mix(theme.Text, .04+.066*contrast)
	theme.SurfacePressed = theme.Background.Mix(theme.Text, .075+.09*contrast)
	theme.Border = theme.Background.Mix(theme.Text, .035+.12*contrast)
	theme.TextMuted = theme.Background.Mix(theme.Text, .586)
	theme.BorderStrong = theme.Background.Mix(theme.Text, .4)
	theme.AccentHover = theme.Accent.Mix(theme.Text, .12)
	theme.AccentPressed = theme.Accent.Mix(theme.Text, .23)
	theme.AccentText = s.Hex("#FFFFFF")
	if .2126*float32(theme.Accent.R)+.7152*float32(theme.Accent.G)+.0722*float32(theme.Accent.B) > 170 {
		theme.AccentText = s.Hex("#171717")
	}
	theme.Selection = theme.Accent.Alpha(.24)
	theme.Focus = theme.Accent.Alpha(.55)
	theme.InactiveAccent = s.Color{}
	theme.FontSize = float32(config.Typography.UIBaseFontSize)
	theme.Font = config.Options.UIFont().Stack
	theme.FocusRingWidth = 1
	theme.Spacing = 4
	if config.Options.Density == appearance.DensityCompact {
		theme.Spacing = 3
	}
	return &theme
}

func fontWeight(name string) s.Weight {
	weight, _ := appearance.FontWeight(name)
	return s.Weight(weight)
}

// BindTheme installs the configured theme in the window and keeps it
// current. The window's root view calls it, so it covers every view.
func (ap *Appearance) BindTheme(c *ui.Context) {
	ui.Watch(ap.config.Get, func(config, _ appearance.Config) {
		switch config.Theme {
		case appearance.ModeLight:
			c.SetTheme(nativeTheme(config, false))
		case appearance.ModeDark:
			c.SetTheme(nativeTheme(config, true))
		default:
			c.SetThemes(nativeTheme(config, false), nativeTheme(config, true))
		}
	})
}

func colorHex(color s.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", color.R, color.G, color.B)
}
