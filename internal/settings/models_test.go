package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func waitModels(t *testing.T, tt *ui.Tester, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatal("model settings did not settle", tt.Texts())
		}
		tt.Frame()
	}
}

func openModels(t *testing.T) (*Settings, *ui.Tester) {
	t.Helper()
	t.Setenv("WAKANDA_PIG_CONFIG_DIR", t.TempDir())
	t.Setenv("PIG_CODING_AGENT_DIR", t.TempDir())
	st, tt := setup(t)
	tt.Resize(900, 620)
	click(t, tt, "模型")
	waitModels(t, tt, func() bool { return !st.models.loading.Peek() })
	if err := st.models.problem.Peek(); err != "" {
		t.Fatal(err)
	}
	return st, tt
}

func TestEditServiceAndChooseImageAtMinimumSize(t *testing.T) {
	st, tt := openModels(t)
	click(t, tt, "添加服务")
	click(t, tt, "自定义服务")
	for _, field := range []struct{ label, value string }{{"服务名称", "测试服务"}, {"服务地址", "https://example.invalid/v1"}, {"API Key", "test-only-key"}} {
		click(t, tt, field.label)
		tt.Type(field.value)
	}
	if strings.Contains(strings.Join(tt.Texts(), " "), "test-only-key") {
		t.Fatal("visible API key")
	}
	click(t, tt, "保存服务")
	waitModels(t, tt, func() bool { return !st.models.busy.Peek() })
	if !tt.HasText("请至少选择") {
		t.Fatal("no feedback for an empty provider")
	}
	click(t, tt, "手动添加")
	click(t, tt, "模型 ID")
	tt.Type("custom-image")
	click(t, tt, "设为生图模型")
	click(t, tt, "确定")
	click(t, tt, "保存服务")
	waitModels(t, tt, func() bool { return !st.models.busy.Peek() })
	if !tt.HasExactText("测试服务") || st.models.state.Peek().Image.ModelID != "custom-image" {
		t.Fatal("no saved image model", tt.Texts())
	}
	click(t, tt, "编辑服务 测试服务")
	if key, _ := tt.AccessNamed("API Key"); key.Value != "" {
		t.Fatal("editor prefilled a stored credential")
	}
	click(t, tt, "设置模型 custom-image")
	click(t, tt, "显示名称")
	tt.Type(" updated")
	click(t, tt, "确定")
	click(t, tt, "取消")
	if tt.HasText("updated") {
		t.Fatal("cancelled edit changed saved model")
	}
	click(t, tt, "更多操作 测试服务")
	click(t, tt, "复制服务")
	if name, ok := tt.AccessNamed("服务名称"); !ok || name.Value != "测试服务 副本" || tt.HasExactText("清除密钥") {
		t.Fatalf("wrong copied name %q, existing key control %v", name.Value, tt.HasExactText("清除密钥"))
	}
	click(t, tt, "取消")
	click(t, tt, "更多操作 测试服务")
	click(t, tt, "删除服务")
	click(t, tt, "确认删除")
	waitModels(t, tt, func() bool { return !st.models.busy.Peek() })
	if !tt.HasText("还没有添加 AI 服务") || tt.HasExactText("测试服务") {
		t.Fatal("service not deleted")
	}
	if writes := tt.OwnedWrites(); len(writes) != 0 {
		t.Errorf("writes in render %v", writes)
	}
}

func TestChooseBuiltinAndPreviewImport(t *testing.T) {
	st, tt := openModels(t)
	click(t, tt, "添加服务")
	click(t, tt, "搜索服务商")
	tt.Type("openai")
	click(t, tt, "选择 OpenAI")
	if !tt.HasText("OpenAI Responses") {
		t.Fatal("missing SDK protocol")
	}
	var first string
	for _, el := range tt.AccessAll() {
		if strings.HasPrefix(el.Name, "添加模型 ") {
			first = el.Name
			break
		}
	}
	if first == "" {
		t.Fatal("no models in preset")
	}
	click(t, tt, first)
	click(t, tt, "保存服务")
	waitModels(t, tt, func() bool { return !st.models.busy.Peek() })
	if !tt.HasText("1 个模型") {
		t.Fatal("selected model was not saved", tt.Texts())
	}
	tt.SetClipboard(`{"providers":{"Demo":{"api":"openai-completions","apiKey":"not-for-display","baseUrl":"https://test.invalid","models":[{"id":"m2"}]}}}`)
	click(t, tt, "从其他工具导入")
	click(t, tt, "从剪贴板读取")
	waitModels(t, tt, func() bool { return tt.HasExactText("Demo") })
	click(t, tt, "导入 Demo")
	if !tt.HasText("m2") || tt.HasText("not-for-display") {
		t.Fatal("unexpected import preview")
	}
	click(t, tt, "取消")
	if len(st.models.state.Peek().Providers) != 1 {
		t.Fatal("preview persisted without a save")
	}
}

func TestInvalidSettingsDoNotEnableWrites(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WAKANDA_PIG_CONFIG_DIR", dir)
	if err := os.Mkdir(filepath.Join(dir, "pig"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "pig", "model-services.json")
	if err := os.WriteFile(path, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	_, tt := setup(t)
	click(t, tt, "模型")
	if !tt.HasText("模型配置无法读取") || tt.HasExactText("添加服务") {
		t.Fatal("invalid config not reported")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "bad" {
		t.Fatal("damaged file overwritten")
	}
}
