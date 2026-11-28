package control

import (
	"image/color"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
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

func TestToggleGroupUsesAcceptedSelectionForEveryItemInTheSameBuild(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reduce bool
	}{{"normal motion", false}, {"reduced motion", true}} {
		t.Run(tc.name, func(t *testing.T) {
			selected := []string{"bold"}
			allow := false
			var content, styled map[string]bool
			mounts := map[string]int{}
			commits := 0
			white := ui.RGB(255, 255, 255)
			muted := ui.RGB(70, 155, 95)
			r := ui.NewTesterWith(func(c *ui.Context) {
				content, styled = make(map[string]bool), make(map[string]bool)
				tokens := theme.Preset("blue", false)
				tokens.Background, tokens.Muted = white, muted
				theme.Scope(c, tokens).Fill().Padding(20).Background(white).Children(func() {
					ToggleGroup(c, &selected, ToggleGroupProps{
						Items:               []Option{{Value: "bold", Label: "Bold"}, {Value: "italic", Label: "Italic"}},
						OnBeforeValueChange: func([]string) bool { return allow },
						ItemContent: func(child *ui.Context, item Option, pressed bool) {
							content[item.Value] = pressed
							fill := ui.RGB(0, 0, 255)
							if pressed {
								fill = ui.RGB(255, 0, 0)
							}
							icon := ui.Box(child).Size(10, 10).Background(fill)
							ui.Local(icon, "mounts", func() bool { mounts[item.Value]++; return true })
						},
						ItemStyle: func(_ ui.Element, item Option, pressed bool) { styled[item.Value] = pressed },
						OnValueChange: func(values []string) {
							commits++
							for _, item := range []string{"bold", "italic"} {
								want := slices.Contains(values, item)
								if content[item] != want || styled[item] != want {
									t.Fatalf("committed %v with mixed rendering states: content=%v style=%v", values, content, styled)
								}
							}
						},
					})
				})
			}, 220, 90, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.reduce}})
			check := func(name string, pressed bool) {
				t.Helper()
				info := choiceAccess(t, r, ui.RoleToggleButton, name)
				y := int(info.Bounds.Y + info.Bounds.H/2)
				image := r.Image()
				background, icon := color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 255, 255}
				if pressed {
					background, icon = color.RGBA{70, 155, 95, 255}, color.RGBA{255, 0, 0, 255}
				}
				gotBackground := image.RGBAAt(int(info.Bounds.X+5), y)
				gotIcon := image.RGBAAt(int(info.Bounds.X+info.Bounds.W/2), y)
				if info.Checked != pressed || gotBackground != background || gotIcon != icon {
					t.Fatalf("%s had inconsistent state: checked=%t background=%v icon=%v, expected pressed=%t", name, info.Checked, gotBackground, gotIcon, pressed)
				}
			}
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyRight)
			r.Key(0, ui.KeySpace)
			check("Bold", true)
			check("Italic", false)
			if commits != 0 {
				t.Fatal("rejected selection committed")
			}
			allow = true
			r.Key(0, ui.KeySpace)
			check("Bold", false)
			check("Italic", true)
			r.Key(0, ui.KeyLeft)
			r.Key(0, ui.KeySpace)
			check("Bold", true)
			check("Italic", false)
			if commits != 2 || !slices.Equal(selected, []string{"bold"}) {
				t.Fatalf("wrong selection or commit count: %v, %d", selected, commits)
			}
			if mounts["bold"] != 1 || mounts["italic"] != 1 {
				t.Fatalf("selection remounted toggle content: %v", mounts)
			}
		})
	}
}
