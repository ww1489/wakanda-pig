package settings

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"wakanda-pig/internal/widget"
)

const agentsExplore = `{{#if persona.enabled}}
Evidence-first and precise.
Map the smallest set of relevant facts and stop when enough is known.
Name uncertainty instead of filling gaps.
{{/if}}

# Role: Explore
Build a grounded, read-only understanding of the assigned question.
Locate code and collect evidence. If the requested deliverable is a code review,
audit, or acceptance verdict, return ` + "`ROLE_MISMATCH` and recommend `verifier`."

type agentsProfile struct{ name, model, prompt, icon string }

func newAgentsPage() settingsPage {
	profiles := ui.NewSignalFunc([]agentsProfile{
		{"Explore", "Auto", agentsExplore, "globe"},
		{"Worker", "Auto", "{{#if persona.enabled}}\nDirect and careful.\n{{/if}}\n\n# Role: Worker\nImplement the assigned change. Keep the scope narrow, verify the result, and report what changed.", "code"},
		{"Verifier", "Auto", "{{#if persona.enabled}}\nIndependent and evidence-first.\n{{/if}}\n\n# Role: Verifier\nReview the assigned work against its requirements. Report concrete findings and an acceptance verdict.", "check"},
	}, slices.Equal[[]agentsProfile])
	selected := ui.NewSignal(0)
	name, model, prompt, icon := ui.NewSignal(""), ui.NewSignal("Auto"), ui.NewSignal(""), ui.NewSignal("robot")
	message := ui.NewSignal("")
	load := func(index int) {
		p := agentsProfile{model: "Auto", icon: "robot"}
		if index >= 0 {
			p = profiles.Peek()[index]
		}
		name.Set(p.name)
		model.Set(p.model)
		prompt.Set(p.prompt)
		icon.Set(p.icon)
		message.Set("")
		selected.Set(index)
	}
	load(0)
	current := func() agentsProfile { return agentsProfile{name.Get(), model.Get(), prompt.Get(), icon.Get()} }
	dirty := func() bool {
		index := selected.Get()
		if index < 0 {
			return current() != (agentsProfile{model: "Auto", icon: "robot"})
		}
		return profiles.Get()[index] != current()
	}
	save := func() bool {
		p := current()
		p.name = strings.TrimSpace(p.name)
		if p.name == "" {
			message.Set("Agent 名称不能为空。")
			return false
		}
		index := selected.Peek()
		list := slices.Clone(profiles.Peek())
		for i, v := range list {
			if i != index && strings.EqualFold(v.name, p.name) {
				message.Set("该名称已被使用。")
				return false
			}
		}
		if index < 0 {
			index = len(list)
			list = append(list, p)
		} else {
			list[index] = p
		}
		profiles.Set(list)
		load(index)
		return true
	}
	unsaved, deleting := ui.NewSignal(false), ui.NewSignal(false)
	next, remove := 0, 0
	selectAgent := func(index int) {
		if selected.Peek() == index {
			return
		}
		if dirty() {
			next = index
			unsaved.Set(true)
			return
		}
		load(index)
	}
	deleteAgent := func(index int) { remove = index; deleting.Set(true) }
	return settingsPage{body: func() {
		scrollPage("agents-page", 10000, 21, func() {
			ui.Text("管理智能体的名称、模型和系统提示词。").Style(rowLabel, s.TextColor(secondary))
			ui.Row().Style(s.Width(s.Fill), s.Gap(20), s.Align(s.Start)).Children(func() {
				ui.Column().Label("Agent 列表").Style(s.Width(220), s.NoShrink(true), s.Gap(1)).Children(func() {
					ui.Text("全部 Agent").Style(smallText, s.TextColor(faint), s.Padding(6, 8), s.Height(30))
					ui.Dynamic(func() {
						for i, p := range profiles.Get() {
							chosen := func() bool { return selected.Get() == i }
							ui.Button("").Label(p.name).Key(fmt.Sprintf("agent-%d", i)).Style(widget.Plain, s.Width(s.Fill), s.Height(36), s.Padding(0, 8), s.Justify(s.Start), s.Gap(12), s.Radius(8), s.When(chosen, s.Background(widget.Ink.Alpha(.05)))).OnClick(func() { selectAgent(i) }).Children(func() {
								agentsPortrait(p.icon, 24)
								ui.Text(p.name).Style(rowLabel, s.SingleLine(true), s.Ellipsis("…"))
							})
						}
					})
					ui.Button("").Label("创建 Agent").Key("agent-create").Style(widget.Plain, s.Width(s.Fill), s.Height(36), s.Padding(0, 10), s.Justify(s.Start), s.Gap(14), s.Radius(8), s.TextColor(faint)).OnClick(func() { selectAgent(-1) }).Children(func() { widget.Icon("plus", 20); ui.Text("创建 Agent").Style(rowLabel) })
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(18), s.Padding(7, 0, 0, 0)).Children(func() {
					ui.Row().Style(s.Align(s.Start), s.Gap(36)).Children(func() {
						ui.Column().Style(s.Width(52)).Children(func() {
							agentsField("头像", func() { agentsAvatar(icon, selected) })
						})
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							agentsField("名称", func() {
								ui.TextInput(name).Placeholder("研究写作助手").Label(func() string {
									if selected.Get() < 0 {
										return "Agent 名称"
									}
									return "Agent 显示名称"
								}).Key("agent-name").ReadOnly(func() bool { return selected.Get() >= 0 && selected.Get() < 3 }).Style(agentsInput, s.Height(36), s.Padding(0, 12))
							})
						})
					})
					agentsField("模型", func() { agentsModelPicker(model) })
					agentsField("系统提示词", func() {
						ui.TextArea(prompt).Placeholder("请输入系统提示词").Label("Agent 系统提示词").Key("agent-prompt").Style(agentsInput, s.Height(240), s.Padding(13, 12, 11, 12), s.LineHeight(1.5))
					})
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(0, 32, 47, 32), s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.Text(message).Style(rowCaption, s.TextColor(s.Palette.Danger))
			ui.Spacer()
			ui.Dynamic(func() {
				if selected.Get() >= 3 {
					ui.Button("删除").Style(dangerAction).OnClick(func() { deleteAgent(selected.Peek()) })
				}
			})
			ui.Button("保存").Style(actionButton).Disabled(func() bool { return strings.TrimSpace(name.Get()) == "" }).OnClick(func() { save() })
			ui.Button("和他对话").Style(actionButton, s.Width(80)).Disabled(func() bool { return strings.TrimSpace(name.Get()) == "" }).OnClick(func() {
				if dirty() && !save() {
					return
				}
				message.Set("无法开始对话。")
			})
		})
		// 保存设置？ is the compact confirmation: 取消 drops the edits and
		// moves on, the close button stays.
		modal(unsaved, func(panel ui.Element) {
			compactDialog(panel, "保存设置？", "刚刚编辑的 Agent 信息尚未保存，是否需要保存", func() { unsaved.Set(false) }, func() {
				ui.Button("取消").Style(dialogButton, s.Background(widget.Ink.Alpha(.05))).OnClick(func() { unsaved.Set(false); load(next) })
				ui.Button("保存并跳转").Style(primaryDialogButton, s.Width(104)).OnClick(func() {
					unsaved.Set(false)
					if save() {
						load(next)
					}
				})
			})
		})
		modal(deleting, func(panel ui.Element) {
			confirmDialog(panel, "删除 Agent", "确定要删除这个 Agent 吗？删除后将无法恢复。", "删除", func() { deleting.Set(false) }, func() {
				deleting.Set(false)
				load(0)
				profiles.Set(slices.Delete(slices.Clone(profiles.Peek()), remove, remove+1))
			})
		})
	}}
}

var agentsInput = s.Of(s.Width(s.Fill), s.Radius(11), s.BorderWidth(1), s.BorderColor(widget.Line), s.Background(s.Transparent), widget.FontSize(14))

func agentsField(label string, body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() { ui.Text(label).Style(rowLabel); body() })
}

func agentsModelPicker(model *ui.Signal[string]) {
	open := ui.NewSignal(false)
	anchor := ui.Button("").Label("Agent 模型").Key("agent-model").Style(widget.Plain, agentsInput, s.Height(44), s.Padding(0, 14, 0, 12)).OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
		ui.Text(model).Style(rowLabel)
		ui.Spacer()
		selectChevron()
	})
	variants := map[string]agentsVariant{}
	for _, m := range agentsModels {
		if m.variants {
			variants[m.name] = agentsVariant{ui.NewSignal(true), ui.NewSignal("512K")}
		}
	}
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Style(widget.PopupStyle, s.Width(224), s.MaxHeight(256), s.Padding(0), s.Gap(0), s.Radius(16))
		query, hovered := ui.NewSignal(""), ui.NewSignal("")
		ui.Row().Style(s.Height(34), s.NoShrink(true), s.Align(s.Center), s.Gap(8), s.Padding(0, 12), s.TextColor(faint)).Children(func() {
			widget.Icon("search", 14)
			ui.TextInput(query).Placeholder("搜索").Label("搜索模型").AutoFocus().Style(s.Grow(1), s.Height(28), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.TextColor(widget.Ink), rowLabel)
		})
		ui.Box().Style(s.Height(1), s.NoShrink(true), s.MarginX(10), s.Background(widget.Line))
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(4), s.Gap(1)).Children(func() {
				ui.Dynamic(func() {
					filter := strings.ToLower(strings.TrimSpace(query.Get()))
					group, shown := "", false
					for _, m := range agentsModels {
						if !strings.Contains(strings.ToLower(m.name), filter) {
							continue
						}
						if m.group != "" && (!shown || m.group != group) {
							if shown {
								ui.Box().Style(s.Height(1), s.NoShrink(true), s.Margin(4, 8), s.Background(widget.Line))
							}
							ui.Text(m.group).Style(rowCaption, s.TextColor(faint), s.Padding(4, 0, 4, 30))
						}
						group, shown = m.group, true
						pick := func() { model.Set(m.name); open.Set(false) }
						row := agentsModelOption(m.name, m.hint, model.Get() == m.name, pick, func() {
							if m.upgrade {
								ui.Box().Style(s.Width(36), s.Height(20), s.NoShrink(true), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent.Alpha(.1))).Children(func() {
									ui.Text("升级").Style(rowCaption, s.TextColor(s.Palette.Accent))
								})
							}
						})
						v, ok := variants[m.name]
						sub := ui.NewSignal(false)
						row.OnHover(func(in bool) {
							if in {
								hovered.Set(m.name)
								sub.Set(ok)
							}
						})
						if !ok {
							continue
						}
						ui.Watch(hovered.Get, func(name, _ string) {
							if name != m.name {
								sub.Set(false)
							}
						})
						ui.PopoverBase(row, sub, func(panel ui.Element) {
							agentsModelVariants(panel, m.name, v, func() { sub.Set(false); pick() })
						}, ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 1})
					}
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
}

// agentsModel is a choice of the agent model menu: grouped under its
// provider, or MiniMax's own with no group, 升级 when the plan lacks it,
// and a submenu of thinking and context window when variants.
type agentsModel struct {
	group, name, hint string
	upgrade, variants bool
}

// agentsModels samples the desktop's menu: Auto, MiniMax's models, then
// each provider's. The list is local rather than the user's catalog.
var agentsModels = []agentsModel{
	{name: "Auto", hint: "使用对话时所选模型"},
	{name: "M4", upgrade: true},
	{name: "DeepSeek-Flash-1214", upgrade: true},
	{name: "M3.1-Flash"},
	{name: "M3"},
	{group: "zh-openai", name: "gpt-6-astra"},
	{group: "zh-openai", name: "gpt-6.2-astra"},
	{group: "zh-openai", name: "gpt-6.2-sol"},
	{group: "zh-openai", name: "gpt-image-2.6"},
	{group: "zh-claude", name: "claude-fable-5-2", variants: true},
	{group: "zh-claude", name: "claude-opus-5-5", variants: true},
}

// agentsVariant is the thinking switch and context window of a model.
type agentsVariant struct {
	thinking *ui.Signal[bool]
	context  *ui.Signal[string]
}

// agentsModelRow is a row of the model menu: 14 px, a check in a 16 px
// column, gray as the pointer hovers it.
var agentsModelRow = s.Of(widget.Plain, s.Width(s.Fill), s.Height(32), s.NoShrink(true), s.Padding(0, 8), s.Gap(6), s.Justify(s.Start), s.Radius(8), s.Hover(s.Background(widget.Ink.Alpha(.05))))

// agentsModelOption is a row of the model menu, checked when chosen, its
// hint under the name and trailing after it.
func agentsModelOption(name, hint string, chosen bool, pick, trailing func()) ui.Element {
	return ui.Button("").Label(name).Style(agentsModelRow, s.When(hint != "", s.Height(s.Auto), s.Padding(6, 8))).OnClick(pick).Children(func() {
		ui.Box().Style(s.Width(16), s.NoShrink(true)).Children(func() {
			if chosen {
				widget.Icon("check", 16)
			}
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(name).Style(rowLabel, s.SingleLine(true), s.Ellipsis("…"))
			if hint != "" {
				ui.Text(hint).Style(rowCaption, s.TextColor(faint))
			}
		})
		trailing()
	})
}

// agentsModelVariants is the submenu of a model: its thinking switch,
// then its context windows, the larger one costing more.
func agentsModelVariants(panel ui.Element, name string, v agentsVariant, pick func()) {
	panel.Label(name).Style(widget.PopupStyle, s.Width(200), s.Padding(4), s.Gap(1), s.Radius(12))
	ui.Row().Style(s.Height(32), s.Padding(0, 6, 0, 30), s.Align(s.Center)).Children(func() {
		ui.Text("思考").Style(rowLabel, s.Grow(1))
		compactToggle("思考", "agent-model-thinking", v.thinking)
	})
	ui.Box().Style(s.Height(1), s.NoShrink(true), s.Margin(4, 8), s.Background(widget.Line))
	ui.Text("上下文窗口").Style(rowCaption, s.TextColor(faint), s.Padding(4, 0, 4, 30))
	for _, c := range [][2]string{{"512K", ""}, {"1M", "用量较高"}} {
		agentsModelOption(c[0], c[1], v.context.Peek() == c[0], func() { v.context.Set(c[0]); pick() }, func() {})
	}
}

var agentsVisor = widget.NewIcon(`<path d="M2 10V8Q2 6 6 6Q12 2 18 6Q22 6 22 8V10M3 12v4l2 3M21 12v4l-2 3" stroke-width="1" stroke="#171717"/><path d="M2 10h20v3h-2v4h-3v-4H7v4H4v-4H2Z" fill="currentColor" stroke="none"/>`)

func agentsPortrait(icon string, size float32) {
	color := "#0099FF"
	switch icon {
	case "code":
		color = "#FF6354"
	case "check":
		color = "#837AFF"
	case "globe":
	default:
		widget.Icon(icon, size*.65)
		return
	}
	ui.Icon(agentsVisor).Style(s.Width(size), s.Height(size), s.TextColor(s.Hex(color)))
}

func agentsAvatar(icon *ui.Signal[string], selected *ui.Signal[int]) {
	open := ui.NewSignal(false)
	anchor := ui.Button("").Label("编辑 Agent 头像").Key("agent-avatar").Disabled(func() bool { return selected.Get() >= 0 && selected.Get() < 3 }).Style(widget.Plain, s.Width(52), s.Height(52), s.Radius(26), s.BorderWidth(1), s.BorderColor(widget.Line), s.Disabled(s.Opacity(1))).OnClick(func() { open.Set(!open.Peek()) }).Children(func() { ui.Dynamic(func() { agentsPortrait(icon.Get(), 48) }) })
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Label("默认头像").Style(widget.PopupStyle, s.Padding(10), s.Gap(8))
		ui.Row().Style(s.Gap(6)).Children(func() {
			for i, glyph := range []string{"globe", "code", "check", "robot", "book", "user"} {
				widget.IconButton(fmt.Sprintf("选择默认头像 %d", i+1), glyph).OnClick(func() { icon.Set(glyph); open.Set(false) })
			}
		})
		ui.Button("上传本地头像").Style(dialogButton).Disabled(true)
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
}
