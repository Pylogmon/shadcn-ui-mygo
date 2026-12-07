package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorSelectCompositionSearchChoiceAndPageReturn(t *testing.T) {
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
	trigger := func() ui.AccessInfo {
		t.Helper()
		a, ok := r.AccessByRole(ui.RoleComboBox, "Source fruit")
		v, _ := r.AccessByRole(ui.RoleRegion, "Forms & controls")
		if !ok || a.Bounds.Y < v.Bounds.Y || a.Bounds.Y+a.Bounds.H > v.Bounds.Y+v.Bounds.H {
			t.Fatal("source Select search did not reveal its real native trigger")
		}
		return a
	}
	oldFramework := s.Framework
	navigate("Select", "controls")
	a := trigger()
	if s.selectCompositions.drafts["demo"].choices["main"].Peek().Value.Valid {
		t.Fatal("the source Select lost its unselected default")
	}
	r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.Frame()
	apple, ok := r.AccessByRole(ui.RoleListItem, "Apple")
	if !ok || apple.Offscreen {
		t.Fatal("the source Select did not expose its actual Apple option")
	}
	r.ClickAt(ui.Point{X: apple.Bounds.X + apple.Bounds.W/2, Y: apple.Bounds.Y + apple.Bounds.H/2})
	r.Frame()
	state := s.selectCompositions.drafts["demo"].choices["main"]
	if !state.Peek().Value.Valid || state.Peek().Value.Value != "apple" || state.Peek().Open || s.selectCompositions.drafts["demo"].changes != 1 || s.selectCompositions.action.Peek() != "Local select choice: apple" {
		t.Fatal("the actual source option failed one selection and close")
	}
	if reads := r.Untracked(); len(reads) != 0 {
		t.Fatalf("source Select read signals outside bindings: %v", reads)
	}
	navigate("Badge", "content")
	preset := s.Config
	preset.Style = theme.StyleSera
	if err := s.ApplyPreset(preset); err != nil {
		t.Fatal(err)
	}
	navigate("Select", "controls")
	restyled := trigger()
	if restyled.Value != "Apple" || signalField(&s.selectCompositions.recipe).Peek() != "demo" || state.Peek().Value.Value != "apple" || s.selectCompositions.drafts["demo"].changes != 1 || signalField(&s.Framework).Peek() != oldFramework.Peek() {
		t.Fatal("Select page return lost the independent source value or changed the original Framework")
	}
	if restyled.Bounds.H != 40 || restyled.Bounds.H == a.Bounds.H {
		t.Fatalf("source Select did not adopt the Sera trigger height: %+v", restyled.Bounds)
	}
}
