package components

import (
	"fmt"
	"lightworship/style"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type CardProps struct {
	Image       *ui.ImageSource
	Title       string
	Description string
	OnClick     func()
}

func cardEditor(cp CardProps) ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(10),
		s.Background(s.Palette.Surface),
	).
		OnClick(cp.OnClick).
		Children(func() {
			ui.Column().
				Style(s.Width(s.Fill)).
				Children(func() {
					if cp.Image != nil {
						ui.Image(func() ui.ImageSource { return *cp.Image }).Style(
							s.Width(s.Fill),
							s.Height(160),
							s.Radius(10),
						)
					}

					ui.Column().Style(s.Padding(14), s.Gap(6)).Children(func() {
						ui.Text(cp.Title).Style(s.FontSize(16))
						ui.Text(cp.Description).Style(s.FontSize(13))
					})
				})
		})
}

func (a *App) EditorPane() ui.Element {
	return ui.Column().Style(
		s.Grow(22),
		s.MinWidth(220),
		s.Height(s.Fill),
		s.Background(style.BgPanel),
		s.Radius(10),
		s.BorderWidth(1, 1, 1, 1),
		s.BorderColor(style.BorderCol),
	).Children(func() {
		ui.Row().Style(style.SectionHeader).Children(func() {
			ui.Text("SCHEDULE").Style(style.HeaderLabel)
			ui.Spacer()
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			})
		})

		ui.ScrollView().Style(
			s.Width(s.Fill),
			s.Grow(1),
		).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(10), s.Gap(6)).Children(func() {
				for idx, item := range a.Schedule {
					i := idx
					it := item
					cardEditor(CardProps{
						Image:       nil,
						Title:       fmt.Sprintf("Title %s", it),
						Description: fmt.Sprintf("Description %s", it),
						OnClick: func() {
							a.SelectedItem.Set(i)
							a.PreviewSlide.Set(0)
							fmt.Printf("Click %d", i)
						},
					})
				}
			})
		})

		ui.Row().Style(style.SectionFooter).Children(func() {
			ui.Textf("%d items", len(a.Schedule)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		// ui.Row().Style(style.SectionHeader, s.BorderWidth(1, 0, 1, 0), s.BorderColor(style.BorderCol)).Children(func() {
		// 	ui.Text("LIBRARY").Style(style.HeaderLabel)
		// 	ui.Spacer()
		// 	for _, tab := range []string{"Songs", "Scriptures", "Media"} {
		// 		t := tab
		// 		ui.Button(t).Style(s.Padding(2, 6)).OnClick(func() {
		// 			a.LibraryTab.Set(t)
		// 		})
		// 	}
		// })

		// ui.Column().Style(s.Width(s.Fill), s.Height(300), s.Padding(10), s.Gap(8)).Children(func() {
		// 	ui.TextInput(a.SearchQuery).Placeholder("Search library...").Style(s.Width(s.Fill))
		// 	ui.Text(func() string {
		// 		return "Browsing " + a.LibraryTab.Get()
		// 	}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		// })
	})
}
