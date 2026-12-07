package gallery

import (
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
)

func TestCreatorNavigationMenuSourceWorkflow(t *testing.T) {
	var preview navigationMenuCompositionPreviewState
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	native := ui.NewSignal(false)
	parent := ui.NewTesterWith(func() {

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() { preview.view(host, native.Peek(), native.Get) })
	}, 1100, 450, ui.TesterOptions{ReduceMotion: true})
	click := func(r *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
		t.Helper()
		info, ok := r.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %v %q", role, label)
		}
		b := info.Bounds
		r.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
		r.Frame()
		return info
	}
	choose := func(label, value string) {
		t.Helper()
		click(parent, ui.RoleMenuButton, label)
		if err := parent.ChooseMenuItem(value); err != nil {
			t.Fatal(err)
		}
		parent.Frame()
	}

	click(parent, ui.RoleButton, "Components")
	if len(backend.surfaces) != 1 {
		t.Fatalf("opening Components created %d surfaces", len(backend.surfaces))
	}
	surface := backend.surfaces[0]
	parent.Frame()
	if surface.spec.Width != 600 || parent.HasText("Alert Dialog") {
		t.Fatalf("wide Components panel did not remain a separate 600-DIP Flyout: %+v", surface.spec)
	}
	first, firstOK := surface.tester.AccessByRole(ui.RoleLink, "Alert Dialog")
	second, secondOK := surface.tester.AccessByRole(ui.RoleLink, "Hover Card")
	if !firstOK || !secondOK || first.Bounds.Y != second.Bounds.Y || first.Bounds.X >= second.Bounds.X || first.Description == "" {
		t.Fatalf("the native two-column source grid lost order, labels or descriptions: %v %v", first, second)
	}
	click(surface.tester, ui.RoleLink, "Progress")
	parent.Frame()
	if preview.drafts["demo"].router.Path() != "/docs/primitives/progress" || !surface.didClose || !parent.HasText("Preview route: /docs/primitives/progress") || len(surface.tester.OpenedURLs()) > 0 {
		t.Fatal("selecting the hosted source link did not route in the parent")
	}

	parent.Resize(500, 450)
	if parent.HasText("Components") {
		t.Fatal("the documentation recipe did not hide Components below the source breakpoint")
	}
	signalField(&preview.recipe).Set("rtl")
	parent.Frame()
	firstRTL, firstOK := parent.AccessByRole(ui.RoleButton, "البدء")
	lastRTL, lastOK := parent.AccessByRole(ui.RoleLink, "الوثائق")
	if !firstOK || !lastOK || firstRTL.Bounds.X <= lastRTL.Bounds.X {
		t.Fatalf("the translated trigger row is not laid out in RTL order: %v %v", firstRTL, lastRTL)
	}
	click(parent, ui.RoleButton, "البدء")
	surface = backend.surfaces[len(backend.surfaces)-1]
	if surface.spec.Placement != mygo.PlacementBottomEnd {
		t.Fatalf("Arabic source panel did not start at the logical right: %s", surface.spec.Placement)
	}
	click(surface.tester, ui.RoleLink, "التثبيت")
	parent.Frame()
	if preview.drafts["rtl"].router.Path() != "/docs/installation" {
		t.Fatal("Arabic link lost its original destination")
	}
	parent.Resize(1100, 450)
	click(parent, ui.RoleButton, "البدء")
	surface = backend.surfaces[len(backend.surfaces)-1]
	surface.tester.Key(0, ui.KeyLeft)
	surface.tester.Key(0, ui.KeyLeft)
	if !surface.tester.Focused("قائمة الانتظار") {
		t.Fatal("two Arabic sibling keys did not reach the icon panel before the parent rendered")
	}
	surface.tester.Key(0, ui.KeyEscape)
	parent.Frame()
	if !surface.didClose || !parent.Focused("مع أيقونة") || preview.drafts["rtl"].router.Path() != "/docs/installation" {
		t.Fatal("Arabic panel traversal did not restore the current trigger and retain its route")
	}

	signalField(&preview.recipe).Set("placement")
	parent.Frame()
	chooseFlyout := func(label, value string) {
		t.Helper()
		click(parent, ui.RoleComboBox, label)
		picker := backend.surfaces[len(backend.surfaces)-1]
		click(picker.tester, ui.RoleListItem, value)
		parent.Frame()
	}
	chooseFlyout("Navigation panel side", "Inline End")
	chooseFlyout("Navigation panel alignment", "End")
	click(parent, ui.RoleSlider, "Alignment offset")
	parent.Key(0, ui.KeyEnd)
	trigger := click(parent, ui.RoleButton, "Item One")
	surface = backend.surfaces[len(backend.surfaces)-1]
	parent.Frame()
	if surface.spec.Placement != mygo.PlacementRightEnd || surface.spec.Anchor.Y != trigger.Bounds.Y-24 {
		t.Fatalf("positioning controls did not reach the independent child: %+v", surface.spec)
	}
	surface.tester.Key(0, ui.KeyEscape)
	parent.Frame()

	chooseFlyout("Navigation Menu configuration", "Controlled navigation panel")
	click(parent, ui.RoleButton, "Open guides")
	surface = backend.surfaces[len(backend.surfaces)-1]
	if !surface.tester.HasText("Installation") {
		t.Fatal("the controlled recipe did not open the requested panel")
	}
	click(surface.tester, ui.RoleLink, "Installation")
	parent.Frame()
	if surface.didClose || preview.drafts["controlled"].router.Path() != "/docs/installation" || !host.IsOpen(sourceNavigationMenu+"-controlled") {
		t.Fatal("the retained link did not navigate while leaving the actual panel open")
	}
	click(parent, ui.RoleCheckBox, "Ignore menu dismissal")
	surface.tester.Key(0, ui.KeyEscape)
	parent.Frame()
	if !host.IsOpen(sourceNavigationMenu+"-controlled") || surface.didClose {
		t.Fatal("the recipe dismissed the panel despite its checked option")
	}
	count := len(backend.surfaces)
	click(parent, ui.RoleButton, "Open examples")
	if len(backend.surfaces) != count || !surface.tester.HasText("Tabs") || signalField(&preview.drafts["controlled"].selected).Peek() != "installation" {
		t.Fatal("the controlled switch replaced the panel or picked a route")
	}
	click(parent, ui.RoleButton, "Close navigation panel")
	if !surface.didClose || host.IsOpen(sourceNavigationMenu+"-controlled") {
		t.Fatal("the explicit close control did not update the application value")
	}

	chooseFlyout("Navigation Menu configuration", "Vertical navigation menu")
	guides, guidesOK := parent.AccessByRole(ui.RoleButton, "Guides")
	examples, examplesOK := parent.AccessByRole(ui.RoleButton, "Examples")
	if !guidesOK || !examplesOK || guides.Bounds.X != examples.Bounds.X || guides.Bounds.Y >= examples.Bounds.Y {
		t.Fatal("the vertical recipe did not stack its native buttons")
	}
	click(parent, ui.RoleButton, "Examples")
	surface = backend.surfaces[len(backend.surfaces)-1]
	if surface.spec.Placement != mygo.PlacementRightStart {
		t.Fatalf("vertical recipe placed its child at %s", surface.spec.Placement)
	}
	click(surface.tester, ui.RoleLink, "Tabs")
	parent.Frame()
	if !surface.didClose || preview.drafts["vertical"].router.Path() != "/docs/primitives/tabs" {
		t.Fatal("the vertical recipe link did not close and route")
	}

	native.Set(true)
	parent.Frame()
	choose("Navigation Menu configuration", "Create: Navigation Menu")
	click(parent, ui.RoleMenuButton, "Components")
	if err := parent.ChooseMenuItem("Tabs"); err != nil {
		t.Fatal(err)
	}
	parent.Frame()
	if preview.drafts["create"].router.Path() != "/docs/primitives/tabs" {
		t.Fatal("system menu selection did not reach the Create recipe's Router")
	}
	choose("Navigation Menu configuration", "Link Component (docs)")
	click(parent, ui.RoleLink, "Documentation")
	if preview.drafts["link"].router.Path() != "/docs" || len(parent.OpenedURLs()) > 0 {
		t.Fatal("the direct link recipe did not use the local Router")
	}
	choose("Navigation Menu configuration", "Navigation Menu usage (docs)")
	click(parent, ui.RoleMenuButton, "Item One")
	if err := parent.ChooseMenuItem("Link"); err != nil {
		t.Fatal(err)
	}
	parent.Frame()
	if signalField(&preview.drafts["usage"].selected).Peek() != "link" || preview.drafts["usage"].router.Path() != "/" {
		t.Fatal("the href-free Usage link did not select independently")
	}
	choose("Navigation Menu configuration", "Translated Navigation Menu")
	choose("Navigation Menu language", "עברית")
	click(parent, ui.RoleMenuButton, "התחלה")
	if err := parent.ChooseMenuItem("הקדמה"); err != nil {
		t.Fatal(err)
	}
	parent.Frame()
	if preview.drafts["rtl"].router.Path() != "/docs" || preview.drafts["demo"].router.Path() != "/docs/primitives/progress" {
		t.Fatal("translation changed route semantics or displaced the independent demo state")
	}
	choose("Navigation Menu configuration", "Navigation Menu demo (docs)")
	if !parent.HasText("Preview route: /docs/primitives/progress") {
		t.Fatal("returning to the demo lost its route")
	}
}
