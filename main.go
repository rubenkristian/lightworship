package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Slide struct {
	Label string
	Text  string
}

type ServiceItem struct {
	Title    string
	Category string
	Slides   []Slide
}

type app struct {
	win     *mygo.Window
	liveWin *mygo.Window

	schedule     []ServiceItem
	selectedItem *ui.Signal[int]
	previewSlide *ui.Signal[int]
	liveItem     *ui.Signal[int]
	liveSlide    *ui.Signal[int]
	liveText     *ui.Signal[string]
	outputMode   *ui.Signal[string] // "LIVE", "CLEAR", "LOGO", "BLACK"
	libraryTab   *ui.Signal[string] // "Songs", "Scriptures", "Media"
	searchQuery  *ui.Signal[string]
}

func newApp() *app {
	items := []ServiceItem{
		{
			Title:    "Amazing Grace",
			Category: "Songs",
			Slides: []Slide{
				{Label: "Verse 1", Text: "Amazing grace! How sweet the sound\nThat saved a wretch like me"},
				{Label: "Verse 2", Text: "I once was lost, but now am found\nWas blind, but now I see"},
				{Label: "Chorus", Text: "My chains are gone, I've been set free\nMy God, my Savior has ransomed me"},
			},
		},
		{
			Title:    "Psalm 23:1-3",
			Category: "Scriptures",
			Slides: []Slide{
				{Label: "Psalm 23:1", Text: "The Lord is my shepherd; I shall not want."},
				{Label: "Psalm 23:2-3", Text: "He makes me lie down in green pastures.\nHe leads me beside still waters."},
			},
		},
		{
			Title:    "Welcome & Announcements",
			Category: "Media",
			Slides: []Slide{
				{Label: "Welcome", Text: "WELCOME TO SUNDAY SERVICE\nWe're glad you are here!"},
				{Label: "Next Steps", Text: "Join a small group this week\nSign up in the lobby"},
			},
		},
	}

	return &app{
		schedule:     items,
		selectedItem: ui.NewSignal(0),
		previewSlide: ui.NewSignal(0),
		liveItem:     ui.NewSignal(0),
		liveSlide:    ui.NewSignal(0),
		liveText:     ui.NewSignal(items[0].Slides[0].Text),
		outputMode:   ui.NewSignal("LIVE"),
		libraryTab:   ui.NewSignal("Songs"),
		searchQuery:  ui.NewSignal(""),
	}
}

func (a *app) syncLiveSlide(itemIdx, slideIdx int) {
	if itemIdx >= len(a.schedule) {
		return
	}
	slides := a.schedule[itemIdx].Slides
	if slideIdx >= len(slides) {
		return
	}
	a.liveItem.Set(itemIdx)
	a.liveSlide.Set(slideIdx)
	a.liveText.Set(slides[slideIdx].Text)
	a.outputMode.Set("LIVE")
}

func (a *app) goLive() {
	a.syncLiveSlide(a.selectedItem.Get(), a.previewSlide.Get())
}

func (a *app) currentLiveText() string {
	switch a.outputMode.Get() {
	case "BLACK", "CLEAR":
		return ""
	case "LOGO":
		return "✝ LIGHTWORSHIP"
	default:
		return a.liveText.Get()
	}
}

func (a *app) projectorView() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(56),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Hex("#000000")),
	).Children(func() {
		ui.Text(a.currentLiveText).Style(
			s.FontSize(56),
			s.FontWeight(s.Bold),
			s.TextAlign(s.Center),
			s.TextColor(s.Hex("#ffffff")),
		)
	})
}

func (a *app) toggleProjector() {
	if a.liveWin != nil {
		a.liveWin.Close()
		a.liveWin = nil
		return
	}

	displays := mygo.Screen.Displays()
	target := mygo.Screen.PrimaryDisplay()
	if len(displays) > 1 {
		for _, d := range displays {
			if d.Bounds != target.Bounds {
				target = d
				break
			}
		}
	}

	a.liveWin = mygo.NewWindow(mygo.WindowOptions{
		Title:       "lightworship Live Output",
		X:           target.Bounds.X,
		Y:           target.Bounds.Y,
		Width:       target.Bounds.Width,
		Height:      target.Bounds.Height,
		Frameless:   true,
		AlwaysOnTop: true,
		Content:     ui.View(a.projectorView),
	})
	a.liveWin.SetFullScreen(true)
	a.liveWin.OnClosed(func() {
		a.liveWin = nil
	})
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:             "lightworship",
			Width:             1240,
			Height:            780,
			MinWidth:          860,
			MinHeight:         600,
			StateKey:          "main",
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			Content:           ui.View(a.view),
		})
		a.win.OnClosed(func() {
			if a.liveWin != nil {
				a.liveWin.Close()
			}
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
