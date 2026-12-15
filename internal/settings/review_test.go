package settings

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestReviewSettings(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "代码审查")
	click(t, tt, "当前会话")
	click(t, tt, "子会话")
	click(t, tt, "简约")
	click(t, tt, "标准")
	if !tt.HasExactText("子会话") || !tt.HasExactText("标准") {
		t.Fatal("review choices not retained")
	}
	for _, step := range []struct{ delta, want float32 }{{48, 208}, {200, 320}, {-200, 160}} {
		grip, ok := tt.Find("调整审查准则高度")
		if !ok {
			t.Fatal("missing resize grip")
		}
		from := grip.Center()
		to := from
		to.Y += step.delta
		tt.Drag(from, to)
		field, _ := tt.AccessByRole(ui.RoleTextField, "自定义审查准则")
		if field.Bounds.H != step.want {
			t.Fatalf("editor height %v, want %v", field.Bounds.H, step.want)
		}
	}
	reviewEditAndSave(t, tt, "自定义审查准则", "保存")
}

func reviewEditAndSave(t *testing.T, tt *ui.Tester, field, save string) {
	t.Helper()
	button, ok := tt.AccessByRole(ui.RoleButton, save)
	if !ok || !button.Disabled {
		t.Fatalf("%s should start disabled", save)
	}
	text, ok := tt.AccessByRole(ui.RoleTextField, field)
	if !ok {
		t.Fatalf("missing editor %s", field)
	}
	tt.ClickAt(text.Bounds.Center())
	tt.Type("check tests")
	button, _ = tt.AccessByRole(ui.RoleButton, save)
	if button.Disabled {
		t.Fatalf("editing %s did not enable save", field)
	}
	tt.ClickAt(button.Bounds.Center())
	button, _ = tt.AccessByRole(ui.RoleButton, save)
	text, _ = tt.AccessByRole(ui.RoleTextField, field)
	if !button.Disabled || text.Value != "check tests" {
		t.Fatalf("save failed for %s: %q", field, text.Value)
	}
}
