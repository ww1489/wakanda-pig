package settings

import (
	"testing"
	"time"
)

func TestPluginsSourceSearchAndSwitch(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "插件")
	click(t, tt, "官方")
	if !tt.Checked("启用或停用 PDF") {
		t.Fatal("PDF should start enabled")
	}
	click(t, tt, "启用或停用 PDF")
	click(t, tt, "个人")
	if !tt.HasExactText("没有匹配的结果") {
		t.Fatal("official plugins appeared under personal")
	}
	click(t, tt, "全部来源")
	click(t, tt, "搜索插件")
	tt.Type("VALIDATE")
	if !tt.HasExactText("PDF") || tt.HasExactText("Excel") || tt.Checked("启用或停用 PDF") {
		t.Fatal("description search lost the disabled PDF plugin")
	}
	if err := tt.Hover("PDF"); err != nil {
		t.Fatal(err)
	}
	click(t, tt, "PDF 的更多操作")
	if !tt.HasExactText("卸载") {
		t.Fatal("missing uninstall option")
	}
	click(t, tt, "卸载")
	if !tt.HasExactText("卸载「PDF」插件？") || !tt.HasExactText("正在加载受影响项目") {
		t.Fatal("expected uninstall confirmation, loading what it removes")
	}
	tt.Advance(500 * time.Millisecond)
	if !tt.HasExactText("将移除 1 个技能") || !tt.HasExactText("pdf") {
		t.Fatal("the confirmation does not list the plugin's skill")
	}
	click(t, tt, "卸载")
	if tt.HasExactText("卸载「PDF」插件？") || tt.HasExactText("PDF") {
		t.Fatal("uninstalling left the dialog or the plugin")
	}
	// A built-in plugin offers 卸载 but, as live, it opens nothing.
	_, tt = setup(t)
	click(t, tt, "插件")
	if err := tt.Hover("Browser Use"); err != nil {
		t.Fatal(err)
	}
	click(t, tt, "Browser Use 的更多操作")
	if err := tt.Click("卸载"); err == nil && tt.HasExactText("卸载「Browser Use」插件？") {
		t.Fatal("a built-in plugin asked to uninstall")
	}
}

func TestSkillDelete(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "技能")
	if err := tt.Hover("archify"); err != nil {
		t.Fatal(err)
	}
	click(t, tt, "archify 的更多操作")
	click(t, tt, "删除")
	if !tt.HasExactText("删除 archify？") || !tt.HasExactText("删除后，需要重新安装才能再次使用此技能。") {
		t.Fatal("expected the delete confirmation")
	}
	click(t, tt, "确认删除")
	if tt.HasExactText("删除 archify？") || tt.HasExactText("archify") {
		t.Fatal("deleting left the dialog or the skill")
	}
}

func TestSkillsSourceAndSearch(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "技能")
	click(t, tt, "市场")
	if !tt.HasExactText("agent-manage") || tt.HasExactText("archify") {
		t.Fatal("market must include built-in skills only for this sample")
	}
	click(t, tt, "个人")
	click(t, tt, "搜索技能")
	tt.Type("archify")
	if !tt.HasExactText("archify") || tt.HasExactText("architect") {
		t.Fatal("search did not narrow personal skills")
	}
	click(t, tt, "启用或停用 archify")
	if tt.Checked("启用或停用 archify") {
		t.Fatal("skill still enabled")
	}
	click(t, tt, "分享链接")
	if !tt.HasExactText("分享技能") || !tt.HasExactText("正在打包...") {
		t.Fatal("missing sharing dialog, packing first")
	}
	tt.Advance(700 * time.Millisecond)
	if !tt.HasExactText("版本 2.16") {
		t.Fatal("the packed skill card is missing")
	}
	click(t, tt, "创建链接")
	click(t, tt, "archify 的更多操作")
	click(t, tt, "撤销分享")
	if !tt.HasExactText("撤销分享后，分享链接将无法访问，之后仍可再次发布。") {
		t.Fatal("missing revoke confirmation")
	}
}

func TestPluginDetails(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "插件")
	click(t, tt, "Excel 详情")
	if !tt.HasExactText("xlsx") || !tt.HasExactText("1.0.5") {
		t.Fatal("missing Excel details")
	}
	click(t, tt, "detail-Excel 的更多操作")
	for _, action := range []string{"重新安装", "反馈问题", "卸载"} {
		if !tt.HasExactText(action) {
			t.Fatalf("missing %s", action)
		}
	}
}
