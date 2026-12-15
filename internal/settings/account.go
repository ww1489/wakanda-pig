package settings

import (
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"wakanda-pig/internal/assets"
	"wakanda-pig/internal/widget"
)

const accountEmail = "goking@example.com"

var accountPortrait = widget.NewIcon(`<g stroke="none"><circle cx="12" cy="12" r="12" fill="#8DCFFF"/><g fill="#fff"><ellipse cx="12" cy="11" rx="7" ry="6.3"/><circle cx="7.5" cy="16" r="2"/><circle cx="12" cy="17" r="2"/><circle cx="16.5" cy="16" r="2"/><ellipse cx="6.3" cy="6.4" rx="1.3" ry=".7"/><ellipse cx="17.7" cy="6.4" rx="1.3" ry=".7"/></g><path fill="#009AFF" d="M15.2 3 Q10.8 10 15.2 10.5 Q19.8 10 15.2 3"/></g>`)

var accountMetrics = []struct{ value, label string }{{"71.92K", "累计 Token"}, {"71.92K", "单日峰值"}, {"—", "用量排名"}}

func newAccountPage() settingsPage {
	name := ui.NewSignal("goking")
	edit, share := ui.NewSignal(false), ui.NewSignal(false)
	return settingsPage{actions: func() {
		ui.Row().Style(s.Gap(44), s.Padding(0, 10, 2, 0)).Children(func() {
			for _, a := range []struct {
				label, icon string
				open        *ui.Signal[bool]
			}{{"分享", "share", share}, {"编辑", "edit", edit}} {
				ui.Button("").Label(a.label).Key("account-"+a.icon).Style(widget.Plain, s.Height(32), s.Padding(0), s.Gap(4), rowLabel, s.Hover(s.TextColor(secondary))).OnClick(func() { a.open.Set(true) }).Children(func() { widget.Icon(a.icon, 18); ui.Text(a.label) })
			}
		})
	}, body: func() {
		scrollPage("account", 704, 24, func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(20), s.Width(s.Fill)).Children(func() {
				ui.Button("").Label("修改头像").Style(widget.Plain, s.Padding(0), s.Radius(40), s.Hover(s.Opacity(.8))).OnClick(func() { edit.Set(true) }).Children(func() { accountAvatar(80) })
				ui.Column().Style(s.Align(s.Center), s.Gap(4), s.Width(s.Fill)).Children(func() {
					ui.Text(name).Style(widget.FontSize(16), s.FontWeight(s.Medium), s.LineHeight(25.0/16), s.SingleLine(true), s.MaxWidth(s.Fill))
					ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Text(accountEmail+" ·").Style(smallText, s.TextColor(faint))
						ui.Text("免费版").Style(rowCaption, s.Padding(2, 4), s.BorderWidth(1), s.BorderColor(widget.Line), s.Radius(6))
					})
				})
			})
			ui.Row().Style(groupStyle, s.Height(70), s.Padding(0, 20), s.Gap(16), s.Align(s.Center)).Children(func() {
				for i, metric := range accountMetrics {
					if i > 0 {
						ui.Box().Style(s.Width(1), s.Height(28), s.Background(widget.Line))
					}
					ui.Column().Style(s.Width(0), s.Grow(1), s.Gap(2), s.Align(s.Center), s.Padding(6, 0, 0, 0)).Children(func() {
						ui.Text(metric.value).Style(rowLabel)
						ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
							ui.Text(metric.label).Style(rowCaption)
							if i == 2 {
								infoTip("仅显示前 50% 的排名")
							}
						})
					})
				}
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Text("Token 用量").Style(rowLabel)
					infoTip("数据自 2025 年 11 月起，统计你在 Wakanda PiG 中的 M Plan 文本模型用量（暂不含积分、BYOK 和开放平台用量）")
				})
				accountHeatmap(50)
			})
		})
		accountShare(share, name)
		accountEditor(edit, name)
	}}
}

func accountAvatar(size float32) {
	ui.Image(accountPortrait).Style(s.Width(size), s.Height(size), s.NoShrink(true))
}

func accountHeatmap(weeks int) {
	// The sample's last column starts on Monday, December 14.
	today := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	start := today.AddDate(0, 0, -1-7*(weeks-1))
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			for week := range weeks {
				ui.Column().Style(s.Width(10), s.Gap(4), s.Justify(s.Start), s.Height(94)).Children(func() {
					for day := range 7 {
						date := start.AddDate(0, 0, week*7+day)
						if date.After(today) {
							break
						}
						cell := ui.Box().Style(s.Width(s.Fill), s.Height(10), s.Radius(2))
						if week < weeks-2 {
							cell.Style(s.Background(s.Hex("#FAFAFA")))
							continue
						}
						usage, color := "无用量", groupFill
						if date.Day() == 10 {
							usage, color = "71.92K tokens", s.Hex("#BFE4FE")
						}
						tip := date.Format("1月2日") + " · " + usage
						cell.Label(tip).Tooltip(tip).Style(s.Background(color))
					}
				})
			}
		})
		if weeks == 50 {
			ui.Row().Style(s.Width(s.Fill), s.Height(16)).Children(func() {
				for i := range weeks {
					date := start.AddDate(0, 0, 7*i)
					if date.Day() <= 7 {
						ui.Text(date.Format("1月")).Style(rowCaption, s.TextColor(faint), s.Position(s.Absolute), s.Left(s.Percent(float32(i*14)/704*100)))
					}
				}
			})
		}
	})
}

func accountShare(open *ui.Signal[bool], name *ui.Signal[string]) {
	modal(open, func(panel ui.Element) {
		panel.Label("分享").Style(s.Width(392), s.Padding(0), s.Gap(24), s.Align(s.Center), s.Background(s.Transparent), s.BorderWidth(0), s.Shadow(s.BoxShadow{}))
		ui.Column().Style(s.Width(s.Fill), s.Height(290), s.Radius(20), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
				accountAvatar(50)
				ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(name).Style(rowLabel, s.FontWeight(s.Medium), s.SingleLine(true))
					ui.Text("免费版").Style(rowCaption, s.TextColor(faint))
				})
			})
			ui.Row().Style(s.MarginTop(16), s.MarginBottom(12)).Children(func() {
				for i, metric := range accountMetrics {
					ui.Column().Style(s.Gap(8), s.When(i < 2, s.Width(107))).Children(func() {
						ui.Text(strings.Replace(metric.value, "K", " K", 1)).Style(widget.FontSize(16), s.FontWeight(s.Medium), s.LineHeight(20.0/16))
						ui.Text(metric.label).Style(rowCaption)
					})
				}
			})
			accountHeatmap(26)
			ui.Spacer()
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Height(24)).Children(func() {
				ui.Image(assets.Logo).Style(s.Width(24), s.Height(24))
				ui.Text("Wakanda PiG").Style(widget.FontSize(18), s.FontWeight(s.Semibold))
			})
		})
		ui.Button("").Label("保存图片").Style(widget.Plain, rowLabel, s.FontWeight(s.Medium), s.Width(108), s.Height(36), s.Gap(4), s.Radius(18), s.Background(widget.Ink), s.TextColor(s.Palette.Background), s.Hover(s.Background(widget.Ink.Alpha(.86)))).OnClick(func() { open.Set(false) }).Children(func() {
			widget.Icon("download", 16)
			ui.Text("保存图片")
		})
	})
}

func accountEditor(open *ui.Signal[bool], name *ui.Signal[string]) {
	modal(open, func(panel ui.Element) {
		draft := ui.NewSignal(name.Peek())
		rename, remove := ui.NewSignal(false), ui.NewSignal(false)
		close := func() { open.Set(false) }
		panel.Label("编辑个人资料").Style(s.Width(600), s.MaxWidth(600), s.Padding(20), s.Gap(16), s.Radius(20), s.BorderWidth(0), s.Shadow(s.BoxShadow{}))
		ui.Row().Style(s.Width(s.Fill), s.Height(26), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("编辑个人资料").Style(widget.FontSize(18), s.FontWeight(s.Medium), s.LineHeight(26.0/18), s.Grow(1))
			dialogClose(26, 18, close).Key("account-editor-close")
		})
		ui.Column().Style(s.Align(s.Center), s.Gap(10), s.MarginTop(4), s.Padding(0, 0, 17, 0)).Children(func() {
			// Picking a photo and cropping it come later; the avatar only
			// shows its hover look for now.
			ui.Button("").Label("修改头像").Key("account-avatar").Group().Style(widget.Plain, s.Width(62), s.Height(62), s.Radius(31)).Children(func() {
				accountAvatar(62)
				ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(62), s.Height(62), s.Radius(31), s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.RGBA(0, 0, 0, .3)), s.TextColor(s.Hex("#FFFFFF")), s.Opacity(0), s.GroupHover(s.Opacity(1))).Children(func() { widget.Icon("edit", 16) })
			})
			ui.Button("").Label("修改昵称").Key("account-rename").Style(widget.Plain, s.MaxWidth(300), s.Height(24), s.Gap(4)).OnClick(func() { rename.Set(true) }).Children(func() {
				ui.Text(draft).Style(widget.FontSize(16), s.FontWeight(s.Medium), s.SingleLine(true))
				ui.Box().Style(s.TextColor(faint)).Children(func() { widget.Icon("edit", 16) })
			})
		})
		ui.Column().Style(groupStyle, s.Padding(0, 16)).Children(func() {
			ui.Row().Style(s.Height(54), s.Align(s.Center)).Children(func() {
				ui.Text("邮箱").Style(rowLabel)
				ui.Spacer()
				ui.Text(accountEmail).Style(rowLabel, s.TextColor(secondary))
			})
			ui.Box().Style(s.Height(1), s.Background(widget.Line))
			ui.Row().Style(s.Height(73), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("密码").Style(rowLabel)
					ui.Text("你可以修改密码以提升账户安全性。").Style(rowCaption)
				})
				ui.Spacer()
				ui.Button("管理").Style(actionButton, s.Height(32))
			})
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(8, 0, 0, 0)).Children(func() {
			ui.Button("注销账号").Key("account-remove").Style(dialogButton, s.Width(88), s.Radius(8), s.Background(s.Hex("#FEEEEC")), s.TextColor(s.Palette.Danger), s.Hover(s.Background(s.Hex("#FDE1DD")))).OnClick(func() { remove.Set(true) })
			ui.Spacer()
			ui.Button("取消").Style(dialogButton, s.Radius(8)).OnClick(close)
			ui.Button("保存").Style(primaryDialogButton).Disabled(func() bool {
				v := strings.TrimSpace(draft.Get())
				return v == name.Get() || utf8.RuneCountInString(v) < 2
			}).OnClick(func() { name.Set(strings.TrimSpace(draft.Peek())); close() })
		})
		modal(rename, func(panel ui.Element) {
			accountNickname(panel, func() { rename.Set(false) }, draft.Set)
		})
		modal(remove, func(panel ui.Element) {
			accountDeletion(panel, name.Peek(), func() { remove.Set(false) }, close)
		})
	})
}

// accountNickname is the dialog over the profile editor that takes a new
// nickname: empty at first, and at least 2 characters to confirm.
func accountNickname(panel ui.Element, close func(), confirm func(string)) {
	nick := ui.NewSignal("")
	short := func() bool { return utf8.RuneCountInString(strings.TrimSpace(nick.Get())) < 2 }
	panel.Label("修改昵称").Style(s.Width(480), s.MaxWidth(480), s.Padding(20), s.Gap(20), s.Radius(20), s.BorderWidth(0), softShadow)
	ui.Row().Style(s.Width(s.Fill), s.Height(28), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text("修改昵称").Style(widget.FontSize(20), s.LineHeight(28.0/20), s.FontWeight(s.Semibold), s.Grow(1))
		dialogClose(26, 18, close)
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.MarginTop(4)).Children(func() {
		ui.TextInput(nick).MaxLength(100).Placeholder("请输入你的昵称").Label("昵称").AutoFocus().Style(rowLabel, s.Width(s.Fill), s.Height(36), s.Radius(10), s.Padding(0, 12), s.BorderColor(widget.Line), s.PlaceholderColor(faint))
		ui.Dynamic(func() {
			if utf8.RuneCountInString(strings.TrimSpace(nick.Get())) == 1 {
				ui.Text("名称至少需要 2 个字符").Style(rowCaption, s.TextColor(s.Palette.Danger))
			}
		})
	})
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(16)).Children(func() {
		ui.Button("取消").Style(dialogButton, s.Radius(8)).OnClick(close)
		ui.Button("确认").Style(primaryDialogButton).Disabled(short).OnClick(func() { confirm(strings.TrimSpace(nick.Peek())); close() })
	})
}

func accountDeletion(panel ui.Element, name string, cancel, close func()) {
	data, request := ui.NewSignal(false), ui.NewSignal(false)
	panel.Label("确认注销账号").Style(s.Width(480), s.Padding(24), s.Gap(16), s.Radius(20))
	ui.Row().Style(s.Align(s.Center)).Children(func() {
		ui.Text("确认注销账号").Style(widget.FontSize(18), s.FontWeight(s.Medium))
		ui.Spacer()
		widget.IconButton("关闭", "close").Style(s.TextColor(faint)).OnClick(cancel)
	})
	ui.Text("注销后你将退出 Wakanda PiG 桌面端、网页端和手机端的所有账号，账号中的个人数据、服务记录和其他相关信息将被永久删除且无法恢复。").Style(rowLabel, s.TextColor(secondary), s.MaxLines(4))
	ui.Text("账户信息").Style(rowCaption, s.TextColor(faint))
	ui.Column().Style(groupStyle, s.Padding(0, 12), s.Radius(12)).Children(func() {
		for _, row := range [][2]string{{"账户名", name}, {"订阅套餐", "免费版"}, {"到期时间", "—"}, {"剩余积分", "—"}} {
			ui.Row().Style(s.Height(40), s.Align(s.Center)).Children(func() {
				ui.Text(row[0]).Style(rowLabel)
				ui.Spacer()
				ui.Text(row[1]).Style(rowLabel, s.SingleLine(true), s.MaxWidth(290), s.TextColor(secondary))
			})
		}
	})
	ui.Text("声明").Style(rowCaption, s.TextColor(faint))
	ui.Column().Style(groupStyle, s.Padding(12), s.Gap(4), s.Radius(12)).Children(func() {
		for _, statement := range []string{"账户注销后将无法恢复", "你在 Wakanda PiG 中的个人数据和服务记录将被永久删除", "注销账号不影响订阅及剩余积分，仍可在开放平台使用；如无需续订，请在注销前或在开放平台关闭"} {
			ui.Text("•  "+statement).Style(rowCaption, s.LineHeight(20.0/12), s.MaxLines(3))
		}
	})
	ui.Checkbox(data, "我已了解所有数据将被永久删除").Style(rowCaption)
	ui.Checkbox(request, "我确认此操作是我本人主动申请并同意的").Style(rowCaption)
	ui.Row().Style(s.Justify(s.End), s.Gap(16)).Children(func() {
		ui.Button("取消").Style(dialogButton).OnClick(cancel)
		ui.Button("确认注销").Style(dialogButton, s.Background(s.Palette.Danger), s.TextColor(s.Palette.Background)).Disabled(func() bool { return !data.Get() || !request.Get() }).OnClick(close)
	})
}
