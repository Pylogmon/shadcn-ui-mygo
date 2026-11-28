// Package tooltip shares tooltip routing between compound controls, desktop
// hosts and overlay without coupling those public component packages.
package tooltip

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

type rendererKey struct{}
type renderer struct {
	show func(*ui.Context, ui.Element, string) error
}

type hoverContactKey struct{}
type hoverContact struct {
	blocked bool
	point   ui.Point
}

type inWindowTooltipKey struct{}

// MyGo aims a nearby finger at a pressable element up to this many DIPs
// from the raw contact, which remains attached to its original hit chain.
const nativeTouchReach = 14

// HoverAllowed distinguishes a hover-capable pointer from the compatibility
// pointer events sent with a touch contact. Keyboard focus is independent.
func HoverAllowed(c *ui.Context, anchor ui.Element) bool {
	if !c.Preferences().AnyHover() {
		return false
	}
	contact := len(anchor.Touches()) != 0
	s := ui.Local(anchor, hoverContactKey{}, func() hoverContact { return hoverContact{} })
	if !contact && !anchor.Hovered() {
		s.blocked = false
		return true
	}
	root := c.Root()
	var fingers []ui.Touch
	if !contact {
		fingers = root.Touches()
		if len(fingers) == 0 && !s.blocked {
			return true
		}
	}
	x, y, over := root.PointerPosition()
	if over {
		for _, finger := range fingers {
			dx, dy := x-finger.X, y-finger.Y
			if dx*dx+dy*dy <= nativeTouchReach*nativeTouchReach {
				contact = true
				break
			}
		}
	}
	if !contact && !s.blocked {
		return true
	}
	x, y = root.LocalToWindow(x, y)
	point := ui.Point{X: x, Y: y}
	if contact {
		s.blocked, s.point = true, point
		return false
	}
	// Some backends leave the compatibility pointer over the trigger after
	// lifting the finger. New pointer movement can resume hover there.
	s.blocked = over && point == s.point
	return !s.blocked
}

// Bind associates compound-control tooltips with this window's native host.
// The callback may retain the host, but never a Context or Element. Nil clears
// the binding; independent child windows start with their own empty binding.
func Bind(c *ui.Context, show func(*ui.Context, ui.Element, string) error) {
	if c == nil || !c.Valid() {
		return
	}
	ui.Local(c.Root(), rendererKey{}, func() renderer { return renderer{} }).show = show
}

// Show uses the bound native tooltip, or the standard in-window tooltip when
// there is no desktop host. A native failure keeps the accessible description
// and does not create a second tooltip with a different lifecycle.
func Show(c *ui.Context, anchor ui.Element, text string) {
	if text == "" {
		return
	}
	if show := ui.Local(c.Root(), rendererKey{}, func() renderer { return renderer{} }).show; show != nil {
		if err := show(c, anchor, text); err != nil {
			anchor.Description(err.Error())
		}
		return
	}
	InWindow(c, anchor, text, false, nil)
}

// InWindow keeps native tooltip timing, focus and accessibility behavior.
// Position may customize attachment; nil uses the standard bottom-start hint.
func InWindow(c *ui.Context, anchor ui.Element, text string, hoverOnly bool, position func(ui.Element)) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	anchor.Description(text)
	hovered := anchor.Hovered()
	hoverAllowed := HoverAllowed(c, anchor)
	eligible := hovered && hoverAllowed || !hoverOnly && (!hovered || anchor.FocusVisible())
	registered := ui.Local(anchor, inWindowTooltipKey{}, func() bool { return eligible })
	if *registered != eligible {
		*registered = eligible
		// MyGo chooses a tooltip from the last committed build's anchors.
		// Rebuild with the new registration before the next input or timer.
		c.Invalidate()
	}
	if !eligible {
		return ui.Element{}
	}
	var tip ui.Element
	ui.TooltipBase(c, anchor, func(panel ui.Element) {
		tip = panel
		if position != nil {
			position(panel)
		} else {
			panel.AttachTo(anchor, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(6, 0, 0, 0).AttachedOrigin()
		}
		Bubble(c, panel.MaxWidth(320).Transition(motion.Popup(c)), func() { ui.Text(c, text) })
	})
	return tip
}
