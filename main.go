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
			Width:             1240,
			Height:            780,
			MinWidth:          860,
			MinHeight:         600,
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
