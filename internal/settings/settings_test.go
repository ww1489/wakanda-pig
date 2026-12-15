package settings

import (
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// setup opens settings alone in a window tall enough for the whole
// appearance page.
func setup(t *testing.T) (*Settings, *ui.Tester) {
	t.Helper()
	st := New(func() *mygo.Window { return nil })
	st.Open()
	tt := ui.NewTester(func() {
		st.Appearance.BindTheme(ui.Current())
		ui.Show(st.Shown, st.View)
	}, 1400, 1600)
	t.Cleanup(tt.Close)
	return st, tt
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestNavigationMatchesMiniMaxCode(t *testing.T) {
	// The settings navigation of MiniMax Code, in order.
	want := []string{"通用", "外观", "语音", "快捷键", "个性化", "浏览器", "插件", "技能", "MCP", "Agents", "模型", "钩子", "用量与模型", "存储空间", "连接", "账户", "代码审查", "工作树", "已归档任务"}
	st, tt := setup(t)
	var shown []string
	for _, el := range tt.AccessAll() {
		if el.Role == ui.RoleButton && slices.Contains(want, el.Name) {
			shown = append(shown, el.Name)
		}
	}
	if !slices.Equal(shown, want) {
		t.Errorf("settings navigation = %v, want %v", shown, want)
	}
	if tt.HasExactText("语言") {
		t.Error("the microphone entry must be named 语音, not 语言")
	}
	for _, group := range []struct{ heading, first, last string }{
		{"偏好", "通用", "浏览器"},
		{"Harness", "插件", "钩子"},
		{"管理", "用量与模型", "账户"},
		{"编码", "代码审查", "工作树"},
		{"归档", "已归档任务", "已归档任务"},
	} {
		heading, ok := tt.Find(group.heading)
		if !ok {
			t.Errorf("missing settings group %s", group.heading)
			continue
		}
		first, firstOK := tt.Find(group.first)
		last, lastOK := tt.Find(group.last)
		if !firstOK || !lastOK || heading.Y+heading.H > first.Y || first.Y > last.Y {
			t.Errorf("group %s must appear above %s through %s", group.heading, group.first, group.last)
		}
	}
	click(t, tt, "通用")
	if !tt.HasExactText("该设置页面暂未添加内容。") {
		t.Fatal("non-appearance page must remain an explicit empty page")
	}
	if tt.HasExactText("页面偏好") {
		t.Fatal("appearance content leaked onto another settings page")
	}
	click(t, tt, "搜索设置")
	tt.Type("外观")
	if tt.HasExactText("存储空间") || !tt.HasExactText("外观") {
		t.Fatal("settings search did not filter navigation")
	}
	click(t, tt, "外观")
	if !tt.HasExactText("页面偏好") {
		t.Fatal("the appearance entry did not show the appearance page")
	}
	click(t, tt, "返回应用")
	if st.open.Peek() {
		t.Fatal("returning to the app left settings open")
	}
}

func TestVoiceAndModelsPages(t *testing.T) {
	t.Setenv("WAKANDA_PIG_CONFIG_DIR", t.TempDir())
	st, tt := setup(t)
	click(t, tt, "语音")
	if !tt.HasExactText("该设置页面暂未添加内容。") || tt.HasExactText("页面偏好") {
		t.Fatal("voice page should remain a placeholder")
	}
	click(t, tt, "模型")
	waitModels(t, tt, func() bool { return !st.models.loading.Peek() })
	for _, label := range []string{"模型配置", "从其他工具导入", "添加服务", "还没有添加 AI 服务", "更新模型目录", "生图模型"} {
		if !tt.HasExactText(label) {
			t.Errorf("missing %s", label)
		}
	}
	if tt.HasExactText("AI 服务") || tt.HasExactText("0") {
		t.Error("unexpected service heading or count")
	}
	title, _ := tt.Find("设置页面标题")
	add, _ := tt.Find("添加服务")
	empty, _ := tt.Find("还没有添加 AI 服务")
	if title.Center().Y != add.Center().Y || (title.X+add.X+add.W)/2 != empty.Center().X {
		t.Errorf("model header does not align with the service card: title=%v add=%v empty=%v", title, add, empty)
	}
	if tt.HasExactText("该设置页面暂未添加内容。") {
		t.Fatal("models page still shows the placeholder")
	}
}

func TestNavigationSearchMatchesLabelsAndGroups(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"语音", []string{"语音"}},
		{"语言", nil},
		{"模型", []string{"模型", "用量与模型"}},
		{"偏好", []string{"通用", "外观", "语音", "快捷键", "个性化", "浏览器"}},
		{"hArNeSs", []string{"插件", "技能", "MCP", "Agents", "模型", "钩子"}},
		{"插件", []string{"插件"}},
	} {
		t.Run(tc.query, func(t *testing.T) {
			_, tt := setup(t)
			click(t, tt, "通用")
			click(t, tt, "搜索设置")
			tt.Type(tc.query)
			var shown []string
			for _, el := range tt.AccessAll() {
				if el.Role == ui.RoleButton && el.Name != "返回应用" && el.Name != "最小化" && el.Name != "最大化或还原" && el.Name != "关闭窗口" {
					shown = append(shown, el.Name)
				}
			}
			if !slices.Equal(shown, tc.want) {
				t.Errorf("search %q shows %v, want %v", tc.query, shown, tc.want)
			}
			if len(tc.want) == 0 && !tt.HasExactText("没有匹配的设置") {
				t.Fatal("empty search must explain that no settings match")
			}
		})
	}
}

func TestNavigationFitsDefaultWindow(t *testing.T) {
	_, tt := setup(t)
	tt.Resize(1400, 899)
	for _, label := range []string{"偏好", "通用", "语音", "Harness", "模型", "钩子", "归档", "已归档任务"} {
		r, ok := tt.Find(label)
		if !ok || r.Y < 0 || r.Y+r.H > 899 {
			t.Errorf("settings navigation %q does not fit the default window: %+v", label, r)
		}
	}
}

func TestNavigationScrollsWithoutVisibleScrollbar(t *testing.T) {
	st, tt := setup(t)
	tt.Resize(900, 620)
	first, ok := tt.Find("通用")
	if !ok {
		t.Fatal("missing first navigation entry")
	}
	tt.MoveTo(first.Center())
	img := tt.Image()
	x := int(first.X + first.W + first.X/2)
	for y := int(first.Y); y < img.Bounds().Dy(); y++ {
		if got, want := img.RGBAAt(x, y), img.RGBAAt(1, y); got != want {
			t.Errorf("navigation scrollbar is visible at (%d,%d): got %v, want sidebar background %v", x, y, got, want)
			break
		}
	}
	last, ok := tt.Find("已归档任务")
	if !ok || last.Y < 620 {
		t.Fatal("the minimum window must require scrolling to reach the last entry")
	}
	tt.Scroll(first.Center(), 0, 1000)
	last, _ = tt.Find("已归档任务")
	if last.Y < first.Y || last.Y+last.H > 620 {
		t.Fatalf("wheel scrolling did not reveal the last entry: %+v", last)
	}
	click(t, tt, "已归档任务")
	if st.page.Peek() != "archived" {
		t.Fatal("the scrolled navigation entry could not be selected")
	}
	tt.Scroll(first.Center(), 0, -1000)
	click(t, tt, "通用")
	for range len(navigation) - 1 {
		tt.Key(0, ui.KeyTab)
	}
	last, _ = tt.Find("已归档任务")
	if !tt.Focused("已归档任务") || last.Y < first.Y || last.Y+last.H > 620 {
		t.Fatalf("keyboard navigation did not reveal the last entry: %+v", last)
	}
}

func TestLayoutFitsWindow(t *testing.T) {
	for _, size := range []struct {
		name          string
		width, height float32
	}{{"default", 1400, 899}, {"minimum", 900, 620}} {
		t.Run(size.name, func(t *testing.T) {
			_, tt := setup(t)
			tt.Resize(size.width, size.height)
			for _, label := range []string{"返回应用", "设置页面标题", "最小化", "关闭窗口", "浅色模式", "深色模式", "跟随系统"} {
				r, ok := tt.Find(label)
				if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > size.width+1 || r.Y+r.H > size.height+1 {
					t.Errorf("%s outside %.0fx%.0f window: %+v (found=%v)", label, size.width, size.height, r, ok)
				}
			}
		})
	}
}
