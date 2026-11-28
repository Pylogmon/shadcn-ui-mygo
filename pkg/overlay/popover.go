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
)

type PopoverProps struct {
	Placement Placement
	Width     float32
	// ManualTrigger lets the caller handle anchor activation and set open directly.
	ManualTrigger bool
	// OnOpenChange runs before a user request updates open. Return false to
	// keep the current state. Changes the caller makes directly apply silently.
	OnOpenChange func(open bool, reason PopoverChangeReason) bool
}

// InWindowPopover toggles on an anchor click and closes on Escape or an outside press.
// The returned panel's Dismissed reports a native dismissal request; open
// reflects the result after OnOpenChange.
func InWindowPopover(c *ui.Context, anchor ui.Element, open *bool, p PopoverProps, content func()) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	if !p.ManualTrigger && anchor.Clicked() {
		p.requestOpenChange(open, !*open, PopoverTriggerPress)
	}
	// Keep the native dismissal request separate from the caller's state so a
	// rejected dismissal leaves the same panel and its input state in place.
	shown := *open
	panel := ui.PopoverBase(c, anchor, &shown, func(panel ui.Element) {
		popupSurface(c, panel, popupstyle.Popover)
		attach(panel, anchor, p.Placement, 4)
		width := float32(288)
		if p.Width > 0 {
			width = p.Width
		}
		panel.Width(width).MaxWidthPercent(100).Children(func() { theme.WithSurface(c, theme.TokensOf(c).Popover, content) })
	})
	if *open && !shown {
		reason := PopoverEscape
		if panel.PressedOutside() {
			reason = PopoverOutsidePress
		}
		if p.requestOpenChange(open, false, reason) {
			c.Invalidate()
		}
	}
	anchor.Expanded(*open)
	return panel
}

func (p PopoverProps) requestOpenChange(open *bool, next bool, reason PopoverChangeReason) bool {
	if p.OnOpenChange != nil && !p.OnOpenChange(next, reason) {
		return false
	}
	*open = next
	return true
}
