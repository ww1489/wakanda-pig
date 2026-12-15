package settings

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/backend/wakanda"
	"wakanda-pig/internal/widget"
)

type loginQuestion struct {
	wakanda.LoginPrompt
	reply chan string
}

func (p *modelPage) accountDialog(v *wakanda.Subscription, panel ui.Element) {
	panel.Label("订阅账号").Key("subscription-dialog").Style(s.Width(480), s.Padding(20), s.Gap(14), s.Radius(16))
	c := ui.Current()
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	busy := ui.NewSignal(false)
	signedIn := p.state.Peek().SignedIn(v.ID)
	initial := "登录后可在模型列表中选择此服务的模型。"
	if signedIn {
		initial = "已登录。退出登录会移除此账号在本机的凭据。"
	}
	message := ui.NewSignal(initial)
	link := ui.NewSignal(wakanda.LoginNotice{})
	question := ui.NewSignal[*loginQuestion](nil)
	login := &wakanda.LoginUI{
		Notify: func(n wakanda.LoginNotice) {
			c.Post(func() {
				if ctx.Err() != nil {
					return
				}
				if n.URL != "" {
					link.Set(n)
				}
				if n.Message != "" {
					message.Set(n.Message)
				}
			})
		},
		Prompt: func(request context.Context, prompt wakanda.LoginPrompt) (string, error) {
			q := &loginQuestion{prompt, make(chan string, 1)}
			c.Post(func() {
				if ctx.Err() == nil && request.Err() == nil {
					question.Set(q)
				}
			})
			select {
			case value := <-q.reply:
				return value, nil
			case <-request.Done():
				c.Post(func() {
					if ctx.Err() == nil && question.Peek() == q {
						question.Set(nil)
					}
				})
				return "", request.Err()
			case <-ctx.Done():
				return "", ctx.Err()
			}
		},
	}
	start := func(interaction *wakanda.LoginUI) {
		busy.Set(true)
		message.Set("正在连接…")
		go func() {
			err := p.store.ChangeAccount(ctx, v.ID, interaction)
			c.Post(func() {
				committed := err == nil || errors.Is(err, wakanda.ErrAccountSync)
				if committed {
					p.publish()
				}
				if ctx.Err() != nil || p.account.Peek() != v {
					return
				}
				if !committed {
					busy.Set(false)
					link.Set(wakanda.LoginNotice{})
					question.Set(nil)
					message.Set(err.Error())
					return
				}
				p.status.Set("")
				p.problem.Set("")
				if err != nil {
					action := "已登录"
					if interaction == nil {
						action = "已登出"
					}
					p.problem.Set(v.Name + " " + action + "。" + err.Error())
				}
				p.account.Set(nil)
				p.edit.Set(nil)
			})
		}()
	}
	ui.Text(v.Name).Style(widget.FontSize(16), s.FontWeight(s.Semibold))
	ui.Text(message).Style(modelCaption, s.MaxLines(4))
	ui.Dynamic(func() {
		n := link.Get()
		if n.URL == "" {
			return
		}
		u, err := url.Parse(n.URL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			ui.Text("无法打开授权链接，请取消并重试。").Style(modelCaption)
			return
		}
		if n.Code != "" {
			ui.Text(n.Code).Style(widget.FontSize(20), s.FontWeight(s.Semibold))
		}
		ui.Button("在浏览器中打开 " + u.Hostname()).Key("subscription-browser").Style(modelButton).OnClick(func() {
			if mygo.Shell.OpenExternal(n.URL) != nil {
				message.Set("无法打开默认浏览器")
			}
		})
	})
	ui.Dynamic(func() {
		q := question.Get()
		if q == nil {
			return
		}
		reply := func(value string) {
			if question.Peek() == q {
				question.Set(nil)
				q.reply <- value
			}
		}
		ui.Text(q.Message).Style(widget.FontSize(13), s.MaxLines(4))
		for _, o := range q.Options {
			ui.Button(o.Label).Style(modelButton).OnClick(func() { reply(o.ID) })
		}
		if len(q.Options) == 0 {
			value := ui.NewSignal("")
			ui.OnCleanup(func() { value.Set("") })
			submit := func() { reply(value.Peek()) }
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.TextInput(value).Password(q.Secret).Placeholder(q.Hint).OnSubmit(submit).Label("登录信息").Key("subscription-answer").Style(modelField, s.Grow(1)).AutoFocus()
				ui.Button("继续").Style(modelPrimary).OnClick(submit)
			})
		}
	})
	ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
		ui.Button("取消").Key("subscription-cancel").Style(widget.CompactButtonStyle).OnClick(func() { p.account.Set(nil) })
		ui.Show(func() bool { return !busy.Get() }, func() {
			if signedIn {
				ui.Button("退出登录").Key("subscription-logout").Style(modelButton, s.TextColor(s.Palette.Danger)).OnClick(func() { start(nil) })
			} else {
				ui.Button("登录").Key("subscription-login").Style(modelPrimary).OnClick(func() { start(login) })
			}
		})
	})
}

func (p *modelPage) jevDialog(panel ui.Element) {
	panel.Label("分类器设置").Key("jev-dialog").Style(s.Width(480), s.Padding(20), s.Gap(14), s.Radius(16))
	c := ui.Current()
	key, problem := ui.NewSignal(""), ui.NewSignal("")
	busy := ui.NewSignal(false)
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(func() { cancel(); key.Set("") })
	save := func(value string) {
		busy.Set(true)
		problem.Set("")
		status := "TypeSafe 密钥已保存"
		if value == "" {
			status = "TypeSafe 密钥已移除"
		}
		go func() {
			err := p.store.SaveJev(ctx, value)
			c.Post(func() {
				if err == nil {
					p.publish()
				}
				if ctx.Err() != nil {
					return
				}
				if err != nil {
					busy.Set(false)
					problem.Set(err.Error())
					return
				}
				p.jev.Set(false)
				p.edit.Set(nil)
				p.problem.Set("")
				p.status.Set(status)
			})
		}()
	}
	ui.Text("Jev 结构化分类器").Style(widget.FontSize(16), s.FontWeight(s.Semibold))
	ui.Text("Jev 用于回答选项、评分和是非类问题。保存前会向 api.typesafe.ai 发送一次固定的测试问题，不含会话内容。").Style(modelCaption, s.MaxLines(4))
	if p.state.Peek().HasJev {
		ui.Text("已配置 TypeSafe 密钥。输入新密钥可替换原密钥。").Style(modelCaption)
	}
	ui.TextInput(key).Password(true).Placeholder("粘贴 TypeSafe API 密钥").Label("TypeSafe API 密钥").Key("jev-key").Style(modelField, s.Width(s.Fill)).Disabled(busy).AutoFocus()
	ui.Text(problem).Style(modelCaption, s.TextColor(s.Palette.Danger), s.MaxLines(2))
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		if p.state.Peek().HasJev {
			ui.Button("移除密钥").Style(modelButton, s.TextColor(s.Palette.Danger)).Disabled(busy).OnClick(func() { save("") })
		}
		ui.Spacer()
		ui.Button("取消").Key("jev-cancel").Style(widget.CompactButtonStyle).OnClick(func() { p.jev.Set(false) })
		ui.Button("测试并保存").Key("jev-save").Style(modelPrimary).Disabled(func() bool { return busy.Get() || strings.TrimSpace(key.Get()) == "" }).OnClick(func() { save(strings.TrimSpace(key.Peek())) })
	})
}
