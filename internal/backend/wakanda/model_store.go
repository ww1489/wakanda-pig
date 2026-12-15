package wakanda

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"wakanda-pig/internal/backend/pigadapter"
)

// ModelStore is the single writer for this app's private PiG directory. Readers
// see only committed settings, never the editor's draft or a credential.
type ModelStore struct {
	dir     string
	writer  sync.Mutex
	current atomic.Pointer[ModelSettings]
}

const settingsFile = "model-services.json"

func OpenModels(dir string) (*ModelStore, error) {
	if dir == "" {
		return nil, errors.New("找不到模型配置目录")
	}
	s := &ModelStore{dir: filepath.Join(dir, "pig")}
	var state ModelSettings
	data, err := os.ReadFile(filepath.Join(s.dir, settingsFile))
	if !errors.Is(err, os.ErrNotExist) {
		invalid := errors.New("模型配置无法读取，原文件未修改")
		if err != nil || json.Unmarshal(data, &state) != nil {
			return nil, invalid
		}
		seen := make(map[string]bool)
		for i, p := range state.Providers {
			if seen[p.ID] || p.ID == "" || p.Subscription == strings.HasPrefix(p.ID, "svc-") {
				return nil, invalid
			}
			seen[p.ID] = true
			if p.Subscription {
				continue
			}
			p, err = normalizeProvider(p)
			if err != nil {
				return nil, invalid
			}
			key, err := pigadapter.Key(context.Background(), s.dir, p.ID)
			if err != nil {
				return nil, errors.New("无法读取模型服务的凭据")
			}
			p.HasKey = key != ""
			state.Providers[i] = p
		}
	}
	if err := s.readAccounts(&state); err != nil {
		return nil, err
	}
	s.current.Store(&state)
	return s, nil
}

func (s *ModelStore) Snapshot() ModelSettings { return s.current.Load().clone() }

func (s *ModelStore) Catalog(ctx context.Context, refresh bool) ([]Provider, error) {
	list, err := pigadapter.Catalog(ctx, s.dir, refresh)
	if err != nil {
		return nil, err
	}
	providers := make([]Provider, 0, len(list))
	for _, p := range list {
		v := Provider{ID: p.ID, Name: p.Name, BaseURL: p.BaseURL, API: p.API, Enabled: true}
		for _, m := range p.Models {
			v.Models = append(v.Models, Model(m))
		}
		providers = append(providers, v)
	}
	if refresh {
		s.writer.Lock()
		defer s.writer.Unlock()
		next := s.Snapshot()
		if err := s.readAccounts(&next); err != nil {
			return nil, err
		}
		next.UpdatedAt = time.Now().UTC()
		if err := s.saveSettings(next); err != nil {
			return nil, err
		}
	}
	return providers, nil
}

// Discover checks the draft endpoint, without saving it or exposing a saved key to the editor.
func (s *ModelStore) Discover(ctx context.Context, draft Provider, key *string) ([]Model, error) {
	base, err := Endpoint(draft.BaseURL, draft.API)
	if err != nil {
		return nil, err
	}
	var secret string
	if key != nil {
		secret = strings.TrimSpace(*key)
	} else if draft.ID != "" {
		secret, err = s.savedKey(ctx, draft.ID, base)
		if err != nil {
			return nil, err
		}
	}
	models, err := pigadapter.Discover(ctx, base, draft.API, secret)
	if err != nil {
		return nil, err
	}
	result := make([]Model, len(models))
	for i, m := range models {
		result[i] = Model(m)
	}
	return result, nil
}

// A concurrent edit must not substitute a new key between the address check
// and the credential read. Release the writer before contacting the service.
func (s *ModelStore) savedKey(ctx context.Context, id, base string) (string, error) {
	s.writer.Lock()
	defer s.writer.Unlock()
	state := s.current.Load()
	i := state.index(id)
	if i < 0 {
		return "", errMissingProvider
	}
	p := state.Providers[i]
	if !p.HasKey {
		return "", nil
	}
	if base != p.BaseURL {
		return "", errChangedURL
	}
	secret, err := pigadapter.Key(ctx, s.dir, id)
	if err != nil {
		return "", errors.New("无法读取服务凭据")
	}
	return secret, nil
}

// A nil key preserves the saved key. An explicit empty value removes it.
func (s *ModelStore) Save(p Provider, key *string) error {
	if p.Subscription || (p.ID != "" && !strings.HasPrefix(p.ID, "svc-")) {
		return errors.New("订阅账号请通过登录或退出管理")
	}
	p, err := normalizeProvider(p)
	if err != nil {
		return err
	}
	s.writer.Lock()
	defer s.writer.Unlock()
	next := s.Snapshot()
	if p.ID == "" {
		var id [12]byte
		rand.Read(id[:])
		p.ID = "svc-" + hex.EncodeToString(id[:])
		p.HasKey = false
		next.Providers = append(next.Providers, p)
	} else {
		i := next.index(p.ID)
		if i < 0 {
			return errMissingProvider
		}
		old := next.Providers[i]
		if old.HasKey && key == nil && old.BaseURL != p.BaseURL {
			return errChangedURL
		}
		p.HasKey = old.HasKey
		next.Providers[i] = p
	}
	return s.commit(next, p.ID, key)
}

var (
	errMissingProvider = errors.New("服务不存在，请重新打开模型设置")
	errChangedURL      = errors.New("服务地址已更改，请重新输入或清除 API Key")
)

func (s *ModelStore) Enable(id string, enabled bool) error {
	s.writer.Lock()
	defer s.writer.Unlock()
	next := s.Snapshot()
	i := next.index(id)
	if i < 0 {
		return errMissingProvider
	}
	next.Providers[i].Enabled = enabled
	return s.commit(next, "", nil)
}

func (s *ModelStore) Move(id string, delta int) error {
	s.writer.Lock()
	defer s.writer.Unlock()
	next := s.Snapshot()
	i := next.index(id)
	if i < 0 {
		return errMissingProvider
	}
	j := i + delta
	if j < 0 || j >= len(next.Providers) {
		return nil
	}
	next.Providers[i], next.Providers[j] = next.Providers[j], next.Providers[i]
	return s.saveSettings(next)
}

func (s *ModelStore) Delete(id string) error {
	s.writer.Lock()
	defer s.writer.Unlock()
	next := s.Snapshot()
	i := next.index(id)
	if i < 0 {
		return errMissingProvider
	}
	if next.Providers[i].Subscription {
		return errors.New("请通过退出登录移除订阅账号")
	}
	next.Providers = slices.Delete(next.Providers, i, i+1)
	return s.commit(next, id, new(string))
}

func (s *ModelStore) ChooseImage(ref ModelRef) error {
	s.writer.Lock()
	defer s.writer.Unlock()
	next := s.Snapshot()
	if !slices.Contains(next.Images(), ref) {
		return errors.New("生图模型不可用，请检查服务状态")
	}
	next.Image = ref
	return s.saveSettings(next)
}

func encodeActive(state ModelSettings) ([]byte, error) {
	var active []pigadapter.Provider
	for _, p := range state.Providers {
		if !p.Enabled || p.Subscription {
			continue
		}
		v := pigadapter.Provider{ID: p.ID, Name: p.Name, BaseURL: p.BaseURL, API: p.API}
		for _, m := range p.Models {
			v.Models = append(v.Models, pigadapter.Model(m))
		}
		active = append(active, v)
	}
	return pigadapter.EncodeModels(active)
}

func (s *ModelStore) commit(next ModelSettings, id string, key *string) error {
	if refs := next.Images(); !slices.Contains(refs, next.Image) {
		next.Image = ModelRef{}
		if len(refs) > 0 {
			next.Image = refs[0]
		}
	}
	data, err := encodeActive(next)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return errors.New("无法创建模型配置目录")
	}
	ctx := context.Background()
	var old string
	if key != nil {
		value := strings.TrimSpace(*key)
		if strings.ContainsAny(value, "\r\n\x00") {
			return errors.New("API Key 不能包含换行符")
		}
		old, err = pigadapter.Key(ctx, s.dir, id)
		if err != nil {
			return errors.New("无法读取服务凭据")
		}
		if old != value {
			if err := pigadapter.SetKey(ctx, s.dir, id, value); err != nil {
				return errors.New("保存服务凭据失败")
			}
		}
		if i := next.index(id); i >= 0 {
			next.Providers[i].HasKey = value != ""
		}
	}
	if err = writeConfig(s.dir, "models.json", data); err == nil {
		if err = s.saveSettings(next); err == nil {
			return nil
		}
		previous, encodeErr := encodeActive(*s.current.Load())
		if encodeErr != nil || writeConfig(s.dir, "models.json", previous) != nil {
			err = errors.New("无法还原 PiG 模型配置，请检查配置目录")
		}
	}
	if key != nil && pigadapter.SetKey(ctx, s.dir, id, old) != nil {
		return errors.New("未能还原凭据，请重新检查该服务的 API Key")
	}
	return err
}

func (s *ModelStore) saveSettings(state ModelSettings) error {
	saved := state
	saved.Providers = slices.Clone(state.Providers)
	for i, p := range saved.Providers {
		if p.Subscription {
			saved.Providers[i] = Provider{ID: p.ID, Subscription: true, Enabled: p.Enabled}
		}
	}
	data, err := json.Marshal(saved)
	if err != nil {
		return errors.New("模型配置格式错误")
	}
	if err = writeConfig(s.dir, settingsFile, data); err != nil {
		return err
	}
	s.current.Store(&state)
	return nil
}

func writeConfig(dir, name string, data []byte) error {
	f, err := os.CreateTemp(dir, ".models-*")
	if err != nil {
		return errors.New("无法写入模型配置目录")
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err != nil || closeErr != nil || os.Rename(f.Name(), filepath.Join(dir, name)) != nil {
		return errors.New("保存模型配置失败，请检查目录权限和可用空间")
	}
	return nil
}
