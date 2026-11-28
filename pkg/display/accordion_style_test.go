package display

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestAccordionRestylePreservesEditorSelectionAndOpenSet(t *testing.T) {
	tokens := theme.Light()
	keys := []string{"settings"}
	draft := "existing draft"
	changes := 0
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Children(func() {
			Accordion(c, AccordionProps{OpenKeys: &keys, OnChange: func([]string) { changes++ }, Items: []AccordionItem{
				{Key: "settings", Title: "Settings", KeepMounted: true, Content: func() {
					control.Input(c, &draft, control.InputProps{Label: "Draft"})
				}},
				{Key: "files", Title: "Files"},
			}})
		})
	}, 480, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	displayClick(t, r, "Draft")
	r.Command("selectAll")
	tokens.Style = theme.StyleMira
	r.Frame()
	if !r.Focused("Draft") || !slices.Equal(keys, []string{"settings"}) || changes != 0 {
		t.Fatalf("restyling changed the editor focus or open set: %v, %d callbacks", keys, changes)
	}
	r.Type("replacement")
	if draft != "replacement" {
		t.Fatalf("restyling lost the native selection: %q", draft)
	}
	r.Key(ui.Shift, ui.KeyTab)
	r.Key(0, ui.KeySpace)
	if len(keys) != 0 || changes != 1 || !r.Focused("Settings") {
		t.Fatalf("styled trigger failed native keyboard close: keys=%v events=%d", keys, changes)
	}
}
