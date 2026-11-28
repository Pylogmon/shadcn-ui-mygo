package conversation

import "github.com/pylogmon/shadcn-ui-mygo/pkg/theme"

type bubbleStyle struct {
	x, y, font, radius, focusRing, focusAlpha           float32
	reactionX, reactionFont, reactionLine, reactionRing float32
	squareReaction                                      bool
}

func bubbleStyleOf(preset theme.Style) bubbleStyle {
	style := bubbleStyle{
		x: 12, y: 8, font: 14, radius: 1.4, focusRing: 3, focusAlpha: .5,
		reactionX: 6, reactionFont: 14, reactionLine: 20.0 / 14, reactionRing: 3,
	}
	switch preset.Normalized() {
	case theme.StyleMaia:
		style.x, style.y, style.radius = 14, 10, 2.2
	case theme.StyleLuma:
		style.x, style.y, style.radius, style.focusAlpha = 14, 10, 2.2, .3
	case theme.StyleRhea:
		style.y, style.radius, style.focusAlpha = 10, 2.2, .3
	case theme.StyleLyra:
		style.x, style.font, style.radius, style.focusRing = 10, 12, 0, 1
		style.reactionFont, style.reactionLine, style.reactionRing, style.squareReaction = 12, 4.0/3, 2, true
	case theme.StyleMira:
		style.x, style.y, style.font, style.radius, style.focusRing, style.focusAlpha = 10, 6, 12, 1, 2, .3
		style.reactionFont, style.reactionLine, style.reactionRing = 12, 4.0/3, 2
	case theme.StyleSera:
		style.x, style.y, style.radius, style.focusRing, style.focusAlpha = 16, 12, 0, 2, .3
		style.reactionX, style.squareReaction = 8, true
	}
	return style
}
