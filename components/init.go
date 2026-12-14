package components

import (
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
type App struct {
	Win     *mygo.Window
	LiveWin *mygo.Window

	Schedule     []ServiceItem
	SelectedItem *ui.Signal[int]
	PreviewSlide *ui.Signal[int]
	LiveItem     *ui.Signal[int]
	LiveSlide    *ui.Signal[int]
	LiveText     *ui.Signal[string]
	OutputMode   *ui.Signal[string] // "LIVE", "CLEAR", "LOGO", "BLACK"
	LibraryTab   *ui.Signal[string] // "Songs", "Scriptures", "Media"
	SearchQuery  *ui.Signal[string]
}

func NewApp() *App {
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

	return &App{
		Schedule:     items,
		SelectedItem: ui.NewSignal(0),
		PreviewSlide: ui.NewSignal(0),
		LiveItem:     ui.NewSignal(0),
		LiveSlide:    ui.NewSignal(0),
		LiveText:     ui.NewSignal(items[0].Slides[0].Text),
		OutputMode:   ui.NewSignal("LIVE"),
		LibraryTab:   ui.NewSignal("Songs"),
		SearchQuery:  ui.NewSignal(""),
	}
}

func (a *App) SyncLiveSlide(itemIdx, slideIdx int) {
	if itemIdx >= len(a.Schedule) {
		return
	}
	slides := a.Schedule[itemIdx].Slides
	if slideIdx >= len(slides) {
		return
	}
	a.LiveItem.Set(itemIdx)
	a.LiveSlide.Set(slideIdx)
	a.LiveText.Set(slides[slideIdx].Text)
	a.OutputMode.Set("LIVE")
}

func (a *App) GoLive() {
	a.SyncLiveSlide(a.SelectedItem.Get(), a.PreviewSlide.Get())
}

func (a *App) CurrentLiveText() string {
	switch a.OutputMode.Get() {
	case "BLACK", "CLEAR":
		return ""
	case "LOGO":
		return "✝ LIGHTWORSHIP"
	default:
		return a.LiveText.Get()
	}
}

func (a *App) ProjectorView() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(56),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Hex("#000000")),
	).Children(func() {
		ui.Text(a.CurrentLiveText).Style(
			s.FontSize(56),
			s.FontWeight(s.Bold),
			s.TextAlign(s.Center),
			s.TextColor(s.Hex("#ffffff")),
		)
	})
}

func (a *App) ToggleProjector() {
	if a.LiveWin != nil {
		a.LiveWin.Close()
		a.LiveWin = nil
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

	a.LiveWin = mygo.NewWindow(mygo.WindowOptions{
		Title:       "lightworship Live Output",
		X:           target.Bounds.X,
		Y:           target.Bounds.Y,
		Width:       target.Bounds.Width,
		Height:      target.Bounds.Height,
		Frameless:   true,
		AlwaysOnTop: true,
		Content:     ui.View(a.ProjectorView),
	})
	a.LiveWin.SetFullScreen(true)
	a.LiveWin.OnClosed(func() {
		a.LiveWin = nil
	})
}
