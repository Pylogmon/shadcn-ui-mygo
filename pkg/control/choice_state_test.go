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

func TestCheckboxLocalDefaultsKeepNativeLabelActivation(t *testing.T) {
	for _, stateAPI := range []bool{false, true} {
		name := "boolean"
		if stateAPI {
			name = "three-state"
		}
		t.Run(name, func(t *testing.T) {
			initial, mixed := true, false
			var states []ui.CheckState
			var values []bool
			var caption ui.Rect
			r := tester(func(c *ui.Context) {
				props := CheckboxProps{DefaultChecked: initial, Indeterminate: mixed,
					OnCheckedChange: func(checked bool) { values = append(values, checked) },
					OnStateChange: func(state ui.CheckState) {
						states = append(states, state)
						mixed = false
					}}
				var checkbox ui.Element
				if stateAPI {
					checkbox = CheckboxState(c, nil, "", props)
				} else {
					checkbox = Checkbox(c, nil, "", props)
				}
				caption = FieldLabel(c, FieldLabelProps{Text: "Send receipt", Target: checkbox}, nil).LayoutBounds()
			})
			access := func() ui.AccessInfo { return choiceAccess(t, r, ui.RoleCheckBox, "Send receipt") }
			initial = false
			r.Frame()
			if !access().Checked || caption.W <= 0 {
				t.Fatal("the local default did not latch")
			}
			r.ClickAt(caption.X+caption.W/2, caption.Y+caption.H/2)
			if access().Checked || !access().Focused || !slices.Equal(states, []ui.CheckState{ui.CheckOff}) {
				t.Fatalf("label activation did not uncheck once: %+v, states=%v", access(), states)
			}
			mixed = true
			r.Frame()
			if access().Mixed == stateAPI {
				t.Fatal("Indeterminate should only affect the boolean entry point")
			}
			r.Key(0, ui.KeySpace)
			if !access().Checked || access().Mixed || !slices.Equal(states, []ui.CheckState{ui.CheckOff, ui.CheckOn}) ||
				!slices.Equal(values, []bool{false, true}) {
				t.Fatalf("Space did not select the next value once: %+v, states=%v, values=%v", access(), states, values)
			}
		})
	}
}

func TestCheckboxReadOnlyMixedStaysFocusableAndReflectsApplicationState(t *testing.T) {
	state, readOnly := ui.CheckMixed, true
	var changes []ui.CheckState
	var caption ui.Rect
	r := tester(func(c *ui.Context) {
		checkbox := CheckboxState(c, &state, "", CheckboxProps{ReadOnly: readOnly,
			OnStateChange: func(state ui.CheckState) { changes = append(changes, state) }})
		caption = FieldLabel(c, FieldLabelProps{Text: "Select all invoices", Target: checkbox}, nil).LayoutBounds()
		if readOnly && checkbox.Changed() {
			t.Fatal("read-only checkbox marked itself changed")
		}
	})
	r.Key(0, ui.KeyTab)
	access := func() ui.AccessInfo { return choiceAccess(t, r, ui.RoleCheckBox, "Select all invoices") }
	if info := access(); !info.ReadOnly || !info.Mixed || !info.Focusable || !info.Focused || info.Disabled {
		t.Fatalf("read-only mixed checkbox semantics: %+v", info)
	}
	r.ClickAt(caption.X+caption.W/2, caption.Y+caption.H/2)
	r.Key(0, ui.KeySpace)
	info := access()
	r.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	if !access().Mixed || !access().Focused || state != ui.CheckMixed || len(changes) != 0 {
		t.Fatalf("read-only activation changed the mixed checkbox: %+v, state=%v, changes=%v", access(), state, changes)
	}
	state = ui.CheckOn
	r.Frame()
	if !access().Checked || len(changes) != 0 {
		t.Fatal("the checkbox did not display its updated application value")
	}
	readOnly = false
	r.Frame()
	r.Key(0, ui.KeySpace)
	if access().Checked || access().ReadOnly || state != ui.CheckOff || !slices.Equal(changes, []ui.CheckState{ui.CheckOff}) {
		t.Fatalf("the focused checkbox did not become editable again: %+v, state=%v, changes=%v", access(), state, changes)
	}
}
