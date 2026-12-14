package workbench

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/appearance"
)

// openSettings opens settings with their shortcut in a window tall enough
// for the whole appearance page.
func openSettings(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Resize(1400, 1600)
	tt.Key(ui.Cmd, ui.KeyComma)
	if _, ok := tt.Find("设置页面标题"); !ok {
		t.Fatal("Ctrl+, did not open settings")
	}
}

func isDark(c color.RGBA) bool  { return c.R < 50 && c.G < 50 && c.B < 50 }
func isLight(c color.RGBA) bool { return c.R > 240 && c.G > 240 && c.B > 240 }

func TestSettingsOpenFromAccountMenuAndKeepDraft(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "任务输入")
	tt.Type("保留设置前的输入")
	click(t, tt, "账户 goking")
	if !tt.HasExactText("设置") || !tt.HasExactText("Ctrl+,") {
		t.Fatal("account menu is missing its settings entry or shortcut")
	}
	click(t, tt, "设置")
	if _, ok := tt.Find("设置页面标题"); !ok {
		t.Fatal("the account menu entry did not open settings")
	}
	click(t, tt, "返回应用")
	if draft, _ := tt.AccessNamed("任务输入"); draft.Value != "保留设置前的输入" {
		t.Fatal("opening settings discarded the draft")
	}
	openSettings(t, tt)
}

func TestAppearanceAppliesToHomeAndFollowsSystem(t *testing.T) {
	_, tt := setup(t)
	home := func() color.RGBA {
		t.Helper()
		click(t, tt, "返回应用")
		return tt.Image().RGBAAt(1300, 200)
	}
	openSettings(t, tt)
	click(t, tt, "深色模式")
	if got := home(); !isDark(got) {
		t.Fatalf("home did not follow the dark setting: %v", got)
	}
	openSettings(t, tt)
	click(t, tt, "跟随系统")
	home()
	tt.SetDark(false)
	if got := tt.Image().RGBAAt(1300, 200); !isLight(got) {
		t.Fatalf("home ignored the system light appearance: %v", got)
	}
	tt.SetDark(true)
	if got := tt.Image().RGBAAt(1300, 200); !isDark(got) {
		t.Fatalf("home ignored the system dark appearance: %v", got)
	}
	openSettings(t, tt)
	click(t, tt, "浅色模式")
	if got := home(); !isLight(got) {
		t.Fatalf("explicit light mode followed the system dark appearance: %v", got)
	}
	if reads := tt.Untracked(); len(reads) != 0 {
		t.Errorf("untracked reads: %v", reads)
	}
}

func TestConversationWidthWidensComposer(t *testing.T) {
	_, tt := setup(t)
	tt.Resize(1400, 1600)
	before, ok := tt.Find("任务编辑框")
	if !ok {
		t.Fatal("composer is missing")
	}
	openSettings(t, tt)
	click(t, tt, "对话宽度")
	tt.Key(0, ui.KeyEnd)
	click(t, tt, "返回应用")
	if after, _ := tt.Find("任务编辑框"); after.W <= before.W {
		t.Fatalf("conversation width did not grow at the same window size: %v -> %v", before.W, after.W)
	}
}

func TestSavedWallpaperShowsBehindHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WAKANDA_PIG_CONFIG_DIR", dir)
	pink := color.RGBA{232, 131, 150, 255}
	img := image.NewRGBA(image.Rect(0, 0, 1024, 576))
	draw.Draw(img, img.Bounds(), image.NewUniform(pink), image.Point{}, draw.Src)
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "wallpaper.png")
	if err := os.WriteFile(source, data.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := appearance.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetWallpaper(source, data.Bytes()); err != nil {
		t.Fatal(err)
	}
	wb, tt := setup(t)
	wb.Load()
	tt.Frame()
	if got := tt.Image().RGBAAt(1300, 200); got != pink {
		t.Fatalf("the saved wallpaper does not render behind the home view: %v", got)
	}
}

func TestUnreadablePreferencesOpenWithNotice(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WAKANDA_PIG_CONFIG_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "appearance.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	wb, tt := setup(t)
	wb.Load()
	tt.Frame()
	if !tt.HasText("外观配置无法读取") {
		t.Fatal("unreadable preferences opened without telling the user")
	}
}
