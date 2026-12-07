package control

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const sliderFullRadius = -1

type sliderStyle struct {
	trackSize, trackRadius, trackAlpha   float32
	thumbLength, thumbCross, thumbRadius float32
	hitSlop, ringWidth, ringAlpha        float32
	border, primaryBorder, primaryFill   bool
	shadow, raised, activeRing           bool
	ringDuration                         time.Duration
}

func (look sliderStyle) thumbAttributes(tokens theme.Tokens, vertical, dragging, keyboardRing, reduced bool) s.Attr {
	width, height := look.thumbLength, look.thumbCross
	if vertical {
		width, height = height, width
	}
	fill := s.RGB(255, 255, 255)
	if look.primaryFill {
		fill = tokens.Primary
	}
	attrs := []s.Attr{
		s.Width(width), s.Height(height), s.Translate(-width/2, -height/2), s.Background(fill),
		s.Radius(sliderCorner(look.thumbRadius, tokens.Radius, min(width, height))),
	}
	if look.border {
		border := tokens.Ring
		if look.primaryBorder {
			border = tokens.Primary
		}
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(border))
	}
	if look.raised {
		attrs = append(attrs, s.Shadow(s.BoxShadow{Y: 4, Blur: 6, Spread: -1, Color: s.RGBA(0, 0, 0, .1)},
			s.BoxShadow{Y: 2, Blur: 4, Spread: -2, Color: s.RGBA(0, 0, 0, .1)},
			s.BoxShadow{Spread: 1, Color: s.RGBA(0, 0, 0, .1)}))
	} else if look.shadow {
		attrs = append(attrs, s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, .05)}))
	}
	var transition *ui.Transition
	if look.ringWidth > 0 {
		ring := s.Shadow(s.BoxShadow{Spread: look.ringWidth, Color: tokens.Ring.Alpha(look.ringAlpha)})
		attrs = append(attrs, s.Hover(ring))
		if keyboardRing && !tokens.DisableFocusRings {
			attrs = append(attrs, s.FocusVisible(ring))
		}
		if look.activeRing && dragging {
			attrs = append(attrs, ring)
		}
		if look.ringDuration > 0 && !reduced {
			transition = &ui.Transition{Animation: ui.Animation{Duration: look.ringDuration, Ease: ui.CubicBezier(.4, 0, .2, 1)}, Shadow: true}
		}
	}
	return s.Of(append(attrs, ui.Animate(transition))...)
}

func sliderStyleOf(style theme.Style) sliderStyle {
	s := sliderStyle{
		trackSize: 6, trackRadius: sliderFullRadius,
		thumbLength: 16, thumbCross: 16, thumbRadius: sliderFullRadius,
		ringWidth: 4, ringAlpha: .5, border: true, primaryBorder: true, shadow: true, ringDuration: motion.Normal,
	}
	switch style.Normalized() {
	case theme.StyleNova, theme.StyleLyra, theme.StyleMira:
		s.trackSize, s.thumbLength, s.thumbCross = 4, 12, 12
		s.hitSlop, s.ringWidth, s.primaryBorder, s.shadow, s.activeRing = 8, 3, false, false, true
		if style == theme.StyleLyra {
			s.trackRadius, s.thumbRadius, s.ringWidth = 0, 0, 1
		} else if style == theme.StyleMira {
			s.trackRadius, s.thumbRadius, s.ringWidth, s.ringAlpha = .8, .8, 2, .3
		}
	case theme.StyleMaia:
		s.trackSize, s.trackRadius, s.thumbRadius, s.ringDuration = 12, 2.6, 2.6, 0
	case theme.StyleLuma, theme.StyleRhea:
		s.trackSize, s.trackAlpha, s.ringAlpha = 8, .9, .3
		s.border, s.primaryBorder, s.raised = false, false, true
		if style == theme.StyleLuma {
			s.thumbLength = 24
		} else {
			s.trackSize, s.trackRadius, s.thumbRadius, s.ringDuration = 4, 1.8, 1.8, 200*time.Millisecond
		}
	case theme.StyleSera:
		s.trackSize, s.trackRadius, s.trackAlpha = 2, 0, .5
		s.thumbLength, s.thumbCross, s.thumbRadius = 12, 12, 0
		s.ringWidth, s.ringAlpha, s.ringDuration = 2, .3, 0
		s.border, s.primaryBorder, s.shadow, s.primaryFill = false, false, false, true
	}
	return s
}

func sliderCorner(scale, base, size float32) float32 {
	if scale == sliderFullRadius {
		return size / 2
	}
	return min(base*scale, size/2)
}

func (s sliderStyle) grabLimit(across, radius float32) float32 {
	across = max(across, -across)
	along := s.thumbLength / 2
	halfCross := s.thumbCross / 2
	if s.hitSlop > 0 {
		if across > halfCross+s.hitSlop {
			return -1
		}
		along += s.hitSlop
	} else if across > halfCross {
		return -1
	} else if corner := across - (halfCross - radius); corner > 0 {
		along += float32(math.Sqrt(float64(max(0, radius*radius-corner*corner)))) - radius
	}
	return along * along
}
