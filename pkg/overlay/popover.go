package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// PopoverChangeReason identifies the input that requested a change in open state.
type PopoverChangeReason uint8

const (
	PopoverTriggerPress PopoverChangeReason = iota + 1
	PopoverOutsidePress
	PopoverEscape
	PopoverClosePress
)

type PopoverProps struct {
	Placement Placement
	Width     float32
	// ManualTrigger lets the caller handle anchor activation and set open directly.
	ManualTrigger bool
	// InitialFocus targets a control in the popup on opening. ReturnFocus
	// targets a control in the same window on closing. Outside presses
	// leave focus with the control under the pointer.
	InitialFocus, ReturnFocus *ui.Handle
	// OnOpenChange runs before a user request updates open. Return false to
	// keep the current state. Changes the caller makes directly apply silently.
	OnOpenChange func(open bool, reason PopoverChangeReason) bool
}

type popoverFocus struct {
	shown, closedOutside bool
	pending              *ui.Handle
	pendingOpen          bool
}

type popoverCloseKey struct{}
type popoverFocusObserverKey uint64

// InWindowPopover toggles on an anchor click and closes on Escape or an outside press.
// The returned panel's Dismissed reports a native dismissal request; open
// reflects the result after OnOpenChange.
func InWindowPopover(c *ui.Context, anchor ui.Element, open *bool, p PopoverProps, content func()) ui.Element {
	if open == nil || !anchor.Valid() {
		return ui.Element{}
	}
	if !p.ManualTrigger && anchor.Clicked() {
		p.requestOpenChange(open, !*open, PopoverTriggerPress)
	}
	// Keep the native dismissal request separate from the caller's state so a
	// rejected dismissal leaves the same panel and its input state in place.
	shown := *open
	var closePressed bool
	panel := ui.PopoverBase(c, anchor, &shown, func(panel ui.Element) {
		popupSurface(c, panel, popupstyle.Popover)
		attach(panel, anchor, p.Placement, 4)
		width := float32(288)
		if p.Width > 0 {
			width = p.Width
		}
		panel.Width(width).MaxWidthPercent(100).Children(func() {
			scope := ui.Local(c.Root(), popoverCloseKey{}, func() *bool { return nil })
			previous := *scope
			*scope = &closePressed
			defer func() { *scope = previous }()
			theme.WithSurface(c, theme.TokensOf(c).Popover, content)
		})
	})
	var reason PopoverChangeReason
	if *open {
		switch {
		case closePressed:
			reason = PopoverClosePress
		case !shown:
			reason = PopoverEscape
			if panel.PressedOutside() {
				reason = PopoverOutsidePress
			}
		}
		if reason != 0 {
			p.requestOpenChange(open, false, reason)
		}
	}
	focus := ui.Local(anchor, "shadcn.popover.focus", func() popoverFocus { return popoverFocus{} })
	if panel.Valid() {
		if !*open {
			focus.closedOutside = reason == PopoverOutsidePress
			c.Invalidate()
		} else {
			focus.closedOutside = false
			if !focus.shown {
				focus.pending, focus.pendingOpen = p.InitialFocus, true
			}
		}
	} else {
		if focus.shown && !focus.closedOutside {
			focus.pending, focus.pendingOpen = p.ReturnFocus, false
		}
		focus.closedOutside = false
	}
	focus.shown = panel.Valid()
	if focus.pendingOpen != *open {
		focus.pending = nil
	}
	if focus.pending != nil {
		focusPopoverTarget(c, anchor, open, focus)
	}
	anchor.Expanded(*open)
	return panel
}

// InWindowPopoverClose makes a button inside the current InWindowPopover's
// content request dismissal with PopoverClosePress. The button keeps its look.
func InWindowPopoverClose(c *ui.Context, button ui.Element) ui.Element {
	scope := ui.Local(c.Root(), popoverCloseKey{}, func() *bool { return nil })
	if *scope != nil && button.Clicked() {
		**scope = true
	}
	return button
}

func focusPopoverTarget(c *ui.Context, anchor ui.Element, open *bool, focus *popoverFocus) {
	// Wait for layout. A target may be built after the popover or hidden by
	// this update. Do not leave a pending focus request for a future mount.
	services := c.Services()
	c.Root().Children(func() {
		ui.Box(c.Key(popoverFocusObserverKey(anchor.ID()))).Absolute().Left(0).Top(0).Size(1, 1).IgnoreInput(true).AccessHidden(true).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				target := focus.pending
				focus.pending = nil
				if target == nil || *open != focus.pendingOpen {
					return
				}
				element := c.Resolve(*target)
				if bounds := element.Bounds(); bounds.W > 0 && bounds.H > 0 && !element.IsDisabled() {
					target.Focus(c)
					services.Invalidate()
				}
			})
	})
}

func (p PopoverProps) requestOpenChange(open *bool, next bool, reason PopoverChangeReason) {
	if p.OnOpenChange != nil && !p.OnOpenChange(next, reason) {
		return
	}
	*open = next
}
