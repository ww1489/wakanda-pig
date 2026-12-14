package workbench

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

func (wb *Workbench) openConversation(p project, task conversation) {
	wb.activeProject.Set(p.name)
	wb.activeTask.Set(task.id)
	wb.draft.Set(task.title)
}

func (p project) togglePin(id string) {
	tasks := slices.Clone(p.tasks.Peek())
	for i := range tasks {
		if tasks[i].id == id {
			tasks[i].pinned = !tasks[i].pinned
			p.tasks.Set(tasks)
			return
		}
	}
}

func (p project) removeConversation(id string) {
	p.tasks.Set(slices.DeleteFunc(slices.Clone(p.tasks.Peek()), func(task conversation) bool { return task.id == id }))
}

func (wb *Workbench) conversationList(p project) {
	ui.Column().Style(s.Margin(0, 0, 5, 0)).Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(13), s.Top(0), s.Bottom(0), s.Width(1), s.Background(widget.Line))
		ui.Dynamic(func() {
			tasks := p.tasks.Get()
			for _, pinned := range []bool{true, false} {
				for _, task := range tasks {
					if task.pinned == pinned {
						wb.conversationRow(p, task)
					}
				}
			}
		})
	})
}

func (wb *Workbench) conversationRow(p project, task conversation) {
	preview := ui.NewSignal(false)
	deleting := ui.NewSignal(false)
	row := ui.Row().Label("会话行 "+task.title).Key("conversation-row-"+task.id).Group().Style(s.Width(s.Fill), s.Height(32), s.NoShrink(true), s.Padding(0, 4, 0, 30), s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover)), s.FocusWithin(s.Background(s.Palette.SurfaceHover)), s.When(func() bool { return wb.activeTask.Get() == task.id }, s.Background(s.Palette.SurfaceHover)))
	row.Children(func() {
		ui.Button("").Label(task.title).Key("task-"+task.id).Style(widget.Plain, s.Height(32), s.Grow(1), s.MinWidth(0), s.Justify(s.Start), s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent))).OnClick(func() {
			preview.Set(false)
			wb.openConversation(p, task)
		}).Children(func() {
			ui.Text(task.title).Style(s.SingleLine(true), widget.FontSize(13), s.MinWidth(0), s.Grow(1))
		})
		ui.Row().Style(s.Width(0), s.MinWidth(0), s.NoShrink(true), s.Opacity(0), s.Overflow(s.Clip), s.GroupHover(s.Width(52), s.Opacity(1)), s.GroupFocusWithin(s.Width(52), s.Opacity(1)), s.When(task.pinned, s.Width(52), s.Opacity(1))).Children(func() {
			label := "固定会话 "
			if task.pinned {
				label = "取消固定会话 "
			}
			ui.Button("").Label(label+task.title).Key("pin-"+task.id).Tooltip(label).Role(ui.RoleToggleButton).Checked(task.pinned).Style(widget.IconButtonStyle, s.Width(26), s.Height(26), s.Padding(6), s.TextColor(widget.Muted), s.When(task.pinned, s.TextColor(widget.Ink))).OnClick(func() {
				preview.Set(false)
				p.togglePin(task.id)
			}).Children(func() { widget.Icon("pin", 14) })
			ui.Button("").Label("删除会话 "+task.title).Key("delete-"+task.id).Tooltip("删除会话").Style(widget.IconButtonStyle, s.Width(26), s.Height(26), s.Padding(6), s.TextColor(widget.Muted)).OnClick(func() {
				preview.Set(false)
				deleting.Set(true)
			}).Children(func() { widget.Icon("trash", 14) })
		})
	})
	ui.PreviewCardBase(row, func(panel ui.Element) {
		panel.Label("会话预览").Key("conversation-preview").Style(s.Width(260), s.Padding(10), s.Gap(10), s.Radius(12), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(widget.Line), s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.RGBA(0, 0, 0, 0.10)}))
		ui.Row().Style(s.Gap(12)).Children(func() {
			ui.Text(task.title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), widget.FontSize(13), s.FontWeight(s.Medium))
			ui.Text(task.updated).Style(s.NoShrink(true), widget.FontSize(11), s.TextColor(widget.Muted))
		})
		ui.Row().Style(s.Gap(6), s.TextColor(widget.Muted)).Children(func() {
			widget.Icon("folder", 13)
			ui.Text(p.name).Style(widget.FontSize(12))
		})
	}, ui.PreviewCardOptions{Open: preview, Placement: ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 6}, Delay: 400 * time.Millisecond, CloseDelay: 150 * time.Millisecond})
	ui.AlertDialog(deleting, "删除这条演示会话？", "仅从本次运行的演示列表中移除，不会删除本地文件。",
		ui.AlertButton{Label: "取消"},
		ui.AlertButton{Label: "删除", Destructive: true, OnClick: func() {
			if wb.activeTask.Peek() == task.id {
				wb.activeTask.Set("")
			}
			p.removeConversation(task.id)
		}},
	)
}
