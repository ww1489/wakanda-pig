package settings

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestThemePackPickerUsesHorizontalPreviews(t *testing.T) {
	st, tt := setup(t)
	click(t, tt, "主题预设")
	panel, ok := tt.Find("主题预设选项")
	if !ok || panel.W < 260 || panel.W > 290 || panel.H > 90 {
		t.Fatalf("theme previews must share a compact horizontal panel: %+v", panel)
	}
	var previous ui.Rect
	for i, label := range []string{"默认", "石墨灰", "暖陶"} {
		r, ok := tt.Find(label)
		if !ok || r.W < 80 || r.W > 90 || r.H < 50 {
			t.Fatalf("theme %s must have a preview card: %+v", label, r)
		}
		if i > 0 && (r.Y != previous.Y || r.X < previous.X+previous.W) {
			t.Errorf("theme %s is not beside the previous preview: previous=%+v current=%+v", label, previous, r)
		}
		previous = r
	}
	if !tt.Checked("默认") {
		t.Fatal("the current theme preview must be selected")
	}
	click(t, tt, "石墨灰")
	if st.Appearance.config.Peek().ThemePackID != "codex-graphite" || tt.HasExactText("主题预设选项") {
		t.Fatal("choosing a preview must apply its theme and close the popup")
	}
	click(t, tt, "主题预设")
	if !tt.Checked("石墨灰") {
		t.Fatal("reopening the picker lost the selected theme")
	}
}

func TestThemePackAppliesOverCustomColors(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "导入")
	click(t, tt, "主题配置")
	tt.Type(`{"theme":"light","appearance":{"contrast":45,"colors":{
		"light":{"background":"#FCFCFC","foreground":"#112233","accent":"#A855F7"},
		"dark":{"background":"#203040"}}}}`)
	click(t, tt, "导入")
	if got := tt.Image().RGBAAt(1300, 200); got != (color.RGBA{252, 252, 252, 255}) {
		t.Fatalf("custom background was not applied: %v", got)
	}

	for _, preset := range []struct{ name, background, foreground string }{
		{"石墨灰", "#F7F7F5", "#20201F"},
		{"暖陶", "#FAF9F5", "#2F2B28"},
		{"默认", "#FFFFFF", "#171717"},
	} {
		click(t, tt, "主题预设")
		click(t, tt, preset.name)
		bg, _ := tt.AccessByRole(ui.RoleColorWell, "背景色")
		fg, _ := tt.AccessByRole(ui.RoleColorWell, "前景色")
		if bg.Value != preset.background || fg.Value != preset.foreground {
			t.Errorf("%s: got %s/%s, want %s/%s", preset.name, bg.Value, fg.Value, preset.background, preset.foreground)
		}
	}
	click(t, tt, "强调色预设")
	if !tt.Checked("默认") {
		t.Error("custom accent still overrides the theme")
	}
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "深色模式")
	if bg, _ := tt.AccessByRole(ui.RoleColorWell, "背景色"); bg.Value != "#171717" {
		t.Errorf("dark background = %s, want #171717", bg.Value)
	}
	if contrast, _ := tt.AccessByRole(ui.RoleSlider, "页面对比度"); contrast.Now != 45 {
		t.Errorf("theme selection changed contrast to %v", contrast.Now)
	}
}

func TestFontChoicesUseCompactSelectedRows(t *testing.T) {
	st, tt := setup(t)
	click(t, tt, "UI 字体")
	panel, ok := tt.Find("UI 字体选项")
	if !ok || panel.W < 70 || panel.W > 130 {
		t.Fatalf("UI font menu should fit its labels without a checkmark gutter: %+v", panel)
	}
	for _, label := range []string{"跟随主题", "系统默认", "Avenir", "Charter"} {
		if !tt.HasExactText(label) {
			t.Errorf("font choice %s is missing", label)
		}
	}
	if !tt.Checked("跟随主题") {
		t.Fatal("the current font must be selected on opening")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if st.Appearance.config.Peek().Options.UIFontFamily != "system" || tt.HasExactText("UI 字体选项") {
		t.Fatal("keyboard selection did not apply the next font and dismiss the menu")
	}
}

func TestFontChoiceRejectsFailedSave(t *testing.T) {
	st, tt := setup(t)
	st.Appearance.use(failingStore(t))
	click(t, tt, "UI 字体")
	click(t, tt, "Charter")
	if st.Appearance.config.Peek().Options.UIFontFamily != "theme" || !tt.HasText("外观设置未保存") {
		t.Fatal("failed font save changed the committed choice or hid its error")
	}
	click(t, tt, "UI 字体")
	if !tt.Checked("跟随主题") || tt.Checked("Charter") {
		t.Fatal("failed font save left the rejected choice selected")
	}
}

func TestCustomAccentAndPresetMenuAreExclusive(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "强调色预设")
	click(t, tt, "自定义")
	click(t, tt, "强调色预设")
	if !tt.HasExactText("强调色选项") || tt.HasExactText("自定义强调色颜色编辑器") {
		t.Fatal("reopening accent presets must close the custom editor")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasExactText("强调色选项") || tt.HasExactText("自定义强调色颜色编辑器") {
		t.Fatal("one Escape must dismiss the only open accent popup")
	}
}

func TestAccentMenuShowsSwatchesAndCustomEditor(t *testing.T) {
	st, tt := setup(t)
	if tt.HasExactText("自定义强调色") {
		t.Fatal("custom accent must be inside the menu, not a second control beside it")
	}
	click(t, tt, "强调色预设")
	for _, tc := range []struct {
		label string
		color color.RGBA
	}{
		{"蓝色", color.RGBA{0, 153, 255, 255}},
		{"青色", color.RGBA{0, 168, 168, 255}},
		{"绿色", color.RGBA{16, 185, 129, 255}},
		{"黄色", color.RGBA{234, 179, 8, 255}},
		{"橙色", color.RGBA{249, 115, 22, 255}},
		{"紫色", color.RGBA{168, 85, 247, 255}},
	} {
		r, ok := tt.Find(tc.label)
		if !ok {
			t.Fatalf("missing accent choice %s", tc.label)
		}
		if got := tt.Image().RGBAAt(int(r.X+20), int(r.Y+r.H/2)); got != tc.color {
			t.Errorf("accent %s has no correctly colored swatch: got %v, want %v", tc.label, got, tc.color)
		}
	}
	click(t, tt, "紫色")
	if st.Appearance.config.Peek().Options.Colors.Light.Accent != "#A855F7" {
		t.Fatal("accent choice did not update the active scheme")
	}
	click(t, tt, "强调色预设")
	click(t, tt, "自定义")
	if !tt.HasExactText("自定义强调色颜色编辑器") || tt.HasExactText("强调色选项") {
		t.Fatal("custom accent must replace the menu with the RGB editor")
	}
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "强调色预设")
	click(t, tt, "默认")
	if st.Appearance.config.Peek().Options.Colors.Light.Accent != "" {
		t.Fatal("default accent must clear the override")
	}
}
