package workbench

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

type workspaceEntry struct {
	label, icon, shortcut string
	key                   ui.Key // Ctrl plus key activates it while the panel is open
	more                  bool   // it starts the "更多" group
}

var workspaceEntries = []workspaceEntry{
	{label: "浏览器", icon: "globe", shortcut: "Ctrl+T", key: ui.KeyT},
	{label: "文件", icon: "file", shortcut: "Ctrl+P", key: ui.KeyP},
	{label: "轻应用", icon: "apps"},
	{label: "终端", icon: "terminal", shortcut: "Ctrl+J", key: ui.KeyJ, more: true},
}

func (wb *Workbench) workspacePanel() {
	ui.Column().Label("工作区面板").Role(ui.RoleComplementary).Style(
		s.Width(s.Percent(55)), s.MinWidth(300), s.NoShrink(true), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.Padding(24), s.Background(s.Palette.Background), s.BorderWidth(0, 0, 0, 1), s.BorderColor(widget.Line),
		s.Shadow(s.BoxShadow{X: -3, Blur: 16, Color: s.RGBA(0, 0, 0, 0.025)}),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(260), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Gap(5), s.Padding(0, 7), s.Margin(0, 0, 4, 0), s.TextColor(widget.Muted), widget.FontSize(12)).Children(func() {
				ui.Text("从这里开始")
				ui.Icon(widget.Glyph("info")).Style(s.Width(12), s.Height(12)).Tooltip("选择一个入口开始工作")
			})
			for _, entry := range workspaceEntries {
				if entry.more {
					ui.Text("更多").Style(widget.FontSize(12), s.TextColor(widget.Muted), s.Margin(12, 7, 4, 7))
				}
				ui.Button("").Label(entry.label).Key("workspace-"+entry.label).Style(widget.Plain,
					s.Width(s.Fill), s.Height(48), s.Padding(0, 16), s.Gap(8), s.Justify(s.Start),
					s.BorderWidth(1), s.BorderColor(widget.Line), s.Radius(12), widget.FontSize(13),
				).OnClick(func() { wb.demo(entry.label) }).Children(func() {
					widget.Icon(entry.icon, 16)
					ui.Text(entry.label)
					ui.Spacer()
					if entry.shortcut != "" {
						ui.Text(entry.shortcut).Style(widget.FontSize(11), s.TextColor(widget.Muted))
					}
				})
				if entry.key != 0 {
					ui.Shortcut(ui.Cmd, entry.key, func() { wb.demo(entry.label) })
				}
			}
		})
	})
}
