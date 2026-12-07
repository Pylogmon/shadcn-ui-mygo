package desktop

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Base Menubar composes DropdownMenuContent, including its closed utilities.
type menuMotionKind uint8

const (
	menuMotionNone menuMotionKind = iota
	menuMotionPopup
	menuMotionBar
)

// Vega uses the same fade, scale and entry slide on these popup surfaces.
const popupMotionDuration = 100 * time.Millisecond

var popupMotionEase = ui.CubicBezier(.25, .1, .25, 1)

type popupSide uint8

const (
	popupSideUnknown popupSide = iota
	popupSideBottom
	popupSideTop
	popupSideLeft
	popupSideRight
)

type popupAttachment struct {
	side        popupSide
	x, y        float32
	originKnown bool
}

// Base UI uses a fake zero-size arrow even when no arrow is rendered. Its
// cross-axis origin points at the anchor center, clamped by arrowPadding; its
// main-axis origin is beyond the facing edge by the actual gap. Only separated
// rectangles prove a side. Overlap is explicitly unknown: no requested side
// is substituted for a compositor's unobservable collision decision.
func popupActualAttachment(anchor, content ui.Rect, padding float32) popupAttachment {
	a := popupAttachment{x: .5, y: .5}
	for _, v := range []float32{anchor.X, anchor.Y, anchor.W, anchor.H, content.X, content.Y, content.W, content.H} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return a
		}
	}
	if anchor.W < 0 || anchor.H < 0 || content.W <= 0 || content.H <= 0 {
		return a
	}
	// Diagonal disjoint rectangles can be explained by two sides. They do
	// not prove which placement the native compositor selected.
	sides := []popupSide{}
	if content.Y >= anchor.Y+anchor.H {
		sides = append(sides, popupSideBottom)
	}
	if content.Y+content.H <= anchor.Y {
		sides = append(sides, popupSideTop)
	}
	if content.X+content.W <= anchor.X {
		sides = append(sides, popupSideLeft)
	}
	if content.X >= anchor.X+anchor.W {
		sides = append(sides, popupSideRight)
	}
	if len(sides) != 1 {
		return a
	}
	return popupAttachmentForSide(anchor, content, sides[0], padding)
}

func (e *entry) observedAttachment(padding float32) popupAttachment {
	geometry, ok := e.surface.(GeometrySurface)
	if !ok {
		return popupAttachment{x: .5, y: .5}
	}
	anchor, content, known := geometry.Geometry()
	if !known {
		return popupAttachment{x: .5, y: .5}
	}
	attachment := popupActualAttachment(anchor, content, padding)
	if !attachment.originKnown || e.alignmentShift == (ui.Point{}) {
		return attachment
	}
	// The shifted rectangle proves the native side. Project the arrow or
	// animation origin back toward the actual trigger or cursor point.
	anchor.X -= e.alignmentShift.X
	anchor.Y -= e.alignmentShift.Y
	return popupAttachmentForSide(anchor, content, attachment.side, padding)
}

func menuPointAttachment(anchor, content ui.Rect, placement mygo.Placement) popupAttachment {
	observed := popupActualAttachment(anchor, content, 0)
	if observed.originKnown || anchor.W != 0 || anchor.H != 0 || content.W <= 0 || content.H <= 0 {
		return observed
	}
	// A point exactly at a window corner touches two sides. MyGo can flip
	// within the requested axis, so use that axis and the observed edge.
	if (anchor.X != content.X && anchor.X != content.X+content.W) ||
		(anchor.Y != content.Y && anchor.Y != content.Y+content.H) {
		return observed
	}
	var side popupSide
	switch placement {
	case mygo.PlacementLeftStart, mygo.PlacementLeft, mygo.PlacementLeftEnd,
		mygo.PlacementRightStart, mygo.PlacementRight, mygo.PlacementRightEnd:
		side = popupSideLeft
		if anchor.X == content.X {
			side = popupSideRight
		}
	case mygo.PlacementTopStart, mygo.PlacementTop, mygo.PlacementTopEnd,
		mygo.PlacementBottomStart, mygo.PlacementBottom, mygo.PlacementBottomEnd:
		side = popupSideTop
		if anchor.Y == content.Y {
			side = popupSideBottom
		}
	default:
		return observed
	}
	return popupAttachmentForSide(anchor, content, side, 0)
}

func popupAttachmentForSide(anchor, content ui.Rect, side popupSide, padding float32) popupAttachment {
	a := popupAttachment{side: side, x: .5, y: .5}
	if side == popupSideUnknown || content.W <= 0 || content.H <= 0 {
		return a
	}
	if a.side == popupSideBottom || a.side == popupSideTop {
		if a.side == popupSideBottom {
			a.y = (anchor.Y + anchor.H - content.Y) / content.H
		} else {
			a.y = (anchor.Y - content.Y) / content.H
		}
		pad := min(padding, content.W/2-1)
		a.x = max(pad, min(content.W-pad, anchor.X+anchor.W/2-content.X)) / content.W
	} else {
		if a.side == popupSideRight {
			a.x = (anchor.X + anchor.W - content.X) / content.W
		} else {
			a.x = (anchor.X - content.X) / content.W
		}
		pad := min(padding, content.H/2-1)
		a.y = max(pad, min(content.H-pad, anchor.Y+anchor.H/2-content.Y)) / content.H
	}
	a.originKnown = true
	return a
}

type popupPose struct{ opacity, scale, x, y float32 }

var popupPoseShown = popupPose{opacity: 1, scale: 1}

func popupPoseHidden(a popupAttachment, enter bool) popupPose {
	p := popupPose{scale: .95}
	if enter {
		switch a.side {
		case popupSideBottom:
			p.y = -8
		case popupSideTop:
			p.y = 8
		case popupSideLeft:
			p.x = 8
		case popupSideRight:
			p.x = -8
		}
	}
	return p
}

type menuFrame struct {
	active    bool
	direction func() ui.Direction
}

var menuFrames sync.Map // map[*ui.Context]menuFrame

func menuFrameOf() menuFrame {
	if value, ok := menuFrames.Load(ui.Current()); ok {
		return value.(menuFrame)
	}
	return menuFrame{}
}

func withMenuFrame(value menuFrame, build func()) {
	c := ui.Current()
	previous, nested := menuFrames.Swap(c, value)
	defer func() {
		if nested {
			menuFrames.Store(c, previous)
		} else {
			menuFrames.Delete(c)
		}
	}()
	build()
}

type menuPanelKey string
