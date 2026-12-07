package control

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestComboboxRestylePreservesNativeSelectionAndChips(t *testing.T) {
	tokens := theme.Light()
	state := NewComboboxState(ComboboxState[string]{Values: []string{"Go"}})
	var editorID uint64
	var editor *ui.TextInputElement
	selection := func() [2]int { start, end := editor.TextSelection(); return [2]int{start, end} }
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			ComboboxRoot(state, ComboboxRootProps[string]{Items: []string{"Go", "Rust"}, Adapter: ComboboxStringAdapter(), Multiple: true}, func(b *ComboboxScope[string]) {
				b.Chips(ComboboxChipsProps{Label: "Languages"}, func() {
					b.Chip("Go", ComboboxChipProps{}, nil)
					edit := b.ChipsInput(ComboboxInputProps{Label: "Languages"})
					editorID = edit.ID()
					editor = b.editor
				})
				b.Content(ComboboxContentProps{}, func() {
					b.List(ComboboxListProps{}, func() {
						b.Collection(func(value string, _ int) { b.Item(value, ComboboxItemProps{}, nil) })
					})
				})
			})
		})
	}, 420, 240, ui.TesterOptions{ReduceMotion: true})
	comboBehaviorOpen(t, r, "Languages")
	r.Type("Ru")
	r.Key(ui.Shift, ui.KeyLeft)
	before := editorID
	if selection() != [2]int{1, 2} {
		t.Fatalf("could not create native editor selection: %v", selection())
	}
	tokens.Style = theme.StyleMira
	r.Frame()
	if !r.Focused("Languages") || editorID != before || selection() != [2]int{1, 2} || state.Peek().Query != "Ru" ||
		!slices.Equal(state.Peek().Values, []string{"Go"}) {
		t.Fatalf("restyling changed native focus, selection or model: editor=%d selection=%v state=%+v", editorID, selection(), state.Peek())
	}
	r.Type("us")
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if !slices.Equal(state.Peek().Values, []string{"Go", "Rust"}) {
		t.Fatalf("typing and committing in the restyled list lost a choice: %v", state.Peek().Values)
	}
}
