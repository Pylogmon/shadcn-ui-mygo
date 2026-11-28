package display

import "github.com/egoist/mygo/ui"

type carouselActionKey struct{}
type carouselActionProbeKey uint64

type carouselActionState struct {
	origin, right, down  ui.Point
	released, suppressed bool
}

type carouselActionActivation struct {
	state    *carouselActionState
	activate func()
}

// CarouselSlideAction runs activate for a plain native button inside a slide.
// Use it in place of reading the button's Clicked flag. With the controller
// engine, pressing the button can start a drag and crossing DragThreshold
// suppresses the associated click. Keyboard and accessibility clicks remain
// native. Use the helper on buttons without their own HandleInput handlers.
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
	if frame.captureEnabled {
		state.observePosition(c, button, frame.viewport)
		engine := frame.engine
		button.HandleInput(func(event ui.InputEvent) bool {
			switch event.Kind {
			case ui.InputPointerDown, ui.InputPointerMove, ui.InputPointerUp:
				if event.Button != 0 {
					return false
				}
				event.X, event.Y = state.origin.X+event.X*state.right.X+event.Y*state.down.X,
					state.origin.Y+event.X*state.right.Y+event.Y*state.down.Y
				engine.recordPointer(event, true, state)
				state.released = event.Kind == ui.InputPointerUp
			}
			return false
		})
	}
	if button.Clicked() {
		if state.released {
			state.suppressed = false
			frame.actions = append(frame.actions, carouselActionActivation{state: state, activate: activate})
		} else {
			activate()
		}
	}
	state.released = false
	return button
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
