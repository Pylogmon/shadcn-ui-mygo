package display

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func resizableGripRadius(t *theme.Tokens) float32 {
	switch t.Style.Normalized() {
	case theme.StyleLyra, theme.StyleSera:
		return 0
	default:
		return t.RadiusLG()
	}
}

func drawResizableSeparator(p *ui.Painter, bounds ui.Rect, t *theme.Tokens, gripRadius float32, vertical, withHandle, focused bool) {
	x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
	line := ui.Rect{X: x - .5, Y: bounds.Y, W: 1, H: bounds.H}
	grip := ui.Rect{X: x - 2, Y: y - 12, W: 4, H: 24}
	if vertical {
		line = ui.Rect{X: bounds.X, Y: y - .5, W: bounds.W, H: 1}
		grip = ui.Rect{X: x - 12, Y: y - 2, W: 24, H: 4}
	}
	if focused {
		// Put the 1-DIP ring around the line so that it tracks the painted
		// separator independently of the larger native pointer target.
		p.Shadow(line, 0, 0, 0, 0, 1, t.FocusRingColor())
	}
	p.Fill(line, t.Border, 0)
	if withHandle {
		p.Fill(grip, t.Border, gripRadius)
	}
}
