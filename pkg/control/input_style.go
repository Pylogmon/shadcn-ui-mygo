package control

import (
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type inputStyle struct {
	height, paddingX, paddingY, textareaPaddingY                float32
	radius, textareaRadius, groupRadius, blockGroupRadius       float32
	background, darkBackground, ringWidth, ringAlpha            float32
	addonInlineX, addonBlockX, addonBlockY, addonFont, addonGap float32
	transparentBorder, underline, disabledFill, shadow          bool
	duration                                                    time.Duration
}

var inputStyles = map[theme.Style]inputStyle{
	theme.StyleVega: {height: 36, paddingX: 10, paddingY: 4, textareaPaddingY: 8,
		radius: .8, textareaRadius: .8, groupRadius: .8, blockGroupRadius: .8, darkBackground: .3, ringWidth: 3, ringAlpha: .5,
		addonInlineX: 8, addonBlockX: 10, addonBlockY: 8, addonFont: 14, addonGap: 8, shadow: true},
	theme.StyleNova: {height: 32, paddingX: 10, paddingY: 4, textareaPaddingY: 8,
		radius: 1, textareaRadius: 1, groupRadius: 1, blockGroupRadius: 1, darkBackground: .3, ringWidth: 3, ringAlpha: .5,
		addonInlineX: 8, addonBlockX: 10, addonBlockY: 8, addonFont: 14, addonGap: 8, disabledFill: true},
	theme.StyleMaia: {height: 36, paddingX: 12, paddingY: 4, textareaPaddingY: 12,
		radius: 2.6, textareaRadius: 1.4, groupRadius: 2.6, blockGroupRadius: 1.8, background: .3, darkBackground: .3, ringWidth: 3, ringAlpha: .5,
		addonInlineX: 12, addonBlockX: 12, addonBlockY: 12, addonFont: 14, addonGap: 8},
	theme.StyleLyra: {height: 32, paddingX: 10, paddingY: 4, textareaPaddingY: 8,
		darkBackground: .3, ringWidth: 1, ringAlpha: .5,
		addonInlineX: 8, addonBlockX: 10, addonBlockY: 8, addonFont: 12, addonGap: 8, disabledFill: true},
	theme.StyleMira: {height: 28, paddingX: 8, paddingY: 2, textareaPaddingY: 8,
		radius: .8, textareaRadius: .8, groupRadius: .8, blockGroupRadius: .8, background: .2, darkBackground: .3, ringWidth: 2, ringAlpha: .3,
		addonInlineX: 8, addonBlockX: 8, addonBlockY: 8, addonFont: 12, addonGap: 4},
	theme.StyleLuma: {height: 36, paddingX: 12, paddingY: 4, textareaPaddingY: 12,
		radius: 2.2, textareaRadius: 1.8, groupRadius: 2.6, blockGroupRadius: 2.2, background: .5, darkBackground: .5, ringWidth: 3, ringAlpha: .3,
		addonInlineX: 12, addonBlockX: 12, addonBlockY: 12, addonFont: 14, addonGap: 8, transparentBorder: true},
	theme.StyleRhea: {height: 32, paddingX: 10, paddingY: 4, textareaPaddingY: 8,
		radius: 1.8, textareaRadius: 1.8, groupRadius: 1.8, blockGroupRadius: 1.8, background: .5, darkBackground: .5, ringWidth: 3, ringAlpha: .3,
		addonInlineX: 8, addonBlockX: 10, addonBlockY: 8, addonFont: 14, addonGap: 8, transparentBorder: true, duration: 200 * time.Millisecond},
	theme.StyleSera: {height: 40, paddingY: 4, textareaPaddingY: 12,
		addonBlockY: 12, addonFont: 14, addonGap: 8, underline: true},
}

type inputStyleMetrics struct{ height, paddingY, font, line, radius float32 }

func (s inputStyle) metrics(style theme.Style, p InputProps, multiline bool, width float32, fontSize func(float32) float32) inputStyleMetrics {
	font, line := inputReferenceFont(p.Size, width), inputLineHeight(p.Size)
	if p.Size == DefaultSize {
		switch {
		case style == theme.StyleLyra:
			font, line = 12, 4.0/3
		case style == theme.StyleMira && width >= 768:
			font, line = 12, 1.625
		case style == theme.StyleMira:
			font, line = 14, 20.0/14
		case style != theme.StyleVega && width >= 768:
			line = 20.0 / 14
		}
	}
	edge := float32(2)
	if s.underline {
		edge = 1
	}
	height, paddingY := s.height, s.paddingY
	if p.Size != DefaultSize {
		height, _ = metrics(p.Size)
		if p.Size == ExtraSmall || p.Size == IconExtraSmall {
			paddingY = min(paddingY, 2)
		}
	}
	// Keep the reference height on compact profiles by leaving the native
	// line room before adding vertical padding. Scaled text can grow the field.
	paddingY = min(paddingY, max(0, (height-font*line-edge)/2))
	font = fontSize(font)
	if multiline {
		return inputStyleMetrics{height: max(64, font*line+2*s.textareaPaddingY+edge), paddingY: s.textareaPaddingY, font: font, line: line, radius: s.textareaRadius}
	}
	return inputStyleMetrics{height: max(height, font*line+2*paddingY+edge), paddingY: paddingY, font: font, line: line, radius: s.radius}
}

func (s inputStyle) paint(e ui.Element, t *theme.Tokens, focused, invalid func() bool, disabled bool) {
	e.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		return s.paintAttrs(t, focused != nil && focused(), invalid(), disabled)
	})).FocusRing(false)
	e.Style(motion.Feedback(inputTransitionSpec(s.duration)))
}

func (s inputStyle) paintAttrs(t *theme.Tokens, focused, invalid, disabled bool) mygostyle.Attr {
	bg := s.background
	if t.Dark {
		bg = s.darkBackground
	}
	if disabled && s.disabledFill {
		bg = .5
		if t.Dark {
			bg = .8
		}
	}
	borderWidth := mygostyle.BorderWidth(1)
	if s.underline {
		borderWidth = mygostyle.BorderWidth(0, 0, 1, 0)
	}
	border := t.Input
	if s.transparentBorder {
		border = mygostyle.Transparent
	}
	shadow := mygostyle.BoxShadow{}
	if s.shadow {
		shadow = mygostyle.BoxShadow{Y: 1, Blur: 2, Color: mygostyle.RGB(0, 0, 0).Alpha(.05)}
	}
	if invalid {
		border = t.Destructive
		ring := t.Destructive.Alpha(.2)
		if t.Dark {
			border, ring = border.Alpha(.5), t.Destructive.Alpha(.4)
		}
		if s.ringWidth > 0 {
			shadow = mygostyle.BoxShadow{Spread: s.ringWidth, Color: ring}
		}
	} else if focused && !t.DisableFocusRings {
		border = t.Ring
		if s.ringWidth > 0 {
			shadow = mygostyle.BoxShadow{Spread: s.ringWidth, Color: t.Ring.Alpha(s.ringAlpha)}
		}
	}
	return mygostyle.Of(mygostyle.Background(t.Input.Alpha(bg)), borderWidth, mygostyle.BorderColor(border), mygostyle.Shadow(shadow))
}

func inputTransition(e ui.Element, tokens func() *theme.Tokens) {
	reduced := motion.ReducedSource()
	e.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		if reduced() {
			return ui.Animate(nil)
		}
		transition := inputTransitionSpec(inputStyles[tokens().Style.Normalized()].duration)
		return ui.Animate(&transition)
	}))
}

func inputTransitionSpec(duration time.Duration) ui.Transition {
	transition := motion.Transition()
	if duration > 0 {
		transition.Animation.Duration = duration
	}
	return transition
}

func inputGroupButtonMetrics(t *theme.Tokens, size Size, m buttonStyleSize, radius float32) (buttonStyleSize, float32) {
	style := t.Style.Normalized()
	if style == theme.StyleVega {
		switch size {
		case IconSmall, Icon, IconLarge:
			return m, radius
		case IconExtraSmall:
			return m, max(0, t.Radius-5)
		default:
			m.padding, m.leading = 6, 6
			return m, max(0, t.Radius-5)
		}
	}
	switch size {
	case Icon, IconLarge:
		return m, radius
	case IconSmall:
		if style == theme.StyleMira || style == theme.StyleLyra {
			m.height = 28
		} else {
			m.height = 32
		}
		return m, radius
	case IconExtraSmall:
		m.height = 24
	case ExtraSmall:
		m.height, m.gap, m.padding, m.icon = 24, 4, 6, 14
		m.leading = m.padding
		if style == theme.StyleMira {
			m.height, m.padding, m.leading, m.icon = 20, 4, 4, 12
		}
	default:
		m.padding, m.leading = 6, 6
	}
	switch style {
	case theme.StyleNova:
		radius = t.Radius - 3
	case theme.StyleLyra, theme.StyleSera:
		radius = 0
	case theme.StyleMira:
		if size == ExtraSmall {
			radius = t.RadiusSM() - 2
		}
	case theme.StyleLuma, theme.StyleRhea:
		radius = t.RadiusXL()
	}
	return m, max(0, radius)
}
