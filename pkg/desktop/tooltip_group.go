package desktop

import "time"

// TooltipGroup makes tooltips in one parent window share a single visible
// Flyout. Its zero value is usable. Keep it in application or UI-local state.
type TooltipGroup struct {
	// Timeout is the time after dismissal during which a sibling can open
	// immediately. Zero uses 400 ms. A negative value only skips the delay
	// when handing off directly from an open tooltip.
	Timeout time.Duration
	host    *Host
	key     string
	active  *hoverFlyoutState // the visible or most recently dismissed member
	until   time.Time
	// Keep the handoff available through the whole parent build. The old
	// trigger can observe its pointer leave before its sibling is built.
	warmFrame uint64
}

func (g *TooltipGroup) warm(h *Host, now time.Time) bool {
	if g.active == nil {
		return false
	}
	if g.active.open {
		if h != nil && g.host == h {
			g.warmFrame = h.frame
		}
		return true
	}
	if h != nil && g.host == h && h.frame != 0 && g.warmFrame == h.frame {
		return true
	}
	g.closed(g.active, now)
	if now.Before(g.until) {
		return true
	}
	if !g.host.IsPresent(g.key) {
		g.detached(g.active)
	}
	return false
}

func (g *TooltipGroup) activate(h *Host, key string, state *hoverFlyoutState) {
	if g.active == state {
		g.until = time.Time{}
		return
	}
	oldHost, oldKey, old := g.host, g.key, g.active
	g.host, g.key, g.active, g.until = h, key, state, time.Time{}
	if oldHost != h {
		g.warmFrame = 0
	}
	if old == nil {
		return
	}
	if old.open {
		old.dismiss()
	}
	if e := oldHost.entries[oldKey]; e != nil && e.open == &old.surfaceOpen && e.surface != nil {
		// A sibling handoff removes the old pixels immediately.
		oldHost.closeEntry(e)
		oldHost.backend.InvalidateParent()
	}
}

func (g *TooltipGroup) closed(state *hoverFlyoutState, now time.Time) {
	if g.active != state || !g.until.IsZero() {
		return
	}
	timeout := g.Timeout
	if timeout == 0 {
		timeout = 400 * time.Millisecond
	}
	g.until = now.Add(max(0, timeout))
}

func (g *TooltipGroup) detached(state *hoverFlyoutState) {
	if g.active == state {
		g.host, g.key, g.active, g.until = nil, "", nil, time.Time{}
		g.warmFrame = 0
	}
}
