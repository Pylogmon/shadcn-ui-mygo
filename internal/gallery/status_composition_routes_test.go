package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorStatusCompositionSearchEditingAndPageReturn(t *testing.T) {
	s := New()
	s.Config.NativeMenus, s.Config.ReduceMotion = true, true
	r := ui.NewTester(s.View, 500, 900)
	r.SetDirection(ui.RightToLeft)
	navigate := func(query, page string) {
		t.Helper()
		r.Key(ui.Cmd, ui.KeyK)
		r.Frame()
		r.Key(ui.Cmd, ui.KeyA)
		r.Type(query)
		r.Key(0, ui.KeyEnter)
		r.Frame()
		if s.Page != page || signalField(&s.Command).Peek() {
			t.Fatalf("component search %q reached %q instead of %q", query, s.Page, page)
		}
	}
	click := func(role ui.AccessRole, label string) {
		t.Helper()
		a := revealPreviewPart(t, r, "Content & feedback", role, label)
		r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.Frame()
	}
	navigate("Empty", "content")
	if !r.HasText("Project files") || !r.HasText("Empty states") {
		t.Fatal("source compositions displaced the original Content examples")
	}
	click(ui.RoleMenuButton, "Empty configuration")
	if err := r.ChooseMenuItem("Search input group"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	click(ui.RoleTextField, "Search missing pages")
	r.Type("local page")
	r.Frame()
	if signalField(&s.statusCompositions.emptyPicker.recipe).Peek() != "search" || s.statusCompositions.queries["search"] == nil || s.statusCompositions.queries["search"].Peek() != "local page" {
		t.Fatal("the actual Empty search editor did not bind its application draft")
	}
	s.Config.Style = theme.StyleMira
	r.Frame()
	if input, ok := r.AccessByRole(ui.RoleTextField, "Search missing pages"); !ok || !input.Focused || input.Value != "local page" {
		t.Fatalf("restyling Empty lost its active editor: %+v", input)
	}
	navigate("AlertDialog", "overlays")
	navigate("EmptySearch", "content")
	if signalField(&s.statusCompositions.emptyPicker.recipe).Peek() != "search" || s.statusCompositions.queries["search"].Peek() != "local page" || signalField(&s.contentProject).Peek() != "" {
		t.Fatal("page return lost the source search or changed the original Empty form")
	}
	if revealPreviewPart(t, r, "Content & feedback", ui.RoleTextField, "Search missing pages").Value != "local page" {
		t.Fatal("the retained Empty search did not return to its native editor")
	}
}
