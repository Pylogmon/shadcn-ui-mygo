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
			r := tester(func(c *ui.Context) {
				group := RadioGroup(c, nil, RadioGroupProps{
					DefaultValue: defaultValue, Orientation: ui.Horizontal,
					Options: []Option{
						{Value: "", Label: "Free"},
						{Separator: true},
						{Value: "locked", Label: "Unavailable", Disabled: true},
						{Value: "pro", Label: "Pro"},
					},
					OnValueChange: func(value string) { notifications = append(notifications, value) },
				})
				if group.Changed() {
					changes++
				}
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
	initial, bound := "later", "first"
	items := []Option{{Value: "first", Label: "First"}}
	r := tester(func(c *ui.Context) {
		RadioGroup(c.Key("local"), nil, RadioGroupProps{DefaultValue: &initial, Options: items})
		RadioGroup(c.Key("bound"), &bound, RadioGroupProps{DefaultValue: &initial, Options: []Option{
			{Value: "first", Label: "Bound first"}, {Value: "later", Label: "Bound later"},
		}})
	})
	if choiceAccess(t, r, ui.RoleRadio, "First").Checked || !choiceAccess(t, r, ui.RoleRadio, "Bound first").Checked {
		t.Fatal("the absent default or caller binding did not preserve its value")
	}
	initial = "first"
	items = append(items, Option{Value: "later", Label: "Later"})
	r.Frame()
	if !choiceAccess(t, r, ui.RoleRadio, "Later").Checked || !choiceAccess(t, r, ui.RoleRadio, "Bound first").Checked {
		t.Fatal("a late option did not recover the mounted default or overwrote the caller binding")
	}
}
