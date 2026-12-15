package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/widget"
)

func newVoicePage() settingsPage {
	device := ui.NewSignal("default")
	devices := []choice[string]{{"default", "系统默认"}}
	hold := voiceShortcut("voice-hold", "按住听写快捷键", "在应用内按住，即可在输入框中听写", "")
	toggle := voiceShortcut("voice-toggle", "切换听写快捷键", "在应用内按一次开始听写，再按一次停止", "Ctrl+D")
	return settingsPage{body: func() {
		scrollPage("voice", 672, 32, func() {
			section("常规", "", nil, func() {
				group(func() {
					settingRow("麦克风", "用于听写语音输入", func() {
						settingChoice("麦克风", "voice-microphone", device, devices)
					})
				})
			})
			section("听写", "", nil, func() { group(hold, toggle) })
		})
	}}
}

// voiceShortcut is a dictation shortcut row. Like MiniMax's recorder, the
// 150 by 36 field keeps showing the shortcut while it records, says
// 按下快捷键 only when there is none, and a faint clear button sits
// inside its right edge.
func voiceShortcut(key, label, caption, initial string) func() {
	value := ui.NewSignal(initial)
	return func() {
		recording := ui.NewSignal(false)
		settingRow(label, caption, func() {
			ui.Dynamic(func() {
				if value.Get() != initial {
					widget.IconButton("恢复默认", "refresh").Tooltip("恢复默认").Style(s.Width(30), s.Height(30)).OnClick(func() { value.Set(initial) })
				}
			})
			ui.Row().Style(s.Width(150), s.Height(36), s.Padding(0, 12), s.Gap(6), s.BorderWidth(1), s.BorderColor(borderDefault), s.Radius(8), s.Align(s.Center), s.FocusWithin(s.BorderColor(s.Palette.Accent))).Children(func() {
				ui.Button("").Label(label).Key(key).Tooltip(func() string {
					if recording.Get() {
						return "按 Backspace 清除"
					}
					return ""
				}).Style(widget.Plain, s.Grow(1), s.MinWidth(0), s.Height(34), s.Justify(s.Start), s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent)), widget.FontSize(13)).OnFocus(recording.Set).OnClick(func() { recording.Set(true) }).OnKey(func(k ui.KeyEvent) bool {
					if !recording.Peek() || k.Key == ui.KeyTab {
						return false
					}
					switch k.Key {
					case ui.KeyUnknown:
						return true
					case ui.KeyEscape:
					case ui.KeyBackspace, ui.KeyDelete:
						value.Set("")
					default:
						value.Set(ui.ShortcutText(k.Mods, k.Key))
					}
					recording.Set(false)
					return true
				}).Children(func() {
					ui.Text(func() string {
						switch {
						case value.Get() != "":
							return value.Get()
						case recording.Get():
							return "按下快捷键"
						}
						return "未设置"
					}).Style(s.SingleLine(true), s.When(func() bool { return value.Get() == "" }, s.TextColor(faint)))
				})
				ui.Dynamic(func() {
					if value.Get() != "" {
						ui.Button("×").Label("清除快捷键").Style(widget.Plain, s.Width(14), s.Height(14), s.Radius(7), s.NoShrink(true), s.Background(faint), s.Hover(s.Background(widget.Ink)), s.TextColor(s.Palette.Background), widget.FontSize(11)).OnClick(func() { value.Set("") })
					}
				})
			})
		})
	}
}
