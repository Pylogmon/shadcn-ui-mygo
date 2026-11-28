package conversation

import "github.com/pylogmon/shadcn-ui-mygo/pkg/theme"

type traceStyle struct {
	font, line, icon, gap             float32
	radius, focusRing, focusAlpha     float32
	panelTop, panelLeft, panelPadding float32
	panelLine                         float32
}

func traceStyleOf(preset theme.Style) traceStyle {
	s := traceStyle{
		font: 14, line: 20.0 / 14, icon: 16, gap: 8, radius: .8, focusRing: 3, focusAlpha: .5,
		panelTop: 8, panelLeft: 7, panelPadding: 16, panelLine: 1.625,
	}
	switch preset.Normalized() {
	case theme.StyleMaia:
		s.gap, s.radius, s.panelTop = 12, 1, 10
	case theme.StyleLuma:
		s.gap, s.radius, s.panelTop, s.focusAlpha = 12, 1, 10, .3
	case theme.StyleRhea:
		s.radius, s.focusAlpha = 1, .3
	case theme.StyleLyra:
		s.font, s.line, s.icon, s.radius, s.focusRing = 12, 4.0/3, 14, 0, 1
		s.panelLeft, s.panelPadding = 6, 15
	case theme.StyleMira:
		s.font, s.line, s.icon, s.gap = 12, 1.625, 14, 6
		s.radius, s.focusRing, s.focusAlpha = .6, 2, .3
		s.panelTop, s.panelLeft, s.panelPadding, s.panelLine = 6, 6, 15, 0
	case theme.StyleSera:
		s.gap, s.radius, s.focusRing, s.focusAlpha, s.panelTop = 12, 0, 2, .3, 12
	}
	return s
}

const tracePanelBottomMargin = 4
