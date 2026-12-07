package navigation

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func sidebarTestItems() []SidebarItem {
	return []SidebarItem{
		{Key: "home", Label: "Home", Group: "Workspace", Badge: "4"},
		{Key: "projects", Label: "Projects", DefaultOpen: true, Children: []SidebarItem{
			{Key: "current", Label: "Current project"},
			{Key: "off", Label: "Unavailable project", Disabled: true},
		}},
		{Key: "settings", Label: "Settings", Group: "Account", Size: SidebarItemSmall, Outline: true},
	}
}
func sidebarTestAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	info, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q: %+v", role, label, r.AccessAll())
	}
	return info
}
func sidebarTestClick(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	if err := r.Click(label); err != nil {
		t.Fatal(err)
	}
}
func sidebarTestView(t *testing.T, s *SidebarState, p *SidebarLayoutProps, route *ui.Signal[string], main func(), reduced bool) (*ui.Tester, *panelBackend, *int) {
	t.Helper()
	b := &panelBackend{}
	host := desktop.NewHostWithBackend(b)
	changes := new(int)
	r := ui.NewTesterWith(func() {
		theme.Apply()

		e, err := SidebarWith(host, "workspace", route, s, *p, main)
		if err != nil {
			t.Fatal(err)
		}
		e.OnChange(func() {
			*changes++
		})
	}, 1000, 500, ui.TesterOptions{ReduceMotion: reduced})
	return r, b, changes
}

func TestSidebarNestedDisclosureSelectionAndDisabledRoutes(t *testing.T) {
	s := &SidebarState{}
	route := ui.NewSignal("home")
	selects, groups := 0, 0
	disabled := ui.NewSignal(false)
	p := SidebarLayoutProps{Label: "Workspace navigation", Items: sidebarTestItems(), OnSelect: func(string) { selects++ }, OnGroupChange: func(string, bool) { groups++ }}
	p.Items[1].DisabledSource = disabled.Get
	r, _, changes := sidebarTestView(t, s, &p, route, func() { ui.Button("Editor action") }, false)
	home := sidebarTestAccess(t, r, ui.RoleLink, "Home")
	if home.Current != ui.CurrentPage {
		t.Fatal("current route has no native current-page state")
	}
	if !sidebarTestAccess(t, r, ui.RoleDisclosure, "Projects").Expanded {
		t.Fatal("default-expanded branch is closed")
	}
	sidebarTestClick(t, r, "Current project")
	if route.Get() != "current" || selects != 1 || *changes != 1 {
		t.Fatalf("route=%q selects=%d changes=%d", route.Get(), selects, *changes)
	}
	if err := r.Click("Unavailable project"); err != nil && !strings.Contains(err.Error(), "disabled") {
		t.Fatal(err)
	}
	if route.Get() != "current" || selects != 1 {
		t.Fatal("disabled child changed the route")
	}
	sidebarTestClick(t, r, "Projects")
	if s.Groups["projects"].Peek() || groups != 1 {
		t.Fatal("native disclosure did not update controlled group state")
	}
	r.Advance(300 * time.Millisecond)
	if _, ok := r.AccessByRole(ui.RoleLink, "Current project"); ok {
		t.Fatal("closed nested route is still accessible")
	}
	r.Key(0, ui.KeyRight)
	r.Advance(300 * time.Millisecond)
	if !s.Groups["projects"].Peek() || groups != 2 {
		t.Fatal("Right did not expand focused group")
	}
	disabled.Set(true)
	r.Frame()
	child := sidebarTestAccess(t, r, ui.RoleLink, "Current project")
	if !child.Disabled {
		t.Fatal("disabled group did not disable its descendant links")
	}
}

func TestSidebarResponsiveUsesContainerAndPreservesIndependentModes(t *testing.T) {
	s := &SidebarState{Collapsed: ui.NewSignal[bool](true)}
	route := ui.NewSignal("home")
	available := ui.NewSignal(float32(500))
	p := SidebarLayoutProps{Items: sidebarTestItems(), Collapse: SidebarIcon, AvailableWidthSource: available.Get}
	r, _, _ := sidebarTestView(t, s, &p, route, nil, true)
	if !s.IsMobile() {
		t.Fatal("embedded container width did not select mobile mode")
	}
	if _, ok := r.AccessByRole(ui.RoleNavigation, "Sidebar"); ok {
		t.Fatal("closed mobile mode still rendered desktop sidebar")
	}
	sidebarTestClick(t, r, "Toggle sidebar")
	if !s.MobileOpen.Peek() || !s.Collapsed.Peek() {
		t.Fatal("mobile toggle changed desktop collapse state")
	}
	if _, ok := r.AccessByRole(ui.RoleDialog, "Sidebar"); !ok {
		t.Fatal("mobile navigation is not a modal sheet")
	}
	r.Key(0, ui.KeyEscape)
	r.Advance(300 * time.Millisecond)
	if s.MobileOpen.Peek() || !r.Focused("Toggle sidebar") {
		t.Fatal("mobile Escape did not close and restore trigger")
	}
	available.Set(1000)
	r.Frame()
	if s.IsMobile() || !s.Collapsed.Peek() {
		t.Fatal("desktop transition lost independent desktop state")
	}
	nav := sidebarTestAccess(t, r, ui.RoleNavigation, "Sidebar")
	if math.Abs(float64(nav.Bounds.W-48)) > 1 {
		t.Fatalf("icon sidebar width=%v", nav.Bounds.W)
	}
}

func TestSidebarHoverActionRevealsOnPointerAndKeyboardFocus(t *testing.T) {
	state, route := &SidebarState{}, ui.NewSignal("")
	ink := style.RGB(255, 70, 34)
	props := SidebarLayoutProps{Items: []SidebarItem{{Key: "project", Label: "Project", ActionOnHover: true, Action: func() {
		ui.ButtonBase().Label("Project actions").Style(style.Width(24), style.Height(24), style.Background(ink))
	}}}}
	r, _, _ := sidebarTestView(t, state, &props, route, nil, true)
	action := sidebarTestAccess(t, r, ui.RoleButton, "Project actions")
	project := sidebarTestAccess(t, r, ui.RoleLink, "Project")
	x, y := int(action.Bounds.X+12), int(action.Bounds.Y+12)
	painted := func() bool { return r.Image().RGBAAt(x, y) == (color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: 255}) }
	if painted() || !action.Focusable {
		t.Fatal("unfocused row action should start visually subdued and remain in the Tab order")
	}
	r.MoveTo(ui.Point{X: project.Bounds.X + 8, Y: project.Bounds.Y + 10})
	if !painted() {
		t.Fatal("hovering over the route did not reveal its sibling action")
	}
	r.MoveTo(ui.Point{X: 800, Y: 200})
	if painted() {
		t.Fatal("the action stayed visible after the pointer left the row")
	}
	for range 4 {
		if r.Focused("Project actions") {
			break
		}
		r.Key(0, ui.KeyTab)
	}
	if !r.Focused("Project actions") || !painted() || route.Get() != "" {
		t.Fatal("keyboard focus did not reveal the actual action or accidentally selected the route")
	}
}

func TestSidebarMeasuredEmbeddingAndFixedMode(t *testing.T) {
	s := &SidebarState{}
	route := ui.NewSignal("home")
	collapse := ui.NewSignal(SidebarOffcanvas)
	r := ui.NewTester(func() {
		theme.Apply()
		ui.DynamicOn(collapse.Get, func(mode SidebarCollapse) {
			e, err := SidebarWith(nil, "embed", route, s, SidebarLayoutProps{Items: sidebarTestItems(), Collapse: mode}, nil)
			if err != nil {
				t.Fatal(err)
			}
			e.Style(style.Width(500))
		})
	}, 1000, 500)
	if !s.IsMobile() {
		t.Fatal("sidebar used full window instead of its 500 DIP container")
	}
	collapse.Set(SidebarFixed)
	r.Frame()
	if s.IsMobile() {
		t.Fatal("fixed sidebar unexpectedly became a mobile sheet")
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Toggle sidebar"); ok {
		t.Fatal("fixed sidebar exposes a collapse trigger")
	}
	if _, ok := r.AccessByRole(ui.RoleNavigation, "Sidebar"); !ok {
		t.Fatal("fixed sidebar disappeared")
	}
}

func TestSidebarMobileTrapSelectionAndViewportTransition(t *testing.T) {
	s := &SidebarState{}
	route := ui.NewSignal("home")
	mobile := ui.NewSignal(true)
	toggles := 0
	p := SidebarLayoutProps{Items: sidebarTestItems(), Label: "Workspace", Mobile: mobile, OnToggle: func(bool, bool) { toggles++ }}
	r, _, _ := sidebarTestView(t, s, &p, route, func() { ui.Button("Background action") }, false)
	sidebarTestClick(t, r, "Toggle sidebar")
	r.Advance(300 * time.Millisecond)
	if !s.MobileOpen.Peek() || toggles != 1 {
		t.Fatal("trigger did not open mobile navigation once")
	}
	for range 9 {
		r.Key(0, ui.KeyTab)
		if r.Focused("Background action") || r.Focused("Toggle sidebar") {
			t.Fatal("mobile modal Tab escaped to background")
		}
	}
	sidebarTestClick(t, r, "Settings")
	r.Advance(300 * time.Millisecond)
	if route.Get() != "settings" || s.MobileOpen.Peek() || toggles != 2 || !r.Focused("Toggle sidebar") {
		t.Fatalf("mobile selection route=%q open=%v toggles=%d", route.Get(), s.MobileOpen, toggles)
	}
	sidebarTestClick(t, r, "Toggle sidebar")
	r.Advance(300 * time.Millisecond)
	mobile.Set(false)
	r.Frame()
	r.Advance(300 * time.Millisecond)
	if s.MobileOpen.Peek() || s.IsMobile() {
		t.Fatal("desktop resize left mobile modal open")
	}
	if toggles != 4 {
		t.Fatalf("responsive close notification count=%d, want4", toggles)
	}
	if _, ok := r.AccessByRole(ui.RoleDialog, "Workspace"); ok {
		t.Fatal("desktop retained a stale modal")
	}
	if _, ok := r.AccessByRole(ui.RoleNavigation, "Workspace"); !ok {
		t.Fatal("desktop navigation not restored")
	}
}

func TestSidebarMobileSwipeOpensAndDismissesOnLogicalEdge(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			state := &SidebarState{Collapsed: ui.NewSignal[bool](true)}
			mobile := ui.NewSignal(true)
			route, draft := ui.NewSignal("home"), ui.NewSignal("draft")
			var toggles []bool
			props := SidebarLayoutProps{Label: "Workspace", Mobile: mobile, MobileSwipe: true, Items: sidebarTestItems(),
				OnToggle: func(_ bool, open bool) { toggles = append(toggles, open) }}
			for i := range 14 {
				props.Items = append(props.Items, SidebarItem{Key: fmt.Sprintf("page-%d", i), Label: fmt.Sprintf("Page %d", i)})
			}
			r, _, _ := sidebarTestView(t, state, &props, route, func() {
				ui.TextInput(draft).Label("Main editor")
			}, true)
			r.Resize(420, 360)
			r.SetDirection(direction)
			sidebarTestClick(t, r, "Main editor")
			edge, inward := float32(6), float32(1)
			if direction == ui.RightToLeft {
				edge, inward = 414, -1
			}
			const y = 180
			r.FingerDown(ui.Point{X: edge, Y: y})
			r.FingerMove(ui.Point{X: edge + 80*inward, Y: y})
			if _, exposed := r.AccessByRole(ui.RoleDialog, "Workspace"); exposed || state.MobileOpen.Peek() {
				t.Fatal("the swipe preview should stay out of accessibility and state")
			}
			r.FingerCancel()
			if !r.Focused("Main editor") || len(toggles) != 0 {
				t.Fatalf("canceling the gesture moved focus or reported a toggle: %v", toggles)
			}

			r.FingerDown(ui.Point{X: edge, Y: y})
			r.Advance(200 * time.Millisecond)
			r.FingerMove(ui.Point{X: edge + 180*inward, Y: y})
			r.FingerUp(ui.Point{X: edge + 180*inward, Y: y})
			panel := sidebarTestAccess(t, r, ui.RoleDialog, "Workspace").Bounds
			if !state.MobileOpen.Peek() || !state.Collapsed.Peek() || !slices.Equal(toggles, []bool{true}) || r.Focused("Main editor") {
				t.Fatalf("opening swipe did not take modal focus once: state=%+v changes=%v", state, toggles)
			}
			if panel.W != 288 || inward > 0 && panel.X != 0 || inward < 0 && panel.X+panel.W != 420 {
				t.Fatalf("drawer opened on the wrong edge or width: %v", panel)
			}
			home := sidebarTestAccess(t, r, ui.RoleLink, "Home")
			listX := panel.X + panel.W/2
			r.FingerDown(ui.Point{X: listX, Y: 260})
			r.FingerMove(ui.Point{X: listX, Y: 230})
			r.FingerMove(ui.Point{X: listX, Y: 70})
			r.FingerUp(ui.Point{X: listX, Y: 70})
			scrolled := sidebarTestAccess(t, r, ui.RoleLink, "Home")
			if !state.MobileOpen.Peek() || route.Get() != "home" || scrolled.Bounds.Y >= home.Bounds.Y && !scrolled.Offscreen {
				t.Fatal("vertical touch should scroll the native menu without closing the sidebar or choosing a link")
			}
			grip := panel.X + panel.W - 10
			if inward < 0 {
				grip = panel.X + 10
			}
			r.FingerDown(ui.Point{X: grip, Y: y})
			r.FingerMove(ui.Point{X: grip - 180*inward, Y: y})
			r.FingerCancel()
			if !state.MobileOpen.Peek() || !slices.Equal(toggles, []bool{true}) ||
				sidebarTestAccess(t, r, ui.RoleDialog, "Workspace").Bounds != panel {
				t.Fatal("canceling the close swipe should restore the open sidebar without another toggle")
			}
			r.FingerDown(ui.Point{X: grip, Y: y})
			r.Advance(200 * time.Millisecond)
			r.FingerMove(ui.Point{X: grip - 180*inward, Y: y})
			r.FingerUp(ui.Point{X: grip - 180*inward, Y: y})
			if state.MobileOpen.Peek() || !r.Focused("Toggle sidebar") || !slices.Equal(toggles, []bool{true, false}) {
				t.Fatalf("closing swipe did not restore the trigger: open=%v changes=%v", state.MobileOpen, toggles)
			}
			r.Key(0, ui.KeyEnter)
			r.Key(0, ui.KeyEscape)
			if state.MobileOpen.Peek() || !r.Focused("Toggle sidebar") || !slices.Equal(toggles, []bool{true, false, true, false}) {
				t.Fatalf("keyboard no longer opens and closes the same modal: open=%v changes=%v", state.MobileOpen, toggles)
			}
			opener := sidebarTestAccess(t, r, ui.RoleButton, "Toggle sidebar").Bounds
			x := opener.X + 2
			if inward < 0 {
				x = opener.X + opener.W - 2
			}
			r.ClickAt(ui.Point{X: x, Y: opener.Y + opener.H/2})
			if !state.MobileOpen.Peek() {
				t.Fatal("edge gesture area covered the sidebar's normal trigger")
			}
			mobile.Set(false)
			r.Frame()
			if _, exposed := r.AccessByRole(ui.RoleDialog, "Workspace"); exposed || state.MobileOpen.Peek() || !state.Collapsed.Peek() ||
				!slices.Equal(toggles, []bool{true, false, true, false, true, false}) {
				t.Fatalf("widening the layout retained an open modal or changed desktop state: state=%+v changes=%v", state, toggles)
			}
		})
	}
}

func TestSidebarLayoutSidesVariantsAndReversibleGeometry(t *testing.T) {
	for _, variant := range []SidebarVariant{SidebarStandard, SidebarFloating, SidebarInset} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			s := &SidebarState{}
			route := ui.NewSignal("home")
			side := ui.NewSignal(SidebarStart)
			p := SidebarLayoutProps{Items: sidebarTestItems(), Variant: variant, AvailableWidth: 1000, SideSource: side.Get}
			r, _, _ := sidebarTestView(t, s, &p, route, nil, false)
			main := func() ui.Rect { return sidebarTestAccess(t, r, ui.RoleRegion, "Content").Bounds }
			initial := main()
			if initial.X < 255 {
				t.Fatalf("main does not reserve expanded sidebar space: %+v", initial)
			}
			sidebarTestClick(t, r, "Toggle sidebar")
			r.Advance(80 * time.Millisecond)
			r.Frame()
			middle := main()
			if middle.X >= initial.X || middle.X <= 0 {
				t.Fatalf("no actual width transition: first=%v middle=%v", initial.X, middle.X)
			}
			s.Collapsed.Set(false)
			r.Frame()
			if got := main(); math.Abs(float64(got.X-middle.X)) > float64(initial.W)*0.08+1 {
				t.Fatalf("collapse reversal jumped geometry: before=%v after=%v", middle, got)
			}
			r.Advance(400 * time.Millisecond)
			if math.Abs(float64(main().X-initial.X)) > 1 || r.FrameRequested() {
				t.Fatal("reopened sidebar did not settle")
			}
			r.SetDirection(ui.RightToLeft)
			nav := sidebarTestAccess(t, r, ui.RoleNavigation, "Sidebar")
			if nav.Bounds.X <= main().X {
				t.Fatal("logical start did not switch to RTL right")
			}
			side.Set(SidebarLeft)
			r.Frame()
			nav = sidebarTestAccess(t, r, ui.RoleNavigation, "Sidebar")
			if nav.Bounds.X >= main().X {
				t.Fatal("physical left moved with RTL")
			}
		})
	}
}

func TestSidebarIconTooltipsUseExplicitIndependentHost(t *testing.T) {
	s := &SidebarState{Collapsed: ui.NewSignal[bool](true)}
	route := ui.NewSignal("home")
	p := SidebarLayoutProps{Items: sidebarTestItems(), Collapse: SidebarIcon, AvailableWidth: 1000}
	p.Items[0].Tooltip = "Workspace home overview"
	r, b, _ := sidebarTestView(t, s, &p, route, nil, true)
	home := sidebarTestAccess(t, r, ui.RoleLink, "Home")
	r.MoveTo(ui.Point{X: home.Bounds.X + home.Bounds.W/2, Y: home.Bounds.Y + home.Bounds.H/2})
	if len(b.surfaces) != 1 {
		t.Fatalf("independent tooltip surfaces=%d", len(b.surfaces))
	}
	if !b.surfaces[0].spec.IgnoreMouseEvents || b.surfaces[0].spec.Focusable {
		t.Fatal("tooltip intercepts native input")
	}
	if !b.surfaces[0].child().HasText("Workspace home overview") {
		t.Fatal("tooltip did not render its own child context")
	}
	if r.HasText("Workspace home overview") {
		t.Fatal("collapsed tooltip painted its label into the parent")
	}
	s.Collapsed.Set(false)
	r.Frame()
	if b.surfaces[0].closes != 1 {
		t.Fatal("expanding the sidebar left a detached tooltip")
	}
}

func TestSidebarShortcutScopeStableIdentityAndStatePersistence(t *testing.T) {
	s := &SidebarState{}
	route := ui.NewSignal("home")
	items := ui.NewSignalFunc(sidebarTestItems(), nil)
	p := SidebarLayoutProps{ItemsSource: items.Get, Collapse: SidebarIcon, AvailableWidth: 1000}
	r, _, _ := sidebarTestView(t, s, &p, route, func() { ui.Button("Editor action").AutoFocus() }, true)
	r.Key(ui.Cmd, ui.KeyB)
	if !s.Collapsed.Peek() {
		t.Fatal("active layout shortcut did not collapse")
	}
	r.Key(ui.Ctrl, ui.KeyB)
	if s.Collapsed.Peek() {
		t.Fatal("Ctrl+B did not expand")
	}
	sidebarTestClick(t, r, "Settings")
	before := sidebarTestAccess(t, r, ui.RoleLink, "Settings").Bounds.Y
	reordered := slices.Clone(items.Peek())
	reordered[0], reordered[2] = reordered[2], reordered[0]
	items.Set(reordered)
	r.Frame()
	if !r.Focused("Settings") || sidebarTestAccess(t, r, ui.RoleLink, "Settings").Bounds.Y >= before {
		t.Fatal("stable route key lost focus after reorder")
	}
	s.Groups["projects"].Set(false)
	r.Frame()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var restored SidebarState
	if err = json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Collapsed.Peek() != s.Collapsed.Peek() || restored.Groups["projects"].Peek() {
		t.Fatalf("caller state did not persist: %s", data)
	}
	if r.FrameRequested() {
		t.Fatal("stable sidebar scheduled idle redraws")
	}
}

func TestSidebarInvalidKeysDimensionsAndMissingTooltipHost(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    SidebarLayoutProps
		want string
	}{
		{"duplicate keys", SidebarLayoutProps{Items: []SidebarItem{{Key: "same", Label: "One"}, {Key: "same", Label: "Two"}}}, "unique nonempty keys"},
		{"nonfinite width", SidebarLayoutProps{Items: sidebarTestItems(), Width: float32(math.NaN())}, "dimensions must be finite"},
		{"missing tooltip host", SidebarLayoutProps{Items: sidebarTestItems(), Collapse: SidebarIcon, AvailableWidth: 1000}, "Host"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := NewSidebarState(true)
			route := ui.NewSignal("home")
			var err error
			ui.NewTester(func() { _, err = SidebarWith(nil, "bad", route, state, tc.p, nil) }, 1000, 500)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("configuration error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestSidebarShortcutsStayInTheFocusedLayout(t *testing.T) {
	a, b := &SidebarState{}, &SidebarState{}
	routeA, routeB := ui.NewSignal("home"), ui.NewSignal("home")
	p := SidebarLayoutProps{Items: sidebarTestItems(), Collapse: SidebarIcon, AvailableWidth: 1000, InWindowTooltips: true}
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			if _, err := SidebarWith(nil, "first", routeA, a, p, func() { ui.Button("First editor").AutoFocus() }); err != nil {
				t.Fatal(err)
			}
			if _, err := SidebarWith(nil, "second", routeB, b, p, func() { ui.Button("Second editor") }); err != nil {
				t.Fatal(err)
			}
		})
	}, 1200, 500)
	r.Key(ui.Cmd, ui.KeyB)
	if !a.Collapsed.Peek() || b.Collapsed.Peek() {
		t.Fatal("shortcut toggled an unrelated sidebar")
	}
	sidebarTestClick(t, r, "Second editor")
	r.Key(ui.Cmd, ui.KeyB)
	if !a.Collapsed.Peek() || !b.Collapsed.Peek() {
		t.Fatal("shortcut did not follow actual layout focus")
	}
}

func TestSidebarMobileShortcutTogglesFromBothFocusScopes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		swipe bool
	}{{"sheet", false}, {"drawer", true}} {
		t.Run(tc.name, func(t *testing.T) {
			state := &SidebarState{Collapsed: ui.NewSignal[bool](true)}
			mobile, route := true, ui.NewSignal("home")
			showOpener := ui.NewSignal(true)
			var toggles []bool
			p := SidebarLayoutProps{Items: sidebarTestItems(), Mobile: ui.NewSignal[bool](mobile), MobileSwipe: tc.swipe,
				OnToggle: func(collapsed, open bool) {
					if !collapsed {
						t.Fatal("the mobile shortcut changed desktop collapse")
					}
					toggles = append(toggles, open)
				}}
			r, _, _ := sidebarTestView(t, state, &p, route, func() {
				ui.Show(showOpener, func() { ui.Button("Editor action").AutoFocus() })
			}, true)
			if !r.Focused("Editor action") {
				t.Fatal("editor did not start focused")
			}
			r.Key(ui.Cmd, ui.KeyB)
			if !state.MobileOpen.Peek() || len(toggles) != 1 || !toggles[0] {
				t.Fatalf("shortcut did not open the mobile popup once: events=%v", toggles)
			}
			r.Key(ui.Ctrl, ui.KeyB)
			r.Frame()
			if state.MobileOpen.Peek() || len(toggles) != 2 || toggles[1] {
				t.Fatalf("shortcut did not close from within the mobile popup: events=%v", toggles)
			}
			if !r.Focused("Editor action") {
				t.Fatalf("keyboard toggle did not return to the focused opener, trigger=%t region=%t",
					r.Focused("Toggle sidebar"), r.Focused("Content"))
			}
			r.Key(ui.Cmd, ui.KeyB)
			showOpener.Set(false)
			r.Frame()
			r.Key(ui.Ctrl, ui.KeyB)
			r.Frame()
			if state.MobileOpen.Peek() || !r.Focused("Toggle sidebar") || len(toggles) != 4 {
				t.Fatalf("removed keyboard opener did not fall back to the trigger: events=%v", toggles)
			}
			p.NoShortcut = true
			state = NewSidebarState(true)
			r, _, _ = sidebarTestView(t, state, &p, route, nil, true)
			if err := r.Focus("Toggle sidebar"); err != nil {
				t.Fatal(err)
			}
			r.Key(ui.Cmd, ui.KeyB)
			if state.MobileOpen.Peek() {
				t.Fatal("NoShortcut let the parent shortcut through")
			}
			sidebarTestClick(t, r, "Toggle sidebar")
			r.Key(ui.Ctrl, ui.KeyB)
			if !state.MobileOpen.Peek() || len(toggles) != 5 || !toggles[4] {
				t.Fatalf("NoShortcut let the popup shortcut through: events=%v", toggles)
			}
			r.Key(0, ui.KeyEscape)
			if state.MobileOpen.Peek() || !r.Focused("Toggle sidebar") {
				t.Fatal("ordinary trigger and Escape lost their focus behavior")
			}
		})
	}
}

func TestSidebarInitiallyOffcanvasDoesNotMountHiddenAutofocus(t *testing.T) {
	s := &SidebarState{Collapsed: ui.NewSignal[bool](true)}
	route := ui.NewSignal("home")
	value := ui.NewSignal("")
	built := 0
	p := SidebarLayoutProps{Items: sidebarTestItems(), AvailableWidth: 1000, Header: func() {
		built++
		ui.TextInput(value).Label("Sidebar search").AutoFocus()
	}}
	r, _, _ := sidebarTestView(t, s, &p, route, func() { ui.Button("Main action").AutoFocus() }, true)
	if built != 0 || !r.Focused("Main action") {
		t.Fatal("initial offcanvas content captured focus")
	}
	sidebarTestClick(t, r, "Toggle sidebar")
	if built == 0 {
		t.Fatal("opening did not build the lazy sidebar header")
	}
}

func TestSidebarUsesIndependentSemanticColorsAndReducedMotionGeometry(t *testing.T) {
	s := &SidebarState{}
	route := ui.NewSignal("home")
	p := SidebarLayoutProps{Items: sidebarTestItems(), AvailableWidth: 1000, Collapse: SidebarIcon, InWindowTooltips: true}
	tokens := *theme.Preset("blue", true)
	tokens.Background = style.RGB(11, 17, 25)
	tokens.Sidebar = style.RGB(38, 22, 54)
	tokens.SidebarAccent = style.RGB(60, 91, 42)
	r := ui.NewTesterWith(func() {
		c := ui.Current()
		c.SetTheme(tokens.Theme())
		if _, err := SidebarWith(nil, "colors", route, s, p, nil); err != nil {
			t.Fatal(err)
		}
	}, 1000, 500, ui.TesterOptions{ReduceMotion: true})
	nav := sidebarTestAccess(t, r, ui.RoleNavigation, "Sidebar").Bounds
	main := sidebarTestAccess(t, r, ui.RoleRegion, "Content").Bounds
	home := sidebarTestAccess(t, r, ui.RoleLink, "Home").Bounds
	check := func(x, y float32, want style.Color) {
		t.Helper()
		if got := r.Image().RGBAAt(int(x), int(y)); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
			t.Fatalf("pixel at %v,%v=%v want%+v", x, y, got, want)
		}
	}
	check(nav.X+20, nav.Y+nav.H-20, tokens.Sidebar)
	check(main.X+20, main.Y+main.H-20, tokens.Background)
	check(home.X+home.W/2, home.Y+home.H/2, tokens.SidebarAccent)
	sidebarTestClick(t, r, "Toggle sidebar")
	if sidebarTestAccess(t, r, ui.RoleNavigation, "Sidebar").Bounds.W != 48 || r.FrameRequested() {
		t.Fatal("reduced-motion icon collapse was not immediate and idle")
	}
}

func TestSidebarRailToggleAndOffcanvasFocusRecovery(t *testing.T) {
	s := &SidebarState{}
	route := ui.NewSignal("home")
	p := SidebarLayoutProps{Items: sidebarTestItems(), AvailableWidth: 1000}
	r, _, _ := sidebarTestView(t, s, &p, route, nil, true)
	sidebarTestClick(t, r, "Home")
	if !r.Focused("Home") {
		t.Fatal("route did not have native keyboard focus")
	}
	s.Collapsed.Set(true)
	r.Frame()
	if !r.Focused("Toggle sidebar") {
		t.Fatal("controlled offcanvas collapse stranded route focus")
	}
	if _, ok := r.AccessByRole(ui.RoleLink, "Home"); ok {
		t.Fatal("offcanvas route is still accessible")
	}
	rail := sidebarTestAccess(t, r, ui.RoleButton, "Toggle sidebar rail")
	r.ClickAt(ui.Point{X: max(float32(1), rail.Bounds.X+rail.Bounds.W/2), Y: rail.Bounds.Y + rail.Bounds.H/2})
	if s.Collapsed.Peek() {
		t.Fatal("visible rail did not reopen offcanvas sidebar")
	}
}

func TestSidebarClipsCustomHeaderAndFooterToCollapsedPane(t *testing.T) {
	for _, footer := range []bool{false, true} {
		t.Run(fmt.Sprint(footer), func(t *testing.T) {
			s := &SidebarState{Collapsed: ui.NewSignal[bool](true)}
			route := ui.NewSignal("home")
			clicks := 0
			build := func() {
				button := ui.Button("Wide custom action").Style(style.Width(300), style.Height(32), style.Background(style.RGB(220, 10, 10))).Style(style.X(-120))
				button.OnClick(func() {
					clicks++
				})
			}
			p := SidebarLayoutProps{Items: sidebarTestItems(), Collapse: SidebarIcon, Side: SidebarRight, AvailableWidth: 1000}
			if footer {
				p.Footer = build
			} else {
				p.Header = build
			}
			r, _, _ := sidebarTestView(t, s, &p, route, nil, true)
			action := sidebarTestAccess(t, r, ui.RoleButton, "Wide custom action").Bounds
			x, y := float32(900), action.Y+action.H/2
			if got := r.Image().RGBAAt(int(x), int(y)); got.R == 220 && got.G == 10 {
				t.Fatal("wide custom content painted over main")
			}
			r.ClickAt(ui.Point{X: x, Y: y})
			if clicks != 0 {
				t.Fatal("clipped custom content intercepted main input")
			}
		})
	}
}

func TestSidebarRemovedTriggerFallsBackToCurrentMainFocus(t *testing.T) {
	s := &SidebarState{}
	route := ui.NewSignal("home")
	custom := ui.NewSignal(true)
	p := SidebarLayoutProps{Items: sidebarTestItems(), AvailableWidth: 1000, HideTrigger: true}
	r, _, _ := sidebarTestView(t, s, &p, route, func() {
		ui.Show(custom, func() { SidebarTrigger(s).Label("Custom toggle") })
	}, true)
	sidebarTestClick(t, r, "Custom toggle")
	sidebarTestClick(t, r, "Custom toggle")
	sidebarTestClick(t, r, "Home")
	custom.Set(false)
	r.Frame()
	s.Collapsed.Set(true)
	r.Frame()
	if !r.Focused("Content") {
		t.Fatal("removed trigger stranded focus in closed pane")
	}
	custom.Set(true)
	r.Frame()
	s.Collapsed.Set(false)
	r.Frame()
	sidebarTestClick(t, r, "Home")
	s.Collapsed.Set(true)
	r.Frame()
	if !r.Focused("Custom toggle") {
		t.Fatal("newly restored trigger did not replace main fallback")
	}
}

func TestSidebarMobileRemovedTriggerReturnsToMain(t *testing.T) {
	s := &SidebarState{}
	route := ui.NewSignal("home")
	custom := ui.NewSignal(true)
	p := SidebarLayoutProps{Items: sidebarTestItems(), AvailableWidth: 500, HideTrigger: true}
	r, _, _ := sidebarTestView(t, s, &p, route, func() {
		ui.Show(custom, func() { SidebarTrigger(s).Label("Custom mobile toggle") })
	}, true)
	sidebarTestClick(t, r, "Custom mobile toggle")
	custom.Set(false)
	r.Frame()
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if s.MobileOpen.Peek() || !r.Focused("Content") {
		t.Fatal("removed mobile opener left modal focus stranded")
	}
}

func TestSidebarExternalTriggersBeforeAndAfterTrackCurrentMode(t *testing.T) {
	s, route := &SidebarState{}, ui.NewSignal("home")
	mobile, after := ui.NewSignal(false), ui.NewSignal(true)
	toggles := 0
	p := SidebarLayoutProps{Items: sidebarTestItems(), Mobile: mobile, Collapse: SidebarIcon, InWindowTooltips: true, HideTrigger: true, OnToggle: func(bool, bool) { toggles++ }}
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			SidebarTrigger(s).Label("Before layout")
			if _, err := SidebarWith(nil, "external", route, s, p, nil); err != nil {
				t.Fatal(err)
			}
			ui.Show(after, func() { SidebarTrigger(s).Label("After layout") })
		})
	}, 1000, 500, ui.TesterOptions{ReduceMotion: true})
	assertControls := func(expanded bool) {
		t.Helper()
		panel := sidebarTestAccess(t, r, ui.RoleNavigation, "Sidebar")
		for _, label := range []string{"Before layout", "After layout"} {
			button := sidebarTestAccess(t, r, ui.RoleButton, label)
			if button.Expanded != expanded || len(button.Controls) != 1 || button.Controls[0] != panel.Name {
				t.Fatalf("%s relationship=%+v panel=%+v", label, button, panel)
			}
		}
	}
	assertControls(true)
	sidebarTestClick(t, r, "After layout")
	if !s.Collapsed.Peek() || toggles != 1 {
		t.Fatal("following external trigger did not toggle once")
	}
	assertControls(false)
	sidebarTestClick(t, r, "Before layout")
	if s.Collapsed.Peek() || toggles != 2 {
		t.Fatal("preceding external trigger did not toggle once")
	}
	mobile.Set(true)
	r.Frame()
	for _, label := range []string{"Before layout", "After layout"} {
		button := sidebarTestAccess(t, r, ui.RoleButton, label)
		if button.HasPopup != ui.PopupDialog || button.Expanded {
			t.Fatalf("%s did not update its mobile popup state: %+v", label, button)
		}
	}
	sidebarTestClick(t, r, "Before layout")
	if !s.MobileOpen.Peek() || s.Collapsed.Peek() || toggles != 3 {
		t.Fatal("preceding trigger did not use current mobile mode")
	}
	if _, ok := r.AccessByRole(ui.RoleDialog, "Sidebar"); !ok {
		t.Fatal("preceding trigger did not open its mobile dialog")
	}
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Before layout") {
		t.Fatal("mobile did not restore its preceding opener")
	}
	sidebarTestClick(t, r, "After layout")
	if !s.MobileOpen.Peek() || s.Collapsed.Peek() || toggles != 5 {
		t.Fatal("following trigger did not use current mobile mode")
	}
	if _, ok := r.AccessByRole(ui.RoleDialog, "Sidebar"); !ok {
		t.Fatal("following trigger did not open its mobile dialog")
	}
	r.Key(0, ui.KeyEscape)
	if !r.Focused("After layout") {
		t.Fatal("mobile did not restore its following opener")
	}
	after.Set(false)
	r.Frame()
	for range 4 {
		r.Frame()
	}
	if len(s.triggers) != 1 || r.FrameRequested() {
		t.Fatal("removed trigger stayed registered or scheduled idle work")
	}
}

func TestSidebarControlledDesktopOpenRoutesRequestsAndKeepsMobileIndependent(t *testing.T) {
	state := &SidebarState{Collapsed: ui.NewSignal[bool](true)}
	route := ui.NewSignal("home")
	desktopOpen, accept, mobile := ui.NewSignal(true), false, ui.NewSignal(false)
	var requests []bool
	var toggles [][2]bool
	p := SidebarLayoutProps{
		Label: "Workspace", Mobile: mobile, Items: sidebarTestItems(), DesktopOpen: desktopOpen,
		OnDesktopOpenChange: func(open bool) {
			if open == desktopOpen.Get() || state.Collapsed.Peek() == desktopOpen.Get() {
				t.Fatal("the binding changed before the application received the request")
			}
			requests = append(requests, open)
			if accept {
				desktopOpen.Set(open)
			}
		},
		OnToggle: func(collapsed, open bool) { toggles = append(toggles, [2]bool{collapsed, open}) },
	}
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			SidebarTrigger(state).Label("Before layout")
			if _, err := SidebarWith(nil, "control", route, state, p, func() {
				ui.Button("Editor action")
			}); err != nil {
				t.Fatal(err)
			}
			SidebarTrigger(state).Label("After layout")
		})
	}, 1000, 550, ui.TesterOptions{ReduceMotion: true})
	assertDesktop := func(want bool) {
		t.Helper()
		_, pane := r.AccessByRole(ui.RoleNavigation, "Workspace")
		button := sidebarTestAccess(t, r, ui.RoleButton, "Toggle sidebar")
		if desktopOpen.Get() != want || state.Collapsed.Peek() == want || pane != want || button.Expanded != want {
			t.Fatalf("desktop=%t collapsed=%t pane=%t expanded=%t, want open=%t", desktopOpen.Get(), state.Collapsed, pane, button.Expanded, want)
		}
	}
	assertDesktop(true)
	sidebarTestClick(t, r, "Before layout")
	assertDesktop(true)
	sidebarTestClick(t, r, "Toggle sidebar rail")
	assertDesktop(true)
	if len(requests) != 2 || requests[0] || requests[1] || len(toggles) != 0 {
		t.Fatalf("denied requests published a change: requests=%v toggles=%v", requests, toggles)
	}
	accept = true
	sidebarTestClick(t, r, "Editor action")
	r.Key(ui.Cmd, ui.KeyB)
	assertDesktop(false)
	if len(requests) != 3 || requests[2] || len(toggles) != 1 || toggles[0] != [2]bool{true, false} {
		t.Fatalf("accepted keyboard toggle: requests=%v toggles=%v", requests, toggles)
	}
	sidebarTestClick(t, r, "After layout")
	assertDesktop(true)
	if len(requests) != 4 || !requests[3] || len(toggles) != 2 || toggles[1] != [2]bool{false, false} {
		t.Fatalf("following trigger: requests=%v toggles=%v", requests, toggles)
	}
	desktopOpen.Set(false)
	r.Frame()
	assertDesktop(false)
	if len(requests) != 4 || len(toggles) != 2 {
		t.Fatal("programmatic update replayed a user event")
	}
	mobile.Set(true)
	r.Frame()
	sidebarTestClick(t, r, "Before layout")
	if !state.MobileOpen.Peek() || desktopOpen.Get() || len(requests) != 4 || len(toggles) != 3 || toggles[2] != [2]bool{true, true} {
		t.Fatalf("mobile toggle touched desktop control: requests=%v toggles=%v", requests, toggles)
	}
	r.Key(0, ui.KeyEscape)
	if state.MobileOpen.Peek() || !r.Focused("Before layout") || len(toggles) != 4 {
		t.Fatalf("mobile toggle lost its independent close and focus behavior: toggles=%v", toggles)
	}
}
