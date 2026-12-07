package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func revealFormPart(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	return revealPreviewPart(t, r, "Forms & controls", role, label)
}

func clickFormPart(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) {
	t.Helper()
	part := revealFormPart(t, r, role, label)
	r.ClickAt(ui.Point{X: part.Bounds.X + part.Bounds.W/2, Y: part.Bounds.Y + part.Bounds.H/2})
	r.Frame()
}

func TestCreatorComposedFormsRemainReachableAndKeepDrafts(t *testing.T) {
	s := New()
	s.Page, s.Config.ReduceMotion = "controls", true
	r := ui.NewTester(s.View, 500, 900)
	r.SetDirection(ui.RightToLeft)
	clickFormPart(t, r, ui.RoleTextField, "Booking amount")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("211.5")
	r.Key(0, ui.KeyEnter)
	if signalField(&s.typedInputs.amount).Peek() != 211.5 || !r.Focused("Booking amount") {
		t.Fatal("the actual narrow Forms amount editor did not publish its value")
	}
	clickFormPart(t, r, ui.RoleTextField, "Favorite site")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("native.example")
	clickFormPart(t, r, ui.RoleButton, "Favorite site toggle")
	if signalField(&s.inputGroups.site).Peek() != "native.example" || !s.inputGroups.favorite.Get() {
		t.Fatal("the actual Forms InputGroup editor and action did not share their model")
	}
	s.selectPreview("navigation")
	r.Frame()
	// Use the real global component search to return to the new Forms examples.
	r.Key(ui.Cmd, ui.KeyK)
	r.Frame()
	r.Type("DatePickerInput")
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if s.Page != "controls" || signalField(&s.Command).Peek() || !r.HasText("Plan a booking") {
		t.Fatal("component search did not return to the actual date-input workflow")
	}
	if signalField(&s.typedInputs.amount).Peek() != 211.5 || signalField(&s.inputGroups.site).Peek() != "native.example" || !s.inputGroups.favorite.Get() || signalField(&s.Name).Peek() != "Sofia Davis" {
		t.Fatal("page changes lost composed form drafts or changed the existing profile")
	}
	if revealFormPart(t, r, ui.RoleTextField, "Booking amount").Value != "211.5" {
		t.Fatal("the restored booking model is not bound to the real editor")
	}
}
