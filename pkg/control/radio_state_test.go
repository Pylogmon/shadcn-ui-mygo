package control

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRadioGroupLocalDefaultDistinguishesEmptyValue(t *testing.T) {
	for _, tc := range []struct {
		name    string
		initial bool
	}{
		{"no selection", false},
		{"selected empty value", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := ""
			var defaultValue *string
			if tc.initial {
				defaultValue = &initial
			}
			var notifications []string
			changes := 0
			r := tester(func() {
				group := RadioGroup(nil, RadioGroupProps{
					DefaultValue: defaultValue, Orientation: ui.Horizontal,
					Options: []Option{
						{Value: "", Label: "Free"},
						{Separator: true},
						{Value: "locked", Label: "Unavailable", Disabled: true},
						{Value: "pro", Label: "Pro"},
					},
					OnValueChange: func(value string) { notifications = append(notifications, value) },
				})
				group.OnChange(func() {
					changes++
				})
			})
			if info := choiceAccess(t, r, ui.RoleRadio, "Free"); info.Checked != tc.initial {
				t.Fatalf("initial checked=%v, expected %v", info.Checked, tc.initial)
			}
			initial, defaultValue = "pro", &initial
			r.Frame()
			if choiceAccess(t, r, ui.RoleRadio, "Pro").Checked {
				t.Fatal("changing the default after mount changed the selection")
			}
			r.Key(0, ui.KeyTab)
			if !r.Focused("Free") || len(notifications) != 0 {
				t.Fatal("Tab changed the selection while entering the native group")
			}
			r.Key(0, ui.KeySpace)
			if !choiceAccess(t, r, ui.RoleRadio, "Free").Checked {
				t.Fatal("Space could not select a real empty value")
			}
			r.Key(0, ui.KeyRight)
			r.Frame()
			if !choiceAccess(t, r, ui.RoleRadio, "Pro").Checked || !r.Focused("Pro") || choiceAccess(t, r, ui.RoleRadio, "Free").Checked {
				t.Fatal("native arrows did not skip the disabled radio and update the local value")
			}
			want := []string{"", "pro"}
			if tc.initial {
				want = []string{"pro"}
			}
			if !slices.Equal(notifications, want) || changes != len(want) {
				t.Fatalf("local selection notifications=%v changes=%d expected %v", notifications, changes, want)
			}
		})
	}
}

func TestRadioGroupDefaultFollowsValueWhenOptionAppears(t *testing.T) {
	initial, bound := "later", ui.NewSignal("first")
	items := testSignalValue([]Option{{Value: "first", Label: "First"}})
	r := tester(func() {
		RadioGroup(nil, RadioGroupProps{DefaultValue: &initial, OptionsSource: items.Get})
		RadioGroup(bound, RadioGroupProps{DefaultValue: &initial, Options: []Option{
			{Value: "first", Label: "Bound first"}, {Value: "later", Label: "Bound later"},
		}})
	})
	if choiceAccess(t, r, ui.RoleRadio, "First").Checked || !choiceAccess(t, r, ui.RoleRadio, "Bound first").Checked {
		t.Fatal("the absent default or caller binding did not preserve its value")
	}
	initial = "first"
	items.Set([]Option{{Value: "first", Label: "First"}, {Value: "later", Label: "Later"}})
	r.Frame()
	if !choiceAccess(t, r, ui.RoleRadio, "Later").Checked || !choiceAccess(t, r, ui.RoleRadio, "Bound first").Checked {
		t.Fatal("a late option did not recover the mounted default or overwrote the caller binding")
	}
}

func TestRadioGroupReadOnlyMovesFocusWithoutSelecting(t *testing.T) {
	selected, readOnly := ui.NewSignal("one"), ui.NewSignal(true)
	var changes []string
	var changed int
	r := tester(func() {
		group := RadioGroup(selected, RadioGroupProps{
			Label: "Plan", ReadOnlySource: readOnly.Get, Orientation: ui.Horizontal, NoLoop: true,
			Options:       []Option{{Value: "one", Label: "Starter"}, {Value: "locked", Label: "Locked", Disabled: true}, {Value: "three", Label: "Business"}},
			OnValueChange: func(value string) { changes = append(changes, value) },
		})
		group.OnChange(func() {
			changed++
		})
	})
	if info := choiceAccess(t, r, ui.RoleRadioGroup, "Plan"); !info.ReadOnly || info.Disabled {
		t.Fatalf("read-only group semantics: %+v", info)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Starter") {
		t.Fatal("Tab did not reach the selected read-only radio")
	}
	r.Key(0, ui.KeyRight)
	r.Key(0, ui.KeyRight)
	r.Key(0, ui.KeySpace)
	if !r.Focused("Business") || !choiceAccess(t, r, ui.RoleRadio, "Starter").Checked || selected.Get() != "one" || len(changes) != 0 || changed != 0 {
		t.Fatalf("read-only keyboard input should only change focus: selected=%q changes=%v", selected.Get(), changes)
	}
	r.Key(0, ui.KeyHome)
	if !r.Focused("Starter") {
		t.Fatal("Home could not move focus within the read-only group")
	}
	choiceActivate(t, r, "Business")
	if !r.Focused("Business") || selected.Get() != "one" || len(changes) != 0 || changed != 0 {
		t.Fatal("clicking a read-only item should only move focus")
	}
	selected.Set("three")
	r.Frame()
	if !choiceAccess(t, r, ui.RoleRadio, "Business").Checked || len(changes) != 0 || changed != 0 {
		t.Fatal("read-only group did not display the updated application value")
	}
	readOnly.Set(false)
	r.Frame()
	r.Key(0, ui.KeyHome)
	if selected.Get() != "one" || !r.Focused("Starter") || !slices.Equal(changes, []string{"one"}) || changed != 1 {
		t.Fatalf("unlocking did not restore native arrow selection: selected=%q changes=%v count=%d", selected.Get(), changes, changed)
	}
}

func TestReadOnlyRadioLabelFocusesWithoutSelecting(t *testing.T) {
	var selected *ui.Signal[string] = ui.NewSignal("")
	var label ui.Element
	r := tester(func() {
		radio := RadioWith(selected, "pro", "", RadioProps{ReadOnly: true})
		label = FieldLabel(FieldLabelProps{Text: "Pro plan", Target: radio}, nil)
		radio.OnChange(func() {
			t.Fatal("read-only radio reported a selection change")
		})
	})
	r.Frame()
	caption := label.LayoutBounds()
	r.ClickAt(ui.Point{X: caption.X + caption.W/2, Y: caption.Y + caption.H/2})
	if info := choiceAccess(t, r, ui.RoleRadio, "Pro plan"); !info.Focused || info.Checked || selected.Get() != "" {
		t.Fatalf("linked label should focus the read-only radio: %+v, selected=%q", info, selected.Get())
	}
}

func TestRadioGroupRejectsPointerAndKeyboardProposals(t *testing.T) {
	for _, tc := range []struct {
		name  string
		bound bool
	}{{"local", false}, {"bound", true}} {
		t.Run(tc.name, func(t *testing.T) {
			initial, selected, expected := "starter", ui.NewSignal("starter"), "starter"
			var binding *ui.Signal[string]
			if tc.bound {
				binding = selected
			}
			allow := false
			var proposals, commits []string
			changed := 0
			contentSelection := map[string]bool{}
			r := tester(func() {
				group := RadioGroup(binding, RadioGroupProps{
					DefaultValue: &initial, Orientation: ui.Horizontal,
					Options: []Option{
						{Value: "starter", Label: "Starter"}, {Value: "locked", Label: "Locked", Disabled: true},
						{Value: "pro", Label: "Pro"}, {Value: "business", Label: "Business"},
					},
					ItemContent: func(option Option, selected func() bool) {
						ui.Effect(func() { contentSelection[option.Value] = selected() })
						ui.Text(option.Label)
					},
					OnBeforeValueChange: func(next string) bool {
						if tc.bound && selected.Peek() != expected {
							t.Fatal("the bound selection changed before the proposal was accepted")
						}
						proposals = append(proposals, next)
						return allow
					},
					OnValueChange: func(value string) { commits = append(commits, value) },
				})
				group.OnChange(func() {
					changed++
				})
			})
			choiceActivate(t, r, "Locked")
			choiceActivate(t, r, "Pro")
			if !r.Focused("Pro") || !choiceAccess(t, r, ui.RoleRadio, "Starter").Checked || choiceAccess(t, r, ui.RoleRadio, "Pro").Checked || contentSelection["pro"] ||
				!slices.Equal(proposals, []string{"pro"}) || len(commits) != 0 || changed != 0 || selected.Peek() != "starter" {
				t.Fatalf("rejected pointer proposal changed selection: proposed=%v committed=%v changed=%d", proposals, commits, changed)
			}
			allow = true
			r.Key(0, ui.KeySpace)
			if !choiceAccess(t, r, ui.RoleRadio, "Pro").Checked || choiceAccess(t, r, ui.RoleRadio, "Starter").Checked || !contentSelection["pro"] ||
				!slices.Equal(commits, []string{"pro"}) || changed != 1 || tc.bound && selected.Peek() != "pro" {
				t.Fatalf("accepted Space did not change selection once: value=%q committed=%v changed=%d valid=%v", selected.Peek(), commits, changed, contentSelection)
			}
			expected = "pro"
			allow = false
			r.Key(0, ui.KeyRight)
			r.Frame()
			if !r.Focused("Business") || !choiceAccess(t, r, ui.RoleRadio, "Pro").Checked || choiceAccess(t, r, ui.RoleRadio, "Business").Checked ||
				!slices.Equal(proposals, []string{"pro", "pro", "business"}) || !slices.Equal(commits, []string{"pro"}) || changed != 1 {
				t.Fatalf("rejected arrow proposal lost focus or changed selection: proposed=%v committed=%v changed=%d", proposals, commits, changed)
			}
			if tc.bound {
				selected.Set("business")
				r.Frame()
				if !choiceAccess(t, r, ui.RoleRadio, "Business").Checked || len(proposals) != 3 || len(commits) != 1 || changed != 1 {
					t.Fatal("programmatic selection did not apply directly")
				}
			}
		})
	}
}
