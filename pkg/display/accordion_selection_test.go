package display

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAccordionDefaultOpenKeysAreLatchedAndRetainAbsentKeys(t *testing.T) {
	defaults := []string{"two", "later"}
	legacy, allow := false, false
	one := AccordionItem{Key: "one", Title: "First"}
	two := AccordionItem{Key: "two", Title: "Second", Open: &legacy}
	later := AccordionItem{Key: "later", Title: "Later"}
	items := []AccordionItem{one, two}
	var proposals, changes [][]string
	r := displayTester(func(c *ui.Context) {
		Accordion(c, AccordionProps{
			Items: items, DefaultOpenKeys: defaults,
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
	items = []AccordionItem{later, one}
	r.Frame()
	assertOpen("Later", true)
	if !r.Focused("First") {
		t.Fatal("reordering keyed sections lost their focus")
	}
	r.Key(0, ui.KeySpace)
	items = []AccordionItem{two, one, later}
	r.Frame()
	assertOpen("First", false)
	assertOpen("Second", true)
	assertOpen("Later", true)
	wantOpen := []string{"two", "later", "one"}
	wantClose := []string{"two", "later"}
	if legacy || items[1].Open != nil || len(proposals) != 3 || len(changes) != 2 ||
		!slices.Equal(proposals[0], wantOpen) || !slices.Equal(proposals[1], wantOpen) || !slices.Equal(proposals[2], wantClose) ||
		!slices.Equal(changes[0], wantOpen) || !slices.Equal(changes[1], wantClose) {
		t.Fatalf("proposals=%v changes=%v item pointer=%v", proposals, changes, legacy)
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
			second := false
			r := displayTester(func(c *ui.Context) {
				Accordion(c, AccordionProps{Single: true, DefaultOpenKeys: tc.defaults, Items: []AccordionItem{
					{Key: "one", Title: "First"}, {Key: "two", Title: "Second", Open: &second},
				}})
			})
			first, shown := r.AccessByRole(ui.RoleDisclosure, "First")
			if shown != tc.firstShown || first.Expanded || disclosureAccess(t, r, "Second").Expanded != tc.secondOpen || second {
				t.Fatalf("initial sections: first=%+v shown=%v second pointer=%v", first, shown, second)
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
	keys := []string{"two", "one"}
	itemOpen, accept := false, false
	var proposed, changed int
	r := displayTester(func(c *ui.Context) {
		Accordion(c, AccordionProps{
			Single: true, OpenKeys: &keys, DefaultOpenKeys: []string{"one"},
			Items: []AccordionItem{
				{Key: "one", Title: "First", Open: &itemOpen}, {Key: "two", Title: "Second"},
			},
			OnBeforeChange: func(next []string) bool {
				proposed++
				if !slices.Equal(keys, []string{"two", "one"}) || !slices.Equal(next, []string{"one"}) {
					t.Fatalf("binding was changed before approval: current=%v proposed=%v", keys, next)
				}
				return accept
			},
			OnChange: func(next []string) {
				changed++
				if !slices.Equal(keys, []string{"one"}) || !slices.Equal(next, keys) {
					t.Fatalf("binding not updated at notification: current=%v next=%v", keys, next)
				}
			},
		})
	})
	if disclosureAccess(t, r, "First").Expanded || !disclosureAccess(t, r, "Second").Expanded || !slices.Equal(keys, []string{"two", "one"}) {
		t.Fatal("single binding did not display the first supplied key")
	}
	if err := r.Click("First"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(keys, []string{"two", "one"}) || disclosureAccess(t, r, "First").Expanded || changed != 0 {
		t.Fatal("rejected change updated the root binding")
	}
	accept = true
	r.Key(0, ui.KeyEnter)
	if !disclosureAccess(t, r, "First").Expanded || disclosureAccess(t, r, "Second").Expanded || itemOpen || changed != 1 {
		t.Fatal("accepted binding changed an item pointer or the wrong panel")
	}
	keys = nil
	r.Frame()
	if disclosureAccess(t, r, "First").Expanded || disclosureAccess(t, r, "Second").Expanded || proposed != 2 || changed != 1 {
		t.Fatal("external empty set did not close panels without a user event")
	}
}
