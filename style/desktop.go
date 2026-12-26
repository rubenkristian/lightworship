package style

import s "github.com/egoist/mygo/style"

var (
	// Modern dark slate palette
	BgApp     = s.Hex("#090b10")
	BgPanel   = s.Hex("#11141d")
	BgHeader  = s.Hex("#161a26")
	BgCard    = s.Hex("#1b202e")
	BgScreen  = s.Hex("#040507")
	BorderCol = s.Hex("#242a3d")
	AccentCol = s.Hex("#3b82f6")
	LiveCol   = s.Hex("#ef4444")

	RootStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(BgApp))
	BarStyle  = s.Of(
		s.Width(s.Fill),
		s.Height(48),
		s.Padding(0, 14),
		s.Align(s.Center),
		s.Gap(10),
		s.Background(BgHeader),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(BorderCol),
	)
	SectionHeader = s.Of(
		s.Width(s.Fill),
		s.Height(36),
		s.Padding(0, 14),
		s.Align(s.Center),
		s.Background(BgHeader),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(BorderCol),
		s.Radius(10, 10, 0, 0),
	)
	SectionFooter = s.Of(
		s.Width(s.Fill),
		s.Height(36),
		s.Padding(0, 14),
		s.Align(s.Center),
		s.Background(BgHeader),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(BorderCol),
		s.Radius(0, 0, 10, 10),
	)
	HeaderLabel = s.Of(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
	CardStyle   = s.Of(
		s.Width(s.Fill),
		s.Padding(12),
		s.Background(BgCard),
		s.Radius(8),
		s.BorderWidth(1, 1, 1, 1),
		s.BorderColor(BorderCol),
	)
	WinBtn = s.Of(s.Width(30), s.Height(30), s.Padding(0), s.Radius(6))
)
