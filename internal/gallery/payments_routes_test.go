package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func revealPreviewPart(t *testing.T, r *ui.Tester, region string, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	for range 12 {
		var part ui.AccessInfo
		var found bool
		if role == ui.RoleNone {
			part, found = r.AccessNamed(label)
		} else {
			part, found = r.AccessByRole(role, label)
		}
		panel, hasPanel := r.AccessByRole(ui.RoleRegion, region)
		if !found || !hasPanel {
			t.Fatalf("missing %q in %q", label, region)
		}
		if previewPartVisible(part.Bounds, panel.Bounds) {
			return part
		}
		scrollPreviewToward(r, part.Bounds, panel.Bounds)
	}
	t.Fatalf("preview scroll could not reveal %q", label)
	return ui.AccessInfo{}
}

// MyGo returns visible bounds. A control touching a vertical edge may be
// partly clipped, and one above the viewport has zero height at its top.
func previewPartVisible(target, viewport ui.Rect) bool {
	return target.W > 0 && target.H > 0 && target.Y > viewport.Y+.5 && target.Y+target.H < viewport.Y+viewport.H-.5
}

func scrollPreviewToward(r *ui.Tester, target, viewport ui.Rect) {
	delta := target.Y + target.H/2 - viewport.Y - viewport.H/2
	r.Scroll(ui.Point{X: viewport.X + viewport.W/2, Y: viewport.Y + viewport.H/2}, 0, delta)
}

func TestCreatorPaymentsSearchEditingAndPageReturn(t *testing.T) {
	s := New()
	s.Config.ReduceMotion = true
	r := ui.NewTester(s.View, 500, 900)
	r.SetDirection(ui.RightToLeft)
	r.Key(ui.Cmd, ui.KeyK)
	r.Frame()
	r.Type("Payments")
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if s.Page != "display" || signalField(&s.Command).Peek() || !r.HasText("Recent invoices") || !r.HasText("Table composition") {
		t.Fatal("Payments search did not reach the composed Data page with its existing examples")
	}
	a := revealPreviewPart(t, r, "Data & display", ui.RoleTextField, "Filter payment emails")
	r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.Type("abe45")
	r.Frame()
	if signalField(&s.payments.table.Query).Peek() != "abe45" || !r.Focused("Filter payment emails") || !r.HasText("abe45@example.com") || s.payments.popupError != "" {
		t.Fatal("the narrow Data page did not bind the real email filter to Payments")
	}
	s.selectPreview("navigation")
	r.Frame()
	r.Key(ui.Cmd, ui.KeyK)
	r.Frame()
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("Payment")
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if s.Page != "display" || signalField(&s.Command).Peek() || signalField(&s.payments.table.Query).Peek() != "abe45" || signalField(&s.Table.Query).Peek() != "" {
		t.Fatal("Payments page return lost its filter or changed the independent invoice model")
	}
	if revealPreviewPart(t, r, "Data & display", ui.RoleTextField, "Filter payment emails").Value != "abe45" {
		t.Fatal("the retained payment query was not restored into its actual editor")
	}
}
