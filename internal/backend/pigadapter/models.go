// Package pigadapter binds desktop model preferences to the public PiG SDK.
package pigadapter

import (
	"context"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MichaelKinsy/PiG/ai"
	"github.com/MichaelKinsy/PiG/coding"
)

type Model struct {
	ID, Name                 string
	Image                    bool
	ContextWindow, MaxTokens int
	Reasoning, Vision        bool
}

type Provider struct {
	ID, Name, BaseURL, API string
	Models                 []Model
}

func chatModel(m *ai.Model) Model {
	name := m.DisplayName
	if name == "" {
		name = m.ID
	}
	return Model{
		ID: m.ID, Name: name, ContextWindow: m.Capabilities.ContextWindow,
		MaxTokens: m.Capabilities.MaxOutputTokens, Reasoning: m.ProviderMeta.Reasoning,
		Vision: m.Capabilities.SupportsImages || slices.Contains(m.Input, "image"),
	}
}

// Catalog never reads another PiG installation's models.json or auth.json.
func Catalog(ctx context.Context, dir string, refresh bool) ([]Provider, error) {
	if os.MkdirAll(dir, 0700) != nil {
		return nil, errors.New("无法创建模型目录")
	}
	rt, err := coding.CreateModelRuntime(ctx, coding.CreateModelRuntimeOptions{
		Credentials: ai.NewInMemoryCredentialStore(), ModelsPath: new((*string)(nil)),
		ModelsStore:     ai.NewFileModelsStore(filepath.Join(dir, "models-store.json")),
		RefreshOnCreate: new(false),
	})
	if err != nil {
		return nil, errors.New("无法初始化 PiG 模型目录")
	}
	defer rt.Close()
	result := rt.Refresh(ctx, ai.ModelsRefreshOptions{AllowNetwork: &refresh, Force: &refresh})
	if result.Aborted || ctx.Err() != nil {
		return nil, errors.New("模型目录更新超时或已取消")
	}
	if len(result.Errors) > 0 && refresh {
		return nil, errors.New("部分服务商目录更新失败，请检查网络后重试")
	}
	var list []Provider
	for _, source := range rt.GetProviders() {
		if source.Auth.APIKey == nil {
			continue
		}
		groups := make(map[string]*Provider)
		var images []Model
		for _, v := range rt.GetAllModels(source.ID) {
			switch m := v.(type) {
			case *ai.Model:
				api := string(m.ProviderMeta.API)
				switch api {
				case "openai-completions", "openai-responses", "anthropic-messages", "google-generative-ai":
				default:
					continue
				}
				group := groups[api]
				if group == nil {
					base := m.ProviderMeta.BaseURL
					if base == "" {
						base = source.BaseURL
					}
					if base == "" {
						continue
					}
					group = &Provider{ID: source.ID, Name: source.Name, API: api, BaseURL: base}
					if group.Name == "" {
						group.Name = source.ID
					}
					if source.ID == "google" {
						group.Name = "Google Gemini"
					}
					groups[api] = group
				}
				group.Models = append(group.Models, chatModel(m))
			case *ai.ImageModel:
				images = append(images, Model{ID: m.ID, Name: m.Name, Image: true})
			}
		}
		// A gateway can publish more than one wire protocol. Do not discard
		// the other groups or attach a model to the wrong API.
		for _, api := range []string{"openai-completions", "openai-responses", "anthropic-messages", "google-generative-ai"} {
			group := groups[api]
			if group == nil {
				continue
			}
			if len(groups) > 1 {
				group.ID += "-" + api
				group.Name += " · " + api
			}
			group.Models = append(group.Models, images...)
			images = nil
			list = append(list, *group)
		}
	}
	if len(list) == 0 {
		return nil, errors.New("PiG 未返回可用的模型目录")
	}
	return list, nil
}

// models.json defines custom chat models. The desktop keeps image selections
// separately: a chat protocol is not an image generation implementation.
func EncodeModels(providers []Provider) ([]byte, error) {
	type definition struct {
		ID        string   `json:"id"`
		Name      string   `json:"name"`
		Input     []string `json:"input"`
		Reasoning bool     `json:"reasoning"`
		Context   int      `json:"contextWindow,omitzero"`
		MaxTokens int      `json:"maxTokens,omitzero"`
	}
	type service struct {
		BaseURL string       `json:"baseUrl"`
		API     string       `json:"api"`
		Models  []definition `json:"models"`
	}
	config := make(map[string]service)
	for _, v := range providers {
		entry := service{BaseURL: v.BaseURL, API: v.API}
		for _, m := range v.Models {
			if m.Image {
				continue
			}
			input := []string{"text"}
			if m.Vision {
				input = append(input, "image")
			}
			entry.Models = append(entry.Models, definition{m.ID, m.Name, input, m.Reasoning, m.ContextWindow, m.MaxTokens})
		}
		if len(entry.Models) > 0 {
			config[v.ID] = entry
		}
	}
	return json.Marshal(map[string]any{"providers": config}, json.Deterministic(true))
}

// Use the storage's raw, locked value. AuthStorage.Read resolves shell and
// environment references, which are not accepted in desktop key fields.
func Key(ctx context.Context, dir, id string) (string, error) {
	store, err := ai.NewAuthStorage(filepath.Join(dir, "auth.json"))
	if err != nil {
		return "", err
	}
	credential, err := store.Modify(ctx, id, func(*ai.Credential) (*ai.Credential, error) { return nil, nil })
	if err != nil || credential == nil {
		return "", err
	}
	if credential.Type != ai.CredentialAPIKey || !literalKey(credential.Key) {
		return "", errors.New("模型服务只接受直接输入的 API Key")
	}
	return credential.Key, nil
}

func literalKey(key string) bool {
	return !strings.HasPrefix(key, "!") && !strings.ContainsAny(key, "$\r\n\x00")
}

func SetKey(ctx context.Context, dir, id, key string) error {
	if !literalKey(key) {
		return errors.New("请填写实际的 API Key，不支持命令或变量引用")
	}
	store, err := ai.NewAuthStorage(filepath.Join(dir, "auth.json"))
	if err != nil {
		return err
	}
	if key == "" {
		return store.Delete(ctx, id)
	}
	_, err = store.Modify(ctx, id, func(*ai.Credential) (*ai.Credential, error) {
		return &ai.Credential{Type: ai.CredentialAPIKey, Key: key}, nil
	})
	return err
}
