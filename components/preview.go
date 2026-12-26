package components

import (
	"lightworship/style"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func buttonPreview(a *App) ui.Element {
	return ui.Row().Style(style.SectionHeader).Children(func() {
		ui.Text(func() string {
			return "PREVIEW — " + a.Schedule[a.SelectedItem.Get()].Title
		}).Style(style.HeaderLabel)
		ui.Spacer()
		ui.Button("Send to Live →").OnClick(a.GoLive)
	})
}

func previewList(a *App) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(12), s.Gap(10)).Children(func() {
		for slot := 0; slot < len(a.Schedule[a.SelectedItem.Get()].Slides); slot++ {
			sIdx := slot
			ui.Box().Role(ui.RoleButton).Focusable().Style(style.CardStyle).OnClick(func() {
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
					}).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(style.AccentCol))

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
}

func (a *App) PreviewPane() ui.Element {
	return ui.Column().Style(
		s.Grow(44),
		s.MinWidth(300),
		s.Height(s.Fill),
		s.Background(style.BgPanel),
		s.Radius(10),
		s.BorderWidth(1, 1, 1, 1),
		s.BorderColor(style.BorderCol),
	).Children(func() {
		buttonPreview(a)
		previewList(a)
	})
}
