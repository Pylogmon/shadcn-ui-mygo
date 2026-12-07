package desktop

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

const contextTouchSize = 10

type contextTouches struct {
	fingers map[uint64]struct{}
	targets int
	multi   bool
}

func (t *contextTouches) observe(touch ui.Touch) {
	switch touch.Phase {
	case ui.TouchBegan:
		t.fingers[touch.ID] = struct{}{}
		t.multi = t.multi || len(t.fingers) > 1
	case ui.TouchEnded, ui.TouchCanceled:
		delete(t.fingers, touch.ID)
		if len(t.fingers) == 0 {
			t.multi = false
		}
	}
}

var contextTouchWindows sync.Map // map[*ui.Context]*contextTouches

// The native gesture handles scroll slop and suppresses the tap after a hold.
// Raw contact events preserve its original point and reject multiple fingers.
func watchContextTouch(target ui.Element, open *ui.Signal[bool], show func(ui.Rect)) func(ui.InputEvent) {
	c := ui.Current()
	value, existing := contextTouchWindows.Load(c)
	if !existing {
		value = &contextTouches{fingers: make(map[uint64]struct{})}
		c.Root().OnTouch(value.(*contextTouches).observe)
		contextTouchWindows.Store(c, value)
	}
	touches := value.(*contextTouches)
	touches.targets++
	ui.OnCleanup(func() {
		touches.targets--
		if touches.targets == 0 {
			contextTouchWindows.Delete(c)
		}
	})

	var origin ui.Point
	eligible := false
	record := func(x, y float32) {
		x, y = target.LocalToWindow(x, y)
		origin, eligible = ui.Point{X: x, Y: y}, true
	}
	target.OnTouch(func(t ui.Touch) {
		touches.observe(t)
		switch t.Phase {
		case ui.TouchBegan:
			if !touches.multi {
				record(t.StartX, t.StartY)
			}
		case ui.TouchEnded, ui.TouchCanceled:
			eligible = false
		}
	}).OnLongPress(func() {
		if !eligible || touches.multi || open.Peek() || !c.WindowActive().Get() || c.WindowHidden().Get() {
			return
		}
		eligible = false
		size := contextTouchSize / c.Zoom()
		show(ui.Rect{X: origin.X, Y: origin.Y, W: size, H: size})
	})
	ui.Watch(func() bool { return c.WindowActive().Get() && !c.WindowHidden().Get() }, func(active, _ bool) {
		if !active {
			eligible = false
			clear(touches.fingers)
			touches.multi = false
		}
	})
	return func(event ui.InputEvent) {
		if event.Kind == ui.InputPointerDown && event.Button == 0 && len(touches.fingers) == 0 {
			record(event.X, event.Y)
		} else if event.Kind == ui.InputPointerUp {
			eligible = false
		}
	}
}
