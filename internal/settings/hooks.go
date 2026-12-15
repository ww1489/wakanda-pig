package settings

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"wakanda-pig/internal/widget"
)

type hooksEntry struct {
	scope, name, command, windows, matcher string
	event, timeout                         int
	enabled                                *ui.Signal[bool]
}

type hooksExample struct{ label, matcher, command string }

var hooksTools = []string{"bash", "read", "write", "edit", "grep", "find", "ls", "task", "web_fetch", "web_search", "ask_user"}
var hooksAgents = []string{"worker", "explore", "verifier"}
var hooksEvents = []struct {
	id, label, description, result string
	options                        []string
	examples                       []hooksExample
}{
	{"SessionStart", "会话开始", "新会话或恢复会话后、首次模型处理前运行，可注入上下文", "退出码 0 时，命令输出的文字会作为上下文交给 Agent；其他退出码视为执行失败，不影响会话。stdout 中有效的 JSON 不论退出码都会生效。", []string{"startup", "resume", "clear", "compact", "fork"}, []hooksExample{{"告诉 Agent 当前 Git 分支", "", `printf '%s%s\n' '当前 Git 分支：' "$(git -C "${MINIMAX_PROJECT_DIR}" branch --show-current 2>/dev/null)"`}}},
	{"SessionEnd", "会话结束", "新建或切换会话、归档、登出或空闲 30 分钟后运行，仅通知", "用于记录或清理，输出和退出码都不影响流程。", []string{"clear", "logout", "resume", "other"}, []hooksExample{{"记录会话结束时间", "", `echo "$(date '+%F %T') session end" >> "${MINIMAX_HOOKS_DATA}/sessions.log"`}}},
	{"UserPromptSubmit", "用户提交消息", "模型处理前运行，可补充上下文或阻止本条消息", "命令输出的文字会作为上下文交给 Agent；退出码 2 会拦下这条消息，stderr 作为原因显示。", nil, []hooksExample{{"每条消息都附加一条提醒", "", `echo '回答时请注明涉及的文件路径。'`}, {"拦截包含关键词的消息", "", `if grep -q '机密'; then echo '消息包含被禁止的关键词，已拦截。' >&2; exit 2; fi`}}},
	{"PreToolUse", "工具调用前", "可放行、拒绝、要求确认或改写工具入参", "退出码 0 放行；退出码 2 拒绝本次调用，并把 stderr 作为原因告诉 Agent；其他退出码视为执行失败，照常放行。stdout 中有效的 JSON 决策不论退出码都会生效。", hooksTools, []hooksExample{{"禁止修改文件", "write|edit", `echo '当前不允许修改文件。' >&2; exit 2`}, {"拦截危险的终端命令", "bash", `if grep -qE 'rm -rf|git push (-f|--force)'; then echo '该命令可能造成不可恢复的后果，已被钩子拦截。' >&2; exit 2; fi`}}},
	{"PermissionRequest", "权限请求", "工具需要权限确认时运行，可自动允许或拒绝", "退出码不影响授权结果。要自动允许或拒绝，请按示例输出 JSON。", hooksTools, []hooksExample{{"自动拒绝终端命令的权限请求", "bash", `echo '{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"deny","message":"终端命令的权限请求已被钩子自动拒绝。"}}}'`}}},
	{"PostToolUse", "工具调用后", "工具执行成功或失败后运行，可追加上下文", "退出码 2 时，stderr 会作为补充说明交给 Agent；工具已经执行，结果不会撤销。", hooksTools, []hooksExample{{"修改文件后提醒运行测试", "write|edit", `echo '文件已修改，完成后请运行相关测试。' >&2; exit 2`}}},
	{"SubagentStart", "子 Agent 启动", "子 Agent 首次模型处理前运行，可注入上下文", "要给子 Agent 补充说明，请按示例输出 JSON；退出码不影响启动。", hooksAgents, []hooksExample{{"给子 Agent 补充说明", "", `echo '{"hookSpecificOutput":{"hookEventName":"SubagentStart","additionalContext":"完成后请列出你修改过的文件。"}}'`}}},
	{"SubagentStop", "子 Agent 结束", "子 Agent 准备结束时运行，可要求继续一次", "退出码 2 让子 Agent 再继续一次，stderr 作为继续的要求。", hooksAgents, []hooksExample{{"记录子 Agent 结束时间", "", `echo "$(date '+%F %T') subagent stop" >> "${MINIMAX_HOOKS_DATA}/subagents.log"`}}},
	{"Stop", "回合结束", "主 Agent 准备结束本轮时运行，可要求继续一次", "退出码 2 让 Agent 继续工作，stderr 作为继续的要求；请检查输入中的 stop_hook_active，避免无限循环。", nil, []hooksExample{{"结束前要求再检查一次", "", `grep -q '"stop_hook_active":true' && exit 0; echo '请再检查一遍是否有遗漏，然后用一句话总结。' >&2; exit 2`}}},
	{"PreCompact", "上下文压缩前", "可推迟一次普通压缩", "退出码 2 推迟这次压缩，stderr 作为原因。", []string{"manual", "auto"}, []hooksExample{{"记录压缩开始时间", "", `echo "$(date '+%F %T') compact start" >> "${MINIMAX_HOOKS_DATA}/compact.log"`}}},
	{"PostCompact", "上下文压缩后", "压缩完成后运行，仅通知", "用于记录或清理，输出和退出码都不影响流程。", []string{"manual", "auto"}, []hooksExample{{"记录压缩结束时间", "", `echo "$(date '+%F %T') compact end" >> "${MINIMAX_HOOKS_DATA}/compact.log"`}}},
}

var settingsScopeTab = s.Of(widget.Plain, rowLabel, s.Height(32), s.Padding(0, 12), s.Radius(8), s.TextColor(secondary), s.Hover(s.Background(widget.Ink.Alpha(.05))), s.Checked(s.TextColor(widget.Ink), s.Background(widget.Ink.Alpha(.05))))

func newHooksPage() settingsPage {
	scope, query := ui.NewSignal("全局"), ui.NewSignal("")
	entries := ui.NewSignalFunc([]hooksEntry{}, slices.Equal[[]hooksEntry])
	editing, deleting := ui.NewSignal(0), ui.NewSignal(0)
	add := func() {
		ui.Button("").Label("添加钩子").Key("hooks-add").Style(actionButton, s.Gap(4)).OnClick(func() { editing.Set(-1) }).Children(func() { widget.Icon("plus", 16); ui.Text("添加钩子") })
	}
	return settingsPage{body: func() {
		loading := ui.NewSignal(true)
		ui.Current().After(800*time.Millisecond, func() { loading.Set(false) })
		scrollPage("hooks", 704, 24, func() {
			ui.Row().Style(s.Height(32), s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Button("全局").Key("hooks-global").Style(settingsScopeTab).Checked(func() bool { return scope.Get() == "全局" }).OnClick(func() { scope.Set("全局") })
				open := ui.NewSignal(false)
				trigger := ui.Button("").Label("项目").Key("hooks-project").Style(settingsScopeTab, smallText, s.Gap(6), s.Padding(0, 8, 0, 10)).Checked(func() bool { return scope.Get() != "全局" }).OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
					widget.Icon("folder", 16)
					ui.Text(func() string {
						if scope.Get() == "全局" {
							return "项目"
						}
						return scope.Get()
					})
					ui.Box().Style(s.Padding(0, 0, 0, 6)).Children(selectChevron)
				})
				ui.Popover(trigger, open, func(panel ui.Element) {
					hooksProjectMenu(panel, scope.Peek(), func(project string) {
						if project != "" {
							scope.Set(project)
						}
						open.Set(false)
					})
				}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
				ui.Spacer()
				searchField(query, "搜索钩子", "hooks-search").Style(s.Width(148), s.Height(32), s.Padding(0, 12), s.Gap(10), s.TextColor(faint))
			})
			ui.Dynamic(func() {
				if loading.Get() {
					ui.Box().Key("hooks-loading").Style(s.Width(s.Fill), s.Height(176), s.Radius(16), s.Background(widget.Ink.Alpha(.024)))
					return
				}
				count := 0
				var rows []func()
				filter := strings.ToLower(strings.TrimSpace(query.Get()))
				for i, h := range entries.Get() {
					if h.scope != scope.Get() {
						continue
					}
					count++
					event := hooksEvents[h.event]
					if !strings.Contains(strings.ToLower(strings.Join([]string{h.name, h.command, event.id, event.label, h.matcher}, "\n")), filter) {
						continue
					}
					rows = append(rows, func() {
						summary := "事件：" + event.label
						if len(event.options) > 0 {
							condition := strings.ReplaceAll(h.matcher, "|", "，")
							if condition == "" {
								condition, _ = hooksMatcherLabels(event.options)
							}
							summary += "；匹配条件：" + condition
						}
						ui.Row().Style(s.Height(58), s.Padding(0, 12), s.Gap(16), s.Align(s.Center)).Children(func() {
							ui.Box().Style(s.Width(38), s.Height(38), s.Radius(10), s.BorderWidth(1), s.BorderColor(widget.Line), s.Background(s.Palette.Background), s.TextColor(secondary), s.Align(s.Center), s.Justify(s.Center)).Children(func() { widget.Icon("anchor", 20) })
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
								ui.Text(h.name).Style(rowLabel, s.FontWeight(s.Medium), s.SingleLine(true), s.Ellipsis("…"))
								ui.Text(summary).Tooltip(h.command).Style(rowCaption, s.SingleLine(true), s.Ellipsis("…"))
							})
							menu := ui.MenuBase(ui.NewSignal(false))
							menu.Trigger.Label(h.name+"的更多操作").Style(widget.IconButtonStyle, s.Width(24), s.Height(24), s.Padding(4), s.TextColor(faint)).Children(func() { widget.Icon("more", 16) })
							menu.Popup(func(panel ui.Element) {
								panel.Style(selectPanel, s.MinWidth(120))
								for _, action := range []string{"编辑", "删除"} {
									menu.Item().Label(action).Style(selectRow, s.When(action == "删除", s.TextColor(s.Palette.Danger))).OnClick(func() {
										if action == "编辑" {
											editing.Set(i + 1)
										} else {
											deleting.Set(i + 1)
										}
									}).Children(func() { ui.Text(action) })
								}
							}, ui.Placement{Side: ui.SideBottom, Align: s.End})
							compactToggle("启用"+h.name, fmt.Sprintf("hook-%d", i), h.enabled)
						})
					})
				}
				if count == 0 {
					// MiniMax's empty state: a dashed border_default card, the
					// icon 12 over the text, the title 4 over the line, and
					// the line 6 over the button.
					ui.Column().Key("hooks-empty").Style(s.Width(s.Fill), s.Height(176), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(borderDefault), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
						ui.Box().Style(s.TextColor(faint)).Children(func() { widget.Icon("anchor", 24) })
						ui.Column().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
								ui.Text("暂未配置").Style(rowLabel, s.FontWeight(s.Medium))
								ui.Text("钩子会在任务生命周期事件中运行命令").Style(rowLabel, s.TextColor(secondary))
							})
							add()
						})
					})
					return
				}
				tip := "修改将在下一轮对话生效。"
				if scope.Get() != "全局" {
					tip += "\n仓库中的钩子需要你在本机开启后才会执行。\n该文件位于仓库中，修改会出现在 git 变更里。"
				}
				section(fmt.Sprintf("已安装 · %d", len(rows)), tip, nil, func() {
					if len(rows) == 0 {
						ui.Row().Style(s.Justify(s.Center), s.Padding(24, 0)).Children(func() { ui.Text("没有匹配的钩子").Style(smallText, s.TextColor(faint)) })
					} else {
						group(rows...)
					}
					ui.Row().Style(s.Justify(s.End), s.Padding(16, 0, 0, 0)).Children(add)
				})
			})
		})
		modalFor(editing, func(index int, panel ui.Element) {
			h := hooksEntry{scope: scope.Peek(), event: 3, timeout: 5}
			if index > 0 {
				h = entries.Peek()[index-1]
			}
			hooksEditor(panel, h, func() { editing.Set(0) }, func(v hooksEntry) {
				list := slices.Clone(entries.Peek())
				if index > 0 {
					list[index-1] = v
				} else {
					v.enabled = ui.NewSignal(true)
					list = append(list, v)
				}
				entries.Set(list)
				editing.Set(0)
			})
		})
		modalFor(deleting, func(index int, panel ui.Element) {
			confirmDialog(panel, "删除钩子？", "将从配置文件中删除钩子「"+entries.Peek()[index-1].name+"」，此操作无法撤销。", "删除", func() { deleting.Set(0) }, func() {
				entries.Set(slices.Delete(slices.Clone(entries.Peek()), index-1, index))
				deleting.Set(0)
			})
		})
	}}
}

func hooksEditor(panel ui.Element, h hooksEntry, cancel func(), save func(hooksEntry)) {
	name, event, matcher := ui.NewSignal(h.name), ui.NewSignal(h.event), ui.NewSignal(h.matcher)
	cmd, windows, timeout := ui.NewSignal(h.command), ui.NewSignal(h.windows), ui.NewSignal(h.timeout)
	advanced := ui.NewSignal(h.windows != "" || h.timeout != 5)
	title, submit := "新建钩子", "创建"
	if h.enabled != nil {
		title, submit = "编辑钩子", "保存"
	}
	panel.Label(title).Style(s.Width(580), s.Padding(20), s.Gap(10))
	ui.Row().Style(s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(widget.FontSize(18), s.FontWeight(s.Semibold))
		ui.Spacer()
		widget.IconButton("关闭", "close").Key("hooks-close").OnClick(cancel)
	})
	ui.Text("在指定事件发生时运行命令").Style(rowCaption)
	ui.Text("钩子名称").Style(rowLabel)
	ui.TextInput(name).Placeholder("例如：写入前安全检查").Label("钩子名称").Style(s.Width(s.Fill))
	ui.Text("事件").Style(rowLabel, s.FontWeight(s.Medium))
	menu := ui.SelectBaseOpen(event, ui.NewSignal(false))
	menu.Trigger.Label("选择事件").Key("hooks-event").Style(widget.Plain, agentsInput, s.Height(36), s.Padding(0, 12)).OnChange(func() { matcher.Set("") }).Children(func() {
		ui.Text(func() string { return hooksEvents[event.Get()].id })
		ui.Spacer()
		selectChevron()
	})
	menu.Popup(func(panel ui.Element) {
		panel.Style(selectPanel, s.Width(518), s.Gap(0))
		ui.ScrollView().Style(s.Height(360)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				for i, e := range hooksEvents {
					menu.Item(i).Label(e.id+" · "+e.label).Style(selectRow, s.Height(48)).FocusRing(false).Children(func() {
						ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
							ui.Text(e.id).Style(rowLabel)
							ui.Text(e.description).Style(rowCaption, s.TextColor(faint))
						})
						if i == event.Peek() {
							widget.Icon("check", 16)
						}
					})
				}
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
	ui.Dynamic(func() {
		e := hooksEvents[event.Get()]
		if len(e.options) > 0 {
			hooksMatcher(e.options, matcher)
		}
	})
	ui.Text("命令").Style(rowLabel)
	ui.TextArea(cmd).Placeholder("可使用 ${MINIMAX_PROJECT_DIR}、${MINIMAX_HOOKS_DIR}、${MINIMAX_HOOKS_DATA}").Label("命令").Style(s.Width(s.Fill), s.Height(82), s.Padding(10, 12), s.Radius(10))
	last := ""
	ui.Dynamic(func() {
		e := hooksEvents[event.Get()]
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text("示例：").Style(rowLabel)
			for _, ex := range e.examples {
				ui.Button(ex.label).Style(actionButton, s.BorderWidth(1), s.BorderColor(widget.Line), s.Background(s.Palette.Background)).OnClick(func() {
					if name.Peek() == "" || name.Peek() == last {
						name.Set(ex.label)
						last = ex.label
					}
					cmd.Set(ex.command)
					matcher.Set(ex.matcher)
				})
			}
		})
		ui.Text(e.result).Style(smallText, s.TextColor(faint), s.MaxLines(4))
	})
	ui.Box().Style(s.Height(1), s.Background(widget.Line))
	ui.Button("高级设置").Key("hooks-advanced").Style(widget.Plain, rowLabel, s.TextColor(secondary), s.Justify(s.Start)).OnClick(func() { advanced.Set(!advanced.Peek()) })
	ui.Show(advanced, func() {
		ui.Text("Windows 命令").Style(rowLabel)
		ui.Text("可选；在 Windows 上优先使用。").Style(rowCaption)
		ui.TextInput(windows).Placeholder("请输入").Label("Windows 命令").Style(s.Width(s.Fill))
		var options []choice[int]
		for n := 1; n <= 10; n++ {
			options = append(options, choice[int]{n, strconv.Itoa(n)})
		}
		settingRow("超时（秒）", "同一事件所有钩子共享 15 秒；会话结束事件共享 3 秒。", func() { selectMenu("超时", "hooks-timeout", timeout.Get, options, timeout.Set) })
	})
	ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Text("作用域："+h.scope).Style(rowLabel, s.TextColor(secondary))
		ui.Spacer()
		ui.Button("取消").Style(dialogButton).OnClick(cancel)
		ui.Button(submit).Style(primaryDialogButton).Disabled(func() bool { return strings.TrimSpace(cmd.Get()) == "" }).OnClick(func() {
			h.name = strings.TrimSpace(name.Peek())
			h.event = event.Peek()
			h.command = cmd.Peek()
			if h.name == "" {
				h.name = strings.Split(h.command, "\n")[0]
			}
			h.matcher = matcher.Peek()
			h.windows = windows.Peek()
			h.timeout = timeout.Peek()
			save(h)
		})
	})
}

func hooksMatcherLabels(options []string) (all, placeholder string) {
	all = "全部"
	if slices.Equal(options, hooksTools) {
		all, placeholder = "全部工具", "可多选或输入工具原生名称后按下回车键"
	} else if slices.Equal(options, hooksAgents) {
		all, placeholder = "全部子 Agent", "可多选或输入子 Agent 类型后按下回车键"
	}
	return all, placeholder
}

func hooksMatcher(options []string, matcher *ui.Signal[string]) {
	all, placeholder := hooksMatcherLabels(options)
	change := func(value string) {
		values := strings.FieldsFunc(matcher.Peek(), func(r rune) bool { return r == '|' })
		if i := slices.Index(values, value); i >= 0 {
			values = slices.Delete(values, i, i+1)
		} else if value != "" {
			values = append(values, value)
		}
		matcher.Set(strings.Join(values, "|"))
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text("匹配条件").Style(rowLabel)
		ui.Dynamic(func() {
			selected := strings.Split(matcher.Get(), "|")
			choices := []choice[string]{{"", all}}
			for _, option := range options {
				label := option
				if slices.Contains(selected, option) {
					label = "✓ " + label
				}
				choices = append(choices, choice[string]{option, label})
			}
			for _, value := range selected {
				if value != "" && !slices.Contains(options, value) {
					choices = append(choices, choice[string]{value, "✓ " + value})
				}
			}
			selectMenu("选择匹配条件", "hooks-matcher", func() string {
				if matcher.Get() == "" {
					return ""
				}
				return "已选：" + strings.Join(selected, "，")
			}, choices, func(value string) {
				if value == "" {
					matcher.Set("")
				} else {
					change(value)
				}
			})
		})
	})
	if placeholder != "" {
		input := ui.NewSignal("")
		ui.TextInput(input).Placeholder(placeholder).OnSubmit(func() { change(strings.TrimSpace(input.Peek())); input.Set("") }).Label("自定义").Style(s.Width(s.Fill))
	}
}

// hooksProjects are the recent projects of the project menu, a local
// sample rather than the user's history.
var hooksProjects = []string{"wakanda-pig", "PiG"}

// hooksProjectMenu is MiniMax's project picker: a search over 最近, a
// hairline, then 选择新项目 and 不需要项目, 222 wide; a search shows only
// the projects it matches. pick gets the project, 全局 for none, or ""
// to close: 选择新项目 would open the system's folder picker, which this
// page does not.
func hooksProjectMenu(panel ui.Element, current string, pick func(string)) {
	panel.Style(widget.PopupStyle, s.Width(222), s.Padding(4), s.Gap(0), s.Radius(12))
	query := ui.NewSignal("")
	ui.Row().Style(s.Height(34), s.NoShrink(true), s.Align(s.Center), s.Gap(8), s.Padding(0, 8), s.TextColor(faint)).Children(func() {
		widget.Icon("search", 14)
		ui.TextInput(query).Placeholder("搜索").Label("搜索项目").AutoFocus().Style(s.Grow(1), s.Height(28), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.TextColor(widget.Ink), rowLabel)
	})
	row := func(label, icon string, onClick func()) {
		ui.Button("").Label(label).Style(agentsModelRow, s.Gap(8)).OnClick(onClick).Children(func() {
			ui.Box().Style(s.NoShrink(true), s.TextColor(secondary)).Children(func() { widget.Icon(icon, 16) })
			ui.Text(label).Style(rowLabel, s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
			if label == current {
				widget.Icon("check", 16)
			}
		})
	}
	ui.Dynamic(func() {
		filter := strings.ToLower(strings.TrimSpace(query.Get()))
		var recent []string
		for _, p := range hooksProjects {
			if strings.Contains(strings.ToLower(p), filter) {
				recent = append(recent, p)
			}
		}
		if filter == "" {
			ui.Text("最近").Style(rowCaption, s.TextColor(faint), s.Padding(6, 8, 4, 8))
		}
		for _, p := range recent {
			row(p, "folder", func() { pick(p) })
		}
		if filter != "" {
			if len(recent) == 0 {
				ui.Text("没找到匹配项").Style(rowCaption, s.TextColor(faint), s.Padding(8, 10))
			}
			return
		}
		ui.Box().Style(s.Height(1), s.NoShrink(true), s.Margin(4, 7), s.Background(widget.Line))
		row("选择新项目", "folder-plus", func() { pick("") })
		row("不需要项目", "folder-x", func() { pick("全局") })
	})
}
