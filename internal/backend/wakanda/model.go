// Package wakanda owns the desktop's model settings and provider choices.
package wakanda

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	Completions = "openai-completions"
	Responses   = "openai-responses"
	Anthropic   = "anthropic-messages"
	Google      = "google-generative-ai"
)

type Model struct {
	ID, Name                 string
	Image                    bool
	ContextWindow, MaxTokens int
	Reasoning, Vision        bool
}

type Provider struct {
	ID, Name, BaseURL, API string
	Enabled                bool
	HasKey                 bool `json:"-"`
	Subscription           bool `json:",omitzero"`
	Models                 []Model
}

type ModelRef struct{ ProviderID, ModelID string }

type ModelSettings struct {
	Providers []Provider
	Image     ModelRef
	UpdatedAt time.Time
	HasJev    bool `json:"-"`
}

func (s ModelSettings) index(id string) int {
	return slices.IndexFunc(s.Providers, func(p Provider) bool { return p.ID == id })
}

func (s ModelSettings) SignedIn(id string) bool {
	i := s.index(id)
	return i >= 0 && s.Providers[i].Subscription
}

func (s ModelSettings) Images() []ModelRef {
	var refs []ModelRef
	for _, p := range s.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if m.Image {
				refs = append(refs, ModelRef{p.ID, m.ID})
			}
		}
	}
	return refs
}

func (s ModelSettings) clone() ModelSettings {
	s.Providers = slices.Clone(s.Providers)
	for i := range s.Providers {
		s.Providers[i].Models = slices.Clone(s.Providers[i].Models)
	}
	return s
}

// Endpoint also accepts a pasted request URL, but never inline credentials.
func Endpoint(raw, api string) (string, error) {
	switch api {
	case Completions, Responses, Anthropic, Google:
	default:
		return "", errors.New("请选择支持的 API 格式")
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.ContainsAny(u.Path, "\\\r\n\t") {
		return "", errors.New("请填写完整的 HTTP 或 HTTPS 服务地址，不包含凭据、查询参数或片段")
	}
	base := strings.TrimRight(u.String(), "/")
	for _, suffix := range []string{"/chat/completions", "/responses", "/models", "/messages"} {
		if strings.HasSuffix(base, suffix) {
			return strings.TrimSuffix(base, suffix), nil
		}
	}
	return base, nil
}

func normalizeProvider(p Provider) (Provider, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || strings.IndexFunc(p.Name, unicode.IsControl) >= 0 {
		return p, errors.New("请填写服务名称")
	}
	base, err := Endpoint(p.BaseURL, p.API)
	if err != nil {
		return p, err
	}
	p.BaseURL = base
	if len(p.Models) == 0 {
		return p, errors.New("请至少选择或手动添加一个模型")
	}
	p.Models = slices.Clone(p.Models)
	seen := make(map[string]bool)
	for i := range p.Models {
		m := &p.Models[i]
		m.ID, m.Name = strings.TrimSpace(m.ID), strings.TrimSpace(m.Name)
		if m.ID == "" || strings.IndexFunc(m.ID, unicode.IsSpace) >= 0 || strings.IndexFunc(m.ID+m.Name, unicode.IsControl) >= 0 {
			return p, errors.New("请检查模型 ID 和名称，ID 不能含空格")
		}
		if seen[m.ID] {
			return p, errors.New("同一服务不能重复添加相同的模型 ID")
		}
		seen[m.ID] = true
		if m.Name == "" {
			m.Name = m.ID
		}
		if m.MaxTokens < 0 || m.ContextWindow < 0 || (m.ContextWindow > 0 && m.MaxTokens > m.ContextWindow) {
			return p, errors.New("最大输出不能大于上下文窗口，请检查模型参数")
		}
	}
	return p, nil
}
