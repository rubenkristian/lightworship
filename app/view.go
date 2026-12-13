package app

import (
	"lightworship/components"
	"lightworship/style"

	s "github.com/egoist/mygo/style"

	"github.com/egoist/mygo/ui"
)

func (a *App) ModeToggle(label, mode string) {
	active := ui.NewSignal(false)
	ui.Effect(func() {
		active.Set(a.OutputMode.Get() == mode)
	})
	ui.Toggle(active, label).OnChange(func() {
		if active.Get() {
			a.OutputMode.Set(mode)
		} else if a.OutputMode.Get() == mode {
			a.OutputMode.Set("LIVE")
		}
	})
}

func (a *App) View() {
	ui.Column().Style(style.RootStyle).Children(func() {
		// 1. MODERN TOP TOOLBAR
		ui.Row().Style(style.BarStyle).DragWindow().Children(func() {
			ui.Text("lightworship").Style(s.FontSize(14), s.FontWeight(s.Bold))
			ui.Text("• Sunday Service").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

			ui.Spacer()

			ui.PrimaryButton("▶ Go Live").OnClick(func() {
				a.GoLive()
				if a.LiveWin == nil {
					a.ToggleProjector()
				}
			})
			ui.Button("Screen").OnClick(a.ToggleProjector)

			ui.ToggleGroup(func() {
				a.ModeToggle("Clear", "CLEAR")
				a.ModeToggle("Logo", "LOGO")
				a.ModeToggle("Black", "BLACK")
			})

			ui.Spacer()

			ui.Button("—").Style(style.WinBtn).OnClick(func() { a.Win.Minimize() })
			ui.Button("□").Style(style.WinBtn).OnClick(func() {
				if a.Win.IsMaximized() {
					a.Win.Unmaximize()
				} else {
					a.Win.Maximize()
				}
			})
			ui.Button("✕").Style(style.WinBtn).OnClick(func() { a.Win.Close() })
		})

		// 2. RESPONSIVE 3-COLUMN WORKSPACE
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Padding(8), s.Gap(8)).Children(func() {
			components.EditorPane(a)
			components.PreviewPane(a)
			components.LivePane(a)
		})
	})
}
