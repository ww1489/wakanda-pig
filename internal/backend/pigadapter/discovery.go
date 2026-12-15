package pigadapter

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Discover reads only the provider's published model list. It never sends a
// completion or follows a redirect with the user's credential.
func Discover(ctx context.Context, base, api, key string) ([]Model, error) {
	if !literalKey(key) {
		return nil, errors.New("请直接输入 API Key，不支持命令或变量引用")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	// StepFun Plan uses Messages for generation, but lists models with a Bearer token.
	if base == "https://api.stepfun.com/step_plan/v1" && api == "anthropic-messages" {
		api = "openai-completions"
	}
	path := "/models"
	if api == "anthropic-messages" && !strings.HasSuffix(base, "/v1") {
		path = "/v1/models"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return nil, errors.New("服务地址格式不正确")
	}
	req.Header.Set("Accept", "application/json")
	switch api {
	case "anthropic-messages":
		req.Header.Set("anthropic-version", "2023-06-01")
		if key != "" {
			req.Header.Set("x-api-key", key)
		}
	case "google-generative-ai":
		if key != "" {
			req.Header.Set("x-goog-api-key", key)
		}
	default:
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, errors.New("获取模型已取消或超时")
		}
		return nil, errors.New("连接失败，请检查服务地址、网络和证书")
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return nil, errors.New("服务拒绝访问，请检查 API Key 和权限")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取模型失败（HTTP %d），可手动添加模型", resp.StatusCode)
	}
	var list struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"display_name"`
		} `json:"data"`
		Models []struct {
			Name        string   `json:"name"`
			DisplayName string   `json:"displayName"`
			Input       int      `json:"inputTokenLimit"`
			Output      int      `json:"outputTokenLimit"`
			Methods     []string `json:"supportedGenerationMethods"`
		} `json:"models"`
	}
	const maxResponse = 4 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil || len(data) > maxResponse || json.Unmarshal(data, &list) != nil {
		return nil, errors.New("服务未返回有效的模型列表，可手动添加模型")
	}
	seen := make(map[string]bool)
	var result []Model
	add := func(m Model) {
		m.ID = strings.TrimSpace(m.ID)
		if m.ID == "" || seen[m.ID] {
			return
		}
		seen[m.ID] = true
		if m.Name == "" {
			m.Name = m.ID
		}
		result = append(result, m)
	}
	for _, item := range list.Data {
		add(Model{ID: item.ID, Name: item.Name})
	}
	for _, item := range list.Models {
		add(Model{ID: strings.TrimPrefix(item.Name, "models/"), Name: item.DisplayName, ContextWindow: item.Input, MaxTokens: item.Output, Image: slices.Contains(item.Methods, "predict")})
	}
	if len(result) == 0 {
		return nil, errors.New("服务没有返回可用模型，可手动添加模型")
	}
	return result, nil
}
