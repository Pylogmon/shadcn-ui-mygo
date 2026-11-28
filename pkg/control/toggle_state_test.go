package control

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestToggleDefaultPressedAndChangeGuard(t *testing.T) {
	for _, tc := range []struct {
		name  string
		bound bool
	}{
		{"local", false},
		{"bound", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pressed, initial, allow, mounted := false, true, false, true
			var binding *bool
			if tc.bound {
				binding = &pressed
			}
			var proposals, commits []bool
			changes := 0
			r := tester(func(c *ui.Context) {
				if !mounted {
					return
				}
				button := Toggle(c, binding, "Bookmark", ToggleProps{
					DefaultPressed: initial,
					OnBeforePressedChange: func(next bool) bool {
						if tc.bound && pressed == next {
							t.Fatal("bound state committed before the guard ran")
						}
						proposals = append(proposals, next)
						return allow
					},
					OnPressedChange: func(next bool) { commits = append(commits, next) },
				})
				if button.Changed() {
					changes++
				}
			})
			start := !tc.bound
			check := func(want bool) {
				t.Helper()
				if got := choiceAccess(t, r, ui.RoleToggleButton, "Bookmark"); got.Checked != want {
					t.Fatalf("native pressed state=%v, expected %v", got.Checked, want)
				}
				if tc.bound && pressed != want {
					t.Fatalf("bound pressed state=%v, expected %v", pressed, want)
				}
			}
			check(start)
			initial = false
			r.Frame()
			check(start)
			choiceActivate(t, r, "Bookmark")
			check(start)
			if !slices.Equal(proposals, []bool{!start}) || len(commits) != 0 || changes != 0 {
				t.Fatalf("rejected click published a change: proposals=%v commits=%v changes=%d", proposals, commits, changes)
			}
			allow = true
			r.Key(0, ui.KeySpace)
			r.Frame()
			check(!start)
			if !slices.Equal(proposals, []bool{!start, !start}) || !slices.Equal(commits, []bool{!start}) || changes != 1 {
				t.Fatalf("accepted Space did not commit once: proposals=%v commits=%v changes=%d", proposals, commits, changes)
			}
			if tc.bound {
				pressed = start
				r.Frame()
				check(start)
			} else {
				initial = true
				mounted = false
				r.Frame()
				mounted = true
				r.Frame()
				check(true)
			}
			if len(proposals) != 2 || len(commits) != 1 || changes != 1 {
				t.Fatal("external update or remount emitted a user change")
			}
		})
	}
}

func TestToggleGroupDefaultsAndGuardedSelection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		bound bool
	}{
		{"local multiple", false},
		{"bound single", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defaults := []string{"bold", "later"}
			selected := []string{"bold"}
			var binding *[]string
			if tc.bound {
				binding = &selected
				defaults[0] = "italic"
			}
			allow := false
			items := []Option{{Value: "bold", Label: "Bold"}, {Value: "italic", Label: "Italic"}, {Value: "locked", Label: "Locked", Disabled: true}}
			var proposals, commits [][]string
			changes, itemChanges := 0, 0
			r := tester(func(c *ui.Context) {
				group := ToggleGroup(c, binding, ToggleGroupProps{
					Items: items, Multiple: !tc.bound, DefaultValues: defaults,
					OnBeforeValueChange: func(next []string) bool {
						if tc.bound && !slices.Equal(selected, []string{"bold"}) {
							t.Fatal("the binding changed before the guard ran")
						}
						proposals = append(proposals, slices.Clone(next))
						next[0] = "mutated proposal"
						return allow
					},
					OnValueChange: func(next []string) {
						commits = append(commits, slices.Clone(next))
						next[0] = "mutated notification"
					},
					ItemStyle: func(button ui.Element, _ Option, _ bool) {
						if button.Changed() {
							itemChanges++
						}
					},
				})
				if group.Changed() {
					changes++
				}
			})
			check := func(label string, want bool) {
				t.Helper()
				if info := choiceAccess(t, r, ui.RoleToggleButton, label); info.Checked != want {
					t.Fatalf("%s pressed=%v, expected %v", label, info.Checked, want)
				}
			}
			check("Bold", true)
			defaults[0] = "locked"
			r.Frame()
			check("Bold", true)
			choiceActivate(t, r, "Locked")
			if len(proposals) != 0 {
				t.Fatal("a disabled item proposed a selection")
			}
			choiceActivate(t, r, "Italic")
			check("Bold", true)
			check("Italic", false)
			if len(proposals) != 1 || len(commits) != 0 || changes != 0 || itemChanges != 0 {
				t.Fatalf("a rejected activation reported a change: proposed=%v committed=%v root=%d item=%d", proposals, commits, changes, itemChanges)
			}
			allow = true
			r.Key(0, ui.KeySpace)
			r.Frame()
			check("Bold", !tc.bound)
			check("Italic", true)
			want := []string{"bold", "later", "italic"}
			if tc.bound {
				want = []string{"italic"}
				if !slices.Equal(selected, want) {
					t.Fatalf("accepted selection was not written to the binding: %v", selected)
				}
			} else {
				items = append(items, Option{Value: "later", Label: "Later"})
				r.Frame()
				check("Later", true)
			}
			if len(proposals) != 2 || !slices.Equal(proposals[0], want) || !slices.Equal(proposals[1], want) ||
				len(commits) != 1 || !slices.Equal(commits[0], want) || changes != 1 || itemChanges != 1 {
				t.Fatalf("selection notifications: proposed=%v committed=%v root=%d item=%d", proposals, commits, changes, itemChanges)
			}
		})
	}
}
