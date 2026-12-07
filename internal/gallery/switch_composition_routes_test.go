package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Source cards can contain the same labels as the original examples. Locate
// the real target inside its card, then scroll that target into the viewport.
func revealCompositionControl(t *testing.T, r *ui.Tester, region, card string, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	for attempt := range 20 {
		container, hasCard := r.AccessByRole(ui.RoleGroup, card)
		viewport, hasViewport := r.AccessByRole(ui.RoleRegion, region)
		if !hasCard || !hasViewport {
			t.Fatalf("missing source card %q or viewport %q", card, region)
		}
		c, v := container.Bounds, viewport.Bounds
		for _, a := range r.AccessAll() {
			b := a.Bounds
			if a.Role != role || a.Name != name || !previewPartVisible(b, v) || b.Y < c.Y || b.Y+b.H > c.Y+c.H || b.X < c.X-1 || b.X+b.W > c.X+c.W+1 {
				continue
			}
			return a
		}
		// Find the card first. When some of it is visible, scan its controls
		// in overlapping steps to distinguish repeated labels by position.
		delta := v.H * .7
		if c.Y >= v.Y+v.H {
			delta = c.Y - v.Y - 12
		} else if c.Y <= v.Y+.5 && (c.H == 0 || attempt == 0) {
			delta = -delta
		}
		r.Scroll(ui.Point{X: v.X + v.W - 12, Y: v.Y + v.H/2}, 0, delta)
	}
	t.Fatalf("could not reveal source target %q in card %q", name, card)
	return ui.AccessInfo{}
}

func TestCreatorSwitchCompositionSearchToggleAndPageReturn(t *testing.T) {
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
	navigate("Switch", "controls")
	if !r.HasText("Workspace access") || !r.HasText("Profile") {
		t.Fatal("source Switch compositions displaced existing Forms examples")
	}
	a := revealCompositionControl(t, r, "Forms & controls", "Switch compositions", ui.RoleSwitch, "Airplane Mode")
	r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.Frame()
	if !s.switchCompositions.values["demo:airplane"].Peek() || s.switchCompositions.changes != 1 || s.switchCompositions.action.Get() != "Local switch action: Airplane Mode" {
		t.Fatal("the real source Switch failed to change its independent value exactly once")
	}
	navigate("Badge", "content")
	preset := s.Config
	preset.Style = theme.StyleLuma
	if err := s.ApplyPreset(preset); err != nil {
		t.Fatal(err)
	}
	navigate("Switch", "controls")
	if signalField(&s.switchCompositions.recipe).Peek() != "demo" || !s.switchCompositions.values["demo:airplane"].Peek() || s.switchCompositions.changes != 1 || !signalField(&s.Notifications).Peek() || signalField(&s.quietNotifications).Peek() {
		t.Fatal("Switch page return lost source state or changed the original notification model")
	}
	restyled := revealCompositionControl(t, r, "Forms & controls", "Switch compositions", ui.RoleSwitch, "Airplane Mode")
	if !restyled.Checked {
		t.Fatal("the retained source Switch value did not reach its actual native target")
	}
	if restyled.Bounds.W-a.Bounds.W != 12 || restyled.Bounds.H-a.Bounds.H < 1 {
		t.Fatalf("Gallery did not use Luma's wider, taller track: Vega=%+v Luma=%+v", a.Bounds, restyled.Bounds)
	}
}
