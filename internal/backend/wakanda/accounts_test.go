package wakanda

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withSubscription(t *testing.T) string {
	t.Helper()
	t.Setenv("PIG_CODING_AGENT_DIR", t.TempDir())
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "pig"), 0700); err != nil {
		t.Fatal(err)
	}
	fixture := `{"github-copilot":{"type":"oauth","access":"test-access","refresh":"test-refresh"},"typesafe":{"type":"api_key","key":"test-jev"}}`
	if err := os.WriteFile(filepath.Join(dir, "pig", "auth.json"), []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSubscriptionPreferencesAndLogout(t *testing.T) {
	dir := withSubscription(t)
	s := modelStore(t, dir)
	state := s.Snapshot()
	if len(state.Providers) != 1 || !state.HasJev {
		t.Fatal("expected a subscription and a separate classifier")
	}
	account := state.Providers[0]
	if !account.Enabled || !account.Subscription || account.Name != "GitHub Copilot" || len(account.Models) == 0 {
		t.Fatal("missing signed-in service or its models")
	}
	if s.Delete(account.ID) == nil || s.Save(account, new("replacement")) == nil {
		t.Fatal("API key actions must not edit subscriptions")
	}
	if err := s.Save(exampleProvider(), nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(account.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.Enable(account.ID, false); err != nil {
		t.Fatal(err)
	}
	s = modelStore(t, dir)
	if got := s.Snapshot().Providers; len(got) != 2 || got[1].ID != account.ID || got[1].Enabled {
		t.Fatal("subscription order or disabled state not restored")
	}
	for _, file := range []string{settingsFile, "models.json"} {
		data, err := os.ReadFile(filepath.Join(dir, "pig", file))
		if err != nil {
			t.Fatal(err)
		}
		for _, forbidden := range []string{"test-access", "test-refresh", "test-jev", account.Models[0].ID} {
			if strings.Contains(string(data), forbidden) {
				t.Fatalf("credential or SDK-owned model escaped into %s", file)
			}
		}
		if file == "models.json" && strings.Contains(string(data), account.ID) {
			t.Fatal("subscription saved as custom API service")
		}
	}
	if err := s.ChangeAccount(t.Context(), account.ID, nil); err != nil {
		t.Fatal(err)
	}
	if got := modelStore(t, dir).Snapshot(); len(got.Providers) != 1 || got.Providers[0].Subscription || !got.HasJev {
		t.Fatal("logout must remove only the selected subscription")
	}
	if err := s.SaveJev(t.Context(), ""); err != nil || modelStore(t, dir).Snapshot().HasJev {
		t.Fatal("classifier key not removed", err)
	}
}

func TestLogoutCommittedBeforeSettingsWriteFailure(t *testing.T) {
	dir := withSubscription(t)
	s := modelStore(t, dir)
	if err := os.Mkdir(filepath.Join(dir, "pig", settingsFile), 0700); err != nil {
		t.Fatal(err)
	}
	err := s.ChangeAccount(t.Context(), "github-copilot", nil)
	if !errors.Is(err, ErrAccountSync) || len(s.Snapshot().Providers) != 0 {
		t.Fatalf("logout was committed, should only ask to refresh models: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "pig", "auth.json"))
	if err != nil || strings.Contains(string(data), "github-copilot") {
		t.Fatal("failed settings sync restored the credential")
	}
}
