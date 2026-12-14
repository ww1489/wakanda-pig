package workbench

import (
	"path/filepath"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

type folderPicker func(parent *mygo.Window, complete func(string, error))

func pickNativeFolder(parent *mygo.Window, complete func(string, error)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: parent, Title: "选择文件夹", Directory: true,
		})
		var path string
		if len(paths) > 0 {
			path = paths[0]
		}
		complete(path, err)
	}()
}

func (wb *Workbench) selectFolder() {
	c := ui.Current()
	wb.folderPending.Set(true)
	wb.folderDialog(wb.window(), func(path string, err error) {
		c.Post(func() {
			wb.folderPending.Set(false)
			if err != nil {
				wb.notice.Set("无法选择文件夹：" + err.Error())
				return
			}
			if path != "" {
				wb.activeProject.Set(path)
				wb.activeTask.Set("")
			}
		})
	})
}

func (wb *Workbench) projectToolbar() {
	ui.Row().Label("项目工具栏").Key("project-toolbar").Style(s.Width(s.Fill), s.Height(38), s.NoShrink(true), s.Padding(0, 6), s.Gap(4)).Children(func() {
		ui.Show(func() bool { return wb.activeProject.Get() != "" }, func() {
			ui.Row().Label("当前项目").Key("project-chip").Group().Style(s.Height(32), s.MaxWidth(240), s.MinWidth(0), s.Padding(0, 8), s.Gap(6), s.Radius(10), s.Hover(s.Background(s.Palette.SurfaceHover)), s.FocusWithin(s.Background(s.Palette.SurfaceHover))).Children(func() {
				ui.Box().Style(s.Width(18), s.Height(18), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(widget.Glyph("folder")).Style(s.Width(15), s.Height(15), s.GroupHover(s.Opacity(0)), s.GroupFocusWithin(s.Opacity(0)))
					ui.Button("").Label("清除项目").Key("clear-project").Tooltip("清除项目").Style(widget.Plain, s.Position(s.Absolute), s.Top(1), s.Right(1), s.Bottom(1), s.Left(1), s.Padding(4), s.Radius(8), s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)), s.TextColor(widget.Muted), s.Justify(s.Center), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1))).OnClick(func() {
						wb.activeProject.Set("")
						wb.activeTask.Set("")
					}).Children(func() { widget.Icon("close", 8) })
				})
				ui.Button("").Label("选择项目").Key("project-list").Tooltip(wb.activeProject).Style(widget.Plain, s.Height(32), s.MinWidth(0), widget.FontSize(13), s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent))).Children(func() {
					ui.Text(func() string { return filepath.Base(wb.activeProject.Get()) }).Style(s.SingleLine(true), s.MinWidth(0))
				}).PopoverMenuButton(func(m *ui.Menu) {
					for _, p := range wb.projects {
						m.Item(p.name).Checked(wb.activeProject.Get() == p.name).OnClick(func() {
							wb.activeProject.Set(p.name)
							wb.activeTask.Set("")
						})
					}
					m.Separator()
					m.Item("选择文件夹").OnClick(wb.selectFolder)
				}, widget.MenuOptions)
			})
		}, func() {
			ui.Button("").Label("选择文件夹").Key("choose-folder").Disabled(wb.folderPending).Style(widget.CompactButtonStyle, s.Gap(7), s.Radius(10), widget.FontSize(13), s.Background(s.Palette.Surface)).OnClick(wb.selectFolder).Children(func() {
				widget.Icon("folder", 15)
				ui.Text("选择文件夹")
			})
		})
		ui.Button("").Label("切换执行位置").Key("execution-location").Style(widget.CompactButtonStyle, s.NoShrink(true), widget.FontSize(13), s.Gap(6)).OnClick(func() {
			if wb.location.Peek() == local {
				wb.location.Set(cloud)
			} else {
				wb.location.Set(local)
			}
		}).Children(func() {
			ui.Dynamic(func() { widget.Icon(wb.location.Get().icon(), 16) })
			ui.Text(func() string { return string(wb.location.Get()) })
		})
		ui.Spacer()
		ui.Button("使用 Bunny 管理任务").Style(widget.CompactButtonStyle, s.Height(28), s.NoShrink(true), widget.FontSize(11), s.TextColor(widget.Muted)).OnClick(func() { wb.navigation.Set("Bunny"); wb.demo("Bunny 任务管理") })
	})
}
