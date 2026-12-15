package wakanda

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"slices"
	"strings"
)

// Only read fields that can be reviewed in the editor. Credentials, headers,
// environment lookups, and scripts from the source never enter a draft.
type importService struct {
	Name    string `json:"name"`
	URL     string `json:"baseUrl"`
	API     string `json:"api"`
	Style   string `json:"apiStyle"`
	NPM     string `json:"npm"`
	Options struct {
		URL string `json:"baseURL"`
	} `json:"options"`
	Models jsontext.Value `json:"models"`
}

func ParseModelImport(data []byte) ([]Provider, error) {
	invalid := errors.New("请选择包含有效服务地址的 PiG、OpenCode 或兼容 JSON 配置")
	if len(data) > 4<<20 {
		return nil, errors.New("模型配置不能超过 4 MB")
	}
	var file struct {
		Providers jsontext.Value           `json:"providers"`
		OpenCode  map[string]importService `json:"provider"`
		Env       struct {
			URL   string `json:"ANTHROPIC_BASE_URL"`
			Model string `json:"ANTHROPIC_MODEL"`
		} `json:"env"`
	}
	if json.Unmarshal(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), &file) != nil {
		return nil, invalid
	}
	var result []Provider
	add := func(id string, in importService) {
		p := Provider{Name: strings.TrimSpace(in.Name), BaseURL: in.URL, Enabled: true}
		if p.Name == "" {
			p.Name = id
		}
		if p.BaseURL == "" {
			p.BaseURL = in.Options.URL
		}
		api := in.API
		if api == "" {
			api = in.Style
		}
		if api == "" {
			api = in.NPM
		}
		switch api {
		case Completions, "chat_completions", "@ai-sdk/openai-compatible", "@ai-sdk/openrouter":
			p.API = Completions
		case Responses, "responses", "@ai-sdk/openai":
			p.API = Responses
		case Anthropic, "anthropic_messages", "@ai-sdk/anthropic":
			p.API = Anthropic
		case Google, "google_generative_ai", "@ai-sdk/google":
			p.API = Google
		default:
			return
		}
		base, err := Endpoint(p.BaseURL, p.API)
		if err != nil || strings.ContainsAny(base, "${}") {
			return
		}
		p.BaseURL = base
		p.Models = importModels(in.Models)
		result = append(result, p)
	}
	providers := file.OpenCode
	switch file.Providers.Kind() {
	case '{':
		providers = nil
		if json.Unmarshal(file.Providers, &providers) != nil {
			return nil, invalid
		}
	case '[':
		var list []importService
		if json.Unmarshal(file.Providers, &list) != nil {
			return nil, invalid
		}
		for _, entry := range list {
			add(entry.URL, entry)
		}
	}
	for _, id := range sortedKeys(providers) {
		add(id, providers[id])
	}
	if url, err := Endpoint(file.Env.URL, Anthropic); err == nil && file.Env.Model != "" && !strings.ContainsAny(url+file.Env.Model, "${}") {
		result = append(result, Provider{Name: "Claude Code", BaseURL: url, API: Anthropic, Enabled: true, Models: []Model{{ID: file.Env.Model, Name: file.Env.Model}}})
	}
	if len(result) == 0 {
		return nil, invalid
	}
	return result, nil
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func importModels(raw jsontext.Value) []Model {
	var result []Model
	seen := map[string]bool{}
	add := func(id string, raw jsontext.Value) {
		var item struct {
			ID        string   `json:"id"`
			ModelID   string   `json:"modelId"`
			Name      string   `json:"name"`
			Type      string   `json:"type"`
			Input     []string `json:"input"`
			Reasoning bool     `json:"reasoning"`
			Context   int      `json:"contextWindow"`
			Tokens    int      `json:"maxTokens"`
		}
		if raw.Kind() == '"' {
			if json.Unmarshal(raw, &id) != nil {
				return
			}
		} else if json.Unmarshal(raw, &item) != nil {
			return
		}
		if id == "" {
			id = item.ID
		}
		if id == "" {
			id = item.ModelID
		}
		id = strings.TrimSpace(id)
		if id == "" || seen[id] || strings.ContainsAny(id, "$\r\n\t") {
			return
		}
		seen[id] = true
		if item.Name == "" {
			item.Name = id
		}
		result = append(result, Model{ID: id, Name: item.Name, ContextWindow: item.Context, MaxTokens: item.Tokens, Reasoning: item.Reasoning, Vision: slices.Contains(item.Input, "image"), Image: item.Type == "image"})
	}
	switch raw.Kind() {
	case '[':
		var items []jsontext.Value
		if json.Unmarshal(raw, &items) == nil {
			for _, v := range items {
				add("", v)
			}
		}
	case '{':
		var items map[string]jsontext.Value
		if json.Unmarshal(raw, &items) == nil {
			for _, id := range sortedKeys(items) {
				add(id, items[id])
			}
		}
	}
	return result
}
