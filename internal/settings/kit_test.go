package settings

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestKitControlsRespond(t *testing.T) {
	on := ui.NewSignal(false)
	tab := ui.NewSignal(0)
	query := ui.NewSignal("")
	tt := ui.NewTester(func() {
		scrollPage("kit", 704, 32, func() {
			section("常规", "说明", nil, func() {
				group(
					func() {
						settingRow("使用记忆", "在回答中使用已整理的长期记忆。", func() { toggle("使用记忆", "kit-toggle", on) })
					},
					func() { settingRow("记忆摘要", "", nil) },
				)
			})
			segments(tab, "kit-tabs", "全部来源", "官方", "个人")
			searchField(query, "搜索插件", "kit-search")
		})
	}, 1000, 600)
	t.Cleanup(tt.Close)
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "使用记忆")
	if !ok {
		t.Fatal("missing the memory switch")
	}
	tt.ClickAt(sw.Bounds.Center())
	if !on.Peek() {
		t.Fatal("clicking the switch did not turn it on")
	}
	click(t, tt, "官方")
	if tab.Peek() != 1 {
		t.Fatal("clicking a segment did not choose it")
	}
	click(t, tt, "搜索插件")
	tt.Type("pdf")
	if query.Peek() != "pdf" {
		t.Fatalf("search field holds %q", query.Peek())
	}
	if sw.Bounds.W != 40 || sw.Bounds.H != 20 {
		t.Errorf("switch is %vx%v, want 40x20", sw.Bounds.W, sw.Bounds.H)
	}
}

func TestModalForFollowsItsItem(t *testing.T) {
	item := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Button("打开").OnClick(func() { item.Set("重命名") })
		modalFor(item, func(v string, panel ui.Element) {
			panel.Label(v)
			ui.Text("正在" + v)
		})
	}, 1000, 600)
	t.Cleanup(tt.Close)
	click(t, tt, "打开")
	if !tt.HasExactText("正在重命名") {
		t.Fatal("setting the item did not open its dialog")
	}
	tt.Key(0, ui.KeyEscape)
	if item.Peek() != "" || tt.HasExactText("正在重命名") {
		t.Fatalf("Escape left the item %q and the dialog shown", item.Peek())
	}
	click(t, tt, "打开")
	item.Set("")
	tt.Frame()
	if tt.HasExactText("正在重命名") {
		t.Fatal("clearing the item did not close its dialog")
	}
	click(t, tt, "打开")
	tt.ClickAt(ui.Point{X: 20, Y: 580})
	if item.Peek() != "" {
		t.Fatal("a click on the mask did not dismiss the dialog")
	}
}
