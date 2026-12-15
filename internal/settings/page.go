package settings

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/appearance"
	"wakanda-pig/internal/widget"
)

func heading(text string, top float32) {
	ui.Text(text).Style(widget.FontSize(14), s.FontWeight(s.Medium), s.Margin(top, 16, 0, 16))
}

func card(content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 16), s.Radius(16), s.Background(s.Palette.Surface)).Children(content)
}

func row(label, description string, content func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(60), s.Padding(10, 0), s.Gap(16), s.BorderWidth(0, 0, 1, 0), s.BorderColor(widget.Line), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
			ui.Text(label).Style(widget.FontSize(13))
			if description != "" {
				ui.Text(description).Style(widget.FontSize(12), s.TextColor(widget.Muted), s.MaxLines(2))
			}
		})
		content()
	})
}

// slider edits a committed value. After each move it shows the committed
// value again, so a rejected change snaps back.
func slider(label, key string, get func() float64, set func(float64)) {
	value := ui.NewSignal(0.0)
	ui.Watch(get, func(v, _ float64) { value.Set(v) })
	ui.Slider(value, 0, 100).Label(label).Key(key).Style(s.Width(180), s.NoShrink(true), s.Height(24)).OnChange(func() {
		set(value.Peek())
		value.Set(get())
	})
}

// view is the appearance page.
func (ap *Appearance) view() {
	ui.ScrollView().Key("appearance-scroll").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(20, 32, 30, 32)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(680), s.Gap(16)).Children(func() {
				ap.themeSection()
				ap.wallpaperSection()
				ap.pageSection()
				ap.themeActions()
				ap.typographyPreview()
			})
		})
	})
}

func (ap *Appearance) themeSection() {
	heading("主题", 0)
	card(func() {
		row("明暗模式", "控制浅色、深色或跟随系统，适用于所有主题", func() {
			for _, mode := range themeModes {
				ui.Button("").Label(mode.label).Key("theme-mode-"+string(mode.value)).Style(widget.Plain, s.Width(90), s.Padding(5), s.Gap(5), s.Direction(s.Vertical), s.BorderWidth(1), s.BorderColor(s.Transparent), s.When(func() bool { return ap.config.Get().Theme == mode.value }, s.BorderColor(s.Palette.Accent))).OnClick(func() {
					ap.change(func(c *appearance.Config) { c.Theme = mode.value })
				}).Children(func() {
					themePreview(mode.value)
					ui.Text(mode.label).Style(widget.FontSize(12), s.TextColor(widget.Muted))
				})
			}
		})
		row("主题", "选择主题会替换浅色和深色模式下的自定义配色", ap.themePackPicker)
	})
}

func (ap *Appearance) wallpaperSection() {
	heading("壁纸", 20)
	card(func() {
		ui.Row().Style(s.Padding(16, 0), s.Gap(14)).Children(func() {
			ui.Box().Label("壁纸预览").Style(s.Width(100), s.Height(64), s.Radius(9), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Show(func() bool { return ap.wallpaper.Get() != nil }, func() {
					ui.Image(func() ui.ImageSource { return ap.wallpaper.Get() }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				}, func() { widget.Icon("image", 20) })
			})
			ui.Spacer()
			ui.Show(func() bool { return ap.wallpaper.Get() != nil }, func() {
				ui.Button("移除壁纸").Key("wallpaper-remove").Disabled(ap.busy).Style(widget.CompactButtonStyle).OnClick(ap.removeWallpaper)
			})
			ui.Button(func() string {
				if ap.wallpaper.Get() == nil {
					return "添加壁纸"
				}
				return "更换壁纸"
			}).Label("添加壁纸").Key("wallpaper-add").Disabled(ap.busy).Style(widget.CompactButtonStyle, s.Background(s.Palette.SurfaceHover), widget.FontSize(12)).OnClick(ap.chooseWallpaper)
		})
		ui.Text("选择至少 1024×576 像素的 PNG/JPEG 图片，按当前窗口比例自动裁切显示。").Style(widget.FontSize(12), s.TextColor(widget.Muted), s.Margin(0, 0, 14, 0))
	})
}

func (ap *Appearance) pageSection() {
	options := func() appearance.Options { return ap.config.Get().Options }
	heading("页面偏好", 20)
	card(func() {
		row("UI 字体", "调整桌面界面的基础字体和字号，不影响代码内容", func() {
			choiceMenu("UI 字体", "ui-font", func() string { return options().UIFontFamily }, uiFonts, func(id string) {
				ap.change(func(c *appearance.Config) { c.Options.UIFontFamily = id })
			})
			choiceMenu("UI 字号", "ui-size", func() int { return ap.config.Get().Typography.UIBaseFontSize }, uiSizes, func(n int) {
				ap.change(func(c *appearance.Config) { c.Typography.UIBaseFontSize = n })
			})
		})
		row("代码字体", "调整代码片段的字体与字号，下方提供实时预览", func() {
			choiceMenu("代码字体", "code-font", func() string { return options().CodeFontFamily }, codeFonts, func(id string) {
				ap.change(func(c *appearance.Config) { c.Options.CodeFontFamily = id })
			})
			choiceMenu("代码字号", "code-size", func() int { return ap.config.Get().Typography.CodeFontSize }, codeSizes, func(n int) {
				ap.change(func(c *appearance.Config) { c.Typography.CodeFontSize = n })
			})
		})
		row("对话宽度", "控制聊天内容与输入框的列宽", func() {
			ui.Column().Style(s.Width(180), s.Gap(3)).Children(func() {
				slider("对话宽度", "chat-width", func() float64 { return float64(options().ChatContentWidth) }, func(v float64) {
					ap.change(func(c *appearance.Config) { c.Options.ChatContentWidth = appearance.ContentWidth(v) })
				})
				ui.Row().Style(widget.FontSize(12), s.TextColor(widget.Muted)).Children(func() {
					ui.Text("标准")
					ui.Spacer()
					ui.Text(func() string { return fmt.Sprintf("%.0f%%", options().ChatContentWidth) })
					ui.Spacer()
					ui.Text("平铺")
				})
			})
		})
		row("强调色", "按钮、链接与选中状态", ap.accentMenu)
		row("前景色", "正文与主要图标", func() { ap.colorControl(foregroundColor) })
		row("背景色", "页面与主要承载面", func() { ap.colorControl(backgroundColor) })
		row("页面对比度", "调整描边、悬停与控件层级的视觉强度", func() {
			slider("页面对比度", "contrast", func() float64 { return options().Contrast }, func(v float64) {
				ap.change(func(c *appearance.Config) { c.Options.Contrast = v })
			})
			ui.Text(func() string {
				if v := options().Contrast; v != 50 {
					return fmt.Sprintf("%.0f", v)
				}
				return "默认"
			}).Style(widget.FontSize(12), s.MinWidth(28))
		})
	})
}

func (ap *Appearance) themeActions() {
	ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
		ui.Text(ap.status).Key("appearance-status").Style(s.Grow(1), s.MinWidth(0), s.MaxLines(3), widget.FontSize(12), s.TextColor(widget.Muted))
		ui.Button("导入").Key("theme-import").Style(widget.CompactButtonStyle, s.Background(s.Palette.Surface)).OnClick(ap.openImport)
		ui.Button("复制主题").Key("theme-copy").Style(widget.CompactButtonStyle, s.Background(s.Palette.Surface)).OnClick(ap.copyTheme)
	})
}

func themePreview(mode appearance.Mode) {
	bg, line := s.Hex("#FFFFFF"), s.Hex("#F4F4F4")
	if mode == appearance.ModeDark {
		bg, line = s.Hex("#171717"), s.Hex("#333333")
	}
	ui.Column().Style(s.Width(78), s.Height(48), s.Padding(4), s.Gap(3), s.Radius(6), s.Background(bg), s.BorderWidth(1), s.BorderColor(s.Hex("#D9D9D9"))).Children(func() {
		for range 3 {
			ui.Box().Style(s.Height(9), s.Radius(2), s.Background(line))
		}
		if mode == appearance.ModeSystem {
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Width(38), s.Radius(0, 5, 5, 0), s.Background(s.Hex("#222222")))
		}
	})
}

func (ap *Appearance) typographyPreview() {
	options := func() appearance.Options { return ap.config.Get().Options }
	ui.Column().Style(s.Gap(9), s.Padding(16), s.Radius(12), s.BorderWidth(1), s.BorderColor(widget.Line)).Children(func() {
		ui.Text("实时预览").Style(widget.FontSize(12), s.TextColor(widget.Muted))
		ui.Text("Wakanda PiG · 字体与颜色即时生效").Label("UI 字体预览").Key("ui-font-preview").Style(widget.FontSize(14))
		ui.Text("func main() {\n    fmt.Println(\"Wakanda PiG\")\n}").Label("代码字体预览").Key("code-font-preview").Style(
			s.Font(func() string { return options().CodeFont().Stack }),
			s.FontSize(func() float32 { return float32(ap.config.Get().Typography.CodeFontSize) }),
			s.FontWeight(func() s.Weight { return fontWeight(options().CodeFontWeight) }),
			s.LineHeight(1.5), s.TextColor(s.Palette.Accent),
		)
		ui.Text("未安装的字体使用系统后备字体；主题复制不包含本地壁纸。").Style(widget.FontSize(12), s.TextColor(widget.Muted))
	})
}

func (ap *Appearance) importDialog() {
	ui.Dialog(ap.importOpen, func(panel ui.Element) {
		panel.Label("导入外观配置").Style(s.Width(560), s.Padding(24), s.Gap(16), s.Radius(18))
		ui.Row().Children(func() {
			ui.Text("导入外观配置").Style(widget.FontSize(18), s.FontWeight(s.Semibold))
			ui.Spacer()
			widget.IconButton("关闭导入", "close").Key("theme-import-close").OnClick(func() { ap.importOpen.Set(false) })
		})
		ui.TextArea(ap.importText).Placeholder("粘贴以 mcode-appearance-v1: 开头的配置").Label("主题配置").Key("theme-import-text").Style(s.Height(150), s.Width(s.Fill), s.Font("Consolas, monospace"), s.FontSize(12))
		ui.Text(ap.importError).Key("theme-import-error").Style(widget.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(3))
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("取消").Key("theme-import-cancel").OnClick(func() { ap.importOpen.Set(false) })
			ui.Button("导入").Key("theme-import-apply").Disabled(func() bool { return ap.importText.Get() == "" }).OnClick(ap.importTheme)
		})
	})
}
