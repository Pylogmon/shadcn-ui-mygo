package control

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestComboboxRestylePreservesNativeSelectionAndChips(t *testing.T) {
	tokens := theme.Light()
	state := ComboboxState[string]{Values: []string{"Go"}}
	var editorID uint64
	var selection [2]int
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Children(func() {
			ComboboxRoot(c, &state, ComboboxRootProps[string]{Items: []string{"Go", "Rust"}, Adapter: ComboboxStringAdapter(), Multiple: true}, func(b *ComboboxScope[string]) {
				b.Chips(c, ComboboxChipsProps{Label: "Languages"}, func() {
					b.Chip(c, "Go", ComboboxChipProps{}, nil)
					edit := b.ChipsInput(c, ComboboxInputProps{Label: "Languages"})
					editorID = edit.ID()
					selection[0], selection[1] = edit.TextSelection()
				})
				b.Content(c, ComboboxContentProps{}, func() {
					b.List(c, ComboboxListProps{}, func() {
						b.Collection(c, func(c *ui.Context, value string, _ int) { b.Item(c, value, ComboboxItemProps{}, nil) })
					})
				})
			})
		})
	}, 420, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	comboBehaviorOpen(t, r, "Languages")
	r.Type("Ru")
	r.Key(ui.Shift, ui.KeyLeft)
	before := editorID
	if selection != [2]int{1, 2} {
		t.Fatalf("could not create native editor selection: %v", selection)
	}
	tokens.Style = theme.StyleMira
	r.Frame()
	if !r.Focused("Languages") || editorID != before || selection != [2]int{1, 2} || state.Query != "Ru" ||
		!slices.Equal(state.Values, []string{"Go"}) {
		t.Fatalf("restyling changed native focus, selection or model: editor=%d selection=%v state=%+v", editorID, selection, state)
	}
	r.Type("us")
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if !slices.Equal(state.Values, []string{"Go", "Rust"}) {
		t.Fatalf("typing and committing in the restyled list lost a choice: %v", state.Values)
	}
}
