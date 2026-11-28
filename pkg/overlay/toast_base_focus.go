package overlay

import "github.com/egoist/mygo/ui"

func focusedBaseToast(c *ui.Context, entries []*toastEntry) *toastEntry {
	for _, entry := range entries {
		if entry.options.Layout == ToastLayoutBase && entry.handle.FocusWithin(c) {
			return entry
		}
	}
	return nil
}

func (s *toastViewportState) moveClosedBaseFocus(c *ui.Context, state *ToasterState, closedOrder uint64, waitForRows bool) {
	if closedOrder != 0 && s.focusHandoff == 0 {
		s.focusHandoff = closedOrder
		if waitForRows {
			// A close button can change which rows qualify after layout. Check
			// the promoted rows before picking the nearest surviving card.
			c.Invalidate()
			return
		}
	}
	if s.focusHandoff == 0 {
		return
	}
	next := s.neighborBaseToast(c, state.entries, s.focusHandoff)
	s.focusHandoff = 0
	if next.Valid() {
		next.Focus(ui.FocusOptions{PreventScroll: true})
		c.Invalidate()
		return
	}
	if s.focusPhase == toastFocusVisiting {
		state.expanded = false
		s.focusPhase = toastFocusReturning
	} else if s.returnFocus != nil {
		if fallback := c.Resolve(*s.returnFocus); fallback.Valid() && !fallback.IsDisabled() {
			fallback.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
}

func (s *toastViewportState) neighborBaseToast(c *ui.Context, entries []*toastEntry, closedOrder uint64) ui.Element {
	var older, newer ui.Element
	var olderOrder, newerOrder uint64
	for _, entry := range entries {
		if entry.options.Layout != ToastLayoutBase || entry.pending != toastNone || !entry.closing.IsZero() {
			continue
		}
		target := c.Resolve(entry.handle)
		order := s.order[entry]
		if !target.Valid() || target.IsDisabled() || order == 0 {
			continue
		}
		if order < closedOrder && order > olderOrder {
			older, olderOrder = target, order
		} else if order > closedOrder && (newerOrder == 0 || order < newerOrder) {
			newer, newerOrder = target, order
		}
	}
	if older.Valid() {
		return older
	}
	return newer
}
