package conversation

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

type AttachmentGroupProps struct {
	State    *ui.ScrollState
	Label    string
	Disabled bool
	// PaddingStart and PaddingEnd set the viewport's logical horizontal
	// padding in DIPs. They also define the space available to touch snapping.
	PaddingStart, PaddingEnd float32
}

type attachmentGroupStateKey struct{}
type attachmentGroupRuntimeKey struct{}
type attachmentSnapScopeKey struct{}
type attachmentGroupRuntime struct {
	width, offset, reach float32
	state                *ui.ScrollState
	touch                attachmentGroupTouch
}

type attachmentGroupTouch struct {
	finger             uint64
	scrolled, panInput bool
	settleAt           time.Time
}

type attachmentSnapFrame struct{ stops []ui.Element }

const (
	attachmentSnapInset = 4
	attachmentSnapWait  = 150 * time.Millisecond
)

var attachmentFadeEase = ui.CubicBezier(.42, 0, .58, 1)

func attachmentSnapScope(c *ui.Context) **attachmentSnapFrame {
	return ui.Local(c.Root(), attachmentSnapScopeKey{}, func() *attachmentSnapFrame { return nil })
}

// AttachmentGroup is a horizontally scrolling native strip. Attachment
// roots mark their own snap starts; supply IDs when reordering attachments.
func AttachmentGroup(c *ui.Context, content func()) ui.Element {
	return AttachmentGroupWith(c, AttachmentGroupProps{}, func(*ui.Context) {
		if content != nil {
			content()
		}
	})
}

// AttachmentGroupWith returns the native viewport with scrolling and snapping
// by wheel, touchpad, touchscreen or keyboard.
func AttachmentGroupWith(c *ui.Context, p AttachmentGroupProps, content func(*ui.Context)) ui.Element {
	start, end := attachmentGroupPadding(p.PaddingStart), attachmentGroupPadding(p.PaddingEnd)
	root := ui.ScrollHorizontal(c).MinWidth(0).Gap(12).PaddingY(4).PaddingStart(start).PaddingEnd(end).Scrollbars(false).
		ScrollSnap(ui.SnapMandatory).Disabled(p.Disabled).DimDisabled(false).Invalid(start != p.PaddingStart || end != p.PaddingEnd)
	state := p.State
	if state == nil {
		state = ui.Local(root, attachmentGroupStateKey{}, func() ui.ScrollState { return ui.ScrollState{} })
	}
	root.TrackScroll(state)
	geometry := ui.Local(root, attachmentGroupRuntimeKey{}, func() attachmentGroupRuntime { return attachmentGroupRuntime{} })
	if geometry.state != state || p.Disabled {
		geometry.state, geometry.touch = state, attachmentGroupTouch{}
	}
	touch := &geometry.touch
	touch.observe(root.Touches(), c.Now())
	var frame attachmentSnapFrame
	if state.MaxX > 0 {
		root.Focusable().FocusRing(false)
	}
	if p.Label != "" {
		root.Label(p.Label)
	}
	rtl := c.Direction() == ui.RightToLeft
	if geometry.width > 0 && state.MaxX > 0 {
		// The pinned scroll-fade-x utility reveals min(12%, 40px) over
		// the first/last96px, eased by the actual native scroll offset.
		fraction := min(float32(.12), 40/geometry.width)
		start := fraction * attachmentFadeEase(max(0, min(1, state.X/96)))
		end := fraction * attachmentFadeEase(max(0, min(1, (state.MaxX-state.X)/96)))
		angle := float32(90)
		if rtl {
			angle = 270
		}
		root.MaskLinearGradient(ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
			{Color: ui.Transparent, At: 0},
			{Color: ui.RGB(0, 0, 0), At: start},
			{Color: ui.RGB(0, 0, 0), At: 1 - end},
			{Color: ui.Transparent, At: 1},
		}})
	}
	services := c.Services()
	root.Draw(func(painter *ui.Painter, bounds ui.Rect) {
		// Native wheel and focus snapping align to the content box, inside
		// the viewport's padding. Use the same box for the touch fallback.
		snapBounds := ui.Rect{X: bounds.X + start, W: max(0, bounds.W-start-end)}
		if rtl {
			snapBounds.X = bounds.X + bounds.W - start - snapBounds.W
		}
		if touch.settle(painter, state, state.X != geometry.offset, snapBounds, frame.stops, rtl) {
			services.Invalidate()
		}
		if geometry.width != bounds.W || geometry.offset != state.X || geometry.reach != state.MaxX {
			geometry.width, geometry.offset, geometry.reach = bounds.W, state.X, state.MaxX
			services.Invalidate()
		}
	})
	focused := state.Handle.Focused(c)
	root.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputKeyDown {
			touch.settleAt = time.Time{}
		}
		// MyGo's built-in Home/End targets the vertical axis. Supply the
		// horizontal equivalent only while the viewport itself is focused;
		// descendant editors retain their own caret-navigation keys.
		if ev.Kind == ui.InputKeyDown && ev.Mods == 0 && focused && (ev.Key == ui.KeyHome || ev.Key == ui.KeyEnd) {
			target := float32(0)
			if ev.Key == ui.KeyEnd {
				target = state.MaxX
			}
			state.ScrollTo(target, state.Y, ui.Animation{})
			return true
		}
		if ev.Kind != ui.InputScroll || ev.Mods&^ui.Shift != 0 {
			return false
		}
		delta := ev.DX
		if ev.Mods&ui.Shift != 0 && delta == 0 {
			// The native shift-wheel always advances from logical start.
			delta = ev.DY
		} else if rtl {
			delta = -delta
		}
		if delta != 0 {
			switch {
			case ev.Precise && (touch.finger != 0 || ev.Momentum):
				touch.panInput = true
			case touch.finger == 0:
				touch.settleAt = time.Time{}
			}
		}
		// Native scrolling already consumes a packet when it moves. Only
		// the boundary needs containment; ordinary packets retain snapping.
		// A mixed-axis boundary packet is taken whole because HandleInput
		// cannot forward only its vertical component to an ancestor.
		return delta < 0 && state.X <= 0 || delta > 0 && state.X >= state.MaxX
	})
	return root.Children(func() {
		if content != nil {
			scope := attachmentSnapScope(c)
			previous := *scope
			*scope = &frame
			defer func() { *scope = previous }()
			content(c)
		}
	})
}

func attachmentGroupPadding(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return 0
	}
	return max(0, v)
}

func (t *attachmentGroupTouch) observe(touches []ui.Touch, now time.Time) {
	for _, finger := range touches {
		if t.finger == 0 && finger.Phase == ui.TouchBegan {
			// Touches are reported in landing order. The native pan follows
			// its first contact, so a second finger cannot finish that pan.
			*t = attachmentGroupTouch{finger: finger.ID}
		}
		if finger.ID != t.finger {
			continue
		}
		if finger.Phase < ui.TouchEnded {
			return
		}
		if finger.Phase == ui.TouchEnded && (t.scrolled || t.panInput) {
			t.settleAt = now.Add(attachmentSnapWait)
		}
		t.finger = 0
	}
	t.finger, t.scrolled = 0, false
}

// MyGo's native touch pan does not arm the viewport's snap timer. Observe
// accepted horizontal offsets and wait for the drag and its fling to finish.
func (t *attachmentGroupTouch) settle(p *ui.Painter, state *ui.ScrollState, moved bool, viewport ui.Rect, stops []ui.Element, rtl bool) bool {
	panInput := t.panInput
	t.panInput = false
	if t.finger != 0 {
		t.scrolled = t.scrolled || moved && panInput
	}
	if t.settleAt.IsZero() {
		return false
	}
	if state.Scrolling() || moved && !panInput {
		t.settleAt = time.Time{}
		return false
	}
	if moved {
		t.settleAt = p.Now().Add(attachmentSnapWait)
	}
	if wait := t.settleAt.Sub(p.Now()); wait > 0 {
		p.After(wait)
		return false
	}
	t.settleAt = time.Time{}
	target := attachmentTouchSnap(state.X, state.MaxX, viewport, stops, rtl)
	if target == state.X {
		return false
	}
	state.ScrollTo(target, state.Y, ui.Smooth)
	return true
}

func attachmentTouchSnap(offset, reach float32, viewport ui.Rect, stops []ui.Element, rtl bool) float32 {
	target, nearest := offset, reach+1
	for _, stop := range stops {
		card := stop.LayoutBounds()
		if card.W <= 0 {
			continue
		}
		leading := card.X - viewport.X
		if rtl {
			leading = viewport.X + viewport.W - card.X - card.W
		}
		// An oversized card is already snapped anywhere it fills the viewport.
		start := offset + leading
		end := start + max(0, card.W-viewport.W)
		snap := min(reach, max(0, start, min(offset, end)))
		if distance := max(snap-offset, offset-snap); distance < nearest {
			target, nearest = snap, distance
		}
	}
	return target
}
