package settings

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrowserSettings(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "浏览器")
	click(t, tt, "手动安装")
	folder, ok := tt.AccessByRole(ui.RoleButton, "打开文件夹")
	if !ok || !folder.Disabled {
		t.Fatal("folder should require browser control")
	}
	click(t, tt, "关闭")
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "让 Wakanda PiG 操作你的浏览器")
	if !ok {
		t.Fatal("missing browser control")
	}
	tt.ClickAt(sw.Bounds.Center())
	click(t, tt, "手动安装")
	folder, ok = tt.AccessByRole(ui.RoleButton, "打开文件夹")
	if !ok || folder.Disabled {
		t.Fatal("folder should now be enabled")
	}
	click(t, tt, "关闭")
	click(t, tt, "内置浏览器")
	click(t, tt, "系统默认浏览器")
	if !tt.HasExactText("系统默认浏览器") || !tt.HasExactText("内置浏览器") {
		t.Fatal("destinations should be independent")
	}
	click(t, tt, "导入")
	selected, ok := tt.AccessByRole(ui.RoleRadio, "goking")
	if !ok || !selected.Checked {
		t.Fatal("the only Chrome profile should be chosen")
	}
	click(t, tt, "导入")
	if tt.HasExactText("Chrome 账号") {
		t.Fatal("import dialog still visible")
	}
	click(t, tt, "清除")
	click(t, tt, "缓存的图片和文件")
	confirm, ok := tt.AccessByRole(ui.RoleButton, "清除所选数据")
	if !ok || !confirm.Disabled {
		t.Fatal("nothing selected; clear must be disabled")
	}
	click(t, tt, "Cookie")
	click(t, tt, "清除所选数据")
	if tt.HasExactText("缓存的图片和文件") {
		t.Fatal("clear dialog still visible")
	}
}
