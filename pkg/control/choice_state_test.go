package control

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSwitchDefaultCheckedAndReadOnlyKeepNativeFieldLabel(t *testing.T) {
	initial, readOnly := true, false
	var events []bool
	var changed int
	var caption ui.Rect
	r := tester(func(c *ui.Context) {
		switcher := Switch(c, nil, SwitchProps{
			DefaultChecked: initial, ReadOnly: readOnly,
			OnCheckedChange: func(checked bool) { events = append(events, checked) },
		})
		caption = FieldLabel(c, FieldLabelProps{Text: "Email updates", Target: switcher}, nil).LayoutBounds()
		if switcher.Changed() {
			changed++
		}
	})
	access := func() ui.AccessInfo { return choiceAccess(t, r, ui.RoleSwitch, "Email updates") }
	if !access().Checked {
		t.Fatal("the switch did not start checked")
	}
	initial = false
	r.Frame()
	if !access().Checked || caption.W <= 0 {
		t.Fatal("a re-render changed the default or failed to lay out the label")
	}
	clickCaption := func() { r.ClickAt(caption.X+caption.W/2, caption.Y+caption.H/2) }
	clickCaption()
	if access().Checked || !access().Focused || !slices.Equal(events, []bool{false}) || changed != 1 {
		t.Fatalf("the linked label did not toggle and focus the switch once: %+v, events=%v changes=%d", access(), events, changed)
	}
	readOnly = true
	r.Frame()
	if info := access(); !info.ReadOnly || !info.Focusable || !info.Focused || info.Disabled {
		t.Fatalf("read-only switch semantics: %+v", info)
	}
	clickCaption()
	r.Key(0, ui.KeySpace)
	info := access()
	r.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	if access().Checked || len(events) != 1 || changed != 1 || !access().Focused {
		t.Fatalf("read-only interaction changed the switch: %+v, events=%v changes=%d", access(), events, changed)
	}
	readOnly = false
	r.Frame()
	r.Key(0, ui.KeySpace)
	if !access().Checked || access().ReadOnly || !slices.Equal(events, []bool{false, true}) || changed != 2 {
		t.Fatalf("the focused switch did not become editable again: %+v, events=%v changes=%d", access(), events, changed)
	}
}

func TestBoundReadOnlySwitchFollowsApplicationValue(t *testing.T) {
	checked := false
	r := tester(func(c *ui.Context) {
		switcher := Switch(c, &checked, SwitchProps{Label: "Account visibility", DefaultChecked: true, ReadOnly: true,
			OnCheckedChange: func(bool) { t.Fatal("read-only switch reported a user change") }})
		if switcher.Changed() {
			t.Fatal("read-only switch marked itself changed")
		}
	})
	r.Key(0, ui.KeyTab)
	if info := choiceAccess(t, r, ui.RoleSwitch, "Account visibility"); info.Checked || !info.Focused || !info.ReadOnly {
		t.Fatalf("bound false value did not take precedence: %+v", info)
	}
	checked = true
	r.Frame()
	r.Key(0, ui.KeySpace)
	if info := choiceAccess(t, r, ui.RoleSwitch, "Account visibility"); !info.Checked || !checked || !info.Focused {
		t.Fatalf("read-only switch did not keep its new application value: %+v", info)
	}
}
