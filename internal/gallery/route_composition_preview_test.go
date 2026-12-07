package gallery

import (
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorBreadcrumbSourceWorkflow(t *testing.T) {
	var p breadcrumbCompositionPreviewState
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	native := ui.NewSignal(true)
	p.nativeSource = native.Get
	r := ui.NewTesterWith(func() {
		theme.Apply()

		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			p.view(host, native.Peek())
			ui.Box().Style(s.Height(440), s.NoShrink(true))
		})
	}, 500, 440, ui.TesterOptions{ReduceMotion: true})
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Breadcrumb configuration", label)
	}
	for _, recipe := range breadcrumbCompositionRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value {
			t.Fatalf("source selection %q built %q", recipe.Label, p.recipe)
		}
	}
	choose("Breadcrumb demo (docs)")
	chooseRouteComposition(t, r, "Toggle menu", "Themes")
	if !r.HasText("Selected breadcrumb: Themes") || p.drafts["demo"].router.Location() != "/breadcrumb-examples" {
		t.Fatal("the source ellipsis menu did not report its local action")
	}
	choose("Collapsed Breadcrumb (docs)")
	current := routeCompositionAccess(t, r, ui.RoleLink, "Breadcrumb")
	if current.Current != ui.CurrentPage || !current.Disabled || current.Focusable {
		t.Fatalf("collapsed source route lost its current page: %+v", current)
	}
	assertRouteEllipsis(t, r, routeCompositionAccess(t, r, ui.RoleLink, "Home").Bounds,
		routeCompositionAccess(t, r, ui.RoleLink, "Components").Bounds)
	if _, ok := r.AccessByRole(ui.RoleMenuButton, "Toggle menu"); ok {
		t.Fatal("the standalone ellipsis became an interactive menu")
	}
	clickRouteComposition(t, r, ui.RoleLink, "Components")
	if p.drafts["collapsed"].router.Path() != "/docs/components" || len(r.OpenedURLs()) != 0 {
		t.Fatal("the collapsed example escaped its local route")
	}
	choose("Link Component (docs)")
	before := routeCompositionAccess(t, r, ui.RoleNavigation, "Source breadcrumb").Bounds
	clickRouteComposition(t, r, ui.RoleLink, "Home")
	if p.drafts["link"].router.Location() != "/breadcrumb-examples" || !r.HasText("Selected breadcrumb: Home") || len(r.OpenedURLs()) != 0 {
		t.Fatal("the source hash link did not activate locally")
	}
	after := routeCompositionAccess(t, r, ui.RoleNavigation, "Source breadcrumb").Bounds
	if after.Y >= before.Y-50 {
		t.Fatalf("the fragment did not reveal its local preview: before=%v after=%v", before, after)
	}
	r.Scroll(ui.Point{X: 490, Y: 50}, 0, -440)

	choose("Translated Breadcrumb")
	home := routeCompositionAccess(t, r, ui.RoleLink, "الرئيسية")
	current = routeCompositionAccess(t, r, ui.RoleLink, "مسار التنقل")
	if home.Bounds.X <= current.Bounds.X {
		t.Fatal("the native Arabic path was not mirrored")
	}
	chooseRouteComposition(t, r, "المكونات", "التوثيق")
	if !r.HasText("Selected breadcrumb: التوثيق") {
		t.Fatal("the translated system menu did not select")
	}
	chooseRouteComposition(t, r, "Breadcrumb language", "עברית")
	routeCompositionAccess(t, r, ui.RoleLink, "פירורי לחם")
	if !r.HasText("Selected breadcrumb: תיעוד") {
		t.Fatal("changing languages did not translate the retained selection")
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleButton, "רכיבים")
	if len(backend.surfaces) != 1 {
		t.Fatalf("styled RTL breadcrumb opened %d surfaces", len(backend.surfaces))
	}
	menu := backend.surfaces[0]
	if menu.spec.Placement != mygo.PlacementBottomEnd {
		t.Fatalf("RTL menu placement = %s", menu.spec.Placement)
	}
	menu.tester.Key(0, ui.KeyHome)
	menu.tester.Key(0, ui.KeyDown)
	menu.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if !menu.didClose || !r.HasText("Selected breadcrumb: ערכות נושא") {
		t.Fatal("the styled RTL menu did not close on selection")
	}
	if p.drafts["demo"].selected.Peek() != "themes" {
		t.Fatal("changing recipes lost the original menu selection")
	}
}

func TestCreatorPaginationSourceWorkflow(t *testing.T) {
	var p paginationCompositionPreviewState
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	native := ui.NewSignal(true)
	r := ui.NewTesterWith(func() {
		theme.Apply()

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() { ui.DynamicOn(native.Get, func(mode bool) { p.view(host, mode) }) })
	}, 520, 460, ui.TesterOptions{ReduceMotion: true})
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Pagination configuration", label)
	}
	for _, recipe := range paginationCompositionRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value {
			t.Fatalf("source selection %q built %q", recipe.Label, p.recipe)
		}
	}
	choose("Pagination demo (docs)")
	if page := routeCompositionAccess(t, r, ui.RoleLink, "Page 2"); page.Current != ui.CurrentPage {
		t.Fatalf("demo initial active page lost: %+v", page)
	}
	assertRouteEllipsis(t, r, routeCompositionAccess(t, r, ui.RoleLink, "Page 3").Bounds,
		routeCompositionAccess(t, r, ui.RoleLink, "Next").Bounds)
	clickRouteComposition(t, r, ui.RoleLink, "Next")
	r.Key(0, ui.KeyEnter)
	if p.drafts["demo"].page.Peek() != 4 || !r.Focused("Next") || len(r.OpenedURLs()) > 0 {
		t.Fatal("Next did not remain focused across repeated local navigation")
	}
	choose("Simple Pagination (docs)")
	clickRouteComposition(t, r, ui.RoleLink, "Page 5")
	if p.drafts["simple"].page.Peek() != 5 {
		t.Fatal("simple numbered links did not select their destination")
	}
	if _, ok := r.AccessByRole(ui.RoleLink, "Next"); ok {
		t.Fatal("the numbers-only recipe includes Next")
	}

	choose("Router Links (docs)")
	clickRouteComposition(t, r, ui.RoleLink, "Page 3")
	router := p.drafts["router"].router
	if router.Query("page") != "3" || !router.CanGoBack() {
		t.Fatal("the native router link did not publish page history")
	}
	router.Back()
	r.Frame()
	if routeCompositionAccess(t, r, ui.RoleLink, "Page 2").Current != ui.CurrentPage {
		t.Fatal("router history did not restore the active page")
	}

	choose("Translated Pagination")
	first := routeCompositionAccess(t, r, ui.RoleLink, "الصفحة ١")
	second := routeCompositionAccess(t, r, ui.RoleLink, "الصفحة ٢")
	if first.Bounds.X <= second.Bounds.X || second.Current != ui.CurrentPage {
		t.Fatalf("RTL Arabic digits or order: %v %v", first, second)
	}
	chooseRouteComposition(t, r, "Pagination language", "עברית")
	routeCompositionAccess(t, r, ui.RoleLink, "עמוד 2")

	choose("Create: Pagination with Select")
	selector := routeCompositionAccess(t, r, ui.RoleMenuButton, "Rows per page")
	if selector.Value != "25" {
		t.Fatalf("source initial page size %q", selector.Value)
	}
	if _, ok := r.AccessByRole(ui.RoleLink, "Page 2"); ok {
		t.Fatal("arrows-only pagination includes a page number control")
	}
	chooseRouteComposition(t, r, "Rows per page", "100")
	if d := p.drafts["create-select"]; d.page.Peek() != 1 || signalField(&d.rows).Peek() != "100" || !routeCompositionAccess(t, r, ui.RoleLink, "Previous").Disabled {
		t.Fatalf("row selection did not reset the page or disable Previous: %+v", d)
	}
	clickRouteComposition(t, r, ui.RoleLink, "Next")
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "Rows per page")
	if len(backend.surfaces) != 1 {
		t.Fatalf("row selector opened %d styled surfaces", len(backend.surfaces))
	}
	rows := backend.surfaces[0]
	rows.tester.Key(0, ui.KeyHome)
	rows.tester.Key(0, ui.KeyDown)
	rows.tester.Key(0, ui.KeyDown)
	rows.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if d := p.drafts["create-select"]; d.page.Peek() != 1 || signalField(&d.rows).Peek() != "50" || !rows.didClose {
		t.Fatalf("styled row selection did not reset after updating in the child: %+v", d)
	}
	if p.drafts["demo"].page.Peek() != 4 || p.drafts["simple"].page.Peek() != 5 {
		t.Fatal("switching source configurations reset independent page state")
	}
}

func assertRouteEllipsis(t *testing.T, r *ui.Tester, before, after ui.Rect) {
	t.Helper()
	image := r.Image()
	midX, midY := int((before.X+before.W+after.X)/2), int(before.Y+before.H/2)
	maxDots := 0
	for y := midY - 3; y <= midY+3; y++ {
		dots, insideDot := 0, false
		for x := midX - 9; x <= midX+9; x++ {
			ink := image.RGBAAt(x, y) != image.RGBAAt(x, midY-6)
			if ink && !insideDot {
				dots++
			}
			insideDot = ink
		}
		maxDots = max(maxDots, dots)
	}
	if maxDots != 3 {
		t.Fatalf("route ellipsis painted %d dots, want 3", maxDots)
	}
}
