package desktop

import (
	"errors"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type SelectWithProps struct {
	Popup           PopoverProps
	ListFontSize    float32
	DirectionSource func() ui.Direction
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
	ItemContent  func(control.Option)
	ValueContent func(control.SelectValueView)
}

// SelectView supplies options, handlers and renderers in the current window's
// build. Capture application state, and build any UI with the received Context.
// A nil Options slice is treated as an empty collection.
type SelectView func() SelectViewProps

// SelectWith mounts the trigger in the parent and the listbox in a child window.
func SelectWith(host *Host, key string, state *ui.Signal[control.SelectState], p SelectWithProps, view SelectView) (ui.Element, error) {
	c := ui.Current()
	if key == "" || state == nil || view == nil {
		return ui.Element{}, errors.New("desktop: SelectWith needs a key, state signal and view")
	}
	host = resolveHost(host)
	props := view()
	if props.Root.Options == nil {
		props.Root.Options = []control.Option{}
	}
	var anchor ui.Element
	var setupErr error
	control.SelectRoot(state, props.Root, func(scope *control.SelectScope) {
		anchor = scope.HostedTrigger(props.Trigger, props.Placeholder, props.ValueContent)
		if host == nil || host.backend == nil {
			err := errors.New("desktop: SelectWith requires a parent-bound Host")
			ui.Watch(func() bool { return state.Get().Open }, func(on, _ bool) {
				if on {
					state.Update(func(next control.SelectState) control.SelectState { next.Open = false; return next })
					if p.Popup.OnError != nil {
						p.Popup.OnError(err)
					}
				}
			})
			return
		}
		open := ui.NewSignal(state.Peek().Open)
		pointer := ui.NewSignal(control.SelectHostedPointer{})
		var captured *ui.Signal[control.SelectHostedPointer]
		originSource, canCapture := host.backend.(interface{ SelectPointerOrigin() (ui.Point, bool) })
		if canCapture {
			if _, known := originSource.SelectPointerOrigin(); known {
				captured = scope.CaptureHostedPointer()
			}
		}
		themeTokens := theme.TokensReader()
		var alignment selectAlignment
		direction := p.DirectionSource
		if direction == nil {
			direction = func() ui.Direction { return anchorDirection(c, anchor) }
		}
		rtl := func() bool { return direction() == ui.RightToLeft }
		if p.AlignItemWithTrigger {
			scope.ObserveHostedValue(func(trigger, value ui.Rect) {
				zoom := c.Zoom()
				if alignment.observeValue(nativeAnchorDIPs(trigger, zoom), nativeAnchorDIPs(value, zoom), rtl()) {
					if e := host.entries[key]; e != nil {
						e.geometryRevision.Update(func(v uint64) uint64 { return v + 1 })
						host.Refresh(key)
					}
				}
			})
		}
		popup := p.Popup
		popup.Plain, popup.SystemStyle, popup.ManualTrigger = true, false, true
		popup.replaceOwner = true
		removed := popup.onAnchorRemoved
		popup.onAnchorRemoved = func() {
			state.Update(func(next control.SelectState) control.SelectState { next.Open = false; return next })
			if removed != nil {
				removed()
			}
		}
		popup.NonFocusable, popup.IgnoreMouseEvents = false, false
		popup.keepFocusOnNativeDismiss = true
		popup.FitContent = true
		popup.ContentRole, popup.ContentRoleSet = ui.RoleGroup, true
		popup.menuMotion, popup.menuIdentity = menuMotionPopup, "select:"+key
		popup.menuDirection = direction
		if p.AlignItemWithTrigger {
			resolve := popup.resolvePosition
			popup.resolvePosition = func(props PopoverProps, bounds ui.Rect, zoom float32) (PopoverProps, ui.Rect) {
				if resolve != nil {
					props, bounds = resolve(props, bounds, zoom)
				}
				if e := host.entries[key]; alignment.retainsPlacement(e) {
					props.Placement, props.Side, props.Align = e.spec.Placement, "", ""
				}
				return props, bounds
			}
		}
		popup.showInactive = func() bool { return popup.ShowInactive || captured != nil && captured.Peek().Held }
		if popup.Label == "" {
			popup.Label = props.Trigger.Label
		}
		if popup.Placement == "" && popup.Align == "" {
			popup.Align = PopupAlignStart
		}
		if popup.Width == 0 && popup.Size == nil {
			anchorSize, height := anchor.Size(), popup.Height
			popup.Size = func() (int, int) {
				width := max(selectstyle.Of(themeTokens().Style).MinimumWidth, anchorSize.Get().Width)
				return int(math.Ceil(float64(width * c.Zoom()))), height
			}
		}
		if popup.MaxHeight == 0 {
			popup.MaxHeight = 288
		}
		before := popup.OnBeforeDismiss
		popup.OnBeforeDismiss = func() bool { return (before == nil || before()) && scope.DismissHosted() }
		onError := popup.OnError
		popup.OnError = func(err error) {
			state.Update(func(next control.SelectState) control.SelectState { next.Open = false; return next })
			if onError != nil {
				onError(err)
			}
		}
		dismiss := popup.OnDismiss
		popup.OnDismiss = func() {
			if state.Peek().Open {
				scope.DismissHosted()
			}
			if dismiss != nil {
				dismiss()
			}
		}
		var tab int
		complete := popup.OnOpenChangeComplete
		popup.OnOpenChangeComplete = func(active bool) {
			if !active && tab != 0 {
				direction := tab
				tab = 0
				if p.OnTab != nil {
					p.OnTab(direction < 0)
				}
			}
			if complete != nil {
				complete(active)
			}
		}
		font := control.HostedSelectFont(props.Trigger, p.ListFontSize)
		var childZoom float32 = 1
		setupErr = host.Popover(key, anchor, open, popup, func() {
			childZoom = ui.Untrack(ui.Current().Zoom)
			active := view()
			if active.Root.Options == nil {
				active.Root.Options = []control.Option{}
			}
			disabled := active.Root.DisabledSource
			active.Root.DisabledSource = func() bool { return scope.HostedUnavailable() || disabled != nil && disabled() }
			change := active.Root.OnChange
			active.Root.OnChange = func() {
				if change != nil {
					change()
				}
				c.Post(func() { anchor.SetChanged() })
			}
			control.SelectRoot(state, active.Root, func(child *control.SelectScope) {
				var position func(control.SelectListGeometry) float32
				touch := scope.HostedOpenedByTouch()
				if p.AlignItemWithTrigger && !touch {
					position = func(geometry control.SelectListGeometry) float32 {
						alignment.arrowHeight = selectstyle.Of(themeTokens().Style).ArrowHeight()
						return alignment.position(host.entries[key], geometry, childZoom, rtl())
					}
				}
				child.HostedList(control.SelectHostedListProps{
					Label: popup.Label, Trigger: active.Trigger, ResolvedFont: font, MaxHeight: float32(popup.MaxHeight),
					OpenFromEnd: scope.HostedOpenFromEnd(), ItemContent: active.ItemContent, Position: position,
					Pointer: pointer, OpenedByTouch: touch,
					GeometryRevision: func() uint64 {
						if e := host.entries[key]; e != nil {
							return e.geometryRevision.Get()
						}
						return 0
					},
					OnTab: func(backward bool) {
						if p.OnTab == nil {
							return
						}
						tab = 1
						if backward {
							tab = -1
						}
						if e := host.entries[key]; e != nil {
							e.props.NoFocusRestore = true
						}
					},
				})
			})
		})
		if setupErr != nil {
			return
		}
		anchor.HasPopup(ui.PopupListBox)
		ui.Watch(func() [2]bool { return [2]bool{state.Get().Open, scope.HostedUnavailable()} }, func(next, _ [2]bool) {
			on := next[0] && !next[1]
			if on {
				if e := host.entries[key]; e != nil {
					e.props.NoFocusRestore = p.Popup.NoFocusRestore
				}
				alignment.hasItem = false
			} else {
				pointer.Set(control.SelectHostedPointer{})
				if next[0] {
					scope.CancelHostedOpen()
				}
			}
			open.Set(on)
		})
		if captured != nil {
			ui.Watch(captured.Get, func(event, _ control.SelectHostedPointer) {
				if !state.Peek().Open || !event.Moved && !event.Released {
					return
				}
				e := host.entries[key]
				if e == nil {
					return
				}
				origin, known := originSource.SelectPointerOrigin()
				surface, ok := e.surface.(GeometrySurface)
				if !known || !ok {
					if event.Released && !event.Canceled {
						host.Focus(key)
					}
					return
				}
				trigger, body, valid := surface.Geometry()
				event.Point = ui.Point{X: origin.X + event.Point.X*c.Zoom(), Y: origin.Y + event.Point.Y*c.Zoom()}
				if valid && body.Contains(event.Point) && !event.Canceled {
					event.Point = ui.Point{X: (event.Point.X - body.X) / childZoom, Y: (event.Point.Y - body.Y) / childZoom}
					pointer.Set(event)
					if event.Released {
						c.Post(func() {
							if host.entries[key] == e && state.Peek().Open && !scope.HostedUnavailable() {
								host.Focus(key)
							}
						})
					}
				} else if event.Released {
					trigger = ui.Rect{X: trigger.X - 2, Y: trigger.Y - 2, W: trigger.W + 4, H: trigger.H + 4}
					if event.Canceled || valid && !trigger.Contains(event.Point) {
						scope.CancelHostedOpen()
					} else {
						host.Focus(key)
					}
				}
			})
		}
	})
	return anchor, setupErr
}

func anchorDirection(c *ui.Context, anchor ui.Element) ui.Direction {
	// Direction tracks the window's layout direction. Read it again in the
	// anchor's element scope to honor a direction applied to an ancestor.
	direction := c.Direction()
	anchor.Children(func() { direction = ui.Untrack(c.Direction) })
	return direction
}
