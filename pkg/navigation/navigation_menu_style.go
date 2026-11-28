package navigation

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type navigationMenuStyle struct {
	font, line                        float32
	triggerX, triggerY, triggerRadius float32
	ring, ringAlpha                   float32
	linkPad, linkRadius, icon, gap    float32
	contentPad, contentEnd            float32
	indicatorRadius                   float32
}

func navigationMenuStyleOf(style theme.Style) navigationMenuStyle {
	s := navigationMenuStyle{
		font: 14, line: 20.0 / 14, triggerX: 16, triggerY: 8, triggerRadius: .8, ring: 3, ringAlpha: .5,
		linkPad: 8, linkRadius: .6, icon: 16, gap: 6, contentPad: 8, contentEnd: 10, indicatorRadius: .6,
	}
	switch style.Normalized() {
	case theme.StyleNova:
		s.triggerX, s.triggerY, s.triggerRadius, s.linkRadius, s.gap = 10, 6, 1, .8, 8
		s.contentPad, s.contentEnd = 4, 4
	case theme.StyleLyra:
		s.font, s.line, s.triggerX, s.triggerY, s.triggerRadius, s.ring = 12, 4.0/3, 10, 6, 0, 1
		s.linkRadius, s.gap, s.contentPad, s.contentEnd = 0, 8, 4, 4
		s.indicatorRadius = 0
	case theme.StyleMira:
		s.font, s.line, s.triggerX, s.triggerY, s.triggerRadius, s.ring, s.ringAlpha = 12, 1.625, 10, 6, 1, 2, .3
		s.linkRadius, s.contentPad, s.contentEnd = .8, 6, 6
	case theme.StyleMaia:
		s.triggerX, s.triggerY, s.triggerRadius, s.linkPad, s.linkRadius = 18, 10, 1.8, 12, 1.4
		s.contentPad, s.contentEnd = 10, 12
	case theme.StyleLuma:
		s.triggerX, s.triggerY, s.triggerRadius, s.ringAlpha = 18, 10, 2.2, .3
		s.linkPad, s.linkRadius, s.contentPad, s.contentEnd = 12, 1.8, 10, 12
	case theme.StyleRhea:
		s.triggerX, s.triggerY, s.triggerRadius, s.ringAlpha = 10, 6, 1.8, .3
		s.linkRadius, s.gap, s.contentPad, s.contentEnd = 1.4, 8, 6, 6
	case theme.StyleSera:
		s.triggerX, s.triggerY, s.triggerRadius, s.ring, s.ringAlpha = 18, 10, 0, 2, .3
		s.linkPad, s.linkRadius, s.icon, s.contentPad, s.contentEnd = 12, 0, 14, 10, 12
		s.indicatorRadius = 0
	}
	return s
}

func (s navigationMenuStyle) applyTrigger(c *ui.Context, trigger ui.Element, hasPanel bool) {
	t := theme.TokensOf(c)
	font := theme.ControlFontSize(c, s.font, 0)
	contentHeight := font * s.line
	if hasPanel {
		contentHeight = max(12, contentHeight)
	}
	radius := t.Radius * s.triggerRadius
	trigger.Height(contentHeight + 2*s.triggerY).PaddingX(s.triggerX).Gap(4).Radius(radius).
		FontSize(font).LineHeight(s.line).FontWeight(500).TextColor(t.Foreground).FocusRing(false)
	if trigger.FocusVisible() && !trigger.IsDisabled() {
		trigger.Shadow(0, 0, 0, s.ring, t.Ring.Alpha(s.ringAlpha)).
			DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, t.Ring, radius, 1) })
	}
}
