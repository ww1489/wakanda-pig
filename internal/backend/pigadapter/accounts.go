package pigadapter

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/MichaelKinsy/PiG/ai"
	"github.com/MichaelKinsy/PiG/coding"
)

type Subscription struct {
	ID, Name, Detail string
}

func Subscriptions() []Subscription {
	var list []Subscription
	for _, provider := range ai.BuiltinProviders() {
		if oauth := provider.Auth.OAuth; oauth != nil {
			detail := oauth.LoginLabel
			if detail == "" && oauth.IsSubscription {
				detail = "订阅制"
			}
			list = append(list, Subscription{provider.ID, oauth.Name, detail})
		}
	}
	slices.SortFunc(list, func(a, b Subscription) int { return strings.Compare(a.ID, b.ID) })
	return list
}

// Accounts reads credential metadata only. Environment variables and other
// PiG installations are not evidence that the user signed in here.
func Accounts(ctx context.Context, dir string) ([]Provider, bool, error) {
	path := filepath.Join(dir, "auth.json")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	store, err := ai.NewAuthStorage(path)
	if err != nil {
		return nil, false, err
	}
	credentials, err := store.List(ctx)
	if err != nil {
		return nil, false, err
	}
	var accounts []Provider
	var jev bool
	for _, info := range credentials {
		if info.ProviderID == "typesafe" && info.Type == ai.CredentialAPIKey {
			jev = true
		}
		if info.Type != ai.CredentialOAuth {
			continue
		}
		auth, err := ai.BuiltinProviderAuth(info.ProviderID)
		if err != nil || auth.OAuth == nil {
			continue
		}
		p := Provider{ID: info.ProviderID, Name: auth.OAuth.Name}
		for _, m := range ai.GetBuiltinModels(info.ProviderID) {
			p.Models = append(p.Models, chatModel(m))
		}
		accounts = append(accounts, p)
	}
	return accounts, jev, nil
}

type LoginNotice struct {
	Message, URL, Code string
}

type LoginOption struct{ ID, Label string }

type LoginPrompt struct {
	Message, Hint string
	Secret        bool
	Options       []LoginOption
}

type LoginUI struct {
	Notify func(LoginNotice)
	Prompt func(context.Context, LoginPrompt) (string, error)
}

func (ui LoginUI) interaction() ai.AuthInteraction {
	return ai.AuthInteraction{
		Notify: func(event ai.AuthEvent) {
			switch v := event.(type) {
			case ai.AuthURLEvent:
				ui.Notify(LoginNotice{Message: v.Instructions, URL: v.URL})
			case ai.AuthDeviceCodeEvent:
				ui.Notify(LoginNotice{Message: "请在浏览器中输入设备码", URL: v.VerificationURI, Code: v.UserCode})
			case ai.AuthInfoEvent:
				ui.Notify(LoginNotice{Message: v.Message})
			case ai.AuthProgressEvent:
				ui.Notify(LoginNotice{Message: v.Message})
			}
		},
		Prompt: func(ctx context.Context, prompt ai.AuthPrompt) (string, error) {
			var p LoginPrompt
			switch v := prompt.(type) {
			case ai.AuthSelectPrompt:
				p.Message = v.Message
				for _, o := range v.Options {
					p.Options = append(p.Options, LoginOption{o.ID, o.Label})
				}
			case ai.AuthTextPrompt:
				p.Message, p.Hint = v.Message, v.Placeholder
			case ai.AuthSecretPrompt:
				p.Message, p.Hint, p.Secret = v.Message, v.Placeholder, true
			case ai.AuthManualCodePrompt:
				p.Message, p.Hint, p.Secret = v.Message, v.Placeholder, true
			default:
				return "", errors.New("无法处理此登录请求")
			}
			return ui.Prompt(ctx, p)
		},
	}
}

var ErrAccountSync = errors.New("模型列表刷新失败，请点击「更新模型目录」")

// A nil interaction logs out. Only built-in OAuth ids are accepted, never
// the user-defined service ids that share this credential store.
func ChangeAccount(ctx context.Context, dir, id string, ui *LoginUI) error {
	if !slices.ContainsFunc(Subscriptions(), func(v Subscription) bool { return v.ID == id }) {
		return errors.New("未找到订阅服务")
	}
	rt, err := coding.CreateModelRuntime(ctx, coding.CreateModelRuntimeOptions{
		AuthPath: filepath.Join(dir, "auth.json"), ModelsPath: new((*string)(nil)),
		ModelsStore: ai.NewInMemoryModelsStore(), RefreshOnCreate: new(false),
	})
	if err != nil {
		return errors.New("无法打开订阅服务")
	}
	defer rt.Close()
	if ui == nil {
		err = rt.Logout(ctx, id)
	} else {
		_, err = rt.Login(ctx, id, ai.CredentialOAuth, ui.interaction())
	}
	if _, committed := errors.AsType[*coding.CredentialSynchronizationError](err); committed {
		return ErrAccountSync
	}
	if err != nil {
		return errors.New("未能完成账号操作，请检查网络或重试")
	}
	return nil
}

func SaveJev(ctx context.Context, dir, key string) error {
	if key != "" {
		if !literalKey(key) {
			return errors.New("请填写实际的 TypeSafe API 密钥")
		}
		if err := probeJev(ctx, key, &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}); err != nil {
			return err
		}
	}
	if err := SetKey(ctx, dir, "typesafe", key); err != nil {
		return errors.New("无法更新 TypeSafe 密钥")
	}
	return nil
}

func probeJev(ctx context.Context, key string, client *http.Client) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	model := ai.GetBuiltinClassifierModel("typesafe", "jev-latest")
	probe := ai.ClassifierBoolQuestion{
		Instructions: "Did this request reach the classifier?",
		Criteria:     ai.ClassifierBoolCriteria{True: "The request arrived.", False: "The request did not arrive."},
	}
	result := ai.ClassifyTypesafeSystemOne(ctx, *model, ai.ClassifierContext{
		State: ai.JsonObject{"probe": true}, Questions: ai.ClassifierQuestions{{ID: "reachable", Question: probe}},
	}, ai.ClassifierOptions{APIKey: key, APIKeySet: true, Fetch: client, MaxRetries: new(0)})
	if result.StopReason != ai.ClassifierStopReasonStop || len(result.Answers) != 1 {
		return errors.New("TypeSafe 测试失败，请检查密钥和网络后重试")
	}
	return nil
}
