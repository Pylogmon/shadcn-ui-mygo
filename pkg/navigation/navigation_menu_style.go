package navigation

import (
	mygostyle "github.com/egoist/mygo/style"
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

func styleNavigationTrigger(trigger ui.Element, tokens func() *theme.Tokens, appearance func() navigationMenuStyle, hasPanel bool) {
	scale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) })
	trigger.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		t, s := tokens(), appearance()
		font := s.font * scale
		contentHeight := font * s.line
		if hasPanel {
			contentHeight = max(12, contentHeight)
		}
		return mygostyle.Of(mygostyle.Height(contentHeight+2*s.triggerY), mygostyle.Padding(0, s.triggerX, 0, s.triggerX),
			mygostyle.Gap(4), mygostyle.Radius(t.Radius*s.triggerRadius), mygostyle.FontSize(font), mygostyle.LineHeight(s.line),
			mygostyle.FontWeight(500), mygostyle.TextColor(t.Foreground),
			mygostyle.FocusVisible(mygostyle.Shadow(mygostyle.BoxShadow{Spread: s.ring, Color: t.FocusRingColor().Alpha(s.ringAlpha)})))
	})).FocusRing(false)
	trigger.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if trigger.FocusVisible() && !p.Disabled() {
			t := tokens()
			p.Border(r, t.FocusRingColor(), 1, t.Radius*appearance().triggerRadius)
		}
	})
}
