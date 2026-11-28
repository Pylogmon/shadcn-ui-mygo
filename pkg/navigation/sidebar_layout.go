package navigation

import (
	"errors"
	"math"
	"time"

	"github.com/egoist/mygo"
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
	// Button uses native button semantics for a local action.
	Button bool
	// AlwaysShowChildren keeps the subnavigation open. The parent remains selectable.
	AlwaysShowChildren bool
	// SeparateDisclosure gives the parent route and submenu toggle their own buttons.
	SeparateDisclosure bool
	Size               SidebarItemSize
	Children           []SidebarItem
	// Action is an independent sibling of the route/disclosure control.
	Action func(*ui.Context)
	// ActionOnHover also reveals the action on keyboard focus and on mobile.
	ActionOnHover bool
}

// SidebarGroup gives a section its own label, action and optional disclosure.
type SidebarGroup struct {
	Key, Label                           string
	Items                                []SidebarItem
	Collapsible, DefaultOpen, HideInIcon bool
	Action, Content                      func(*ui.Context)
}

// SidebarState is caller-owned and JSON-serializable. A state belongs to one
// SidebarWith instance. Desktop collapse and mobile visibility are independent.
type SidebarState struct {
	Collapsed                 bool
	MobileOpen                bool
	Groups                    map[string]bool
	mobile                    bool
	available                 float32
	restore                   *ui.Handle
	desktopPanel, mobilePanel ui.Handle
	mainPanel                 ui.Handle
	triggers                  []*ui.Handle
	pendingTrigger            *ui.Handle
	dirty, toggleDirty        bool
	desktopVisited            bool
	mobileActive              bool
	mobileOpenedByShortcut    bool
	checkKeyboardReturn       bool
}

func (s *SidebarState) IsMobile() bool { return s != nil && s.mobile }

// Toggle changes the caller-owned state in the current responsive mode.
// For a controlled desktop sidebar, change the bound DesktopOpen instead.
func (s *SidebarState) Toggle() {
	if s == nil {
		return
	}
	if s.mobile {
		s.MobileOpen = !s.MobileOpen
	} else {
		s.Collapsed = !s.Collapsed
	}
	s.dirty, s.toggleDirty = true, true
}

type SidebarLayoutProps struct {
	Items                                     []SidebarItem
	Groups                                    []SidebarGroup
	Label, ContentLabel                       string
	Variant                                   SidebarVariant
	Collapse                                  SidebarCollapse
	Side                                      SidebarSide
	Width, IconWidth, MobileWidth, Breakpoint float32
	// AvailableWidth explicitly defines the responsive container width. Zero
	// uses this layout's measured bounds, with window width only before layout.
	AvailableWidth float32
	// Mobile overrides breakpoint detection when non-nil, e.g. an embedded demo.
	Mobile                            *bool
	HideTrigger, HideRail, NoShortcut bool
	// DesktopOpen optionally binds the desktop expansion to an application
	// value. It is independent of the mobile panel and is never written here.
	DesktopOpen *bool
	// OnDesktopOpenChange reports a user request when DesktopOpen is bound.
	// Update the binding to accept the request. Direct updates are silent.
	OnDesktopOpenChange func(open bool)
	// HideMobileClose lets an embedded mobile panel use its backdrop, keyboard
	// or route selection for dismissal.
	HideMobileClose bool
	// MobileSwipe allows opening from the sidebar edge and swiping the mobile
	// panel closed. The regular keyboard trigger and desktop layout also work.
	MobileSwipe    bool
	Header, Footer func(*ui.Context)
	OnSelect       func(string)
	OnToggle       func(collapsed, mobileOpen bool)
	OnGroupChange  func(key string, open bool)
}

// SidebarTrigger toggles the instance using its current responsive mode. It is
// a real, accessible native button; any number of caller-built triggers may exist.
func SidebarTrigger(c *ui.Context, state *SidebarState) ui.Element {
	icon := outlined.LeftPanelClose()
	if c.Direction() == ui.RightToLeft {
		icon = outlined.RightPanelClose()
	}
	return sidebarTrigger(c, state, "Toggle sidebar", icon, nil)
}

// SidebarTriggerWith builds a custom face on the registered sidebar trigger.
func SidebarTriggerWith(c *ui.Context, state *SidebarState, label string, content func(*ui.Context)) ui.Element {
	return sidebarTrigger(c, state, label, nil, content)
}

func sidebarTrigger(c *ui.Context, state *SidebarState, label string, icon *ui.SVG, content func(*ui.Context)) ui.Element {
	button := control.Button(c, "", control.ButtonProps{Label: label, Icon: icon, Variant: control.Ghost, Size: control.IconSmall})
	handle := ui.Local(button, "sidebar.trigger", func() ui.Handle { return ui.Handle{} })
	button.Bind(handle)
	if state != nil {
		known := false
		for _, registered := range state.triggers {
			known = known || registered == handle
		}
		if !known {
			state.triggers = append(state.triggers, handle)
		}
		if state.restore == nil {
			state.restore = handle
		}
		sidebarConfigureTrigger(c, state, button)
		if button.Clicked() {
			// Route activation through the layout with its current mode and
			// controlled value, regardless of where the trigger was built.
			state.pendingTrigger = handle
			c.Invalidate()
		}
	}
	if content != nil {
		button.Children(func() { content(c) })
	}
	return button
}

func sidebarConfigureTrigger(c *ui.Context, state *SidebarState, button ui.Element) {
	button.Expanded(state.MobileOpen && state.mobile || !state.Collapsed && !state.mobile).HasPopup(ui.PopupNone)
	panel := c.Resolve(state.desktopPanel)
	if state.mobile {
		button.HasPopup(ui.PopupDialog)
		panel = c.Resolve(state.mobilePanel)
	}
	if panel.Valid() {
		button.Controls(panel)
	}
}

func sidebarRequestToggle(s *SidebarState, p SidebarLayoutProps) {
	if s.mobile || p.DesktopOpen == nil {
		s.Toggle()
		return
	}
	if p.OnDesktopOpenChange == nil {
		return
	}
	wasOpen := *p.DesktopOpen
	p.OnDesktopOpenChange(!wasOpen)
	s.Collapsed = !*p.DesktopOpen
	if *p.DesktopOpen != wasOpen {
		s.dirty, s.toggleDirty = true, true
	}
}

func sidebarApplyTrigger(s *SidebarState, p SidebarLayoutProps) {
	if s.pendingTrigger != nil {
		s.restore, s.pendingTrigger = s.pendingTrigger, nil
		sidebarRequestToggle(s, p)
	}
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

func sidebarShortcut(e ui.Element) bool {
	return e.Shortcut(ui.Cmd, ui.KeyB) || e.Shortcut(ui.Ctrl, ui.KeyB)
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
	if s.Groups == nil {
		s.Groups = map[string]bool{}
	}
	for _, item := range items {
		if len(item.Children) > 0 {
			if _, ok := s.Groups[item.Key]; !ok && !item.AlwaysShowChildren {
				s.Groups[item.Key] = item.DefaultOpen
			}
			sidebarInitGroups(s, item.Children)
		}
	}
}

// SidebarWith composes the sidebar and its main/inset area. On small layouts it
// replaces the desktop pane with an in-window modal Sheet. Header, Footer and
// main build in the current Context; tooltips use an explicit independent Host.
func SidebarWith(c *ui.Context, host *desktop.Host, key string, selected *string, state *SidebarState, p SidebarLayoutProps, main func(*ui.Context)) (ui.Element, error) {
	if c == nil || !c.Valid() || key == "" || selected == nil || state == nil {
		return ui.Element{}, errors.New("navigation: SidebarWith needs a live context, stable key, route and state")
	}
	root := ui.Row(c.Key("sidebar-layout:" + key)).Fill().MinWidth(0).MinHeight(0).Clip()
	for _, n := range []float32{p.Width, p.IconWidth, p.MobileWidth, p.Breakpoint, p.AvailableWidth} {
		if !sidebarFinite(n) {
			return root.Invalid(true), errors.New("navigation: sidebar dimensions must be finite")
		}
	}
	keys := map[string]bool{}
	if !sidebarValidate(p.Items, keys) {
		return root.Invalid(true), errors.New("navigation: sidebar items require unique nonempty keys")
	}
	for _, section := range p.Groups {
		if section.Key == "" || keys[section.Key] {
			return root.Invalid(true), errors.New("navigation: sidebar groups and items require unique nonempty keys")
		}
		keys[section.Key] = true
		if !sidebarValidate(section.Items, keys) {
			return root.Invalid(true), errors.New("navigation: sidebar groups and items require unique nonempty keys")
		}
	}
	sidebarInitGroups(state, p.Items)
	for _, section := range p.Groups {
		sidebarInitGroups(state, section.Items)
		if _, exists := state.Groups[section.Key]; !exists && section.Collapsible {
			state.Groups[section.Key] = section.DefaultOpen
		}
	}
	beforeMobile := state.MobileOpen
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
	iconWidth = min(width, iconWidth)
	available := p.AvailableWidth
	if available <= 0 {
		available = state.available
	}
	if available <= 0 {
		available, _ = c.Size()
	}
	mobile := available < breakpoint && p.Collapse != SidebarFixed
	if p.Mobile != nil && p.Collapse != SidebarFixed {
		mobile = *p.Mobile
	}
	if !mobile && state.mobile {
		state.MobileOpen = false
	}
	state.mobile = mobile
	if p.DesktopOpen != nil {
		state.Collapsed = !*p.DesktopOpen
	}
	sidebarApplyTrigger(state, p)
	dir := c.Direction()
	left := sidebarLeft(p.Side, dir)
	mobileSide := overlay.Right
	if left {
		mobileSide = overlay.Left
	}
	t := theme.TokensOf(c)
	style := sidebarStyleOf(t.Style)
	label := p.Label
	if label == "" {
		label = "Sidebar"
	}
	contentLabel := p.ContentLabel
	if contentLabel == "" {
		contentLabel = "Content"
	}
	root.Direction(ui.LeftToRight)
	if p.Variant == SidebarInset {
		root.Background(t.Sidebar)
	}
	shortcuts := !p.NoShortcut && p.Collapse != SidebarFixed
	if shortcuts && (!mobile || !state.MobileOpen) && sidebarShortcut(root) {
		state.mobileOpenedByShortcut = mobile
		sidebarRequestToggle(state, p)
		c.Invalidate()
	}
	collapsed := state.Collapsed && p.Collapse != SidebarFixed
	icon := collapsed && p.Collapse == SidebarIcon && !mobile
	off := collapsed && p.Collapse == SidebarOffcanvas && !mobile
	padding := float32(0)
	if p.Variant != SidebarStandard {
		padding = min(8, width/4)
	}
	iconWidth = min(iconWidth, max(1, width-padding*2))
	gapWidth := width
	if icon {
		gapWidth = iconWidth + padding*2
	}
	if off || mobile {
		gapWidth = 0
	}
	duration := 200 * time.Millisecond
	if motion.Reduced(c) {
		duration = -1
	}
	animate := func(key string, target float32) float32 {
		if duration < 0 {
			return root.Jump(key, target)
		}
		return root.AnimateWith(key, target, duration, ui.Linear)
	}
	gapWidth = animate("sidebar-gap", gapWidth)
	panelWidth := max(1, width-padding*2)
	if icon {
		panelWidth = iconWidth
	}
	panelWidth = animate("sidebar-width", panelWidth)
	translation := float32(0)
	if off {
		translation = width
		if left {
			translation = -translation
		}
	}
	translation = animate("sidebar-offset", translation)
	insetNear := float32(0)
	if collapsed {
		insetNear = 8
	}
	insetNear = animate("sidebar-inset-near", insetNear)
	restoreDesktop := off && state.desktopPanel.FocusWithin(c)
	var popupErr error
	restoreMobile := state.checkKeyboardReturn && !state.MobileOpen && !root.FocusWithin()
	state.checkKeyboardReturn = false
	waitForKeyboardReturn := false
	buildPane := func() {
		if mobile {
			return
		}
		slot := ui.Box(c.Key("desktop-slot")).Width(gapWidth).FillHeight().Shrink(0)
		slot.Children(func() {
			pane := ui.Column(c.Key("desktop-panel")).Absolute().Left(padding).Top(padding).Bottom(padding).Width(panelWidth).Clip().
				Direction(dir).Background(t.Sidebar).TextColor(t.SidebarForeground).Role(ui.RoleNavigation).Label(label).
				AccessHidden(off).IgnoreInput(off).Disabled(off).DimDisabled(false).Translate(translation, 0).Bind(&state.desktopPanel)
			if p.Variant == SidebarFloating {
				pane.Border(1, t.SidebarBorder).Radius(t.Radius*style.floatingRadius).Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, .1))
			}
			if p.Variant == SidebarStandard {
				if left {
					pane.BorderWidth(0, 1, 0, 0)
				} else {
					pane.BorderWidth(0, 0, 0, 1)
				}
				pane.BorderColor(t.SidebarBorder)
			}
			if !off {
				state.desktopVisited = true
			}
			pane.Children(func() {
				if state.desktopVisited {
					sidebarBody(c, host, key, state, selected, p, icon, left, &popupErr)
				}
			})
		})
	}
	buildMain := func() {
		body := ui.Column(c.Key("main")).Grow(1).MinWidth(0).MinHeight(0).FillHeight().Direction(dir).Background(t.Background).TextColor(t.Foreground).Role(ui.RoleRegion).Label(contentLabel).Focusable().TabStop(false).Bind(&state.mainPanel)
		if p.Variant == SidebarInset && !mobile {
			body.Margin(8).Radius(t.Radius*style.insetRadius).Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, .1))
			if left {
				body.Margin(8, 8, 8, insetNear)
			} else {
				body.Margin(8, insetNear, 8, 8)
			}
		}
		body.Children(func() {
			if !p.HideTrigger && p.Collapse != SidebarFixed {
				ui.Row(c).Height(48).PaddingX(16).AlignItems(ui.Center).Children(func() { SidebarTrigger(c, state) })
			}
			ui.Column(c).Grow(1).MinHeight(0).FillWidth().Children(func() {
				if main != nil {
					main(c)
				}
			})
		})
	}
	root.Children(func() {
		if left {
			buildPane()
			buildMain()
		} else {
			buildMain()
			buildPane()
		}
		if mobile && p.MobileSwipe {
			overlay.DrawerSwipeArea(c.Key("mobile-swipe-area"), &state.MobileOpen, overlay.DrawerSwipeAreaProps{Side: mobileSide, Thickness: 12})
		}
		// Draw the rail after main, so its hover line remains above the inset
		// surface even when offcanvas collapse has reduced the sidebar gap to 0.
		if !mobile && !p.HideRail && p.Collapse != SidebarFixed {
			rail := ui.ButtonBase(c.Key("rail")).Label("Toggle sidebar rail").TabStop(false).Absolute().Top(0).Bottom(0).Width(16).Cursor(ui.CursorResizeEW)
			if left {
				rail.Left(gapWidth - 8)
			} else {
				rail.Right(gapWidth - 8)
			}
			rail.Draw(func(p *ui.Painter, r ui.Rect) {
				if rail.Hovered() {
					p.Fill(ui.Rect{X: r.X + r.W/2 - 1, Y: r.Y, W: 2, H: r.H}, t.SidebarBorder, 0)
				}
			})
			if rail.Clicked() {
				sidebarRequestToggle(state, p)
				c.Invalidate()
			}
		}
		ui.Box(c.Key("measure")).Absolute().Fill().IgnoreInput(true).AccessHidden(true).Draw(func(_ *ui.Painter, r ui.Rect) {
			// Resolve after the whole view is built: external triggers can come
			// before or after this layout and can disappear conditionally.
			restoreValid := false
			if state.restore != nil {
				e := c.Resolve(*state.restore)
				restoreValid = e.Valid() && !e.IsDisabled()
			}
			if !restoreValid || state.restore == &state.mainPanel {
				previous := state.restore
				state.restore = &state.mainPanel
				for _, trigger := range state.triggers {
					if e := c.Resolve(*trigger); e.Valid() && !e.IsDisabled() {
						state.restore = trigger
						break
					}
				}
				if previous != nil && previous != state.restore {
					previous.CancelFocus(c)
				}
			}
			if restoreDesktop || restoreMobile {
				state.restore.Focus(c)
				// Draw follows MyGo's focus-request commit. Schedule one build
				// to apply this stable-handle request, then the flags settle.
				c.Invalidate()
			}
			if waitForKeyboardReturn {
				state.checkKeyboardReturn = true
				c.Invalidate()
			}
			if state.available != r.W {
				state.available = r.W
				if p.AvailableWidth <= 0 && p.Mobile == nil {
					c.Invalidate()
				}
			}
		})
	})
	sidebarApplyTrigger(state, p)
	if !mobile {
		state.MobileOpen = false
	}
	const mobileDescription = "Mobile navigation"
	zero := float32(0)
	buildMobile := func() {
		pane := ui.Column(c.Key("mobile-panel")).Fill().Clip().Direction(dir).TextColor(t.SidebarForeground).Role(ui.RoleNavigation).Label(label).Bind(&state.mobilePanel)
		if p.MobileSwipe {
			// Leave the drawer's inward grip uncovered by navigation items.
			if left {
				pane.Padding(0, 20, 0, 0)
			} else {
				pane.Padding(0, 0, 0, 20)
			}
		} else {
			pane.Background(t.Sidebar)
		}
		pane.Children(func() { sidebarBody(c, host, key, state, selected, p, false, left, &popupErr) })
	}
	var modal ui.Element
	if p.MobileSwipe {
		windowWidth, _ := c.Size()
		// Let the inward grip win the native touch hit test beside the page.
		modal = overlay.Drawer(c.Key("sidebar-mobile:"+key), &state.MobileOpen, overlay.DrawerProps{
			Title: label, Description: mobileDescription, Side: mobileSide, Size: mobileWidth, MaxSize: max(1, windowWidth*.9),
			NoScroll: true, DisableSwipe: !mobile, HandleOnly: true, HideHeader: true, HideClose: p.HideMobileClose,
			ContentPadding: &zero, ContentGap: &zero,
			OnOpenChange: func(bool) { state.dirty, state.toggleDirty = true, true },
		}, buildMobile)
	} else {
		modal = overlay.Sheet(c.Key("sidebar-mobile:"+key), &state.MobileOpen, overlay.SheetProps{
			Title: label, Description: mobileDescription, Side: mobileSide, Size: mobileWidth, HideHeader: true, HideClose: p.HideMobileClose,
			ContentPadding: &zero, ContentGap: &zero,
		}, buildMobile)
	}
	if modal.Valid() {
		state.mobileActive = state.mobileActive || state.MobileOpen
		modal.Background(t.Sidebar).TextColor(t.SidebarForeground)
		// Native modal content is outside root's shortcut scope.
		if shortcuts && state.MobileOpen && sidebarShortcut(modal) {
			state.Toggle()
			c.Invalidate()
		}
	} else if state.mobileActive {
		state.mobileActive = false
		// MyGo already returns focus to the control that held it when the
		// modal appeared. Check the next committed frame for that focus
		// before falling back to an ordinary trigger.
		waitForKeyboardReturn = state.mobileOpenedByShortcut
		restoreMobile = restoreMobile || !waitForKeyboardReturn
		state.mobileOpenedByShortcut = false
	}
	currentTriggers := state.triggers[:0]
	for _, handle := range state.triggers {
		if button := c.Resolve(*handle); button.Valid() {
			currentTriggers = append(currentTriggers, handle)
			sidebarConfigureTrigger(c, state, button)
		}
	}
	state.triggers = currentTriggers
	if beforeMobile != state.MobileOpen {
		state.dirty, state.toggleDirty = true, true
	}
	if state.dirty {
		root.SetChanged()
		state.dirty = false
		c.Invalidate()
	}
	if state.toggleDirty {
		state.toggleDirty = false
		if p.OnToggle != nil {
			p.OnToggle(state.Collapsed, state.MobileOpen)
		}
	}
	return root, popupErr
}

func sidebarBody(c *ui.Context, host *desktop.Host, key string, s *SidebarState, selected *string, p SidebarLayoutProps, icon, left bool, popupErr *error) {
	t := theme.TokensOf(c)
	style := sidebarStyleOf(t.Style)
	theme.WithSurface(c, t.Sidebar, func() {
		if p.Header != nil {
			style.contentColumn(c.Key("header")).Padding(8).Gap(8).Children(func() { p.Header(c) })
		}
		style.contentColumn(c.Key("content")).Grow(1).MinHeight(0).Children(func() {
			ui.Scroll(c.Key("items")).Grow(1).FillWidth().MinHeight(0).Gap(style.groupGap).Scrollbars(false).Children(func() {
				if len(p.Items) > 0 {
					ui.Column(c.Key("routes")).FillWidth().Shrink(0).Padding(style.groupY, 8).Gap(style.menuGap).Children(func() {
						sidebarTree(c, host, key, s, selected, p, p.Items, icon, left, false, 0, popupErr)
					})
				}
				for _, section := range p.Groups {
					sidebarSection(c, host, key, s, selected, p, section, icon, left, popupErr)
				}
			})
		})
		if p.Footer != nil {
			ui.Column(c.Key("footer")).Padding(8).Gap(8).Children(func() { p.Footer(c) })
		}
	})
}

func sidebarSection(c *ui.Context, host *desktop.Host, key string, s *SidebarState, selected *string, p SidebarLayoutProps, section SidebarGroup, icon, left bool, popupErr *error) {
	if icon && section.HideInIcon {
		return
	}
	style := sidebarStyleOf(theme.TokensOf(c).Style)
	c = c.Key(section.Key)
	group := ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(style.groupY, 8).Role(ui.RoleGroup).Label(section.Label)
	group.Children(func() {
		build := func() {
			sidebarTree(c, host, key, s, selected, p, section.Items, icon, left, false, 0, popupErr)
			if section.Content != nil {
				section.Content(c)
			}
		}
		if icon || !section.Collapsible {
			if !icon && (section.Label != "" || section.Action != nil) {
				ui.Row(c.Key("label")).FillWidth().Height(32).AlignItems(ui.Center).PaddingX(style.labelInset).Children(func() {
					style.label(c, section.Label)
					if section.Action != nil {
						section.Action(c)
					}
				})
			}
			ui.Column(c.Key("content")).FillWidth().MinWidth(0).Gap(style.menuGap).Children(build)
			return
		}
		open := ui.Local(group, "expanded", func() bool { return s.Groups[section.Key] })
		*open = s.Groups[section.Key]
		var part ui.CollapsibleParts
		ui.Row(c.Key("label")).MinWidth(0).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
			part = ui.CollapsibleBase(c, open)
			StyleSidebarMenuButton(c, part.Trigger, SidebarMenuButtonProps{Label: section.Label}, func(child *ui.Context) {
				style.label(child, section.Label)
				indicator.ChevronDown(child).Size(style.smallIcon, style.smallIcon).Rotate(180 * part.Progress())
			}).Height(32).PaddingX(style.labelInset).Grow(1).MinWidth(0)
			if section.Action != nil {
				section.Action(c)
			}
		})
		if panel := part.Panel(build); panel.Valid() {
			panel.Gap(style.menuGap).AccessHidden(!*open).IgnoreInput(!*open).Disabled(!*open).DimDisabled(false)
			part.Trigger.Controls(panel)
		}
		if *open != s.Groups[section.Key] {
			s.Groups[section.Key], s.dirty = *open, true
			if p.OnGroupChange != nil {
				p.OnGroupChange(section.Key, *open)
			}
		}
	})
}

func sidebarTree(c *ui.Context, host *desktop.Host, key string, s *SidebarState, selected *string, p SidebarLayoutProps, items []SidebarItem, icon, left, disabled bool, depth int, popupErr *error) {
	t := theme.TokensOf(c)
	style := sidebarStyleOf(t.Style)
	mode, glyph := sidebarRowRegular, float32(16)
	if icon {
		mode = sidebarRowIcon
	} else if depth > 0 {
		mode, glyph = sidebarRowSubmenu, style.smallIcon
	}
	group := ""
	for _, item := range items {
		if item.Group != "" && item.Group != group && !icon {
			group = item.Group
			ui.Row(c.Key(sidebarHeadingKey(item.Key))).FillWidth().Height(32).AlignItems(ui.Center).PaddingX(style.labelInset).Children(func() {
				style.label(c, group)
			})
		}
		itemDisabled := disabled || item.Disabled
		disclosure := len(item.Children) > 0 && !item.AlwaysShowChildren
		separate := disclosure && item.SeparateDisclosure && !icon
		container := ui.Column(c.Key(item.Key)).FillWidth().Shrink(0)
		container.Children(func() {
			var part ui.CollapsibleParts
			var trigger, expandButton ui.Element
			var open *bool
			ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
				if disclosure {
					open = ui.Local(container, "expanded", func() bool { return s.Groups[item.Key] })
					*open = s.Groups[item.Key]
				}
				if disclosure && !separate {
					part = ui.CollapsibleBase(c, open)
					trigger, expandButton = part.Trigger, part.Trigger
				} else {
					trigger = ui.ButtonBase(c)
					if !item.Button {
						trigger.Role(ui.RoleLink)
					}
				}
				trigger.FillWidth().Grow(1).MinWidth(0)
				styleSidebarMenuButton(c, trigger, SidebarMenuButtonProps{
					Label: item.Label, Description: item.Description, Icon: item.Icon, Size: item.Size,
					Active: item.Key == *selected, Disabled: itemDisabled, Outline: item.Outline,
				}, mode, func(c *ui.Context) {
					if item.Icon != nil {
						icon := ui.Icon(c, item.Icon).Size(glyph, glyph).Shrink(0).AccessHidden(true)
						if mode == sidebarRowSubmenu {
							icon.TextColor(t.SidebarAccentForeground)
						}
					} else if icon {
						ui.Text(c, initial(item.Label)).Size(16, 16).AccessHidden(true)
					}
					if !icon {
						ui.Text(c, item.Label).Grow(1).MinWidth(0).SingleLine()
						if item.Badge != "" {
							ui.Text(c, item.Badge).FontSize(theme.ControlFontSize(c, 12, 0)).FontWeight(500)
						}
						if disclosure && !separate {
							sidebarSubmenuIndicator(c, part.Progress(), glyph)
						}
					}
				})
				if separate {
					part = ui.CollapsibleBase(c.Key("submenu"), open)
					expandButton = sidebarActionFace(c, part.Trigger.Label("Toggle "+item.Label).Disabled(itemDisabled), t, style)
					expandButton.Children(func() { sidebarSubmenuIndicator(c, part.Progress(), style.smallIcon) })
				}
				if !itemDisabled {
					if disclosure {
						expand, collapse := ui.KeyRight, ui.KeyLeft
						if c.Direction() == ui.RightToLeft {
							expand, collapse = collapse, expand
						}
						if expandButton.Shortcut(0, expand) {
							*open = true
						}
						if expandButton.Shortcut(0, collapse) {
							*open = false
						}
						if expandButton.Changed() || *open != s.Groups[item.Key] {
							s.Groups[item.Key] = *open
							s.dirty = true
							c.Invalidate()
							if p.OnGroupChange != nil {
								p.OnGroupChange(item.Key, *open)
							}
							if icon {
								s.Collapsed = false
								s.toggleDirty = true
							}
						}
					}
					if (!disclosure || separate) && trigger.Clicked() {
						if *selected != item.Key {
							*selected = item.Key
							s.dirty = true
							if p.OnSelect != nil {
								p.OnSelect(item.Key)
							}
						}
						if s.mobile {
							s.MobileOpen = false
							s.toggleDirty = true
							s.dirty = true
						}
					}
				}
				if icon {
					text := item.Tooltip
					if text == "" {
						text = item.Label
					}
					placement := mygo.PlacementRight
					if !left {
						placement = mygo.PlacementLeft
					}
					if err := desktop.Tooltip(c, host, key+":tooltip:"+item.Key, trigger, text, desktop.TooltipProps{Placement: placement, Gap: 8, Disabled: itemDisabled}); err != nil && *popupErr == nil {
						*popupErr = err
					}
				}
				if !icon && item.Action != nil {
					action := ui.Box(c).Disabled(itemDisabled)
					if item.ActionOnHover && !s.mobile && !container.Hovered() && !container.FocusWithin() {
						action.Opacity(0)
					}
					action.Children(func() { item.Action(c) })
				}
			})
			if len(item.Children) > 0 && !icon {
				build := func() {
					sidebarTree(c, host, key, s, selected, p, item.Children, false, left, itemDisabled, depth+1, popupErr)
				}
				panel := ui.Element{}
				shown := true
				if disclosure {
					panel, shown = part.Panel(build), *open
				} else {
					panel = ui.Column(c.Key("sub-items")).Children(build)
				}
				if panel.Valid() {
					panel.Gap(4).MarginX(14).Padding(2, 10).BorderColor(t.SidebarBorder).Role(ui.RoleGroup).Label(item.Label + " routes").AccessHidden(!shown).IgnoreInput(!shown).Disabled(!shown || itemDisabled).DimDisabled(false)
					if c.Direction() == ui.RightToLeft {
						panel.BorderWidth(0, 1, 0, 0)
					} else {
						panel.BorderWidth(0, 0, 0, 1)
					}
					if disclosure {
						expandButton.Controls(panel)
					}
				}
			}
		})
	}
}

func sidebarSubmenuIndicator(c *ui.Context, progress, size float32) {
	angle := 90 * (progress - 1)
	if c.Direction() == ui.RightToLeft {
		angle = -angle
	}
	indicator.ChevronDown(c).Size(size, size).Rotate(angle)
}
