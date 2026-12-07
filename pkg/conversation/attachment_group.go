package conversation

import (
	"math"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type AttachmentGroupProps struct {
	State    *ui.ScrollState
	Label    string
	Disabled bool
	// PaddingStart and PaddingEnd set the viewport's logical horizontal
	// padding in DIPs. They also define the space available to touch snapping.
	PaddingStart, PaddingEnd             float32
	PaddingStartSource, PaddingEndSource func() float32
}

const attachmentSnapInset = 4

var attachmentFadeEase = ui.CubicBezier(.42, 0, .58, 1)
var attachmentSnapScopes sync.Map // map[*ui.Context]bool

func attachmentSnapScope() bool {
	raw, _ := attachmentSnapScopes.Load(ui.Current())
	return raw == true
}

func withAttachmentSnap(enabled bool, content func()) {
	c := ui.Current()
	old, nested := attachmentSnapScopes.Swap(c, enabled)
	defer func() {
		if nested {
			attachmentSnapScopes.Store(c, old)
		} else {
			attachmentSnapScopes.Delete(c)
		}
	}()
	if content != nil {
		content()
	}
}

// AttachmentGroup is a horizontally scrolling native strip.
func AttachmentGroup(content func()) ui.Element {
	return AttachmentGroupWith(AttachmentGroupProps{}, content)
}

func AttachmentGroupWith(p AttachmentGroupProps, content func()) ui.Element {
	c := ui.Current()
	padding := func(value float32, source func() float32) func() float32 {
		return func() float32 {
			if source != nil {
				return source()
			}
			return value
		}
	}
	start, end := padding(p.PaddingStart, p.PaddingStartSource), padding(p.PaddingEnd, p.PaddingEndSource)
	root := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.MinWidth(0),
		s.Gap(12), s.Padding(4, 0),
		s.PaddingStart(func() float32 { return attachmentGroupPadding(start()) }),
		s.PaddingEnd(func() float32 { return attachmentGroupPadding(end()) })).
		Scrollbars(false).ScrollSnap(s.SnapMandatory).Disabled(p.Disabled).DimDisabled(false).
		Invalid(func() bool {
			a, z := start(), end()
			return attachmentGroupPadding(a) != a || attachmentGroupPadding(z) != z
		}).Focusable().FocusRing(false)
	state := p.State
	if state == nil {
		state = ui.NewScrollState()
	}
	root.TrackScroll(state)
	if p.Label != "" {
		root.Label(p.Label)
	}
	size := root.Size()
	direction := ui.NewSignal(ui.Untrack(c.Direction))
	ui.Watch(c.Direction, func(next, _ ui.Direction) { direction.Set(next) })
	type fadeState struct {
		width, x, max float32
		direction     ui.Direction
	}
	ui.Watch(func() fadeState {
		return fadeState{size.Get().Width, state.X(), state.MaxX(), direction.Get()}
	}, func(v, _ fadeState) {
		if v.width <= 0 || v.max <= 0 {
			root.Mask()
			return
		}
		fraction := min(float32(.12), 40/v.width)
		left := fraction * attachmentFadeEase(max(0, min(1, v.x/96)))
		right := fraction * attachmentFadeEase(max(0, min(1, (v.max-v.x)/96)))
		angle := float32(90)
		if v.direction == ui.RightToLeft {
			angle = 270
		}
		root.Mask(ui.Mask{Image: ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
			{Color: s.Transparent, At: 0}, {Color: s.RGB(0, 0, 0), At: left},
			{Color: s.RGB(0, 0, 0), At: 1 - right}, {Color: s.Transparent, At: 1},
		}}})
	})
	var finger uint64
	var touching bool
	root.OnTouch(func(touch ui.Touch) {
		switch touch.Phase {
		case ui.TouchBegan:
			if !touching {
				finger, touching = touch.ID, true
			}
		case ui.TouchEnded, ui.TouchCanceled:
			if touching && touch.ID == finger {
				touching = false
				if touch.Phase == ui.TouchCanceled {
					// Leaving the scroll in place cancels a native snap.
					state.ScrollTo(state.X(), state.Y())
				}
			}
		}
	})
	root.OnKey(func(event ui.KeyEvent) bool {
		if event.Mods != 0 || !root.Focused() {
			return false
		}
		if event.Key == ui.KeyHome {
			state.ScrollTo(0, state.Y())
			return true
		}
		if event.Key == ui.KeyEnd {
			state.ScrollTo(state.MaxX(), state.Y())
			return true
		}
		return false
	}).OnScroll(func(event ui.ScrollEvent) bool {
		if event.Mods&^ui.Shift != 0 {
			return false
		}
		delta := event.DX
		if event.Mods&ui.Shift != 0 && delta == 0 {
			delta = event.DY
		} else if direction.Peek() == ui.RightToLeft {
			delta = -delta
		}
		return delta < 0 && state.X() <= 0 || delta > 0 && state.X() >= state.MaxX()
	})
	return root.Children(func() { withAttachmentSnap(true, content) })
}

func attachmentGroupPadding(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return 0
	}
	return max(0, v)
}
