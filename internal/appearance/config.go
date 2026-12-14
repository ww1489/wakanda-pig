// Package appearance is the appearance model of Wakanda PiG: the theme that
// MiniMax Code copies and imports, the values it supports, and the
// preferences and wallpaper copies saved in the configuration directory.
// It has no interface code.
package appearance

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Config is version 1 of the MiniMax Code theme. Its JSON form is the
// exchange format, so field names and order are fixed.
type Config struct {
	Version     int        `json:"version"`
	Theme       Mode       `json:"theme"`
	ThemePackID string     `json:"themePackId"`
	Options     Options    `json:"appearance"`
	Typography  Typography `json:"typography"`
}

// Mode chooses the light or dark scheme, or follows the system.
type Mode string

const (
	ModeLight  Mode = "light"
	ModeDark   Mode = "dark"
	ModeSystem Mode = "system"
)

// Density sets the spacing of the interface.
type Density string

const (
	DensityComfortable Density = "comfortable"
	DensityCompact     Density = "compact"
)

type Options struct {
	UIFontFamily     string       `json:"uiFontFamily"`
	CodeFontFamily   string       `json:"codeFontFamily"`
	UIFontWeight     string       `json:"uiFontWeight"`
	CodeFontWeight   string       `json:"codeFontWeight"`
	Density          Density      `json:"density"`
	ChatContentWidth ContentWidth `json:"chatContentWidth"`
	Contrast         float64      `json:"contrast"`
	Colors           Colors       `json:"colors"`
}

type Typography struct {
	UIBaseFontSize int `json:"uiBaseFontSize"`
	CodeFontSize   int `json:"codeFontSize"`
}

// Colors holds separate overrides for the light and dark schemes.
type Colors struct {
	Light ColorOverrides `json:"light"`
	Dark  ColorOverrides `json:"dark"`
}

// Scheme returns the overrides of the dark or light scheme.
func (c *Colors) Scheme(dark bool) *ColorOverrides {
	if dark {
		return &c.Dark
	}
	return &c.Light
}

// ColorOverrides replace the theme pack's colors with #RRGGBB values.
// An empty value keeps the pack's color and is written as null. Version 1
// has no opacity, so the color editor offers none.
type ColorOverrides struct {
	Accent     string `json:"accent"`
	Background string `json:"background"`
	Foreground string `json:"foreground"`
}

func (c ColorOverrides) MarshalJSON() ([]byte, error) {
	null := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	return json.Marshal(struct {
		Accent     *string `json:"accent"`
		Background *string `json:"background"`
		Foreground *string `json:"foreground"`
	}{null(c.Accent), null(c.Background), null(c.Foreground)})
}

// ContentWidth is the conversation width from 0, the standard column, to
// 100, the full window. MiniMax Code writes 0 as "standard".
type ContentWidth float64

func (w ContentWidth) MarshalJSON() ([]byte, error) {
	if w == 0 {
		return []byte(`"standard"`), nil
	}
	return json.Marshal(float64(w))
}

func (w *ContentWidth) UnmarshalJSON(b []byte) error {
	var preset string
	if json.Unmarshal(b, &preset) == nil {
		switch preset {
		case "standard":
			*w = 0
		case "wide", "full":
			*w = 100
		default:
			return fmt.Errorf("unknown chatContentWidth %q", preset)
		}
		return nil
	}
	var n float64
	if err := json.Unmarshal(b, &n); err != nil {
		return errors.New("chatContentWidth must be a number or a width preset")
	}
	*w = ContentWidth(n)
	return nil
}

// Default is the theme MiniMax Code starts with.
func Default() Config {
	return Config{
		Version:     1,
		Theme:       ModeSystem,
		ThemePackID: ThemePacks[0].ID,
		Options: Options{
			UIFontFamily: UIFonts[0].ID, CodeFontFamily: CodeFonts[0].ID,
			UIFontWeight: "theme", CodeFontWeight: "theme",
			Density: DensityComfortable, Contrast: 50,
		},
		Typography: Typography{UIBaseFontSize: 14, CodeFontSize: 12},
	}
}

// ParseColor accepts #RGB or #RRGGBB in either case and returns #RRGGBB in
// upper case. The empty string, which keeps the pack's color, is returned
// unchanged.
func ParseColor(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	if (len(s) != 4 && len(s) != 7) || s[0] != '#' || strings.Trim(s[1:], "0123456789abcdefABCDEF") != "" {
		return "", fmt.Errorf("invalid color %q: expected #RGB or #RRGGBB", s)
	}
	if len(s) == 4 {
		s = string([]byte{'#', s[1], s[1], s[2], s[2], s[3], s[3]})
	}
	return strings.ToUpper(s), nil
}

func percent(n float64) bool { return n >= 0 && n <= 100 }

func fontSize(n int) bool { return n >= 10 && n <= 24 }

// normalized checks c against the supported values and returns it with
// every color in #RRGGBB form.
func (c Config) normalized() (Config, error) {
	o := c.Options
	switch {
	case c.Version != 1:
		return Config{}, fmt.Errorf("unsupported appearance version %d", c.Version)
	case !slices.Contains([]Mode{ModeLight, ModeDark, ModeSystem}, c.Theme):
		return Config{}, fmt.Errorf("unknown theme %q", c.Theme)
	case !slices.ContainsFunc(ThemePacks, func(p ThemePack) bool { return p.ID == c.ThemePackID }):
		return Config{}, fmt.Errorf("unknown themePackId %q", c.ThemePackID)
	case !hasFont(UIFonts, o.UIFontFamily):
		return Config{}, fmt.Errorf("unknown uiFontFamily %q", o.UIFontFamily)
	case !hasFont(CodeFonts, o.CodeFontFamily):
		return Config{}, fmt.Errorf("unknown codeFontFamily %q", o.CodeFontFamily)
	case !validWeight(o.UIFontWeight) || !validWeight(o.CodeFontWeight):
		return Config{}, errors.New("unsupported font weight")
	case o.Density != DensityComfortable && o.Density != DensityCompact:
		return Config{}, fmt.Errorf("unknown density %q", o.Density)
	case !percent(float64(o.ChatContentWidth)) || !percent(o.Contrast):
		return Config{}, errors.New("chatContentWidth and contrast must be between 0 and 100")
	case !fontSize(c.Typography.UIBaseFontSize) || !fontSize(c.Typography.CodeFontSize):
		return Config{}, errors.New("font sizes must be between 10 and 24")
	}
	for _, color := range []*string{
		&o.Colors.Light.Accent, &o.Colors.Light.Background, &o.Colors.Light.Foreground,
		&o.Colors.Dark.Accent, &o.Colors.Dark.Background, &o.Colors.Dark.Foreground,
	} {
		var err error
		if *color, err = ParseColor(*color); err != nil {
			return Config{}, err
		}
	}
	c.Options = o
	return c, nil
}
