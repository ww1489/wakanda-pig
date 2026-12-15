package settings

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestHooksScopeEditorAndSearch(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "钩子")
	if tt.HasExactText("暂未配置") {
		t.Fatal("empty state shown while loading")
	}
	tt.Advance(time.Second)
	click(t, tt, "添加钩子")
	click(t, tt, "选择事件")
	click(t, tt, "PostToolUse · 工具调用后")
	click(t, tt, "修改文件后提醒运行测试")
	click(t, tt, "高级设置")
	click(t, tt, "超时")
	click(t, tt, "8")
	click(t, tt, "创建")
	if !tt.HasExactText("事件：工具调用后；匹配条件：write，edit") {
		t.Fatal("example did not create its hook")
	}
	click(t, tt, "项目")
	click(t, tt, "wakanda-pig")
	if !tt.HasExactText("暂未配置") {
		t.Fatal("global hook leaked into project")
	}
	click(t, tt, "全局")
	click(t, tt, "搜索钩子")
	tt.Type("absent")
	if !tt.HasExactText("没有匹配的钩子") {
		t.Fatal("search did not filter hooks")
	}
}

func TestConnectionsTabsAndSSH(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "连接")
	click(t, tt, "添加")
	click(t, tt, "重新获取")
	if tt.HasExactText("1234") || !tt.HasExactText("配对码") {
		t.Fatal("pairing code did not refresh")
	}
	click(t, tt, "取消")
	click(t, tt, "控制其他设备")
	if !tt.HasExactText("尚未添加设备") {
		t.Fatal("expected empty device list")
	}
	click(t, tt, "添加")
	click(t, tt, "配对码")
	tt.Type("1234")
	if !tt.HasExactText("电脑") {
		t.Fatal("four digits did not pair device")
	}
	click(t, tt, "SSH")
	click(t, tt, "添加")
	click(t, tt, "手动添加")
	click(t, tt, "密码认证")
	if !tt.HasExactText("远程用户名") {
		t.Fatal("missing username")
	}
	click(t, tt, "默认认证")
	host, ok := tt.AccessByRole(ui.RoleTextField, "主机名")
	if !ok {
		t.Fatal("missing hostname input")
	}
	tt.ClickAt(host.Bounds.Center())
	tt.Type("dev.example.com")
	click(t, tt, "保存")
	if !tt.HasExactText("dev.example.com · 等待连接") {
		t.Fatal("missing saved host")
	}
}

func TestAccountHeatmapAndEdit(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "账户")
	if _, ok := tt.Find("12月10日 · 71.92K tokens"); !ok {
		t.Fatal("missing usage day")
	}
	click(t, tt, "分享")
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "编辑")
	click(t, tt, "修改昵称")
	if b, ok := tt.AccessNamed("确认"); !ok || !b.Disabled {
		t.Fatal("an empty nickname can be confirmed")
	}
	tt.Type("new")
	click(t, tt, "确认")
	click(t, tt, "保存")
	if tt.HasExactText("goking") || tt.HasExactText("编辑个人资料") {
		t.Fatal("profile changes did not apply")
	}
}

func TestWorktreesRetention(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "工作树")
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "自动清理工作树")
	if !ok {
		t.Fatal("missing auto-clean switch")
	}
	tt.ClickAt(sw.Bounds.Center())
	click(t, tt, "15")
	click(t, tt, "30")
	click(t, tt, "7 天以上")
	if tab, ok := tt.AccessByRole(ui.RoleTab, "7 天以上"); !ok || !tab.Selected {
		t.Fatal("clicking a time tab did not select it")
	}
	if !tt.HasExactText("30") || !tt.HasExactText("没有可管理 Worktree") {
		t.Fatal("retention or empty list missing")
	}
}

func TestArchivedSearchAndRemove(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "已归档任务")
	click(t, tt, "筛选项目")
	if _, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "无项目"); ok {
		t.Fatal("the filter lists tasks without a project")
	}
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "删除全部")
	click(t, tt, "取消")
	click(t, tt, "搜索已归档任务")
	tt.Type("none")
	if !tt.HasExactText("暂无内容") {
		t.Fatal("search did not filter archived tasks")
	}
	for range 4 {
		tt.Key(0, ui.KeyBackspace)
	}
	click(t, tt, "取消归档")
	if !tt.HasExactText("暂无已归档任务") {
		t.Fatal("task was not restored")
	}
	if _, ok := tt.Find("删除全部"); ok {
		t.Fatal("删除全部 stays with nothing archived")
	}
}
