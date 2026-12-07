package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorCardCompositionSearchEditingAndPageReturn(t *testing.T) {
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
		a := revealPreviewPart(t, r, "Cards", role, label)
		r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.Frame()
	}
	navigate("Card", "overview")
	if !r.HasText("Create an account") || !r.HasText("Card compositions") {
		t.Fatal("Cards did not retain the original examples beside source compositions")
	}
	click(ui.RoleMenuButton, "Card configuration")
	if err := r.ChooseMenuItem("Login"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	click(ui.RoleTextField, "Email *")
	r.Type("review@example.com")
	r.Frame()
	if signalField(&s.cardCompositions.login[0].email).Peek() != "review@example.com" || s.cardCompositions.popupError != "" {
		t.Fatal("the actual source Card email editor did not update its independent model")
	}
	before, _ := r.AccessByRole(ui.RoleTextField, "Email *")
	preset := s.Config
	preset.Style = theme.StyleLyra
	if err := s.ApplyPreset(preset); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	after, found := r.AccessByRole(ui.RoleTextField, "Email *")
	if !found || !after.Focused || after.Value != before.Value || after.Bounds.W <= before.Bounds.W {
		t.Fatalf("restyling the source card did not preserve the editor and adopt compact insets: before=%+v after=%+v", before, after)
	}
	navigate("Payments", "display")
	navigate("CardSpacing", "overview")
	if signalField(&s.cardCompositions.recipe).Peek() != "login" || signalField(&s.cardCompositions.login[0].email).Peek() != "review@example.com" || signalField(&s.Email).Peek() != "sofia@example.com" {
		t.Fatal("Cards page return lost the source draft or changed the original account model")
	}
	if revealPreviewPart(t, r, "Cards", ui.RoleTextField, "Email *").Value != "review@example.com" {
		t.Fatal("the retained source Card draft did not return to its real editor")
	}
}
