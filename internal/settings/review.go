package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

var reviewGrip = widget.NewIcon(`<path stroke="currentColor" stroke-width="2" d="M4 20 20 4M12 20 20 12"/>`)

func newReviewPage() settingsPage {
	mode, card := ui.NewSignal("inline"), ui.NewSignal("concise")
	rules, saved := ui.NewSignal(""), ui.NewSignal("")
	height := ui.NewSignal(float32(160))
	return settingsPage{body: func() {
		scrollPage("review", 672, 16, func() {
			ui.Column().Style(s.Padding(0, 16), s.Gap(4)).Children(func() {
				ui.Text("代码审查").Style(rowLabel, s.FontWeight(s.Medium))
				ui.Text("自定义内置代码审查指令的执行方式与审查准则").Style(rowCaption)
			})
			group(func() {
				settingRow("审查方式", "", func() {
					selectMenu("审查方式", "review-mode", mode.Get, []choice[string]{{"inline", "当前会话"}, {"subagent", "子会话"}}, mode.Set, s.Width(func() s.Length {
						if mode.Get() == "subagent" {
							return s.Px(79)
						}
						return s.Px(92)
					}))
				})
			}, func() {
				ui.Row().Style(s.Padding(8, 8, 8, 12), s.Align(s.Center), s.Gap(24)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
						ui.Text("对话流审查卡片").Style(smallText, s.FontWeight(s.Semibold), s.LineHeight(21.0/13))
						ui.Text("调整对话流审查卡片是否显示被修改的文件").Style(rowCaption)
					})
					selectMenu("对话流审查卡片", "review-card", card.Get, []choice[string]{{"concise", "简约"}, {"standard", "标准"}}, card.Set, s.Width(70))
				})
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(8)).Children(func() {
					ui.Text("自定义审查准则").Style(rowLabel, s.LineHeight(19.0/14))
					ui.Box().Style(s.Width(s.Fill), s.Height(func() s.Length { return s.Px(height.Get()) })).Children(func() {
						ui.TextArea(rules).Placeholder("输入需要长期应用的代码审查规则").Label("自定义审查准则").Key("review-rules").Style(
							s.Width(s.Fill), s.Height(s.Fill), s.Padding(6, 12), s.Radius(12), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(widget.Line), widget.FontSize(14), s.LineHeight(24.0/14), s.PlaceholderColor(faint))
						var start float32
						dragging := false
						ui.Icon(reviewGrip).Label("调整审查准则高度").Style(s.Position(s.Absolute), s.Right(1), s.Bottom(1), s.Width(12), s.Height(12), s.Cursor(s.CursorResizeNS), s.TextColor(faint)).OnPointer(func(e ui.PointerEvent) {
							switch e.Kind {
							case ui.PointerPress:
								start, dragging = height.Peek()-e.Window.Y, e.Button == 0
							case ui.PointerMove:
								if dragging {
									height.Set(min(320, max(160, start+e.Window.Y)))
								}
							case ui.PointerRelease, ui.PointerCancel:
								dragging = false
							}
						})
					})
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
						ui.Button("保存").Style(actionButton, s.Disabled(s.Opacity(1))).Disabled(func() bool { return rules.Get() == saved.Get() }).OnClick(func() { saved.Set(rules.Peek()) })
					})
				})
			})
		})
	}}
}
