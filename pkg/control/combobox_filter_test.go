package control

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// One actual input/selection flow exercises fixed UTF-16 windows, punctuation
// and a trimmed blank multi-query. Its oracle vectors are not a platform matrix.
func TestComboboxUnicodeQueryKeepsNativeSelectionAndBlankMultiBehavior(t *testing.T) {
	selected, query := ui.NewSignal(ComboboxValue{}), ui.NewSignal("")
	multiple, multiQuery := testSignalValue([]string{}), ui.NewSignal("")
	locale := "de"
	r := tester(func() {
		ComboboxWith(selected, query, ComboboxWithProps{Label: "Localized search", Locale: locale, Options: []Option{{Value: "sharp", Label: "Straße"}, {Value: "ascii", Label: "Strassek"}, {Value: "punct", Label: "co-op"}, {Value: "zero", Label: "..."}}})
		MultiComboboxWith(multiple, multiQuery, ComboboxWithProps{Label: "Languages", AutoHighlight: true, Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}})
	})
	openSelectionCombo(t, r, "Localized search")
	r.Type("strasse")
	r.Frame()
	if query.Get() != "strasse" {
		t.Fatal("filtering changed the actual editor's raw query")
	}
	if _, ok := r.AccessByRole(ui.RoleListItem, "Straße"); ok {
		t.Error("the source's fixed UTF-16 query window was widened to match Straße")
	}
	if _, ok := r.AccessByRole(ui.RoleListItem, "Strassek"); !ok {
		t.Fatal("missing same-length native query result")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	if selected.Get() != (ComboboxValue{Value: "ascii", Valid: true}) || query.Get() != "Strassek" {
		t.Errorf("native keyboard chose a different serialized value: %+v / %q", selected.Get(), query.Get())
	}
	locale = "en"
	openSelectionCombo(t, r, "Localized search")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("coop!")
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleListItem, "co-op"); !ok {
		t.Error("ignorePunctuation did not affect the actual native result collection")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	if selected.Get() != (ComboboxValue{Value: "punct", Valid: true}) || query.Get() != "co-op" {
		t.Errorf("punctuation match did not commit its native option: %+v / %q", selected.Get(), query.Get())
	}
	openSelectionCombo(t, r, "Localized search")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("---")
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleListItem, "..."); !ok {
		t.Error("same-length collation-empty query did not retain its native result")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	if selected.Get() != (ComboboxValue{Value: "zero", Valid: true}) || query.Get() != "..." {
		t.Errorf("collation-empty query did not select its native option: %+v / %q", selected.Get(), query.Get())
	}
	openSelectionCombo(t, r, "Languages")
	r.Type("\uFEFF")
	r.Frame()
	if multiQuery.Get() != "\uFEFF" {
		t.Fatal("the native editor did not retain the raw BOM query")
	}
	if active := comboBehaviorActive(r); active != "" {
		t.Errorf("ECMAScript-trimmed empty query auto-highlighted %q", active)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if !slices.Equal(multiple.Get(), []string{"go"}) || !selectionComboInput(t, r, "Languages").Expanded {
		t.Errorf("trimmed blank multi-query lost source selection/open policy: %v expanded=%v", multiple.Get(), selectionComboInput(t, r, "Languages").Expanded)
	}
}

func TestComboboxLocalizedArabicSearchCommitsNativeOption(t *testing.T) {
	value := ui.NewSignal(ComboboxValue{})
	query := ui.NewSignal("")
	r := tester(func() {
		ComboboxWith(value, query, ComboboxWithProps{Label: "Arabic search", Locale: "ar", AutoHighlight: true, Options: []Option{
			{Value: "iman", Label: "إيمان"}, {Value: "amal", Label: "أمل"},
		}})
	})
	openSelectionCombo(t, r, "Arabic search")
	r.Type("ايمان")
	if query.Get() != "ايمان" || comboBehaviorActive(r) != "إيمان" {
		t.Fatalf("the Arabic comparison did not retain the editor input and highlight its match: query=%q active=%q", query.Get(), comboBehaviorActive(r))
	}
	if _, ok := r.AccessByRole(ui.RoleListItem, "أمل"); ok {
		t.Fatal("an unrelated Arabic result survived the filter")
	}
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	if value.Get() != (ComboboxValue{Value: "iman", Valid: true}) || query.Get() != "إيمان" {
		t.Fatalf("the highlighted match did not commit its original label and identity: value=%+v query=%q", value.Get(), query.Get())
	}
}
