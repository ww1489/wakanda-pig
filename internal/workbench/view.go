package workbench

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/assets"
	"wakanda-pig/internal/widget"
)

// sidebarBreakpoint is the narrowest window that shows the sidebar beside
// the open workspace panel. A narrower window hides the sidebar while the
// panel is open.
const sidebarBreakpoint = 1200

// View is the window's root view. It shows settings in place of the home
// view while they are open.
func (wb *Workbench) View() {
	wb.settings.Appearance.BindTheme(ui.Current())
	ui.Watch(wb.settings.ModelSettings, wb.syncModelChoices)
	ui.Shortcut(ui.Cmd, ui.KeyComma, wb.settings.Open)
	ui.Show(wb.settings.Shown, wb.settings.View, wb.homeView)
	ui.DialogFor(wb.notice, func(message string, panel ui.Element) {
		panel.Label("演示提示").Style(s.Width(420), s.Gap(18), s.Padding(24), s.Radius(16))
		ui.Text("演示提示").Style(widget.FontSize(18), s.FontWeight(s.Semibold))
		ui.Text(message).Style(widget.FontSize(14), s.LineHeight(1.6))
		ui.Button("知道了").Key("dismiss-notice").OnClick(func() { wb.notice.Set("") })
	})
	wb.searchDialog()
}

func (wb *Workbench) homeView() {
	c := ui.Current()
	appearance := wb.settings.Appearance
	sidebarVisible := ui.NewMemo(func() bool {
		return wb.sidebarOpen.Get() && (!wb.panelOpen.Get() || c.Size().Get().Width >= sidebarBreakpoint)
	})
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.Palette.Background), s.TextColor(widget.Ink), widget.FontSize(14), appearance.TextWeight()).Children(func() {
		ui.Show(sidebarVisible, wb.sidebar)
		ui.Show(func() bool { return wb.panelOpen.Get() && !sidebarVisible.Get() }, func() {
			ui.Box().Style(s.Width(16), s.NoShrink(true), s.Background(s.Palette.Surface), s.BorderWidth(0, 1, 0, 0), s.BorderColor(widget.Line))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Show(func() bool { return appearance.Wallpaper() != nil }, func() {
				ui.Image(func() ui.ImageSource { return appearance.Wallpaper() }).Fit(ui.Cover).Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0)).AccessHidden(true)
			})
			wb.titlebar(sidebarVisible)
			ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Padding(0, 40), s.When(wb.panelOpen, s.Padding(0, 16))).Children(func() {
					ui.Box().Style(s.Height(func() s.Length {
						space := max(55, min(184, (c.Size().Get().Height-40)*0.214))
						if wb.panelOpen.Get() {
							space -= 18
						}
						return s.Px(space)
					}), s.NoShrink(true))
					ui.Image(assets.Logo).Label(assets.AppName).Style(s.Width(64), s.Height(64), s.NoShrink(true))
					ui.Text("下午好呀，卡住的代码发来看看").Style(s.FontSize(func() float32 {
						size := float32(28)
						if wb.panelOpen.Get() {
							size = 24
						}
						return c.Theme().Rem(size / 14)
					}), s.FontWeight(s.Semibold), s.Margin(14, 0, 36, 0), s.TextAlign(s.Center))
					wb.composer()
				})
				ui.Show(wb.panelOpen, wb.workspacePanel)
			})
		})
	})
}

func (wb *Workbench) titlebar(sidebarVisible *ui.Memo[bool]) {
	ui.Row().DragWindow().Style(s.Height(40), s.NoShrink(true)).Children(func() {
		ui.Show(func() bool { return !sidebarVisible.Get() }, func() {
			widget.IconButton("展开侧边栏", "sidebar").Key("sidebar-open").Style(s.Margin(0, 8)).OnClick(func() {
				wb.sidebarOpen.Set(true)
				if ui.Current().Size().Get().Width < sidebarBreakpoint {
					wb.panelOpen.Set(false)
				}
			})
		})
		ui.Spacer()
		widget.WindowControls(wb.window)
	})
	widget.IconButton("切换右侧面板", "panel").Key("panel-toggle").Style(s.Position(s.Absolute), s.Right(10), s.Top(48), s.ZIndex(1), s.TextColor(widget.Muted)).OnClick(func() { wb.panelOpen.Set(!wb.panelOpen.Peek()) })
}

func (wb *Workbench) searchDialog() {
	ui.Dialog(wb.searchOpen, func(panel ui.Element) {
		panel.Label("搜索任务面板").Style(s.Width(520), s.Gap(12), s.Padding(20))
		ui.Text("搜索任务").Style(widget.FontSize(18), s.FontWeight(s.Semibold))
		ui.TextInput(wb.query).Placeholder("搜索项目和任务").Label("搜索关键词").Focus()
		ui.Dynamic(func() {
			query := strings.ToLower(strings.TrimSpace(wb.query.Get()))
			found := false
			for _, p := range wb.projects {
				for _, task := range p.tasks.Get() {
					if query != "" && !strings.Contains(strings.ToLower(p.name+" "+task.title), query) {
						continue
					}
					found = true
					ui.Button(task.title).Style(widget.Plain, s.Justify(s.Start), s.Padding(8), widget.FontSize(13)).OnClick(func() { wb.openConversation(p, task); wb.searchOpen.Set(false) })
				}
			}
			if !found {
				ui.Text("没有找到相关任务").Style(s.TextColor(widget.Muted))
			}
		})
		ui.Button("关闭搜索").OnClick(func() { wb.searchOpen.Set(false) })
	})
}
