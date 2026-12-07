package gallery

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func markerSourceTester(p *markerCompositionPreviewState, queue *overlay.ToasterState, backend *sourcePopupBackend, native *ui.Signal[bool], width, height int, dark bool) *ui.Tester {
	host := desktop.NewHostWithBackend(backend)
	p.nativeSource = native.Get
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { p.view(host, native.Peek(), queue) })
			overlay.ToasterWith(overlay.ToasterProps{State: queue})
		})
	}, float32(width), float32(height), ui.TesterOptions{Dark: dark, ReduceMotion: true})
}

func TestCreatorMarkerGuideAndCreateRecipesUseNativeControls(t *testing.T) {
	var p markerCompositionPreviewState
	var queue overlay.ToasterState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := markerSourceTester(&p, &queue, backend, native, 500, 1050, false)
	choose := func(label string) { chooseRouteComposition(t, r, "Marker configuration", label) }
	if len(markerGuideRecipes) != 11 || len(markerCreateRecipes) != 5 || len(markerRecipes) != 16 {
		t.Fatal("expected eight document examples, the three inline configurations and five Create examples")
	}
	for _, recipe := range markerRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value || p.drafts[recipe.Value] == nil || p.popupError != "" {
			t.Fatalf("could not mount %q: recipe=%q picker=%q", recipe.Label, p.recipe, p.popupError)
		}
	}
	choose("Marker Status (docs)")
	routeCompositionAccess(t, r, ui.RoleStatus, "Compacting conversation")
	routeCompositionAccess(t, r, ui.RoleStatus, "Running tests")
	choose("Marker Shimmer (docs)")
	routeCompositionAccess(t, r, ui.RoleStatus, "Thinking...")
	routeCompositionAccess(t, r, ui.RoleStatus, "Reading 4 files")
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("reduced-motion markers kept requesting frames")
	}
	choose("Marker Links and Buttons (docs)")
	clickRouteComposition(t, r, ui.RoleLink, "View the pull request")
	if len(r.OpenedURLs()) != 0 {
		t.Fatal("the guide's fragment opened outside the Gallery")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Revert this change")
	if toasts := queue.Toasts(); len(toasts) != 1 || toasts[0].Title != "You clicked the revert button" {
		t.Fatalf("the guide marker did not enqueue its original toast: %+v", toasts)
	}
	queue.Dismiss("")
	choose("Marker Accessibility (docs)")
	routeCompositionAccess(t, r, ui.RoleGroup, "Synced")
	routeCompositionAccess(t, r, ui.RoleStatus, "Compacting conversation")
	if _, ok := r.AccessByRole(ui.RoleSeparator, "Today"); ok || !r.HasText("Today") {
		t.Fatal("the labeled divider lost its ordinary text semantics")
	}
	clickRouteComposition(t, r, ui.RoleLink, "Explored 4 files")
	routeCompositionAccess(t, r, ui.RoleListItem, "components/message.tsx")
	if !r.HasText("File Activity") || len(r.OpenedURLs()) != 0 {
		t.Fatal("the /files example did not navigate inside the Gallery")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Back")
	routeCompositionAccess(t, r, ui.RoleLink, "Explored 4 files")
	choose("Markers (Create)")
	routeCompositionAccess(t, r, ui.RoleStatus, "Marker with a spinner")
	routeCompositionAccess(t, r, ui.RoleStatus, "Marker with shimmer effect")
	if !r.HasText("Rhea joined the chat") || !r.HasText("Marker with icon at the top") {
		t.Fatal("Create Markers lost its distinct static rows")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Marker as a button")
	if toasts := queue.Toasts(); len(toasts) != 1 || toasts[0].Title != "You clicked the button" {
		t.Fatalf("the Create marker did not use its own toast text: %+v", toasts)
	}
	popupCompositionSnapshot(t, r, "marker-create-markers")
	r.SetLocale(LocaleChinese)
	chooseRouteComposition(t, r, "标记配置", "分隔标记（Create）")
	if signalField(&p.recipe).Peek() != "create-separator" {
		t.Fatal("the localized option did not select the Create separator")
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "标记配置")
	if len(backend.surfaces) != 1 || backend.surfaces[0].spec.SystemPopover {
		t.Fatal("the styled picker did not open")
	}
	picker := backend.surfaces[0]
	picker.tester.Key(0, ui.KeyEnd)
	picker.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if signalField(&p.recipe).Peek() != "create-drawer" || !picker.didClose {
		t.Fatal("the last Marker recipe was unreachable in the styled menu")
	}
}

func TestCreatorMarkerAccordionSeparatorAndRightDrawer(t *testing.T) {
	var p markerCompositionPreviewState
	var queue overlay.ToasterState
	native := ui.NewSignal(true)
	r := markerSourceTester(&p, &queue, &sourcePopupBackend{}, native, 330, 760, true)
	choose := func(label string) { chooseRouteComposition(t, r, "Marker configuration", label) }
	choose("Marker Separator (Create)")
	routeCompositionAccess(t, r, ui.RoleStatus, "Compacting conversation")
	routeCompositionAccess(t, r, ui.RoleStatus, "Reading 4 files")
	clickRouteComposition(t, r, ui.RoleLink, "link to learn more")
	if len(r.OpenedURLs()) != 0 || !r.Focused("link to learn more") {
		t.Fatal("the divided rich-text link lost native focus or fragment routing")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Button")
	popupCompositionSnapshot(t, r, "marker-create-separator")
	choose("Marker in Accordion (Create)")
	item := routeCompositionAccess(t, r, ui.RoleDisclosure, "Worked for 42s")
	if item.Expanded {
		t.Fatal("the source accordion should start closed")
	}
	clickRouteComposition(t, r, ui.RoleDisclosure, "Worked for 42s")
	item = routeCompositionAccess(t, r, ui.RoleDisclosure, "Worked for 42s")
	if !item.Expanded || len(item.Controls) != 1 || !r.HasText("The user asked for a list of all the files in the current directory. The assistant responded with a list of all the files in the current directory.") {
		t.Fatal("the Marker trigger did not drive a native associated accordion panel")
	}
	popupCompositionSnapshot(t, r, "marker-create-accordion")
	r.Key(0, ui.KeySpace)
	if routeCompositionAccess(t, r, ui.RoleDisclosure, "Worked for 42s").Expanded {
		t.Fatal("Space did not close the same native disclosure")
	}
	clickRouteComposition(t, r, ui.RoleDisclosure, "Worked for 42s")
	choose("Marker in Drawer (Create)")
	clickRouteComposition(t, r, ui.RoleButton, "Explored 4 files")
	panel := routeCompositionAccess(t, r, ui.RoleDialog, "File Activity")
	if panel.Bounds.X <= 0 || panel.Bounds.X+panel.Bounds.W != 330 {
		t.Fatalf("the file activity drawer is not attached to the right edge: %v", panel.Bounds)
	}
	for _, name := range []string{"app/chat/page.tsx", "components/message.tsx", "lib/ai.ts"} {
		routeCompositionAccess(t, r, ui.RoleListItem, name)
	}
	popupCompositionSnapshot(t, r, "marker-create-drawer")
	clickRouteComposition(t, r, ui.RoleButton, "Close")
	if !r.Focused("Explored 4 files") {
		t.Fatal("the explicit close did not restore focus to the separated trigger")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Explored 4 files")
	x, y := panel.Bounds.X+9, panel.Bounds.Y+panel.Bounds.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(10 * time.Millisecond)
	r.MoveTo(ui.Point{X: x + 125, Y: y})
	r.Release(ui.Point{X: x + 210, Y: y})
	r.Advance(time.Second)
	if _, ok := r.AccessByRole(ui.RoleDialog, "File Activity"); ok || !r.Focused("Explored 4 files") {
		t.Fatal("swiping right did not dismiss the file activity drawer and restore focus")
	}
	choose("Marker in Accordion (Create)")
	if !routeCompositionAccess(t, r, ui.RoleDisclosure, "Worked for 42s").Expanded {
		t.Fatal("switching examples did not retain the accordion's independent state")
	}
}
