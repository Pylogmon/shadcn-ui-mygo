package display

import (
	mygostyle "github.com/egoist/mygo/style"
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

func cardSurface(tokens func() *theme.Tokens) ui.Element {
	scale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) })
	return ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.BorderWidth(1),
		mygostyle.Dynamic(func() mygostyle.Attr { return cardStyleAttrs(tokens(), scale) }))
}

func cardStyleAttrs(t *theme.Tokens, scale float32) mygostyle.Attr {
	s := cardStyleOf(t.Style)
	alpha := s.ringAlpha
	if t.Dark {
		alpha = s.darkRingAlpha
	}
	attrs := []mygostyle.Attr{mygostyle.Radius(s.corner(t)), mygostyle.Background(t.Card), mygostyle.TextColor(t.CardForeground),
		mygostyle.FontSize(s.bodyFont * scale), mygostyle.LineHeight(s.bodyLine), mygostyle.BorderColor(t.Foreground.Alpha(alpha))}
	switch s.shadow {
	case cardExtraSmallShadow:
		attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{Y: 1, Blur: 2, Color: mygostyle.RGBA(0, 0, 0, .05)}))
	case cardSmallShadow:
		attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{Y: 1, Blur: 3, Color: mygostyle.RGBA(0, 0, 0, .1)}, mygostyle.BoxShadow{Y: 1, Blur: 2, Spread: -1, Color: mygostyle.RGBA(0, 0, 0, .1)}))
	case cardMediumShadow:
		attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{Y: 4, Blur: 6, Spread: -1, Color: mygostyle.RGBA(0, 0, 0, .1)}, mygostyle.BoxShadow{Y: 2, Blur: 4, Spread: -2, Color: mygostyle.RGBA(0, 0, 0, .1)}))
	}
	return mygostyle.Of(attrs...)
}
