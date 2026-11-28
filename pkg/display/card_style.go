package display

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type cardShadow uint8

const (
	cardNoShadow cardShadow = iota
	cardExtraSmallShadow
	cardSmallShadow
	cardMediumShadow
)

type cardStyle struct {
	spacing, smallSpacing, headerGap            float32
	radius, radiusCap, ringAlpha, darkRingAlpha float32
	bodyFont, bodyLine, descriptionLine         float32
	titleFont, smallTitleFont, titleLine        float32
	titleWeight                                 int
	uppercase, fittedFooter, mutedFooter        bool
	shadow                                      cardShadow
}

func cardStyleOf(style theme.Style) cardStyle {
	s := cardStyle{
		spacing: 24, smallSpacing: 16, headerGap: 4,
		radius: 1.4, ringAlpha: .1, darkRingAlpha: .1,
		bodyFont: 14, bodyLine: 20.0 / 14, descriptionLine: 20.0 / 14,
		titleFont: 16, smallTitleFont: 14, titleLine: 1.5, titleWeight: 500, shadow: cardExtraSmallShadow,
	}
	switch style.Normalized() {
	case theme.StyleNova:
		s.spacing, s.smallSpacing = 16, 12
		s.titleLine, s.fittedFooter, s.mutedFooter, s.shadow = 1.375, true, true, cardNoShadow
	case theme.StyleLyra, theme.StyleMira:
		s.spacing, s.smallSpacing = 16, 12
		s.bodyFont, s.bodyLine, s.descriptionLine = 12, 1.625, 1.625
		s.titleFont, s.smallTitleFont, s.titleLine, s.shadow = 14, 14, 20.0/14, cardNoShadow
		s.radius = 1
		if style == theme.StyleLyra {
			s.radius, s.fittedFooter = 0, true
		}
	case theme.StyleMaia:
		s.radius, s.smallTitleFont, s.headerGap, s.shadow = 1.8, 16, 8, cardNoShadow
	case theme.StyleLuma:
		s.radius, s.smallTitleFont, s.headerGap, s.ringAlpha, s.shadow = 2.6, 16, 6, .05, cardMediumShadow
	case theme.StyleRhea:
		s.spacing, s.radius, s.radiusCap = 20, 2.6, 24
		s.smallTitleFont, s.headerGap, s.ringAlpha, s.shadow = 16, 6, .05, cardSmallShadow
	case theme.StyleSera:
		s.spacing, s.smallSpacing, s.radius, s.headerGap = 32, 20, 0, 6
		s.titleFont, s.smallTitleFont, s.titleLine, s.titleWeight, s.uppercase = 18, 18, 28.0/18, 600, true
		s.descriptionLine, s.ringAlpha, s.darkRingAlpha, s.shadow = 1.625, .05, .05, cardSmallShadow
	}
	return s
}

func (s cardStyle) corner(t *theme.Tokens) float32 {
	radius := t.Radius * s.radius
	if s.radiusCap > 0 {
		return min(radius, s.radiusCap)
	}
	return radius
}

func (s cardStyle) surface(c *ui.Context, t *theme.Tokens) ui.Element {
	alpha := s.ringAlpha
	if t.Dark {
		alpha = s.darkRingAlpha
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Radius(s.corner(t)).Background(t.Card).TextColor(t.CardForeground).
		FontSize(theme.ControlFontSize(c, s.bodyFont, 0)).LineHeight(s.bodyLine).Border(1, t.Foreground.Alpha(alpha))
	switch s.shadow {
	case cardExtraSmallShadow:
		root.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, .05))
	case cardSmallShadow:
		root.Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, .1)).Shadow(0, 1, 2, -1, ui.RGBA(0, 0, 0, .1))
	case cardMediumShadow:
		root.Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, .1)).Shadow(0, 2, 4, -2, ui.RGBA(0, 0, 0, .1))
	}
	return root
}
