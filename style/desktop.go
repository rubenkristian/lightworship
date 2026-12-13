package style

import s "github.com/egoist/mygo/style"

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

	RootStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(bgApp))
	BarStyle  = s.Of(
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
	WinBtn = s.Of(s.Width(30), s.Height(30), s.Padding(0), s.Radius(6))
)
