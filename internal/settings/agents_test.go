package settings

import "testing"

func TestAgentsEditAndCreate(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "Agents")
	click(t, tt, "Worker")
	click(t, tt, "Agent 模型")
	click(t, tt, "M3")
	click(t, tt, "Agent 系统提示词")
	tt.Type("Check results.")
	click(t, tt, "Verifier")
	if !tt.HasExactText("保存设置？") {
		t.Fatal("did not prompt for unsaved edits")
	}
	click(t, tt, "保存并跳转")
	if !tt.HasExactText("Auto") {
		t.Fatal("Verifier inherited Worker model")
	}
	click(t, tt, "Worker")
	if !tt.HasExactText("M3") {
		t.Fatal("saved model was lost")
	}
	click(t, tt, "创建 Agent")
	click(t, tt, "Agent 名称")
	tt.Type("Research")
	click(t, tt, "保存")
	if !tt.HasExactText("Research") {
		t.Fatal("created agent missing")
	}
	click(t, tt, "删除")
	click(t, tt, "确认删除")
	if tt.HasExactText("Research") {
		t.Fatal("agent still listed")
	}
}

func TestAgentsModelMenu(t *testing.T) {
	_, tt := setup(t)
	click(t, tt, "Agents")
	click(t, tt, "Agent 模型")
	for _, want := range []string{"使用对话时所选模型", "M4", "zh-openai", "gpt-image-2.6", "zh-claude"} {
		if !tt.HasExactText(want) {
			t.Fatalf("model menu lacks %q", want)
		}
	}
	click(t, tt, "搜索模型")
	tt.Type("fable")
	if tt.HasExactText("M3") || tt.HasExactText("zh-openai") || !tt.HasExactText("zh-claude") {
		t.Fatal("search did not filter models")
	}
	if err := tt.Hover("claude-fable-5-2"); err != nil {
		t.Fatal(err)
	}
	click(t, tt, "1M")
	if !tt.HasExactText("claude-fable-5-2") || tt.HasExactText("用量较高") {
		t.Fatal("choosing a context window did not pick the model and close")
	}
}
