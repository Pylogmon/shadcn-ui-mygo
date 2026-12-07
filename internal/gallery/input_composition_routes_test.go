package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCreatorInputCompositionSearchEditAndPageReturn(t *testing.T) {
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
	oldName, oldBio := s.Name.Peek(), signalField(&s.Bio).Peek()
	navigate("Input", "controls")
	a := revealCompositionControl(t, r, "Forms & controls", "Input compositions", ui.RoleTextField, "API Key")
	if !a.Password || s.inputCompositions.drafts["demo"].texts["api"].Peek() != "" {
		t.Fatal("the source API Key lost its protected empty native editor")
	}
	r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	const draft = "sk-local-gallery-draft"
	r.Type(draft)
	r.Frame()
	if s.inputCompositions.drafts["demo"].texts["api"].Peek() != draft || s.inputCompositions.drafts["demo"].changes == 0 || signalField(&s.inputCompositions.action).Peek() != "Local input edit: API Key" {
		t.Fatal("the actual source API Key failed to update its independent draft")
	}
	navigate("Badge", "content")
	navigate("Input", "controls")
	a = revealCompositionControl(t, r, "Forms & controls", "Input compositions", ui.RoleTextField, "API Key")
	if signalField(&s.inputCompositions.recipe).Peek() != "demo" || s.inputCompositions.drafts["demo"].texts["api"].Peek() != draft || !a.Password || signalField(&s.Name).Peek() != oldName || signalField(&s.Bio).Peek() != oldBio {
		t.Fatal("Input page return lost the protected source draft or changed the original Profile")
	}
}
