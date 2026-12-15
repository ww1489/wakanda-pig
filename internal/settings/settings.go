// Package settings provides the native settings navigation, appearance and model pages.
package settings

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/assets"
	"wakanda-pig/internal/widget"
)

// pageID identifies a page of the settings navigation.
type pageID string

const appearancePage pageID = "appearance"

type navItem struct {
	page               pageID
	label, icon, group string
}

// navigation is the settings navigation of MiniMax Code, in order. Items
// of a group follow its heading.
var navigation = []navItem{
	{"general", "通用", "laptop", "偏好"}, {appearancePage, "外观", "appearance", "偏好"},
	{"voice", "语音", "mic", "偏好"}, {"shortcuts", "快捷键", "keyboard", "偏好"},
	{"personalization", "个性化", "book", "偏好"}, {"browser", "浏览器", "globe", "偏好"},
	{"plugins", "插件", "plugins", "Harness"}, {"skills", "技能", "skill", "Harness"},
	{"mcp", "MCP", "plug", "Harness"}, {"agents", "Agents", "robot", "Harness"},
	{"models", "模型", "cpu", "Harness"}, {"hooks", "钩子", "anchor", "Harness"},
	{"usage", "用量与模型", "chart", "管理"}, {"storage", "存储空间", "folder", "管理"},
	{"connections", "连接", "globe", "管理"}, {"account", "账户", "user", "管理"},
	{"review", "代码审查", "code", "编码"}, {"worktrees", "工作树", "tree", "编码"},
	{"archived", "已归档任务", "archive", "归档"},
}

// Settings is the state of the settings window. It outlives the view, so
// leaving settings keeps the page and the search.
type Settings struct {
	Appearance *Appearance
	models     *modelPage
	pages      map[pageID]settingsPage

	window func() *mygo.Window
	open   *ui.Signal[bool]
	page   *ui.Signal[pageID]
	query  *ui.Signal[string]
}

// New returns closed settings whose appearance stays in memory until
// Appearance.Load. window returns the native window, nil until it exists.
func New(window func() *mygo.Window) *Settings {
	st := &Settings{
		Appearance: newAppearance(window),
		models:     newModelPage(window),
		window:     window,
		open:       ui.NewSignal(false),
		page:       ui.NewSignal(appearancePage),
		query:      ui.NewSignal(""),
	}
	st.pages = map[pageID]settingsPage{
		appearancePage:    {body: st.Appearance.view},
		"voice":           newVoicePage(),
		"personalization": newPersonalizationPage(),
		"browser":         newBrowserPage(),
		"plugins":         newPluginsPage(),
		"skills":          newSkillsPage(),
		"mcp":             newMCPPage(),
		"agents":          newAgentsPage(),
		"hooks":           newHooksPage(),
		"connections":     newConnectionsPage(),
		"account":         newAccountPage(),
		"review":          newReviewPage(),
		"worktrees":       newWorktreesPage(),
		"archived":        newArchivedPage(),
	}
	return st
}

// Open shows the settings window in place of the home view.
func (st *Settings) Open() { st.open.Set(true) }

// Shown reports whether the settings window is open. It is reactive.
func (st *Settings) Shown() bool { return st.open.Get() }

// matching returns the navigation items whose label or group contains
// query, ignoring case.
func matching(query string) []navItem {
	query = strings.ToLower(strings.TrimSpace(query))
	var items []navItem
	for _, item := range navigation {
		if strings.Contains(strings.ToLower(item.label+" "+item.group), query) {
			items = append(items, item)
		}
	}
	return items
}

func (st *Settings) View() {
	ui.Watch(st.page.Get, func(page, _ pageID) {
		if page == "models" && st.models.catalog.Peek() == nil {
			if st.models.store == nil {
				st.LoadModels()
			}
			st.models.loadCatalog(false)
		}
	})
	ui.Row().Key("settings-view").Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.Palette.Background), s.TextColor(widget.Ink), widget.FontSize(14), st.Appearance.TextWeight()).Children(func() {
		ui.Column().Style(s.Width(260), s.NoShrink(true), s.Background(s.Palette.Surface)).Children(func() {
			ui.Row().DragWindow().Style(s.Height(38), s.Padding(0, 14), s.NoShrink(true)).Children(func() { ui.Image(assets.Logo).Style(s.Width(22), s.Height(22)) })
			ui.Button("").Label("返回应用").Key("settings-back").Style(widget.Plain, s.Height(40), s.Padding(0, 18), s.Gap(10), s.Justify(s.Start), s.TextColor(widget.Muted), widget.FontSize(13)).OnClick(func() { st.open.Set(false) }).Children(func() { widget.Icon("back", 15); ui.Text("返回应用") })
			ui.TextInput(st.query).Placeholder("搜索设置...").Label("搜索设置").Key("settings-search").Style(s.Height(30), s.Margin(4, 12, 4, 12), s.Padding(4, 10), s.Radius(10), widget.FontSize(12), s.Background(s.Transparent), s.BorderColor(widget.Line))
			ui.ScrollView().Key("settings-navigation").Scrollbars(false).Style(s.Grow(1), s.MinHeight(0), s.Padding(0, 12, 16, 12)).Children(func() {
				ui.Dynamic(func() {
					items := matching(st.query.Get())
					group := ""
					for i, item := range items {
						if item.group != group {
							top := float32(18)
							if i == 0 {
								top = 0
							}
							group = item.group
							ui.Text(group).Style(s.Margin(top, 7, 8, 7), widget.FontSize(12), s.TextColor(widget.Muted))
						}
						ui.Button("").Label(item.label).Key("settings-"+string(item.page)).Style(widget.Plain, s.Height(31), s.NoShrink(true), s.Padding(0, 9), s.Gap(10), s.Justify(s.Start), widget.FontSize(13), s.When(func() bool { return st.page.Get() == item.page }, s.Background(s.Palette.SurfaceHover))).OnClick(func() { st.page.Set(item.page) }).Children(func() { widget.Icon(item.icon, 15); ui.Text(item.label) })
					}
					if len(items) == 0 {
						ui.Text("没有匹配的设置").Style(s.Padding(8), s.TextColor(widget.Muted), widget.FontSize(12))
					}
				})
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().DragWindow().Style(s.Height(38), s.NoShrink(true)).Children(func() { ui.Spacer(); widget.WindowControls(st.window) })
			ui.Dynamic(func() {
				page := st.page.Get()
				if page == "models" {
					st.models.view()
					return
				}
				content, ok := st.pages[page]
				for _, item := range navigation {
					if item.page == page {
						ui.Row().Style(s.Height(32), s.Margin(10, 18, 8, 18), s.Gap(6), s.Align(s.Center), s.NoShrink(true)).Children(func() {
							ui.Text(item.label).Label("设置页面标题").Style(widget.FontSize(15), s.FontWeight(s.Medium))
							if content.info != "" {
								infoTip(content.info)
							}
							if content.actions != nil {
								ui.Spacer()
								ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(content.actions)
							}
						})
						break
					}
				}
				if ok {
					content.body()
				} else {
					ui.Text("该设置页面暂未添加内容。").Key("settings-empty").Style(s.Padding(28), s.TextColor(widget.Muted), widget.FontSize(13))
				}
			})
		})
	})
	st.Appearance.importDialog()
}
