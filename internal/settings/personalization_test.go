package settings

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPersonalizationSettings(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "个性化")
	reviewEditAndSave(t, tt, "自定义指令", "保存自定义指令")
	reviewEditAndSave(t, tt, "关于你", "保存关于你")
	for _, label := range []string{"自动整理记忆", "使用记忆"} {
		sw, ok := tt.AccessByRole(ui.RoleSwitch, label)
		if !ok || sw.Checked {
			t.Fatalf("%s should be off", label)
		}
		tt.ClickAt(sw.Bounds.Center())
		sw, _ = tt.AccessByRole(ui.RoleSwitch, label)
		if !sw.Checked {
			t.Fatalf("%s did not turn on", label)
		}
	}
	click(t, tt, "跟随默认模型")
	click(t, tt, "MiniMax / MiniMax-M2.5")
	if !tt.HasExactText("MiniMax / MiniMax-M2.5") {
		t.Fatal("model selection lost")
	}
	click(t, tt, "管理")
	if !tt.HasExactText("编辑对话中使用的记忆摘要，保存后生效。") {
		t.Fatal("missing memory summary")
	}
	click(t, tt, "关闭")
}
