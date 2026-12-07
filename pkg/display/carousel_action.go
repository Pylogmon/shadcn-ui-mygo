package display

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type carouselActionState struct{ suppressed bool }

type carouselActionActivation struct {
	state    *carouselActionState
	activate func()
}

// CarouselSlideAction lets a native button participate in carousel dragging.
// A release after crossing the drag threshold suppresses pointer activation.
// Keyboard and accessibility activation remain available.
func CarouselSlideAction(button ui.Element, activate func()) ui.Element {
	c := ui.Current()
	b := carouselCurrent()
	if !button.Valid() || activate == nil {
		return button
	}
	if !b.inContent || b.p.NoDrag {
		return button.OnClick(activate)
	}
	state := &carouselActionState{}
	ui.Watch(b.axis, func(axis style.Axis, _ style.Axis) { button.DragAxis(axis) })
	button.OnPointer(func(ev ui.PointerEvent) {
		b.controller.engine.recordPointer(ev, c.Now(), true, state)
		b.controller.wake()
	})
	return button.OnClick(func() {
		b.controller.actions = append(b.controller.actions, carouselActionActivation{state, activate})
		b.controller.wake()
	})
}

func (frame *carouselControllerBuild) activateActions() {
	actions := frame.actions
	frame.actions = nil
	for _, action := range actions {
		if !action.state.suppressed {
			action.activate()
		}
		action.state.suppressed = false
	}
}
