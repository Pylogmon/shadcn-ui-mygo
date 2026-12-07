package control

import "reflect"

import (
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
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
			pressed, initial, allow, mounted := ui.NewSignal(false), true, false, ui.NewSignal(true)
			var binding *ui.Signal[bool]
			if tc.bound {
				binding = pressed
			}
			var proposals, commits []bool
			changes := 0
			r := tester(func() {
				ui.Show(mounted.Get, func() {
					button := Toggle(binding, "Bookmark", ToggleProps{
						DefaultPressed: initial,
						OnBeforePressedChange: func(next bool) bool {
							if tc.bound && pressed.Peek() == next {
								t.Fatal("bound state committed before the guard ran")
							}
							proposals = append(proposals, next)
							return allow
						},
						OnPressedChange: func(next bool) { commits = append(commits, next) },
					})
					button.OnChange(func() {
						changes++
					})
				})
			})
			start := !tc.bound
			check := func(want bool) {
				t.Helper()
				if got := choiceAccess(t, r, ui.RoleToggleButton, "Bookmark"); got.Checked != want {
					t.Fatalf("native pressed state=%v, expected %v", got.Checked, want)
				}
				if tc.bound && pressed.Peek() != want {
					t.Fatalf("bound pressed state=%v, expected %v", pressed.Peek(), want)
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
				pressed.Set(start)
				r.Frame()
				check(start)
			} else {
				initial = true
				mounted.Set(false)
				r.Frame()
				mounted.Set(true)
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
			selected := ui.NewSignalFunc([]string{"bold"}, slices.Equal)
			var binding *ui.Signal[[]string]
			if tc.bound {
				binding = selected
				defaults[0] = "italic"
			}
			allow := false
			items := testSignalValue([]Option{{Value: "bold", Label: "Bold"}, {Value: "italic", Label: "Italic"}, {Value: "locked", Label: "Locked", Disabled: true}})
			var proposals, commits [][]string
			changes, itemChanges := 0, 0
			r := tester(func() {
				group := ToggleGroup(binding, ToggleGroupProps{
					ItemsSource: items.Get, Multiple: !tc.bound, DefaultValues: defaults,
					OnBeforeValueChange: func(next []string) bool {
						if tc.bound && !slices.Equal(selected.Peek(), []string{"bold"}) {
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
					ItemStyle: func(button ui.Element, _ Option, _ func() bool) {
						button.OnChange(func() {
							itemChanges++
						})
					},
				})
				group.OnChange(func() {
					changes++
				})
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
				if !slices.Equal(selected.Peek(), want) {
					t.Fatalf("accepted selection was not written to the binding: %v", selected.Peek())
				}
			} else {
				items.Set(append(slices.Clone(items.Peek()), Option{Value: "later", Label: "Later"}))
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
			selected := testSignalValue([]string{"bold"})
			allow := false
			var content, styled map[string]bool
			mounts := map[string]int{}
			commits := 0
			white := s.RGB(255, 255, 255)
			muted := s.RGB(70, 155, 95)
			r := ui.NewTesterWith(func() {
				content, styled = make(map[string]bool), make(map[string]bool)
				tokens := theme.Preset("blue", false)
				tokens.Background, tokens.Muted = white, muted
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(white)).Children(func() {
					ToggleGroup(selected, ToggleGroupProps{
						Items:               []Option{{Value: "bold", Label: "Bold"}, {Value: "italic", Label: "Italic"}},
						OnBeforeValueChange: func([]string) bool { return allow },
						ItemContent: func(item Option, pressed func() bool) {
							ui.Effect(func() { content[item.Value] = pressed() })
							fill := func() s.Color {
								if pressed() {
									return s.RGB(255, 0, 0)
								}
								return s.RGB(0, 0, 255)
							}
							ui.Box().Style(s.Width(10), s.Height(10), s.Background(fill))
							mounts[item.Value]++
						},
						ItemStyle: func(_ ui.Element, item Option, pressed func() bool) {
							ui.Effect(func() { styled[item.Value] = pressed() })
						},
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
			}, 220, 90, ui.TesterOptions{ReduceMotion: tc.reduce})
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
			if commits != 2 || !slices.Equal(selected.Get(), []string{"bold"}) {
				t.Fatalf("wrong selection or commit count: %v, %d", selected.Get(), commits)
			}
			if mounts["bold"] != 1 || mounts["italic"] != 1 {
				t.Fatalf("selection remounted toggle content: %v", mounts)
			}
		})
	}
}

func testSignalValue[T any](value T) *ui.Signal[T] {
	return ui.NewSignalFunc(value, func(a, b T) bool { return reflect.DeepEqual(a, b) })
}

func testBoundSignal[T any](binding **ui.Signal[T]) *ui.Signal[T] {
	if *binding == nil {
		var initial T
		*binding = testSignalValue(initial)
	}
	return *binding
}
