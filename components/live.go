package components

import (
	"lightworship/style"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func actionBar(a *App) ui.Element {
	return ui.Row().Style(style.SectionHeader).Children(func() {
		ui.Text(func() string {
			return "LIVE [" + a.OutputMode.Get() + "]"
		}).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(style.LiveCol))
		ui.Spacer()

		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Button("◀").OnClick(func() {
				curr := a.LiveSlide.Get()
				if curr > 0 {
					a.SyncLiveSlide(a.LiveItem.Get(), curr-1)
				}
			})
			ui.Button("▶").OnClick(func() {
				curr := a.LiveSlide.Get()
				max := len(a.Schedule[a.LiveItem.Get()].Slides) - 1
				if curr < max {
					a.SyncLiveSlide(a.LiveItem.Get(), curr+1)
				}
			})
		})
	})
}

func (a *App) LivePane() ui.Element {
	return ui.Column().Style(
		s.Grow(34),
		s.MinWidth(280),
		s.MaxWidth(460),
		s.Height(s.Fill),
		s.Background(style.BgPanel),
		s.Radius(10),
		s.BorderWidth(1, 1, 1, 1),
		s.BorderColor(style.BorderCol),
	).Children(func() {
		actionBar(a)

		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(12), s.Gap(10)).Children(func() {
			// 16:9 Live Monitor
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(165),
				s.Padding(14),
				s.Radius(8),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(style.BgScreen),
				s.BorderWidth(2, 2, 2, 2),
				s.BorderColor(style.LiveCol),
			).Children(func() {
				ui.Text(func() string {
					switch a.OutputMode.Get() {
					case "BLACK":
						return "[BLACK SCREEN]"
					case "CLEAR":
						return ""
					case "LOGO":
						return "✝ LIGHTWORSHIP"
					default:
						return a.LiveText.Get()
					}
				}).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
			})

			// Clickable Live Lyrics Deck
			ui.Text("LIVE SLIDES (Click to project)").Style(style.HeaderLabel)
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Gap(6)).Children(func() {
				for slot := 0; slot < 3; slot++ {
					sIdx := slot
					ui.Box().Role(ui.RoleButton).Focusable().Style(style.CardStyle, s.Padding(8, 10)).OnClick(func() {
						a.SyncLiveSlide(a.LiveItem.Get(), sIdx)
					}).Children(func() {
						ui.Text(func() string {
							slides := a.Schedule[a.LiveItem.Get()].Slides
							if sIdx >= len(slides) {
								return ""
							}
							prefix := slides[sIdx].Label + ": "
							if a.LiveSlide.Get() == sIdx && a.OutputMode.Get() == "LIVE" {
								prefix = "🔴 " + prefix
							}
							return prefix + slides[sIdx].Text
						}).Style(s.FontSize(12))
					})
				}
			})

			// Real-time Live Text Editor
			ui.Text("QUICK LIVE EDIT").Style(style.HeaderLabel)
			ui.TextArea(a.LiveText).
				Placeholder("Edit live lyrics on the fly...").
				Style(s.Width(s.Fill), s.Height(76)).
				OnChange(func() {
					itemIdx := a.LiveItem.Get()
					slideIdx := a.LiveSlide.Get()
					if itemIdx < len(a.Schedule) && slideIdx < len(a.Schedule[itemIdx].Slides) {
						a.Schedule[itemIdx].Slides[slideIdx].Text = a.LiveText.Get()
					}
					a.OutputMode.Set("LIVE")
				})
		})
	})
}
