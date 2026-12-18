package desktop

import "github.com/egoist/mygo/ui"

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
	if e.props.OnOpenChangeComplete == nil {
		e.openReported = true
		return
	}
	c := ui.Current()
	hidden := c.WindowHidden()
	// A native popover can lay out while hidden and have nothing left to
	// paint when shown. AfterFrame only observes frames that are presented.
	ui.Watch(hidden.Get, func(now, before bool) {
		if before && !now && e.isOpening(generation) {
			c.Root().Repaint()
		}
	})
	ui.AfterFrame(func() {
		if e.surface != nil && e.isOpening(generation) && !hidden.Peek() && entered() {
			e.openReported = true
			e.props.OnOpenChangeComplete(true)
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
