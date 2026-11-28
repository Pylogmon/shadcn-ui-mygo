package desktop

import (
	"errors"
	"math"
	"runtime"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type SelectWithProps struct {
	Popup        PopoverProps
	ListFontSize float32
	// AlignItemWithTrigger aligns the opening item's value with the trigger
	// when the window backend can position both on the same screen-DIP plane.
	AlignItemWithTrigger bool
	// OnTab can focus the corresponding adjacent parent control after the
	// flyout closes. Without it, dismissal restores focus to the trigger.
	OnTab func(backward bool)
}

type SelectViewProps struct {
	Root         control.SelectRootProps
	Trigger      control.SelectTriggerProps
	Placeholder  string
	ItemContent  func(*ui.Context, control.Option)
	ValueContent func(*ui.Context, control.SelectValueView)
}

// SelectView supplies options, handlers and renderers in the current window's
// build. Capture application state, and build any UI with the received Context.
// A nil Options slice is treated as an empty collection.
type SelectView func(*ui.Context) SelectViewProps

type hostedSelectState struct {
	host                                     *Host
	key                                      string
	owner                                    *control.SelectState
	options                                  []control.Option
	values                                   []string
	value                                    control.SelectSelection
	unselected                               control.SelectSelection
	listFont, triggerFont                    float32
	size                                     control.Size
	style                                    theme.Style
	multiple, changed, dismiss, nativeClosed bool
	tab                                      int
	revision                                 uint64
	alignment                                selectAlignment
	pointer                                  selectPointerTransfer
	showInactive, focusAfterPointer          bool
}

type selectPointerTransfer struct {
	entry      *entry
	generation uint64
	event      control.SelectHostedPointer
}

func (s *hostedSelectState) Close() error {
	if s.host != nil && s.owner != nil {
		if e := s.host.entries[s.key]; e != nil && e.open == &s.owner.Open {
			s.host.closeEntry(e)
			delete(s.host.entries, s.key)
			s.host.backend.InvalidateParent()
		}
	}
	s.owner, s.host = nil, nil
	return nil
}

// SelectWith opens a styled listbox in an independent Flyout. It supports rich
// option/trigger rendering, multiple selection, and cancelable changes using
// the same selection state as control.SelectWith. Popup.Side, Popup.Align and
// Popup.Placement control where the window attaches.
func SelectWith(c *ui.Context, host *Host, key string, state *control.SelectState, p SelectWithProps, view SelectView) (ui.Element, error) {
	if c == nil || !c.Valid() || key == "" || state == nil || view == nil {
		return ui.Element{}, errors.New("desktop: SelectWith needs a live Context, stable key, state and window-owned view")
	}
	host = resolveHost(c, host)
	// The mount is separate from SelectRoot's state-keyed runtime. It releases
	// the old surface even if this position is immediately rebound.
	mount := ui.Box(c).Absolute().Size(0, 0).IgnoreInput(true).AccessHidden(true)
	s := ui.Local(mount, "desktop.select-with", func() hostedSelectState { return hostedSelectState{} })
	if s.owner != state || s.host != host || s.key != key {
		s.Close()
		*s = hostedSelectState{host: host, key: key, owner: state}
	}
	props := view(c)
	if props.Root.Options == nil {
		props.Root.Options = []control.Option{}
	}
	if s.nativeClosed && s.dismiss {
		state.Open = true // Give the current handler the actual dismissal request.
	}
	dismiss := s.dismiss
	s.dismiss, s.nativeClosed = false, false
	var anchor ui.Element
	var popupErr error
	control.SelectRoot(c, state, props.Root, func(scope *control.SelectScope) {
		trigger, fromEnd := scope.HostedTrigger(c, props.Trigger, props.Placeholder, props.ValueContent, dismiss)
		anchor = trigger
		if s.changed {
			anchor.SetChanged()
			s.changed = false
		}
		if dismiss && !state.Open && p.Popup.OnDismiss != nil {
			p.Popup.OnDismiss()
		}
		if host == nil || host.backend == nil {
			if state.Open {
				state.Open = false
				popupErr = errors.New("desktop: opening SelectWith requires a parent-bound Host")
			}
			return
		}
		var pointer control.SelectHostedPointer
		var capturing, pointerOriginKnown bool
		if originSource, ok := host.backend.(interface{ SelectPointerOrigin() (ui.Point, bool) }); ok {
			origin, known := originSource.SelectPointerOrigin()
			pointerOriginKnown = known
			if known || s.showInactive {
				pointer, capturing = scope.CaptureHostedPointer()
				pointer.Point = ui.Point{X: origin.X + pointer.Point.X*c.Zoom(), Y: origin.Y + pointer.Point.Y*c.Zoom()}
			}
		}
		if !state.Open {
			s.pointer = selectPointerTransfer{}
			s.showInactive, s.focusAfterPointer = false, false
		} else if capturing {
			// Keep this creation option stable after focus moves to the child.
			s.showInactive = true
		}
		profile := theme.TokensOf(c).Style.Normalized()
		look := selectstyle.Of(profile)
		s.sync(props, state, p.ListFontSize, profile)
		touchOpen := scope.HostedOpenedByTouch()
		alignItem := p.AlignItemWithTrigger && !touchOpen
		var position func(*ui.Context, control.SelectListGeometry) float32
		if alignItem && state.Open {
			s.alignment.arrowHeight = look.ArrowHeight()
			zoom, rtl := c.Zoom(), c.Direction() == ui.RightToLeft
			scope.ObserveHostedValue(func(trigger, value ui.Rect) {
				if s.alignment.observeValue(nativeAnchorDIPs(trigger, zoom), nativeAnchorDIPs(value, zoom), rtl) {
					host.Refresh(key)
				}
			})
			position = func(child *ui.Context, layout control.SelectListGeometry) float32 {
				return s.alignment.position(host.entries[key], layout, child.Zoom(), rtl)
			}
		} else {
			if s.alignment.hasItem && state.Open {
				if e := host.entries[key]; e != nil && e.surface != nil {
					e.surface.SetAnchor(e.spec.Anchor) // Restore ordinary side placement in place.
				}
			}
			s.alignment = selectAlignment{}
		}
		popup := p.Popup
		popup.Plain, popup.SystemStyle, popup.ManualTrigger = true, false, true
		popup.NonFocusable, popup.IgnoreMouseEvents = false, false
		popup.ShowInactive = s.showInactive
		popup.FitContent = true
		popup.ContentRole = ui.RoleGroup
		popup.menuMotion, popup.menuIdentity = menuMotionPopup, "select:"+key
		if popup.Label == "" {
			popup.Label = props.Trigger.Label
		}
		if popup.Placement == "" && popup.Align == "" {
			entry := host.entries[key]
			if popup.Side == "" && alignItem && entry != nil &&
				entry.spec.Placement != menuPlacement("", c.Direction()) && s.alignment.retainsPlacement(entry) {
				// Exact alignment controls the position of this live surface.
				// Its native fallback is immutable and can stay on this edge.
				popup.Placement = entry.spec.Placement
			} else {
				popup.Align = PopupAlignStart
			}
		}
		if popup.Width == 0 {
			minimum := look.MinimumWidth * c.Zoom()
			popup.Width = int(math.Ceil(float64(max(minimum, anchor.Bounds().W*c.Zoom()))))
		}
		if popup.MaxHeight == 0 {
			popup.MaxHeight = 288
		}
		popup.Revision += s.revision
		popup.NoFocusRestore = popup.NoFocusRestore || s.tab != 0 && p.OnTab != nil
		popup.OnDismiss = func() { s.dismiss, s.nativeClosed = true, true }
		// The child obtains its own current options and handlers from view. No
		// parent Element, Scope or returned renderer crosses the window boundary.
		label, maxHeight, font := popup.Label, float32(popup.MaxHeight), p.ListFontSize
		oldEntry := host.entries[key]
		var generation uint64
		if oldEntry != nil {
			generation = oldEntry.generation
		}
		popupErr = host.Popover(c, key, anchor, &state.Open, popup, func(child *ui.Context) {
			buildHostedSelect(child, state, s, view, label, maxHeight, font, fromEnd, touchOpen, position)
		})
		if current := host.entries[key]; position != nil && current != nil && (current != oldEntry || current.generation != generation) {
			host.Refresh(key)
		}
		if popupErr != nil {
			state.Open = false
			host.Close(key)
		}
		if state.Open && capturing {
			s.sendPointer(c, scope, pointer, pointerOriginKnown)
		}
		if s.focusAfterPointer {
			s.focusAfterPointer = false
			if state.Open {
				host.Focus(key)
			}
		}
		installSelectionDismiss(host, key, func() { s.dismiss = true })
		if s.tab != 0 && !state.Open && !host.IsPresent(key) {
			backward := s.tab < 0
			s.tab = 0
			if p.OnTab != nil {
				p.OnTab(backward)
			}
		} else if state.Open {
			s.tab = 0
		}
		anchor.HasPopup(ui.PopupListBox)
	})
	return anchor, popupErr
}

func (s *hostedSelectState) sendPointer(c *ui.Context, scope *control.SelectScope, event control.SelectHostedPointer, originKnown bool) {
	if !event.Moved && !event.Released {
		return
	}
	e := s.host.entries[s.key]
	var anchor, content ui.Rect
	var known bool
	if originKnown && e != nil {
		if geometry, ok := e.surface.(GeometrySurface); ok {
			anchor, content, known = geometry.Geometry()
		}
	}
	if event.Released && (event.Canceled || known && !content.Contains(event.Point.X, event.Point.Y)) {
		// Include the upstream 2-DIP tolerance for releasing on the trigger.
		anchor = ui.Rect{X: anchor.X - 2, Y: anchor.Y - 2, W: anchor.W + 4, H: anchor.H + 4}
		if event.Canceled || !anchor.Contains(event.Point.X, event.Point.Y) {
			scope.CancelHostedOpen()
			c.Invalidate()
		}
		known = false
	}
	if !known {
		hadPointer := s.pointer.entry != nil
		s.pointer = selectPointerTransfer{}
		s.focusAfterPointer = event.Released && !event.Canceled
		if hadPointer {
			s.host.Refresh(s.key)
		}
		return
	}
	transfer := selectPointerTransfer{entry: e, generation: e.generation, event: event}
	if s.pointer != transfer {
		s.pointer = transfer
		s.host.Refresh(s.key)
	}
}

func (s *hostedSelectState) childPointer(c *ui.Context) (*control.SelectHostedPointer, bool) {
	transfer := s.pointer
	if transfer.entry == nil {
		return nil, false
	}
	e := s.host.entries[s.key]
	if transfer.entry != e || transfer.generation != e.generation || e.closing {
		s.pointer = selectPointerTransfer{}
		return nil, transfer.event.Released
	}
	event := transfer.event
	if event.Released {
		s.pointer = selectPointerTransfer{}
	}
	if geometry, ok := e.surface.(GeometrySurface); ok {
		if _, content, known := geometry.Geometry(); known && content.Contains(event.Point.X, event.Point.Y) {
			zoom := c.Zoom()
			event.Point = ui.Point{X: (event.Point.X - content.X) / zoom, Y: (event.Point.Y - content.Y) / zoom}
			return &event, event.Released
		}
	}
	return nil, event.Released
}

func (s *hostedSelectState) sync(p SelectViewProps, state *control.SelectState, listFont float32, profile theme.Style) {
	// NaN is normalized by the font resolver and must not invalidate forever.
	listFont, triggerFont := validSelectFont(listFont), validSelectFont(p.Trigger.FontSize)
	var unselected control.SelectSelection
	if p.Root.UnselectedValue != nil {
		unselected = control.SelectSelection{Value: *p.Root.UnselectedValue, Valid: true}
	}
	if slices.Equal(s.options, p.Root.Options) && slices.Equal(s.values, state.Values) && s.value == state.Value && s.unselected == unselected &&
		s.multiple == p.Root.Multiple && s.listFont == listFont && s.triggerFont == triggerFont && s.size == p.Trigger.Size && s.style == profile {
		return
	}
	s.options, s.values = slices.Clone(p.Root.Options), slices.Clone(state.Values)
	s.value, s.unselected, s.multiple = state.Value, unselected, p.Root.Multiple
	if s.style != profile || s.size != p.Trigger.Size {
		s.alignment.hasItem = false
	}
	s.listFont, s.triggerFont, s.size, s.style = listFont, triggerFont, p.Trigger.Size, profile
	s.revision++
}

func validSelectFont(size float32) float32 {
	if size <= 0 || math.IsNaN(float64(size)) || math.IsInf(float64(size), 0) {
		return 0
	}
	return size
}

func buildHostedSelect(c *ui.Context, state *control.SelectState, s *hostedSelectState, view SelectView, label string, maxHeight, font float32, fromEnd, touchOpen bool, position func(*ui.Context, control.SelectListGeometry) float32) {
	props := view(c)
	if props.Root.Options == nil {
		props.Root.Options = []control.Option{}
	}
	before, values := state.Value, slices.Clone(state.Values)
	pointer, released := s.childPointer(c)
	control.SelectRoot(c, state, props.Root, func(scope *control.SelectScope) {
		var place func(control.SelectListGeometry) float32
		if position != nil {
			place = func(layout control.SelectListGeometry) float32 { return position(c, layout) }
		}
		panel := scope.HostedList(c, control.SelectHostedListProps{
			Label: label, Trigger: props.Trigger, FontSize: font, MaxHeight: maxHeight, OpenFromEnd: fromEnd, ItemContent: props.ItemContent, Position: place,
			Pointer: pointer, OpenedByTouch: touchOpen,
			OnTab: func(backward bool) {
				s.tab = 1
				if backward {
					s.tab = -1
				}
			},
		})
		frame := menuFrameOf(c)
		if frame.active {
			if runtime.GOOS == "windows" && theme.MenuOf(c).Backdrop(c) == theme.MenuOpaque {
				panel.Shadow(0, 4, 12, 0, ui.RGBA(0, 0, 0, .12))
			}
			popupApplyPose(panel, frame.pose, frame.attachment)
		}
	})
	s.changed = s.changed || before != state.Value || !slices.Equal(values, state.Values)
	if released {
		s.focusAfterPointer = state.Open
		s.host.backend.InvalidateParent()
	}
}
