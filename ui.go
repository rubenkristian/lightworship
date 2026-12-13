package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	// Modern dark slate palette
	bgApp     = s.Hex("#090b10")
	bgPanel   = s.Hex("#11141d")
	bgHeader  = s.Hex("#161a26")
	bgCard    = s.Hex("#1b202e")
	bgScreen  = s.Hex("#040507")
	borderCol = s.Hex("#242a3d")
	accentCol = s.Hex("#3b82f6")
	liveCol   = s.Hex("#ef4444")

	rootStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(bgApp))
	barStyle  = s.Of(
		s.Width(s.Fill),
		s.Height(48),
		s.Padding(0, 14),
		s.Align(s.Center),
		s.Gap(10),
		s.Background(bgHeader),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(borderCol),
	)
	sectionHeader = s.Of(
		s.Width(s.Fill),
		s.Height(36),
		s.Padding(0, 14),
		s.Align(s.Center),
		s.Background(bgHeader),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(borderCol),
	)
	headerLabel = s.Of(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
	cardStyle   = s.Of(
		s.Width(s.Fill),
		s.Padding(12),
		s.Background(bgCard),
		s.Radius(8),
		s.BorderWidth(1, 1, 1, 1),
		s.BorderColor(borderCol),
	)
	winBtn = s.Of(s.Width(30), s.Height(30), s.Padding(0), s.Radius(6))
)

func (a *app) modeToggle(label, mode string) {
	active := ui.NewSignal(false)
	ui.Effect(func() {
		active.Set(a.outputMode.Get() == mode)
	})
	ui.Toggle(active, label).OnChange(func() {
		if active.Get() {
			a.outputMode.Set(mode)
		} else if a.outputMode.Get() == mode {
			a.outputMode.Set("LIVE")
		}
	})
}

func (a *app) view() {
	ui.Column().Style(rootStyle).Children(func() {
		// 1. MODERN TOP TOOLBAR
		ui.Row().Style(barStyle).DragWindow().Children(func() {
			ui.Text("lightworship").Style(s.FontSize(14), s.FontWeight(s.Bold))
			ui.Text("• Sunday Service").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

			ui.Spacer()

			ui.PrimaryButton("▶ Go Live").OnClick(func() {
				a.goLive()
				if a.liveWin == nil {
					a.toggleProjector()
				}
			})
			ui.Button("Screen").OnClick(a.toggleProjector)

			ui.ToggleGroup(func() {
				a.modeToggle("Clear", "CLEAR")
				a.modeToggle("Logo", "LOGO")
				a.modeToggle("Black", "BLACK")
			})

			ui.Spacer()

			ui.Button("—").Style(winBtn).OnClick(func() { a.win.Minimize() })
			ui.Button("□").Style(winBtn).OnClick(func() {
				if a.win.IsMaximized() {
					a.win.Unmaximize()
				} else {
					a.win.Maximize()
				}
			})
			ui.Button("✕").Style(winBtn).OnClick(func() { a.win.Close() })
		})

		// 2. RESPONSIVE 3-COLUMN WORKSPACE
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Padding(8), s.Gap(8)).Children(func() {
			// LEFT PANE: Schedule + Library
			ui.Column().Style(
				s.Grow(22),
				s.MinWidth(220),
				s.MaxWidth(320),
				s.Height(s.Fill),
				s.Background(bgPanel),
				s.Radius(10),
				s.BorderWidth(1, 1, 1, 1),
				s.BorderColor(borderCol),
			).Children(func() {
				ui.Row().Style(sectionHeader).Children(func() {
					ui.Text("SCHEDULE").Style(headerLabel)
					ui.Spacer()
					ui.Textf("%d items", len(a.schedule)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})

				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(10), s.Gap(6)).Children(func() {
					for idx, item := range a.schedule {
						i := idx
						it := item
						ui.Button(it.Title).Style(s.Width(s.Fill)).OnClick(func() {
							a.selectedItem.Set(i)
							a.previewSlide.Set(0)
						})
					}
				})

				ui.Row().Style(sectionHeader, s.BorderWidth(1, 0, 1, 0), s.BorderColor(borderCol)).Children(func() {
					ui.Text("LIBRARY").Style(headerLabel)
					ui.Spacer()
					for _, tab := range []string{"Songs", "Scriptures", "Media"} {
						t := tab
						ui.Button(t).Style(s.Padding(2, 6)).OnClick(func() {
							a.libraryTab.Set(t)
						})
					}
				})

				ui.Column().Style(s.Width(s.Fill), s.Height(150), s.Padding(10), s.Gap(8)).Children(func() {
					ui.TextInput(a.searchQuery).Placeholder("Search library...").Style(s.Width(s.Fill))
					ui.Text(func() string {
						return "Browsing " + a.libraryTab.Get()
					}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
			})

			// CENTER PANE: Preview / Slide Staging
			ui.Column().Style(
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
						return "PREVIEW — " + a.schedule[a.selectedItem.Get()].Title
					}).Style(headerLabel)
					ui.Spacer()
					ui.Button("Send to Live →").OnClick(a.goLive)
				})

				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(12), s.Gap(10)).Children(func() {
					for slot := 0; slot < 4; slot++ {
						sIdx := slot
						ui.Box().Role(ui.RoleButton).Focusable().Style(cardStyle).OnClick(func() {
							slides := a.schedule[a.selectedItem.Get()].Slides
							if sIdx < len(slides) {
								a.previewSlide.Set(sIdx)
							}
						}).Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
								ui.Text(func() string {
									slides := a.schedule[a.selectedItem.Get()].Slides
									if sIdx >= len(slides) {
										return ""
									}
									if a.previewSlide.Get() == sIdx {
										return "● " + slides[sIdx].Label + " (Staged)"
									}
									return slides[sIdx].Label
								}).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(accentCol))

								ui.Text(func() string {
									slides := a.schedule[a.selectedItem.Get()].Slides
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

			// RIGHT PANE: Live Monitor + Clickable Live Lyrics + Live Editor
			ui.Column().Style(
				s.Grow(34),
				s.MinWidth(280),
				s.MaxWidth(460),
				s.Height(s.Fill),
				s.Background(bgPanel),
				s.Radius(10),
				s.BorderWidth(1, 1, 1, 1),
				s.BorderColor(borderCol),
			).Children(func() {
				ui.Row().Style(sectionHeader).Children(func() {
					ui.Text(func() string {
						return "LIVE [" + a.outputMode.Get() + "]"
					}).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(liveCol))
					ui.Spacer()
					ui.Button("◀").OnClick(func() {
						curr := a.liveSlide.Get()
						if curr > 0 {
							a.syncLiveSlide(a.liveItem.Get(), curr-1)
						}
					})
					ui.Button("▶").OnClick(func() {
						curr := a.liveSlide.Get()
						max := len(a.schedule[a.liveItem.Get()].Slides) - 1
						if curr < max {
							a.syncLiveSlide(a.liveItem.Get(), curr+1)
						}
					})
				})

				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(12), s.Gap(10)).Children(func() {
					// 16:9 Live Monitor
					ui.Column().Style(
						s.Width(s.Fill),
						s.Height(165),
						s.Padding(14),
						s.Radius(8),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Background(bgScreen),
						s.BorderWidth(2, 2, 2, 2),
						s.BorderColor(liveCol),
					).Children(func() {
						ui.Text(func() string {
							switch a.outputMode.Get() {
							case "BLACK":
								return "[BLACK SCREEN]"
							case "CLEAR":
								return "[TEXT CLEARED]"
							case "LOGO":
								return "✝ LIGHTWORSHIP"
							default:
								return a.liveText.Get()
							}
						}).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
					})

					// Clickable Live Lyrics Deck
					ui.Text("LIVE SLIDES (Click to project)").Style(headerLabel)
					ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Gap(6)).Children(func() {
						for slot := 0; slot < 3; slot++ {
							sIdx := slot
							ui.Box().Role(ui.RoleButton).Focusable().Style(cardStyle, s.Padding(8, 10)).OnClick(func() {
								a.syncLiveSlide(a.liveItem.Get(), sIdx)
							}).Children(func() {
								ui.Text(func() string {
									slides := a.schedule[a.liveItem.Get()].Slides
									if sIdx >= len(slides) {
										return ""
									}
									prefix := slides[sIdx].Label + ": "
									if a.liveSlide.Get() == sIdx && a.outputMode.Get() == "LIVE" {
										prefix = "🔴 " + prefix
									}
									return prefix + slides[sIdx].Text
								}).Style(s.FontSize(12))
							})
						}
					})

					// Real-time Live Text Editor
					ui.Text("QUICK LIVE EDIT").Style(headerLabel)
					ui.TextArea(a.liveText).
						Placeholder("Edit live lyrics on the fly...").
						Style(s.Width(s.Fill), s.Height(76)).
						OnChange(func() {
							itemIdx := a.liveItem.Get()
							slideIdx := a.liveSlide.Get()
							if itemIdx < len(a.schedule) && slideIdx < len(a.schedule[itemIdx].Slides) {
								a.schedule[itemIdx].Slides[slideIdx].Text = a.liveText.Get()
							}
							a.outputMode.Set("LIVE")
						})
				})
			})
		})
	})
}
