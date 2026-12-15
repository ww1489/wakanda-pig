package pigadapter

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MichaelKinsy/PiG/ai"
)

func TestSubscriptionCatalogAndLogout(t *testing.T) {
	t.Setenv("PIG_CODING_AGENT_DIR", t.TempDir())
	dir := t.TempDir()
	store, err := ai.NewAuthStorage(filepath.Join(dir, "auth.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range Subscriptions() {
		if err := store.Set(v.ID, ai.Credential{Type: ai.CredentialOAuth, Access: "fake-access", Refresh: "fake-refresh"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := SetKey(t.Context(), dir, "typesafe", "test-only"); err != nil {
		t.Fatal(err)
	}
	accounts, jev, err := Accounts(t.Context(), dir)
	if err != nil || len(accounts) != 9 || !jev {
		t.Fatalf("%d accounts, jev %v: %v", len(accounts), jev, err)
	}
	for _, a := range accounts {
		if a.Name == "" || len(a.Models) == 0 {
			t.Errorf("missing name or model choices for %s", a.ID)
		}
	}
	if err := ChangeAccount(t.Context(), dir, "typesafe", nil); err == nil {
		t.Fatal("subscription logout accepted a classifier")
	}
	if err := ChangeAccount(t.Context(), dir, "openai", nil); err != nil {
		t.Fatal(err)
	}
	if _, present, err := store.GetRaw("openai"); err != nil || present {
		t.Fatal("SDK still has logged out account", err)
	}
}

func TestCancelLoginAtFirstSDKPrompt(t *testing.T) {
	t.Setenv("PIG_CODING_AGENT_DIR", t.TempDir())
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	asked := make(chan LoginPrompt, 1)
	err := ChangeAccount(ctx, dir, "github-copilot", &LoginUI{
		Notify: func(LoginNotice) {},
		Prompt: func(_ context.Context, p LoginPrompt) (string, error) {
			asked <- p
			cancel()
			return "", context.Canceled
		},
	})
	if err == nil || len(asked) != 1 || (<-asked).Message == "" {
		t.Fatalf("expected a cancellable SDK prompt: %v", err)
	}
	if accounts, _, err := Accounts(t.Context(), dir); err != nil || len(accounts) != 0 {
		t.Fatal("cancelled login saved credentials")
	}
}

type jevTransport func(*http.Request) (*http.Response, error)

func (f jevTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestJevProbe(t *testing.T) {
	client := &http.Client{Transport: jevTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://api.typesafe.ai/v1/systemone" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("wrong classifier request", r.URL)
		}
		body := `{"answers":{"reachable":{"type":"noul","noul":0.97}}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})}
	if err := probeJev(t.Context(), "test-key", client); err != nil {
		t.Fatal(err)
	}
}
