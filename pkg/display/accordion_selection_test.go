package display

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAccordionRendersTheAcceptedOpenSetBeforeNotifying(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("root binding=%t", bound), func(t *testing.T) {
			first, second, allow := ui.NewSignal(true), ui.NewSignal(false), false
			keys := ui.NewSignalFunc([]string{"first"}, slices.Equal)
			var binding *ui.Signal[[]string]
			if bound {
				binding = keys
			}
			openKeys := func() []string {
				if bound {
					return keys.Get()
				}
				if first.Get() {
					return []string{"first"}
				}
				if second.Get() {
					return []string{"second"}
				}
				return nil
			}
			triggerState := map[string][]string{}
			styleState := map[string]bool{}
			panelState := map[string]bool{}
			mounts := map[string]int{}
			var commits [][]string
			r := displayTester(func() {
				clear(triggerState)
				clear(styleState)
				clear(panelState)
				content := func(key string) func() {
					return func() {
						ui.Text(key)
						func() int { mounts[key]++; return mounts[key] }()
					}
				}
				trigger := func(key string) func() {
					return func() {
						ui.WatchFunc(openKeys, func(open, _ []string) { triggerState[key] = slices.Clone(open) }, slices.Equal)
					}
				}
				Accordion(AccordionProps{
					Single: true, OpenKeys: binding,
					Items: []AccordionItem{
						{Key: "first", Title: "First", Open: first, KeepMounted: true, Content: content("first"),
							Trigger: trigger("first")},
						{Key: "second", Title: "Second", Open: second, KeepMounted: true, Content: content("second"),
							Trigger: trigger("second")},
					},
					OnBeforeChange: func([]string) bool { return allow },
					StyleItem: func(parts AccordionItemParts) {
						ui.Watch(parts.Open, func(open, _ bool) {
							styleState[parts.Key] = open
							panelState[parts.Key] = parts.Content.Valid() && open
						})
					},
					OnChange: func(next []string) {
						commits = append(commits, slices.Clone(next))
						for _, item := range []string{"first", "second"} {
							open := slices.Contains(next, item)
							if !slices.Equal(triggerState[item], next) || styleState[item] != open || panelState[item] != open {
								t.Errorf("commit %v showed mixed state for %s: trigger=%v style=%t panel=%t", next, item, triggerState[item], styleState[item], panelState[item])
							}
						}
					},
				})
			})
			if err := r.Click("Second"); err != nil {
				t.Fatal(err)
			}
			if len(commits) != 0 || !disclosureAccess(t, r, "First").Expanded || disclosureAccess(t, r, "Second").Expanded {
				t.Fatal("rejected selection changed the open set")
			}
			allow = true
			r.Key(0, ui.KeyEnter)
			if disclosureAccess(t, r, "First").Expanded || !disclosureAccess(t, r, "Second").Expanded {
				t.Fatal("native disclosure states did not follow the accepted selection")
			}
			if err := r.Click("First"); err != nil {
				t.Fatal(err)
			}
			if len(commits) != 2 || !slices.Equal(commits[0], []string{"second"}) || !slices.Equal(commits[1], []string{"first"}) {
				t.Fatalf("commits=%v, want one per accepted switch", commits)
			}
			if mounts["first"] != 1 || mounts["second"] != 1 {
				t.Fatalf("switching selection remounted a panel: %v", mounts)
			}
		})
	}
}

func TestAccordionDefaultOpenKeysAreLatchedAndRetainAbsentKeys(t *testing.T) {
	defaults := []string{"two", "later"}
	legacy, allow := ui.NewSignal(false), false
	one := AccordionItem{Key: "one", Title: "First"}
	two := AccordionItem{Key: "two", Title: "Second", Open: legacy}
	later := AccordionItem{Key: "later", Title: "Later"}
	items := testSignalValue([]AccordionItem{one, two})
	var proposals, changes [][]string
	r := displayTester(func() {
		Accordion(AccordionProps{
			ItemsSource: items.Get, DefaultOpenKeys: defaults,
			OnBeforeChange: func(keys []string) bool {
				proposals = append(proposals, slices.Clone(keys))
				keys[0] = "written by guard"
				return allow
			},
			OnChange: func(keys []string) {
				changes = append(changes, slices.Clone(keys))
				keys[0] = "written by notification"
			},
		})
	})
	assertOpen := func(name string, want bool) {
		t.Helper()
		if trigger := disclosureAccess(t, r, name); trigger.Expanded != want {
			t.Fatalf("%s expanded=%v want %v", name, trigger.Expanded, want)
		}
	}
	assertOpen("First", false)
	assertOpen("Second", true)
	defaults[0] = "one"
	defaults = nil
	r.Frame()
	assertOpen("First", false)
	assertOpen("Second", true)
	if err := r.Click("First"); err != nil {
		t.Fatal(err)
	}
	assertOpen("First", false)
	allow = true
	r.Key(0, ui.KeyEnter)
	assertOpen("First", true)
	assertOpen("Second", true)
	items.Set([]AccordionItem{later, one})
	r.Frame()
	assertOpen("Later", true)
	if !r.Focused("First") {
		t.Fatal("reordering keyed sections lost their focus")
	}
	r.Key(0, ui.KeySpace)
	items.Set([]AccordionItem{two, one, later})
	r.Frame()
	assertOpen("First", false)
	assertOpen("Second", true)
	assertOpen("Later", true)
	wantOpen := []string{"two", "later", "one"}
	wantClose := []string{"two", "later"}
	if legacy.Get() || items.Get()[1].Open != nil || len(proposals) != 3 || len(changes) != 2 ||
		!slices.Equal(proposals[0], wantOpen) || !slices.Equal(proposals[1], wantOpen) || !slices.Equal(proposals[2], wantClose) ||
		!slices.Equal(changes[0], wantOpen) || !slices.Equal(changes[1], wantClose) {
		t.Fatalf("proposals=%v changes=%v item pointer=%v", proposals, changes, legacy.Get())
	}
}

func TestAccordionSingleDefaultsAndLegacyNilItems(t *testing.T) {
	for _, tc := range []struct {
		name       string
		defaults   []string
		firstShown bool
		secondOpen bool
	}{
		{"legacy", nil, false, false},
		{"empty defaults", []string{}, true, false},
		{"first supplied key", []string{"two", "one"}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			second := ui.NewSignal(false)
			r := displayTester(func() {
				Accordion(AccordionProps{Single: true, DefaultOpenKeys: tc.defaults, Items: []AccordionItem{
					{Key: "one", Title: "First"}, {Key: "two", Title: "Second", Open: second},
				}})
			})
			first, shown := r.AccessByRole(ui.RoleDisclosure, "First")
			if shown != tc.firstShown || first.Expanded || disclosureAccess(t, r, "Second").Expanded != tc.secondOpen || second.Get() {
				t.Fatalf("initial sections: first=%+v shown=%v second pointer=%v", first, shown, second.Get())
			}
			if shown {
				if err := r.Click("First"); err != nil {
					t.Fatal(err)
				}
				if !disclosureAccess(t, r, "First").Expanded || disclosureAccess(t, r, "Second").Expanded {
					t.Fatal("single-mode toggle left the wrong section open")
				}
			}
		})
	}
}

func TestAccordionOpenKeysBindsTheWholeSetWithoutMutatingItems(t *testing.T) {
	keys := testSignalValue([]string{"two", "one"})
	itemOpen, accept := ui.NewSignal(false), false
	var proposed, changed int
	r := displayTester(func() {
		Accordion(AccordionProps{
			Single: true, OpenKeys: keys, DefaultOpenKeys: []string{"one"},
			Items: []AccordionItem{
				{Key: "one", Title: "First", Open: itemOpen}, {Key: "two", Title: "Second"},
			},
			OnBeforeChange: func(next []string) bool {
				proposed++
				if !slices.Equal(keys.Get(), []string{"two", "one"}) || !slices.Equal(next, []string{"one"}) {
					t.Fatalf("binding was changed before approval: current=%v proposed=%v", keys.Get(), next)
				}
				return accept
			},
			OnChange: func(next []string) {
				changed++
				if !slices.Equal(keys.Get(), []string{"one"}) || !slices.Equal(next, keys.Get()) {
					t.Fatalf("binding not updated at notification: current=%v next=%v", keys.Get(), next)
				}
			},
		})
	})
	if disclosureAccess(t, r, "First").Expanded || !disclosureAccess(t, r, "Second").Expanded || !slices.Equal(keys.Get(), []string{"two", "one"}) {
		t.Fatal("single binding did not display the first supplied key")
	}
	if err := r.Click("First"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(keys.Get(), []string{"two", "one"}) || disclosureAccess(t, r, "First").Expanded || changed != 0 {
		t.Fatal("rejected change updated the root binding")
	}
	accept = true
	r.Key(0, ui.KeyEnter)
	if !disclosureAccess(t, r, "First").Expanded || disclosureAccess(t, r, "Second").Expanded || itemOpen.Get() || changed != 1 {
		t.Fatal("accepted binding changed an item pointer or the wrong panel")
	}
	keys.Set(nil)
	r.Frame()
	if disclosureAccess(t, r, "First").Expanded || disclosureAccess(t, r, "Second").Expanded || proposed != 2 || changed != 1 {
		t.Fatal("external empty set did not close panels without a user event")
	}
}
