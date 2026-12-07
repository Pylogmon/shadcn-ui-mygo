package navigation

import (
	"errors"
	"math"
	"slices"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// NavigationMenuItem is a route trigger or independently hosted content panel.
// Content receives the CHILD Context and a route action. Its local controls
// survive sibling switches. Use Revision when external closure data changes.
// Zero Height measures content; zero Width inherits NavigationMenuProps.Width.
type NavigationMenuItem struct {
	Key, Label, Description string
	Icon                    *ui.SVG
	Disabled                bool
	Links                   []NavItem
	Columns                 int
	Width, Height           float32
	Content                 func(child *ui.Context, choose func(string))
}

// NavigationMenuOpenReason identifies the input that requested a panel change.
type NavigationMenuOpenReason string

const (
	NavigationMenuTriggerPress   NavigationMenuOpenReason = "trigger-press"
	NavigationMenuTriggerHover   NavigationMenuOpenReason = "trigger-hover"
	NavigationMenuListNavigation NavigationMenuOpenReason = "list-navigation"
	NavigationMenuFocusOut       NavigationMenuOpenReason = "focus-out"
	NavigationMenuEscapeKey      NavigationMenuOpenReason = "escape-key"
	NavigationMenuLinkPress      NavigationMenuOpenReason = "link-press"
	NavigationMenuNativeDismiss  NavigationMenuOpenReason = "native-dismiss"
)

// NavigationMenuOpenChange describes an interaction requesting a different
// open panel. Cancel keeps the current panel and its local controls in place.
type NavigationMenuOpenChange struct {
	Reason   NavigationMenuOpenReason
	canceled bool
}

func (e *NavigationMenuOpenChange) Cancel()        { e.canceled = true }
func (e *NavigationMenuOpenChange) Canceled() bool { return e.canceled }

type NavigationMenuProps struct {
	Items            []NavigationMenuItem
	ItemsSource      func() []NavigationMenuItem
	Label            string
	Width, MaxHeight float32
	Gap              int
	// OpenKey is application-owned. An empty string closes the panel. With
	// nil OpenKey, DefaultOpenKey seeds the component's local state once.
	// The selected route passed to NavigationMenuWith is separate.
	OpenKey        *ui.Signal[string]
	DefaultOpenKey string
	// OnOpenChange reports interaction requests. In controlled mode assign
	// the requested key to OpenKey in this callback to accept it immediately.
	OnOpenChange func(key string, event *NavigationMenuOpenChange)
	// Vertical stacks triggers and uses Up and Down for their focus order.
	// Styled menus open toward logical inline end by default in this mode.
	Vertical       bool
	VerticalSource func() bool
	DisabledSource func() bool
	// Side and Align place the independent panel relative to its active
	// trigger. Align defaults to start; Side defaults to bottom horizontally
	// and logical inline end vertically.
	Side       desktop.PopupSide
	SideSource func() desktop.PopupSide
	Align      desktop.PopupAlign
	// AlignOffset shifts along the alignment axis. SideOffset overrides
	// Gap and accepts zero to join the edges or a negative overlap.
	AlignOffset           float32
	AlignOffsetSource     func() float32
	SideOffset            *int
	OpenDelay, CloseDelay time.Duration
	// Duration defaults to the upstream 350ms viewport/content transition.
	// Negative durations and reduced motion apply changes immediately.
	Duration time.Duration
	// NoLoop stops trigger focus at the first and last enabled triggers.
	NoLoop         bool
	NoLoopSource   func() bool
	Revision       uint64
	RevisionSource func() uint64
	OnSelect       func(string)
	// URL optionally maps activated link keys to destinations. Relative URLs
	// use the parent window's Router when available, even for Flyout links.
	URL    func(key string) string
	Router *ui.Router
	// OnError reports popup creation failures after the menu has mounted.
	OnError func(error)
	// OnTab optionally focuses a neighboring real parent control when Tab
	// crosses a panel boundary. Without it, focus returns to the trigger.
	// Custom content retains native Tab traversal among its own controls.
	OnTab func(backward bool)
}

func (p NavigationMenuProps) loop() bool {
	if p.NoLoopSource != nil {
		return !p.NoLoopSource()
	}
	return !p.NoLoop
}

func (p NavigationMenuProps) vertical() bool {
	if p.VerticalSource != nil {
		return p.VerticalSource()
	}
	return p.Vertical
}

func (p NavigationMenuProps) disabled() bool {
	return p.DisabledSource != nil && p.DisabledSource()
}

func (p NavigationMenuProps) side() desktop.PopupSide {
	side := p.Side
	if p.SideSource != nil {
		side = p.SideSource()
	}
	if p.vertical() && side == "" {
		return desktop.PopupInlineEnd
	}
	return side
}

type navigationIndicatorKey struct{ key string }

const navigationHoverClickGrace = 500 * time.Millisecond

func navigationKey(items []NavigationMenuItem, key string) int {
	for i := range items {
		if items[i].Key == key {
			return i
		}
	}
	return -1
}
func navigationHasPanel(item NavigationMenuItem) bool {
	return item.Content != nil || len(item.Links) > 0
}

func navigationAvailable(items []NavigationMenuItem, index int) bool {
	return index >= 0 && index < len(items) && !items[index].Disabled && navigationHasPanel(items[index])
}

func navigationTriggerKeys(vertical bool, direction ui.Direction) (back, forward ui.Key) {
	if vertical {
		return ui.KeyUp, ui.KeyDown
	}
	if direction == ui.RightToLeft {
		return ui.KeyRight, ui.KeyLeft
	}
	return ui.KeyLeft, ui.KeyRight
}

func navigationTriggerLayout(root ui.Element, vertical bool) ui.Element {
	orientation := ui.Horizontal
	if vertical {
		root.Style(mygostyle.Direction(mygostyle.Vertical), mygostyle.Align(mygostyle.Stretch))
		orientation = ui.Vertical
	}
	return root.Orientation(orientation).FocusGroup(orientation)
}

func navigationNext(items []NavigationMenuItem, index, direction int, loop bool) int {
	for step := 1; step <= len(items); step++ {
		at := index + direction*step
		if !loop && (at < 0 || at >= len(items)) {
			return index
		}
		at = (at%len(items) + len(items)) % len(items)
		if !items[at].Disabled {
			return at
		}
	}
	return -1
}
func navigationRoute(items []NavItem, route string) bool {
	for _, it := range items {
		if it.Key == route || navigationRoute(it.Children, route) {
			return true
		}
	}
	return false
}

type navigationPanelState struct {
	parent                                                                 *ui.Context
	host                                                                   *desktop.Host
	key                                                                    string
	props                                                                  NavigationMenuProps
	open                                                                   *ui.Signal[bool]
	active                                                                 *ui.Signal[string]
	selected                                                               *ui.Signal[string]
	visited                                                                *ui.Set[string]
	observedSide                                                           *ui.Signal[desktop.PopupSide]
	focusRequest                                                           *ui.Signal[uint64]
	items                                                                  *ui.Memo[[]NavigationMenuItem]
	measurements                                                           *ui.Signal[uint64]
	focusRequested                                                         bool
	contacts                                                               map[uint64]bool
	previousActive                                                         string
	handles                                                                map[string]ui.Element
	heights                                                                map[string]float32
	cancelHover                                                            func()
	cancelClose                                                            func()
	hover, suppressed                                                      string
	hoverClickUntil                                                        time.Time
	touch, pointerLock                                                     bool
	childHover, childFocus, focusWindow, keyboard, enterLast, programmatic bool
	focusOut                                                               bool
}

func (s *navigationPanelState) current(key string) bool {
	return !s.props.disabled() && s.open.Peek() && s.active.Peek() == key && (s.props.OpenKey == nil || s.props.OpenKey.Peek() == key)
}

func (s *navigationPanelState) allow(key string, reason NavigationMenuOpenReason) bool {
	if s.current(key) {
		return true
	}
	change := &NavigationMenuOpenChange{Reason: reason}
	if s.props.OnOpenChange != nil {
		s.props.OnOpenChange(key, change)
	}
	return !change.Canceled() && (s.props.OpenKey == nil || s.props.OpenKey.Peek() == key)
}

func (s *navigationPanelState) activate(key string, keyboard, last, programmatic bool) {
	s.stopClose()
	s.stopHover()
	if s.open.Peek() && s.active.Peek() != key {
		s.previousActive = s.active.Peek()
	} else if !s.open.Peek() {
		s.previousActive = ""
	}
	s.active.Set(key)
	s.visited.Add(key)
	s.open.Set(true)
	s.programmatic, s.keyboard = programmatic, keyboard
	s.enterLast, s.focusWindow, s.focusRequested = last, keyboard, false
	s.hoverClickUntil = time.Time{}
	if keyboard {
		s.pointerLock = true
		s.focusRequest.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (s *navigationPanelState) request(index int, reason NavigationMenuOpenReason, keyboard, last bool) bool {
	p, items := s.props, s.items.Get()
	if p.disabled() || !navigationAvailable(items, index) || s.parent.WindowHidden().Peek() ||
		!s.allow(items[index].Key, reason) {
		return false
	}
	if s.host == nil {
		if p.OnError != nil {
			p.OnError(errors.New("navigation: opening NavigationMenuWith requires a parent-bound Host"))
		}
		return false
	}
	s.suppressed = ""
	s.activate(items[index].Key, keyboard, last, false)
	return true
}

func (s *navigationPanelState) close(suppress, restore bool) {
	key := s.active.Peek()
	if suppress {
		s.suppressed = key
	}
	s.stopClose()
	s.stopHover()
	s.open.Set(false)
	s.keyboard, s.focusWindow, s.childHover, s.childFocus = false, false, false, false
	s.observedSide.Set("")
	if restore {
		s.handles[key].Focus()
	}
}

func (s *navigationPanelState) dismiss(reason NavigationMenuOpenReason, suppress, restore bool) bool {
	if !s.current(s.active.Peek()) || !s.allow("", reason) {
		return false
	}
	s.close(suppress, restore)
	return true
}

func (s *navigationPanelState) stopClose() {
	if s.cancelClose != nil {
		s.cancelClose()
		s.cancelClose = nil
	}
}

func (s *navigationPanelState) stopHover() {
	if s.cancelHover != nil {
		s.cancelHover()
		s.cancelHover = nil
	}
}

func (s *navigationPanelState) hoverTrigger(index int, inside bool) {
	if index < 0 || index >= len(s.items.Get()) {
		return
	}
	key := s.items.Get()[index].Key
	if !inside {
		if s.hover == key {
			s.hover = ""
			s.stopHover()
		}
		if s.suppressed == key {
			s.suppressed = ""
		}
		s.queueClose()
		return
	}
	if s.hover == key {
		return
	}
	s.stopHover()
	s.hover = key
	if s.touch || s.pointerLock || key == s.suppressed || !navigationAvailable(s.items.Get(), index) {
		s.queueClose()
		return
	}
	s.stopClose()
	if s.current(key) {
		return
	}
	delay := s.props.OpenDelay
	if delay == 0 {
		delay = 200 * time.Millisecond
	}
	open := func() {
		s.cancelHover = nil
		if s.hover == key && !s.touch && !s.pointerLock && s.request(navigationKey(s.items.Get(), key), NavigationMenuTriggerHover, false, false) {
			s.hoverClickUntil = s.parent.Now().Add(navigationHoverClickGrace)
		}
	}
	if delay < 0 || s.open.Peek() {
		open()
	} else {
		s.cancelHover = s.parent.After(delay, open)
	}
}

func (s *navigationPanelState) queueClose() {
	key := s.active.Peek()
	if !s.open.Peek() || s.programmatic || s.touch || s.childHover || s.childFocus || s.focusWindow ||
		navigationAvailable(s.items.Get(), navigationKey(s.items.Get(), s.hover)) ||
		s.keyboard && s.handles[key].Focused() {
		s.stopClose()
		return
	}
	if s.cancelClose != nil {
		return
	}
	delay := s.props.CloseDelay
	if delay == 0 {
		delay = 300 * time.Millisecond
	}
	close := func() {
		s.cancelClose = nil
		s.dismiss(NavigationMenuTriggerHover, false, false)
	}
	s.cancelClose = s.parent.After(max(0, delay), close)
}

func (s *navigationPanelState) touchPointer() {
	s.touch = true
	s.stopHover()
	s.stopClose()
}

func (s *navigationPanelState) handleContact(event ui.Touch) {
	switch event.Phase {
	case ui.TouchBegan:
		if s.contacts == nil {
			s.contacts = make(map[uint64]bool)
		}
		s.contacts[event.ID] = true
		s.touchPointer()
	case ui.TouchEnded, ui.TouchCanceled:
		delete(s.contacts, event.ID)
	}
}

func (s *navigationPanelState) syncWindow(active, hidden bool) {
	if !s.open.Peek() {
		return
	}
	appActive, appKnown := s.host.ApplicationState()
	if hidden || appKnown && !appActive {
		s.close(false, false)
		return
	}
	if s.focusWindow && !s.focusRequested {
		s.focusRequested = s.host.Focus(s.key)
	}
	focus, known := s.host.FocusState(s.key)
	if focus || !known && s.focusRequested {
		s.focusWindow = false
	}
	inactive := !active && !s.childFocus && !focus && !s.focusWindow && !(appKnown && appActive && s.keyboard && !known)
	if inactive && !s.focusOut {
		s.focusOut = true
		s.dismiss(NavigationMenuFocusOut, false, false)
	} else if !inactive {
		s.focusOut = false
	}
}

// NavigationMenuWith renders route links in a native Flyout. Panels already
// visited during this opening stay mounted while the active panel changes.
func NavigationMenuWith(host *desktop.Host, key string, selected *ui.Signal[string], p NavigationMenuProps) (ui.Element, error) {
	c := ui.Current()
	if c == nil || key == "" || selected == nil {
		return ui.Element{}, errors.New("navigation: NavigationMenuWith needs a live context, stable key and route signal")
	}
	if host == nil {
		host = desktop.HostOf()
	}
	tokens := theme.TokensReader()
	appearance := func() navigationMenuStyle { return navigationMenuStyleOf(tokens().Style) }
	items := ui.NewMemoFunc(func() []NavigationMenuItem {
		if p.ItemsSource != nil {
			return slices.Clone(p.ItemsSource())
		}
		return slices.Clone(p.Items)
	}, nil)

	label := p.Label
	if label == "" {
		label = "Main navigation"
	}
	root := navigationTriggerLayout(ui.Row().Key("navigation-menu:"+key).Style(mygostyle.Align(mygostyle.Center)).Role(ui.RoleNavigation).Label(label), p.vertical()).Disabled(p.disabled)
	if p.VerticalSource != nil {
		ui.Watch(p.vertical, func(vertical, _ bool) {
			axis, align, orientation := mygostyle.Horizontal, mygostyle.Center, ui.Horizontal
			if vertical {
				axis, align, orientation = mygostyle.Vertical, mygostyle.Stretch, ui.Vertical
			}
			root.Style(mygostyle.Direction(axis), mygostyle.Align(align)).Orientation(orientation).FocusGroup(orientation)
		})
	}
	if err := validateNavigationItems(items.Get()); err != nil {
		return root, err
	}
	if !navigationFinite(p.Width, p.MaxHeight, p.AlignOffset) {
		return root, errors.New("navigation: viewport sizes must be finite")
	}
	maxHeight := p.MaxHeight
	if maxHeight <= 0 {
		maxHeight = 480
	}
	wanted := p.DefaultOpenKey
	if p.OpenKey != nil {
		wanted = p.OpenKey.Peek()
	}
	initial := navigationAvailable(items.Get(), navigationKey(items.Get(), wanted))
	if initial && host == nil {
		return root, errors.New("navigation: opening NavigationMenuWith requires a parent-bound Host")
	}
	s := &navigationPanelState{
		parent: c, host: host, key: key, props: p, open: ui.NewSignal(initial),
		active: ui.NewSignal(wanted), selected: selected, visited: ui.NewSet[string](), observedSide: ui.NewSignal(desktop.PopupSide("")),
		focusRequest: ui.NewSignal(uint64(0)), handles: map[string]ui.Element{}, heights: map[string]float32{},
		items: items, measurements: ui.NewSignal(uint64(0)), programmatic: initial,
	}
	if initial {
		s.visited.Add(wanted)
	}
	ui.OnCleanup(func() { s.stopHover(); s.stopClose() })
	choose := func(route string, keepOpen bool) {
		if route == "" {
			return
		}
		navigationChoose(root, c, selected, p, route)
		if !keepOpen {
			s.dismiss(NavigationMenuLinkPress, true, s.keyboard || s.childFocus)
		}
	}
	directionAtMount := c.Direction()
	direction := ui.NewSignal(directionAtMount)
	ui.Watch(c.Direction, func(next, _ ui.Direction) { direction.Set(next) })
	duration := navigationDuration(p)
	transition := &ui.Transition{Animation: ui.Animation{Duration: max(0, duration), Ease: motion.EaseOut}, Pose: duration > 0}
	root.OnShortcut(0, ui.KeyEscape, func() { s.dismiss(NavigationMenuEscapeKey, true, s.keyboard || s.childFocus) })
	root.Children(func() {
		ui.For(items.Get, func(item NavigationMenuItem) string { return item.Key }, func(initial NavigationMenuItem) {
			index := func() int { return navigationKey(items.Get(), initial.Key) }
			read := func() NavigationMenuItem {
				current := items.Get()
				if i := navigationKey(current, initial.Key); i >= 0 {
					return current[i]
				}
				return NavigationMenuItem{Key: initial.Key, Disabled: true}
			}
			item := read()
			hasPanel := navigationHasPanel(item)
			trigger := motion.ApplyTransition(ui.ButtonBase().Key(item.Key).Label(func() string { return read().Label }).Description(func() string { return read().Description }).
				Disabled(func() bool { return read().Disabled }).Style(mygostyle.Align(mygostyle.Center), mygostyle.Cursor(mygostyle.CursorPointer)))
			appearance().applyTrigger(trigger, hasPanel)
			s.handles[item.Key] = trigger
			ui.OnCleanup(func() {
				if s.handles[item.Key] == trigger {
					delete(s.handles, item.Key)
				}
			})
			active := func() bool { return s.open.Get() && s.active.Get() == item.Key }
			current := func() bool { return item.Key == selected.Get() || navigationRoute(read().Links, selected.Get()) }
			navigationCurrent(trigger, current)
			trigger.Style(mygostyle.Dynamic(func() mygostyle.Attr {
				t := tokens()
				attrs := mygostyle.Of(mygostyle.Hover(mygostyle.Background(t.Muted)), mygostyle.FocusVisible(mygostyle.Background(t.Muted)))
				if active() || !hasPanel && current() {
					return mygostyle.Of(attrs, mygostyle.Background(t.Muted.Alpha(.5)))
				}
				return attrs
			}))
			if hasPanel {
				trigger.HasPopup(ui.PopupDialog).Expanded(active)
			} else {
				trigger.Role(ui.RoleLink)
			}
			trigger.OnHover(func(inside bool) { s.hoverTrigger(index(), inside) }).
				OnTouch(s.handleContact).OnPointer(func(ev ui.PointerEvent) {
				if ev.Pointer == ui.PointerTouch {
					s.touchPointer()
				}
			}).OnPointerMove(func(_, _ float32) {
				if len(s.contacts) > 0 {
					return
				}
				if s.pointerLock || s.touch {
					s.pointerLock, s.touch, s.hover = false, false, ""
					s.hoverTrigger(index(), true)
				}
			})
			trigger.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 {
					return false
				}
				s.pointerLock = true
				s.stopHover()
				back, forward := navigationTriggerKeys(p.vertical(), direction.Get())
				openFirst, openLast := ui.KeyDown, ui.KeyUp
				if p.vertical() {
					_, openFirst = navigationTriggerKeys(false, direction.Get())
					openLast = ui.KeyUnknown
				}
				i := index()
				switch ev.Key {
				case back:
					s.moveTrigger(i, -1, p.loop())
				case forward:
					s.moveTrigger(i, 1, p.loop())
				case ui.KeyHome:
					s.moveTrigger(-1, 1, false)
				case ui.KeyEnd:
					s.moveTrigger(len(items.Get()), -1, false)
				case openFirst, openLast:
					if !hasPanel || ev.Key == ui.KeyUnknown {
						return false
					}
					s.request(i, NavigationMenuListNavigation, true, ev.Key == openLast)
				default:
					if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
						s.hoverClickUntil = time.Time{}
					}
					return false
				}
				return true
			}).OnClick(func() {
				if !hasPanel {
					choose(item.Key, false)
				} else if s.current(item.Key) {
					if s.touch || !c.Now().Before(s.hoverClickUntil) {
						s.dismiss(NavigationMenuTriggerPress, true, false)
					}
				} else {
					s.request(index(), NavigationMenuTriggerPress, true, false)
				}
			})
			trigger.Children(func() {
				if item.Icon != nil {
					size := func() float32 { return appearance().icon }
					ui.Icon(item.Icon).Style(mygostyle.Width(size), mygostyle.Height(size))
				}
				ui.Text(func() string { return read().Label }).Style(mygostyle.SingleLine(true))
				if hasPanel {
					ui.Icon(outlined.KeyboardArrowDown()).Style(mygostyle.Width(12), mygostyle.Height(12), mygostyle.Y(1),
						mygostyle.Rotate(func() float32 {
							angle := float32(0)
							if p.vertical() {
								angle = -90
								if direction.Get() == ui.RightToLeft {
									angle = 90
								}
							}
							if active() {
								angle += 180
							}
							return angle
						}), ui.Animate(transition)).AccessHidden(true)
					ui.Show(active, func() {
						marker := ui.Box().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Width(8), mygostyle.Height(8),
							mygostyle.Background(func() mygostyle.Color { return tokens().Border }), mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Radius(tokens().Radius*appearance().indicatorRadius, 0, 0, 0) }), mygostyle.Rotate(45)).
							IgnoreInput(true).AccessHidden(true)
						if duration > 0 {
							marker.Style(ui.Animate(&ui.Transition{Animation: transition.Animation, Match: navigationIndicatorKey{key}, Colors: true}))
						}
						marker.Style(mygostyle.Dynamic(func() mygostyle.Attr {
							reported := s.observedSide.Get()
							if reported == "" {
								reported = p.side()
							}
							return navigationIndicatorPosition(reported, direction.Get())
						}))
					})
				}
			})
		})
	})
	if host == nil {
		return root, nil
	}
	return root, s.mountPopup(root, maxHeight, duration, choose)
}

func validateNavigationItems(items []NavigationMenuItem) error {
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if item.Key == "" || seen[item.Key] {
			return errors.New("navigation: panel items need unique nonempty keys")
		}
		seen[item.Key] = true
		if !navigationFinite(item.Width, item.Height) {
			return errors.New("navigation: panel sizes must be finite")
		}
	}
	return nil
}

func navigationFinite(values ...float32) bool {
	for _, value := range values {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return false
		}
	}
	return true
}

func navigationCurrent(control ui.Element, read func() bool) {
	ui.Watch(read, func(current, _ bool) {
		kind := ui.CurrentNone
		if current {
			kind = ui.CurrentPage
		}
		control.Current(kind)
	})
}

func navigationChoose(root ui.Element, c *ui.Context, selected *ui.Signal[string], p NavigationMenuProps, route string) {
	if selected.Peek() != route {
		selected.Set(route)
		root.SetChanged()
	}
	if p.URL != nil {
		navigateURL(p.Router, c, p.URL(route))
	}
	if p.OnSelect != nil {
		p.OnSelect(route)
	}
}

func (s *navigationPanelState) moveTrigger(index, delta int, loop bool) {
	next := navigationNext(s.items.Get(), index, delta, loop)
	if next < 0 || next == index {
		return
	}
	item := s.items.Get()[next]
	s.handles[item.Key].Focus()
	if s.open.Peek() {
		if navigationHasPanel(item) {
			s.request(next, NavigationMenuListNavigation, true, false)
		} else {
			s.dismiss(NavigationMenuListNavigation, false, false)
		}
	}
}

func (s *navigationPanelState) mountPopup(root ui.Element, maxHeight float32, duration time.Duration, choose func(string, bool)) error {
	p, c := s.props, s.parent
	animation := ui.Animation{Duration: max(0, duration), Ease: motion.EaseOut}
	x, y := ui.NewAnimated(0, animation), ui.NewAnimated(0, animation)
	w, h := ui.NewAnimated(0, animation), ui.NewAnimated(0, animation)
	width, height := ui.NewAnimated(0, animation), ui.NewAnimated(0, animation)
	animate := func(value *ui.Animated, target float32) {
		if duration <= 0 || motion.ReducedIn(c) || value.Get() == 0 {
			value.Jump(target)
		} else if value.Target() != target {
			value.Set(target)
		}
	}
	anchorBounds := func() ui.Rect {
		if w.Get() <= 0 || h.Get() <= 0 {
			return s.handles[s.active.Get()].Bounds()
		}
		return ui.Rect{X: x.Get(), Y: y.Get(), W: w.Get(), H: h.Get()}
	}
	type anchorState struct {
		bounds        ui.Rect
		width, height float32
	}
	sample := func() anchorState {
		key, items := s.active.Get(), s.items.Get()
		at := navigationKey(items, key)
		if !s.open.Get() || !navigationAvailable(items, at) {
			return anchorState{}
		}
		handle := s.handles[key]
		handle.Size().Get()
		s.measurements.Get()
		return anchorState{handle.Bounds(), navigationWidth(p, items[at]), navigationViewportHeight(items[at], s.heights[key], maxHeight)}
	}
	syncAnchor := func(state anchorState) {
		if state.bounds.W <= 0 || state.bounds.H <= 0 {
			return
		}
		animate(x, state.bounds.X)
		animate(y, state.bounds.Y)
		animate(w, state.bounds.W)
		animate(h, state.bounds.H)
		animate(width, state.width)
		animate(height, state.height)
	}
	ui.Watch(sample, func(state, _ anchorState) { syncAnchor(state) })
	var painted anchorState
	root.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if next := ui.Untrack(sample); next != painted {
			painted = next
			c.Post(func() {
				if root.Valid() && s.open.Peek() {
					syncAnchor(painted)
				}
			})
		}
	})
	gap, align := p.Gap, p.Align
	if gap == 0 {
		gap = 8
	}
	if align == "" {
		align = desktop.PopupAlignStart
	}
	err := desktop.NavigationMenuPopover(s.host, s.key, root, s.open, desktop.PopoverProps{
		AnchorBounds: anchorBounds,
		Label:        rootLabel(p.Label), SideSource: p.side, Align: align, Gap: gap, AlignOffset: p.AlignOffset, AlignOffsetSource: p.AlignOffsetSource, SideOffset: p.SideOffset,
		Size: func() (int, int) {
			return max(1, int(math.Ceil(float64(width.Get())))), max(1, int(math.Ceil(float64(height.Get()))))
		},
		ManualTrigger: true, ShowInactive: true, NoFocusRestore: true, ContentRole: ui.RoleGroup, ContentRoleSet: true,
		Revision: p.Revision, RevisionSource: p.RevisionSource,
		OnBeforeDismiss: func() bool { return !s.open.Peek() || s.dismiss(NavigationMenuNativeDismiss, true, false) },
		OnDismiss:       func() { s.close(true, false) },
		OnOpenChangeComplete: func(open bool) {
			if !open && !s.open.Peek() {
				s.visited.Clear()
			} else if open {
				s.syncWindow(c.WindowActive().Peek(), c.WindowHidden().Peek())
			}
		},
		OnError: func(err error) {
			s.close(true, false)
			if p.OnError != nil {
				p.OnError(err)
			}
		},
	}, func() { s.popupView(maxHeight, duration, choose) })
	if err != nil {
		return err
	}
	active, hidden := c.WindowActive(), c.WindowHidden()
	type windowState struct {
		open, active, hidden, focused, appActive, appKnown bool
		focusRequest                                       uint64
		side                                               desktop.PopupSide
	}
	ui.Watch(func() windowState {
		state := windowState{open: s.open.Get(), active: active.Get(), hidden: hidden.Get(), focused: root.FocusWithin(), focusRequest: s.focusRequest.Get()}
		if state.open {
			state.side = s.host.ObservedSide(s.key)
			state.appActive, state.appKnown = s.host.ApplicationState()
		}
		return state
	}, func(next, _ windowState) {
		s.observedSide.Set(next.side)
		if next.open {
			s.syncWindow(next.active, next.hidden)
			s.queueClose()
		}
	})
	syncOpenKey := func() {
		key, items := s.active.Peek(), s.items.Get()
		if p.OpenKey != nil {
			key = p.OpenKey.Peek()
		}
		if !navigationAvailable(items, navigationKey(items, key)) || hidden.Peek() {
			if s.open.Peek() {
				s.close(true, s.childFocus || s.focusWindow)
			}
			return
		}
		if p.OpenKey != nil && !s.current(key) {
			s.activate(key, s.childFocus || s.focusWindow, false, true)
		}
	}
	if p.OpenKey != nil {
		ui.Watch(p.OpenKey.Get, func(_, _ string) { syncOpenKey() })
	}
	if p.DisabledSource != nil {
		ui.Watch(p.disabled, func(disabled, _ bool) {
			if disabled && s.open.Peek() {
				s.close(false, false)
			}
		})
	}
	if p.ItemsSource != nil {
		ui.WatchFunc(s.items.Get, func(items, _ []NavigationMenuItem) { syncOpenKey() }, nil)
	}

	return nil
}

func rootLabel(label string) string {
	if label == "" {
		return "Main navigation"
	}
	return label
}

func (s *navigationPanelState) popupView(maxHeight float32, duration time.Duration, choose func(string, bool)) {
	c := ui.Current()
	p, items := s.props, s.items
	direction := c.Direction()
	tokens := theme.TokensReader()
	style := func() navigationMenuStyle { return navigationMenuStyleOf(tokens().Style) }
	viewport := ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Radius(func() float32 {
			t := tokens()
			return t.Radius * popupstyle.Of(t, popupstyle.NavigationMenu).Radius
		})).
		Role(ui.RoleNavigation).Label(func() string {
		current, key := items.Get(), s.active.Get()
		if at := navigationKey(current, key); at >= 0 {
			return current[at].Label + " links"
		}
		return rootLabel(p.Label) + " links"
	})
	leaveTab := func(backward bool) {
		if s.dismiss(NavigationMenuFocusOut, true, p.OnTab == nil) && p.OnTab != nil {
			p.OnTab(backward)
		}
	}
	ui.Shortcut(0, ui.KeyEscape, func() { s.dismiss(NavigationMenuEscapeKey, true, s.keyboard || s.childFocus) })
	viewport.OnHover(func(inside bool) {
		s.childHover = inside && !s.touch
		s.queueClose()
	}).OnTouch(s.handleContact).OnKey(func(ev ui.KeyEvent) bool {
		key := s.active.Peek()
		if !s.current(key) {
			return false
		}
		current := items.Get()
		at := navigationKey(current, key)
		if at < 0 {
			return false
		}
		if ev.Key == ui.KeyEscape && ev.Mods == 0 {
			s.dismiss(NavigationMenuEscapeKey, true, s.keyboard || s.childFocus)
			return true
		}
		back, forward := navigationTriggerKeys(false, direction)
		if ev.Key == ui.KeyTab && ev.Mods & ^ui.Shift == 0 && current[at].Content == nil {
			leaveTab(ev.Mods&ui.Shift != 0)
			return true
		}
		if ev.Mods != 0 || p.vertical() || c.FocusTakesText() || ev.Key != back && ev.Key != forward {
			return false
		}
		delta := 1
		if ev.Key == back {
			delta = -1
		}
		s.moveTrigger(at, delta, p.loop())
		return true
	})
	visible := func(key string) bool {
		return s.open.Get() && s.active.Get() == key && (p.OpenKey == nil || p.OpenKey.Get() == key)
	}
	visited := func() []string {
		var items []string
		for _, item := range s.items.Get() {
			if s.visited.Has(item.Key) {
				items = append(items, item.Key)
			}
		}
		return items
	}
	entry := map[string]func(bool){}
	var tabbed, backward bool
	viewport.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods & ^ui.Shift == 0 {
			tabbed, backward = true, ev.Mods&ui.Shift != 0
		}
	})
	viewport.Children(func() {
		ui.For(visited, func(key string) string { return key }, func(key string) {
			current := items.Get()
			item := current[navigationKey(current, key)]
			show := func() bool { return visible(item.Key) }
			offset := func() float32 {
				if show() {
					return 0
				}
				travel := navigationWidth(p, item) * .5
				if p.vertical() {
					travel = navigationViewportHeight(item, 0, maxHeight) * .5
				} else if direction == ui.RightToLeft {
					travel = -travel
				}
				if navigationKey(items.Get(), item.Key) < navigationKey(items.Get(), s.active.Get()) {
					return -travel
				}
				return travel
			}
			body := ui.Column().Key(item.Key).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Left(0),
				mygostyle.Width(navigationWidth(p, item)), mygostyle.Dynamic(func() mygostyle.Attr {
					look := style()
					return mygostyle.Of(mygostyle.Padding(look.contentPad), mygostyle.PaddingEnd(look.contentEnd))
				}),
				mygostyle.Opacity(0), mygostyle.When(show, mygostyle.Opacity(1))).
				Role(ui.RoleGroup).Label(item.Label).Disabled(func() bool { return !show() }).DimDisabled(false).
				AccessHidden(func() bool { return !show() }).IgnoreInput(func() bool { return !show() }).Focusable().TabStop(item.Content != nil)
			body.Style(mygostyle.X(func() float32 {
				if p.vertical() {
					return 0
				}
				return offset()
			}), mygostyle.Y(func() float32 {
				if !p.vertical() {
					return 0
				}
				return offset()
			}))
			if duration > 0 {
				transition := ui.Transition{Animation: ui.Animation{Duration: duration, Ease: motion.EaseOut}, Pose: true, Opacity: true}
				var enter []mygostyle.Attr
				if previous := navigationKey(items.Get(), s.previousActive); previous >= 0 {
					delta := float32(1)
					if navigationKey(items.Get(), item.Key) < previous {
						delta = -1
					}
					if p.vertical() {
						enter = append(enter, mygostyle.Y(delta*navigationViewportHeight(item, 0, maxHeight)*.5))
					} else {
						if direction == ui.RightToLeft {
							delta = -delta
						}
						enter = append(enter, mygostyle.X(delta*navigationWidth(p, item)*.5))
					}
				}
				body.Style(motion.Feedback(transition), mygostyle.Enter(append(enter, mygostyle.Opacity(0))...))
			}
			size := body.Size()
			ui.Watch(size.Get, func(box ui.Size, _ ui.Size) {
				if box.Height > 0 && s.heights[item.Key] != box.Height {
					s.heights[item.Key] = box.Height
					s.parent.Post(func() {
						if s.open.Peek() {
							s.measurements.Update(func(n uint64) uint64 { return n + 1 })
						}
					})
				}
			})
			if item.Content == nil {
				body.FocusGroup(ui.Vertical)
			} else {
				body.OnFocus(func(in bool) {
					if in && tabbed && show() {
						leaveTab(backward)
					}
				})
				body.OnShortcut(ui.Shift, ui.KeyTab, func() { leaveTab(true) })
			}
			var links []ui.Element
			body.Children(func() {
				padding := func() float32 { return 2 * style().contentPad }
				scroll := ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill),
					mygostyle.MaxHeight(func() float32 { return max(1, maxHeight-padding()) }), mygostyle.Gap(4))
				if item.Height > 0 {
					scroll.Style(mygostyle.Height(func() float32 { return max(1, min(item.Height, maxHeight)-padding()) }))
				}
				scroll.Children(func() {
					pick := func(route string, keepOpen bool) {
						if s.current(item.Key) {
							choose(route, keepOpen)
						}
					}
					if item.Content != nil {
						item.Content(c, func(route string) { pick(route, false) })
					} else {
						navigationLinks(style(), item.Links, max(1, item.Columns), s.selected, pick, &links, false)
					}
				})
			})
			entry[item.Key] = func(last bool) {
				if len(links) == 0 {
					body.Focus()
				} else if last {
					links[len(links)-1].Focus()
				} else {
					links[0].Focus()
				}
			}
			ui.OnCleanup(func() { delete(entry, item.Key) })
		})
	})
	var focusHandled uint64
	ui.Watch(s.focusRequest.Get, func(pending, _ uint64) {
		if s.open.Peek() && s.keyboard && pending != focusHandled {
			if focus := entry[s.active.Peek()]; focus != nil {
				tabbed = false
				focus(s.enterLast)
				focusHandled = pending
			}
		}
	})
	ui.Watch(viewport.FocusWithin, func(focused, _ bool) {
		if native, known := s.host.FocusState(s.key); known {
			focused = focused && native
		}
		if s.childFocus != focused {
			s.childFocus = focused
			s.syncWindow(s.parent.WindowActive().Peek(), s.parent.WindowHidden().Peek())
			s.queueClose()
		}
	})

	ui.OnCleanup(func() { s.childFocus, s.childHover = false, false })
}
func navigationIndicatorPosition(side desktop.PopupSide, direction ui.Direction) mygostyle.Attr {
	switch side {
	case desktop.PopupInlineStart:
		side = desktop.PopupLeft
		if direction == ui.RightToLeft {
			side = desktop.PopupRight
		}
	case desktop.PopupInlineEnd:
		side = desktop.PopupRight
		if direction == ui.RightToLeft {
			side = desktop.PopupLeft
		}
	}
	switch side {
	case desktop.PopupTop:
		return mygostyle.Of(mygostyle.Top(mygostyle.Offset(-5)), mygostyle.Left(mygostyle.Percent(50)), mygostyle.Margin(0, -4, 0, -4))
	case desktop.PopupLeft:
		return mygostyle.Of(mygostyle.Left(mygostyle.Offset(-5)), mygostyle.Top(mygostyle.Percent(50)), mygostyle.Margin(-4, 0, -4, 0))
	case desktop.PopupRight:
		return mygostyle.Of(mygostyle.Right(mygostyle.Offset(-5)), mygostyle.Top(mygostyle.Percent(50)), mygostyle.Margin(-4, 0, -4, 0))
	default:
		return mygostyle.Of(mygostyle.Bottom(mygostyle.Offset(-5)), mygostyle.Left(mygostyle.Percent(50)), mygostyle.Margin(0, -4, 0, -4))
	}
}

func navigationDuration(p NavigationMenuProps) time.Duration {
	if motion.Reduced() {
		return -1
	}
	if p.Duration == 0 {
		return 350 * time.Millisecond
	}
	return p.Duration
}
func navigationWidth(p NavigationMenuProps, item NavigationMenuItem) float32 {
	width := item.Width
	if width <= 0 {
		width = p.Width
	}
	if width <= 0 {
		width = 480
	}
	return max(160, width)
}

func navigationViewportHeight(item NavigationMenuItem, measured, limit float32) float32 {
	height := item.Height
	if height <= 0 {
		height = measured
	}
	if height <= 0 {
		height = 180
	}
	return max(40, min(limit, height))
}

func navigationLinks(style navigationMenuStyle, items []NavItem, columns int, selected *ui.Signal[string], choose func(string, bool), links *[]ui.Element, disabled bool) {
	t := theme.TokensOf()
	font := theme.ControlFontSize(style.font, 0)
	gap := float32(0)
	if columns > 1 {
		gap = 8
	}
	ui.Box().Style(mygostyle.Columns(mygostyle.Repeat(columns, mygostyle.Fr(1))), mygostyle.Gap(gap), mygostyle.Width(mygostyle.Fill)).Children(func() {
		for _, item := range items {
			if len(item.Children) > 0 {
				ui.Column().Key(item.Key).Style(mygostyle.Gap(4)).Disabled(disabled || item.Disabled).DimDisabled(false).Children(func() {
					ui.Text(item.Label).Style(mygostyle.FontSize(font), mygostyle.FontWeight(500), mygostyle.TextColor(t.MutedForeground), mygostyle.Padding(style.linkPad))
					navigationLinks(style, item.Children, 1, selected, choose, links, disabled || item.Disabled)
				})
				continue
			}
			disabled := disabled || item.Disabled
			link := motion.ApplyTransition(ui.ButtonBase().Key(item.Key).Role(ui.RoleLink).Label(item.Label).Description(item.Description).Disabled(disabled).DimDisabled(false).
				Style(mygostyle.Direction(mygostyle.Vertical), mygostyle.Align(mygostyle.Start), mygostyle.Gap(4), mygostyle.Padding(style.linkPad), mygostyle.Radius(t.Radius*style.linkRadius), mygostyle.FontSize(font), mygostyle.LineHeight(style.line), mygostyle.TextColor(t.PopoverForeground), mygostyle.Cursor(mygostyle.CursorPointer)).FocusRing(false)).Style(mygostyle.MinWidth(0))
			if item.Icon != nil && item.Description == "" {
				link.Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Gap(style.gap), mygostyle.Align(mygostyle.Center))
			}
			if !disabled {
				*links = append(*links, link)
			} else {
				link.Style(mygostyle.Opacity(.5))
			}
			current := func() bool { return item.Key == selected.Get() }
			navigationCurrent(link, current)
			link.Style(mygostyle.When(current, mygostyle.Background(t.Muted.Alpha(.5))),
				mygostyle.Hover(mygostyle.Background(t.Muted)), mygostyle.FocusVisible(mygostyle.Background(t.Muted)))
			link.Children(func() {
				if item.Icon != nil {
					ui.Icon(item.Icon).Style(mygostyle.Width(style.icon), mygostyle.Height(style.icon))
				}
				title := ui.Text(item.Label)
				if item.Description != "" {
					title.Style(mygostyle.FontWeight(500), mygostyle.LineHeight(1))
					ui.Text(item.Description).Style(mygostyle.MaxLines(2), mygostyle.TextColor(t.MutedForeground))
				}
			})
			link.OnClick(func() { choose(item.Key, item.KeepOpen) })
		}
	})
}

// NativeNavigationMenu renders a route menu with the window's menu presentation.
func NativeNavigationMenu(selected *ui.Signal[string], items []NavItem) ui.Element {
	return nativeNavigationMenu(selected, items, NavigationMenuProps{})
}

// NativeNavigationMenuWith builds native menu entries from the route definitions.
func NativeNavigationMenuWith(selected *ui.Signal[string], p NavigationMenuProps) ui.Element {
	items := make([]NavItem, len(p.Items))
	for i, item := range p.Items {
		items[i] = NavItem{Key: item.Key, Label: item.Label, Description: item.Description, Icon: item.Icon, Disabled: item.Disabled, Children: item.Links}
	}
	return nativeNavigationMenu(selected, items, p)
}

func nativeNavigationMenu(selected *ui.Signal[string], items []NavItem, p NavigationMenuProps) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic("navigation: NativeNavigationMenu requires a route signal")
	}
	root := navigationTriggerLayout(ui.Row().Style(mygostyle.Gap(4)).Role(ui.RoleNavigation).Label(rootLabel(p.Label)), p.Vertical)
	activate := func(route string) { navigationChoose(root, c, selected, p, route) }
	var triggers []ui.Element
	direction := c.Direction()
	root.Children(func() {
		for _, item := range items {
			trigger := ui.Button(item.Label).Key(item.Key).Disabled(item.Disabled)
			if len(item.Children) > 0 {
				trigger.Menu(func(menu *ui.Menu) { nativeNavigationItems(menu, item.Children, selected.Peek(), activate) })
			} else {
				trigger.Role(ui.RoleLink).OnClick(func() { activate(item.Key) })
				navigationCurrent(trigger, func() bool { return item.Key == selected.Get() })
			}
			if !item.Disabled {
				at := len(triggers)
				triggers = append(triggers, trigger)
				trigger.OnKey(func(event ui.KeyEvent) bool {
					if event.Mods != 0 {
						return false
					}
					back, forward := navigationTriggerKeys(p.vertical(), direction)
					next := at
					switch event.Key {
					case back:
						next--
					case forward:
						next++
					case ui.KeyHome:
						next = 0
					case ui.KeyEnd:
						next = len(triggers) - 1
					default:
						return false
					}
					if p.loop() {
						next = (next + len(triggers)) % len(triggers)
					}
					if next >= 0 && next < len(triggers) && next != at {
						triggers[next].Focus()
					}
					return true
				})
			}
		}
	})
	return root
}

func nativeNavigationItems(menu *ui.Menu, items []NavItem, selected string, choose func(string)) {
	group := ""
	for _, item := range items {
		if item.Group != "" && item.Group != group {
			group = item.Group
			menu.Item(group).Disabled(true)
		}
		if len(item.Children) > 0 {
			menu.Submenu(item.Label, func(sub *ui.Menu) { nativeNavigationItems(sub, item.Children, selected, choose) }).ID(item.Key).Disabled(item.Disabled)
		} else {
			menu.Item(item.Label).ID(item.Key).Disabled(item.Disabled).Radio(item.Key == selected).OnClick(func() { choose(item.Key) })
		}
	}
}
