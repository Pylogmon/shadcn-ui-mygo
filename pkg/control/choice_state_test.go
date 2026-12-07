package control

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func clickChoiceLabel(r *ui.Tester, label ui.Element) {
	bounds := label.Bounds()
	r.ClickAt(ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2})
}

func TestSwitchDefaultCheckedAndReadOnlyKeepNativeFieldLabel(t *testing.T) {
	initial, readOnly := true, ui.NewSignal(false)
	var events []bool
	var changed int
	var label ui.Element
	r := tester(func() {
		switcher := Switch(nil, SwitchProps{
			DefaultChecked: initial, ReadOnlySource: readOnly.Get,
			OnCheckedChange: func(checked bool) { events = append(events, checked) },
		})
		label = FieldLabel(FieldLabelProps{Text: "Email updates", Target: switcher}, nil)
		switcher.OnChange(func() {
			changed++
		})
	})
	access := func() ui.AccessInfo { return choiceAccess(t, r, ui.RoleSwitch, "Email updates") }
	if !access().Checked {
		t.Fatal("the switch did not start checked")
	}
	initial = false
	r.Frame()
	if !access().Checked || label.LayoutBounds().W <= 0 {
		t.Fatal("a re-render changed the default or failed to lay out the label")
	}
	clickCaption := func() { clickChoiceLabel(r, label) }
	clickCaption()
	if access().Checked || !access().Focused || !slices.Equal(events, []bool{false}) || changed != 1 {
		t.Fatalf("the linked label did not toggle and focus the switch once: %+v, events=%v changes=%d", access(), events, changed)
	}
	readOnly.Set(true)
	r.Frame()
	if info := access(); !info.ReadOnly || !info.Focusable || !info.Focused || info.Disabled {
		t.Fatalf("read-only switch semantics: %+v", info)
	}
	clickCaption()
	r.Key(0, ui.KeySpace)
	info := access()
	r.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	if access().Checked || len(events) != 1 || changed != 1 || !access().Focused {
		t.Fatalf("read-only interaction changed the switch: %+v, events=%v changes=%d", access(), events, changed)
	}
	readOnly.Set(false)
	r.Frame()
	r.Key(0, ui.KeySpace)
	if !access().Checked || access().ReadOnly || !slices.Equal(events, []bool{false, true}) || changed != 2 {
		t.Fatalf("the focused switch did not become editable again: %+v, events=%v changes=%d", access(), events, changed)
	}
}

func TestBoundReadOnlySwitchFollowsApplicationValue(t *testing.T) {
	checked := ui.NewSignal(false)
	r := tester(func() {
		switcher := Switch(checked, SwitchProps{Label: "Account visibility", DefaultChecked: true, ReadOnly: true,
			OnCheckedChange: func(bool) { t.Fatal("read-only switch reported a user change") }})
		switcher.OnChange(func() {
			t.Fatal("read-only switch marked itself changed")
		})
	})
	r.Key(0, ui.KeyTab)
	if info := choiceAccess(t, r, ui.RoleSwitch, "Account visibility"); info.Checked || !info.Focused || !info.ReadOnly {
		t.Fatalf("bound false value did not take precedence: %+v", info)
	}
	checked.Set(true)
	r.Frame()
	r.Key(0, ui.KeySpace)
	if info := choiceAccess(t, r, ui.RoleSwitch, "Account visibility"); !info.Checked || !checked.Get() || !info.Focused {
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
			initial, mixed := true, ui.NewSignal(false)
			var states []ui.CheckState
			var values []bool
			var label ui.Element
			r := tester(func() {
				props := CheckboxProps{DefaultChecked: initial, IndeterminateSource: mixed.Get,
					OnCheckedChange: func(checked bool) { values = append(values, checked) },
					OnStateChange: func(state ui.CheckState) {
						states = append(states, state)
						mixed.Set(false)
					}}
				var checkbox ui.Element
				if stateAPI {
					checkbox = CheckboxState(nil, "", props)
				} else {
					checkbox = Checkbox(nil, "", props)
				}
				label = FieldLabel(FieldLabelProps{Text: "Send receipt", Target: checkbox}, nil)
			})
			access := func() ui.AccessInfo { return choiceAccess(t, r, ui.RoleCheckBox, "Send receipt") }
			initial = false
			r.Frame()
			if !access().Checked || label.LayoutBounds().W <= 0 {
				t.Fatal("the local default did not latch")
			}
			clickChoiceLabel(r, label)
			if access().Checked || !access().Focused || !slices.Equal(states, []ui.CheckState{ui.CheckOff}) {
				t.Fatalf("label activation did not uncheck once: %+v, states=%v", access(), states)
			}
			mixed.Set(true)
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
	state, readOnly := ui.NewSignal(ui.CheckMixed), ui.NewSignal(true)
	var changes []ui.CheckState
	var label ui.Element
	r := tester(func() {
		checkbox := CheckboxState(state, "", CheckboxProps{ReadOnlySource: readOnly.Get,
			OnStateChange: func(state ui.CheckState) { changes = append(changes, state) }})
		label = FieldLabel(FieldLabelProps{Text: "Select all invoices", Target: checkbox}, nil)
		checkbox.OnChange(func() {
			if readOnly.Peek() {
				t.Fatal("read-only checkbox marked itself changed")
			}
		})
	})
	r.Key(0, ui.KeyTab)
	access := func() ui.AccessInfo { return choiceAccess(t, r, ui.RoleCheckBox, "Select all invoices") }
	if info := access(); !info.ReadOnly || !info.Mixed || !info.Focusable || !info.Focused || info.Disabled {
		t.Fatalf("read-only mixed checkbox semantics: %+v", info)
	}
	clickChoiceLabel(r, label)
	r.Key(0, ui.KeySpace)
	info := access()
	r.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	if !access().Mixed || !access().Focused || state.Get() != ui.CheckMixed || len(changes) != 0 {
		t.Fatalf("read-only activation changed the mixed checkbox: %+v, state=%v, changes=%v", access(), state.Get(), changes)
	}
	state.Set(ui.CheckOn)
	r.Frame()
	if !access().Checked || len(changes) != 0 {
		t.Fatal("the checkbox did not display its updated application value")
	}
	readOnly.Set(false)
	r.Frame()
	r.Key(0, ui.KeySpace)
	if access().Checked || access().ReadOnly || state.Get() != ui.CheckOff || !slices.Equal(changes, []ui.CheckState{ui.CheckOff}) {
		t.Fatalf("the focused checkbox did not become editable again: %+v, state=%v, changes=%v", access(), state.Get(), changes)
	}
}
