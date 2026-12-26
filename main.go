package main

import (
	"lightworship/components"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	a := components.NewApp()
	mygo.App.WhenReady(func() {
		a.Win = mygo.NewWindow(mygo.WindowOptions{
			Title:             "lightworship",
			Maximized:         true,
			MinWidth:          1280,
			MinHeight:         800,
			StateKey:          "main",
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			Content:           ui.View(a.View),
		})
		a.Win.OnClosed(func() {
			if a.LiveWin != nil {
				a.LiveWin.Close()
			}
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
