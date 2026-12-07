package overlay

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

type drawerDrag struct {
	ctx                   *ui.Context
	side                  Placement
	offset                *ui.Animated
	dragging              *ui.Signal[bool]
	allowed               func() bool
	limit                 func() float32
	release               func(float32, bool)
	onBegin, onEnd        func()
	held                  bool
	from                  ui.Point
	start, last, velocity float32
	sampleAt              time.Time
}

func (d *drawerDrag) begin(point ui.Point) {
	if !d.allowed() {
		return
	}
	d.held, d.from, d.start = true, point, d.offset.Get()
	d.velocity, d.last, d.sampleAt = 0, 0, d.ctx.Now()
	if d.onBegin != nil {
		d.onBegin()
	}
}

func (d *drawerDrag) move(point ui.Point) {
	if !d.held {
		return
	}
	if !d.allowed() {
		d.end(true)
		return
	}
	delta := drawerAxis(ui.Point{X: point.X - d.from.X, Y: point.Y - d.from.Y}, d.side)
	if !d.dragging.Peek() && math.Abs(float64(delta)) < 3 {
		return
	}
	d.dragging.Set(true)
	now := d.ctx.Now()
	if delta != d.last {
		d.velocity = (delta - d.last) / float32(max(time.Millisecond, now.Sub(d.sampleAt)).Seconds())
		d.last, d.sampleAt = delta, now
	}
	d.offset.Jump(max(0, min(d.limit(), d.start+delta)))
}

func (d *drawerDrag) end(cancel bool) {
	if !d.held {
		return
	}
	d.held = false
	if d.onEnd != nil {
		defer d.onEnd()
	}
	if !d.dragging.Peek() {
		return
	}
	velocity := d.velocity
	if d.ctx.Now().Sub(d.sampleAt) > 100*time.Millisecond {
		velocity = 0
	}
	d.release(velocity, cancel)
}

func (d *drawerDrag) pointer(event ui.PointerEvent) {
	if event.Button != 0 {
		return
	}
	switch event.Kind {
	case ui.PointerPress:
		d.begin(event.Window)
	case ui.PointerMove:
		d.move(event.Window)
	case ui.PointerRelease:
		d.end(!d.allowed())
	case ui.PointerCancel:
		d.end(true)
	}
}

// A vertical touch starts dragging the drawer at the scroll boundary.
// The scroll view continues to own wheel input and ordinary touch scrolling.
func bindDrawerBodySwipe(body ui.Element, scroll *ui.ScrollState, drag *drawerDrag, enabled func() bool) {
	var id uint64
	var room float32
	var latest ui.Touch
	touching, moved, claimed := false, false, false
	remaining := func() float32 {
		current := scroll.Y()
		if drag.side == Top {
			return scroll.MaxY() - current
		}
		return current
	}
	move := func(finger ui.Touch) {
		x, y := body.LocalToWindow(finger.X, finger.Y)
		point := ui.Point{X: x, Y: y}
		if !claimed {
			horizontal, vertical := finger.X-finger.StartX, finger.Y-finger.StartY
			delta := drawerAxis(ui.Point{X: horizontal, Y: vertical}, drag.side)
			// The scroll state can catch up after the raw touch reaches
			// its edge. Only hand off a pan the body itself took.
			distance := delta - room
			if distance < 3 || room > 0 && remaining() >= room || delta <= float32(math.Abs(float64(horizontal))) || !enabled() || !drag.allowed() {
				return
			}
			claimed = true
			drag.begin(point)
			drag.from.Y -= drawerPoint(distance, drag.side).Y
		}
		drag.move(point)
	}
	ui.Watch(remaining, func(_, _ float32) {
		if touching && moved && !claimed {
			move(latest)
		}
	})
	body.OnTouch(func(finger ui.Touch) {
		if finger.Phase == ui.TouchBegan {
			if !touching && enabled() && drag.allowed() {
				id, touching, moved, claimed = finger.ID, true, false, false
				room = remaining()
			}
			return
		}
		if !touching || finger.ID != id {
			return
		}
		switch finger.Phase {
		case ui.TouchMoved:
			latest, moved = finger, true
			move(finger)
		case ui.TouchEnded, ui.TouchCanceled:
			touching = false
			if claimed {
				drag.end(finger.Phase == ui.TouchCanceled || !drag.allowed())
			}
		}
	})
}
