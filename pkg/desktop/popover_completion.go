package desktop

import "github.com/egoist/mygo/ui"

type popupEntranceKey struct{}

type popupCloseCompletion struct {
	generation uint64
	detached   bool
	closed     bool
	remove     bool
}

func (e *entry) isOpening(generation uint64) bool {
	return e.generation == generation && e.open != nil && *e.open && !e.closing && !e.openReported
}

func (h *Host) observeEntrance(c *ui.Context, e *entry, generation uint64) {
	callback := e.props.OnOpenChangeComplete
	if callback == nil {
		e.openReported = true
		return
	}
	if c.WindowHidden() {
		return
	}
	if e.openPainted && e.surface != nil {
		e.openReported = true
		callback(true)
		h.backend.InvalidateParent()
		return
	}
	// Fit-content windows can build before they show. Wait for the actual
	// visible child draw, then deliver the callback in a normal build.
	services := c.Services()
	c.Root().Children(func() {
		ui.Box(c.Key(popupEntranceKey{})).Absolute().Left(0).Top(0).Size(1, 1).IgnoreInput(true).AccessHidden(true).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				if e.isOpening(generation) && !e.openPainted {
					e.openPainted = true
					services.Invalidate()
				}
			})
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
	h.closeEntry(e)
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
	if pending.remove && (e.open == nil || !*e.open) {
		h.deleteEntry(e)
	}
	e.reportClose()
	h.backend.InvalidateParent()
}

func (e *entry) reportClose() {
	if callback := e.props.OnOpenChangeComplete; callback != nil && (e.open == nil || !*e.open) {
		callback(false)
	}
}
