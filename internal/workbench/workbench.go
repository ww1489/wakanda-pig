// Package workbench is the main window of Wakanda PiG: the sidebar, the
// composer, and the workspace panel of MiniMax Code's home, and the settings
// window they open. Tasks and accounts are a local demonstration. Models
// come from settings once the user configures a provider.
package workbench

import (
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/settings"
)

type location string

const (
	local location = "本地"
	cloud location = "云端"
)

type permission string

const (
	ask    permission = "主动询问"
	smart  permission = "智能授权"
	always permission = "始终授权"
)

type conversation struct {
	id      string
	title   string
	updated string
	pinned  bool
}

type project struct {
	name  string
	tasks *ui.Signal[[]conversation]
	open  *ui.Signal[bool]
}

// Workbench is the state of the window. It outlives the views, so closing a
// menu or the settings window keeps the draft and the selections.
type Workbench struct {
	window        func() *mygo.Window
	settings      *settings.Settings
	draft         *ui.Signal[string]
	navigation    *ui.Signal[string]
	location      *ui.Signal[location]
	model         *ui.Signal[string]
	advisor       *ui.Signal[string]
	permission    *ui.Signal[permission]
	sidebarOpen   *ui.Signal[bool]
	panelOpen     *ui.Signal[bool]
	activeProject *ui.Signal[string]
	activeTask    *ui.Signal[string]
	folderPending *ui.Signal[bool]
	folderDialog  folderPicker
	projects      []project
	notice        *ui.Signal[string]
	searchOpen    *ui.Signal[bool]
	query         *ui.Signal[string]
}

// New returns the workbench with its demonstration data. Its appearance
// stays in memory until Load. window returns the native window, nil until
// it exists.
func New(window func() *mygo.Window) *Workbench {
	return &Workbench{
		window:        window,
		settings:      settings.New(window),
		draft:         ui.NewSignal(""),
		navigation:    ui.NewSignal(""),
		location:      ui.NewSignal(local),
		model:         ui.NewSignal("claude-fable-5-2"),
		advisor:       ui.NewSignal(noAdvisor),
		permission:    ui.NewSignal(always),
		sidebarOpen:   ui.NewSignal(true),
		panelOpen:     ui.NewSignal(false),
		activeProject: ui.NewSignal("test2"),
		activeTask:    ui.NewSignal(""),
		folderPending: ui.NewSignal(false),
		folderDialog:  pickNativeFolder,
		notice:        ui.NewSignal(""),
		searchOpen:    ui.NewSignal(false),
		query:         ui.NewSignal(""),
		projects: []project{
			{name: "test2", open: ui.NewSignal(true), tasks: ui.NewSignalFunc([]conversation{
				{id: "minimax", title: "查询 minimax code 桌面版的功能", updated: "3小时前"},
				{id: "enigma", title: "制作恩尼格玛与图灵科普短片", updated: "昨天"},
			}, slices.Equal)},
			{name: "xiaoling", open: ui.NewSignal(true), tasks: ui.NewSignalFunc([]conversation{
				{id: "turing", title: "制作恩尼格玛、图灵与计算机的故事", updated: "昨天"},
			}, slices.Equal)},
		},
	}
}

// Load reads the saved appearance. When it cannot be used, the window opens
// with the default appearance and a notice that says why.
func (wb *Workbench) Load() {
	wb.settings.LoadModels()
	if warning := wb.settings.Appearance.Load(); warning != "" {
		wb.notice.Set(warning)
	}
}

func (wb *Workbench) newTask() {
	wb.navigation.Set("新建任务")
	wb.activeTask.Set("")
	wb.draft.Set("")
}

func (wb *Workbench) send() {
	if strings.TrimSpace(wb.draft.Peek()) == "" {
		return
	}
	wb.notice.Set("这是界面演示，尚未连接模型或任务服务。输入内容已保留，不会发送到网络。")
}

func (wb *Workbench) demo(feature string) {
	wb.notice.Set(feature + "是界面演示，尚未连接实际服务。")
}
