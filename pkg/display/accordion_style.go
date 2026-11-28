package display

import "github.com/pylogmon/shadcn-ui-mygo/pkg/theme"

type accordionStyle struct {
	rootRadius, triggerRadius         float32
	x, y, panelX, panelBottom, gap    float32
	font, line, icon, ring, ringAlpha float32
	weight                            int
}

func accordionStyleOf(style theme.Style) accordionStyle {
	s := accordionStyle{
		triggerRadius: .8, y: 16, panelBottom: 16, gap: 16,
		font: 14, line: 20.0 / 14, icon: 16, ring: 3, ringAlpha: .5, weight: 500,
	}
	switch style.Normalized() {
	case theme.StyleNova:
		s.triggerRadius, s.y, s.panelBottom = 1, 10, 10
	case theme.StyleLyra:
		s.triggerRadius, s.y, s.panelBottom, s.font, s.line, s.ring = 0, 10, 10, 12, 4.0/3, 1
	case theme.StyleMira, theme.StyleMaia, theme.StyleLuma, theme.StyleRhea:
		s.rootRadius, s.triggerRadius, s.x, s.panelX, s.gap, s.ring, s.ringAlpha = 1.8, 0, 16, 16, 24, 0, 0
		if style == theme.StyleMira {
			s.rootRadius, s.x, s.y, s.panelX, s.font, s.line = .8, 8, 8, 8, 12, 1.625
		}
	case theme.StyleSera:
		s.triggerRadius, s.gap, s.icon, s.ring, s.ringAlpha, s.weight = 0, 24, 14, 2, .3, 600
	}
	return s
}
