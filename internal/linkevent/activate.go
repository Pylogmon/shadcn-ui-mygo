package linkevent

import "github.com/egoist/mygo/ui"

// Observe pointer and keyboard activation while leaving the native Link's
// router and external URL handlers installed.
func Observe(link ui.Element, activate func()) {
	var pressed bool
	link.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pressed = true
		case ui.PointerCancel:
			pressed = false
		case ui.PointerRelease:
			bounds := link.Bounds()
			point := ev.Window
			if pressed && point.X >= bounds.X && point.X < bounds.X+bounds.W && point.Y >= bounds.Y && point.Y < bounds.Y+bounds.H {
				activate()
			}
			pressed = false
		}
	}).OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && !ev.Repeat && ev.Key == ui.KeyEnter {
			activate()
		}
		return false
	})
}
