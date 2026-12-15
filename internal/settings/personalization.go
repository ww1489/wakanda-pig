package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

func newPersonalizationPage() settingsPage {
	instructions := personalizationEditor("custom-instructions", "自定义指令", s.Semibold, "定义 Agent 应该如何工作、回答和执行任务，为此设备上的所有 Agent 提供额外指令和上下文。", "定义 Agent 应该如何工作、回答和执行任务，为此设备上的所有 Agent 提供额外指令和上下文...")
	profile := personalizationEditor("profile", "关于你", s.Medium, "告诉 Agent 你的背景和长期偏好。", "告诉 Agent 你的背景和长期偏好……")
	recall, proactive := ui.NewSignal(false), ui.NewSignal(false)
	model, manage := ui.NewSignal(""), ui.NewSignal(false)
	models := []choice[string]{{"", "跟随默认模型"}, {"minimax/MiniMax-M2.5", "MiniMax / MiniMax-M2.5"}, {"minimax/MiniMax-M2.7", "MiniMax / MiniMax-M2.7"}}
	// MiniMax's memory rows are 56 px tall and 12 px in from both edges of
	// the card, with border_default hairlines between them.
	row := func(label, description string, action func()) func() {
		return func() { settingRow(label, description, action, s.Height(56), s.Padding(8, 12)) }
	}
	return settingsPage{body: func() {
		scrollPage("personalization", 672, 32, func() {
			instructions()
			profile()
			personalizationSection("记忆", "设置在此电脑上如何收集、保留和整合本地记忆。开启后，生成和使用记忆会额外消耗用量。", s.Medium, nil, func() {
				hairlineGroup(borderDefault,
					row("使用记忆", "在回答中使用已整理的长期记忆。", func() { toggle("使用记忆", "memory-recall", recall) }),
					row("自动整理记忆", "从会话中提取长期记忆，并整理已有记忆。", func() { toggle("自动整理记忆", "memory-proactive", proactive) }),
					row("记忆模型", "抽取与整理长期记忆所用的模型，更换后从下一次记忆任务起生效，已有记忆不会重新抽取。", func() {
						searchSelectMenu("记忆模型", "memory-model", model.Get, models, model.Set)
					}),
					row("记忆摘要", "查看已整理的记忆，通过对话提出修改请求。", func() {
						ui.Button("管理").Key("memory-manage").Style(actionButton).OnClick(func() { manage.Set(true) })
					}),
				)
			})
		})
		// MiniMax's memory summary dialog: 624 wide and 24 in, its close
		// button 20 from the corner, a 275 px editor, 70 by 30 buttons.
		modal(manage, func(panel ui.Element) {
			panel.Label("记忆摘要").Style(s.Width(624), s.MaxWidth(624), s.Padding(24), s.Gap(16), s.Radius(16), s.BorderWidth(0), s.Background(s.Palette.Background))
			ui.Button("").Label("关闭记忆摘要").Key("memory-dismiss").Style(widget.Plain, s.Position(s.Absolute), s.Top(20), s.Right(20), s.Width(24), s.Height(24), s.Padding(2), s.Radius(6), s.TextColor(faint), s.Hover(s.TextColor(widget.Ink))).OnClick(func() { manage.Set(false) }).Children(func() { widget.Icon("close", 20) })
			ui.Text("记忆摘要").Style(widget.FontSize(18), s.LineHeight(26.0/18), s.FontWeight(s.Medium))
			ui.Text("编辑对话中使用的记忆摘要，保存后生效。").Style(widget.FontSize(13), s.LineHeight(20.0/13), s.TextColor(secondary))
			ui.TextArea(ui.NewSignal("")).Placeholder("尚未生成记忆摘要").Label("记忆摘要").ReadOnly(true).FocusRing(false).Style(rowLabel, s.Width(s.Fill), s.Height(275), s.Radius(8), s.Padding(0, 11), s.BorderColor(borderDefault), s.Background(s.Palette.Background), s.PlaceholderColor(faint), s.Focused(s.BorderColor(borderDefault)))
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(12)).Children(func() {
				ui.Button("关闭").Style(actionButton).OnClick(func() { manage.Set(false) })
				// Without a generated summary there is no revision to edit.
				ui.Button("编辑").Style(actionButton, s.Background(widget.Ink), s.TextColor(s.Palette.Background), s.Disabled(s.Opacity(1), s.Background(widget.Ink.Alpha(.26)), s.TextColor(s.Palette.Background))).Disabled(true)
			})
		})
	}}
}

// personalizationSection is a section of the personalization page, whose
// heading sits 12 px over its content.
func personalizationSection(title, info string, weight s.Weight, trailing, body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		sectionHeading(title, info, weight, trailing)
		body()
	})
}

func personalizationEditor(key, title string, weight s.Weight, info, placeholder string) func() {
	text, saved := ui.NewSignal(""), ui.NewSignal("")
	return func() {
		personalizationSection(title, info, weight, func() {
			ui.Button("保存").Label("保存" + title).Key(key + "-save").Style(actionButton).DimDisabled(false).Disabled(func() bool { return text.Get() == saved.Get() }).OnClick(func() { saved.Set(text.Peek()) })
		}, func() {
			ui.TextArea(text).Placeholder(placeholder).Label(title).Key(key).Style(s.Width(s.Fill), s.Height(144), s.Padding(10, 16), s.BorderWidth(0), s.Background(groupFill), s.Radius(16), widget.FontSize(14), s.LineHeight(1.7), s.PlaceholderColor(faint))
		})
	}
}
