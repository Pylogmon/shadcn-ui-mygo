package navigation

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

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
	Label            string
	Width, MaxHeight float32
	Gap              int
	// OpenKey is application-owned. An empty string closes the panel. With
	// nil OpenKey, DefaultOpenKey seeds the component's local state once.
	// The selected route passed to NavigationMenuWith is separate.
	OpenKey        *string
	DefaultOpenKey string
	// OnOpenChange reports interaction requests. In controlled mode assign
	// the requested key to OpenKey in this callback to accept it immediately.
	OnOpenChange func(key string, event *NavigationMenuOpenChange)
	// Vertical stacks triggers and uses Up and Down for their focus order.
	// Styled menus open toward logical inline end by default in this mode.
	Vertical bool
	// Side and Align place the independent panel relative to its active
	// trigger. Align defaults to start; Side defaults to bottom horizontally
	// and logical inline end vertically.
	Side  desktop.PopupSide
	Align desktop.PopupAlign
	// AlignOffset shifts along the alignment axis. SideOffset overrides
	// Gap and accepts zero to join the edges or a negative overlap.
	AlignOffset           float32
	SideOffset            *int
	OpenDelay, CloseDelay time.Duration
	// Duration defaults to the upstream 350ms viewport/content transition.
	// Negative durations and reduced motion apply changes immediately.
	Duration time.Duration
	// NoLoop stops trigger focus at the first and last enabled triggers.
	NoLoop   bool
	Revision uint64
	OnSelect func(string)
	// URL optionally maps activated link keys to destinations. Relative URLs
	// use the parent window's Router when available, even for Flyout links.
	URL func(key string) string
	// OnTab optionally focuses a neighboring real parent control when Tab
	// crosses a panel boundary. Without it, focus returns to the trigger.
	// Custom content retains native Tab traversal among its own controls.
	OnTab func(backward bool)
}

type navigationPanelState struct {
	active                                                                  string
	open, keyboard, enter, enterLast, changed, focusWindow, keyboardPending bool
	suppressed, hoverCandidate                                              string
	observedSide                                                            desktop.PopupSide
	enteredAt, leftAt                                                       time.Time
	hoverClickUntil                                                         time.Time
	protectedClick                                                          string
	childHover, childFocus                                                  bool
	handles                                                                 map[string]*ui.Handle
	heights                                                                 map[string]float32
	mounted                                                                 map[string]bool
	bounds                                                                  map[string]ui.Rect
	revision                                                                uint64
	options, selected                                                       string
	direction                                                               int
	parent                                                                  ui.Services
	tabbed, tabBack                                                         bool
	pointerMoved, pointerLocked, pointerTouch                               bool
	pointerHover                                                            string
	selectLink                                                              func(string)
	disabled                                                                bool
	initialized, popupOpen, programmatic                                    bool
	hoverAttempted, leaveAttempted, focusOut                                bool
	failedKey                                                               string
	failedHost                                                              *desktop.Host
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
		root.Column().AlignItems(ui.Stretch)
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
func navigationOptions(p NavigationMenuProps) string {
	var b strings.Builder
	var links func([]NavItem)
	links = func(items []NavItem) {
		for _, it := range items {
			fmt.Fprintf(&b, "%q/%q/%q/%q/%t/%t/%p;", it.Key, it.Label, it.Description, it.Group, it.Disabled, it.KeepOpen, it.Icon)
			links(it.Children)
		}
	}
	for _, it := range p.Items {
		fmt.Fprintf(&b, "%q/%q/%q/%t/%p/%v/%v/%d;", it.Key, it.Label, it.Description, it.Disabled, it.Icon, it.Width, it.Height, it.Columns)
		fmt.Fprintf(&b, "%t/%p;", it.Content != nil, it.Content)
		links(it.Links)
	}
	fmt.Fprintf(&b, "vertical:%t;revision:%d", p.Vertical, p.Revision)
	return b.String()
}
func (s *navigationPanelState) close(suppress, restore bool) {
	if suppress {
		s.suppressed = s.active
	}
	if restore {
		if h := s.handles[s.active]; h != nil {
			h.Focus()
		}
	}
	s.open, s.keyboard, s.enter, s.focusWindow, s.keyboardPending = false, false, false, false, false
	s.childHover, s.childFocus = false, false
	s.enteredAt, s.leftAt = time.Time{}, time.Time{}
	s.hoverClickUntil = time.Time{}
	s.observedSide = ""
	s.parent.Invalidate()
}

func (s *navigationPanelState) allowOpenChange(p NavigationMenuProps, key string, reason NavigationMenuOpenReason) bool {
	if s.open && key == s.active {
		return true
	}
	if p.OnOpenChange == nil {
		return p.OpenKey == nil || *p.OpenKey == key
	}
	change := &NavigationMenuOpenChange{Reason: reason}
	p.OnOpenChange(key, change)
	s.parent.Invalidate()
	return !change.Canceled() && (p.OpenKey == nil || *p.OpenKey == key)
}

func (s *navigationPanelState) requestOpen(p NavigationMenuProps, index int, reason NavigationMenuOpenReason, keyboard, last bool) bool {
	if s.disabled || !navigationAvailable(p.Items, index) ||
		!s.allowOpenChange(p, p.Items[index].Key, reason) {
		return false
	}
	s.enterLast = last
	s.activate(p.Items, index, keyboard)
	s.programmatic = false
	s.parent.Invalidate()
	return true
}

func (s *navigationPanelState) requestClose(p NavigationMenuProps, reason NavigationMenuOpenReason, suppress, restore bool) bool {
	if !s.open {
		return false
	}
	if p.OpenKey != nil && *p.OpenKey != s.active {
		s.parent.Invalidate()
		return false
	}
	if !s.allowOpenChange(p, "", reason) {
		return false
	}
	s.close(suppress, restore)
	return true
}

func (s *navigationPanelState) syncOpen(p NavigationMenuProps, host *desktop.Host) {
	if s.open && (s.disabled || !navigationAvailable(p.Items, navigationKey(p.Items, s.active))) {
		s.close(false, false)
	}
	if s.disabled || s.initialized && p.OpenKey == nil {
		return
	}
	wanted := p.DefaultOpenKey
	if p.OpenKey != nil {
		wanted = *p.OpenKey
	}
	s.initialized = true
	if s.failedKey != "" && wanted == s.failedKey && host == s.failedHost {
		return
	}
	s.failedKey, s.failedHost = "", nil
	index := navigationKey(p.Items, wanted)
	if !navigationAvailable(p.Items, index) {
		if s.open {
			s.close(true, s.childFocus || s.keyboardPending)
		}
	} else if !s.open || wanted != s.active {
		s.enterLast = false
		s.activate(p.Items, index, s.open && (s.childFocus || s.keyboardPending))
		s.programmatic = true
	}
}

func (s *navigationPanelState) activate(items []NavigationMenuItem, index int, keyboard bool) {
	if s.active != items[index].Key {
		previous := navigationKey(items, s.active)
		s.direction = 1
		if previous > index {
			s.direction = -1
		}
		s.active = items[index].Key
		s.revision++
	}
	s.open, s.keyboard = true, keyboard
	s.mounted[items[index].Key] = true
	s.enteredAt, s.leftAt = time.Time{}, time.Time{}
	s.hoverClickUntil = time.Time{}
	s.leaveAttempted = false
	if keyboard {
		s.enter = true
		s.focusWindow = true
		s.keyboardPending = true
		s.pointerLocked = true
	}
}

// NavigationMenuWith renders shadcn route links and content in a native Flyout
// which may extend beyond the parent. Host lifecycle brackets belong to the
// parent view. selected is a caller-owned route, updated once by a chosen link;
// Changed is reported by the returned root on the next parent frame.
func NavigationMenuWith(c *ui.Context, host *desktop.Host, key string, selected *string, p NavigationMenuProps) (ui.Element, error) {
	if c == nil || !c.Valid() || key == "" || selected == nil {
		return ui.Element{}, errors.New("navigation: NavigationMenuWith needs a live context, stable key and route pointer")
	}
	t := theme.TokensOf(c)
	style := navigationMenuStyleOf(t.Style)
	label := p.Label
	if label == "" {
		label = "Main navigation"
	}
	root := navigationTriggerLayout(ui.Row(c.Key("navigation-menu:"+key)).AlignItems(ui.Center).Role(ui.RoleNavigation).Label(label), p.Vertical)
	s := ui.Local(root, "panels", func() navigationPanelState {
		return navigationPanelState{handles: map[string]*ui.Handle{}, heights: map[string]float32{}, bounds: map[string]ui.Rect{}, mounted: map[string]bool{}}
	})
	s.parent = c.Services()
	appActive, appKnown := false, false
	if host != nil {
		appActive, appKnown = host.ApplicationState()
	}
	suspended := c.WindowHidden() || appKnown && !appActive
	s.disabled = root.IsDisabled() || suspended
	router, parent := c.Router(), s.parent
	s.selectLink = func(route string) {
		if *selected != route {
			*selected = route
			s.changed = true
			s.parent.Invalidate()
		}
		if p.URL != nil {
			navigateURL(router, parent, p.URL(route))
		}
		if p.OnSelect != nil {
			p.OnSelect(route)
		}
	}
	root.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerMove {
			s.pointerMoved = true
		} else if ev.Kind == ui.InputKeyDown {
			s.pointerLocked = true
			if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
				s.protectedClick = ""
			}
		}
	})
	// MyGo supplies pointer device metadata to handlers. Leave events to the
	// native triggers so press cancellation and click delivery stay intact.
	root.HandleInput(s.observePointerDevice)
	// Scroll views can defer the native pointer press. A touch contact
	// stops mouse hover immediately, even if the pointer never moved.
	if len(root.Touches()) > 0 {
		s.pointerTouch = true
	}
	if s.changed {
		root.SetChanged()
		s.changed = false
	}
	options := navigationOptions(p)
	if options != s.options || *selected != s.selected {
		s.options, s.selected = options, *selected
		s.revision++
	}
	seen := map[string]bool{}
	for _, it := range p.Items {
		if it.Key == "" || seen[it.Key] {
			return root, errors.New("navigation: panel items need unique nonempty keys")
		}
		seen[it.Key] = true
		if _, ok := s.handles[it.Key]; !ok {
			s.handles[it.Key] = &ui.Handle{}
		}
		if math.IsNaN(float64(it.Width)) || math.IsInf(float64(it.Width), 0) || math.IsNaN(float64(it.Height)) || math.IsInf(float64(it.Height), 0) {
			return root, errors.New("navigation: panel sizes must be finite")
		}
	}
	for k := range s.handles {
		if !seen[k] {
			delete(s.handles, k)
			delete(s.heights, k)
			delete(s.bounds, k)
			delete(s.mounted, k)
		}
	}
	s.syncOpen(p, host)
	choose := func(route string, keepOpen bool) {
		if route == "" || s.disabled {
			return
		}
		s.selectLink(route)
		if !keepOpen {
			s.requestClose(p, NavigationMenuLinkPress, true, s.keyboard || s.childFocus)
		}
	}
	var triggers []ui.Element
	hover := -1
	focus := -1
	openKey := false
	back, forth := navigationTriggerKeys(p.Vertical, c.Direction())
	openFirst, openLast := ui.KeyDown, ui.KeyUp
	side := p.Side
	caretAngle := float32(0)
	if p.Vertical {
		_, openFirst = navigationTriggerKeys(false, c.Direction())
		openLast = ui.KeyUnknown
		caretAngle = -90
		if c.Direction() == ui.RightToLeft {
			caretAngle = 90
		}
		if side == "" {
			side = desktop.PopupInlineEnd
		}
	}
	root.Children(func() {
		for i, it := range p.Items {
			hasPanel := navigationHasPanel(it)
			trigger := motion.ApplyTransition(c, ui.ButtonBase(c.Key(it.Key)).Bind(s.handles[it.Key]).Label(it.Label).Description(it.Description).Disabled(it.Disabled).DimDisabled(false).
				AlignItems(ui.Center).Cursor(ui.CursorPointer))
			style.applyTrigger(c, trigger, hasPanel)
			trigger.Draw(func(_ *ui.Painter, bounds ui.Rect) {
				if s.bounds[it.Key] != bounds {
					s.bounds[it.Key] = bounds
					s.parent.Invalidate()
				}
			})
			triggers = append(triggers, trigger)
			if hasPanel {
				trigger.HasPopup(ui.PopupDialog).Expanded(s.open && s.active == it.Key)
				trigger.HandleInput(func(ev ui.InputEvent) bool {
					s.observePointerDevice(ev)
					if ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled && ev.Pointer == ui.PointerMouse &&
						s.open && s.active == it.Key && ev.Time.Before(s.hoverClickUntil) {
						s.protectedClick = it.Key
					}
					// The native button still decides if this release is a click.
					return false
				})
				if navigationRoute(it.Links, *selected) {
					trigger.Current(ui.CurrentPage)
				}
			} else {
				trigger.Role(ui.RoleLink).Current(ui.CurrentNone)
				if it.Key == *selected {
					trigger.Current(ui.CurrentPage).Background(t.Muted.Alpha(.5))
				}
			}
			if trigger.IsDisabled() {
				trigger.Opacity(.5)
			}
			if trigger.Hovered() && !trigger.IsDisabled() {
				hover = i
			}
			if (trigger.Hovered() || trigger.Focused()) && !trigger.IsDisabled() {
				trigger.Background(t.Muted)
			}
			switch {
			case trigger.Shortcut(0, back):
				focus = navigationNext(p.Items, i, -1, !p.NoLoop)
			case trigger.Shortcut(0, forth):
				focus = navigationNext(p.Items, i, 1, !p.NoLoop)
			case trigger.Shortcut(0, ui.KeyHome):
				focus = navigationNext(p.Items, -1, 1, false)
			case trigger.Shortcut(0, ui.KeyEnd):
				focus = navigationNext(p.Items, len(p.Items), -1, false)
			case hasPanel:
				last := openLast != ui.KeyUnknown && trigger.Shortcut(0, openLast)
				if trigger.Shortcut(0, openFirst) || last {
					if s.requestOpen(p, i, NavigationMenuListNavigation, true, last) {
						s.suppressed = ""
					}
					openKey = true
				}
			}
			if trigger.Clicked() && !trigger.IsDisabled() {
				if hasPanel {
					openKey = true
					if s.open && s.active == it.Key {
						if s.protectedClick != it.Key {
							s.requestClose(p, NavigationMenuTriggerPress, true, false)
						}
					} else if s.requestOpen(p, i, NavigationMenuTriggerPress, true, false) {
						s.suppressed = ""
					}
				} else {
					choose(it.Key, false)
				}
			}
			trigger.Children(func() {
				if it.Icon != nil {
					ui.Icon(c, it.Icon).Size(style.icon, style.icon)
				}
				ui.Text(c, it.Label).SingleLine()
				if hasPanel {
					angle := caretAngle
					if s.open && s.active == it.Key {
						angle += 180
					}
					ui.Icon(c, outlined.KeyboardArrowDown()).Size(12, 12).Translate(0, 1).AccessHidden(true).
						Rotate(navigationAnimate(trigger, "caret", angle, navigationDuration(c, p)))
				}
				if s.open && s.active == it.Key {
					transition := ui.ElementTransition{Duration: navigationDuration(c, p), Match: navigationIndicatorKey{key}, Ease: motion.EaseOut, Colors: true}
					marker := ui.Box(c).Absolute().Size(8, 8).Rotate(45).Background(t.Border).
						Radius(t.Radius*style.indicatorRadius, 0, 0, 0).IgnoreInput(true).AccessHidden(true).Transition(transition)
					markerSide := s.observedSide
					if markerSide == "" {
						markerSide = side
					}
					positionNavigationIndicator(marker, markerSide, c.Direction())
					if !trigger.Hovered() && !trigger.Focused() {
						trigger.Background(t.Muted.Alpha(.5))
					}
				}
			})
		}
	})
	s.protectedClick = ""
	if focus >= 0 && focus < len(triggers) {
		triggers[focus].Focus()
		if s.open {
			if navigationHasPanel(p.Items[focus]) {
				s.requestOpen(p, focus, NavigationMenuListNavigation, true, false)
			} else {
				s.requestClose(p, NavigationMenuListNavigation, false, false)
			}
			openKey = true
		}
	}
	active := navigationKey(p.Items, s.active)
	hoverKey := ""
	if hover >= 0 {
		hoverKey = p.Items[hover].Key
	}
	if s.pointerMoved || hoverKey != s.pointerHover {
		s.pointerLocked = false
	}
	allowHover := !s.pointerLocked && !s.pointerTouch
	s.pointerMoved, s.pointerHover = false, hoverKey
	if s.open && root.Shortcut(0, ui.KeyEscape) {
		s.requestClose(p, NavigationMenuEscapeKey, true, s.keyboard || s.childFocus)
		openKey = true
	}
	if s.suppressed != "" && (hover < 0 || p.Items[hover].Key != s.suppressed) {
		s.suppressed = ""
	}
	transferred := s.keyboardPending && appKnown && appActive
	inactive := !c.WindowActive() && !s.childFocus && !transferred
	if inactive {
		if s.open && !s.focusOut {
			s.focusOut = true
			s.requestClose(p, NavigationMenuFocusOut, false, false)
		}
	} else {
		s.focusOut = false
	}
	if !s.disabled && !inactive && !openKey {
		childHot := s.childHover || s.childFocus || transferred
		if allowHover && hover >= 0 && navigationHasPanel(p.Items[hover]) && p.Items[hover].Key != s.suppressed {
			candidate := p.Items[hover].Key
			if s.hoverCandidate != candidate {
				s.hoverCandidate = candidate
				s.enteredAt = c.Now()
				s.hoverAttempted = false
			}
			delay := p.OpenDelay
			if delay == 0 {
				delay = 200 * time.Millisecond
			}
			if s.open && s.active != candidate {
				delay = 0
			}
			if (!s.open || s.active != candidate) && !s.hoverAttempted {
				if delay < 0 || c.Now().Sub(s.enteredAt) >= delay {
					s.hoverAttempted = true
					if s.requestOpen(p, hover, NavigationMenuTriggerHover, false, false) {
						s.hoverClickUntil = c.Now().Add(navigationHoverClickGrace)
					}
				} else {
					c.After(delay - c.Now().Sub(s.enteredAt))
				}
			}
			s.leftAt, s.leaveAttempted = time.Time{}, false
		} else {
			s.hoverCandidate = ""
			s.enteredAt = time.Time{}
			focusedTrigger := active >= 0 && triggers[active].Focused() && s.keyboard
			if s.open && !s.programmatic && !s.pointerTouch && !childHot && !focusedTrigger {
				delay := p.CloseDelay
				if delay == 0 {
					delay = 300 * time.Millisecond
				}
				if s.leftAt.IsZero() {
					s.leftAt = c.Now()
				}
				remaining := delay - c.Now().Sub(s.leftAt)
				if !s.leaveAttempted && remaining <= 0 {
					s.leaveAttempted = true
					s.requestClose(p, NavigationMenuTriggerHover, false, false)
				} else if !s.leaveAttempted {
					c.After(remaining)
				}
			} else {
				s.leftAt, s.leaveAttempted = time.Time{}, false
			}
		}
	}
	active = navigationKey(p.Items, s.active)
	for i, tr := range triggers {
		if navigationHasPanel(p.Items[i]) {
			tr.Expanded(s.open && s.active == p.Items[i].Key)
		}
	}
	if active < 0 {
		if host != nil {
			host.Close(key)
		}
		return root, nil
	}
	if host == nil {
		if s.open {
			s.failedKey, s.failedHost = s.active, host
			s.close(true, false)
			return root, errors.New("navigation: opening NavigationMenuWith requires a parent-bound Host")
		}
		return root, nil
	}
	width := navigationWidth(p, p.Items[active])
	maxHeight := p.MaxHeight
	if maxHeight <= 0 {
		maxHeight = 480
	}
	if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) || math.IsNaN(float64(maxHeight)) || math.IsInf(float64(maxHeight), 0) {
		s.failedKey, s.failedHost = s.active, host
		s.close(true, false)
		return root, errors.New("navigation: viewport sizes must be finite")
	}
	height := navigationViewportHeight(p.Items[active], s.heights[s.active], maxHeight)
	duration := navigationDuration(c, p)
	w := navigationAnimate(root, "viewport-width", width, duration)
	hh := navigationAnimate(root, "viewport-height", height, duration)
	gap := p.Gap
	if gap == 0 {
		gap = 8
	}
	align := p.Align
	if align == "" {
		align = desktop.PopupAlignStart
	}
	// The virtual anchor follows the selected trigger's actual committed box.
	// Moving it keeps the same native viewport while its position interpolates.
	bounds := s.bounds[p.Items[active].Key]
	x := navigationAnimate(root, "viewport-anchor-x", bounds.X, duration)
	y := navigationAnimate(root, "viewport-anchor-y", bounds.Y, duration)
	aw := navigationAnimate(root, "viewport-anchor-width", bounds.W, duration)
	ah := navigationAnimate(root, "viewport-anchor-height", bounds.H, duration)
	var anchor ui.Element
	ui.Overlay(c.Key("navigation-anchor:"+key), func() {
		anchor = ui.Box(c).Absolute().Left(x).Top(y).Width(aw).Height(ah).IgnoreInput(true).AccessHidden(true)
	})
	props := desktop.PopoverProps{Label: p.Items[active].Label, Width: max(1, int(math.Ceil(float64(w)))), Height: max(1, int(math.Ceil(float64(hh)))), Gap: gap,
		Side: side, Align: align, AlignOffset: p.AlignOffset, SideOffset: p.SideOffset,
		ManualTrigger: true, ShowInactive: true, NoFocusRestore: true, ContentRole: ui.RoleGroup, Revision: s.revision,
		OnBeforeDismiss: func() bool {
			return !s.open || s.requestClose(p, NavigationMenuNativeDismiss, true, false)
		},
		OnDismiss: func() { s.requestClose(p, NavigationMenuNativeDismiss, true, false) },
	}
	s.popupOpen = s.open
	err := desktop.NavigationMenuPopover(c, host, key, anchor, &s.popupOpen, props, func(child *ui.Context) {
		navPanelView(child, host, key, s, p, choose)
	})
	if err != nil {
		s.failedKey, s.failedHost = s.active, host
		s.close(true, false)
		return root, err
	}
	if s.focusWindow && host.Focus(key) {
		s.focusWindow = false
		host.Refresh(key)
	}
	return root, nil
}

func positionNavigationIndicator(marker ui.Element, side desktop.PopupSide, direction ui.Direction) {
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
		marker.Top(-5).LeftPercent(50).MarginX(-4)
	case desktop.PopupLeft:
		marker.Left(-5).TopPercent(50).MarginY(-4)
	case desktop.PopupRight:
		marker.Right(-5).TopPercent(50).MarginY(-4)
	default:
		marker.Bottom(-5).LeftPercent(50).MarginX(-4)
	}
}

func navigationDuration(c *ui.Context, p NavigationMenuProps) time.Duration {
	if motion.Reduced(c) {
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

func (s *navigationPanelState) observePointerDevice(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerMove, ui.InputPointerDown, ui.InputPointerUp:
		s.pointerTouch = ev.Pointer == ui.PointerTouch
	}
	return false
}

func navPanelView(c *ui.Context, host *desktop.Host, key string, s *navigationPanelState, p NavigationMenuProps, choose func(string, bool)) {
	t := theme.TokensOf(c)
	style := navigationMenuStyleOf(t.Style)
	active := navigationKey(p.Items, s.active)
	if active < 0 {
		return
	}
	current := s.open && (p.OpenKey == nil || *p.OpenKey == s.active)
	if s.open && !current {
		// The app retargeted the menu before this child frame. The parent must
		// commit that key before the old child can accept further input.
		s.parent.Invalidate()
	}
	if side := host.ObservedSide(key); s.observedSide != side {
		s.observedSide = side
		s.parent.Invalidate()
	}
	radius := t.Radius * popupstyle.Of(t, popupstyle.NavigationMenu).Radius
	viewport := ui.Box(c).Fill().Clip().ClipInset(0, 0, 0, 0, radius).Role(ui.RoleNavigation).Label(p.Items[active].Label + " links")
	if len(viewport.Touches()) > 0 {
		s.pointerTouch = true
	}
	ownsFocus := ui.Local(viewport, "owns-window-focus", func() bool { return false })
	leaveTab := func(backward bool) {
		if s.requestClose(p, NavigationMenuFocusOut, true, true) && p.OnTab != nil {
			if handle := s.handles[s.active]; handle != nil {
				handle.CancelFocus()
			}
			p.OnTab(backward)
		}
	}
	viewport.HandleInput(s.observePointerDevice).ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods & ^ui.Shift == 0 {
			s.tabbed, s.tabBack = true, ev.Mods&ui.Shift != 0
		}
	})
	if current && p.Items[active].Content == nil {
		backward := viewport.Shortcut(ui.Shift, ui.KeyTab)
		forward := viewport.Shortcut(0, ui.KeyTab)
		if backward || forward {
			leaveTab(backward)
		}
	}
	if current && c.Shortcut(0, ui.KeyEscape) {
		s.requestClose(p, NavigationMenuEscapeKey, true, s.keyboard || s.childFocus)
	}
	// Resolve sibling keys in the child frame. The next key may arrive before
	// the parent can update the native anchor and size for the new panel.
	if current && s.open && !p.Vertical && !s.disabled && !c.FocusTakesText() {
		back, forth := navigationTriggerKeys(false, c.Direction())
		delta := 0
		switch {
		case viewport.Shortcut(0, back):
			delta = -1
		case viewport.Shortcut(0, forth):
			delta = 1
		}
		if delta != 0 {
			next := navigationNext(p.Items, active, delta, !p.NoLoop)
			if next >= 0 && next != active {
				if navigationHasPanel(p.Items[next]) {
					if s.requestOpen(p, next, NavigationMenuListNavigation, true, false) {
						active = next
						viewport.Label(p.Items[active].Label + " links")
					}
				} else if s.requestClose(p, NavigationMenuListNavigation, false, false) {
					s.pointerLocked = true
					s.handles[p.Items[next].Key].Focus()
				}
			}
		}
	}
	maxHeight := p.MaxHeight
	if maxHeight <= 0 {
		maxHeight = 480
	}
	viewport.Children(func() {
		for index, item := range p.Items {
			if !navigationHasPanel(item) || !s.mounted[item.Key] {
				continue
			}
			visible := current && s.open && item.Key == s.active
			body := ui.Column(c.Key(item.Key)).Absolute().Top(0).Left(0).Width(navigationWidth(p, item)).
				Padding(style.contentPad).PaddingEnd(style.contentEnd).Role(ui.RoleGroup).Label(item.Label).
				Disabled(!visible).DimDisabled(false).AccessHidden(!visible).IgnoreInput(!visible).Focusable().TabStop(false)
			if item.Content == nil {
				body.FocusGroup(ui.Vertical)
			} else {
				// The real panel region is the keyboard entry point and a native
				// Tab boundary, not a hidden synthetic sentinel. Tab traverses
				// arbitrary controls normally; returning to this region means it
				// passed the last/first control in the independent window.
				body.TabStop(true)
			}
			target := float32(0)
			if visible {
				target = 1
			}
			entered := ui.Local(body, "panel-entry", func() bool { return false })
			travel := navigationWidth(p, item) * .5
			if p.Vertical {
				travel = navigationViewportHeight(item, s.heights[item.Key], maxHeight) * .5
			} else if c.Direction() == ui.RightToLeft {
				travel = -travel
			}
			if !*entered {
				body.Jump("panel-presence", 0)
				body.Jump("panel-offset", travel*float32(s.direction))
				*entered = true
			}
			amount := navigationAnimate(body, "panel-presence", target, navigationDuration(c, p))
			direction := float32(1)
			if index < active {
				direction = -1
			}
			offset := float32(0)
			if !visible {
				offset = travel * direction
			}
			actualOffset := navigationAnimate(body, "panel-offset", offset, navigationDuration(c, p))
			body.Opacity(amount)
			if p.Vertical {
				body.Translate(0, actualOffset)
			} else {
				body.Translate(actualOffset, 0)
			}
			body.Draw(func(_ *ui.Painter, r ui.Rect) {
				height := float32(math.Ceil(float64(r.H)))
				if height > 0 && s.heights[item.Key] != height {
					s.heights[item.Key] = height
					s.parent.Invalidate()
				}
			})
			var links []ui.Element
			panelChoose := func(route string, keepOpen bool) {
				if s.open && s.active == item.Key && (p.OpenKey == nil || *p.OpenKey == item.Key) {
					choose(route, keepOpen)
				}
			}
			body.Children(func() {
				verticalPadding := 2 * style.contentPad
				scroll := ui.Scroll(c).FillWidth().MaxHeight(max(1, maxHeight-verticalPadding)).Gap(4)
				if item.Height > 0 {
					scroll.Height(max(1, min(item.Height, maxHeight)-verticalPadding))
				}
				scroll.Children(func() {
					if item.Content != nil {
						item.Content(c, func(route string) { panelChoose(route, false) })
					} else {
						navigationLinks(c, style, item.Links, max(1, item.Columns), s.selected, panelChoose, &links, false)
					}
				})
			})
			if visible {
				if body.Focused() {
					*ownsFocus = true
				}
				for _, link := range links {
					if link.Focused() {
						*ownsFocus = true
					}
				}
			}
			if visible && s.enter {
				if body.FocusWithin() {
					s.enter, s.enterLast = false, false
				} else {
					body.Focus()
					if len(links) > 0 {
						at := 0
						if s.enterLast {
							at = len(links) - 1
						}
						links[at].Focus()
					}
				}
			}
			if visible && item.Content != nil && body.Focused() {
				if body.Shortcut(ui.Shift, ui.KeyTab) {
					leaveTab(true)
				} else if s.tabbed {
					leaveTab(s.tabBack)
				}
			}
		}
	})
	s.tabbed = false
	if s.open && !current {
		return
	}
	if viewport.FocusLeft() {
		*ownsFocus = false
	}
	focus := *ownsFocus && viewport.FocusWithin()
	if actual, known := host.FocusState(key); known {
		focus = actual && viewport.FocusWithin()
		*ownsFocus = focus
	}
	if focus {
		s.keyboardPending = false
	}
	hover := !s.pointerTouch && viewport.Hovered()
	if s.childHover != hover || s.childFocus != focus {
		s.childHover, s.childFocus = hover, focus
		s.parent.Invalidate()
	}
}

func navigationLinks(c *ui.Context, style navigationMenuStyle, items []NavItem, columns int, selected string, choose func(string, bool), links *[]ui.Element, disabled bool) {
	t := theme.TokensOf(c)
	font := theme.ControlFontSize(c, style.font, 0)
	gap := float32(0)
	if columns > 1 {
		gap = 8
	}
	ui.Grid(c).Columns(columns).Gap(gap).FillWidth().Children(func() {
		for _, item := range items {
			if len(item.Children) > 0 {
				ui.Column(c.Key(item.Key)).Gap(4).Disabled(disabled || item.Disabled).DimDisabled(false).Children(func() {
					ui.Text(c, item.Label).FontSize(font).FontWeight(500).TextColor(t.MutedForeground).Padding(style.linkPad)
					navigationLinks(c, style, item.Children, 1, selected, choose, links, disabled || item.Disabled)
				})
				continue
			}
			disabled := disabled || item.Disabled
			link := motion.ApplyTransition(c, ui.ButtonBase(c.Key(item.Key)).Role(ui.RoleLink).Label(item.Label).Description(item.Description).Disabled(disabled).DimDisabled(false).
				Column().AlignItems(ui.Start).Gap(4).Padding(style.linkPad).Radius(t.Radius*style.linkRadius).
				FontSize(font).LineHeight(style.line).TextColor(t.PopoverForeground).Cursor(ui.CursorPointer).FocusRing(false)).MinWidth(0)
			if item.Icon != nil && item.Description == "" {
				link.Row().Gap(style.gap).AlignItems(ui.Center)
			}
			if !disabled {
				*links = append(*links, link)
			} else {
				link.Opacity(.5)
			}
			if item.Key == selected {
				link.Current(ui.CurrentPage).Background(t.Muted.Alpha(.5))
			}
			if !disabled && (link.Hovered() || link.Focused()) {
				link.Background(t.Muted)
			}
			link.Children(func() {
				if item.Icon != nil {
					ui.Icon(c, item.Icon).Size(style.icon, style.icon)
				}
				title := ui.Text(c, item.Label)
				if item.Description != "" {
					title.FontWeight(500).LineHeight(1)
					ui.Text(c, item.Description).MaxLines(2).TextColor(t.MutedForeground)
				}
			})
			if link.Clicked() && !disabled {
				choose(item.Key, item.KeepOpen)
			}
		}
	})
}

// NativeNavigationMenu is a route menu group backed by operating-system menus.
// Arbitrary rich content belongs to NavigationMenuWith, not to the OS adapter.
func NativeNavigationMenu(c *ui.Context, selected *string, items []NavItem) ui.Element {
	return nativeNavigationMenu(c, selected, items, NavigationMenuProps{})
}

// NativeNavigationMenuWith uses the same route definitions with operating
// system menus. Links are preserved as menu entries. Vertical changes the
// trigger layout and focus axes. The OS menu retains its own activation and
// tracking keys. Rich content and animation belong to NavigationMenuWith.
func NativeNavigationMenuWith(c *ui.Context, selected *string, p NavigationMenuProps) ui.Element {
	items := make([]NavItem, len(p.Items))
	for i, item := range p.Items {
		items[i] = NavItem{Key: item.Key, Label: item.Label, Description: item.Description, Icon: item.Icon, Disabled: item.Disabled, Children: item.Links}
	}
	return nativeNavigationMenu(c, selected, items, p)
}

func nativeNavigationMenu(c *ui.Context, selected *string, items []NavItem, p NavigationMenuProps) ui.Element {
	if selected == nil {
		panic("navigation: NativeNavigationMenu requires a route pointer")
	}
	policy := c.MenuPresentation()
	c.SetMenuPresentation(ui.SystemMenus)
	defer c.SetMenuPresentation(policy)
	label := p.Label
	if label == "" {
		label = "Main navigation"
	}
	root := navigationTriggerLayout(ui.Row(c).Gap(4).Role(ui.RoleNavigation).Label(label), p.Vertical)
	activate := func(route string) {
		if route == "" || root.IsDisabled() {
			return
		}
		if *selected != route {
			*selected = route
			root.SetChanged()
		}
		if p.URL != nil {
			navigateURL(c.Router(), c.Services(), p.URL(route))
		}
		if p.OnSelect != nil {
			p.OnSelect(route)
		}
	}
	var first, last ui.Element
	root.Children(func() {
		for _, item := range items {
			var trigger ui.Element
			if len(item.Children) > 0 {
				value := ""
				trigger = ui.Button(c.Key(item.Key), item.Label).Disabled(item.Disabled).Menu(func(menu *ui.Menu) { nativeNavigationItems(menu, item.Children, *selected, &value) })
				activate(value)
			} else {
				trigger = ui.Button(c.Key(item.Key), item.Label).Role(ui.RoleLink).Disabled(item.Disabled)
				if item.Key == *selected {
					trigger.Current(ui.CurrentPage)
				}
				if trigger.Clicked() && !trigger.IsDisabled() {
					activate(item.Key)
				}
			}
			if !trigger.IsDisabled() {
				if !first.Valid() {
					first = trigger
				}
				last = trigger
			}
		}
	})
	if p.NoLoop && first.Valid() {
		// Reserve only the outward arrows. MyGo still owns focus within the
		// group, its single Tab stop, and the system menu's tracking keys.
		back, forth := navigationTriggerKeys(p.Vertical, c.Direction())
		first.Shortcut(0, back)
		last.Shortcut(0, forth)
	}
	return root
}

func nativeNavigationItems(menu *ui.Menu, items []NavItem, selected string, chosen *string) {
	group := ""
	for _, item := range items {
		if item.Group != "" && item.Group != group {
			group = item.Group
			menu.Item(group).Disabled(true)
		}
		if len(item.Children) > 0 {
			menu.Submenu(item.Label, func(sub *ui.Menu) { nativeNavigationItems(sub, item.Children, selected, chosen) }).ID(item.Key).Disabled(item.Disabled)
			continue
		}
		if menu.Item(item.Label).ID(item.Key).Disabled(item.Disabled).Radio(item.Key == selected).Chosen() && !item.Disabled {
			*chosen = item.Key
		}
	}
}

func navigationAnimate(element ui.Element, key any, target float32, duration time.Duration) float32 {
	if duration < 0 {
		return element.Jump(key, target)
	}
	return element.AnimateWith(key, target, duration, motion.EaseOut)
}
