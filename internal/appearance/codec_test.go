package appearance

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

func TestInstalledClientExports(t *testing.T) {
	exported := fixture(t, "minimax-appearance-default.txt")
	c, err := Parse(exported)
	if err != nil || c != Default() {
		t.Fatalf("default export import: %+v, %v", c, err)
	}
	out, err := Encode(Default())
	if err != nil || out != exported {
		t.Fatalf("default export differs from MiniMax Code: %q, %v", out, err)
	}
	again, err := Parse(strings.TrimPrefix(out, "mcode-appearance-v1:"))
	if err != nil || again != c {
		t.Fatalf("bare JSON: %+v, %v", again, err)
	}

	exported = fixture(t, "minimax-appearance-nondefault.txt")
	want := Default()
	want.ThemePackID = "warm-terracotta"
	want.Options.UIFontFamily = "humanist"
	want.Options.CodeFontFamily = "jetbrains-mono"
	want.Options.ChatContentWidth = 52
	want.Typography = Typography{UIBaseFontSize: 15, CodeFontSize: 17}
	got, err := Parse(exported)
	if err != nil || got != want {
		t.Fatalf("nondefault import: %+v, %v", got, err)
	}
	if out, err := Encode(got); err != nil || out != exported {
		t.Fatalf("nondefault export: %q, %v", out, err)
	}
}

func TestPartialColorsAndWidth(t *testing.T) {
	c, err := Parse(`{"appearance":{"codeFontWeight":"550","colors":{"dark":{"accent":"#aB3","foreground":"#fedCBA","background":null}}}}`)
	want := Default()
	want.Options.CodeFontWeight = "550"
	want.Options.Colors.Dark = ColorOverrides{Accent: "#AABB33", Foreground: "#FEDCBA"}
	if err != nil || c != want {
		t.Fatalf("partial: %+v, %v", c, err)
	}
	c.Options.Colors.Dark.Accent = "#ab3"
	out, err := Encode(c)
	if err != nil || !strings.Contains(out, `"dark":{"accent":"#AABB33","background":null,"foreground":"#FEDCBA"}`) {
		t.Fatalf("colors: %s, %v", out, err)
	}
	if c.Options.Colors.Dark.Accent != "#ab3" {
		t.Fatal("encoding mutated the config")
	}
	for text, width := range map[string]ContentWidth{`"standard"`: 0, `"wide"`: 100, `"full"`: 100, "0": 0, "52.5": 52.5, "100": 100} {
		c, err := Parse(`{"appearance":{"chatContentWidth":` + text + `}}`)
		if err != nil || c.Options.ChatContentWidth != width {
			t.Errorf("width %s: %v, %v", text, c.Options.ChatContentWidth, err)
		}
	}
}

func TestRejectsInvalidImports(t *testing.T) {
	for _, s := range []string{
		"", `{`, `null`, `[]`, `{} {}`, `mcode-appearance-v2:{}`, "{\"theme\":\"dark\xff\"}",
		`{"version":2}`, `{"version":null}`, `{"theme":"auto"}`, `{"themePackId":"missing"}`, `{"typo":1}`,
		`{"appearance":null}`, `{"appearance":{"uiFontFamily":"menlo"}}`, `{"appearance":{"codeFontFamily":"serif"}}`,
		`{"appearance":{"density":"dense"}}`, `{"appearance":{"uiFontWeight":"1001"}}`, `{"appearance":{"codeFontWeight":"-1"}}`,
		`{"appearance":{"chatContentWidth":101}}`, `{"appearance":{"chatContentWidth":"52"}}`, `{"appearance":{"chatContentWidth":null}}`,
		`{"appearance":{"contrast":-1}}`, `{"appearance":{"contrast":null}}`, `{"appearance":{"colors":null}}`,
		`{"typography":{"uiBaseFontSize":9}}`, `{"typography":{"codeFontSize":25}}`,
		`{"appearance":{"colors":{"dark":{"accent":"#1234"}}}}`, `{"appearance":{"colors":{"light":{"background":"#12x"}}}}`,
		`{"appearance":{"colors":{"light":{"fg":null}}}}`, `{"accent":null}`,
		// A lenient decoder would keep one of the duplicates or match the
		// wrong case, so the import would not say what was applied.
		`{"theme":null,"theme":"dark"}`, `{"theme":"dark","theme":"light"}`, `{"THEME":"dark"}`,
		`{"appearance":{"colors":{"light":{"Accent":null}}}}`,
		strings.Repeat(" ", 65536) + "{}",
	} {
		if _, err := Parse(s); err == nil {
			t.Errorf("accepted %.128q", s)
		}
	}
	for _, n := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -0.5, 100.1} {
		c := Default()
		c.Options.Contrast = n
		if _, err := Encode(c); err == nil {
			t.Errorf("encoded contrast %v", n)
		}
		c = Default()
		c.Options.ChatContentWidth = ContentWidth(n)
		if _, err := Encode(c); err == nil {
			t.Errorf("encoded width %v", n)
		}
	}
}

func TestPaletteAppliesSchemeOverrides(t *testing.T) {
	c := Default()
	c.ThemePackID = "codex-graphite"
	c.Options.Colors.Dark.Background = "#203040"
	if got := c.Palette(false); got != (Palette{"#F7F7F5", "#20201F", "#444444"}) {
		t.Errorf("light palette: %+v", got)
	}
	if got := c.Palette(true); got != (Palette{"#203040", "#E4E4E2", "#B8B8B4"}) {
		t.Errorf("dark palette: %+v", got)
	}
}
