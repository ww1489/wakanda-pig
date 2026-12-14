package workbench

import (
	"errors"
	"image/color"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestProjectChipCanBeCleared(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "任务输入")
	tt.Type("保留当前草稿")
	if _, ok := tt.Find("清除项目"); !ok {
		t.Fatal("selected project is missing its clear button")
	}
	click(t, tt, "清除项目")
	if !tt.HasExactText("选择文件夹") {
		t.Fatal("clearing the project must reveal the folder picker")
	}
	if draft, _ := tt.AccessNamed("任务输入"); draft.Value != "保留当前草稿" {
		t.Fatal("clearing the project must preserve the draft")
	}
	if picker, ok := tt.Find("选择文件夹"); !ok || picker.H != 32 {
		t.Fatalf("folder picker must have a 32px background, got %+v", picker)
	}
}

func TestFolderPickerCompletion(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		err  error
	}{
		{name: "selected", path: filepath.Join(t.TempDir(), "中文项目")},
		{name: "canceled"},
		{name: "failed", err: errors.New("目录对话框不可用")},
	} {
		t.Run(test.name, func(t *testing.T) {
			wb, tt := setup(t)
			var complete func(string, error)
			calls := 0
			wb.folderDialog = func(_ *mygo.Window, done func(string, error)) {
				calls++
				complete = done
			}
			click(t, tt, "清除项目")
			click(t, tt, "任务输入")
			tt.Type("保留草稿")
			click(t, tt, "选择文件夹")
			if calls != 1 || complete == nil {
				t.Fatal("folder button did not invoke the directory picker")
			}
			if button, _ := tt.AccessNamed("选择文件夹"); !button.Disabled {
				t.Fatal("folder picker must not open another dialog while one is pending")
			}
			complete(test.path, test.err)
			tt.Frame()
			if wb.folderPending.Peek() {
				t.Fatal("folder picker remained pending after completion")
			}
			if test.err != nil {
				if !tt.HasText("无法选择文件夹") || wb.activeProject.Peek() != "" {
					t.Fatal("folder picker error was not reported without changing the project")
				}
				click(t, tt, "知道了")
			} else if test.path == "" {
				if !tt.HasExactText("选择文件夹") || wb.activeProject.Peek() != "" {
					t.Fatal("canceling the folder picker must keep the empty selection")
				}
			} else if wb.activeProject.Peek() != test.path || !tt.HasExactText("中文项目") || tt.HasExactText(test.path) {
				t.Fatal("folder choice must retain the path and display only its directory name")
			}
			if draft, _ := tt.AccessNamed("任务输入"); draft.Value != "保留草稿" {
				t.Fatal("folder picker completion changed the draft")
			}
		})
	}
}

func TestProjectFooterFitsLongFolderInNarrowPanel(t *testing.T) {
	wb, tt := setup(t)
	wb.activeProject.Set(filepath.Join(t.TempDir(), "一个名称很长但仍然必须能清除和切换的项目文件夹"))
	tt.Resize(900, 620)
	click(t, tt, "切换右侧面板")
	footer, _ := tt.Find("项目工具栏")
	for _, label := range []string{"当前项目", "清除项目", "切换执行位置", "使用 Bunny 管理任务"} {
		r, ok := tt.Find(label)
		if !ok || r.W <= 0 || r.X < footer.X || r.X+r.W > footer.X+footer.W+1 {
			t.Errorf("%s does not fit in the footer: control=%+v, footer=%+v", label, r, footer)
		}
	}
	click(t, tt, "清除项目")
	if !tt.HasExactText("选择文件夹") {
		t.Fatal("long folder selection could not be cleared in the narrow panel")
	}
}

func TestProjectFooterMatchesComposer(t *testing.T) {
	_, tt := setup(t)
	footer, ok := tt.Find("项目工具栏")
	if !ok {
		t.Fatal("composer footer is missing its project toolbar")
	}
	composer, ok := tt.Find("任务编辑框")
	if !ok || footer.X != composer.X || footer.W != composer.W || footer.H != 38 {
		t.Fatalf("footer must match composer width and be 38px high: footer=%+v, composer=%+v", footer, composer)
	}
	chip, ok := tt.Find("当前项目")
	if !ok || chip.H != 32 || chip.Y < footer.Y || chip.Y+chip.H > footer.Y+footer.H {
		t.Fatalf("project chip must fit as a 32px pill in the footer: %+v", chip)
	}
}

func TestConversationHoverPreview(t *testing.T) {
	_, tt := setup(t)
	title := "查询 minimax code 桌面版的功能"
	if err := tt.Hover(title); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	card, ok := tt.Find("会话预览")
	if !ok {
		t.Fatal("hovered conversation is missing its preview card")
	}
	row, ok := tt.Find("会话行 " + title)
	if !ok || row.X != 10 || row.W != 219 || row.H != 32 {
		t.Fatalf("conversation highlight must span the sidebar row: %+v", row)
	}
	if card.W != 260 || card.X < row.X+row.W || card.X > row.X+row.W+10 {
		t.Fatalf("preview card must open immediately to the right: row=%+v, card=%+v", row, card)
	}
	if !tt.HasExactText("3小时前") {
		t.Fatal("conversation preview is missing its update time")
	}
	for _, label := range []string{"固定会话 " + title, "删除会话 " + title} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("hover action is missing: %s", label)
		}
	}
	want := color.RGBA{0xee, 0xee, 0xee, 255}
	if got := tt.Image().RGBAAt(int(row.X+2), int(row.Y+row.H/2)); got != want {
		t.Fatalf("hover background does not cover the row: got %v, want %v", got, want)
	}
	tt.MoveTo(ui.Point{X: 600, Y: 100})
	tt.Advance(time.Second)
	if _, ok := tt.Find("会话预览"); ok {
		t.Fatal("conversation preview remained after the pointer left")
	}
}

func TestConversationPinAndDelete(t *testing.T) {
	_, tt := setup(t)
	first := "查询 minimax code 桌面版的功能"
	second := "制作恩尼格玛与图灵科普短片"
	if err := tt.Hover(second); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("固定会话 " + second); !ok {
		t.Fatal("conversation is missing its pin action")
	}
	click(t, tt, "固定会话 "+second)
	firstBounds, _ := tt.Find(first)
	secondBounds, _ := tt.Find(second)
	if secondBounds.Y >= firstBounds.Y {
		t.Fatal("pinning did not move the conversation above unpinned conversations")
	}
	if err := tt.Hover(second); err != nil {
		t.Fatal(err)
	}
	click(t, tt, "取消固定会话 "+second)
	firstBounds, _ = tt.Find(first)
	secondBounds, _ = tt.Find(second)
	if secondBounds.Y <= firstBounds.Y {
		t.Fatal("unpinning did not restore the conversation order")
	}
	if err := tt.Hover(second); err != nil {
		t.Fatal(err)
	}
	click(t, tt, "删除会话 "+second)
	click(t, tt, "取消")
	if !tt.HasExactText(second) {
		t.Fatal("canceling deletion removed the conversation")
	}
	if err := tt.Hover(second); err != nil {
		t.Fatal(err)
	}
	click(t, tt, "删除会话 "+second)
	click(t, tt, "删除")
	if tt.HasExactText(second) || !tt.HasExactText(first) {
		t.Fatal("deletion must remove only the chosen conversation")
	}
	click(t, tt, "搜索任务")
	click(t, tt, "搜索关键词")
	tt.Type(second)
	if !tt.HasText("没有找到相关任务") {
		t.Fatal("deleted conversation remained in search results")
	}
}
