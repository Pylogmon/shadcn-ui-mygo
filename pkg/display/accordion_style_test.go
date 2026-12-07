package display

import (
	"reflect"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestAccordionRestylePreservesEditorSelectionAndOpenSet(t *testing.T) {
	appearance := ui.NewSignal(theme.StyleVega)
	keys := testSignalValue([]string{"settings"})
	draft := ui.NewSignal("existing draft")
	changes := 0
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			tokens := theme.Light()
			tokens.Style = appearance.Get()
			return tokens
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			Accordion(AccordionProps{OpenKeys: keys, OnChange: func([]string) { changes++ }, Items: []AccordionItem{
				{Key: "settings", Title: "Settings", KeepMounted: true, Content: func() {
					control.Input(draft, control.InputProps{Label: "Draft"})
				}},
				{Key: "files", Title: "Files"},
			}})
		})
	}, 480, 220, ui.TesterOptions{ReduceMotion: true})
	displayClick(t, r, "Draft")
	r.Command("selectAll")
	before := disclosureAccess(t, r, "Settings").Bounds.H
	appearance.Set(theme.StyleMira)
	r.Frame()
	if after := disclosureAccess(t, r, "Settings").Bounds.H; after >= before {
		t.Fatalf("compact style did not change disclosure height: %g -> %g", before, after)
	}
	if !r.Focused("Draft") || !slices.Equal(keys.Get(), []string{"settings"}) || changes != 0 {
		t.Fatalf("restyling changed the editor focus or open set: %v, %d callbacks", keys.Get(), changes)
	}
	r.Type("replacement")
	if draft.Get() != "replacement" {
		t.Fatalf("restyling lost the native selection: %q", draft.Get())
	}
	r.Key(ui.Shift, ui.KeyTab)
	r.Key(0, ui.KeySpace)
	if len(keys.Get()) != 0 || changes != 1 || !r.Focused("Settings") {
		t.Fatalf("styled trigger failed native keyboard close: keys=%v events=%d", keys.Get(), changes)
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
