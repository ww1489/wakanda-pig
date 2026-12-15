package workbench

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/backend/wakanda"
	"wakanda-pig/internal/widget"
)

type pickerPage uint8

const (
	pickerOverview pickerPage = iota
	pickerModels
	pickerAdvisor
)

const noAdvisor = "无"

type model struct {
	name    string
	upgrade bool // the plan does not include it; choosing it offers an upgrade
}

type modelGroup struct {
	provider string // empty for the built-in models
	models   []model
	// scrollTo opens the model list scrolled to the end when the selected
	// model is in this group, so the selection is in view.
	scrollTo bool
}

var modelGroups = []modelGroup{
	{models: []model{{"M4", true}, {"M3.1-Flash", false}, {"M3", false}}},
	{provider: "zh-openai", models: []model{{"gpt-6-astra", false}, {"gpt-6.2-astra", false}, {"gpt-6.2-sol", false}, {"gpt-image-2.6", false}}},
	{provider: "zh-claude", models: []model{{"claude-fable-5-2", false}, {"claude-opus-5-5", false}}, scrollTo: true},
}

func (wb *Workbench) modelMenu() {
	open := ui.NewSignal(false)
	page := ui.NewSignal(pickerOverview)
	trigger := ui.Button("").Label("选择模型").Key("model").Style(widget.CompactButtonStyle, s.Height(30), s.Gap(5), widget.FontSize(12)).OnClick(func() {
		if !open.Peek() {
			page.Set(pickerOverview)
		}
		open.Set(!open.Peek())
	}).Children(func() { ui.Text(wb.modelLabel); widget.Icon("chevron", 12) })
	ui.Popover(trigger, open, func(panel ui.Element) {
		panel.Label("模型与顾问").Style(widget.PopupStyle, s.Width(210))
		ui.Dynamic(func() {
			switch page.Get() {
			case pickerOverview:
				ui.Column().FocusGroup(ui.Vertical).Children(func() {
					ui.Button("").Label("模型列表").Key("model-list").Style(widget.Plain, widget.PopupRow).FocusRing(false).OnClick(func() { page.Set(pickerModels) }).Children(func() {
						ui.Text(wb.modelLabel)
						ui.Spacer()
						widget.Icon("right", 10)
					})
					widget.MenuDivider()
					ui.Button("").Label("顾问").Key("advisor-list").Tooltip("让更强的模型担任顾问，审阅主模型的工作并给出建议").Style(widget.Plain, widget.PopupRow, s.TextColor(widget.Muted)).FocusRing(false).OnClick(func() { page.Set(pickerAdvisor) }).Children(func() {
						ui.Text("顾问")
						ui.Spacer()
						widget.Icon("right", 10)
					})
				})
			case pickerModels:
				wb.modelPicker(open)
			case pickerAdvisor:
				wb.advisorPicker(open)
			}
		})
	}, ui.Placement{Align: s.End})
}

func (wb *Workbench) modelPicker(open *ui.Signal[bool]) {
	query := ui.NewSignal("")
	ui.Row().Style(s.Height(30), s.Padding(0, 5), s.Gap(5), s.BorderWidth(0, 0, 1, 0), s.BorderColor(widget.Line)).Children(func() {
		ui.Icon(widget.Glyph("search")).Style(s.Width(14), s.Height(14), s.TextColor(widget.Muted))
		ui.TextInput(query).Placeholder("搜索").Label("模型搜索").Key("model-search").Style(s.Grow(1), s.MinWidth(0), s.Height(28), s.Padding(3), widget.FontSize(12), s.BorderWidth(0), s.Background(s.Transparent), s.Shadow(s.BoxShadow{}), s.Focused(s.BorderWidth(0), s.Shadow(s.BoxShadow{}))).FocusRing(false)
	})
	scroll := ui.NewScrollState()
	if selectedGroup(wb.model.Peek()).scrollTo {
		scroll.ScrollTo(0, math.MaxFloat32)
	}
	ui.ScrollView().TrackScroll(scroll).FocusGroup(ui.Vertical).Style(s.MaxHeight(224), s.MinHeight(0)).Children(func() {
		ui.Dynamic(func() { wb.modelChoices(wb.model, query.Get(), open) })
	})
}

func selectedGroup(name string) modelGroup {
	for _, group := range modelGroups {
		for _, m := range group.models {
			if m.name == name {
				return group
			}
		}
	}
	return modelGroup{}
}

func (wb *Workbench) advisorPicker(open *ui.Signal[bool]) {
	ui.Column().Style(s.Padding(4, 28, 3, 28)).Children(func() {
		ui.Text("选择顾问").Style(s.TextColor(widget.Muted), widget.FontSize(12))
		ui.Text("建议选更强的模型").Style(s.TextColor(widget.Muted), widget.FontSize(12))
	})
	ui.ScrollView().FocusGroup(ui.Vertical).Style(s.MaxHeight(310), s.MinHeight(0)).Children(func() {
		modelChoice(wb.advisor, noAdvisor, open)
		widget.MenuDivider()
		wb.modelChoices(wb.advisor, "", open)
	})
}

func modelChoice(selected *ui.Signal[string], name string, open *ui.Signal[bool]) {
	ui.Button("").Label(name).Role(ui.RoleMenuItemRadio).Checked(func() bool { return selected.Get() == name }).Style(widget.Plain, widget.PopupRow).FocusRing(false).OnClick(func() {
		selected.Set(name)
		open.Set(false)
	}).Children(func() { widget.ChoiceContent(selected, name, name) })
}

// upgradeChoice offers the upgrade instead of selecting the model.
func (wb *Workbench) upgradeChoice(name string, open *ui.Signal[bool]) {
	ui.Button("").Label(name).Style(widget.Plain, widget.PopupRow).FocusRing(false).OnClick(func() {
		open.Set(false)
		wb.demo(name + " 模型升级")
	}).Children(func() {
		ui.Box().Style(s.Width(16), s.NoShrink(true))
		ui.Text(name)
		ui.Spacer()
		ui.Text("升级").Style(widget.FontSize(11), s.TextColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.08)), s.Padding(2, 5), s.Radius(4))
	})
}

func (wb *Workbench) syncModelChoices(state, previous *wakanda.ModelSettings) {
	if len(state.Providers) == 0 {
		if previous != nil && len(previous.Providers) > 0 {
			wb.model.Set("claude-fable-5-2")
			wb.advisor.Set(noAdvisor)
		}
		return
	}
	first := ""
	valid := map[string]bool{}
	for _, p := range state.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if m.Image {
				continue
			}
			id := p.ID + "/" + m.ID
			if first == "" {
				first = id
			}
			valid[id] = true
		}
	}
	if !valid[wb.model.Peek()] {
		wb.model.Set(first)
	}
	if !valid[wb.advisor.Peek()] {
		wb.advisor.Set(noAdvisor)
	}
}

func (wb *Workbench) modelLabel() string {
	key := wb.model.Get()
	state := wb.settings.ModelSettings()
	if len(state.Providers) == 0 {
		return key
	}
	for _, p := range state.Providers {
		for _, m := range p.Models {
			if key == p.ID+"/"+m.ID {
				return m.Name
			}
		}
	}
	return "选择模型"
}

func (wb *Workbench) modelChoices(selected *ui.Signal[string], query string, open *ui.Signal[bool]) {
	query = strings.ToLower(strings.TrimSpace(query))
	found := false
	if providers := wb.settings.ModelSettings().Providers; len(providers) > 0 {
		for _, p := range providers {
			if !p.Enabled {
				continue
			}
			group := false
			for _, m := range p.Models {
				if m.Image || !strings.Contains(strings.ToLower(p.Name+" "+m.Name+" "+m.ID), query) {
					continue
				}
				if !group {
					if found {
						widget.MenuDivider()
					}
					ui.Text(p.Name).Style(widget.FontSize(11), s.TextColor(widget.Muted), s.Padding(5, 12), s.SingleLine(true))
					found, group = true, true
				}
				id := p.ID + "/" + m.ID
				ui.Button("").Label(m.Name).Tooltip(p.Name+" · "+m.ID).Role(ui.RoleMenuItemRadio).Checked(func() bool { return selected.Get() == id }).Style(widget.Plain, widget.PopupRow).FocusRing(false).OnClick(func() { selected.Set(id); open.Set(false) }).Children(func() { widget.ChoiceContent(selected, id, m.Name) })
			}
		}
		if !found {
			ui.Text("没有可用的对话模型").Style(s.Padding(12), s.TextColor(widget.Muted), widget.FontSize(12))
		}
		return
	}
	for _, group := range modelGroups {
		var matches []model
		for _, m := range group.models {
			if strings.Contains(strings.ToLower(m.name), query) {
				matches = append(matches, m)
			}
		}
		if len(matches) == 0 {
			continue
		}
		if found {
			widget.MenuDivider()
		}
		found = true
		if group.provider != "" {
			ui.Text(group.provider).Style(widget.FontSize(11), s.TextColor(widget.Muted), s.Padding(5, 28))
		}
		for _, m := range matches {
			if m.upgrade {
				wb.upgradeChoice(m.name, open)
			} else {
				modelChoice(selected, m.name, open)
			}
		}
	}
	if !found {
		ui.Text("没有匹配的模型").Style(s.Padding(12), s.TextColor(widget.Muted), widget.FontSize(12))
	}
}
