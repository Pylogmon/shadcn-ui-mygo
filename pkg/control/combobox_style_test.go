package control

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestComboboxStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                                string
		PopupHeight, PopupMargin, PopupFill, ListPadding            float32
		ChipsHeight, ChipsPadding, ChipsWithValuesPadding, ChipsGap float32
		ChipHeight, ChipPadding                                     float32
	}
	data, err := os.ReadFile("testdata/shadcn-combobox/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(fixture) != len(styles) {
		t.Fatal("combobox style inventory differs from fixed CSS")
	}
	for _, profile := range styles {
		t.Run(string(profile), func(t *testing.T) {
			want, style := fixture[profile], comboStyleOf(profile)
			got := metrics{
				SourceSHA256: want.SourceSHA256, PopupHeight: style.popupHeight, PopupMargin: style.popupMargin,
				PopupFill: style.popupFill, ListPadding: style.list.GroupPad,
				ChipsHeight: style.field.height, ChipsPadding: style.chipsX,
				ChipsWithValuesPadding: style.chipsWithValuesX, ChipsGap: style.chipsGap,
				ChipHeight: style.chipHeight, ChipPadding: style.chipPadding,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile %+v differs from fixed CSS %+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style = profile
			state := ComboboxState[string]{Open: true}
			multi := ComboboxState[string]{Values: []string{"Go"}}
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(20).Gap(12).Children(func() {
					ComboboxRoot(c, &multi, ComboboxRootProps[string]{Items: []string{"Go", "Rust"}, Adapter: ComboboxStringAdapter(), Multiple: true}, func(b *ComboboxScope[string]) {
						b.Chips(c, ComboboxChipsProps{Label: "Languages"}, func() {
							b.Chip(c, "Go", ComboboxChipProps{}, nil).Label("Selected language chip")
							b.ChipsInput(c, ComboboxInputProps{Label: "Languages"})
						}).Label("Chips box")
					})
					ComboboxRoot(c, &state, ComboboxRootProps[string]{Items: []string{"First", "Second"}, Adapter: ComboboxStringAdapter()}, func(b *ComboboxScope[string]) {
						b.Trigger(c, ComboboxTriggerProps{Label: "Choose"}, nil)
						b.Content(c, ComboboxContentProps{MaxHeight: 160}, func() {
							b.Input(c, ComboboxInputProps{Label: "Search options", HideTrigger: true}).Root.Label("Popup input group")
							b.List(c, ComboboxListProps{}, func() {
								b.Collection(c, func(c *ui.Context, item string, _ int) { b.Item(c, item, ComboboxItemProps{}, nil) })
							})
						})
					})
				})
			}, 460, 290, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			for _, part := range []struct {
				label  string
				height float32
			}{{"Selected language chip", want.ChipHeight}, {"Chips box", want.ChipsHeight}, {"Popup input group", want.PopupHeight}} {
				box, ok := r.Find(part.label)
				if !ok || box.H != part.height {
					t.Errorf("%s height=%g, want %g", part.label, box.H, part.height)
				}
			}
			if row, ok := r.AccessByRole(ui.RoleOption, "First"); !ok || row.Bounds.H != style.list.RowHeight {
				t.Errorf("styled option size=%+v", row.Bounds)
			}
		})
	}
}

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
