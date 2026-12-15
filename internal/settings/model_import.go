package settings

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/backend/wakanda"
	"wakanda-pig/internal/widget"
)

func (p *modelPage) importDialog(panel ui.Element) {
	panel.Label("导入模型服务").Style(s.Width(570), s.MaxWidth(s.Percent(94)), s.Padding(22), s.Gap(16), s.Radius(16))
	ui.Row().Style(s.Align(s.Center)).Children(func() {
		ui.Text("从其他工具导入").Style(widget.FontSize(20), s.FontWeight(s.Semibold))
		ui.Spacer()
		widget.IconButton("关闭导入服务", "close").OnClick(func() { p.importing.Set(false) })
	})
	ui.Text("选择模型配置 JSON 文件，或从剪贴板读取。只预览服务地址和模型，不导入密钥。选择一项后可编辑并保存。").Style(modelCaption, s.MaxLines(4))
	list := ui.NewSignal[*[]wakanda.Provider](nil)
	issue := ui.NewSignal("")
	busy := ui.NewSignal(false)
	c := ui.Current()
	preview := func(read func() ([]byte, error)) {
		busy.Set(true)
		list.Set(nil)
		issue.Set("")
		go func() {
			data, err := read()
			var providers []wakanda.Provider
			if err == nil && data != nil {
				providers, err = wakanda.ParseModelImport(data)
			}
			c.Post(func() {
				busy.Set(false)
				if err != nil {
					issue.Set(err.Error())
					return
				}
				if len(providers) > 0 {
					list.Set(&providers)
				}
			})
		}()
	}
	ui.Row().Style(s.Gap(8)).Children(func() {
		action("选择配置文件", "folder", "models-import-file", modelPrimary, func() {
			window := p.window()
			preview(func() ([]byte, error) { return readModelFile(window) })
		}).Disabled(busy)
		action("从剪贴板读取", "files", "models-import-clipboard", modelButton, func() {
			text := c.Clipboard().Text()
			preview(func() ([]byte, error) { return []byte(text), nil })
		}).Disabled(busy)
	})
	ui.Text(issue).Style(widget.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(3))
	ui.Dynamic(func() {
		items := list.Get()
		if items == nil {
			return
		}
		ui.Text(fmt.Sprintf("选择要配置的服务（%d）", len(*items))).Style(widget.FontSize(13))
		ui.ScrollView().Style(s.MaxHeight(260), s.MinHeight(0)).Children(func() {
			for i, v := range *items {
				ui.Button("").Label("导入 "+v.Name).Key(fmt.Sprintf("import-service-%d", i)).Style(widget.Plain, s.Width(s.Fill), s.Height(54), s.Padding(6), s.Gap(10), s.Justify(s.Start)).OnClick(func() { p.importing.Set(false); p.edit.Set(newEditor(v, false)) }).Children(func() {
					monogram(v.Name)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
						ui.Text(v.Name).Style(widget.FontSize(14), s.SingleLine(true))
						ui.Text(v.BaseURL).Style(modelCaption, s.SingleLine(true))
					})
					ui.Text(fmt.Sprintf("%d 个模型", len(v.Models))).Style(modelCaption)
					widget.Icon("right", 12)
				})
			}
		})
	})
}

func readModelFile(parent *mygo.Window) ([]byte, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: "选择模型配置文件", Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}}})
	failed := errors.New("无法读取配置，请选择有效的 JSON 文件")
	if err != nil {
		return nil, failed
	}
	if len(paths) == 0 {
		return nil, nil
	}
	f, err := os.Open(paths[0])
	if err != nil {
		return nil, failed
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, failed
	}
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, failed
	}
	if len(data) > limit {
		return nil, errors.New("配置文件不能超过 4 MB")
	}
	return data, nil
}
