package navigation

import (
	"encoding/json"
	"errors"
	"maps"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type SidebarVariant uint8

const (
	SidebarStandard SidebarVariant = iota
	SidebarFloating
	SidebarInset
)

type SidebarCollapse uint8

const (
	SidebarOffcanvas SidebarCollapse = iota
	SidebarIcon
	SidebarFixed
)

type SidebarSide uint8

const (
	SidebarStart SidebarSide = iota
	SidebarEnd
	SidebarLeft
	SidebarRight
)

type SidebarItemSize uint8

const (
	SidebarItemDefault SidebarItemSize = iota
	SidebarItemSmall
	SidebarItemLarge
)

type SidebarItem struct {
	Key, Label, Description, Group, Tooltip, Badge string
	Icon                                           *ui.SVG
	Disabled, DefaultOpen, Outline                 bool
	DisabledSource                                 func() bool
	// Button uses native button semantics for a local action.
	Button bool
	// AlwaysShowChildren keeps the subnavigation open. The parent remains selectable.
	AlwaysShowChildren bool
	// SeparateDisclosure gives the parent route and submenu toggle their own buttons.
	SeparateDisclosure bool
	Size               SidebarItemSize
	Children           []SidebarItem
	// Action is an independent sibling of the route/disclosure control.
	Action func()
	// ActionOnHover also reveals the action on keyboard focus and on mobile.
	ActionOnHover bool
}

// SidebarGroup gives a section its own label, action and optional disclosure.
type SidebarGroup struct {
	Key, Label string
	Items      []SidebarItem
	// ItemsVisible can defer the routes while Content shows a loading state.
	ItemsVisible                         func() bool
	Collapsible, DefaultOpen, HideInIcon bool
	Action, Content                      func()
}

// SidebarState owns independently controlled desktop, mobile and disclosure states.
type SidebarState struct {
	Collapsed                            *ui.Signal[bool]
	MobileOpen                           *ui.Signal[bool]
	Groups                               map[string]*ui.Signal[bool]
	mobile                               *ui.Signal[bool]
	panelChanged                         *ui.Signal[uint64]
	layout                               ui.Element
	desktopPanel, mobilePanel, mainPanel ui.Element
	triggers                             []ui.Element
	restore                              ui.Element
	toggle                               func()
}

func NewSidebarState(collapsed bool) *SidebarState {
	state := &SidebarState{Collapsed: ui.NewSignal(collapsed)}
	state.init()
	return state
}

func (s *SidebarState) init() {
	if s.Collapsed == nil {
		s.Collapsed = ui.NewSignal(false)
	}
	if s.MobileOpen == nil {
		s.MobileOpen = ui.NewSignal(false)
	}
	if s.Groups == nil {
		s.Groups = make(map[string]*ui.Signal[bool])
	}
	if s.mobile == nil {
		s.mobile = ui.NewSignal(false)
	}
	if s.panelChanged == nil {
		s.panelChanged = ui.NewSignal(uint64(0))
	}
}

type sidebarSavedState struct {
	Collapsed, MobileOpen bool
	Groups                map[string]bool
}

func (s *SidebarState) MarshalJSON() ([]byte, error) {
	s.init()
	value := sidebarSavedState{Collapsed: s.Collapsed.Peek(), MobileOpen: s.MobileOpen.Peek(), Groups: make(map[string]bool, len(s.Groups))}
	for key, open := range s.Groups {
		if open != nil {
			value.Groups[key] = open.Peek()
		}
	}
	return json.Marshal(value)
}

func (s *SidebarState) UnmarshalJSON(data []byte) error {
	var value sidebarSavedState
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	s.init()
	s.Collapsed.Set(value.Collapsed)
	s.MobileOpen.Set(value.MobileOpen)
	for key, open := range value.Groups {
		s.group(key, open).Set(open)
	}
	return nil
}

func (s *SidebarState) group(key string, initial bool) *ui.Signal[bool] {
	if s.Groups[key] == nil {
		s.Groups[key] = ui.NewSignal(initial)
	}
	return s.Groups[key]
}

func (s *SidebarState) IsMobile() bool { return s != nil && s.mobile != nil && s.mobile.Get() }

func (s *SidebarState) Toggle() {
	if s == nil {
		return
	}
	s.init()
	if s.toggle != nil {
		s.toggle()
		return
	}
	binding := s.Collapsed
	if s.IsMobile() {
		binding = s.MobileOpen
	}
	binding.Update(func(on bool) bool { return !on })
}

type SidebarLayoutProps struct {
	Items []SidebarItem
	// ItemsSource supplies the top-level routes while the layout is mounted.
	// Updates with duplicate or empty keys leave the previous routes in place.
	ItemsSource         func() []SidebarItem
	Groups              []SidebarGroup
	Label, ContentLabel string
	Variant             SidebarVariant
	Collapse            SidebarCollapse
	Side                SidebarSide
	// SideSource can move the retained desktop sidebar to another edge.
	SideSource                                func() SidebarSide
	Width, IconWidth, MobileWidth, Breakpoint float32
	// AvailableWidth explicitly defines the responsive container width. Zero
	// uses this layout's measured bounds, with window width only before layout.
	AvailableWidth float32
	// AvailableWidthSource updates the explicit width while this layout is mounted.
	AvailableWidthSource func() float32
	// Mobile overrides breakpoint detection when non-nil, e.g. an embedded demo.
	Mobile                            *ui.Signal[bool]
	HideTrigger, HideRail, NoShortcut bool
	// InWindowTooltips enables embedded tooltips for SidebarIcon when no
	// native popup host is available, such as in a web preview.
	InWindowTooltips bool
	// DesktopOpen optionally binds the desktop expansion to an application
	// value. It is independent of the mobile panel and is never written here.
	DesktopOpen *ui.Signal[bool]
	// OnDesktopOpenChange reports a user request when DesktopOpen is bound.
	// Update the binding to accept the request. Direct updates are silent.
	OnDesktopOpenChange func(open bool)
	// HideMobileClose lets an embedded mobile panel use its backdrop, keyboard
	// or route selection for dismissal.
	HideMobileClose bool
	// MobileSwipe allows opening from the sidebar edge and swiping the mobile
	// panel closed. The regular keyboard trigger and desktop layout also work.
	MobileSwipe    bool
	Header, Footer func()
	OnSelect       func(string)
	OnToggle       func(collapsed, mobileOpen bool)
	OnGroupChange  func(key string, open bool)
}

// SidebarTrigger toggles the instance using its current responsive mode. It is
// a real, accessible native button; any number of caller-built triggers may exist.
func SidebarTrigger(state *SidebarState) ui.Element {
	c := ui.Current()
	icon := outlined.LeftPanelClose()
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		icon = outlined.RightPanelClose()
	}
	return sidebarTrigger(state, "Toggle sidebar", icon, nil)
}

// SidebarTriggerWith builds a custom face on the registered sidebar trigger.
func SidebarTriggerWith(state *SidebarState, label string, content func()) ui.Element {
	return sidebarTrigger(state, label, nil, content)
}

func sidebarTrigger(state *SidebarState, label string, icon *ui.SVG, content func()) ui.Element {
	button := control.Button("", control.ButtonProps{Label: label, Icon: icon, Variant: control.Ghost, Size: control.IconSmall})
	if state != nil {
		state.init()
		state.triggers = append(state.triggers, button)
		ui.OnCleanup(func() {
			state.triggers = slices.DeleteFunc(state.triggers, func(e ui.Element) bool { return e == button })
			if state.restore == button {
				state.restore = ui.Element{}
			}
		})
		button.Expanded(func() bool {
			if state.IsMobile() {
				return state.MobileOpen.Get()
			}
			return !state.Collapsed.Get()
		})
		ui.Watch(func() uint64 { state.IsMobile(); return state.panelChanged.Get() }, func(_, _ uint64) {
			panel, popup := state.desktopPanel, ui.PopupNone
			if state.IsMobile() {
				panel, popup = state.mobilePanel, ui.PopupDialog
			}
			button.HasPopup(popup).Controls(panel)
		})
		button.OnClick(func() { state.restore = button; state.Toggle() })
	}
	if content != nil {
		button.Children(content)
	}
	return button
}

func sidebarFinite(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}
func sidebarLeft(side SidebarSide, direction ui.Direction) bool {
	switch side {
	case SidebarLeft:
		return true
	case SidebarRight:
		return false
	case SidebarEnd:
		return direction == ui.RightToLeft
	default:
		return direction != ui.RightToLeft
	}
}

func sidebarValidate(items []SidebarItem, keys map[string]bool) bool {
	for _, item := range items {
		if item.Key == "" || keys[item.Key] {
			return false
		}
		keys[item.Key] = true
		if !sidebarValidate(item.Children, keys) {
			return false
		}
	}
	return true
}
func sidebarInitGroups(s *SidebarState, items []SidebarItem) {
	for _, item := range items {
		if len(item.Children) > 0 {
			if !item.AlwaysShowChildren {
				s.group(item.Key, item.DefaultOpen)
			}
			sidebarInitGroups(s, item.Children)
		}
	}
}

// SidebarWith mounts the desktop sidebar, main area and responsive mobile panel.
func SidebarWith(host *desktop.Host, key string, selected *ui.Signal[string], state *SidebarState, p SidebarLayoutProps, main func()) (ui.Element, error) {
	c := ui.Current()
	if key == "" || selected == nil || state == nil {
		return ui.Element{}, errors.New("navigation: SidebarWith needs a key, route signal and state")
	}
	state.init()
	root := ui.Row().Key("sidebar-layout:"+key).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
		mygostyle.MinWidth(0), mygostyle.MinHeight(0), mygostyle.Overflow(mygostyle.Clip))
	for _, n := range []float32{p.Width, p.IconWidth, p.MobileWidth, p.Breakpoint, p.AvailableWidth} {
		if !sidebarFinite(n) {
			return root.Invalid(true), errors.New("navigation: sidebar dimensions must be finite")
		}
	}
	if p.ItemsSource != nil {
		p.Items = ui.Untrack(p.ItemsSource)
	}
	groupKeys := map[string]bool{}
	for _, group := range p.Groups {
		if group.Key == "" || groupKeys[group.Key] {
			return root.Invalid(true), errors.New("navigation: sidebar groups require unique nonempty keys")
		}
		groupKeys[group.Key] = true
		if !sidebarValidate(group.Items, groupKeys) {
			return root.Invalid(true), errors.New("navigation: sidebar items require unique nonempty keys")
		}
	}
	if !sidebarValidate(p.Items, maps.Clone(groupKeys)) {
		return root.Invalid(true), errors.New("navigation: sidebar items require unique nonempty keys")
	}
	if p.Collapse == SidebarIcon && !p.InWindowTooltips && host == nil && desktop.HostOf() == nil {
		return root.Invalid(true), errors.New("navigation: sidebar icon tooltips require a desktop Host")
	}
	for _, group := range p.Groups {
		sidebarInitGroups(state, group.Items)
		if group.Collapsible {
			state.group(group.Key, group.DefaultOpen)
		}
	}
	sidebarInitGroups(state, p.Items)
	if source := p.ItemsSource; source != nil {
		items := ui.NewSignalFunc(p.Items, nil)
		ui.WatchFunc(source, func(next, _ []SidebarItem) {
			if sidebarValidate(next, maps.Clone(groupKeys)) {
				sidebarInitGroups(state, next)
				items.Set(next)
			}
		}, nil)
		p.ItemsSource = items.Get
	}
	width, iconWidth, mobileWidth, breakpoint := p.Width, p.IconWidth, p.MobileWidth, p.Breakpoint
	if width <= 0 {
		width = 256
	}
	if iconWidth <= 0 {
		iconWidth = 48
	}
	if mobileWidth <= 0 {
		mobileWidth = 288
	}
	if breakpoint <= 0 {
		breakpoint = 768
	}
	padding := float32(0)
	if p.Variant != SidebarStandard {
		padding = min(8, width/4)
	}
	iconWidth = min(iconWidth, max(1, width-2*padding))
	size, window := root.Size(), c.Size()
	mobile := func() bool {
		if p.Collapse == SidebarFixed {
			return false
		}
		if p.Mobile != nil {
			return p.Mobile.Get()
		}
		available := p.AvailableWidth
		if p.AvailableWidthSource != nil {
			available = p.AvailableWidthSource()
		}
		if available <= 0 || !sidebarFinite(available) {
			available = size.Get().Width
		}
		if available <= 0 {
			available = window.Get().Width
		}
		return available < breakpoint
	}
	if p.DesktopOpen != nil {
		ui.Watch(p.DesktopOpen.Get, func(on, _ bool) { state.Collapsed.Set(!on) })
	}
	collapsed := func() bool { return state.Collapsed.Get() && p.Collapse != SidebarFixed }
	icon := func() bool { return !mobile() && collapsed() && p.Collapse == SidebarIcon }
	off := func() bool { return collapsed() && p.Collapse == SidebarOffcanvas }
	notify := func() {
		root.SetChanged()
		if p.OnToggle != nil {
			p.OnToggle(state.Collapsed.Peek(), state.MobileOpen.Peek())
		}
	}
	chooseRestore := func() {
		if state.restore.Valid() && state.restore != state.mainPanel {
			return
		}
		for _, trigger := range state.triggers {
			if trigger.Valid() {
				state.restore = trigger
				return
			}
		}
		state.restore = state.mainPanel
	}
	keyboardOpener := false
	state.layout = root
	state.toggle = func() {
		if p.Collapse == SidebarFixed {
			return
		}
		if state.IsMobile() {
			if !keyboardOpener && !state.MobileOpen.Peek() {
				chooseRestore()
			}
			state.MobileOpen.Update(func(on bool) bool { return !on })
			return
		}
		if p.DesktopOpen != nil {
			before := p.DesktopOpen.Peek()
			if p.OnDesktopOpenChange != nil {
				p.OnDesktopOpenChange(!before)
			}
			if before == p.DesktopOpen.Peek() {
				return
			}
			state.Collapsed.Set(!p.DesktopOpen.Peek())
		} else {
			state.Collapsed.Update(func(on bool) bool { return !on })
		}
		notify()
	}
	ui.OnCleanup(func() {
		if state.layout != root {
			return
		}
		state.layout = ui.Element{}
		state.toggle = nil
		state.desktopPanel, state.mobilePanel, state.mainPanel = ui.Element{}, ui.Element{}, ui.Element{}
	})
	ui.Watch(state.MobileOpen.Get, func(on, was bool) {
		if on != was {
			notify()
		}
	})
	shortcuts := !p.NoShortcut && p.Collapse != SidebarFixed
	if shortcuts {
		toggle := func() {
			keyboardOpener = mobile() && !state.MobileOpen.Peek()
			if keyboardOpener {
				// The modal remembers the focused editor, including caller-owned input.
				state.restore = ui.Element{}
			}
			state.Toggle()
		}
		root.OnShortcut(ui.Cmd, ui.KeyB, toggle).OnShortcut(ui.Ctrl, ui.KeyB, toggle)
	}
	left := func() bool {
		dock := p.Side
		if p.SideSource != nil {
			dock = p.SideSource()
		}
		return sidebarLeft(dock, c.Direction())
	}
	side := func() overlay.Placement {
		if left() {
			return overlay.Left
		}
		return overlay.Right
	}
	tokens := theme.TokensReader()
	label, contentLabel := p.Label, p.ContentLabel
	if label == "" {
		label = "Sidebar"
	}
	if contentLabel == "" {
		contentLabel = "Content"
	}
	root.Style(mygostyle.Reverse(func() bool { return left() == (c.Direction() == ui.RightToLeft) }))
	if p.Variant == SidebarInset {
		root.Style(mygostyle.Background(func() mygostyle.Color { return tokens().Sidebar }))
	}
	animate := func(read func() float32) *ui.Animated {
		value := ui.NewAnimated(ui.Untrack(read), ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.Linear})
		type target struct {
			value   float32
			reduced bool
		}
		ui.Watch(func() target { return target{read(), motion.ReducedIn(c)} }, func(next, _ target) {
			if next.reduced {
				value.Jump(next.value)
			} else {
				value.Set(next.value)
			}
		})
		return value
	}
	gap := animate(func() float32 {
		if mobile() || off() {
			return 0
		}
		if icon() {
			return iconWidth + 2*padding
		}
		return width
	})
	paneWidth := animate(func() float32 {
		if icon() {
			return iconWidth
		}
		return max(1, width-2*padding)
	})
	translation := animate(func() float32 {
		if off() {
			if left() {
				return -width
			}
			return width
		}
		return 0
	})
	hidden := func() bool { return off() || mobile() }
	visited := ui.NewSignal(false)
	ui.Watch(hidden, func(hide, _ bool) {
		if hide && state.desktopPanel.FocusWithin() {
			chooseRestore()
			state.restore.Focus()
		}
		if !hide {
			visited.Set(true)
		}
	})
	var popupErr error
	desktopPane := func() {
		ui.Box().Key("desktop-slot").Style(mygostyle.Width(gap.Get), mygostyle.Height(mygostyle.Fill), mygostyle.NoShrink(true)).
			Children(func() {
				pane := ui.Column().Key("desktop-panel").Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(padding),
					mygostyle.Top(padding), mygostyle.Bottom(padding), mygostyle.Width(paneWidth.Get), mygostyle.X(translation.Get),
					mygostyle.Overflow(mygostyle.Clip), mygostyle.Background(func() mygostyle.Color { return tokens().Sidebar }),
					mygostyle.TextColor(func() mygostyle.Color { return tokens().SidebarForeground })).
					Role(ui.RoleNavigation).Label(label).Hidden(mobile).AccessHidden(hidden).IgnoreInput(hidden).Disabled(hidden).DimDisabled(false).
					Ref(&state.desktopPanel)
				if p.Variant == SidebarFloating {
					pane.Style(mygostyle.BorderWidth(1), mygostyle.BorderColor(func() mygostyle.Color { return tokens().SidebarBorder }),
						mygostyle.Radius(func() float32 { t := tokens(); return t.Radius * sidebarStyleOf(t.Style).floatingRadius }),
						mygostyle.Shadow(mygostyle.BoxShadow{Y: 1, Blur: 3, Color: mygostyle.RGBA(0, 0, 0, .1)}))
				}
				if p.Variant == SidebarStandard {
					pane.Style(mygostyle.Dynamic(func() mygostyle.Attr {
						if left() {
							return mygostyle.BorderWidth(0, 1, 0, 0)
						}
						return mygostyle.BorderWidth(0, 0, 0, 1)
					}), mygostyle.BorderColor(func() mygostyle.Color { return tokens().SidebarBorder }))
				}
				pane.Children(func() {
					ui.Show(visited, func() { sidebarBody(host, key, state, selected, p, root, icon, left, false, &popupErr) })
				})
			})
	}
	mainPane := func() {
		body := ui.Column().Key("main").Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.MinHeight(0), mygostyle.Height(mygostyle.Fill),
			mygostyle.Background(func() mygostyle.Color { return tokens().Background }), mygostyle.TextColor(func() mygostyle.Color { return tokens().Foreground })).
			Role(ui.RoleRegion).Label(contentLabel).
			Focusable().TabStop(false).Ref(&state.mainPanel)
		if p.Variant == SidebarInset {
			near := animate(func() float32 {
				if collapsed() {
					return 8
				}
				return 0
			})
			body.Style(mygostyle.Dynamic(func() mygostyle.Attr {
				if mobile() {
					return mygostyle.Attr{}
				}
				t := tokens()
				return mygostyle.Of(mygostyle.Radius(t.Radius*sidebarStyleOf(t.Style).insetRadius),
					mygostyle.Shadow(mygostyle.BoxShadow{Y: 1, Blur: 3, Color: mygostyle.RGBA(0, 0, 0, .1)}))
			}),
				mygostyle.Dynamic(func() mygostyle.Attr {
					if mobile() {
						return mygostyle.Margin(0)
					}
					if left() {
						return mygostyle.Margin(8, 8, 8, near.Get())
					}
					return mygostyle.Margin(8, near.Get(), 8, 8)
				}))
		}
		body.Children(func() {
			if !p.HideTrigger && p.Collapse != SidebarFixed {
				ui.Row().Style(mygostyle.Height(48), mygostyle.Padding(0, 16, 0, 16), mygostyle.Align(mygostyle.Center)).
					Children(func() { SidebarTrigger(state) })
			}
			if main != nil {
				ui.Column().Style(mygostyle.Grow(1), mygostyle.MinHeight(0), mygostyle.Width(mygostyle.Fill)).Children(main)
			}
		})
	}
	root.Children(func() {
		desktopPane()
		mainPane()
		if !p.HideRail && p.Collapse != SidebarFixed {
			rail := ui.ButtonBase().Key("rail").Label("Toggle sidebar rail").TabStop(false).Hidden(mobile).
				Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Width(16), mygostyle.Cursor(mygostyle.CursorResizeEW)).
				OnClick(state.Toggle)
			rail.Style(mygostyle.Dynamic(func() mygostyle.Attr {
				inset := mygostyle.Offset(gap.Get() - 8)
				if left() {
					return mygostyle.Left(inset)
				}
				return mygostyle.Right(inset)
			}))
			rail.Draw(func(p *ui.Painter, r ui.Rect) {
				if p.Hovered() {
					p.Fill(ui.Rect{X: r.X + r.W/2 - 1, Y: r.Y, W: 2, H: r.H}, tokens().SidebarBorder, 0)
				}
			})
		}
		ui.Show(mobile, func() {
			ui.DynamicOn(side, func(side overlay.Placement) {
				zero := float32(0)
				var drawerPanel ui.Element
				height := func() float32 {
					if drawerPanel.Valid() {
						if measured := drawerPanel.Size().Get().Height; measured > 0 {
							return measured
						}
					}
					return window.Get().Height
				}
				restoreMobile := func(open bool) {
					if open {
						return
					}
					keyboardOpener = false
					// Let MyGo return focus first, then supply a destination if its
					// original opener went away while the modal was open.
					c.Post(func() {
						if state.layout != root || state.MobileOpen.Peek() || root.FocusWithin() {
							return
						}
						for _, trigger := range state.triggers {
							if trigger.Focused() {
								return
							}
						}
						chooseRestore()
						state.restore.Focus()
					})
				}
				content := func() {
					if !keyboardOpener {
						chooseRestore()
					}
					pane := ui.Column().Key("mobile-panel").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
						mygostyle.Overflow(mygostyle.Clip), mygostyle.TextColor(func() mygostyle.Color { return tokens().SidebarForeground })).
						Role(ui.RoleNavigation).Label(label).Ref(&state.mobilePanel)
					if shortcuts {
						pane.OverlayShortcut(ui.Cmd, ui.KeyB, state.Toggle).OverlayShortcut(ui.Ctrl, ui.KeyB, state.Toggle)
					}
					c.Post(func() { state.panelChanged.Update(func(n uint64) uint64 { return n + 1 }) })
					ui.OnCleanup(func() {
						if state.mobilePanel == pane {
							state.mobilePanel = ui.Element{}
							c.Post(func() { state.panelChanged.Update(func(n uint64) uint64 { return n + 1 }) })
						}
					})
					if p.MobileSwipe {
						pane.Style(mygostyle.Height(height))
						if side == overlay.Left {
							pane.Style(mygostyle.Padding(0, 20, 0, 0))
						} else {
							pane.Style(mygostyle.Padding(0, 0, 0, 20))
						}
					} else {
						pane.Style(mygostyle.Background(func() mygostyle.Color { return tokens().Sidebar }))
					}
					pane.Children(func() {
						sidebarBody(host, key+":mobile", state, selected, p, root, func() bool { return false }, left, true, &popupErr)
					})
				}
				if p.MobileSwipe {
					overlay.DrawerSwipeArea(state.MobileOpen, overlay.DrawerSwipeAreaProps{Side: side, Thickness: 12}).Key("mobile-swipe-area")
					overlay.Drawer(state.MobileOpen, overlay.DrawerProps{Title: label, Description: "Mobile navigation", Side: side,
						SizeSource:     func() float32 { return min(mobileWidth, max(1, window.Get().Width*.9)) },
						ConfigurePanel: func(panel ui.Element) { drawerPanel = panel }, NoScroll: true, HandleOnly: true,
						HideHeader: true, HideClose: p.HideMobileClose, ContentPadding: &zero, ContentGap: &zero, ReturnFocus: &state.restore, OnOpenChangeComplete: restoreMobile}, content)
				} else {
					overlay.Sheet(state.MobileOpen, overlay.SheetProps{Title: label, Description: "Mobile navigation", Side: side,
						Size: mobileWidth, HideHeader: true, HideClose: p.HideMobileClose, ContentPadding: &zero, ContentGap: &zero, ReturnFocus: &state.restore, OnOpenChangeComplete: restoreMobile}, content)
				}
			})
		})
	})
	// Publish the responsive mode once the desktop panel reference exists so
	// external triggers built before the layout can link to it immediately.
	ui.Watch(mobile, func(on, _ bool) {
		state.mobile.Set(on)
		if !on {
			state.MobileOpen.Set(false)
		}
		state.panelChanged.Update(func(n uint64) uint64 { return n + 1 })
	})
	return root, popupErr
}

func sidebarBody(host *desktop.Host, key string, state *SidebarState, selected *ui.Signal[string], p SidebarLayoutProps, root ui.Element, icon, left func() bool, mobile bool, popupErr *error) {
	tokens := theme.TokensReader()
	theme.WithSurfaceFrom(func() mygostyle.Color { return tokens().Sidebar }, func() {
		if p.Header != nil {
			sidebarContentColumn().Style(mygostyle.Padding(8), mygostyle.Gap(8)).Children(p.Header)
		}
		sidebarContentColumn().Style(mygostyle.Grow(1), mygostyle.MinHeight(0)).Children(func() {
			appearance := sidebarStyleReader()
			ui.ScrollView().Key("items").Style(mygostyle.Grow(1), mygostyle.Width(mygostyle.Fill), mygostyle.MinHeight(0),
				mygostyle.Gap(func() float32 { return appearance().groupGap })).
				Scrollbars(false).Children(func() {
				if len(p.Items) > 0 || p.ItemsSource != nil {
					ui.Column().Key("routes").Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true),
						mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Padding(appearance().groupY, 8) }),
						mygostyle.Gap(func() float32 { return appearance().menuGap })).Children(func() {
						if p.ItemsSource == nil {
							sidebarTree(host, key, state, selected, p, root, p.Items, icon, left, mobile, nil, 0, popupErr)
							return
						}
						ui.ForStore(func() []sidebarRouteEntry { return sidebarRouteEntries(p.ItemsSource()) },
							func(entry sidebarRouteEntry) sidebarRouteKey { return entry.key }, func(entry *ui.Store[sidebarRouteEntry]) {
								if entry.Peek().key.heading {
									label := entry.Select(func(v *sidebarRouteEntry) string { return v.item.Label })
									sidebarTreeHeading(entry.Peek().key.item, label.Get, icon)
									return
								}
								item := entry.Field(func(v *sidebarRouteEntry) *SidebarItem { return &v.item })
								ui.Dynamic(func() {
									current := item.Get()
									ui.Untrack(func() struct{} {
										sidebarRoute(host, key, state, selected, p, root, current, icon, left, mobile, nil, 0, popupErr)
										return struct{}{}
									})
								})
							})
					})
				}
				for _, group := range p.Groups {
					sidebarSection(host, key, state, selected, p, root, group, icon, left, mobile, popupErr)
				}
			})
		})
		if p.Footer != nil {
			ui.Column().Key("footer").Style(mygostyle.Padding(8), mygostyle.Gap(8)).Children(p.Footer)
		}
	})
}

func sidebarReveal(panel ui.Element, open func() bool, content func()) {
	if open == nil {
		panel.Children(content)
		return
	}
	visited := ui.NewSignal(false)
	ui.Watch(open, func(on, _ bool) {
		if on {
			visited.Set(true)
		}
	})
	panel.Hidden(func() bool { return !open() }).Children(func() { ui.Show(visited, content) })
}

func sidebarSection(host *desktop.Host, key string, state *SidebarState, selected *ui.Signal[string], p SidebarLayoutProps, root ui.Element, group SidebarGroup, icon, left func() bool, mobile bool, popupErr *error) {
	appearance := sidebarStyleReader()
	ui.Column().Key(group.Key).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.NoShrink(true),
		mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Padding(appearance().groupY, 8) })).
		Role(ui.RoleGroup).Label(group.Label).Hidden(func() bool { return icon() && group.HideInIcon }).Children(func() {
		var open func() bool
		var toggle ui.Element
		if group.Label != "" || group.Action != nil || group.Collapsible {
			ui.Row().Key("label").Style(mygostyle.MinWidth(0), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(4),
				mygostyle.Height(32), mygostyle.Align(mygostyle.Center)).Hidden(icon).Children(func() {
				if group.Collapsible {
					expanded := state.group(group.Key, group.DefaultOpen)
					open = func() bool { return icon() || expanded.Get() }
					toggle = StyleSidebarMenuButton(ui.ButtonBase().Role(ui.RoleDisclosure).Expanded(expanded),
						SidebarMenuButtonProps{Label: group.Label}, func() {
							sidebarLabel(group.Label)
							size := func() float32 { return appearance().smallIcon }
							indicator.ChevronDown().Style(mygostyle.Width(size), mygostyle.Height(size),
								mygostyle.Rotate(func() float32 {
									if expanded.Get() {
										return 180
									}
									return 0
								}))
						}).Style(mygostyle.Height(32), sidebarHeadingInset(appearance), mygostyle.Grow(1), mygostyle.MinWidth(0)).
						OnClick(func() {
							next := !expanded.Peek()
							expanded.Set(next)
							root.SetChanged()
							if p.OnGroupChange != nil {
								p.OnGroupChange(group.Key, next)
							}
						})
				} else {
					sidebarLabel(group.Label)
				}
				if group.Action != nil {
					group.Action()
				}
			})
		}
		panel := ui.Column().Key("content").Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0),
			mygostyle.Gap(func() float32 { return appearance().menuGap }))
		toggle.Controls(panel)
		sidebarReveal(panel, open, func() {
			rows := func() {
				sidebarTree(host, key, state, selected, p, root, group.Items, icon, left, mobile, nil, 0, popupErr)
			}
			if group.ItemsVisible != nil {
				ui.Show(group.ItemsVisible, rows)
			} else {
				rows()
			}
			if group.Content != nil {
				group.Content()
			}
		})
	})
}

type sidebarRouteKey struct {
	item    string
	heading bool
}

type sidebarRouteEntry struct {
	key  sidebarRouteKey
	item SidebarItem
}

func sidebarRouteEntries(items []SidebarItem) []sidebarRouteEntry {
	rows := make([]sidebarRouteEntry, 0, len(items))
	group := ""
	for _, item := range items {
		if item.Group != "" && item.Group != group {
			group = item.Group
			rows = append(rows, sidebarRouteEntry{sidebarRouteKey{item.Key, true}, SidebarItem{Label: group}})
		}
		rows = append(rows, sidebarRouteEntry{sidebarRouteKey{item.Key, false}, item})
	}
	return rows
}

func sidebarTreeHeading(key string, label func() string, icon func() bool) {
	ui.Row().Key(sidebarHeadingKey(key)).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(32),
		mygostyle.Align(mygostyle.Center), sidebarHeadingInset(sidebarStyleReader())).Hidden(icon).
		Children(func() { sidebarLabelFrom(label) })
}

func sidebarTree(host *desktop.Host, key string, state *SidebarState, selected *ui.Signal[string], p SidebarLayoutProps, root ui.Element, items []SidebarItem, icon, left func() bool, mobile bool, disabled func() bool, depth int, popupErr *error) {
	for _, entry := range sidebarRouteEntries(items) {
		if entry.key.heading {
			sidebarTreeHeading(entry.key.item, func() string { return entry.item.Label }, icon)
		} else {
			sidebarRoute(host, key, state, selected, p, root, entry.item, icon, left, mobile, disabled, depth, popupErr)
		}
	}
}

func sidebarRoute(host *desktop.Host, key string, state *SidebarState, selected *ui.Signal[string], p SidebarLayoutProps, root ui.Element, item SidebarItem, icon, left func() bool, mobile bool, disabled func() bool, depth int, popupErr *error) {
	c := ui.Current()
	tokens := theme.TokensReader()
	appearance := sidebarStyleReader()
	mode, glyph := sidebarRowRegular, func() float32 { return 16 }
	if depth > 0 {
		mode, glyph = sidebarRowSubmenu, func() float32 { return appearance().smallIcon }
	}
	itemDisabled := func() bool {
		return item.Disabled || item.DisabledSource != nil && item.DisabledSource() || disabled != nil && disabled()
	}
	disclosure := len(item.Children) > 0 && !item.AlwaysShowChildren
	container := ui.Column().Key(item.Key).Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true)).Group()
	container.Children(func() {
		expanded := ui.NewSignal(true)
		if disclosure {
			expanded = state.group(item.Key, item.DefaultOpen)
		}
		publish := func(next bool) {
			if itemDisabled() {
				return
			}
			if icon() {
				if state.toggle != nil {
					state.Toggle()
				} else {
					state.Collapsed.Set(false)
				}
			}
			if expanded.Peek() == next {
				return
			}
			expanded.Set(next)
			root.SetChanged()
			if p.OnGroupChange != nil {
				p.OnGroupChange(item.Key, next)
			}
		}
		selectRoute := func() {
			if itemDisabled() {
				return
			}
			if selected.Peek() != item.Key {
				selected.Set(item.Key)
				root.SetChanged()
				if p.OnSelect != nil {
					p.OnSelect(item.Key)
				}
			}
			if mobile {
				state.MobileOpen.Set(false)
			}
		}
		var trigger, expandButton ui.Element
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(4), mygostyle.Align(mygostyle.Center)).Children(func() {
			trigger = ui.ButtonBase()
			if disclosure && !item.SeparateDisclosure {
				trigger.Role(ui.RoleDisclosure).Expanded(expanded)
				expandButton = trigger
			} else if !item.Button {
				trigger.Role(ui.RoleLink)
			}
			styleSidebarMenuButton(trigger, SidebarMenuButtonProps{Label: item.Label, Description: item.Description, Icon: item.Icon,
				Size: item.Size, IsActive: func() bool { return item.Key == selected.Get() }, DisabledSource: itemDisabled, Outline: item.Outline}, mode, func() {
				if item.Icon != nil {
					g := ui.Icon(item.Icon).Style(mygostyle.Width(glyph), mygostyle.Height(glyph), mygostyle.NoShrink(true)).AccessHidden(true)
					if mode == sidebarRowSubmenu {
						g.Style(mygostyle.TextColor(func() mygostyle.Color { return tokens().SidebarAccentForeground }))
					}
				} else {
					ui.Show(icon, func() {
						ui.Text(initial(item.Label)).Style(mygostyle.Width(16), mygostyle.Height(16)).AccessHidden(true)
					})
				}
				ui.Show(func() bool { return !icon() }, func() {
					ui.Text(item.Label).Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.SingleLine(true))
					if item.Badge != "" {
						ui.Text(item.Badge).Style(mygostyle.FontSize(ui.Untrack(func() float32 { return theme.ControlFontSize(12, 0) })), mygostyle.FontWeight(500))
					}
					if disclosure && !item.SeparateDisclosure {
						sidebarSubmenuIndicator(expanded.Get, glyph)
					}
				})
			})
			trigger.Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.MinWidth(0),
				mygostyle.When(icon, mygostyle.Width(32), mygostyle.Height(32), mygostyle.Basis(32), mygostyle.Grow(0), mygostyle.NoShrink(true), mygostyle.Padding(0), mygostyle.Justify(mygostyle.Center)))
			trigger.OnClick(func() {
				if disclosure && (!item.SeparateDisclosure || icon()) {
					publish(icon() || !expanded.Peek())
				} else {
					selectRoute()
				}
			})
			if disclosure && item.SeparateDisclosure {
				expandButton = sidebarActionFace(ui.ButtonBase().Role(ui.RoleDisclosure).Label("Toggle " + item.Label).Disabled(itemDisabled).Expanded(expanded).Hidden(icon))
				expandButton.Children(func() { sidebarSubmenuIndicator(expanded.Get, func() float32 { return appearance().smallIcon }) }).OnClick(func() { publish(!expanded.Peek()) })
			}
			if expandButton.Valid() {
				expandButton.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Mods != 0 {
						return false
					}
					expand, close := ui.KeyRight, ui.KeyLeft
					if c.Direction() == ui.RightToLeft {
						expand, close = close, expand
					}
					switch ev.Key {
					case expand:
						publish(true)
					case close:
						publish(false)
					default:
						return false
					}
					return true
				})
			}
			ui.Show(icon, func() {
				text := item.Tooltip
				if text == "" {
					text = item.Label
				}
				if host == nil && desktop.HostOf() == nil {
					overlay.InWindowTooltip(trigger, text, overlay.TooltipProps{})
					return
				}
				ui.DynamicOn(left, func(onLeft bool) {
					placement := mygo.PlacementRight
					if !onLeft {
						placement = mygo.PlacementLeft
					}
					popupKey := key + ":tooltip:" + item.Key + ":" + string(placement)
					if err := desktop.Tooltip(host, popupKey, trigger, text, desktop.TooltipProps{Placement: placement, Gap: 8, DisabledSource: itemDisabled}); err != nil && *popupErr == nil {
						*popupErr = err
					}
				})
			})
			if item.Action != nil {
				action := ui.Box().Disabled(itemDisabled).Hidden(icon)
				if item.ActionOnHover && !mobile {
					action.Style(mygostyle.Opacity(0), mygostyle.GroupHover(mygostyle.Opacity(1)), mygostyle.GroupFocusWithin(mygostyle.Opacity(1)))
				}
				action.Children(item.Action)
			}
		})
		if len(item.Children) > 0 {
			panel := ui.Column().Key("sub-items").Style(mygostyle.Gap(4), mygostyle.Margin(0, 14, 0, 14), mygostyle.Padding(2, 10),
				mygostyle.BorderColor(func() mygostyle.Color { return tokens().SidebarBorder }),
				mygostyle.Dynamic(func() mygostyle.Attr {
					if c.Direction() == ui.RightToLeft {
						return mygostyle.BorderWidth(0, 1, 0, 0)
					}
					return mygostyle.BorderWidth(0, 0, 0, 1)
				})).Role(ui.RoleGroup).Label(item.Label + " routes").Disabled(itemDisabled).DimDisabled(false)
			expandButton.Controls(panel)
			sidebarReveal(panel, func() bool { return !icon() && expanded.Get() }, func() {
				sidebarTree(host, key, state, selected, p, root, item.Children, icon, left, mobile, itemDisabled, depth+1, popupErr)
			})
		}
	})
}

func sidebarSubmenuIndicator(open func() bool, size func() float32) {
	c := ui.Current()
	indicator.ChevronDown().Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.Rotate(func() float32 {
		if open() {
			return 0
		}
		if c.Direction() == ui.RightToLeft {
			return 90
		}
		return -90
	}), motion.Feedback(motion.Transition()))
}
