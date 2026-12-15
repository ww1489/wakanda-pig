package settings

import (
	"context"
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/backend/wakanda"
	"wakanda-pig/internal/widget"
)

var apiStyles = []choice[string]{
	{wakanda.Completions, "OpenAI Chat Completions"},
	{wakanda.Responses, "OpenAI Responses"},
	{wakanda.Anthropic, "Anthropic Messages"},
	{wakanda.Google, "Google Gemini"},
}

var modelField = s.Of(s.Height(34), s.Padding(6, 10), s.MinWidth(0), s.Radius(8), widget.FontSize(13), s.BorderColor(widget.Line), s.Background(s.Palette.Background))

type providerEditor struct {
	original                                       wakanda.Provider
	choosing, clearKey, fetching                   *ui.Signal[bool]
	name, endpoint, api, key, query, problem, info *ui.Signal[string]
	chosen, found                                  *ui.Signal[[]wakanda.Model]
	model                                          *ui.Signal[*modelDraft]
	version                                        uint64
	cancel                                         context.CancelFunc
}

func newEditor(v wakanda.Provider, choose bool) *providerEditor {
	return &providerEditor{
		original: v, choosing: ui.NewSignal(choose), clearKey: ui.NewSignal(false), fetching: ui.NewSignal(false),
		name: ui.NewSignal(v.Name), endpoint: ui.NewSignal(v.BaseURL), api: ui.NewSignal(v.API), key: ui.NewSignal(""),
		query: ui.NewSignal(""), problem: ui.NewSignal(""), info: ui.NewSignal(""),
		chosen: ui.NewSignalFunc(slices.Clone(v.Models), slices.Equal), found: ui.NewSignalFunc([]wakanda.Model(nil), slices.Equal),
		model: ui.NewSignal[*modelDraft](nil),
	}
}

func (d *providerEditor) input() (wakanda.Provider, *string) {
	v := d.original
	v.Name, v.BaseURL, v.API, v.Models = d.name.Peek(), d.endpoint.Peek(), d.api.Peek(), d.chosen.Peek()
	key := strings.TrimSpace(d.key.Peek())
	if d.clearKey.Peek() {
		return v, new(string)
	}
	if key != "" {
		return v, &key
	}
	return v, nil
}

func (p *modelPage) editor(d *providerEditor, panel ui.Element) {
	c := ui.Current()
	panel.Label("配置 AI 服务").Key("provider-editor").Style(
		s.Width(func() s.Length { return s.Px(min(1040, c.Size().Get().Width-40)) }), s.MaxWidth(1040),
		s.Height(func() s.Length { return s.Px(min(720, c.Size().Get().Height-36)) }),
		s.Padding(16), s.Gap(12), s.Radius(16), s.Background(s.Palette.Background),
	)
	resetConnection := func() {
		d.version++
		if d.cancel != nil {
			d.cancel()
		}
		d.fetching.Set(false)
		d.found.Set(nil)
		d.info.Set("")
		d.problem.Set("")
	}
	ui.Watch(func() [3]string { return [3]string{d.endpoint.Get(), d.api.Get(), d.key.Get()} }, func(now, prev [3]string) {
		if now != prev {
			resetConnection()
		}
	})
	ui.Watch(d.clearKey.Get, func(on, old bool) {
		if on != old {
			resetConnection()
		}
	})
	ui.OnCleanup(func() {
		if d.cancel != nil {
			d.cancel()
		}
		d.key.Set("")
	})
	ui.Show(d.choosing.Get, func() { p.chooser(d) }, func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			title := "添加服务"
			if d.original.ID != "" {
				title = "编辑服务"
			} else {
				widget.IconButton("重新选择服务", "back").OnClick(func() { d.choosing.Set(true) })
			}
			ui.Text(title).Style(widget.FontSize(20), s.FontWeight(s.Semibold))
			ui.Spacer()
			ui.Button("测试连接").Key("provider-test").Style(modelButton).Disabled(func() bool { return p.busy.Get() || d.fetching.Get() }).OnClick(func() { p.fetch(d, false) })
			ui.Button("取消").Key("provider-cancel").Style(widget.CompactButtonStyle).Disabled(p.busy).OnClick(func() { p.edit.Set(nil) })
			ui.Button("保存服务").Key("provider-save").Style(modelPrimary).Disabled(func() bool { return p.busy.Get() || d.fetching.Get() }).OnClick(func() {
				v, key := d.input()
				d.problem.Set("")
				d.info.Set("")
				p.change(func() error { return p.store.Save(v, key) })
			})
		})
		d.connectionFields()
		ui.Row().Style(s.Grow(1), s.Gap(14), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			p.availableModels(d)
			d.selectedModels()
		})
		ui.Text(func() string {
			if v := d.problem.Get(); v != "" {
				return v
			}
			if p.busy.Get() {
				return "正在保存…"
			}
			if d.fetching.Get() {
				return "正在连接服务…"
			}
			if v := d.info.Get(); v != "" {
				return v
			}
			return "可从目录选择模型，也可以手动添加服务商提供的模型 ID。"
		}).Key("provider-feedback").Style(modelCaption, s.MaxLines(2), s.When(func() bool { return d.problem.Get() != "" }, s.TextColor(s.Palette.Danger)))
		ui.DialogFor(d.model, d.editModel)
	})
}

func (d *providerEditor) connectionFields() {
	ui.Column().Style(modelCard, s.NoShrink(true), s.Gap(9)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			fieldLabel("服务名称")
			ui.TextInput(d.name).Placeholder("例如：我的服务").Label("服务名称").Key("provider-name").Style(modelField, s.Grow(1))
			ui.Text("API 格式").Style(modelCaption)
			choiceMenu("API 格式", "provider-api", d.api.Get, apiStyles, d.api.Set)
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			fieldLabel("服务地址")
			ui.TextInput(d.endpoint).Placeholder("https://api.example.com/v1").Label("服务地址").Key("provider-url").Style(modelField, s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			fieldLabel("API Key")
			hint := "输入 API Key，本地免密服务可留空"
			if d.original.HasKey {
				hint = "已保存，留空保持不变"
			}
			ui.TextInput(d.key).Password(true).Placeholder(hint).Label("API Key").Key("provider-key").Style(modelField, s.Grow(1)).Disabled(d.clearKey)
			if d.original.HasKey {
				ui.Checkbox(d.clearKey, "清除密钥").Key("provider-key-clear").Style(widget.FontSize(12))
			}
		})
	})
}

func fieldLabel(text string) {
	ui.Text(text).AccessHidden(true).Style(widget.FontSize(13), s.Width(70), s.NoShrink(true))
}

func (p *modelPage) fetch(d *providerEditor, useList bool) {
	v, key := d.input()
	c := ui.Current()
	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel
	version := d.version
	d.fetching.Set(true)
	d.problem.Set("")
	d.info.Set("")
	go func() {
		defer cancel()
		list, err := p.store.Discover(ctx, v, key)
		c.Post(func() {
			if p.edit.Peek() != d || version != d.version {
				return
			}
			d.fetching.Set(false)
			if err != nil {
				d.problem.Set(err.Error())
				return
			}
			d.info.Set(fmt.Sprintf("连接成功，获取到 %d 个模型", len(list)))
			if useList {
				d.query.Set("")
				d.found.Set(list)
			}
		})
	}()
}
