package components

import (
	"lightworship/style"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) EditorPane() ui.Element {
	return ui.Column().Style(
		s.Grow(22),
		s.MinWidth(220),
		s.MaxWidth(320),
		s.Height(s.Fill),
		s.Background(style.BgPanel),
		s.Radius(10),
		s.BorderWidth(1, 1, 1, 1),
		s.BorderColor(style.BorderCol),
	).Children(func() {
		ui.Row().Style(style.SectionHeader).Children(func() {
			ui.Text("SCHEDULE").Style(style.HeaderLabel)
			ui.Spacer()
			ui.Textf("%d items", len(a.Schedule)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})

		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(10), s.Gap(6)).Children(func() {
			for idx, item := range a.Schedule {
				i := idx
				it := item
				ui.Button(it.Title).Style(s.Width(s.Fill)).OnClick(func() {
					a.SelectedItem.Set(i)
					a.PreviewSlide.Set(0)
				})
			}
		})

		ui.Row().Style(style.SectionHeader, s.BorderWidth(1, 0, 1, 0), s.BorderColor(style.BorderCol)).Children(func() {
			ui.Text("LIBRARY").Style(style.HeaderLabel)
			ui.Spacer()
			for _, tab := range []string{"Songs", "Scriptures", "Media"} {
				t := tab
				ui.Button(t).Style(s.Padding(2, 6)).OnClick(func() {
					a.LibraryTab.Set(t)
				})
			}
		})

		ui.Column().Style(s.Width(s.Fill), s.Height(150), s.Padding(10), s.Gap(8)).Children(func() {
			ui.TextInput(a.SearchQuery).Placeholder("Search library...").Style(s.Width(s.Fill))
			ui.Text(func() string {
				return "Browsing " + a.LibraryTab.Get()
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
	})
}
