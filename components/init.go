package components

import (
	"os"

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

func pickAndReadFile(parent *mygo.Window) ([]byte, string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: parent,
		Title:  "Select the schedule",
		Filters: []mygo.FileFilter{
			{Name: "JSON Files", Extensions: []string{"json"}},
		},
	})

	if err != nil {
		return nil, "", err
	}

	if len(paths) == 0 {
		return nil, "", nil
	}

	data, err := os.ReadFile(paths[0])

	if err != nil {
		return nil, "", err
	}

	return data, paths[0], nil
}

func NewApp() *App {
	items := []ServiceItem{}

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
