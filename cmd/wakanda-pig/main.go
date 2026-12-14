// Command wakanda-pig is the Wakanda PiG desktop app.
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"wakanda-pig/internal/assets"
	"wakanda-pig/internal/workbench"
)

func main() {
	// Like MiniMax Code, the app runs once per user: launching it again brings
	// the open window forward. One process then owns the preferences.
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	var window *mygo.Window
	wb := workbench.New(func() *mygo.Window { return window })
	wb.Load()
	mygo.App.WhenReady(func() {
		window = mygo.NewWindow(mygo.WindowOptions{
			Title: assets.AppName, Width: 1400, Height: 899,
			MinWidth: 900, MinHeight: 620, UseContentSize: true,
			TitleBarStyle: mygo.TitleBarHidden, HideWindowButtons: true,
			Content: ui.View(wb.View),
		})
		mygo.App.OnSecondInstance(func([]string, string) {
			window.Restore()
			window.Focus()
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
