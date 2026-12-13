package components

import (
	"lightworship/app"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func PreviewPane(a *app.App) ui.Element {
	return ui.Column().Style(
		s.Grow(44),
		s.MinWidth(300),
		s.Height(s.Fill),
		s.Background(bgPanel),
		s.Radius(10),
		s.BorderWidth(1, 1, 1, 1),
		s.BorderColor(borderCol),
	).Children(func() {
		ui.Row().Style(sectionHeader).Children(func() {
			ui.Text(func() string {
				return "PREVIEW — " + a.Schedule[a.SelectedItem.Get()].Title
			}).Style(headerLabel)
			ui.Spacer()
			ui.Button("Send to Live →").OnClick(a.GoLive)
		})

		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(12), s.Gap(10)).Children(func() {
			for slot := 0; slot < 4; slot++ {
				sIdx := slot
				ui.Box().Role(ui.RoleButton).Focusable().Style(cardStyle).OnClick(func() {
					slides := a.Schedule[a.SelectedItem.Get()].Slides
					if sIdx < len(slides) {
						a.PreviewSlide.Set(sIdx)
					}
				}).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text(func() string {
							slides := a.Schedule[a.SelectedItem.Get()].Slides
							if sIdx >= len(slides) {
								return ""
							}
							if a.PreviewSlide.Get() == sIdx {
								return "● " + slides[sIdx].Label + " (Staged)"
							}
							return slides[sIdx].Label
						}).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(accentCol))

						ui.Text(func() string {
							slides := a.Schedule[a.SelectedItem.Get()].Slides
							if sIdx >= len(slides) {
								return ""
							}
							return slides[sIdx].Text
						}).Style(s.FontSize(13))
					})
				})
			}
		})
	})
}
