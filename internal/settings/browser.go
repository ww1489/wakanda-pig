package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

var browserChrome = widget.NewIcon(`<g stroke="none"><path fill="#ea4335" d="M2.5 6.5A11 11 0 0 1 21.5 6.5H12L7.2 14.8Z"/><path fill="#fbbc04" d="M21.5 6.5A11 11 0 0 1 12 23L16.8 14.8 12 6.5Z"/><path fill="#34a853" d="M12 23A11 11 0 0 1 2.5 6.5L7.2 14.8H16.8Z"/><circle cx="12" cy="12" r="5" fill="#4285f4" stroke="#fff" stroke-width="1"/></g>`)

func newBrowserPage() settingsPage {
	enabled := ui.NewSignal(false)
	manual, clearData, importData := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	web, local := ui.NewSignal("embedded"), ui.NewSignal("embedded")
	destinations := []choice[string]{{"embedded", "内置浏览器"}, {"system", "系统默认浏览器"}}
	const control = "让 Wakanda PiG 操作你的浏览器"
	return settingsPage{body: func() {
		scrollPage("browser", 672, 32, func() {
			browserSection("浏览器扩展", func() {
				group(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Height(56), s.Padding(8)).Children(func() {
						ui.Text(control).Style(rowLabel, s.FontWeight(s.Medium))
						ui.Spacer()
						toggle(control, "browser-control", enabled)
					})
				}, func() {
					browserExtensionRow(true, "Wakanda PiG Chrome 扩展程序", "在 Chrome 中安装此扩展程序，将 Wakanda PiG 连接到你的浏览器", func() {
						ui.Button("").Label("前往安装").Style(actionButton, s.Gap(4)).Children(func() {
							ui.Text("前往安装")
							ui.Box().Style(s.TextColor(faint)).Children(func() { widget.Icon("external", 14) })
						})
					})
				}, func() {
					browserExtensionRow(false, "无法访问 Chrome 扩展商店？", "通过开发者模式手动安装", func() {
						ui.Button("手动安装").Key("browser-manual").Style(actionButton, s.Gap(4)).OnClick(func() { manual.Set(true) })
					})
				})
			})
			browserSection("链接", func() {
				link := func(title, caption, key string, value *ui.Signal[string]) func() {
					return func() {
						ui.Row().Style(s.Padding(8, 8, 8, 12), s.Align(s.Center)).Children(func() {
							ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
								ui.Text(title).Style(rowLabel, s.LineHeight(18.5/14))
								ui.Text(caption).Style(rowCaption)
							})
							selectMenu(title, key, value.Get, destinations, value.Set, s.Gap(6))
						})
					}
				}
				group(link("网页链接打开位置", "公开网页链接默认打开位置", "browser-web", web),
					link("本地链接打开位置", "本地开发页面默认打开位置", "browser-local", local))
			})
			browserSection("浏览器数据", func() {
				group(func() {
					settingRow("从 Chrome 导入 Cookie", "", func() {
						ui.Button("导入").Key("browser-import").Style(actionButton).OnClick(func() { importData.Set(true) })
					})
				}, func() {
					settingRow("清除浏览器数据", "", func() {
						ui.Button("清除").Key("browser-clear").Style(actionButton).OnClick(func() { clearData.Set(true) })
					})
				})
			})
		})
		browserManualDialog(manual, enabled)
		browserDataDialogs(importData, clearData)
	}}
}

func browserSection(title string, body func()) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Text(title).Style(rowLabel, s.LineHeight(1.5), s.FontWeight(s.Medium), s.Padding(0, 16))
		body()
	})
}

func browserExtensionRow(chrome bool, title, caption string, button func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(56), s.Align(s.Center), s.Padding(8), s.Gap(12)).Children(func() {
		ui.Box().Style(s.Width(38), s.Height(38), s.Radius(10), s.BorderWidth(1), s.BorderColor(widget.Line), s.NoShrink(true), s.Background(s.Palette.Background), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			if chrome {
				ui.Image(browserChrome).Style(s.Width(20), s.Height(20))
			} else {
				widget.Icon("package", 20)
			}
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			label := ui.Text(title).Style(rowLabel, s.FontWeight(s.Medium))
			if !chrome {
				label.Style(s.TextColor(secondary))
			}
			ui.Text(caption).Style(rowCaption, s.MaxLines(2))
		})
		button()
	})
}

// browserDialog is a 20 in, 20 round dialog of the browser page with
// neither edge nor shadow: a 20 px title of the given weight beside its
// × in closeLook, body under it.
func browserDialog(open *ui.Signal[bool], title string, width float32, weight s.Weight, closeLook s.Attr, body func()) {
	modal(open, func(panel ui.Element) {
		panel.Label(title).Style(s.Width(width), s.MaxWidth(width), s.Padding(20), s.Gap(0), s.Radius(20), s.BorderWidth(0), s.Shadow(s.BoxShadow{}))
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
			ui.Text(title).Style(widget.FontSize(20), s.LineHeight(28.0/20), s.LetterSpacing(-.36), s.FontWeight(weight), s.Grow(1), s.MinWidth(0))
			dialogClose(26, 18, func() { open.Set(false) }).Key("browser-close").Style(closeLook)
		})
		body()
	})
}

// browserStep is a numbered step of the manual install guide: its
// title, body and hint in a column right of the number.
func browserStep(n, title, hint string, body func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Box().Style(s.Width(24), s.Height(24), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(n).Style(widget.FontSize(12), s.FontWeight(s.Medium))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			ui.Text(title).Style(rowLabel, s.LineHeight(1.5), s.FontWeight(s.Medium))
			body()
			ui.Text(hint).Style(rowCaption, s.MaxLines(2))
		})
	})
}

func browserManualDialog(open, enabled *ui.Signal[bool]) {
	browserDialog(open, "手动安装 Wakanda PiG Chrome 扩展程序", 600, s.Semibold, s.Of(s.Width(30), s.Height(30), s.TextColor(secondary)), func() {
		ui.Text("Chrome 扩展商店无法访问时，可根据以下步骤在开发者模式下手动安装").Style(rowLabel, s.LineHeight(1.5), s.TextColor(secondary), s.MarginTop(4), s.MarginBottom(20))
		card := s.Of(s.Width(s.Fill), s.Radius(12), s.BorderWidth(1), s.BorderColor(widget.Line), s.Background(s.Palette.Background))
		button := s.Of(actionButton, s.Padding(0, 8), s.Gap(4), s.Disabled(s.Opacity(1)))
		ui.Column().Style(groupStyle, s.Padding(16), s.Gap(20)).Children(func() {
			browserStep("1", "在 Chrome 中打开扩展程序页面", "点击「打开」后，将已复制的地址粘贴到 Chrome 地址栏并按回车。", func() {
				ui.Row().Style(card, s.Padding(8, 12), s.Gap(12), s.Align(s.Center)).Children(func() {
					ui.Image(browserChrome).Style(s.Width(20), s.Height(20))
					ui.Text("Google Chrome").Style(rowLabel, s.Grow(1))
					ui.Button("").Label("打开").Style(button).Children(func() {
						ui.Text("打开")
						widget.Icon("external", 14)
					})
				})
			})
			hint := "请先开启「让 Wakanda PiG 操作你的浏览器」"
			if enabled.Peek() {
				hint = "点击「打开文件夹」，找到准备好的扩展文件夹"
			}
			browserStep("2", "打开扩展文件夹", hint, func() {
				ui.Row().Children(func() {
					ui.Button("").Label("打开文件夹").Style(button).Disabled(!enabled.Peek()).Children(func() {
						widget.Icon("folder", 16)
						ui.Text("打开文件夹")
					})
				})
			})
			browserStep("3", "打开右上角的「开发者模式」，把整个文件夹拖进页面", "也可以点击页面上的「加载已解压的扩展程序」，选择该文件夹。", func() {
				ui.Column().AccessHidden(true).Style(card).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text("chrome://extensions").Style(widget.FontSize(12), s.LineHeight(20.0/12), s.Font("Consolas, monospace"), s.TextColor(secondary), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Padding(4, 12), s.Radius(14), s.Background(groupFill))
						ui.Row().Style(s.Gap(6), s.Align(s.Center), widget.FontSize(12)).Children(func() {
							ui.Text("开发者模式")
							ui.Row().Style(s.Width(24), s.Height(12), s.Padding(0, 2), s.Radius(6), s.Align(s.Center), s.Justify(s.End), s.Background(s.Hex("#0094FC"))).Children(func() {
								ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(s.Hex("#FFFFFF")))
							})
						})
					})
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(widget.Line))
					ui.Box().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(16, 0), s.Gap(4), s.Align(s.Center), s.Radius(10), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(borderDefault), widget.FontSize(12), s.LineHeight(20.0/12), s.TextColor(secondary)).Children(func() {
							widget.Icon("folder", 18)
							ui.Text("将文件夹拖到这里")
						})
					})
				})
			})
		})
		ui.Text("装好后回到这里，扩展状态会变成「已安装」。请勿移动或删除该文件夹，Wakanda PiG 会在后台自动更新它。浏览器启动时如果提示停用开发者模式扩展程序，请选择保留。").Style(rowCaption, s.MaxLines(4), s.MarginTop(16))
	})
}

// browserProfiles are the sample Chrome profiles to import cookies from.
var browserProfiles = []struct{ id, name, account string }{{"Default", "goking", accountEmail}}

func browserDataDialogs(importData, clearData *ui.Signal[bool]) {
	modal(clearData, func(panel ui.Element) {
		const title = "清除浏览器数据"
		cache, cookies := ui.NewSignal(true), ui.NewSignal(false)
		cancel := func() { clearData.Set(false) }
		panel.Label(title).Style(s.Width(480), s.MaxWidth(480), s.Padding(20), s.Gap(0), s.Radius(20), s.BorderWidth(0), softShadow)
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(widget.FontSize(20), s.LineHeight(28.0/20), s.FontWeight(s.Semibold), s.Grow(1))
			dialogClose(26, 18, cancel)
		})
		ui.Text("时间范围：全部时间。此操作影响所有任务的内置浏览器，不会清除外部 Chrome 的数据。").Style(rowLabel, s.LineHeight(1.5), s.TextColor(secondary), s.MaxLines(2), s.MarginTop(16), s.MarginBottom(24))
		ui.Column().Style(groupStyle, s.Radius(12), s.Padding(16, 16, 14, 16), s.Gap(0)).Children(func() {
			option := func(value *ui.Signal[bool], title, desc string) {
				ui.Column().Style(s.Gap(6)).Children(func() {
					checkbox(value, title).Style(rowLabel, s.LineHeight(1.5))
					ui.Text(desc).Style(rowCaption, s.Padding(0, 0, 0, 24))
				})
			}
			option(cache, "缓存的图片和文件", "再次访问时需要重新加载，通常不会退出登录。")
			ui.Box().Style(s.Height(1), s.MarginTop(14), s.MarginBottom(16), s.Background(widget.Line))
			option(cookies, "Cookie", "可能退出网站登录。")
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(16), s.MarginTop(24)).Children(func() {
			ui.Button("取消").Style(dialogButton).OnClick(cancel)
			ui.Button("清除所选数据").Style(primaryDialogButton, s.Width(108)).Disabled(func() bool { return !cache.Get() && !cookies.Get() }).OnClick(cancel)
		})
	})
	browserDialog(importData, "从 Chrome 导入", 460, s.Medium, s.Of(s.Width(22), s.Height(22)), func() {
		profile, scope := ui.NewSignal(browserProfiles[0].id), ui.NewSignal("all")
		ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.MarginTop(16), s.MarginBottom(16)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Text("Chrome 账号").Style(rowLabel, s.LineHeight(1.5), s.FontWeight(s.Medium))
				for _, p := range browserProfiles {
					ui.RadioBase(profile, p.id).Label(p.name).Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(20), s.Align(s.Center), s.Radius(8), s.Background(groupFill), s.Hover(s.Background(widget.Ink.Alpha(.08)))).Children(func() {
						radioDot(func() bool { return profile.Get() == p.id }, 16)
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
							ui.Text(p.name).Style(rowLabel, s.SingleLine(true))
							ui.Text(p.account).Style(rowCaption, s.TextColor(faint), s.SingleLine(true))
						})
					})
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Text("导入范围").Style(smallText, s.TextColor(secondary), s.Grow(1))
				ui.RadioBase(scope, "all").Label("全部网站").Style(s.Gap(15), s.Align(s.Center)).Children(func() {
					radioDot(func() bool { return scope.Get() == "all" }, 16)
					ui.Text("全部网站").Style(rowLabel)
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(6), smallText, s.TextColor(secondary)).Children(func() {
				ui.Text("请先完全退出 Chrome，导入后可重新打开。")
				ui.Text("导入需要管理员批准。请在系统提示中确认 Wakanda PiG 后选择“是”。").Style(s.MaxLines(2))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("取消").Style(dialogButton, s.Width(70), s.TextColor(secondary)).OnClick(func() { importData.Set(false) })
			ui.Button("导入").Style(primaryDialogButton, s.Width(70)).OnClick(func() { importData.Set(false) })
		})
	})
}
