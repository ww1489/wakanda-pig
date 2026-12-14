package settings

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/appearance"
)

// Appearance is what the window shows of the appearance store. Its signals
// change on the UI thread, after the store accepts a change.
type Appearance struct {
	window    func() *mygo.Window
	pickImage imagePicker

	store     *appearance.Store
	config    *ui.Signal[appearance.Config]
	wallpaper *ui.Signal[*ui.Bitmap]
	busy      *ui.Signal[bool] // a wallpaper is being chosen or saved
	status    *ui.Signal[string]

	importOpen  *ui.Signal[bool]
	importText  *ui.Signal[string]
	importError *ui.Signal[string]
}

// imagePicker asks the user for an image. It returns "" when the user
// cancels, and it may block, so it runs off the UI thread.
type imagePicker func(parent *mygo.Window) (path string, err error)

func pickNativeImage(parent *mygo.Window) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: parent, Title: "选择壁纸",
		Filters: []mygo.FileFilter{{Name: "图片", Extensions: []string{"png", "jpg", "jpeg"}}},
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func newAppearance(window func() *mygo.Window) *Appearance {
	return &Appearance{
		window:      window,
		pickImage:   pickNativeImage,
		store:       appearance.NewMemoryStore(),
		config:      ui.NewSignal(appearance.Default()),
		wallpaper:   ui.NewSignal((*ui.Bitmap)(nil)),
		busy:        ui.NewSignal(false),
		status:      ui.NewSignal(""),
		importOpen:  ui.NewSignal(false),
		importText:  ui.NewSignal(""),
		importError: ui.NewSignal(""),
	}
}

// Load replaces the memory store with the one in the configuration
// directory. It returns a warning for the user when the saved appearance
// cannot be used. main calls it before the window opens.
func (ap *Appearance) Load() (warning string) {
	dir, err := preferencesDir()
	if err != nil {
		return "无法找到配置目录，外观设置仅在本次运行生效。" + err.Error()
	}
	store, err := appearance.Open(dir)
	ap.use(store)
	if err != nil {
		return "外观配置无法读取，已使用默认外观，原文件未修改。" + err.Error()
	}
	return ""
}

// preferencesDir is WAKANDA_PIG_CONFIG_DIR, which isolates verification
// runs, or the app's folder in the user's configuration directory.
func preferencesDir() (string, error) {
	if dir := os.Getenv("WAKANDA_PIG_CONFIG_DIR"); dir != "" {
		return dir, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "wakanda-pig"), nil
}

// Wallpaper returns the wallpaper, nil without one. It is reactive.
func (ap *Appearance) Wallpaper() *ui.Bitmap { return ap.wallpaper.Get() }

// ContentWidth returns the conversation width setting. It is reactive.
func (ap *Appearance) ContentWidth() appearance.ContentWidth {
	return ap.config.Get().Options.ChatContentWidth
}

// TextWeight is the configured interface font weight, for a view's root.
func (ap *Appearance) TextWeight() s.Attr {
	return s.FontWeight(func() s.Weight { return fontWeight(ap.config.Get().Options.UIFontWeight) })
}

// use shows what store holds.
func (ap *Appearance) use(store *appearance.Store) {
	ap.store = store
	prefs := store.Preferences()
	ap.config.Set(prefs.Config)
	ap.wallpaper.Set(nil)
	if prefs.Wallpaper == "" {
		return
	}
	bitmap, _, err := readWallpaper(prefs.Wallpaper)
	if err != nil {
		ap.status.Set("原壁纸无法读取，请重新选择。")
		return
	}
	ap.wallpaper.Set(bitmap)
}

// outcome picks the message for a committed change.
func (ap *Appearance) outcome(saved, session string) string {
	if ap.store.Persistent() {
		return saved
	}
	return session
}

// commit saves config and shows it.
func (ap *Appearance) commit(config appearance.Config) error {
	if err := ap.store.SaveConfig(config); err != nil {
		return err
	}
	ap.config.Set(ap.store.Preferences().Config)
	return nil
}

// change commits an edit of the current config. A rejected edit leaves the
// config, and the controls bound to it, as they were.
func (ap *Appearance) change(edit func(*appearance.Config)) bool {
	config := ap.config.Peek()
	edit(&config)
	if err := ap.commit(config); err != nil {
		ap.status.Set("外观设置未保存：" + err.Error())
		return false
	}
	ap.status.Set(ap.outcome("已应用并保存", "已应用，仅本次运行有效"))
	return true
}

func (ap *Appearance) openImport() {
	ap.importError.Set("")
	ap.importText.Set("")
	ap.importOpen.Set(true)
}

func (ap *Appearance) importTheme() {
	config, err := appearance.Parse(ap.importText.Peek())
	if err == nil {
		err = ap.commit(config)
	}
	if err != nil {
		ap.importError.Set("导入失败：" + err.Error())
		return
	}
	ap.importOpen.Set(false)
	ap.status.Set(ap.outcome("外观配置已导入并保存", "外观配置已导入，仅本次运行有效"))
}

func (ap *Appearance) copyTheme() {
	text, err := appearance.Encode(ap.config.Peek())
	if err != nil {
		ap.status.Set("无法复制主题：" + err.Error())
		return
	}
	ui.Current().WriteClipboardThen(text, func(err error) {
		if err != nil {
			ap.status.Set("无法复制主题：" + err.Error())
			return
		}
		ap.status.Set("主题已复制，可在导入窗口粘贴恢复。")
	})
}

// readWallpaper reads and decodes a wallpaper at the size the window shows.
func readWallpaper(path string) (*ui.Bitmap, []byte, error) {
	data, err := appearance.ReadWallpaper(path)
	if err != nil {
		return nil, nil, err
	}
	bitmap, err := ui.DecodeBitmapScaled(data, 2560)
	return bitmap, data, err
}

// chooseWallpaper asks for an image and saves it off the UI thread, since
// the dialog, decoding, and copying can each take a while.
func (ap *Appearance) chooseWallpaper() {
	c := ui.Current()
	pick, parent := ap.pickImage, ap.window()
	ap.busy.Set(true)
	go func() {
		path, err := pick(parent)
		show := func() {}
		switch {
		case err != nil:
			show = func() { ap.status.Set("无法添加壁纸：" + err.Error()) }
		case path != "":
			show = ap.setWallpaper(path)
		}
		c.Post(func() {
			ap.busy.Set(false)
			show()
		})
	}()
}

// setWallpaper decodes the image at source and saves it as the wallpaper.
// It runs on any goroutine and returns the step that shows the result,
// which must run on the UI thread.
func (ap *Appearance) setWallpaper(source string) (show func()) {
	bitmap, data, err := readWallpaper(source)
	var previous string
	if err == nil {
		previous, err = ap.store.SetWallpaper(source, data)
	}
	if err != nil {
		return func() { ap.status.Set("无法添加壁纸：" + err.Error()) }
	}
	discardErr := ap.store.DiscardWallpaper(previous)
	return func() {
		ap.wallpaper.Set(bitmap)
		if discardErr != nil {
			ap.status.Set("壁纸已应用，但旧副本无法删除：" + discardErr.Error())
			return
		}
		ap.status.Set(ap.outcome("壁纸已应用并保存，返回应用可查看。", "壁纸已应用，仅本次运行有效，返回应用可查看。"))
	}
}

func (ap *Appearance) removeWallpaper() {
	previous, err := ap.store.RemoveWallpaper()
	if err != nil {
		ap.status.Set("无法移除壁纸：" + err.Error())
		return
	}
	ap.wallpaper.Set(nil)
	if err := ap.store.DiscardWallpaper(previous); err != nil {
		ap.status.Set("壁纸已移除，但旧副本无法删除：" + err.Error())
		return
	}
	ap.status.Set("壁纸已移除")
}
