package settings

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/appearance"
)

func noWindow() *mygo.Window { return nil }

// failingStore returns a persistent store whose saves fail, because its
// preferences file is a directory.
func failingStore(t *testing.T) *appearance.Store {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "appearance.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	store, _ := appearance.Open(dir)
	return store
}

// writePNG writes a 1024×576 image, the smallest wallpaper, of one color.
func writePNG(t *testing.T, path string, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1024, 576))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	return path
}

// settle runs the work posted to the window until no wallpaper choice is
// pending.
func settle(t *testing.T, tt *ui.Tester, ap *Appearance) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); ap.busy.Peek(); {
		if time.Now().After(deadline) {
			t.Fatal("the wallpaper choice did not finish")
		}
		time.Sleep(5 * time.Millisecond)
		tt.Frame()
	}
}

func TestControlsApplyAndPersist(t *testing.T) {
	t.Setenv("WAKANDA_PIG_CONFIG_DIR", t.TempDir())
	st, tt := setup(t)
	st.Appearance.Load()
	click(t, tt, "UI 字号")
	click(t, tt, "大号")
	click(t, tt, "代码字体")
	click(t, tt, "JetBrains Mono")
	click(t, tt, "代码字号")
	click(t, tt, "超大号")
	click(t, tt, "对话宽度")
	tt.Key(0, ui.KeyEnd)
	click(t, tt, "页面对比度")
	tt.Key(0, ui.KeyEnd)
	config := st.Appearance.config.Peek()
	if config.Typography.UIBaseFontSize != 15 || config.Typography.CodeFontSize != 17 || config.Options.CodeFontFamily != "jetbrains-mono" || config.Options.ChatContentWidth != 100 || config.Options.Contrast != 100 {
		t.Fatalf("appearance controls did not update all fields: %+v", config)
	}
	if !tt.HasText("已应用并保存") {
		t.Fatal("a persistent change did not report that it was saved")
	}
	restarted := New(noWindow)
	if warning := restarted.Appearance.Load(); warning != "" || restarted.Appearance.config.Peek() != config {
		t.Fatalf("appearance changes were not restored after a restart: %q", warning)
	}
	if nativeTheme(config, false).FontSize != 15 {
		t.Fatal("UI font size is not applied to the theme")
	}
}

func TestSessionOnlyChangesSayTheyAreNotSaved(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "深色模式")
	if tt.HasText("已应用并保存") || !tt.HasText("仅本次运行有效") {
		t.Fatal("a change kept only in memory claimed to be saved")
	}
}

func TestFailedSaveKeepsControls(t *testing.T) {
	st, tt := setup(t)
	ap := st.Appearance
	ap.use(failingStore(t))
	before := ap.config.Peek()
	click(t, tt, "页面对比度")
	tt.Key(0, ui.KeyEnd)
	if slider, _ := tt.AccessByRole(ui.RoleSlider, "页面对比度"); slider.Now != 50 {
		t.Fatalf("failed save left contrast control at %v", slider.Now)
	}
	if ap.config.Peek() != before || !tt.HasText("外观设置未保存") {
		t.Fatal("save failure did not preserve committed settings and show its error")
	}
	click(t, tt, "背景色")
	click(t, tt, "切换颜色格式")
	click(t, tt, "Hex")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("#203040")
	tt.Key(0, ui.KeyEnter)
	if field, _ := tt.AccessNamed("Hex"); field.Value != "#FFFFFF" {
		t.Fatalf("failed save left Hex input at %q", field.Value)
	}
	click(t, tt, "切换颜色格式")
	click(t, tt, "红")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("20")
	tt.Key(0, ui.KeyEnter)
	if field, _ := tt.AccessNamed("红"); field.Value != "255" {
		t.Fatalf("failed save left red channel at %q", field.Value)
	}
	click(t, tt, "饱和度与亮度")
	tt.Key(0, ui.KeyRight)
	if plane, _ := tt.AccessNamed("饱和度与亮度"); plane.Value != "0%, 100%" {
		t.Fatalf("rejected plane edit: %q", plane.Value)
	}
	if ap.config.Peek() != before {
		t.Fatal("failed color save changed committed settings")
	}
}

func TestColorEditorAppliesAndRejectsInvalidHex(t *testing.T) {
	st, tt := setup(t)
	background := func() string { return st.Appearance.config.Peek().Options.Colors.Light.Background }
	click(t, tt, "浅色模式")
	click(t, tt, "背景色")
	if tt.HasExactText("Opacity") || tt.HasExactText("不透明度") {
		t.Fatal("RGB theme editor must not offer unsavable opacity")
	}
	click(t, tt, "切换颜色格式")
	click(t, tt, "Hex")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("#203040")
	tt.Key(0, ui.KeyEnter)
	if background() != "#203040" {
		t.Fatal("Hex color did not update theme configuration")
	}
	click(t, tt, "切换颜色格式")
	for name, value := range map[string]string{"红": "32", "绿": "48", "蓝": "64"} {
		if field, _ := tt.AccessNamed(name); field.Value != value {
			t.Errorf("%s field = %q, want %q", name, field.Value, value)
		}
	}
	click(t, tt, "红")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("256")
	if background() != "#203040" {
		t.Fatal("invalid RGB component was accepted")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("255")
	tt.Key(0, ui.KeyEnter)
	if background() != "#FF3040" {
		t.Fatal("RGB input did not update the active theme")
	}
	click(t, tt, "切换颜色格式")
	click(t, tt, "Hex")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("#12345678")
	if !tt.HasText("请输入 #RGB") || background() != "#FF3040" {
		t.Fatal("an alpha-bearing Hex was accepted")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("#nothex")
	if !tt.HasText("请输入 #RGB") || background() != "#FF3040" {
		t.Fatal("invalid Hex changed the theme or omitted validation")
	}
	tt.Key(0, ui.KeyEscape)
	if got := tt.Image().RGBAAt(1300, 200); got != (color.RGBA{255, 48, 64, 255}) {
		t.Fatalf("RGB edit did not render: %v", got)
	}
	click(t, tt, "重置背景色")
	if background() != "" {
		t.Fatal("reset did not clear custom RGB color")
	}
	if reads := tt.Untracked(); len(reads) != 0 {
		t.Errorf("untracked color editor reads: %v", reads)
	}
}

func TestThemeCopyImportAndInvalidInput(t *testing.T) {
	st, tt := setup(t)
	ap := st.Appearance
	click(t, tt, "主题预设")
	click(t, tt, "暖陶")
	click(t, tt, "复制主题")
	copied := tt.Clipboard()
	config, err := appearance.Parse(copied)
	if err != nil || config.ThemePackID != "warm-terracotta" {
		t.Fatalf("copy theme did not write compatible data: %v, %q", err, copied)
	}
	click(t, tt, "导入")
	click(t, tt, "主题配置")
	tt.Type(appearance.Prefix + `{"version":99}`)
	click(t, tt, "导入")
	if !tt.HasText("导入失败") || ap.config.Peek() != config {
		t.Fatal("invalid import changed appearance or hid the error")
	}
	click(t, tt, "主题配置")
	tt.Key(ui.Cmd, ui.KeyA)
	config.Theme = appearance.ModeDark
	config.Options.Colors.Dark.Background = "#203040"
	encoded, err := appearance.Encode(config)
	if err != nil {
		t.Fatal(err)
	}
	tt.Type(encoded)
	click(t, tt, "导入")
	if ap.config.Peek() != config || tt.HasExactText("导入外观配置") {
		t.Fatal("valid theme import did not apply and close the dialog")
	}
	if got := tt.Image().RGBAAt(1300, 200); got != (color.RGBA{32, 48, 64, 255}) {
		t.Fatalf("imported color did not render: %v", got)
	}
	click(t, tt, "重置背景色")
	if ap.config.Peek().Options.Colors.Dark.Background != "" {
		t.Fatal("color reset did not restore the preset")
	}
	click(t, tt, "强调色预设")
	click(t, tt, "紫色")
	if ap.config.Peek().Options.Colors.Dark.Accent != "#A855F7" {
		t.Fatal("accent selection did not affect active dark scheme")
	}
}

func TestWallpaperChooseReplaceAndRemove(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WAKANDA_PIG_CONFIG_DIR", filepath.Join(dir, "preferences"))
	st, tt := setup(t)
	ap := st.Appearance
	ap.Load()
	choose := func(path string, err error) {
		t.Helper()
		ap.pickImage = func(*mygo.Window) (string, error) { return path, err }
		click(t, tt, "添加壁纸")
		settle(t, tt, ap)
	}

	picked := make(chan string)
	ap.pickImage = func(*mygo.Window) (string, error) { return <-picked, nil }
	click(t, tt, "添加壁纸")
	if button, _ := tt.AccessNamed("添加壁纸"); !button.Disabled {
		t.Fatal("the wallpaper button must stay disabled while the picker is open")
	}
	source := writePNG(t, filepath.Join(dir, "wallpaper.png"), color.RGBA{232, 131, 150, 255})
	picked <- source
	settle(t, tt, ap)
	if ap.wallpaper.Peek() == nil || ap.store.Preferences().Wallpaper == source || !tt.HasText("壁纸已应用并保存") {
		t.Fatal("the chosen wallpaper was not decoded and copied to app storage")
	}
	if !tt.HasExactText("更换壁纸") || !tt.HasExactText("移除壁纸") {
		t.Fatal("a chosen wallpaper must offer replacing and removing it")
	}
	restarted := New(noWindow)
	restarted.Appearance.Load()
	if restarted.Appearance.wallpaper.Peek() == nil {
		t.Fatal("wallpaper did not restore after a restart")
	}
	encoded, _ := appearance.Encode(ap.config.Peek())
	if strings.Contains(encoded, "wallpaper") || strings.Contains(encoded, dir) {
		t.Fatal("copied theme leaked a local wallpaper path")
	}

	shown := ap.wallpaper.Peek()
	choose("", nil)
	if ap.wallpaper.Peek() != shown {
		t.Fatal("canceling the picker changed the wallpaper")
	}
	bad := filepath.Join(dir, "invalid.png")
	if err := os.WriteFile(bad, []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	choose(bad, nil)
	if ap.wallpaper.Peek() != shown || !strings.Contains(ap.status.Peek(), "无法添加壁纸") {
		t.Fatal("invalid image replaced working wallpaper or hid the error")
	}
	choose("", errors.New("对话框不可用"))
	if !strings.Contains(ap.status.Peek(), "对话框不可用") {
		t.Fatal("a failed picker did not report its error")
	}

	click(t, tt, "移除壁纸")
	if ap.wallpaper.Peek() != nil || !tt.HasExactText("添加壁纸") {
		t.Fatal("wallpaper removal did not apply")
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatalf("removing the wallpaper touched the source image: %v", err)
	}
	restarted = New(noWindow)
	restarted.Appearance.Load()
	if restarted.Appearance.wallpaper.Peek() != nil {
		t.Fatal("wallpaper removal was not persisted")
	}
}
