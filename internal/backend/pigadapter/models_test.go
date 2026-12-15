package pigadapter

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/MichaelKinsy/PiG/ai"
	"github.com/MichaelKinsy/PiG/coding"
)

func TestDesktopConfigWorksWithPiG(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PIG_CODING_AGENT_DIR", t.TempDir())
	p := Provider{ID: "svc-test", Name: "Local", API: "openai-completions", BaseURL: "https://example.invalid/v1", Models: []Model{{ID: "chat-1", Name: "One", ContextWindow: 32000, MaxTokens: 1000, Vision: true, Reasoning: true}, {ID: "image-1", Image: true}}}
	data, err := EncodeModels([]Provider{p})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "models.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := SetKey(t.Context(), dir, p.ID, "test-token"); err != nil {
		t.Fatal(err)
	}
	rt, err := coding.CreateModelRuntime(t.Context(), coding.CreateModelRuntimeOptions{AuthPath: filepath.Join(dir, "auth.json"), ModelsPath: new(&path)})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	models, err := rt.GetAvailable(t.Context(), p.ID)
	if err != nil || len(models) != 1 {
		t.Fatalf("PiG loaded %d models, err=%v; config=%s", len(models), err, data)
	}
	m := models[0]
	if m.ID != "chat-1" || m.DisplayName != "One" || m.ProviderMeta.BaseURL != p.BaseURL || m.Capabilities.ContextWindow != 32000 || m.Capabilities.MaxOutputTokens != 1000 || !m.ProviderMeta.Reasoning || !slices.Contains(m.Input, "image") {
		t.Fatalf("unexpected model %q/%q, capabilities %+v", m.ID, m.DisplayName, m.Capabilities)
	}
	if err := SetKey(t.Context(), dir, p.ID, ""); err != nil {
		t.Fatal(err)
	}
	if k, err := Key(t.Context(), dir, p.ID); k != "" || err != nil {
		t.Fatal("deleted key still available")
	}
}

func TestOfflineCatalog(t *testing.T) {
	t.Setenv("PIG_CODING_AGENT_DIR", t.TempDir())
	list, err := Catalog(t.Context(), t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, provider := range []string{"openai", "anthropic", "google"} {
		if !slices.ContainsFunc(list, func(p Provider) bool { return p.ID == provider && len(p.Models) > 0 }) {
			t.Errorf("missing preset %s", provider)
		}
	}
	if len(list) == 0 {
		t.Fatal("empty catalog")
	}
}

func TestNoKeyExpansion(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"!command", "$NAME", "${NAME}"} {
		if SetKey(t.Context(), dir, "svc-test", key) == nil {
			t.Error("accepted expression")
		}
	}
	store, err := ai.NewAuthStorage(filepath.Join(dir, "auth.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Set("svc-test", ai.Credential{Type: ai.CredentialAPIKey, Key: "$TEST_CREDENTIAL"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Key(context.Background(), dir, "svc-test"); err == nil {
		t.Error("read a key expression")
	}
}
