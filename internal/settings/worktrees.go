package settings

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

const worktreesDetails = "在后台自动移除不再需要的 Wakanda PiG 工作树，只删除工作树、保留分支。正在运行、已锁定、置顶对话使用中、1 小时内用过，或对话有后台任务、活跃目标、定时任务或提醒的工作树不会被清理；终端面板中仍在运行的进程不在保护范围内，清理后它们会失去工作目录；已归档对话的工作树会优先清理。首次开启后 5 天内只清理刚归档对话的工作树。清理前会保存快照，30 天内可在对话中恢复；被 .gitignore 忽略的文件不会进入快照。快照以 refs/mcode/snapshots/ 下的引用存放在仓库中，git push --mirror 等推送全部引用的操作会把它推到远端。"

func newWorktreesPage() settingsPage {
	fetch, clean := ui.NewSignal(true), ui.NewSignal(false)
	keep, tab := ui.NewSignal(15), ui.NewSignal(0)
	refreshed := ui.NewSignal(false)
	return settingsPage{info: "无法移除使用中、已锁定或有未提交改动的 Worktree。", actions: func() {
		widget.IconButton("刷新工作树", "refresh").Style(s.Width(32), s.Height(32), s.Padding(8), s.Radius(8), s.TextColor(faint)).OnClick(func() { refreshed.Set(true) })
		ui.Button("").Label("一键移除").Disabled(true).Style(dangerAction).Children(func() { widget.Icon("trash", 18); ui.Text("一键移除") })
	}, body: func() {
		scrollPage("worktrees", 704, 0, func() {
			ui.Column().Style(s.Padding(0, 16), s.Gap(16)).Children(func() {
				worktreesCard("创建工作树前获取上游更新", "使用上游最新提交创建工作树，不包含未推送的本地提交。", fetch, nil)
				worktreesCard("自动清理工作树", "在后台移除不再需要的工作树，保留分支；清理前保存快照，30 天内可在对话中恢复。", clean, func() {
					const label = "保留最近使用的工作树数量"
					ui.Row().Style(s.Align(s.Center)).Children(func() {
						ui.Text(label).Style(smallText)
						ui.Spacer()
						pill := s.Of(s.MinWidth(70), s.Justify(s.SpaceBetween))
						ui.Dynamic(func() {
							if clean.Get() {
								selectMenu(label, "worktrees-keep", keep.Get, []choice[int]{{5, "5"}, {10, "10"}, {15, "15"}, {20, "20"}, {30, "30"}, {50, "50"}}, keep.Set, pill)
							} else {
								ui.Button("").Label(label).Key("worktrees-keep").Style(choiceTrigger, selectStyle, pill, s.TextColor(widget.Muted.Alpha(.6))).Disabled(true).DimDisabled(false).Children(func() {
									ui.Text(func() string { return strconv.Itoa(keep.Get()) })
									selectChevron()
								})
							}
						})
					})
				})
				ui.Column().Style(s.Gap(12)).Children(func() {
					worktreesTabs(tab, "近 3 天", "3–7 天前", "7 天以上")
					ui.Column().Style(s.Align(s.Center), s.Padding(40, 0), s.Gap(10)).Children(func() {
						ui.Text("没有可管理 Worktree").Style(smallText, s.TextColor(secondary))
						ui.Show(refreshed, func() { ui.Button("工作树已刷新。").Style(grayButton).OnClick(func() { refreshed.Set(false) }) })
					})
				})
			})
		})
	}}
}

// worktreesTabs filters the worktrees by when they were last used, with
// MiniMax's 32 px medium tabs on a 5% ink fill.
func worktreesTabs(selected *ui.Signal[int], labels ...string) {
	fill := s.Background(widget.Ink.Alpha(.05))
	ui.Row().Role(ui.RoleTabList).Label("Worktree 时间范围").Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		for i, label := range labels {
			chosen := func() bool { return selected.Get() == i }
			ui.Button("").Role(ui.RoleTab).Checked(chosen).Label(label).Key("worktrees-time-"+label).Style(widget.Plain, s.Height(32), s.Padding(0, 12), s.Radius(8), s.NoShrink(true),
				widget.FontSize(14), s.FontWeight(s.Medium), s.TextColor(secondary), s.Hover(fill, s.TextColor(widget.Ink)), s.When(chosen, fill, s.TextColor(widget.Ink))).OnClick(func() { selected.Set(i) }).Children(func() {
				ui.Text(label)
			})
		}
	})
}

// worktreesCard is a 16 px padded card: a medium title over a 13 px
// caption, MiniMax's compact switch on the right, extra below.
func worktreesCard(label, caption string, on *ui.Signal[bool], extra func()) {
	ui.Column().Style(groupStyle, s.Padding(16), s.Gap(11)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(24)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
					ui.Text(label).Style(rowLabel, s.FontWeight(s.Medium))
					if extra != nil {
						infoTip(worktreesDetails)
					}
				})
				ui.Text(caption).Style(smallText, s.LineHeight(20.0/13), s.TextColor(secondary), s.MaxLines(3))
			})
			compactToggle(label, "worktrees-"+label, on)
		})
		if extra != nil {
			extra()
		}
	})
}
