package pigadapter

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProviderModelDiscovery(t *testing.T) {
	for _, tc := range []struct{ api, path, header, want, payload string }{
		{"openai-completions", "/models", "Authorization", "Bearer demo", `{"data":[{"id":"chat"}]}`},
		{"openai-responses", "/models", "Authorization", "Bearer demo", `{"data":[{"id":"chat"}]}`},
		{"anthropic-messages", "/v1/models", "x-api-key", "demo", `{"data":[{"id":"chat","display_name":"Chat"}]}`},
		{"google-generative-ai", "/models", "x-goog-api-key", "demo", `{"models":[{"name":"models/chat","displayName":"Chat","inputTokenLimit":8192,"outputTokenLimit":1024}]}`},
	} {
		t.Run(tc.api, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.RequestURI() != tc.path || r.Header.Get(tc.header) != tc.want {
					t.Error("unexpected discovery request")
				}
				fmt.Fprint(w, tc.payload)
			}))
			defer srv.Close()
			models, err := Discover(t.Context(), srv.URL, tc.api, "demo")
			if err != nil || len(models) != 1 || models[0].ID != "chat" {
				t.Fatalf("parsed models %v: %v", models, err)
			}
		})
	}
}
