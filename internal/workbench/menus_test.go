package workbench

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestModelMenuHierarchyAndSearch(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "选择模型")
	if !tt.HasExactText("顾问") {
		t.Fatal("model menu is missing the advisor submenu")
	}
	click(t, tt, "模型列表")
	if tt.HasExactText("顾问") {
		t.Fatal("model list must replace the overview, not open beside it")
	}
	for _, label := range []string{"模型搜索", "zh-openai", "zh-claude"} {
		if !tt.HasExactText(label) {
			t.Errorf("model list is missing %q", label)
		}
	}
	click(t, tt, "模型搜索")
	tt.Type("opus")
	if tt.HasExactText("gpt-6-astra") {
		t.Fatal("model search did not filter unrelated models")
	}
	click(t, tt, "claude-opus-5-5")
	if !tt.HasExactText("claude-opus-5-5") {
		t.Fatal("selected model is not displayed")
	}
	if tt.HasExactText("模型搜索") {
		t.Fatal("choosing a model did not dismiss the menus")
	}
}

func TestAdvisorSelectionIsIndependent(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "选择模型")
	if !tt.HasExactText("顾问") {
		t.Fatal("advisor entry is missing")
	}
	click(t, tt, "顾问")
	for _, label := range []string{"选择顾问", "建议选更强的模型", "无", "M4", "升级", "M3.1-Flash", "M3", "zh-openai"} {
		if !tt.HasExactText(label) {
			t.Errorf("advisor menu is missing %q", label)
		}
	}
	if !tt.Checked("无") {
		t.Fatal("advisor must default to none")
	}
	click(t, tt, "M3")
	if !tt.HasExactText("claude-fable-5-2") {
		t.Fatal("advisor selection changed the primary model")
	}
	click(t, tt, "选择模型")
	click(t, tt, "顾问")
	if !tt.Checked("M3") {
		t.Fatal("advisor selection was not retained")
	}
	click(t, tt, "无")
	click(t, tt, "选择模型")
	click(t, tt, "顾问")
	if !tt.Checked("无") {
		t.Fatal("advisor could not be disabled")
	}
	tt.Key(0, ui.KeyEscape)
}

func TestUpgradeOnlyModelKeepsSelections(t *testing.T) {
	wb, tt := setup(t)
	click(t, tt, "选择模型")
	click(t, tt, "模型列表")
	click(t, tt, "模型搜索")
	tt.Type("M4")
	click(t, tt, "M4")
	if !tt.HasText("M4 模型升级是界面演示") {
		t.Fatal("M4 in the model list did not offer the upgrade")
	}
	click(t, tt, "知道了")
	click(t, tt, "选择模型")
	click(t, tt, "顾问")
	click(t, tt, "M4")
	if !tt.HasText("M4 模型升级是界面演示") {
		t.Fatal("M4 in the advisor list did not offer the upgrade")
	}
	click(t, tt, "知道了")
	if wb.model.Peek() != "claude-fable-5-2" || wb.advisor.Peek() != "无" {
		t.Fatalf("choosing M4 changed a selection: model %q, advisor %q", wb.model.Peek(), wb.advisor.Peek())
	}
}

func TestWorkspacePanelEntrypoints(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "切换右侧面板")
	for _, label := range []string{"从这里开始", "浏览器", "文件", "轻应用", "更多", "终端", "Ctrl+T", "Ctrl+P", "Ctrl+J"} {
		if !tt.HasExactText(label) {
			t.Errorf("workspace panel is missing %q", label)
		}
	}
	if tt.HasExactText("任务详情") {
		t.Fatal("old placeholder panel remains")
	}
	click(t, tt, "浏览器")
	if !tt.HasText("浏览器是界面演示") {
		t.Fatal("browser entry did nothing")
	}
}

func TestWorkspaceShortcuts(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "切换右侧面板")
	tt.Key(ui.Cmd, ui.KeyP)
	if !tt.HasText("文件是界面演示") {
		t.Fatal("Ctrl+P did not activate the file entry")
	}
	click(t, tt, "知道了")
	click(t, tt, "切换右侧面板")
	tt.Key(ui.Cmd, ui.KeyP)
	if tt.HasText("文件是界面演示") {
		t.Fatal("closed workspace retained its shortcut")
	}
}

func TestReferenceWorkspaceProportions(t *testing.T) {
	_, tt := setup(t)
	tt.Resize(1024, 768)
	click(t, tt, "切换右侧面板")
	panel, ok := tt.Find("工作区面板")
	if !ok || panel.X < 468 || panel.X > 472 {
		t.Errorf("reference panel begins near x=470, got %+v", panel)
	}
	browser, ok := tt.Find("浏览器")
	if !ok || browser.W != 260 {
		t.Errorf("reference entry width is 260, got %+v", browser)
	}
}

func TestWorkspacePanelFitsNarrowWindow(t *testing.T) {
	_, tt := setup(t)
	tt.Resize(900, 620)
	click(t, tt, "切换右侧面板")
	for _, label := range []string{"浏览器", "文件", "终端", "任务输入", "发送"} {
		r, ok := tt.Find(label)
		if !ok || r.W <= 0 || r.X < 0 || r.X+r.W > 901 || r.Y+r.H > 621 {
			t.Errorf("%s is outside the narrow window: %+v", label, r)
		}
	}
}
