package wakanda

import (
	"context"
	"errors"
	"slices"
	"strings"

	"wakanda-pig/internal/backend/pigadapter"
)

type Subscription = pigadapter.Subscription
type LoginPrompt = pigadapter.LoginPrompt
type LoginNotice = pigadapter.LoginNotice
type LoginUI = pigadapter.LoginUI

func Subscriptions() []Subscription { return pigadapter.Subscriptions() }

// ErrAccountSync means the credentials changed. Retry only the catalog refresh.
var ErrAccountSync = pigadapter.ErrAccountSync

// Desktop settings remember order and enabled state only. The SDK owns the
// authenticated accounts and their endpoints, protocols and model lists.
func (s *ModelStore) readAccounts(next *ModelSettings) error {
	accounts, jev, err := pigadapter.Accounts(context.Background(), s.dir)
	if err != nil {
		return errors.New("无法读取已登录账号")
	}
	next.HasJev = jev
	next.Providers = slices.DeleteFunc(next.Providers, func(p Provider) bool {
		return p.Subscription && !slices.ContainsFunc(accounts, func(v pigadapter.Provider) bool { return p.ID == v.ID })
	})
	for _, account := range accounts {
		p := Provider{ID: account.ID, Name: account.Name, Subscription: true, Enabled: true}
		for _, m := range account.Models {
			p.Models = append(p.Models, Model(m))
		}
		if i := next.index(p.ID); i >= 0 {
			p.Enabled = next.Providers[i].Enabled
			next.Providers[i] = p
		} else {
			next.Providers = append(next.Providers, p)
		}
	}
	return nil
}

func (s *ModelStore) ChangeAccount(ctx context.Context, id string, ui *LoginUI) error {
	err := pigadapter.ChangeAccount(ctx, s.dir, id, ui)
	if err != nil && !errors.Is(err, ErrAccountSync) {
		return err
	}
	s.writer.Lock()
	defer s.writer.Unlock()
	next := s.Snapshot()
	if s.readAccounts(&next) != nil {
		return ErrAccountSync
	}
	if s.saveSettings(next) != nil {
		// The credential is already committed, even if preferences could not be saved.
		s.current.Store(&next)
		return ErrAccountSync
	}
	return err
}

func (s *ModelStore) SaveJev(ctx context.Context, key string) error {
	key = strings.TrimSpace(key)
	if err := pigadapter.SaveJev(ctx, s.dir, key); err != nil {
		return err
	}
	s.writer.Lock()
	defer s.writer.Unlock()
	next := s.Snapshot()
	next.HasJev = key != ""
	s.current.Store(&next)
	return nil
}
