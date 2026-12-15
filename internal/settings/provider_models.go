package settings

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/backend/wakanda"
	"wakanda-pig/internal/widget"
)

var modelPane = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Gap(8), s.BorderWidth(1), s.BorderColor(widget.Line), s.Radius(12), s.Padding(12))

func (p *modelPage) availableModels(d *providerEditor) {
	ui.Column().Style(modelPane).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Height(30)).Children(func() {
			ui.Text("服务模型").Style(widget.FontSize(14), s.FontWeight(s.Semibold))
			ui.Spacer()
			action("获取模型", "refresh", "provider-fetch", modelButton, func() { p.fetch(d, true) }).Style(widget.FontSize(12), s.Height(28)).Disabled(func() bool { return d.fetching.Get() || p.busy.Get() })
		})
		ui.TextInput(d.query).Placeholder("搜索模型名称或 ID").Label("搜索服务模型").Key("provider-model-search").Style(modelField, s.Width(s.Fill))
		ui.ScrollView().Key("available-model-list").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				list := d.found.Get()
				query := strings.ToLower(strings.TrimSpace(d.query.Get()))
				if len(list) == 0 {
					if cat := p.catalog.Get(); cat != nil {
						api := d.api.Get()
						address := func(raw string) string {
							base := strings.TrimRight(strings.TrimSpace(raw), "/")
							if api == wakanda.Anthropic {
								return strings.TrimSuffix(base, "/v1")
							}
							return base
						}
						base := address(d.endpoint.Get())
						for _, v := range cat.providers {
							if v.API != api || query == "" && !strings.EqualFold(address(v.BaseURL), base) {
								continue
							}
							list = append(list, v.Models...)
						}
					}
				}
				chosen := d.chosen.Get()
				seen := make(map[string]bool)
				for _, m := range list {
					if seen[m.ID] || !strings.Contains(strings.ToLower(m.Name+" "+m.ID), query) {
						continue
					}
					if len(seen) == 100 {
						ui.Text("仅显示前 100 项，请输入关键词缩小范围。").Style(modelCaption)
						break
					}
					seen[m.ID] = true
					selected := slices.ContainsFunc(chosen, func(v wakanda.Model) bool { return v.ID == m.ID })
					ui.Button("").Label("添加模型 "+m.ID).Key("available-"+m.ID).Style(widget.Plain, s.Width(s.Fill), s.Height(40), s.Padding(6), s.Gap(8), s.Justify(s.Start)).Disabled(selected).OnClick(func() {
						d.chosen.Set(append(slices.Clone(d.chosen.Peek()), m))
						d.problem.Set("")
					}).Children(func() {
						ui.Text(m.ID).Tooltip(m.Name).Style(widget.FontSize(12), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
						if selected {
							widget.Icon("check", 14)
						} else {
							widget.Icon("plus", 14)
						}
					})
				}
				if len(seen) == 0 {
					text := "点击「获取模型」读取服务列表，或在上方搜索 PiG 目录。"
					if query != "" {
						text = "没有匹配的模型。可在右侧手动添加。"
					}
					ui.Text(text).Style(modelCaption, s.MaxLines(4), s.Margin(8, 4))
				}
			})
		})
	})
}

func (d *providerEditor) selectedModels() {
	ui.Column().Style(modelPane).Children(func() {
		ui.Row().Style(s.Height(30), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("已选模型  %d", len(d.chosen.Get())) }).Style(widget.FontSize(14), s.FontWeight(s.Semibold))
			ui.Spacer()
			action("手动添加", "plus", "model-manual", modelButton, func() { d.model.Set(d.draft(-1)) }).Style(widget.FontSize(12), s.Height(28))
		})
		ui.ScrollView().Key("selected-model-list").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				models := d.chosen.Get()
				if len(models) == 0 {
					ui.Text("尚未选择模型").Style(modelCaption, s.Margin(14, 4))
				}
				for i, m := range models {
					ui.Row().Style(s.Width(s.Fill), s.Height(48), s.Align(s.Center), s.Gap(4)).Children(func() {
						ui.Button("").Label("设置模型 "+m.ID).Key("model-config-"+m.ID).Style(widget.Plain, s.Grow(1), s.MinWidth(0), s.Height(44), s.Padding(5), s.Gap(6), s.Justify(s.Start)).OnClick(func() { d.model.Set(d.draft(i)) }).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
								ui.Text(m.Name).Style(widget.FontSize(13), s.SingleLine(true))
								if m.Name != m.ID {
									ui.Text(m.ID).Style(modelCaption, s.SingleLine(true))
								}
							})
							if m.Image {
								widget.Icon("image", 14)
							}
							widget.Icon("settings", 14)
						})
						if i > 0 {
							widget.IconButton("上移模型 "+m.ID, "up").OnClick(func() { next := slices.Clone(models); next[i-1], next[i] = next[i], next[i-1]; d.chosen.Set(next) })
						}
						widget.IconButton("移除模型 "+m.ID, "close").Key("model-remove-" + m.ID).OnClick(func() { d.chosen.Set(slices.Delete(slices.Clone(models), i, i+1)) })
					})
				}
			})
		})
	})
}

type modelDraft struct {
	index                           int
	id, name, window, tokens, issue *ui.Signal[string]
	image, reasoning, vision        *ui.Signal[bool]
}

func (d *providerEditor) draft(index int) *modelDraft {
	var m wakanda.Model
	if index >= 0 {
		m = d.chosen.Peek()[index]
	}
	integer := func(n int) *ui.Signal[string] {
		if n == 0 {
			return ui.NewSignal("")
		}
		return ui.NewSignal(strconv.Itoa(n))
	}
	return &modelDraft{index: index, id: ui.NewSignal(m.ID), name: ui.NewSignal(m.Name), window: integer(m.ContextWindow), tokens: integer(m.MaxTokens), issue: ui.NewSignal(""), image: ui.NewSignal(m.Image), reasoning: ui.NewSignal(m.Reasoning), vision: ui.NewSignal(m.Vision)}
}

func (d *providerEditor) editModel(m *modelDraft, panel ui.Element) {
	title := "模型设置"
	if m.index < 0 {
		title = "手动添加模型"
	}
	panel.Label(title).Style(s.Width(480), s.Gap(14), s.Padding(22), s.Radius(16))
	ui.Text(title).Style(widget.FontSize(19), s.FontWeight(s.Semibold))
	field := func(text, key, hint string, value *ui.Signal[string]) {
		ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
			fieldLabel(text)
			ui.TextInput(value).Placeholder(hint).Label(text).Key(key).Style(modelField, s.Grow(1))
		})
	}
	field("模型 ID", "model-id", "服务商提供的完整 ID", m.id)
	field("显示名称", "model-name", "默认使用模型 ID", m.name)
	ui.Checkbox(m.image, "设为生图模型").Key("model-image").Style(widget.FontSize(13))
	ui.Show(func() bool { return !m.image.Get() }, func() {
		field("上下文窗口", "model-context", "使用 PiG 默认值", m.window)
		field("最大输出", "model-tokens", "使用 PiG 默认值", m.tokens)
		ui.Row().Style(s.Gap(20)).Children(func() {
			ui.Checkbox(m.reasoning, "支持推理").Key("model-reasoning").Style(widget.FontSize(13))
			ui.Checkbox(m.vision, "支持图片输入").Key("model-vision").Style(widget.FontSize(13))
		})
	})
	ui.Text(m.issue).Style(widget.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(2))
	ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
		ui.Button("取消").Key("model-cancel").Style(widget.CompactButtonStyle).OnClick(func() { d.model.Set(nil) })
		ui.Button("确定").Key("model-apply").Style(modelPrimary).OnClick(func() { d.applyModel(m) })
	})
}

func (d *providerEditor) applyModel(m *modelDraft) {
	v := wakanda.Model{ID: strings.TrimSpace(m.id.Peek()), Name: strings.TrimSpace(m.name.Peek()), Image: m.image.Peek()}
	if v.ID == "" || strings.ContainsAny(v.ID, " \t\r\n") {
		m.issue.Set("请填写不含空格的模型 ID")
		return
	}
	if v.Name == "" {
		v.Name = v.ID
	}
	models := slices.Clone(d.chosen.Peek())
	for i, other := range models {
		if i != m.index && other.ID == v.ID {
			m.issue.Set("此模型已添加")
			return
		}
	}
	if !v.Image {
		limit := func(text string) int {
			text = strings.TrimSpace(text)
			if text == "" {
				return 0
			}
			n, err := strconv.Atoi(text)
			if err != nil || n <= 0 {
				return -1
			}
			return n
		}
		v.ContextWindow, v.MaxTokens = limit(m.window.Peek()), limit(m.tokens.Peek())
		if v.ContextWindow < 0 || v.MaxTokens < 0 || v.ContextWindow > 0 && v.MaxTokens > v.ContextWindow {
			m.issue.Set("请填写正整数或留空，最大输出不能大于上下文窗口")
			return
		}
		v.Reasoning, v.Vision = m.reasoning.Peek(), m.vision.Peek()
	}
	if m.index < 0 {
		models = append(models, v)
	} else {
		models[m.index] = v
	}
	d.chosen.Set(models)
	d.problem.Set("")
	d.model.Set(nil)
}
