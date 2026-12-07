package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCreatorLabelCompositionSearchToggleAndPageReturn(t *testing.T) {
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
			t.Fatalf("search %q reached %q", query, s.Page)
		}
	}
	caption := func() ui.AccessInfo {
		t.Helper()
		return revealCompositionControl(t, r, "Forms & controls", "Label compositions", ui.RoleText, "Accept terms and conditions")
	}
	oldChecked := signalField(&s.Checked).Peek()
	navigate("Label", "controls")
	a := caption()
	r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.Frame()
	checked := s.labelCompositions.checks["demo:terms"]
	if checked == nil || !checked.Peek() || s.labelCompositions.changes["demo"] != 1 {
		t.Fatal("clicking the standalone source label failed to toggle its real checkbox once")
	}
	navigate("Item", "content")
	navigate("Label", "controls")
	caption()
	if signalField(&s.labelCompositions.recipe).Peek() != "demo" || s.labelCompositions.checks["demo:terms"].Peek() != checked.Peek() || !checked.Peek() || s.labelCompositions.changes["demo"] != 1 || signalField(&s.Checked).Peek() != oldChecked {
		t.Fatal("Label page return lost independent source state or changed the original Terms control")
	}
}
