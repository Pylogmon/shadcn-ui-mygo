package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func sidebarSourceTester(p *sidebarCompositionPreviewState, backend *sourcePopupBackend, native *ui.Signal[bool], width, height int, dark bool) *ui.Tester {
	host := desktop.NewHostWithBackend(backend)
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { ui.DynamicOn(native.Get, func(mode bool) { p.view(host, mode) }) })
			overlay.Toaster()
		})
	}, float32(width), float32(height), ui.TesterOptions{Dark: dark, ReduceMotion: true})
}

func TestCreatorSidebarSourceGroupsAndLoading(t *testing.T) {
	var p sidebarCompositionPreviewState
	native := ui.NewSignal(true)
	r := sidebarSourceTester(&p, &sourcePopupBackend{}, native, 950, 680, false)
	choose := func(label string) { chooseRouteComposition(t, r, "Sidebar configuration", label) }
	if len(sidebarCompositionRecipes) != 20 {
		t.Fatal("expected 14 docs files, inline usage, four Create configurations and the mobile swipe demo")
	}
	for _, recipe := range sidebarCompositionRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value || p.drafts[recipe.Value] == nil || p.popupError != "" {
			t.Fatalf("configuration %q failed to mount: %q, error %q", recipe.Label, p.recipe, p.popupError)
		}
	}
	choose("Sidebar Header (docs)")
	chooseRouteComposition(t, r, "Select Workspace", "Acme Corp.")
	if p.drafts["header"].last.Peek() != "Acme Corp." {
		t.Fatal("header workspaces were not selectable")
	}
	choose("Sidebar Footer (docs)")
	chooseRouteComposition(t, r, "Username", "Sign out")
	if p.drafts["footer"].last.Peek() != "Sign out" {
		t.Fatal("sticky footer menu did not report the selected item")
	}
	choose("Sidebar Group Action (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Add Project")
	if !r.HasText("You clicked the group action!") || signalField(&p.drafts["group-action"].selected).Peek() != "" {
		t.Fatal("group action failed its toast or selected a sibling route")
	}
	choose("Collapsible Sidebar Group (docs)")
	help := routeCompositionAccess(t, r, ui.RoleDisclosure, "Help")
	if !help.Expanded || !routeCompositionAccess(t, r, ui.RoleButton, "Support").Focusable {
		t.Fatal("source Help starts open with independently focusable buttons")
	}
	clickRouteComposition(t, r, ui.RoleDisclosure, "Help")
	if _, exists := r.AccessByRole(ui.RoleButton, "Support"); exists || p.drafts["group-collapsible"].state.Groups["help"].Peek() {
		t.Fatal("closed group kept focused/accessibility content")
	}
	clickRouteComposition(t, r, ui.RoleDisclosure, "Help")
	clickRouteComposition(t, r, ui.RoleButton, "Support")
	if signalField(&p.drafts["group-collapsible"].selected).Peek() != "support" {
		t.Fatal("selecting the reopened group did not reach its child")
	}
	choose("Sidebar Submenu (docs)")
	clickRouteComposition(t, r, ui.RoleLink, "Getting Started")
	if !routeCompositionAccess(t, r, ui.RoleLink, "Installation").Focusable || signalField(&p.drafts["menu-sub"].selected).Peek() != "doc-0" {
		t.Fatal("the parent link incorrectly hid its always-visible submenu")
	}
	choose("Collapsible Sidebar Menu (docs)")
	clickRouteComposition(t, r, ui.RoleDisclosure, "Build Your Application")
	clickRouteComposition(t, r, ui.RoleLink, "Data Fetching")
	if signalField(&p.drafts["menu-collapsible"].selected).Peek() != "doc-1-1" || !p.drafts["menu-collapsible"].state.Groups["doc-1"].Peek() {
		t.Fatal("a source submenu failed to open and select a child")
	}
	choose("Sidebar Menu Action (docs)")
	action := routeCompositionAccess(t, r, ui.RoleMenuButton, "More options for Design Engineering")
	if action.Bounds.W != 20 || action.Bounds.H != 20 {
		t.Fatalf("sidebar row action has unexpected geometry: %+v", action.Bounds)
	}
	chooseRouteComposition(t, r, "More options for Design Engineering", "Edit Project")
	if d := p.drafts["menu-action"]; signalField(&d.selected).Peek() != "" || d.last.Peek() != "Edit Project" {
		t.Fatal("row action also selected the project or failed to handle its own menu")
	}
	choose("Sidebar Menu Badge (docs)")
	for _, label := range []string{"24", "12", "3", "21", "8"} {
		if !r.HasText(label) {
			t.Fatalf("missing source project badge %s", label)
		}
	}
	delete(p.drafts, "rsc")
	choose("Sidebar Loading (docs)")
	busy := routeCompositionAccess(t, r, ui.RoleGroup, "Loading projects")
	if !busy.Busy {
		t.Fatal("skeleton didn't expose the loading state")
	}
	popupCompositionSnapshot(t, r, "sidebar-loading-light")
	r.Advance(2920 * time.Millisecond)
	routeCompositionAccess(t, r, ui.RoleGroup, "Loading projects")
	r.Advance(80 * time.Millisecond)
	if _, exists := r.AccessByRole(ui.RoleGroup, "Loading projects"); exists || !routeCompositionAccess(t, r, ui.RoleLink, "Feedback").Focusable {
		t.Fatal("the fake three-second fetch did not publish source routes at the deadline")
	}
	choose("Controlled Sidebar (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Close Sidebar")
	if _, visible := r.AccessByRole(ui.RoleNavigation, "Source sidebar"); visible || signalField(&p.drafts["controlled"].desktopOpen).Peek() || !signalField(&p.drafts["controlled"].state.Collapsed).Peek() {
		t.Fatal("the controlled trigger did not hide the desktop sidebar")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Open Sidebar")
	if !signalField(&p.drafts["controlled"].desktopOpen).Peek() || signalField(&p.drafts["controlled"].state.Collapsed).Peek() {
		t.Fatal("the same controlled trigger did not reopen it")
	}
}

func TestCreatorSidebarSourceResponsiveAndCreate(t *testing.T) {
	var p sidebarCompositionPreviewState
	backend := &sourcePopupBackend{}
	native := ui.NewSignal(true)
	r := sidebarSourceTester(&p, backend, native, 960, 670, true)
	choose := func(label string) { chooseRouteComposition(t, r, "Sidebar configuration", label) }
	chooseRouteComposition(t, r, "Acme Inc", "Acme Corp.")
	if d := p.drafts["demo"]; d.team.Peek() != "corp" || !r.HasText("Startup") {
		t.Fatal("choosing a workspace did not update the sidebar identity")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Toggle sidebar")
	if !signalField(&p.drafts["demo"].state.Collapsed).Peek() || r.HasText("Design Engineering") {
		t.Fatal("icon mode left the project section visible")
	}
	if route := routeCompositionAccess(t, r, ui.RoleDisclosure, "Playground"); !route.Focusable || route.Bounds.W != 32 {
		t.Fatalf("icon mode lost the focusable compact route: %v", route.Bounds)
	}
	choose("Translated Sidebar")
	main := routeCompositionAccess(t, r, ui.RoleRegion, "Sidebar main content")
	pane := routeCompositionAccess(t, r, ui.RoleNavigation, "Source sidebar")
	if pane.Bounds.X <= main.Bounds.X || !r.HasText("شركة أكمي") {
		t.Fatalf("Arabic floating sidebar must appear at physical right: %v / %v", pane.Bounds, main.Bounds)
	}
	chooseRouteComposition(t, r, "Sidebar language", "עברית")
	if !r.HasText("אקמי בע״מ") || !routeCompositionAccess(t, r, ui.RoleLink, "היסטוריה").Focusable {
		t.Fatal("Hebrew language switch missed the translated identity or open route")
	}
	popupCompositionSnapshot(t, r, "sidebar-hebrew-floating-dark")
	chooseRouteComposition(t, r, "Sidebar language", "English")
	main = routeCompositionAccess(t, r, ui.RoleRegion, "Sidebar main content")
	pane = routeCompositionAccess(t, r, ui.RoleNavigation, "Source sidebar")
	if pane.Bounds.X >= main.Bounds.X {
		t.Fatal("translated sidebar stayed on the right after returning to English")
	}
	choose("Create: Standard Sidebar")
	chooseRouteComposition(t, r, "Documentation version", "v2.0.0-beta1")
	clickRouteComposition(t, r, ui.RoleTextField, "Search")
	r.Type("router draft")
	r.Frame()
	if d := p.drafts["create-default"]; d.version.Peek() != "2.0.0-beta1" || signalField(&d.query).Peek() != "router draft" || !routeCompositionAccess(t, r, ui.RoleLink, "Data Fetching").Focusable {
		t.Fatal("version change and native search input did not retain their own state")
	}
	choose("Create: Inset Sidebar")
	clickRouteComposition(t, r, ui.RoleLink, "Orders")
	dashboard := p.drafts["create-inset"]
	if signalField(&dashboard.selected).Peek() != "dashboard-2" || dashboard.state.Groups["dashboard-2"].Peek() {
		t.Fatal("the route link incorrectly toggled its submenu")
	}
	clickRouteComposition(t, r, ui.RoleDisclosure, "Toggle Orders")
	if !dashboard.state.Groups["dashboard-2"].Peek() || signalField(&dashboard.selected).Peek() != "dashboard-2" || !routeCompositionAccess(t, r, ui.RoleLink, "All Orders").Focusable {
		t.Fatal("the sibling disclosure did not open its children independently")
	}
	popupCompositionSnapshot(t, r, "sidebar-create-inset-dark")
	choose("Create: Floating Sidebar")
	chooseRouteComposition(t, r, "Getting Started", "Project Structure")
	clickRouteComposition(t, r, ui.RoleTextField, "Email")
	r.Type("person@example.com")
	clickRouteComposition(t, r, ui.RoleButton, "Subscribe")
	if p.drafts["create-floating"].last.Peek() != "Subscribed: person@example.com" {
		t.Fatal("floating sidebar did not retain the newsletter and show its local result")
	}
	choose("Create: Standard Sidebar")
	if d := p.drafts["create-default"]; d.version.Peek() != "2.0.0-beta1" || routeCompositionAccess(t, r, ui.RoleTextField, "Search").Value != "router draft" {
		t.Fatal("switching Create variants changed the version or editor draft")
	}
	r.Resize(510, 670)
	clickRouteComposition(t, r, ui.RoleButton, "Toggle sidebar")
	if draft := p.drafts["create-default"]; !draft.state.IsMobile() || !signalField(&draft.state.MobileOpen).Peek() || signalField(&draft.state.Collapsed).Peek() {
		t.Fatal("narrow layout did not open the independent mobile sheet state")
	}
	popupCompositionSnapshot(t, r, "sidebar-create-mobile-sheet-dark")
	clickRouteComposition(t, r, ui.RoleLink, "Installation")
	if draft := p.drafts["create-default"]; signalField(&draft.state.MobileOpen).Peek() || !r.Focused("Toggle sidebar") || signalField(&draft.selected).Peek() != "doc-0-0" {
		t.Fatal("mobile route selection did not close the sheet or restore the opener")
	}
	r.Key(ui.Cmd, ui.KeyB)
	if !signalField(&p.drafts["create-default"].state.MobileOpen).Peek() {
		t.Fatal("the mobile layout shortcut did not open the sheet")
	}
	r.Key(ui.Ctrl, ui.KeyB)
	r.Frame()
	if draft := p.drafts["create-default"]; signalField(&draft.state.MobileOpen).Peek() || !r.Focused("Toggle sidebar") {
		t.Fatal("the mobile sheet shortcut did not close and return focus")
	}
	choose("Sidebar Header (docs)")
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleButton, "Toggle sidebar")
	clickRouteComposition(t, r, ui.RoleButton, "Select Workspace")
	if len(backend.surfaces) != 1 || backend.surfaces[0].spec.Placement != mygo.PlacementBottomStart {
		t.Fatal("styled header menu did not open as an independent bottom-anchored surface")
	}
	clickRouteComposition(t, backend.surfaces[0].tester, ui.RoleMenuItem, "Acme Corp.")
	r.Frame()
	if p.drafts["header"].last.Peek() != "Acme Corp." || !backend.surfaces[0].didClose {
		t.Fatal("styled menu did not commit its current parent result")
	}
}
