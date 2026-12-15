package settings

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/backend/wakanda"
)

func TestServiceChooserGroupsAndScroll(t *testing.T) {
	_, tt := openModels(t)
	click(t, tt, "添加服务")
	var logins, presets int
	for _, entry := range tt.AccessAll() {
		if strings.HasPrefix(entry.Name, "登录 ") {
			logins++
		}
		if strings.HasPrefix(entry.Name, "选择 ") {
			presets++
		}
	}
	if logins != 9 || presets != 39 {
		t.Fatalf("found %d subscriptions and %d named endpoints", logins, presets)
	}
	first, _ := tt.Find("登录 Anthropic (Claude Pro/Max)")
	fourth, _ := tt.Find("登录 Meta (Muse subscription)")
	fifth, _ := tt.Find("登录 OpenAI (ChatGPT subscription)")
	if first.W == 0 || first.Y != fourth.Y || fourth.X <= first.X || first.X != fifth.X || fifth.Y <= first.Y {
		t.Fatal("expected four subscriptions across the first row")
	}
	search, _ := tt.Find("搜索服务商")
	for range 14 {
		tt.Key(0, ui.KeyDown)
	}
	last, ok := tt.AccessNamed("配置 Jev 结构化分类器")
	after, _ := tt.Find("搜索服务商")
	if !ok || !last.Focused || last.Offscreen || last.Bounds.W != first.W || after.Y != search.Y {
		t.Fatalf("search must stay fixed while moving to the classifier: %+v", last)
	}
}

func TestServiceChooserKeyboard(t *testing.T) {
	_, tt := openModels(t)
	click(t, tt, "添加服务")
	if !tt.Focused("搜索服务商") || !tt.HasExactText("用订阅登录") || !tt.HasExactText("用 API Key 连接") || !tt.HasExactText("分类器") {
		t.Fatal("chooser must open with a focused search field and all three groups")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("登录 GitHub Copilot") {
		t.Fatal("arrow keys did not move to the second subscription")
	}
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("搜索服务商") {
		t.Fatal("Up from the first row did not return to search")
	}
	tt.Type("OpenAI")
	if tt.HasExactText("自定义端点") || !tt.HasText("ChatGPT") {
		t.Fatal("search should match the subscription and API presets, not the custom description")
	}
	tt.Key(0, ui.KeyEnter)
	if address, ok := tt.AccessNamed("服务地址"); !ok || address.Value != "https://api.openai.com/v1" {
		t.Fatal("Enter should prefer the API preset over the subscription")
	}
	click(t, tt, "重新选择服务")
	tt.Type("qWeN")
	if !tt.HasExactText("通义千问") || tt.HasExactText("用订阅登录") {
		t.Fatal("alias did not narrow the results to matching services")
	}
	tt.Key(0, ui.KeyEnter)
	if address, ok := tt.AccessNamed("服务地址"); !ok || address.Value != "https://dashscope.aliyuncs.com/compatible-mode/v1" {
		t.Fatal("alias selected the wrong endpoint")
	}
	click(t, tt, "重新选择服务")
	tt.Type("example.invalid")
	if !tt.HasExactText("没有匹配的服务。") {
		t.Fatal("missing empty results hint")
	}
	tt.Key(0, ui.KeyEnter)
	if address, ok := tt.AccessNamed("服务地址"); !ok || address.Value != "" {
		t.Fatal("Enter with no match did not open a blank custom endpoint")
	}
}

func TestServiceChooserCancelAccountAndClassifier(t *testing.T) {
	st, tt := openModels(t)
	click(t, tt, "添加服务")
	tt.Type("copilot")
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "登录")
	// The SDK asks for an enterprise domain before making a network request.
	waitModels(t, tt, func() bool { return tt.HasText("GitHub Enterprise") })
	tt.Key(0, ui.KeyEscape)
	if !tt.HasExactText("添加 AI 服务") || tt.HasText("GitHub Enterprise") {
		t.Fatal("cancel must dismiss the active prompt and keep the chooser")
	}
	click(t, tt, "搜索服务商")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("typesafe")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasExactText("测试并保存") || tt.HasExactText("获取模型") {
		t.Fatal("classifier should request a key, not a chat model list")
	}
	tt.Type("test-jev-secret")
	if strings.Contains(strings.Join(tt.Texts(), " "), "test-jev-secret") {
		t.Fatal("visible classifier key")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText("还没有添加 AI 服务") || st.ModelSettings().HasJev || tt.HasText("GitHub Enterprise") {
		t.Fatal("cancelled dialog left an account or classifier behind")
	}
}

func TestImageModelRow(t *testing.T) {
	st, tt := openModels(t)
	check := func(status string, picker bool) {
		t.Helper()
		tt.Frame()
		if _, ok := tt.AccessNamed("默认生图模型"); ok != picker || !tt.HasExactText(status) {
			t.Fatalf("expected image status %q and selector %t, got %v", status, picker, tt.Texts())
		}
	}
	check("暂无可用的生图模型。请在服务商的模型设置中选择「设为生图模型」。", false)
	service := wakanda.Provider{Name: "Example", API: wakanda.Completions, BaseURL: "https://example.invalid", Enabled: true, Models: []wakanda.Model{{ID: "image-1", Image: true}}}
	if err := st.models.store.Save(service, nil); err != nil {
		t.Fatal(err)
	}
	st.models.publish()
	check("Example · image-1", false)
	click(t, tt, "启用服务 Example")
	waitModels(t, tt, func() bool { return !st.models.busy.Peek() })
	check("暂不可用", false)
	click(t, tt, "启用服务 Example")
	waitModels(t, tt, func() bool { return !st.models.busy.Peek() })
	check("Example · image-1", false)
	service = st.models.store.Snapshot().Providers[0]
	service.Models = append(service.Models, wakanda.Model{ID: "image-2", Image: true})
	if err := st.models.store.Save(service, nil); err != nil {
		t.Fatal(err)
	}
	st.models.publish()
	check("Example · image-1", true)
	click(t, tt, "默认生图模型")
	click(t, tt, "Example · image-2")
	waitModels(t, tt, func() bool { return !st.models.busy.Peek() })
	check("Example · image-2", true)
}
