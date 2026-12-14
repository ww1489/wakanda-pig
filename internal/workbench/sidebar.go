package workbench

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/assets"
	"wakanda-pig/internal/widget"
)

// navItem is an entry of the sidebar navigation.
type navItem struct {
	label, icon string
	image       *ui.Bitmap // shown instead of the icon
	badge       string     // a tag after the label
}

var navItems = []navItem{
	{label: "Bunny", image: assets.BunnyAvatar, badge: "Beta"},
	{label: "轻应用", icon: "apps"},
	{label: "插件·技能", icon: "plugins"},
	{label: "定时", icon: "clock"},
	{label: "资料空间", icon: "space"},
	{label: "网站", icon: "grid"},
	{label: "远程", icon: "remote"},
}

// accountItem is an entry of the account menu.
type accountItem struct {
	label, icon string
	separated   bool // a divider comes before it
	more        bool // it leads to more choices
	accent      bool
	shortcut    string
	open        func(*Workbench) // nil shows the demonstration notice
}

var accountItems = []accountItem{
	{label: "设置", icon: "settings", shortcut: "Ctrl+,", open: func(wb *Workbench) { wb.settings.Open() }},
	{label: "去订阅", icon: "upgrade", accent: true},
	{label: "用量", icon: "chart", more: true},
	{label: "每日签到", icon: "gift", more: true},
	{label: "反馈与帮助", icon: "headphones", separated: true, more: true},
	{label: "退出登录", icon: "logout", separated: true},
}

func (l location) icon() string {
	if l == cloud {
		return "cloud"
	}
	return "laptop"
}

func (wb *Workbench) sidebar() {
	ui.Column().Style(s.Width(240), s.NoShrink(true), s.Background(s.Palette.Surface), s.BorderWidth(0, 1, 0, 0), s.BorderColor(widget.Line)).Children(func() {
		ui.Row().DragWindow().Style(s.Height(38), s.Padding(0, 12), s.Gap(4), s.NoShrink(true)).Children(func() {
			ui.Image(assets.Logo).Label(assets.AppName+" 侧栏标志").Style(s.Width(22), s.Height(22), s.Margin(0, 8, 0, 0))
			widget.IconButton("收起侧边栏", "sidebar").Key("sidebar-close").Style(s.TextColor(widget.Muted)).OnClick(func() { wb.sidebarOpen.Set(false) })
			widget.IconButton("搜索任务", "search").Key("search-open").Style(s.TextColor(widget.Muted)).OnClick(func() { wb.searchOpen.Set(true) })
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Padding(0, 10)).Children(func() {
			ui.Row().Style(s.Height(33), s.NoShrink(true)).Children(func() {
				wb.navEntry(navItem{label: "新建任务", icon: "new"}, wb.newTask)
				widget.IconButton("新建云端任务", "cloud-plus").Style(s.TextColor(widget.Muted)).OnClick(func() { wb.location.Set(cloud); wb.newTask() })
			})
			for _, item := range navItems {
				ui.Row().Style(s.Height(33), s.NoShrink(true)).Children(func() {
					wb.navEntry(item, func() { wb.navigation.Set(item.label) })
				})
			}
			ui.Row().Style(s.Margin(22, 0, 14, 0), s.AlignSelf(s.Start), s.Background(s.Palette.SurfaceHover), s.Radius(20), s.Padding(2), s.Height(30)).Children(func() {
				for _, loc := range []location{local, cloud} {
					ui.Button("").Label(string(loc)).Key("location-"+string(loc)).Style(widget.Plain, s.Height(26), s.Padding(0, 10), s.Radius(20), s.Gap(5), s.TextColor(widget.Muted), s.When(func() bool { return wb.location.Get() == loc }, s.Background(s.Palette.Background), s.TextColor(widget.Ink))).OnClick(func() { wb.location.Set(loc) }).Children(func() {
						widget.Icon(loc.icon(), 14)
						ui.Text(string(loc)).Style(widget.FontSize(12))
					})
				}
			})
			ui.Text("项目").Style(s.TextColor(widget.Muted), widget.FontSize(12), s.Margin(4, 6, 8, 6))
			for _, p := range wb.projects {
				ui.Button("").Label("项目 "+p.name).Key("project-"+p.name).Style(widget.Plain, s.Height(30), s.Padding(0, 6), s.Gap(10), s.Justify(s.Start)).OnClick(func() { p.open.Set(!p.open.Peek()); wb.activeProject.Set(p.name) }).Children(func() {
					widget.Icon("folder-open", 16)
					ui.Text(p.name).Style(widget.FontSize(12), s.TextColor(widget.Muted))
				})
				ui.Show(p.open, func() { wb.conversationList(p) })
			}
			ui.Text("最近任务").Style(s.TextColor(widget.Muted), widget.FontSize(12), s.Margin(12, 6, 12, 6))
			ui.Text("暂无任务").Style(s.TextColor(widget.Muted), widget.FontSize(12), s.Margin(0, 6))
		})
		ui.Row().Style(s.Height(58), s.NoShrink(true), s.BorderWidth(1, 0, 0, 0), s.BorderColor(widget.Line), s.Padding(0, 12), s.Gap(6)).Children(func() {
			wb.accountMenu()
			widget.IconButton("升级", "upgrade").OnClick(func() { wb.demo("升级") })
			ui.Box().Style(s.Width(30), s.Height(30)).Children(func() {
				widget.IconButton("通知", "bell").OnClick(func() { wb.notice.Set("暂无新通知。此页面是本地交互演示。") })
				ui.Box().Style(s.Position(s.Absolute), s.Right(4), s.Top(3), s.Width(5), s.Height(5), s.Radius(3), s.Background(s.Hex("#f15b5b")))
			})
		})
	})
}

func (wb *Workbench) navEntry(item navItem, activate func()) {
	ui.Button("").Label(item.label).Key("nav-"+item.label).Style(widget.Plain, s.Grow(1), s.Height(32), s.Padding(0, 7), s.Gap(10), s.Justify(s.Start), s.When(func() bool { return wb.navigation.Get() == item.label }, s.Background(s.Palette.SurfaceHover))).OnClick(activate).Children(func() {
		if item.image != nil {
			ui.Image(item.image).Style(s.Width(18), s.Height(22))
		} else {
			widget.Icon(item.icon, 16)
		}
		ui.Text(item.label)
		if item.badge != "" {
			ui.Text(item.badge).Style(widget.FontSize(10), s.Background(s.Palette.SurfaceHover), s.Radius(4), s.Padding(2, 5))
		}
	})
}

func (wb *Workbench) accountMenu() {
	open := ui.NewSignal(false)
	trigger := ui.Button("").Label("账户 goking").Key("account-menu").Style(widget.Plain, s.Grow(1), s.Gap(8), s.Justify(s.Start)).OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
		ui.Image(assets.Logo).Style(s.Width(28), s.Height(28))
		ui.Text("goking").Style(widget.FontSize(13))
	})
	ui.Popover(trigger, open, func(panel ui.Element) {
		panel.Label("账户菜单").Style(widget.PopupStyle, s.Width(240), s.Padding(5))
		for _, item := range accountItems {
			if item.separated {
				widget.MenuDivider()
			}
			ui.Button("").Label(item.label).Key("account-"+item.label).Style(widget.Plain, widget.PopupRow, s.Height(34), s.Gap(10)).OnClick(func() {
				open.Set(false)
				if item.open != nil {
					item.open(wb)
				} else {
					wb.demo(item.label)
				}
			}).Children(func() {
				widget.Icon(item.icon, 16)
				ui.Text(item.label).Style(s.When(item.accent, s.TextColor(s.Palette.Accent)))
				ui.Spacer()
				if item.shortcut != "" {
					ui.Text(item.shortcut).Style(widget.FontSize(11), s.TextColor(widget.Muted))
				}
				if item.more {
					widget.Icon("right", 10)
				}
			})
		}
	}, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: 8})
}
