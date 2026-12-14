package workbench

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/appearance"
	"wakanda-pig/internal/widget"
)

// composerMaxWidth limits the composer for a window width and the
// conversation width setting. The standard width is 710 px. Larger settings
// grow it toward the window less the sidebar, and 100% removes the limit.
func composerMaxWidth(windowWidth float32, width appearance.ContentWidth) s.Length {
	if width >= 100 {
		return s.Px(10000)
	}
	widest := max(710, windowWidth-320)
	return s.Px(710 + (widest-710)*float32(width)/100)
}

func (wb *Workbench) composer() {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(func() s.Length {
		return composerMaxWidth(ui.Current().Size().Get().Width, wb.settings.Appearance.ContentWidth())
	}), s.MinWidth(0), s.Background(s.Palette.Surface), s.Radius(22)).Children(func() {
		ui.Column().Label("任务编辑框").Style(s.Height(110), s.NoShrink(true), s.ZIndex(1), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(widget.Line), s.Radius(22), s.Padding(9), s.Shadow(s.BoxShadow{Y: 2, Blur: 22, Color: s.RGBA(0, 0, 0, 0.08)})).Children(func() {
			ui.TextArea(wb.draft).Placeholder("输入 / 使用搜索模式或 Skill").OnSubmit(wb.send).Label("任务输入").Key("draft").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(6, 3), s.BorderWidth(0), s.Background(s.Transparent), widget.FontSize(14), s.Shadow(s.BoxShadow{}), s.Focused(s.BorderWidth(0), s.Shadow(s.BoxShadow{})))
			ui.Row().Style(s.Height(30), s.NoShrink(true), s.Gap(4)).Children(func() {
				wb.attachmentMenu()
				widget.IconButton("截取屏幕", "crop").OnClick(func() { wb.demo("截取屏幕") })
				wb.permissionMenu()
				ui.Spacer()
				wb.modelMenu()
				widget.IconButton("语音输入", "mic").OnClick(func() { wb.demo("语音输入") })
				widget.IconButton("发送", "send").Key("send").Style(s.Radius(20), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)), s.Disabled(s.Background(s.Palette.SurfacePressed), s.TextColor(widget.Muted))).Disabled(func() bool { return strings.TrimSpace(wb.draft.Get()) == "" }).OnClick(wb.send)
			})
		})
		wb.projectToolbar()
	})
}

// attachmentItem is an entry of the add-content menu. A submenu entry holds
// only its management page.
type attachmentItem struct {
	label, icon string
	submenu     bool
	separated   bool // a divider comes before it
}

var attachmentItems = []attachmentItem{
	{label: "添加文件或图片", icon: "paperclip"},
	{label: "从资料空间添加文件", icon: "files"},
	{label: "技能", icon: "skill", submenu: true},
	{label: "插件", icon: "plugins", submenu: true},
	{label: "目标", icon: "target", separated: true},
	{label: "计划", icon: "plan"},
}

func (wb *Workbench) attachmentMenu() {
	m := ui.MenuBase(ui.NewSignal(false))
	m.Trigger.Label("添加内容").Key("add-content").Tooltip("添加内容").Style(widget.IconButtonStyle).Children(func() { widget.Icon("plus", 16) })
	m.Popup(func(panel ui.Element) {
		panel.Label("添加内容菜单").Style(widget.PopupStyle, s.Width(220))
		for _, item := range attachmentItems {
			if item.separated {
				widget.MenuDivider()
			}
			if !item.submenu {
				m.Item().Label(item.label).Style(widget.PopupRow).FocusRing(false).OnClick(func() { wb.demo(item.label) }).Children(func() {
					widget.Icon(item.icon, 16)
					ui.Text(item.label)
				})
				continue
			}
			sub := m.Submenu()
			sub.Trigger.Label(item.label).Style(widget.PopupRow).FocusRing(false).Children(func() {
				widget.Icon(item.icon, 16)
				ui.Text(item.label)
				ui.Spacer()
				widget.Icon("right", 10)
			})
			sub.Popup(func(panel ui.Element) {
				panel.Style(widget.PopupStyle, s.Width(200))
				manage := "管理" + item.label
				sub.Item().Label(manage).Style(widget.PopupRow).FocusRing(false).OnClick(func() { wb.demo(manage) }).Children(func() { ui.Text(manage) })
			})
		}
	})
}

// permissionMenu shows only its icon while the workspace panel narrows the
// composer.
func (wb *Workbench) permissionMenu() {
	m := ui.MenuBase(ui.NewSignal(false))
	m.Trigger.Label("授权模式").Key("permission").Style(widget.CompactButtonStyle, s.Height(30), s.Gap(5), widget.FontSize(12), s.TextColor(widget.Muted), s.When(wb.panelOpen, s.Width(30), s.Padding(7))).Children(func() {
		widget.Icon("shield", 16)
		ui.Show(func() bool { return !wb.panelOpen.Get() }, func() { ui.Text(func() string { return string(wb.permission.Get()) }) })
	})
	m.Popup(func(panel ui.Element) {
		panel.Label("授权菜单").Style(widget.PopupStyle, s.Width(160))
		for _, p := range []permission{ask, smart, always} {
			m.RadioItem(wb.permission, p).Label(string(p)).Style(widget.PopupRow).FocusRing(false).Children(func() { widget.ChoiceContent(wb.permission, p, string(p)) })
		}
	})
}
