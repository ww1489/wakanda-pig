package settings

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"wakanda-pig/internal/widget"
)

type pluginEntry struct{ name, description, badge, icon, color string }

func newPluginsPage() settingsPage {
	return pluginList("插件", "官方", []pluginEntry{
		{"Browser Use", "Safely reuse the current chat's in-app browser, tabs, and signed-in state to interact with web pages.", "内置", "globe", "#F4B927"},
		{"Computer Use", "Inspect native desktop apps, click controls, enter text, and verify results.", "内置", "terminal", "#27C6D9"},
		{"Excel", "Create, edit, analyze, and convert Excel workbooks and delimited spreadsheet files with live formulas, professional formatting, charts, data cleaning, and formula recalculation.", "", "chart", "#21A467"},
		{"Image Generation", "Generate images from text or visual references, or edit existing images.", "", "image", "#458FEF"},
		{"PDF", "Create, read, reformat, fill, transform, and validate PDF documents", "", "file", "#FFFFFF"},
		{"video-creator", "Create videos with H3, H3 Max, or H2.3 through the mcode-tools Connector", "", "image", "#8950E9"},
		{"Word", "Create, read, edit, format, repair, compare, and convert Microsoft Word documents", "", "file", "#2874D6"},
	})
}
func newSkillsPage() settingsPage {
	return pluginList("技能", "市场", []pluginEntry{
		{"agent-manage", "Manage the Agents of this Wakanda PiG desktop: list and search them, create and edit Agents.", "内置", "skill", ""},
		{"app-manage", "Work with the desktop app itself: read the account's Token Plan usage and manage settings.", "内置", "skill", ""},
		{"archify", "Create polished, validated architecture, workflow, sequence, data-flow, and lifecycle diagrams.", "个人", "skill", ""},
		{"architect", "Sketch types, signatures, and module structure before code, then stay in the loop while implementation fills in.", "个人", "skill", ""},
		{"architecture-diagram", "Create professional, dark-themed architecture diagrams as standalone HTML files with SVG graphics.", "个人", "skill", ""},
		{"arena", "Spawn N parallel candidates at the same task, pick a base, graft the strongest parts of the losers into it.", "个人", "skill", ""},
		{"automate-me", `Use for "automate me", "create/update/refresh my -mode skill", "turn/capture my preferences or working style into a skill".`, "个人", "skill", ""},
		{"babysit", "Watch an open PR — fix failing CI, handle the straightforward review comments, and drive it to a mergeable state.", "个人", "skill", ""},
		{"baocode-stash", "The user's Stash in BaoCode, their inbox of ideas, bugs and to-dos, one place to keep track of them.", "个人", "skill", ""},
		{"baocode-usage", "BaoCode's record of the model calls in the user's conversations and the associated usage.", "个人", "skill", ""},
		{"benchmark-checklist", "Vet a perf measurement (limiter, tuning, limits, errors, repeatability, relevance, and whether the work happened) before you report or act on it.", "个人", "skill", ""},
		{"blast-radius", "Find what a change could break somewhere else before it ships, beyond the diff, and prove the one fact it's safe because of by running real code.", "个人", "skill", ""},
	})
}

var (
	managementIcon    = s.Of(widget.Plain, s.Width(32), s.Height(32), s.Radius(8), s.TextColor(faint), s.Hover(s.TextColor(widget.Ink)))
	managementItem    = s.Of(widget.Plain, s.Width(s.Fill), s.Height(33), s.Justify(s.Start), s.Gap(8), s.Padding(0, 6), s.Radius(8), widget.FontSize(14), s.Hover(s.Background(groupFill)), s.FocusVisible(s.Background(groupFill)), s.Disabled(s.Opacity(.4)))
	managementCaption = s.Of(smallText, s.TextColor(widget.Ink.Alpha(.645)), s.SingleLine(true), s.Ellipsis("…"))
	managementPrimary = s.Of(dialogButton, s.Background(widget.Ink), s.TextColor(s.Palette.Background), s.Hover(s.Background(widget.Ink.Alpha(.85))), s.Disabled(s.Opacity(1), s.Background(widget.Ink.Alpha(.26)), s.TextColor(s.Palette.Background)))
)

func managementSearch(query *ui.Signal[string], placeholder, key string) {
	ui.Row().Style(s.Height(32), s.Grow(1), s.MinWidth(0), s.Padding(0, 11), s.Gap(8), s.Align(s.Center), s.Radius(10), s.BorderWidth(1), s.BorderColor(widget.Line), s.FocusWithin(s.BorderColor(s.Palette.Accent)), s.TextColor(faint)).Children(func() {
		widget.Icon("search", 16)
		ui.TextInput(query).Placeholder(placeholder).Label(placeholder).Key(key).FocusRing(false).Style(rowLabel, s.Grow(1), s.MinWidth(0), s.Height(30), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.TextColor(widget.Ink), s.PlaceholderColor(faint))
	})
}

type managementRow func(hover *ui.Signal[bool])

func managementGroup(rows []managementRow) {
	ui.Column().Style(groupStyle).Children(func() {
		for i, row := range rows {
			hover := ui.NewSignal(false)
			ui.Row().OnHover(hover.Set).Style(s.Width(s.Fill), s.Height(68), s.Padding(0, 12, 0, 10), s.Gap(10), s.Align(s.Center), s.Radius(12)).Children(func() {
				row(hover)
				if i+1 < len(rows) {
					ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Left(12), s.Right(12), s.Bottom(0), s.Height(1), s.Background(widget.Ink.Alpha(.055)))
				}
			})
		}
	})
}

type pluginState struct {
	enabled, removed, shared *ui.Signal[bool]
	description              *ui.Signal[string]
}

func pluginList(kind, source string, entries []pluginEntry) settingsPage {
	tab, query := ui.NewSignal(0), ui.NewSignal("")
	states := map[string]pluginState{}
	for _, item := range entries {
		states[item.name] = pluginState{ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(item.description)}
	}
	return settingsPage{body: func() {
		scrollPage(kind+"-list", 672, 24, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(32), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Row().Role(ui.RoleTabList).Style(s.Gap(4), s.NoShrink(true)).Children(func() {
					for i, label := range []string{"全部来源", source, "个人"} {
						chosen := func() bool { return tab.Get() == i }
						ui.Button(label).Role(ui.RoleTab).Checked(chosen).Key(kind+"-source-"+label).Style(widget.Plain, rowLabel, s.Height(32), s.Padding(0, 12), s.Radius(8), s.TextColor(secondary), s.Hover(s.TextColor(widget.Ink)), s.When(chosen, s.Background(widget.Ink.Alpha(.05)), s.TextColor(widget.Ink), s.FontWeight(s.Semibold))).OnClick(func() { tab.Set(i) })
					}
				})
				managementSearch(query, "搜索"+kind, kind+"-query")
			})
			ui.Dynamic(func() {
				var rows []managementRow
				q := strings.ToLower(strings.TrimSpace(query.Get()))
				for _, item := range entries {
					personal := item.badge == "个人"
					state := states[item.name]
					if state.removed.Get() || (tab.Get() == 1 && personal) || (tab.Get() == 2 && !personal) || (q != "" && !strings.Contains(strings.ToLower(item.name+" "+state.description.Get()), q)) {
						continue
					}
					rows = append(rows, func(hover *ui.Signal[bool]) { item.row(kind, state, hover) })
				}
				if len(rows) > 0 {
					managementGroup(rows)
					return
				}
				ui.Box().Style(s.Width(s.Fill), s.MinHeight(260), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Text("没有匹配的结果").Style(rowLabel, s.TextColor(secondary)) })
			})
		})
	}}
}

func (item pluginEntry) tile() {
	bg, fg := s.Hex("#FFFFFF"), s.Hex("#545861")
	if item.color != "" {
		bg, fg = s.Hex(item.color), bg
	}
	if item.name == "PDF" {
		fg = s.Hex("#E53935")
	}
	if item.color == "" {
		bg, fg = s.Palette.Background, secondary
	}
	ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true), s.Radius(10), s.BorderWidth(1), s.BorderColor(widget.Line), s.Background(bg), s.TextColor(fg), s.Align(s.Center), s.Justify(s.Center)).Children(func() { widget.Icon(item.icon, 20) })
}

func (item pluginEntry) row(kind string, state pluginState, hover *ui.Signal[bool]) {
	on, removed := state.enabled, state.removed
	revoke := ui.NewSignal(false)
	confirm, share, detail := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	action, title, message := "卸载", "卸载「"+item.name+"」插件？", "卸载后，桌面端、移动端和网页端都将移除此插件。"
	if kind == "技能" {
		action, title, message = "删除", "删除 "+item.name+"？", "删除后，需要重新安装才能再次使用此技能。"
	}
	ui.Button("").Key("detail-"+item.name).Label(item.name+" 详情").Style(widget.Plain, s.Grow(1), s.MinWidth(0), s.Gap(16), s.Height(44), s.Justify(s.Start), s.Hover(s.Background(s.Transparent))).OnClick(func() { detail.Set(true) }).Children(func() {
		item.tile()
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MaxWidth(480), s.Gap(2)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Text(item.name).Style(rowLabel, s.FontWeight(s.Semibold), s.LetterSpacing(-.6))
				if item.badge != "" {
					ui.Text(item.badge).Style(rowCaption)
				}
			})
			ui.Text(state.description).Style(managementCaption, s.MarginRight(32))
		})
	})
	if item.badge == "个人" {
		ui.Button("").Label("分享链接").Key("share-" + item.name).Style(managementIcon).Tooltip("分享链接").OnClick(func() { share.Set(true) }).Children(func() { widget.Icon("link", 18) })
	}
	pluginMore(item.name, hover, s.End, func(menu *ui.MenuParts) {
		managementOption(menu, "立即试用", "chat", func() { detail.Set(true) }).Disabled(func() bool { return !on.Get() })
		if state.shared.Peek() {
			ui.Box().Style(s.Height(1), s.Background(widget.Ink.Alpha(.08)), s.MarginX(8), s.MarginY(4))
			managementOption(menu, "撤销分享", "link", func() { revoke.Set(true) })
		}
		if kind == "插件" || item.badge != "内置" {
			// A built-in plugin's 卸载 shows red like any other but does
			// nothing: live, it never opened the confirmation.
			managementOption(menu, action, "trash", func() { confirm.Set(true) }).Disabled(item.badge == "内置").Style(s.Disabled(s.Opacity(1)))
		}
	})
	compactToggle("启用或停用 "+item.name, kind+item.name, on)
	modal(confirm, func(panel ui.Element) {
		cancel, remove := func() { confirm.Set(false) }, func() { confirm.Set(false); removed.Set(true) }
		if kind == "插件" {
			pluginUninstall(panel, title, message, func() { pluginImpact(item.name) }, cancel, remove)
			return
		}
		confirmDialog(panel, title, message, action, cancel, remove)
	})
	modal(detail, func(panel ui.Element) {
		close := func() { detail.Set(false) }
		panel.Label(item.name+" 详情").Style(s.Width(600), s.MaxWidth(s.Percent(96)), s.MaxHeight(s.Percent(94)), s.BorderWidth(0), s.Radius(20), s.Padding(20), s.Gap(0))
		if kind == "技能" && item.badge == "内置" {
			ui.Text("当前端暂不支持查看内置技能详情").Style(rowLabel)
			ui.Button("关闭").Style(dialogButton).OnClick(close)
			return
		}
		status, editing := ui.NewSignal(""), ui.NewSignal(false)
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			if kind == "插件" {
				ui.Box().Style(s.Width(48), s.Height(48), s.Align(s.Center), s.Justify(s.Center), s.MarginRight(6), s.BorderWidth(1), s.BorderColor(widget.Line), s.Radius(12)).Children(item.tile)
				ui.Column().Children(func() {
					ui.Text(item.name).Style(widget.FontSize(20), s.FontWeight(s.Semibold))
					ui.Text("开发者 MiniMax").Style(rowCaption, s.TextColor(faint))
				})
				ui.Spacer()
			} else {
				ui.Text(item.name).Style(s.FontWeight(s.Semibold))
				ui.Spacer()
				ui.Button("").Label("在 Wakanda PiG 中试用").Style(widget.Plain, s.BorderWidth(1), s.BorderColor(widget.Line), s.Height(32), s.Padding(0, 12), s.Radius(8), s.Gap(6), smallText).Disabled(func() bool { return !on.Get() }).OnClick(close).Children(func() { widget.Icon("chat", 18); ui.Text("在 Wakanda PiG 中试用") })
				widget.IconButton("分享链接", "link").Style(managementIcon).OnClick(func() { close(); share.Set(true) })
			}
			align := s.End
			if kind == "插件" {
				align = s.Start
			}
			pluginMore("detail-"+item.name, ui.NewSignal(true), align, func(menu *ui.MenuParts) {
				if kind == "插件" {
					managementOption(menu, "重新安装", "refresh", func() { status.Set("已重新安装") }).Disabled(item.badge == "内置")
					managementOption(menu, "反馈问题", "chat", func() { editing.Set(true) })
				} else {
					managementOption(menu, "编辑", "edit", func() { editing.Set(true) })
				}
				managementOption(menu, action, "trash", func() { close(); confirm.Set(true) }).Disabled(item.badge == "内置")
			})
			widget.IconButton("关闭", "close").Style(managementIcon).OnClick(close)
		})
		ui.Dynamic(func() {
			if msg := status.Get(); msg != "" {
				ui.Text(msg).Style(rowCaption)
			}
			if editing.Get() {
				text, label := state.description.Peek(), "保存"
				if kind == "插件" {
					text, label = "", "提交反馈"
				}
				value := ui.NewSignal(text)
				ui.TextArea(value).Label(label).Style(s.Width(s.Fill), s.Height(240), s.MarginY(16))
				ui.Button(label).Style(dialogButton).Disabled(func() bool { return strings.TrimSpace(value.Get()) == "" }).OnClick(func() {
					if kind == "技能" {
						state.description.Set(value.Peek())
					} else {
						status.Set("已提交反馈")
					}
					editing.Set(false)
				})
				return
			}
			if kind == "技能" {
				ui.Column().Style(s.MarginTop(20), s.Width(s.Fill), s.Radius(14), s.Background(groupFill)).Children(func() {
					ui.Text("SKILL.md").Style(smallText, s.Padding(12), s.Width(s.Fill), s.Background(widget.Ink.Alpha(.08)))
					ui.Text(func() string {
						return "---\nname: " + item.name + "\ndescription: " + state.description.Get() + "\n---"
					}).Style(smallText, s.Padding(16), s.Font("Consolas, monospace"), s.MaxLines(15), s.MinHeight(340))
				})
				return
			}
			ui.Text(item.description).Style(smallText, s.TextColor(secondary), s.MaxLines(6), s.MarginTop(20), s.MarginBottom(12))
			if item.name == "Excel" {
				excelExamples(close)
			}
			ui.Text("详情").Style(smallText, s.TextColor(secondary), s.MarginTop(40), s.MarginBottom(12))
			ui.Row().Style(s.BorderWidth(1), s.BorderColor(widget.Line), s.Radius(10), s.Padding(12), s.Gap(20)).Children(func() {
				field := func(label, value string) {
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() { ui.Text(label).Style(rowCaption); ui.Text(value).Style(smallText) })
				}
				if item.name == "Excel" {
					field("版本", "1.0.5")
				}
				field("作者", "MiniMax")
			})
			ui.Button("使用").Style(managementPrimary, s.Width(s.Fill), s.MarginTop(28), s.Radius(8)).Disabled(func() bool { return !on.Get() }).OnClick(close)
		})
	})
	// 撤销分享 is the compact confirmation, its action gray, not red.
	modal(revoke, func(panel ui.Element) {
		cancel := func() { revoke.Set(false) }
		compactDialog(panel, "撤销分享", "撤销分享后，分享链接将无法访问，之后仍可再次发布。", cancel, func() {
			ui.Button("取消").Style(dialogButton, s.Background(widget.Ink.Alpha(.05))).OnClick(cancel)
			ui.Button("撤销分享").Label("确认撤销分享").Style(dialogButton, s.Background(widget.Ink.Alpha(.05))).OnClick(func() { state.shared.Set(false); cancel() })
		})
	})
	modal(share, func(panel ui.Element) {
		skillShare(panel, item.name, func() { share.Set(false) }, func() { state.shared.Set(true); share.Set(false) })
	})
}

// skillVersions are the versions MiniMax shows when sharing a skill,
// for the skills whose SKILL.md names one.
var skillVersions = map[string]string{"archify": "2.16"}

// skillShare is MiniMax's 分享技能: 480 wide and 20 in, 正在打包... while
// it packs the skill, then the skill on a bordered card and 创建链接 in
// black. Measured live, 273 tall packing and 247 ready.
func skillShare(panel ui.Element, name string, cancel, create func()) {
	ready := ui.NewSignal(false)
	ui.Current().After(600*time.Millisecond, func() { ready.Set(true) })
	panel.Label("分享技能").Style(s.Width(480), s.MaxWidth(480), s.Padding(20), s.Gap(0), s.Radius(20), s.BorderWidth(0), s.Shadow(s.BoxShadow{}))
	ui.Row().Style(s.Width(s.Fill), s.Height(30), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text("分享技能").Style(widget.FontSize(20), s.LineHeight(28.0/20), s.FontWeight(s.Semibold), s.Grow(1))
		ui.Button("").Label("关闭").Style(widget.Plain, s.Width(30), s.Height(30), s.Radius(8), s.NoShrink(true), s.TextColor(faint), s.Hover(s.Background(widget.Ink.Alpha(.05)), s.TextColor(widget.Ink))).OnClick(cancel).Children(func() { widget.Icon("close", 20) })
	})
	ui.Text("发布后，任何拿到链接的人都可以查看并在 Wakanda PiG 安装该技能").Style(rowLabel, s.TextColor(secondary), s.MarginTop(4))
	ui.Show(ready, func() {
		ui.Row().Style(s.Width(s.Fill), s.MarginTop(20), s.Padding(17), s.Gap(10), s.Align(s.Center), s.Radius(12), s.BorderWidth(1), s.BorderColor(widget.Line)).Children(func() {
			ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true), s.Radius(10), s.Background(groupFill), s.TextColor(secondary), s.Align(s.Center), s.Justify(s.Center)).Children(func() { widget.Icon("skill", 20) })
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(name).Style(rowLabel, s.FontWeight(s.Medium), s.SingleLine(true), s.Ellipsis("…"))
				ui.Row().Style(s.Gap(12)).Children(func() {
					ui.Text("开发者 goking").Style(rowCaption, s.TextColor(faint))
					if v := skillVersions[name]; v != "" {
						ui.Text("版本 "+v).Style(rowCaption, s.TextColor(faint))
					}
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.MarginTop(20), s.Justify(s.End), s.Gap(16)).Children(func() {
			ui.Button("取消").Style(dialogButton, s.Background(widget.Ink.Alpha(.05))).OnClick(cancel)
			ui.Button("").Label("创建链接").Style(managementPrimary, s.Width(110), s.Gap(6)).OnClick(create).Children(func() { widget.Icon("link", 16); ui.Text("创建链接") })
		})
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(179), s.Gap(12), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Spinner().Label("正在打包").Style(widget.FontSize(20), s.TextColor(faint))
			ui.Text("正在打包...").Style(smallText, s.TextColor(secondary))
		})
	})
}

// pluginSkills is the skill each official plugin brings, as its
// plugin.json in MiniMax's plugin cache lists it.
var pluginSkills = map[string]string{"Browser Use": "control-in-app-browser", "Computer Use": "computer-use", "Excel": "xlsx", "Image Generation": "image-generation", "PDF": "pdf", "video-creator": "write-h3-prompts", "Word": "docx"}

// pluginUninstall is MiniMax's plugin uninstall dialog, its own and not
// confirmDialog: 480 wide, 24 in and 20 round with no edge, an 18 px
// title with a 22 px close button, the message 16 under it, then 24
// apart what goes with the plugin and 取消 left of the red 卸载.
// Measured live, 281 tall.
func pluginUninstall(panel ui.Element, title, message string, impact func(), cancel, uninstall func()) {
	panel.Label(title).Style(s.Width(480), s.MaxWidth(480), s.Padding(24), s.Gap(24), s.Radius(20), s.BorderWidth(0), s.Shadow(s.BoxShadow{}))
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		ui.Row().Style(s.Height(26), s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(widget.FontSize(18), s.LineHeight(26.0/18), s.FontWeight(s.Medium), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
			ui.Button("").Label("关闭").Style(widget.Plain, s.Width(22), s.Height(22), s.Padding(1), s.Radius(6), s.NoShrink(true), s.TextColor(faint), s.Hover(s.Background(widget.Ink.Alpha(.05)), s.TextColor(widget.Ink))).OnClick(cancel).Children(func() { widget.Icon("close", 20) })
		})
		ui.Text(message).Style(rowLabel, s.TextColor(secondary))
	})
	impact()
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(16)).Children(func() {
		ui.Button("取消").Style(dialogButton, s.Background(widget.Ink.Alpha(.05))).OnClick(cancel)
		ui.Button("卸载").Style(redButton).OnClick(uninstall)
	})
}

// pluginImpact is what uninstalling a plugin takes with it, which loads
// first, in a 12 px bordered box under a 38 px header.
func pluginImpact(name string) {
	ready := ui.NewSignal(false)
	ui.Current().After(400*time.Millisecond, func() { ready.Set(true) })
	ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(borderDefault)).Children(func() {
		ui.Row().Style(s.Height(38), s.Padding(0, 20), s.Align(s.Center), s.Background(groupFill)).Children(func() {
			ui.Text(func() string {
				if !ready.Get() {
					return "正在加载受影响项目"
				}
				return "将移除 1 个技能"
			}).Style(rowLabel, s.TextColor(secondary))
		})
		ui.Column().Style(s.Padding(8, 20)).Children(func() {
			ui.Show(ready, func() {
				ui.Row().Style(s.Height(30), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.TextColor(faint)).Children(func() { widget.Icon("skill", 16) })
					ui.Text(pluginSkills[name]).Style(smallText, s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
					ui.Text("技能").Style(smallText, s.Padding(2, 4), s.Radius(6), s.Background(groupFill), s.TextColor(faint))
				})
			}, func() {
				ui.Row().Style(s.Height(30), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
					ui.Spinner().Label("加载中").Style(widget.FontSize(12.8), s.TextColor(faint))
				})
			})
		})
	})
}

func excelExamples(close func()) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(24, 16), s.Radius(16), s.Gap(16), s.Background(s.Hex("#3CC0FF"))).Children(func() {
		for _, example := range []string{"Clean this CSV and turn it into a formatted Excel workbook with formulas and charts", "Update this existing Excel workbook while preserving its formulas, formatting, and named ranges", "Analyze this large XLSX file and create an Excel-native summary using SUMIFS and COUNTIFS"} {
			ui.Button("").Label(example).Style(widget.Plain, s.Width(s.Fill), s.Height(49), s.Radius(12), s.Padding(0, 8, 0, 12), s.Gap(12), s.Background(s.Palette.Background.Alpha(.8))).OnClick(close).Children(func() {
				ui.Text(example).Style(smallText, s.Grow(1), s.MinWidth(0), s.MaxLines(2))
				ui.Box().Style(s.Width(24), s.Height(24), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.Background(widget.Ink.Alpha(.1))).Children(func() { widget.Icon("right", 14) })
			})
		}
	})
	ui.Text("技能 1").Style(smallText, s.TextColor(secondary), s.MarginTop(40), s.MarginBottom(8))
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Height(32)).Children(func() { widget.Icon("skill", 20); ui.Text("xlsx").Style(smallText, s.FontWeight(s.Semibold)) })
}

func pluginMore(name string, hover *ui.Signal[bool], align s.Alignment, items func(*ui.MenuParts)) {
	open := ui.NewSignal(false)
	menu := ui.MenuBase(open)
	menu.Trigger.Key("more-"+name).Label(name+" 的更多操作").Style(managementIcon, s.Opacity(0), s.When(func() bool { return hover.Get() || open.Get() }, s.Opacity(1)), s.Focused(s.Opacity(1))).Children(func() { widget.Icon("more", 18) })
	menu.Popup(func(panel ui.Element) { panel.Style(choicePanel, s.Width(200), s.Gap(0)); items(menu) }, ui.Placement{Side: ui.SideBottom, Align: align, Offset: 4})
}

func managementOption(menu *ui.MenuParts, label, icon string, click func()) ui.Element {
	item := menu.Item().Label(label).Style(managementItem).FocusRing(false).OnClick(click)
	color := secondary
	if icon == "trash" {
		color = s.Palette.Danger
		item.Style(s.TextColor(color))
	}
	return item.Children(func() {
		ui.Icon(widget.Glyph(icon)).Style(s.Width(18), s.Height(18), s.TextColor(color))
		ui.Text(label)
	})
}
