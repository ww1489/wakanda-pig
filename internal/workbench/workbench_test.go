package workbench

import (
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/appearance"
)

func setup(t *testing.T) (*Workbench, *ui.Tester) {
	t.Helper()
	wb := New(func() *mygo.Window { return nil })
	tt := ui.NewTester(wb.View, 1400, 900)
	t.Cleanup(tt.Close)
	return wb, tt
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestHome(t *testing.T) {
	_, tt := setup(t)
	for _, label := range []string{"新建任务", "Bunny", "轻应用", "插件·技能", "定时", "资料空间", "网站", "远程", "goking", "下午好呀，卡住的代码发来看看", "claude-fable-5-2"} {
		if !tt.HasText(label) {
			t.Errorf("missing %q", label)
		}
	}
	for _, label := range []string{"Your name", "Hello!", "3D 网页", "视频生成"} {
		if tt.HasText(label) {
			t.Errorf("unexpected %q", label)
		}
	}
	if a, ok := tt.AccessNamed("发送"); !ok || !a.Disabled {
		t.Fatal("empty send must be disabled")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestComposerAndDemo(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "任务输入")
	tt.Type("帮我检查代码 Native UI")
	if a, ok := tt.AccessNamed("任务输入"); !ok || a.Value != "帮我检查代码 Native UI" {
		t.Fatalf("typed value: %+v", a)
	}
	if a, _ := tt.AccessNamed("发送"); a.Disabled {
		t.Fatal("send remains disabled")
	}
	click(t, tt, "发送")
	if !tt.HasText("尚未连接模型或任务服务") {
		t.Fatal("missing honest demo notice")
	}
	click(t, tt, "知道了")
	click(t, tt, "新建任务")
	if a, _ := tt.AccessNamed("发送"); !a.Disabled {
		t.Fatal("new task did not clear composer")
	}
}

func TestMenus(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "选择模型")
	click(t, tt, "模型列表")
	click(t, tt, "gpt-6-astra")
	if !tt.HasText("gpt-6-astra") {
		t.Fatal("model selection not shown")
	}
	click(t, tt, "授权模式")
	click(t, tt, "主动询问")
	if !tt.HasText("主动询问") || tt.HasText("始终授权") {
		t.Fatal("permission choice not shown")
	}
	click(t, tt, "添加内容")
	click(t, tt, "添加文件或图片")
	if !tt.HasText("尚未连接实际服务") {
		t.Fatal("attachment action silently did nothing")
	}
}

func TestSidebarAndSearch(t *testing.T) {
	wb, tt := setup(t)
	click(t, tt, "云端")
	if wb.location.Peek() != cloud {
		t.Fatal("cloud was not selected")
	}
	click(t, tt, "收起侧边栏")
	if tt.HasText("最近任务") {
		t.Fatal("sidebar still visible")
	}
	click(t, tt, "展开侧边栏")
	if !tt.HasText("最近任务") {
		t.Fatal("sidebar did not reopen")
	}
	click(t, tt, "项目 test2")
	if tt.HasText("查询 minimax code 桌面版的功能") {
		t.Fatal("project did not collapse")
	}
	click(t, tt, "搜索任务")
	click(t, tt, "搜索关键词")
	tt.Type("does-not-exist")
	if !tt.HasText("没有找到相关任务") {
		t.Fatal("search did not filter")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("xiaoling")
	click(t, tt, "制作恩尼格玛、图灵与计算机的故事")
	if a, _ := tt.AccessNamed("任务输入"); a.Value != "制作恩尼格玛、图灵与计算机的故事" {
		t.Fatal("search result did not populate draft")
	}
}

func TestNarrowPanel(t *testing.T) {
	_, tt := setup(t)
	tt.Resize(900, 620)
	click(t, tt, "切换右侧面板")
	click(t, tt, "任务输入")
	tt.Type("test")
	click(t, tt, "发送")
	if !tt.HasText("尚未连接模型或任务服务") {
		t.Fatal("send is inaccessible with the details panel open")
	}
}

func TestSidebarBreakpointWithPanelOpen(t *testing.T) {
	for _, tc := range []struct {
		width   float32
		sidebar bool
	}{{1199, false}, {1200, true}} {
		_, tt := setup(t)
		tt.Resize(tc.width, 900)
		click(t, tt, "切换右侧面板")
		if _, shown := tt.Find("收起侧边栏"); shown != tc.sidebar {
			t.Errorf("%.0f px with the panel open: sidebar shown = %v, want %v", tc.width, shown, tc.sidebar)
		}
	}
	_, tt := setup(t)
	tt.Resize(1199, 900)
	click(t, tt, "切换右侧面板")
	click(t, tt, "展开侧边栏")
	if _, open := tt.Find("工作区面板"); open {
		t.Error("reopening the sidebar below the breakpoint left the panel open")
	}
	if _, shown := tt.Find("收起侧边栏"); !shown {
		t.Error("the sidebar did not reopen")
	}
}

func TestComposerWidthFollowsConversationWidth(t *testing.T) {
	for _, tc := range []struct {
		window float32
		width  appearance.ContentWidth
		want   s.Length
	}{
		{1400, 0, 710},     // standard column
		{1400, 50, 895},    // halfway to the window less the sidebar
		{1400, 100, 10000}, // no limit
		{900, 50, 710},     // the window leaves no room to grow
	} {
		if got := composerMaxWidth(tc.window, tc.width); got != tc.want {
			t.Errorf("composerMaxWidth(%v, %v) = %v, want %v", tc.window, tc.width, got, tc.want)
		}
	}
}

func TestLayoutAtMinimumSize(t *testing.T) {
	_, tt := setup(t)
	tt.Resize(900, 620)
	for _, label := range []string{"任务输入", "发送", "关闭窗口", "收起侧边栏", "账户 goking"} {
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 901 || r.Y+r.H > 621 {
			t.Errorf("%s outside window: %+v", label, r)
		}
	}
}
