package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorFieldCompositionSearchEditingAndPageReturn(t *testing.T) {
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
		a := revealPreviewPart(t, r, "Forms & controls", role, label)
		r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.Frame()
	}
	navigate("FieldComposition", "controls")
	click(ui.RoleTextField, "Name *")
	r.Type("Native field draft")
	click(ui.RoleButton, "Submit profile")
	if s.fieldCompositions.profileSaved != "Native field draft" || s.fieldCompositions.popupError != "" || !r.HasText("Saved local profile: Native field draft") {
		t.Fatal("the actual composed Field editor/action did not save its application draft")
	}
	navigate("CardSpacing", "overview")
	preset := s.Config
	preset.Style = theme.StyleLyra
	if err := s.ApplyPreset(preset); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	navigate("FieldSet", "controls")
	if signalField(&s.fieldCompositions.recipe).Peek() != "responsive" || s.fieldCompositions.profileSaved != "Native field draft" || signalField(&s.Name).Peek() != "Sofia Davis" {
		t.Fatal("Field page return lost its source model or changed the original profile")
	}
	if revealPreviewPart(t, r, "Forms & controls", ui.RoleTextField, "Name *").Value != "Native field draft" {
		t.Fatal("the retained Field draft did not return to its native editor")
	}
	label, foundLabel := r.AccessByRole(ui.RoleText, "Name *")
	helper, foundHelper := r.AccessByRole(ui.RoleText, "Provide your full name for identification")
	if gap := helper.Bounds.Y - (label.Bounds.Y + label.Bounds.H); !foundLabel || !foundHelper || gap < 1.9 || gap > 2.1 {
		t.Fatalf("the Gallery profile did not adopt Lyra's 2 DIP caption gap: %.2f", gap)
	}
}
