package settings

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestVoiceSettings(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "语音")
	click(t, tt, "系统默认")
	if !tt.HasExactText("麦克风选项") {
		t.Fatal("microphone menu did not open")
	}
	click(t, tt, "系统默认")
	if tt.HasExactText("麦克风选项") || !tt.HasExactText("系统默认") {
		t.Fatal("microphone menu did not close on the system default")
	}
	click(t, tt, "清除快捷键")
	if tt.HasExactText("Ctrl+D") {
		t.Fatal("shortcut not cleared")
	}
	click(t, tt, "恢复默认")
	if !tt.HasExactText("Ctrl+D") {
		t.Fatal("default shortcut not restored")
	}
	click(t, tt, "未设置")
	if !tt.HasExactText("按下快捷键") {
		t.Fatal("empty shortcut does not prompt for a chord while recording")
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	if !tt.HasExactText("Ctrl+K") {
		t.Fatal("key chord not recorded")
	}
	click(t, tt, "恢复默认")
	if !tt.HasExactText("未设置") {
		t.Fatal("hold shortcut did not reset")
	}
}
