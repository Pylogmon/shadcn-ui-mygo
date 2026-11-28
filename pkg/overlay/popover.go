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

// PopoverMode controls interaction with the rest of the window while open.
type PopoverMode uint8

const (
	PopoverNonModal PopoverMode = iota
	PopoverModal
	PopoverTrapFocus
)

type PopoverProps struct {
	Placement Placement
	Width     float32
	// Align defaults to start below the trigger and center on other sides.
	Align PopoverAlign
	// SideOffset replaces the default four DIP gap. AlignOffset shifts
	// along the shared edge in DIPs. Positive values go inward from the
	// aligned edge, or toward the logical end when centered.
	SideOffset  *float32
	AlignOffset float32
	// Mode defaults to PopoverNonModal. PopoverModal shields the background
	// from pointer input. Both modal modes trap focus when the content
	// includes InWindowPopoverClose, so the keyboard and assistive
	// technology have a way to close the popup.
	Mode PopoverMode
	// ManualTrigger lets the caller handle anchor activation and set open directly.
	ManualTrigger bool
	// InitialFocus targets a control in the popup on opening. ReturnFocus
	// targets a control in the same window on closing. An outside press
	// that goes through leaves focus with the control under the pointer.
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

type popoverContent struct {
	hasClose, closePressed bool
}

type popoverCloseKey struct{}
type popoverFocusObserverKey uint64
type popoverBackdropKey uint64
type popoverBackdropAnchorKey struct{}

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
	if shown && p.Mode == PopoverModal {
		popoverBackdrop(c, anchor)
	}
	var contents popoverContent
	panel := animatedPopupBase(c, anchor, open, &shown, func(panel ui.Element) {
		style := popupSurface(c, panel, popupstyle.Popover)
		gap := float32(4)
		if p.SideOffset != nil && finitePopupOffset(*p.SideOffset) {
			gap = *p.SideOffset
		}
		side := attachPopup(c, panel, anchor, p.Placement, p.Align, gap, p.AlignOffset)
		popupEntryMotion(c, panel, side)
		width := float32(288)
		if p.Width > 0 {
			width = p.Width
		}
		panel.Width(width).MaxWidthPercent(100).Children(func() {
			scope := ui.Local(c.Root(), popoverCloseKey{}, func() *popoverContent { return nil })
			previous := *scope
			*scope = &contents
			defer func() { *scope = previous }()
			draw := func() { theme.WithSurface(c, theme.TokensOf(c).Popover, content) }
			if p.Mode == PopoverModal || p.Mode == PopoverTrapFocus {
				// The outer panel follows the anchor's focus scope. Apply
				// the new scope to its own contents, after the attachment.
				body := ui.Column(c).FillWidth().MinWidth(0).MinHeight(0).Shrink(1).Gap(style.Gap).Children(draw)
				if contents.hasClose {
					body.Modal().Children(func() {
						ui.Box(c.Key(modalFocusFallbackKey{})).Absolute().Size(0, 0).PassThrough().
							TabStop(false).FocusRing(false).AccessHidden(true)
					})
				}
			} else {
				draw()
			}
		})
	})
	var reason PopoverChangeReason
	if *open {
		switch {
		case contents.closePressed:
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
			focus.closedOutside = reason == PopoverOutsidePress && p.Mode != PopoverModal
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
	scope := *ui.Local(c.Root(), popoverCloseKey{}, func() *popoverContent { return nil })
	if scope != nil {
		scope.hasClose = true
		scope.closePressed = button.Clicked() || scope.closePressed
	}
	return button
}

func popoverBackdrop(c *ui.Context, anchor ui.Element) {
	handle := ui.Local(anchor, popoverBackdropAnchorKey{}, func() ui.Handle { return ui.Handle{} })
	anchor.Bind(handle)
	ui.Overlay(c, func() {
		ui.Box(c.Key(popoverBackdropKey(anchor.ID()))).Absolute().Left(0).Top(0).Right(0).Bottom(0).AccessHidden(true).
			HitTest(func(x, y float32, _ ui.Rect) bool {
				// Use the committed bounds so a moving trigger remains
				// clickable while the backdrop covers the rest of the window.
				return !handle.Bounds(c).Contains(x, y)
			}).Clicked()
	})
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
