package control

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type choiceRing struct{ width, alpha float32 }

type choiceCorner uint8

const (
	choiceRound choiceCorner = iota
	choiceRound2XL
	choiceSquare
)

func (corner choiceCorner) radius(t *theme.Tokens) float32 {
	switch corner {
	case choiceRound2XL:
		return t.Radius * 1.8
	case choiceSquare:
		return 0
	default:
		return 999
	}
}

type choiceMarkStyle struct {
	size, background, darkBackground float32
	ring                             choiceRing
	transparentBorder, shadow        bool
}

type switchSizeMetrics struct{ width, height, thumbWidth, thumbHeight float32 }

type switchStyle struct {
	regular, small                          switchSizeMetrics
	borderWidth, background, darkBackground float32
	// The source translates the thumb by its own width plus this adjustment.
	uncheckedOffset, checkedAdjustment float32
	checkedBorder                      bool
	uncheckedBorderAlpha               float32
	corner                             choiceCorner
	ring                               choiceRing
	trackShadow, thumbShadow           bool
}

type choiceStyle struct {
	checkbox, radio    choiceMarkStyle
	checkboxRadius     float32
	radioCorner        choiceCorner
	radioGap, radioDot float32
	darkRadioDot       float32
	radioForeground    bool
	switchTrack        switchStyle
}

func choiceStyleOf(profile theme.Style) choiceStyle {
	standardRing := choiceRing{3, .5}
	mark := choiceMarkStyle{size: 16, darkBackground: .3, ring: standardRing}
	style := choiceStyle{
		checkbox: mark, checkboxRadius: 4,
		radio: mark, radioGap: 12, radioDot: 8, darkRadioDot: 8,
		switchTrack: switchStyle{
			regular: switchSizeMetrics{32, 18.4, 16, 16}, small: switchSizeMetrics{24, 14, 12, 12},
			borderWidth: 1, background: 1, darkBackground: .8, checkedAdjustment: -2, ring: standardRing,
		},
	}
	switch profile.Normalized() {
	case theme.StyleVega:
		style.checkbox.shadow, style.switchTrack.trackShadow = true, true
	case theme.StyleNova:
		style.radioGap = 8
	case theme.StyleMaia:
		style.checkboxRadius = 6
	case theme.StyleLyra:
		style.checkboxRadius, style.radioGap = 0, 8
		style.checkbox.ring, style.switchTrack.ring = choiceRing{1, .5}, choiceRing{1, .5}
	case theme.StyleMira:
		style.checkbox.ring, style.switchTrack.ring = choiceRing{2, .3}, choiceRing{2, .3}
		style.switchTrack.regular = switchSizeMetrics{28, 16.6, 14, 14}
	case theme.StyleLuma, theme.StyleRhea:
		style.checkboxRadius, style.darkRadioDot = 5, 10
		surface := choiceMarkStyle{size: 16, background: .9, darkBackground: .9, ring: choiceRing{3, .3}, transparentBorder: true}
		style.checkbox, style.radio = surface, surface
		style.switchTrack = switchStyle{
			regular: switchSizeMetrics{44, 20, 24, 16}, small: switchSizeMetrics{28, 16, 16, 12},
			borderWidth: 2, background: .9, darkBackground: .9, checkedAdjustment: -8,
			checkedBorder: true, ring: surface.ring, thumbShadow: true,
		}
		if profile == theme.StyleRhea {
			style.radioCorner, style.switchTrack.corner = choiceRound2XL, choiceRound2XL
			style.switchTrack.regular = switchSizeMetrics{32, 20, 16, 16}
			style.switchTrack.small = switchSizeMetrics{24, 16, 12, 12}
			style.switchTrack.checkedAdjustment = -4
		}
	case theme.StyleSera:
		surface := choiceMarkStyle{size: 18, ring: choiceRing{2, .3}}
		style.checkbox, style.radio = surface, surface
		style.checkboxRadius, style.radioForeground = 0, true
		style.switchTrack = switchStyle{
			regular: switchSizeMetrics{33, 18, 14, 14}, small: switchSizeMetrics{25, 14, 10, 10},
			borderWidth: 1, background: 1, darkBackground: 1, uncheckedOffset: 1, checkedAdjustment: 2,
			checkedBorder: true, uncheckedBorderAlpha: .5, corner: choiceSquare, ring: surface.ring,
		}
	}
	return style
}

func choiceInvalidBorder(t *theme.Tokens) mygostyle.Color {
	if t.Dark {
		return t.Destructive.Alpha(.5)
	}
	return t.Destructive
}

func (r choiceRing) attrs(t *theme.Tokens, width float32, border, invalidBorder mygostyle.Color, focused, invalid, shadow bool) mygostyle.Attr {
	attrs := []mygostyle.Attr{mygostyle.BorderWidth(width)}
	switch {
	case invalid:
		border = invalidBorder
		alpha := float32(.2)
		if t.Dark {
			alpha = .4
		}
		attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{Spread: r.width, Color: t.Destructive.Alpha(alpha)}))
	case focused && !t.DisableFocusRings:
		border = t.Ring
		attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{Spread: r.width, Color: t.Ring.Alpha(r.alpha)}))
	case shadow:
		attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{Y: 1, Blur: 2, Color: mygostyle.RGBA(0, 0, 0, .05)}))
	}
	return mygostyle.Of(append(attrs, mygostyle.BorderColor(border))...)
}

func (s choiceMarkStyle) attrs(t *theme.Tokens, checked, focused, invalid bool, checkedFill, checkedBorder mygostyle.Color) mygostyle.Attr {
	fill, border := t.Input.Alpha(s.background), t.Input
	if t.Dark {
		fill = t.Input.Alpha(s.darkBackground)
	}
	if s.transparentBorder {
		border = mygostyle.Transparent
	}
	invalidBorder := choiceInvalidBorder(t)
	if checked {
		fill, border = checkedFill, checkedBorder
		if !t.Dark && checkedBorder.A != 0 {
			invalidBorder = checkedBorder
		}
	}
	return mygostyle.Of(mygostyle.Background(fill), s.ring.attrs(t, 1, border, invalidBorder, focused, invalid, s.shadow))
}
