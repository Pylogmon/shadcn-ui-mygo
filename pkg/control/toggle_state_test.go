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
