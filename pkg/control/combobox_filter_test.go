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
	selected, query := ComboboxValue{}, ""
	multiple, multiQuery := []string{}, ""
	locale := "de"
	r := tester(func(c *ui.Context) {
		ComboboxWith(c, &selected, &query, ComboboxWithProps{Label: "Localized search", Locale: locale, Options: []Option{{Value: "sharp", Label: "Straße"}, {Value: "ascii", Label: "Strassek"}, {Value: "punct", Label: "co-op"}, {Value: "zero", Label: "..."}}})
		MultiComboboxWith(c, &multiple, &multiQuery, ComboboxWithProps{Label: "Languages", AutoHighlight: true, Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}})
	})
	openSelectionCombo(t, r, "Localized search")
	r.Type("strasse")
	r.Frame()
	if query != "strasse" {
		t.Fatal("filtering changed the actual editor's raw query")
	}
	if _, ok := r.AccessByRole(ui.RoleOption, "Straße"); ok {
		t.Error("the source's fixed UTF-16 query window was widened to match Straße")
	}
	if _, ok := r.AccessByRole(ui.RoleOption, "Strassek"); !ok {
		t.Fatal("missing same-length native query result")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	if selected != (ComboboxValue{Value: "ascii", Valid: true}) || query != "Strassek" {
		t.Errorf("native keyboard chose a different serialized value: %+v / %q", selected, query)
	}
	locale = "en"
	openSelectionCombo(t, r, "Localized search")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("coop!")
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleOption, "co-op"); !ok {
		t.Error("ignorePunctuation did not affect the actual native result collection")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	if selected != (ComboboxValue{Value: "punct", Valid: true}) || query != "co-op" {
		t.Errorf("punctuation match did not commit its native option: %+v / %q", selected, query)
	}
	openSelectionCombo(t, r, "Localized search")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("---")
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleOption, "..."); !ok {
		t.Error("same-length collation-empty query did not retain its native result")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	if selected != (ComboboxValue{Value: "zero", Valid: true}) || query != "..." {
		t.Errorf("collation-empty query did not select its native option: %+v / %q", selected, query)
	}
	openSelectionCombo(t, r, "Languages")
	r.Type("\uFEFF")
	r.Frame()
	if multiQuery != "\uFEFF" {
		t.Fatal("the native editor did not retain the raw BOM query")
	}
	if active := comboBehaviorActive(r); active != "" {
		t.Errorf("ECMAScript-trimmed empty query auto-highlighted %q", active)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if !slices.Equal(multiple, []string{"go"}) || !selectionComboInput(t, r, "Languages").Expanded {
		t.Errorf("trimmed blank multi-query lost source selection/open policy: %v expanded=%v", multiple, selectionComboInput(t, r, "Languages").Expanded)
	}
}

func TestComboboxLocalizedArabicSearchCommitsNativeOption(t *testing.T) {
	value := ComboboxValue{}
	query := ""
	r := tester(func(c *ui.Context) {
		ComboboxWith(c, &value, &query, ComboboxWithProps{Label: "Arabic search", Locale: "ar", AutoHighlight: true, Options: []Option{
			{Value: "iman", Label: "إيمان"}, {Value: "amal", Label: "أمل"},
		}})
	})
	openSelectionCombo(t, r, "Arabic search")
	r.Type("ايمان")
	if query != "ايمان" || comboBehaviorActive(r) != "إيمان" {
		t.Fatalf("the Arabic comparison did not retain the editor input and highlight its match: query=%q active=%q", query, comboBehaviorActive(r))
	}
	if _, ok := r.AccessByRole(ui.RoleOption, "أمل"); ok {
		t.Fatal("an unrelated Arabic result survived the filter")
	}
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	if value != (ComboboxValue{Value: "iman", Valid: true}) || query != "إيمان" {
		t.Fatalf("the highlighted match did not commit its original label and identity: value=%+v query=%q", value, query)
	}
}
