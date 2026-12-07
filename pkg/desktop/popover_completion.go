package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type popupCloseCompletion struct {
	generation uint64
	detached   bool
	closed     bool
	remove     bool
}

func (e *entry) isOpening(generation uint64) bool {
	return e.generation == generation && e.open != nil && e.open.Peek() && !e.closing && !e.openReported
}

func (h *Host) observeEntrance(e *entry, generation uint64, entered func() bool) {
	c := ui.Current()
	hidden := c.WindowHidden()
	if e.props.OnOpenChangeComplete == nil {
		e.openReported = true
		return
	}
	ready := ui.NewMemo(func() bool { return e.open.Get() && !hidden.Get() && entered() })
	var probe ui.Element
	ui.Overlay(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(1), s.Height(1)).
			IgnoreInput(true).AccessHidden(true).Draw(func(_ *ui.Painter, _ ui.Rect) {
			if !ready.Get() || !e.isOpening(generation) {
				return
			}
			c.Post(func() {
				if e.surface != nil && e.isOpening(generation) && ready.Get() {
					e.openReported = true
					e.props.OnOpenChangeComplete(true)
				}
			})
		})
	})
	ui.Watch(ready.Get, func(on, _ bool) {
		if on {
			probe.Repaint()
		}
	})
}

func (h *Host) closeAfterTransition(e *entry, native, remove bool) {
	if pending := e.closeCompletion; pending != nil {
		pending.remove = pending.remove || remove
		return
	}
	if e.surface != nil && e.props.OnOpenChangeComplete != nil {
		e.closeCompletion = &popupCloseCompletion{generation: e.generation, remove: remove}
	}
	pending := e.closeCompletion
	h.closeEntry(e, native)
	if pending == nil && remove {
		h.deleteEntry(e)
	}
	if native && e.props.OnDismiss != nil {
		e.props.OnDismiss()
	}
	if pending != nil {
		pending.detached = true
		h.finishCloseCompletion(e)
	}
}

func (h *Host) observeClosed(e *entry, generation uint64) {
	if pending := e.closeCompletion; pending != nil && pending.generation == generation {
		pending.closed = true
		h.finishCloseCompletion(e)
	}
}

func (h *Host) finishCloseCompletion(e *entry) {
	pending := e.closeCompletion
	if pending == nil || !pending.detached || !pending.closed {
		return
	}
	e.closeCompletion = nil
	if pending.remove && (e.open == nil || !e.open.Peek()) {
		h.deleteEntry(e)
	}
	e.reportClose()
	h.backend.InvalidateParent()
}

func (e *entry) reportClose() {
	if callback := e.props.OnOpenChangeComplete; callback != nil && (e.open == nil || !e.open.Peek()) {
		callback(false)
	}
}
