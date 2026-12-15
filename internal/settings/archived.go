package settings

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

type archivedTask struct{ title, date string }

// archivedDeletion is the pending delete confirmation, empty when none.
type archivedDeletion struct{ title, message string }

func newArchivedPage() settingsPage {
	// MiniMax lists tasks without a project under 无项目, a group that the
	// project filter and the delete-project menu leave out.
	task := archivedTask{"询问身份与可用工具", "2026年12月10日 15:51"}
	archived := ui.NewSignal(true)
	query := ui.NewSignal("")
	confirm := ui.NewSignal(archivedDeletion{})
	remove := func() { archived.Set(false); confirm.Set(archivedDeletion{}) }
	return settingsPage{actions: func() {
		ui.Show(archived, func() {
			ui.Button("").Label("删除全部").Style(dangerAction).OnClick(func() {
				confirm.Set(archivedDeletion{"删除全部已归档任务", "确认删除全部已归档任务？删除后不可恢复。"})
			}).Children(func() { widget.Icon("trash", 18); ui.Text("删除全部") })
		})
	}, body: func() {
		scrollPage("archived", 704, 24, func() {
			ui.Row().Style(s.Height(40), s.Gap(24), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Height(40), s.Padding(0, 12), s.Gap(8), s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Radius(10), s.BorderWidth(1), s.BorderColor(widget.Line), s.TextColor(faint)).Children(func() {
					widget.Icon("search", 16)
					ui.TextInput(query).Placeholder("搜索已归档任务").Label("搜索已归档任务").Key("archived-search").Style(s.Grow(1), s.MinWidth(0), s.Height(30), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), rowLabel, s.PlaceholderColor(faint), s.TextColor(widget.Ink))
				})
				archivedFilter()
			})
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(query.Get()))
				if !archived.Get() || q != "" && !strings.Contains("无项目", q) && !strings.Contains(strings.ToLower(task.title), q) {
					text := "暂无已归档任务"
					if archived.Get() {
						text = "暂无内容"
					}
					ui.Row().Style(s.Height(120), s.Justify(s.Center), s.Align(s.Center)).Children(func() { ui.Text(text).Style(rowCaption) })
					return
				}
				ui.Column().Style(s.Gap(10)).Children(func() {
					ui.Row().Style(s.Height(20), s.Padding(0, 16), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.TextColor(secondary)).Children(func() { widget.Icon("folder", 18) })
						ui.Text("无项目").Style(rowLabel, s.FontWeight(s.Medium))
					})
					ui.Column().Style(groupStyle).Children(func() {
						ui.Row().Style(s.Height(56), s.Padding(0, 12), s.Gap(12), s.Radius(12), s.Align(s.Center)).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								ui.Text(task.title).Style(rowLabel, s.SingleLine(true))
								ui.Text(task.date).Style(rowCaption, s.SingleLine(true))
							})
							ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
								ui.Button("").Label("删除").Key("archived-delete").Style(widget.IconButtonStyle, s.Padding(6), s.Radius(8), s.TextColor(secondary), s.Hover(s.Background(s.Palette.SurfaceHover))).OnClick(func() {
									confirm.Set(archivedDeletion{"删除已归档任务", "确认删除已归档任务「" + task.title + "」？删除后不可恢复。"})
								}).Children(func() { widget.Icon("trash", 18) })
								ui.Button("取消归档").Style(actionButton, s.Width(76), s.Padding(0, 10)).OnClick(remove)
							})
						})
					})
				})
			})
		})
		modalFor(confirm, func(d archivedDeletion, panel ui.Element) {
			confirmDialog(panel, d.title, d.message, "删除", func() { confirm.Set(archivedDeletion{}) }, remove)
		})
	}}
}

// archivedFilter is the project filter of the archived list. Only tasks
// without a project are archived, so 所有项目 is its only choice.
func archivedFilter() {
	menu := ui.MenuBase(ui.NewSignal(false))
	menu.Trigger.Label("筛选项目").Key("archived-filter").Style(widget.Plain, s.Height(30), s.Width(96), s.Padding(0, 12), s.Gap(4), s.Radius(8), s.NoShrink(true),
		smallText, s.Background(widget.Ink.Alpha(.05)), s.Hover(s.Background(widget.Ink.Alpha(.09)), s.TextColor(faint))).Children(func() {
		ui.Text("所有项目").Style(s.SingleLine(true))
		ui.Box().Style(s.TextColor(faint)).Children(func() { widget.Icon("chevron-down", 16) })
	})
	menu.Popup(func(panel ui.Element) {
		panel.Label("筛选项目选项").Key("archived-filter-options").Style(choicePanel, s.Width(128))
		menu.Item().Label("所有项目").Role(ui.RoleMenuItemRadio).Checked(true).Style(choiceRow, s.Padding(0, 8), widget.FontSize(13), s.Checked(s.Background(s.Transparent))).FocusRing(false).Children(func() {
			ui.Text("所有项目").Style(s.Grow(1))
			widget.Icon("check", 16)
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6})
}
