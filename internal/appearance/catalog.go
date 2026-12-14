package appearance

import (
	"slices"
	"strconv"
)

// Palette is one scheme of a theme pack, in #RRGGBB.
type Palette struct{ Background, Foreground, Accent string }

// ThemePack is a preset that MiniMax Code identifies by ID.
type ThemePack struct {
	ID, Label   string
	Light, Dark Palette
}

// ThemePacks lists the presets in picker order. The first is the default.
var ThemePacks = []ThemePack{
	{"mcode-default", "默认", Palette{"#FFFFFF", "#171717", "#0099FF"}, Palette{"#171717", "#EDEDED", "#0099FF"}},
	{"codex-graphite", "石墨灰", Palette{"#F7F7F5", "#20201F", "#444444"}, Palette{"#1E1F20", "#E4E4E2", "#B8B8B4"}},
	{"warm-terracotta", "暖陶", Palette{"#FAF9F5", "#2F2B28", "#DE7659"}, Palette{"#24201D", "#E9DFD3", "#E79A7D"}},
}

// Font is a font choice and the Windows font stack that renders it.
// Uninstalled fonts fall back to the next entry of the stack.
type Font struct{ ID, Label, Stack string }

// UIFonts and CodeFonts list the font choices in picker order. The first
// entry of each is the default.
var (
	UIFonts = []Font{
		{"theme", "跟随主题", "Microsoft YaHei UI"},
		{"system", "系统默认", "Segoe UI, Microsoft YaHei UI"},
		{"humanist", "Avenir", "Avenir Next, Avenir, Trebuchet MS, Microsoft YaHei UI"},
		{"serif", "Charter", "Charter, Cambria, Microsoft YaHei UI"},
	}
	CodeFonts = []Font{
		{"theme", "跟随主题", "Consolas, monospace"},
		{"system", "系统等宽", "Consolas, monospace"},
		{"menlo", "Menlo", "Menlo, Consolas, monospace"},
		{"jetbrains-mono", "JetBrains Mono", "JetBrains Mono, Cascadia Code, Consolas, monospace"},
	}
)

func hasFont(fonts []Font, id string) bool {
	return slices.ContainsFunc(fonts, func(f Font) bool { return f.ID == id })
}

func font(fonts []Font, id string) Font {
	if i := slices.IndexFunc(fonts, func(f Font) bool { return f.ID == id }); i >= 0 {
		return fonts[i]
	}
	return fonts[0]
}

// UIFont returns the interface font choice. An unknown ID gives the default.
func (o Options) UIFont() Font { return font(UIFonts, o.UIFontFamily) }

// CodeFont returns the code font choice. An unknown ID gives the default.
func (o Options) CodeFont() Font { return font(CodeFonts, o.CodeFontFamily) }

// namedWeights are the weight names MiniMax Code writes, as CSS weights.
var namedWeights = map[string]int{"theme": 400, "normal": 400, "medium": 500, "semibold": 600, "bold": 700}

// FontWeight returns the CSS weight of a uiFontWeight or codeFontWeight
// value: a weight name or a number from 1 to 1000. Other values report
// false and weight 400.
func FontWeight(v string) (int, bool) {
	if w, ok := namedWeights[v]; ok {
		return w, true
	}
	if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 1000 && strconv.Itoa(n) == v {
		return n, true
	}
	return 400, false
}

func validWeight(v string) bool {
	_, ok := FontWeight(v)
	return ok
}

// Palette returns the light or dark scheme: the theme pack's colors with
// the overrides of that scheme applied.
func (c Config) Palette(dark bool) Palette {
	pack := ThemePacks[max(0, slices.IndexFunc(ThemePacks, func(p ThemePack) bool { return p.ID == c.ThemePackID }))]
	p, o := pack.Light, c.Options.Colors.Light
	if dark {
		p, o = pack.Dark, c.Options.Colors.Dark
	}
	if o.Background != "" {
		p.Background = o.Background
	}
	if o.Foreground != "" {
		p.Foreground = o.Foreground
	}
	if o.Accent != "" {
		p.Accent = o.Accent
	}
	return p
}
