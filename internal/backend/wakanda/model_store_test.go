package wakanda

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func modelStore(t *testing.T, dir string) *ModelStore {
	t.Helper()
	s, err := OpenModels(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func exampleProvider() Provider {
	return Provider{Name: "Example", API: Completions, BaseURL: "https://example.invalid/v1/chat/completions", Enabled: true, Models: []Model{{ID: "chat"}, {ID: "image", Image: true}}}
}

func TestSaveAndReopenModels(t *testing.T) {
	dir := t.TempDir()
	s := modelStore(t, dir)
	secret := "local-test-secret"
	p := exampleProvider()
	if err := s.Save(p, &secret); err != nil {
		t.Fatal(err)
	}
	p.Name = "Second"
	if err := s.Save(p, nil); err != nil {
		t.Fatal(err)
	}
	state := s.Snapshot()
	first, second := state.Providers[0], state.Providers[1]
	if first.ID == second.ID || first.BaseURL != "https://example.invalid/v1" || !first.HasKey || second.HasKey {
		t.Fatal("wrong provider identity, endpoint or key state")
	}
	if err := s.ChooseImage(ModelRef{second.ID, "image"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(second.ID, -1); err != nil {
		t.Fatal(err)
	}
	s = modelStore(t, dir)
	reopened := s.Snapshot()
	if reopened.Providers[0].ID != second.ID || reopened.Image.ProviderID != second.ID || !reopened.Providers[1].HasKey {
		t.Fatal("lost order, credential or image choice")
	}
	if err := s.Enable(second.ID, false); err != nil {
		t.Fatal(err)
	}
	if s.Snapshot().Image.ProviderID != first.ID {
		t.Fatal("disabled provider is still the image default")
	}
	for _, file := range []string{settingsFile, "models.json"} {
		data, err := os.ReadFile(filepath.Join(dir, "pig", file))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), secret) {
			t.Error("credential escaped SDK storage")
		}
		if file == "models.json" && (strings.Contains(string(data), second.ID) || !strings.Contains(string(data), first.ID) || strings.Contains(string(data), `"id":"image"`)) {
			t.Error("inactive or image-only model in active SDK chat list")
		}
	}
	if err := s.Delete(first.ID); err != nil {
		t.Fatal(err)
	}
	if got := modelStore(t, dir).Snapshot(); len(got.Providers) != 1 || got.Image != (ModelRef{}) {
		t.Fatal("deleted service was restored")
	}
	data, err := os.ReadFile(filepath.Join(dir, "pig", "auth.json"))
	if err != nil || strings.Contains(string(data), secret) {
		t.Error("deleted provider credential not removed")
	}
}

func TestRejectBadModelsWithoutOverwritingSavedSettings(t *testing.T) {
	dir := t.TempDir()
	s := modelStore(t, dir)
	if err := s.Save(exampleProvider(), new("test-key")); err != nil {
		t.Fatal(err)
	}
	before := s.Snapshot()
	for _, url := range []string{"", "ftp://example.invalid", "https://u:pass@x.invalid", "https://x.invalid?token=a", "https://changed.invalid/v1"} {
		p := before.Providers[0]
		p.BaseURL = url
		if s.Save(p, nil) == nil {
			t.Errorf("accepted %s", url)
		}
	}
	if err := s.Save(before.Providers[0], new("!command")); err == nil {
		t.Error("key expression accepted")
	}
	if got := modelStore(t, dir).Snapshot(); !reflect.DeepEqual(got, before) {
		t.Fatal("invalid edit changed saved state")
	}
}

func TestFailedWritePreservesProviderAndKey(t *testing.T) {
	dir := t.TempDir()
	s := modelStore(t, dir)
	if err := s.Save(exampleProvider(), new("old")); err != nil {
		t.Fatal(err)
	}
	before := s.Snapshot()
	path := filepath.Join(dir, "pig", settingsFile)
	if err := os.Rename(path, path+".bak"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	p := before.Providers[0]
	p.Name = "New"
	p.Models = []Model{{ID: "new-model"}}
	if err := s.Save(p, new("new-token")); err == nil {
		t.Fatal("reported successful write to a directory")
	}
	if !reflect.DeepEqual(before, s.Snapshot()) {
		t.Fatal("published a failed change")
	}
	data, err := os.ReadFile(filepath.Join(dir, "pig", "models.json"))
	if err != nil || strings.Contains(string(data), "new-model") {
		t.Error("SDK projection not restored")
	}
	data, err = os.ReadFile(filepath.Join(dir, "pig", "auth.json"))
	if err != nil || !strings.Contains(string(data), "old") || strings.Contains(string(data), "new-token") {
		t.Error("credential not restored")
	}
}

func TestDiscoverDoesNotForwardSavedKeys(t *testing.T) {
	s := modelStore(t, t.TempDir())
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("request reached an unapproved origin") }))
	defer other.Close()
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fake-token" {
			t.Error("missing credential")
		}
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"a"},{"id":"a"},{"id":"b"}]}`)
		case "/redir/models":
			http.Redirect(w, r, other.URL, 302)
		default:
			http.Error(w, "fake-token", 403)
		}
	}))
	defer host.Close()
	v := exampleProvider()
	v.BaseURL = host.URL + "/v1"
	if err := s.Save(v, new("fake-token")); err != nil {
		t.Fatal(err)
	}
	p := s.Snapshot().Providers[0]
	models, err := s.Discover(t.Context(), p, nil)
	if err != nil || len(models) != 2 || models[0].ID != "a" || models[1].ID != "b" {
		t.Fatalf("discovery = %+v, %v", models, err)
	}
	p.BaseURL = other.URL
	if _, err := s.Discover(t.Context(), p, nil); err == nil {
		t.Error("accepted a changed endpoint")
	}
	for _, path := range []string{"/redir", "/forbidden"} {
		p.BaseURL = host.URL + path
		if _, err := s.Discover(t.Context(), p, new("fake-token")); err == nil || strings.Contains(err.Error(), "fake-token") {
			t.Error("unsafe response handling")
		}
	}
}

func TestImportProjection(t *testing.T) {
	for _, data := range []string{
		`{"providers":{"test":{"baseUrl":"https://example.invalid","api":"openai-completions","apiKey":"!forbidden","models":[{"id":"chat"}]}}}`,
		`{"provider":{"test":{"npm":"@ai-sdk/openai-compatible","options":{"baseURL":"https://example.invalid","apiKey":"forbidden"},"models":{"chat":{}}}}}`,
		`{"providers":[{"name":"test","baseUrl":"https://example.invalid","apiStyle":"responses","models":["chat"]}]}`,
		`{"env":{"ANTHROPIC_BASE_URL":"https://example.invalid","ANTHROPIC_MODEL":"chat","ANTHROPIC_AUTH_TOKEN":"forbidden"}}`,
	} {
		list, err := ParseModelImport([]byte(data))
		if err != nil || len(list) != 1 || len(list[0].Models) != 1 || list[0].Models[0].ID != "chat" || list[0].ID != "" || list[0].HasKey {
			t.Errorf("invalid decoded candidate %v: %v", list, err)
		}
		encoded, _ := json.Marshal(list)
		if strings.Contains(string(encoded), "forbidden") {
			t.Fatal("import included credential")
		}
	}
	for _, bad := range []string{`{`, `{"providers":{}}`, `{"providers":{"x":{"baseUrl":"https://example.invalid?token=secret","api":"responses"}}}`} {
		if _, err := ParseModelImport([]byte(bad)); err == nil {
			t.Fatal("accepted invalid configuration")
		}
	}
}
