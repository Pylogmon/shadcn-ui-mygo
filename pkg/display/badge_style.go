package display

import "github.com/pylogmon/shadcn-ui-mygo/pkg/theme"

type badgeStyle struct {
	height, radiusScale, border  float32
	paddingX, paddingY, iconSide float32
	font, line, gap, icon        float32
	weight                       int
	outlineFill, darkOutlineFill float32
	textOnly                     bool
}

func badgeStyleOf(style theme.Style) badgeStyle {
	s := badgeStyle{
		height: 20, radiusScale: 2.6, border: 1, paddingX: 8, paddingY: 2, iconSide: 6,
		font: 12, line: 4.0 / 3, gap: 4, icon: 12, weight: 500,
	}
	switch style.Normalized() {
	case theme.StyleLyra:
		s.radiusScale = 0
	case theme.StyleMaia:
		s.outlineFill, s.darkOutlineFill = .3, .3
	case theme.StyleMira:
		s.radiusScale, s.font, s.line, s.icon = -1, 10, 1.5, 10
		s.outlineFill, s.darkOutlineFill = .2, .3
	case theme.StyleLuma:
		s.radiusScale = 2.2
	case theme.StyleRhea:
		s.radiusScale = 1.8
	case theme.StyleSera:
		s = badgeStyle{font: 10, line: 1.5, gap: 6, icon: 12, weight: 600, textOnly: true}
	}
	return s
}

func (s badgeStyle) radius(themeRadius float32) float32 {
	if s.radiusScale < 0 {
		return 999
	}
	return themeRadius * s.radiusScale
}
