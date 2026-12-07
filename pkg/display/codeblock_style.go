package display

import (
	"github.com/egoist/mygo/style"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type codeBlockDimensions struct {
	padding, actionOffset, radius, titleSize float32
}

type codeBlockStyle struct {
	regular, small         codeBlockDimensions
	focusWidth, focusAlpha float32
	mutedSurface           bool
}

func codeBlockStyleOf(preset theme.Style) codeBlockStyle {
	s := codeBlockStyle{
		regular:    codeBlockDimensions{padding: 16, actionOffset: 12, radius: 1, titleSize: 14},
		small:      codeBlockDimensions{padding: 12, actionOffset: 8, radius: 1, titleSize: 12},
		focusWidth: 3, focusAlpha: .5,
	}
	switch preset.Normalized() {
	case theme.StyleNova:
		s.regular.padding, s.regular.actionOffset = 12, 8
		s.small.padding, s.small.actionOffset = 10, 6
	case theme.StyleMaia:
		s.regular.radius = 1.4
	case theme.StyleLyra, theme.StyleMira:
		s.regular = codeBlockDimensions{padding: 12, actionOffset: 8, radius: .8, titleSize: 12}
		s.small = codeBlockDimensions{padding: 8, actionOffset: 6, radius: .8, titleSize: 12}
		s.focusWidth, s.focusAlpha = 2, .3
		if preset == theme.StyleLyra {
			s.regular.radius, s.small.radius, s.focusWidth, s.focusAlpha = 0, 0, 1, .5
		}
	case theme.StyleLuma, theme.StyleRhea:
		s.regular.radius, s.small.radius, s.focusAlpha, s.mutedSurface = 1.8, 1.4, .3, true
		if preset == theme.StyleLuma {
			s.regular.padding, s.regular.actionOffset = 20, 16
		}
	case theme.StyleSera:
		s.regular.radius, s.small.radius, s.focusWidth, s.focusAlpha = 0, 0, 2, .3
	}
	return s
}

func (s codeBlockStyle) dimensions(size CodeBlockSize) codeBlockDimensions {
	if size == CodeBlockSmall {
		return s.small
	}
	return s.regular
}

func (s codeBlockStyle) surface(t *theme.Tokens, variant CodeBlockVariant) (fill, edge style.Color) {
	if s.mutedSurface {
		alpha := codeBlockTintAlpha(t)
		if variant == CodeBlockDestructive {
			return t.Destructive.Alpha(alpha), t.Destructive.Alpha(alpha + .1)
		}
		return t.Muted, t.Foreground.Alpha(alpha)
	}
	if variant == CodeBlockDestructive {
		if t.Dark {
			return style.Transparent, t.Destructive.Alpha(.4)
		}
		return style.Transparent, t.Destructive.Alpha(.3)
	}
	if t.Dark {
		fill = t.Input.Alpha(.3)
	}
	return fill, t.Input
}

func codeBlockTintAlpha(t *theme.Tokens) float32 {
	if t.Dark {
		return .1
	}
	return .05
}
