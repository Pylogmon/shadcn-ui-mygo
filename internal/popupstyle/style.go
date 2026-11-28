package popupstyle

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type Kind uint8

const (
	Popover Kind = iota + 1
	HoverCard
	NavigationMenu
)

type Style struct {
	Padding, Gap, Radius, Ring, DarkRing float32
	Font, Line                           float32
	HoverWidth                           int
	Shadow                               int
	HeaderGap, TitleFont, TitleLine      float32
	TitleWeight                          int
	TitleUppercase                       bool
	DescriptionLine, DescriptionTop      float32
}

func Of(t *theme.Tokens, kind Kind) Style {
	if kind == NavigationMenu {
		return navigationMenu(t.Style)
	}
	s := Style{
		Padding: 16, Gap: 16, Radius: .8, Ring: .1, DarkRing: .1, Font: 14, Line: 20.0 / 14,
		HoverWidth: 256, Shadow: 1, HeaderGap: 4, TitleFont: 14, TitleLine: 20.0 / 14,
		TitleWeight: 500, DescriptionLine: 20.0 / 14,
	}
	preset := t.Style.Normalized()
	switch preset {
	case theme.StyleNova:
		s.Padding, s.Gap, s.Radius, s.HeaderGap = 10, 10, 1, 2
	case theme.StyleLyra, theme.StyleMira:
		s.Padding, s.Radius, s.Font, s.Line, s.DescriptionLine = 10, 1, 12, 16.0/12, 16.0/12
		if preset == theme.StyleLyra {
			s.Gap, s.Radius, s.DescriptionLine = 10, 0, 1.625
		} else {
			s.HoverWidth = 288
		}
	case theme.StyleMaia, theme.StyleLuma, theme.StyleRhea:
		s.Radius, s.Ring, s.Shadow, s.HoverWidth = 2.2, .05, 2, 288
		s.TitleFont, s.TitleLine = 16, 1.5
		if preset == theme.StyleMaia {
			s.Radius, s.DarkRing, s.Shadow = 1.8, .05, 3
		}
	case theme.StyleSera:
		s.Radius, s.HoverWidth = 0, 288
		s.TitleFont, s.TitleLine, s.TitleWeight, s.TitleUppercase = 12, 16.0/12, 600, true
		s.DescriptionLine, s.DescriptionTop = 1.625, 2
	}
	if kind == HoverCard {
		s.Gap = 8
		switch preset {
		case theme.StyleVega:
			s.Radius = 1
		case theme.StyleLyra, theme.StyleMira:
			s.Line = 1.625
		}
	}
	return s
}

func navigationMenu(preset theme.Style) Style {
	s := Style{Radius: 1, Ring: .1, DarkRing: .1, Font: 14, Line: 20.0 / 14}
	switch preset {
	case theme.StyleLyra:
		s.Radius, s.Font, s.Line = 0, 12, 4.0/3
	case theme.StyleMira:
		s.Radius, s.Font, s.Line = 1.4, 12, 1.625
	case theme.StyleMaia:
		s.Radius, s.Ring, s.DarkRing = 1.8, .05, .05
	case theme.StyleLuma, theme.StyleRhea:
		s.Radius, s.Ring, s.Shadow = 2.2, .05, 2
	case theme.StyleSera:
		s.Radius, s.Shadow = 0, 1
	}
	return s
}

func (s Style) Apply(panel ui.Element, t *theme.Tokens, padding, font float32) {
	radius := t.Radius * s.Radius
	alpha := s.Ring
	if t.Dark {
		alpha = s.DarkRing
	}
	ring := t.Foreground.Alpha(alpha)
	panel.Column().Padding(padding).Gap(s.Gap).Radius(radius).Background(t.Popover).
		TextColor(t.PopoverForeground).FontSize(font).LineHeight(s.Line).
		DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, ring, radius, 1) })
	switch s.Shadow {
	case 0:
		panel.Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, .1)).Shadow(0, 1, 2, -1, ui.RGBA(0, 0, 0, .1))
	case 3:
		panel.Shadow(0, 25, 50, -12, ui.RGBA(0, 0, 0, .25))
	case 2:
		panel.Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, .1)).Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, .1))
	default:
		panel.Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, .1)).Shadow(0, 2, 4, -2, ui.RGBA(0, 0, 0, .1))
	}
}
