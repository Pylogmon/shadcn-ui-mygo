package display

import (
	"math"

	"github.com/egoist/mygo/ui"
)

type carouselActionKey struct{}
type carouselActionProbeKey uint64

type carouselActionState struct {
	origin, right, down                    ui.Point
	pressed, insideUp, clicked, suppressed bool
	touchWaiting                           bool
	touchStart                             ui.Point
	pendingTouchUp                         ui.InputEvent
}

type carouselActionActivation struct {
	state    *carouselActionState
	activate func()
}

// CarouselSlideAction runs activate for a plain native button inside a slide.
// Use it in place of reading the button's Clicked flag. With the controller
// engine, pressing the button can start a drag and crossing DragThreshold
// suppresses the associated click. Keyboard and accessibility clicks remain
// native. Use the helper on plain native buttons. It owns their pointer input
// and drag declarations while the carousel is draggable.
func CarouselSlideAction(c *ui.Context, button ui.Element, activate func()) ui.Element {
	b := carouselCurrent(c)
	if !button.Valid() || activate == nil {
		return button
	}
	frame := b.controller
	if frame == nil || !b.inContent {
		if button.Clicked() {
			activate()
		}
		return button
	}
	state := ui.Local(button, carouselActionKey{}, func() carouselActionState { return carouselActionState{} })
	if frame.captureEnabled && !button.IsDisabled() {
		state.observePosition(c, button, frame.viewport)
		engine := frame.engine
		axis := ui.Horizontal
		if b.p.Vertical {
			axis = ui.Vertical
		}
		// Give MyGo's touch router an axis and a rigid, unmoving target.
		// The controller still supplies all slide movement.
		button.Draggable(nil, ui.DraggableOptions{Axis: axis, Bounds: &ui.Rect{}, Rigid: true}).Dragged()
		button.ObserveInput(func(event ui.InputEvent) {
			if state.pressed && event.Kind == ui.InputPointerUp && event.Button == 0 {
				state.insideUp = !event.Canceled
			}
		})
		button.HandleInput(func(event ui.InputEvent) bool {
			state.recordPointer(engine, event)
			return false // The native button still receives its input.
		})
	}
	nativeClick := button.Clicked()
	_, held := button.PressedButton()
	if held && (state.clicked || state.pendingTouchUp.Kind == ui.InputPointerUp) {
		c.Invalidate() // Wait for MyGo to apply the pressed element's last move and release.
		return button
	}
	if event := state.pendingTouchUp; event.Kind == ui.InputPointerUp {
		_, _, ended := button.DragEnded()
		event.Canceled = !ended
		frame.engine.recordPointer(event, true, state)
		state.pendingTouchUp = ui.InputEvent{}
	}
	if state.clicked {
		// The native draggable may discard a click before the carousel's
		// configurable threshold. Resolve an inside release using that threshold.
		if !button.IsDisabled() {
			frame.actions = append(frame.actions, carouselActionActivation{state: state, activate: activate})
		}
		state.clicked = false
	} else if nativeClick {
		activate()
	}
	return button
}

func (state *carouselActionState) recordPointer(engine *carouselControllerEngine, event ui.InputEvent) {
	if event.Button != 0 {
		return
	}
	x, y := event.X, event.Y
	event.X = state.origin.X + x*state.right.X + y*state.down.X
	event.Y = state.origin.Y + x*state.right.Y + y*state.down.Y
	switch event.Kind {
	case ui.InputPointerDown:
		state.pressed, state.insideUp, state.suppressed = true, false, false
		state.touchWaiting = event.Pointer == ui.PointerTouch
		state.touchStart = ui.Point{X: event.X, Y: event.Y}
		state.pendingTouchUp = ui.InputEvent{}
	case ui.InputPointerMove:
		if !state.pressed {
			return
		}
		if state.touchWaiting {
			// Leave small, uncommitted finger movements with the native tap.
			const touchSlop = 8
			if math.Hypot(float64(event.X-state.touchStart.X), float64(event.Y-state.touchStart.Y)) < touchSlop {
				return
			}
			state.touchWaiting = false
		}
	case ui.InputPointerUp:
		if !state.pressed {
			return
		}
		state.pressed = false
		state.clicked = state.insideUp && !event.Canceled
		if event.Pointer == ui.PointerTouch && !state.clicked && !event.Canceled {
			// An outer pan or system cancellation also arrives as PointerUp.
			// Check the native drag end before committing a release outside.
			state.pendingTouchUp = event
			return
		}
	default:
		return
	}
	engine.recordPointer(event, true, state)
}

func (state *carouselActionState) observePosition(c *ui.Context, button, viewport ui.Element) {
	// The marker is outside the clip, so it keeps sampling while a captured
	// button moves past the viewport edge. Input only reads the sampled values.
	c.Root().Children(func() {
		ui.Box(c.Key(carouselActionProbeKey(button.ID()))).Absolute().Top(0).Left(0).Size(1, 1).IgnoreInput(true).AccessHidden(true).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				if !button.Valid() || !viewport.Valid() {
					return
				}
				point := func(x, y float32) ui.Point {
					wx, wy := button.LocalToWindow(x, y)
					vx, vy, _ := viewport.WindowToLocal(wx, wy)
					return ui.Point{X: vx, Y: vy}
				}
				const sample = 64
				origin, right, down := point(0, 0), point(sample, 0), point(0, sample)
				state.origin = origin
				state.right = ui.Point{X: (right.X - origin.X) / sample, Y: (right.Y - origin.Y) / sample}
				state.down = ui.Point{X: (down.X - origin.X) / sample, Y: (down.Y - origin.Y) / sample}
			})
	})
}

func (frame *carouselControllerBuild) activateActions(c *ui.Context) {
	for _, action := range frame.actions {
		if !action.state.suppressed {
			action.activate()
			c.Invalidate()
		}
	}
}
