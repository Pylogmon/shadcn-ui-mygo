package overlay

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

const baseToastTravel = 500 * time.Millisecond

var baseToastEase = ui.CubicBezier(.22, 1, .36, 1)
var toastCSSEase = ui.CubicBezier(.25, .1, .25, 1)

type toastStackRow struct {
	distance float32
	index    int
	back     bool
	limited  bool
	// Expanded distance remains available for a horizontal swipe exit.
	expandedDistance float32
}

func toastStackRows(entries []toastRenderEntry, limit int, gap float32, expanded, base bool) ([]toastStackRow, float32, float32) {
	rows := make([]toastStackRow, len(entries))
	frontHeight := entries[0].entry.height
	if base && !entries[0].entry.closing.IsZero() {
		// The closing front row no longer publishes a shared height.
		frontHeight = 0
	}
	var total, nextDistance float32
	index := 0
	for i, item := range entries {
		e := item.entry
		ending := base && !e.closing.IsZero()
		rowIndex, limited := index, index >= limit
		if ending {
			rowIndex, limited = i, e.baseLimited
		}
		if !ending && e.options.Layout == ToastLayoutBase {
			e.baseLimited = limited
		}
		row := toastStackRow{
			index: rowIndex, limited: limited, back: !expanded && rowIndex > 0,
			expandedDistance: nextDistance + float32(rowIndex)*gap,
		}
		row.distance = row.expandedDistance
		if !expanded {
			row.distance = float32(rowIndex) * gap
		}
		rows[i] = row
		if !ending {
			if !limited {
				if expanded {
					total = row.distance + e.height
				} else {
					height := frontHeight
					if height == 0 {
						height = e.height
					}
					total = max(total, row.distance+height)
				}
			}
			index++
			nextDistance += e.height
		}
	}
	return rows, frontHeight, total
}

type baseToastMotionKey struct{}
type baseToastGapKey struct{ id uint64 }
type baseToastValue uint8

const (
	baseToastHeight baseToastValue = iota
	baseToastOpacity
	baseToastContentOpacity
)

type baseToastTransform struct {
	x, y, xPercent, yPercent, scale float32
}

type baseToastMotion struct {
	from, target  baseToastTransform
	heldPose      baseToastTransform
	lastDrag      ui.Point
	started       time.Time
	held, closing bool
}

func (m *baseToastMotion) pose(c *ui.Context, target, entrance baseToastTransform, drag ui.Point, held, closing bool) baseToastTransform {
	now := c.Now()
	if m.started.IsZero() {
		m.from, m.target, m.started = entrance, target, now
	}
	reduced := motion.Reduced(c)
	if reduced {
		m.from, m.target = target, target
	}
	progress := min(1, float32(now.Sub(m.started))/float32(baseToastTravel))
	t := baseToastEase(progress)
	between := func(from, to float32) float32 { return from + (to-from)*t }
	current := baseToastTransform{
		x: between(m.from.x, m.target.x), y: between(m.from.y, m.target.y),
		xPercent: between(m.from.xPercent, m.target.xPercent), yPercent: between(m.from.yPercent, m.target.yPercent),
		scale: between(m.from.scale, m.target.scale),
	}
	if held && (!m.held || reduced) {
		m.heldPose = current
	}
	if (held || m.held) && !reduced {
		current = m.heldPose
	}
	if closing && !m.closing && !reduced {
		current.x += m.lastDrag.X
		current.y += m.lastDrag.Y
	}
	if !held && (m.target != target || closing != m.closing || m.held) {
		m.from, m.target, m.started = current, target, now
		progress = 0
	}
	m.held, m.closing, m.lastDrag = held, closing, drag
	if !held && progress < 1 && m.from != m.target {
		c.AnimationFrame()
	}
	current.x += drag.X
	current.y += drag.Y
	return current
}

func placeBaseToast(c *ui.Context, root ui.Element, entry *toastEntry, row toastStackRow, top bool, frontHeight float32) (baseToastTransform, float32) {
	sign := float32(1)
	if top {
		sign = -1
		root.Top(0).TransformOrigin(.5, 0)
	} else {
		root.Bottom(0).TransformOrigin(.5, 1)
	}
	height := entry.height
	to := baseToastTransform{y: -row.distance * sign, scale: 1}
	if row.back {
		if frontHeight > 0 {
			height = frontHeight
		}
		to.scale = max(0, 1-.1*float32(row.index))
		to.y -= (1 - to.scale) * height * sign
	}
	if entry.baseMeasured || row.back {
		height = root.AnimateWith(baseToastHeight, height, 150*time.Millisecond, toastCSSEase)
		root.Height(height)
	}
	root.Clip()
	entrance := baseToastTransform{yPercent: 150 * sign, scale: 1}
	closing := !entry.closing.IsZero()
	drag := entry.drag
	if closing {
		switch entry.swipeDirection {
		case ToastSwipeLeft, ToastSwipeRight:
			to = baseToastTransform{x: drag.X, xPercent: 150, y: drag.Y - row.expandedDistance*sign, scale: 1}
			if entry.swipeDirection == ToastSwipeLeft {
				to.xPercent = -150
			}
		case ToastSwipeTop, ToastSwipeBottom:
			to = baseToastTransform{y: drag.Y, yPercent: 150, scale: 1}
			if entry.swipeDirection == ToastSwipeTop {
				to.yPercent = -150
			}
		default:
			if !row.limited {
				to = entrance
			}
		}
		drag = ui.Point{}
	}
	m := ui.Local(root, baseToastMotionKey{}, func() baseToastMotion { return baseToastMotion{} })
	pose := m.pose(c, to, entrance, drag, entry.swiping || entry.swipeExit && !closing, closing)
	root.Scale(pose.scale, pose.scale).Translate(pose.x, pose.y).TranslatePercent(pose.xPercent, pose.yPercent)
	root.Opacity(root.AnimateWith(baseToastOpacity, baseToastAlpha(row.limited), baseToastTravel, toastCSSEase))
	return pose, height
}

// Extend the card toward the preceding row, with one DIP of overlap so
// there is no seam while the pointer travels between the two surfaces.
func baseToastHoverBridge(c *ui.Context, id uint64, gap, height float32, top bool, pose baseToastTransform, release func()) {
	bridge := ui.Box(c.Key(baseToastGapKey{id})).Absolute().Left(0).Right(0).Height(gap + 1).ZIndex(-1).AccessHidden(true)
	if top {
		bridge.Top(-gap).TransformOrigin(.5, 1)
	} else {
		bridge.Bottom(-gap).TransformOrigin(.5, 0)
	}
	bridge.Scale(pose.scale, pose.scale).Translate(pose.x, pose.y+height*pose.yPercent/100)
	bridge.HandleInput(func(event ui.InputEvent) bool {
		if event.Button != 0 {
			return false
		}
		switch event.Kind {
		case ui.InputPointerDown:
			return true // Keep the release paired with this press outside the gap.
		case ui.InputPointerUp:
			release()
			return true
		}
		return false
	})
}

func baseToastAlpha(hidden bool) float32 {
	if hidden {
		return 0
	}
	return 1
}

// Measure the natural body separately from the clipped, animated card height.
func measureBaseToast(c *ui.Context, body ui.Element, e *toastEntry, border float32) {
	services := c.Services()
	measure := func(r ui.Rect) {
		if r.W > 0 && (!e.baseMeasured || math.Abs(float64(e.height-(r.H+border))) > .1) {
			e.height, e.baseMeasured = r.H+border, true
			services.Invalidate()
		}
	}
	measure(body.LayoutBounds())
	body.Draw(func(_ *ui.Painter, r ui.Rect) { measure(r) })
}
