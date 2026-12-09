package popupstyle

import (
	"github.com/egoist/mygo/style"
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
	panel.Style(s.Attributes(t, padding, font)).
		DrawOver(func(p *ui.Painter, r ui.Rect) { p.Border(r, ring, 1, radius) })
}

func (s Style) Attributes(t *theme.Tokens, padding, font float32) style.Attr {
	base := style.Of(style.Direction(style.Vertical), style.Padding(padding), style.Gap(s.Gap), style.Radius(t.Radius*s.Radius), style.Background(t.Popover), style.TextColor(t.PopoverForeground), style.FontSize(font), style.LineHeight(s.Line))
	return style.Of(base, shadowAttrs(s.Shadow))
}

func shadowAttrs(size int) style.Attr {
	switch size {
	case 0:
		return style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.RGBA(0, 0, 0, .1)}, style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: -1, Color: style.RGBA(0, 0, 0, .1)})
	case 3:
		return style.Shadow(style.BoxShadow{X: 0, Y: 25, Blur: 50, Spread: -12, Color: style.RGBA(0, 0, 0, .25)})
	case 2:
		return style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: style.RGBA(0, 0, 0, .1)}, style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: style.RGBA(0, 0, 0, .1)})
	default:
		return style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -1, Color: style.RGBA(0, 0, 0, .1)}, style.BoxShadow{X: 0, Y: 2, Blur: 4, Spread: -2, Color: style.RGBA(0, 0, 0, .1)})
	}
}
