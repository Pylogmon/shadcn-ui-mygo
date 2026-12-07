package overlay

import (
	"sync"

	s "github.com/egoist/mygo/style"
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
	// PopoverTrapFocus confines keyboard focus when there is a close action.
	// The native scope also blocks background pointer input and scrolling.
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
	InitialFocus, ReturnFocus *ui.Element
	// OnOpenChange runs before a user request updates open. Return false to
	// keep the current state. Changes the caller makes directly apply silently.
	OnOpenChange func(open bool, reason PopoverChangeReason) bool
	// ConfigurePanel styles or observes the mounted popup surface.
	ConfigurePanel func(ui.Element)
}

type popoverContent struct {
	close    func()
	hasClose bool
}

var popoverContents sync.Map // map[*ui.Context]*popoverContent

// InWindowPopover places content next to its anchor while open.
func InWindowPopover(anchor ui.Element, open *ui.Signal[bool], p PopoverProps, content func()) {
	if open == nil || !anchor.Valid() {
		return
	}
	c := ui.Current()
	settlePopupMotionOnPreferenceChange()
	request := func(next bool, reason PopoverChangeReason) {
		if open.Peek() == next || (p.OnOpenChange != nil && !p.OnOpenChange(next, reason)) {
			return
		}
		open.Set(next)
		if !next && (reason != PopoverOutsidePress || p.Mode == PopoverModal) {
			c.After(0, func() {
				if open.Peek() || !anchor.Valid() {
					return
				}
				target := anchor
				if p.ReturnFocus != nil && p.ReturnFocus.Valid() {
					target = *p.ReturnFocus
				}
				target.Focus()
			})
		}
	}
	anchor.Expanded(open)
	if !p.ManualTrigger {
		anchor.OnClick(func() { request(!open.Peek(), PopoverTriggerPress) })
	}
	gap := float32(4)
	if p.SideOffset != nil && finitePopupOffset(*p.SideOffset) {
		gap = *p.SideOffset
	}
	ui.Show(open, func() {
		place, offset := popupPlacement(anchor, p.Placement, p.Align, gap, p.AlignOffset)
		if p.Mode == PopoverModal {
			ui.Overlay(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).
					AccessHidden(true).HitTest(func(x, y float32, _ ui.Rect) bool {
					a := anchor.Bounds()
					return x < a.X || x >= a.X+a.W || y < a.Y || y >= a.Y+a.H
				}).OnPointer(func(e ui.PointerEvent) {
					if e.Kind == ui.PointerPress && e.Button == 0 {
						request(false, PopoverOutsidePress)
					}
				})
			})
		}
		ui.AttachTo(anchor, place, func(panel ui.Element) {
			style := popupSurface(panel, popupstyle.Popover)
			width := p.Width
			if width <= 0 {
				width = 288
			}
			panel.Role(ui.RolePopup).Style(s.Width(width), s.MaxWidth(s.Percent(100))).
				OverlayShortcut(0, ui.KeyEscape, func() { request(false, PopoverEscape) }).
				OnPressOutside(func() { request(false, PopoverOutsidePress) })
			popupEntryMotion(panel, place, offset, p.Mode == PopoverNonModal)
			if p.ConfigurePanel != nil {
				p.ConfigurePanel(panel)
			}
			scope := &popoverContent{close: func() { request(false, PopoverClosePress) }}
			var body ui.Element
			panel.Children(func() {
				body = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Shrink(1), s.Gap(func() float32 { return style().Gap }))
				body.Children(func() {
					previous, nested := popoverContents.Swap(c, scope)
					defer func() {
						if nested {
							popoverContents.Store(c, previous)
						} else {
							popoverContents.Delete(c)
						}
					}()
					theme.WithSurface(theme.TokensOf().Popover, content)
				})
			})
			if p.Mode != PopoverNonModal && scope.hasClose {
				body.Modal()
				if p.Mode == PopoverModal && !p.ManualTrigger {
					// The modal layer owns pointer dispatch. Leave the painted
					// trigger's rectangle available as a dismissal affordance.
					ui.Overlay(func() {
						ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).
							AccessHidden(true).HitTest(func(x, y float32, _ ui.Rect) bool {
							return anchor.Bounds().Contains(ui.Point{X: x, Y: y})
						}).OnClick(func() { request(false, PopoverTriggerPress) })
					})
				}
			}
			anchor.Controls(panel)
			ui.OnCleanup(func() { anchor.Controls(ui.Element{}) })
			if p.InitialFocus != nil && p.InitialFocus.Valid() {
				p.InitialFocus.AutoFocus()
			}
		})
	})
}

// InWindowPopoverClose binds a button to the popover that owns it.
func InWindowPopoverClose(button ui.Element) ui.Element {
	if raw, ok := popoverContents.Load(ui.Current()); ok {
		content := raw.(*popoverContent)
		content.hasClose = true
		button.OnClick(content.close)
	}
	return button
}
