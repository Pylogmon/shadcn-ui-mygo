package control

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"image"
	"slices"
	"strings"
	"testing"
)

func selectionComboInput(t *testing.T, r *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	// PopupInput has both a combobox/dialog trigger and a list-autocomplete
	// combobox editor. Prefer the actual editor while that dialog is open.
	for _, n := range r.AccessAll() {
		if n.Role == ui.RoleComboBox && n.Name == label && n.HasPopup == ui.PopupListBox {
			return n
		}
	}
	n, ok := r.AccessByRole(ui.RoleComboBox, label)
	if !ok {
		t.Fatalf("missing combobox %q: %v", label, r.AccessAll())
	}
	return n
}
func openSelectionCombo(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	n := selectionComboInput(t, r, label)
	r.ClickAt(ui.Point{X: n.Bounds.X + 8, Y: n.Bounds.Y + n.Bounds.H/2})
	r.Frame()
}
func clickComboOption(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	n, ok := r.AccessByRole(ui.RoleListItem, label)
	if !ok {
		t.Fatalf("missing option %q: %v", label, r.AccessAll())
	}
	r.ClickAt(ui.Point{X: n.Bounds.X + n.Bounds.W/2, Y: n.Bounds.Y + n.Bounds.H/2})
	r.Frame()
}
func TestComboboxSelectionSeparatesValueLabelAndQuery(t *testing.T) {
	value := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("")
	changes, inputs := 0, 0
	options := []Option{{Value: "next", Label: "Next.js"}, {Value: "go", Label: "Go"}, {Value: "", Label: "None"}}
	r := tester(func() {
		ComboboxWith(value, q, ComboboxWithProps{Label: "Framework", Options: options, ShowClear: true, OnValueChange: func(v ComboboxValue) { changes++ }, OnInputChange: func(string) { inputs++ }}).Style(style.Width(260))
	})
	openSelectionCombo(t, r, "Framework")
	r.Type("Next")
	if value.Get().Valid || q.Get() != "Next" {
		t.Fatalf("typing committed value or changed query: %+v %q", value.Get(), q.Get())
	}
	for _, n := range r.AccessAll() {
		if n.Role == ui.RoleListItem && n.Focused {
			t.Fatal("default unexpectedly auto-highlighted first item")
		}
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if value.Get().Valid || selectionComboInput(t, r, "Framework").Expanded {
		t.Fatalf("unhighlighted Enter failed to dismiss/reset without selection: %+v %q", value.Get(), q.Get())
	}
	r.Advance(comboMotionDuration)
	r.Frame()
	if q.Get() != "" {
		t.Fatalf("completed Enter exit failed to reset query: %q", q.Get())
	}
	openSelectionCombo(t, r, "Framework")
	r.Type("Next")
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if value.Get() != (ComboboxValue{"next", true}) || q.Get() != "Next.js" || changes != 1 {
		t.Fatalf("selection=%+v query=%q calls=%d", value.Get(), q.Get(), changes)
	}
	if r.HasText("None") {
		t.Fatal("single selection left popup open")
	}
	if selectionComboInput(t, r, "Framework").AutoComplete != ui.AutoCompleteList {
		t.Fatal("missing native list autocomplete")
	}
	click(t, r, "Clear Framework")
	if value.Get().Valid || q.Get() != "" || changes != 2 {
		t.Fatalf("clear=%+v %q calls%d", value.Get(), q.Get(), changes)
	}
	openSelectionCombo(t, r, "Framework")
	clickComboOption(t, r, "None")
	if value.Get() != (ComboboxValue{"", true}) || q.Get() != "None" {
		t.Fatalf("empty identity lost: %+v %q", value.Get(), q.Get())
	}
	old := changes
	value.Set(ComboboxValue{"go", true})
	r.Frame()
	if q.Get() != "Go" || changes != old {
		t.Fatalf("programmatic value=%+v q=%q callbacks=%d", value.Get(), q.Get(), changes)
	}
	r.Frame()
	if changes != old {
		t.Fatal("idle repeated selection callback")
	}
	if inputs == 0 {
		t.Fatal("missing input callback")
	}
}
func TestComboboxKeyboardSkipsDisabledLoopsAndControlsHighlight(t *testing.T) {
	for _, auto := range []bool{false, true} {
		for _, noLoop := range []bool{false, true} {
			t.Run(map[bool]string{false: "manual", true: "auto"}[auto]+map[bool]string{false: "/loop", true: "/no-loop"}[noLoop], func(t *testing.T) {
				value := ui.NewSignal(ComboboxValue{})
				q := ui.NewSignal("")
				r := tester(func() {
					ComboboxWith(value, q, ComboboxWithProps{Label: "Language", AutoHighlight: auto, NoLoop: noLoop, ShowClear: true, Options: []Option{{Value: "off", Label: "Unavailable", Disabled: true}, {Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}})
				})
				openSelectionCombo(t, r, "Language")
				r.Advance(comboMotionDuration)
				r.Frame()
				r.Key(0, ui.KeyDown)
				r.Frame()
				if comboBehaviorActive(r) != "Go" {
					t.Fatal("initial Down did not skip disabled option")
				}
				r.Key(0, ui.KeyUp)
				r.Frame()
				if !auto && !noLoop {
					if !r.Focused("Language") || !selectionComboInput(t, r, "Language").Expanded {
						t.Fatal("manual loop did not pass through native input without closing")
					}
					r.Key(0, ui.KeyUp)
				}
				r.Key(0, ui.KeyEnter)
				r.Frame()
				want := "rust"
				if noLoop {
					want = "go"
				}
				if value.Get() != (ComboboxValue{want, true}) {
					t.Fatalf("selected=%+v want%s", value.Get(), want)
				}
				click(t, r, "Clear Language")
			})
		}
	}
}
func TestComboboxClearAutoHighlightAndDismissal(t *testing.T) {
	value := ui.NewSignal(ComboboxValue{"go", true})
	q := ui.NewSignal("")
	opens := []bool{}
	other := ui.NewSignal("")
	r := tester(func() {
		ComboboxWith(value, q, ComboboxWithProps{Label: "Language", ShowClear: true, AutoHighlight: true, Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}, OnOpenChange: func(v bool) { opens = append(opens, v) }})
		Input(other, InputProps{Label: "Other"})
	})
	openSelectionCombo(t, r, "Language")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("Ru")
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if value.Get().Value != "rust" || q.Get() != "Rust" {
		t.Fatalf("auto selection %+v %q", value.Get(), q.Get())
	}
	openSelectionCombo(t, r, "Language")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("wrong")
	r.Key(0, ui.KeyTab)
	r.Frame()
	if !r.Focused("Other") {
		t.Fatalf("Tab did not reach Other: %+v", r.AccessAll())
	}
	r.Advance(comboMotionDuration)
	r.Frame()
	if q.Get() != "Rust" || value.Get().Value != "rust" {
		t.Fatalf("blur failed restore %+v %q", value.Get(), q.Get())
	}
	openSelectionCombo(t, r, "Language")
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if selectionComboInput(t, r, "Language").Expanded {
		t.Fatal("Escape did not dismiss")
	}
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if value.Get().Valid {
		t.Fatal("closed Escape did not clear selected value")
	}
	if len(opens) < 4 {
		t.Fatalf("open events=%v", opens)
	}
	if writes := r.OwnedWrites(); len(writes) != 0 {
		t.Errorf("combobox wrote signals while building the popup: %v", writes)
	}
}
func TestComboboxCompositionDoesNotChooseOrRemoveChip(t *testing.T) {
	t.Run("single", func(t *testing.T) {
		v := ui.NewSignal(ComboboxValue{})
		q := ui.NewSignal("")
		r := tester(func() {
			ComboboxWith(v, q, ComboboxWithProps{Label: "Language", AutoHighlight: true, Options: []Option{{Value: "zh", Label: "你好"}}})
		})
		openSelectionCombo(t, r, "Language")
		r.Compose("你好", 2)
		r.Key(0, ui.KeyEnter)
		r.Frame()
		if v.Get().Valid {
			t.Fatalf("candidate Enter chose %+v", v.Get())
		}
	})
	t.Run("multiple", func(t *testing.T) {
		v := testSignalValue([]string{"go"})
		q := ui.NewSignal("")
		r := tester(func() {
			MultiComboboxWith(v, q, ComboboxWithProps{Label: "Language", AutoHighlight: true, Options: []Option{{Value: "go", Label: "Go"}, {Value: "zh", Label: "你好"}}})
		})
		openSelectionCombo(t, r, "Language")
		r.Compose("你好", 2)
		r.Key(0, ui.KeyBackspace)
		r.Frame()
		if !slices.Equal(v.Get(), []string{"go"}) {
			t.Fatalf("IME backspace removed %+v", v.Get())
		}
		r.Compose("你好", 2)
		r.Key(0, ui.KeyEnter)
		r.Frame()
		if !slices.Equal(v.Get(), []string{"go"}) {
			t.Fatalf("IME Enter chose %+v", v.Get())
		}
	})
}
func TestMultiComboboxTogglesKeepsVisibleAndSharesChipField(t *testing.T) {
	values := testSignalValue([]string{})
	q := ui.NewSignal("")
	calls := 0
	r := tester(func() {
		MultiComboboxWith(values, q, ComboboxWithProps{Label: "Language", ShowClear: true, Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}, {Value: "off", Label: "Unavailable", Disabled: true}}, OnValuesChange: func(v []string) {
			calls++
			if len(v) > 0 {
				v[0] = "mutated callback"
			}
		}}).Style(style.Width(300))
	})
	openSelectionCombo(t, r, "Language")
	if list, ok := r.AccessByRole(ui.RoleList, "Language options"); !ok || !list.Multiselectable {
		t.Fatal("multiple listbox semantics missing")
	}
	clickComboOption(t, r, "Go")
	if !slices.Equal(values.Get(), []string{"go"}) || calls != 1 {
		t.Fatalf("selected=%v calls=%d", values.Get(), calls)
	}
	n := selectionComboInput(t, r, "Language")
	if !n.Expanded {
		t.Fatal("unfiltered selection closed popup")
	}
	if _, ok := r.AccessByRole(ui.RoleListItem, "Go"); !ok {
		t.Fatal("selected option disappeared")
	}
	clickComboOption(t, r, "Go")
	if len(values.Get()) != 0 || calls != 2 {
		t.Fatalf("toggle=%v calls=%d", values.Get(), calls)
	}
	r.Type("Rust")
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if !slices.Equal(values.Get(), []string{"rust"}) || q.Get() != "" {
		t.Fatalf("filtered selection=%v %q", values.Get(), q.Get())
	}
	if selectionComboInput(t, r, "Language").Expanded {
		t.Fatal("filtered external selection kept popup open")
	}
	chip, ok := r.AccessByRole(ui.RoleButton, "Remove Rust")
	if !ok {
		t.Fatal("missing remove button")
	}
	input := selectionComboInput(t, r, "Language")
	if chip.Bounds.Y > input.Bounds.Y+input.Bounds.H || input.Bounds.Y > chip.Bounds.Y+chip.Bounds.H {
		t.Fatal("chips and input occupy different rows with available room")
	}
	click(t, r, "Clear Language")
	if len(values.Get()) != 0 || q.Get() != "" {
		t.Fatal("clear multiple failed")
	}
}
func TestComboboxPopupSearchAndNativeFocusReturn(t *testing.T) {
	v := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("")
	r := tester(func() {
		ComboboxWith(v, q, ComboboxWithProps{Label: "Country", PopupInput: true, Placeholder: "Choose country", InputPlaceholder: "Find country", Options: []Option{{Value: "us", Label: "United States"}, {Value: "jp", Label: "Japan"}}}).Style(style.Width(260))
	})
	click(t, r, "Country")
	if !r.Focused("Country") {
		t.Fatalf("popup editor not focused: %v", r.AccessAll())
	}
	r.Type("Japan")
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if v.Get() != (ComboboxValue{"jp", true}) || q.Get() != "Japan" {
		t.Fatalf("popup selection %+v %q", v.Get(), q.Get())
	}
	if !r.Focused("Country") {
		t.Fatal("popup did not restore trigger focus")
	}
	if !r.HasText("Japan") {
		t.Fatal("trigger did not show selected label")
	}
	r.Advance(comboMotionDuration)
	r.Frame()
	if q.Get() != "" {
		t.Fatalf("popup query survived completed exit: %q", q.Get())
	}
}

func TestComboboxDynamicOptionsDisabledAndCallbacks(t *testing.T) {
	for _, ancestor := range []bool{false, true} {
		t.Run(map[bool]string{false: "explicit", true: "ancestor"}[ancestor], func(t *testing.T) {
			value := ui.NewSignal(ComboboxValue{"go", true})
			q := ui.NewSignal("")
			disabled := ui.NewSignal(false)
			calls, changed := 0, 0
			options := ui.NewSignalFunc([]Option{{Value: "go", Label: "Go old"}, {Value: "rust", Label: "Rust"}}, slices.Equal)
			r := tester(func() {
				ui.Column().Disabled(func() bool { return ancestor && disabled.Get() }).Children(func() {
					root := ComboboxWith(value, q, ComboboxWithProps{Label: "Language", OptionsSource: options.Get, DisabledSource: disabled.Get, OnValueChange: func(ComboboxValue) { calls++ }})
					root.OnChange(func() {
						changed++
					})
				})
			})
			if q.Get() != "Go old" {
				t.Fatalf("initial label=%q", q.Get())
			}
			next := slices.Clone(options.Peek())
			next[0].Label = "Go new"
			options.Set(next)
			r.Frame()
			if q.Get() != "Go new" || calls != 0 {
				t.Fatalf("async label=%q callback%d", q.Get(), calls)
			}
			openSelectionCombo(t, r, "Language")
			r.Advance(comboMotionDuration)
			r.Frame()
			if comboBehaviorActive(r) != "Go new" {
				t.Fatal("opening did not highlight selected stable identity")
			}
			options.Set(options.Peek()[1:])
			r.Frame()
			r.Key(0, ui.KeyEnter)
			r.Frame()
			if value.Get().Value != "go" || calls != 0 {
				t.Fatalf("removed active chosen=%+v calls%d", value.Get(), calls)
			}
			r.Key(0, ui.KeyDown)
			r.Key(0, ui.KeyEnter)
			r.Frame()
			if value.Get().Value != "rust" || calls != 1 || changed == 0 {
				t.Fatalf("real choice=%+v calls%d changed%d", value.Get(), calls, changed)
			}
			openSelectionCombo(t, r, "Language")
			disabled.Set(true)
			r.Frame()
			for _, n := range r.AccessAll() {
				if n.Role == ui.RoleListItem {
					t.Fatal("disabled combobox retained active AX options")
				}
			}
			r.Key(0, ui.KeyEnter)
			if calls != 1 {
				t.Fatal("disabled choice emitted callback")
			}
		})
	}
}
func TestComboboxLabelOnlyLocaleFilterGroupsAndCustomContent(t *testing.T) {
	v := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("")
	custom := ui.NewSignal(false)
	options := []Option{{Value: "secret", Label: "Café", Group: "Drinks"}, {Separator: true}, {Value: "b", Label: "Tea", Group: "Drinks"}, {Value: "c", Label: "Milk", Group: "Other"}}
	r := tester(func() {
		p := ComboboxWithProps{Label: "Drink", Options: options, Locale: "en", AutoHighlight: true, ItemContent: func(o Option) { ui.Text("Drink: " + optionLabel(o)).Label("Custom " + o.Label) }}
		p.Filter = func(o Option, query string) bool {
			if custom.Get() {
				return strings.Contains(o.Value, query)
			}
			return newComboLabelFilter(query, "en").contains(optionLabel(o))
		}
		ComboboxWith(v, q, p)
	})
	openSelectionCombo(t, r, "Drink")
	if _, ok := r.AccessByRole(ui.RoleGroup, "Drinks"); !ok {
		t.Fatal("named option group missing")
	}
	if _, ok := r.AccessByRole(ui.RoleSeparator, ""); !ok {
		t.Fatal("group separator semantics missing")
	}
	r.Type("cafe")
	if _, ok := r.AccessByRole(ui.RoleListItem, "Café"); !ok {
		t.Fatal("diacritic-insensitive label missing")
	}
	r.Key(0, ui.KeyEnter)
	if v.Get().Value != "secret" || q.Get() != "Café" {
		t.Fatalf("custom option selected wrong %+v %q", v.Get(), q.Get())
	}
	openSelectionCombo(t, r, "Drink")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("secret")
	if _, ok := r.AccessByRole(ui.RoleListItem, "Café"); ok {
		t.Fatal("default searched serialized identity")
	}
	custom.Set(true)
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleListItem, "Café"); !ok {
		t.Fatal("explicit custom filter not applied")
	}
}
func TestMultiComboboxChipKeyboardRTLStableReorderAndLimits(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(map[bool]string{false: "ltr", true: "rtl"}[rtl], func(t *testing.T) {
			values := testSignalValue([]string{"go", "rust"})
			q := ui.NewSignal("")
			hide := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			r := tester(func() {
				c := ui.Current()
				if rtl {
					c.Root().Direction(ui.RightToLeft)
				}
				MultiComboboxWith(values, q, ComboboxWithProps{Label: "Language", HideRemoveSource: hide.Get, DisabledSource: disabled.Get, MaxSelected: 2, Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}, {Value: "swift", Label: "Swift"}}}).Style(style.Width(360))
			})
			openSelectionCombo(t, r, "Language")
			r.Key(0, ui.KeyHome)
			previous, next := ui.KeyLeft, ui.KeyRight
			if rtl {
				previous, next = next, previous
			}
			r.Key(0, previous)
			r.Frame()
			if !r.Focused("Rust") {
				t.Fatalf("previous at caret0 did not focus last chip: %+v", r.AccessAll())
			}
			values.Set([]string{"rust", "go"})
			r.Frame()
			if !r.Focused("Rust") {
				t.Fatal("chip focus changed after stable-value reorder")
			}
			r.Key(0, next)
			r.Frame()
			if !r.Focused("Go") {
				t.Fatal("logical next did not follow reordered chip")
			}
			hide.Set(true)
			r.Frame()
			if r.HasText("Remove Go") {
				t.Fatal("hidden remove button still shown")
			}
			r.Key(0, ui.KeyBackspace)
			r.Frame()
			if !slices.Equal(values.Get(), []string{"rust"}) || !r.Focused("Rust") {
				t.Fatalf("keyboard removal=%v focused=%v", values.Get(), r.AccessAll())
			}
			r.Key(0, ui.KeyEnter)
			r.Frame()
			if !r.Focused("Language") {
				t.Fatal("chip Enter did not return editor")
			}
			r.Key(0, ui.KeyDown)
			r.Key(0, ui.KeyDown)
			r.Key(0, ui.KeyDown)
			r.Key(0, ui.KeyEnter)
			r.Frame()
			if len(values.Get()) > 2 {
				t.Fatal("max selected ignored")
			}
			disabled.Set(true)
			r.Frame()
			old := slices.Clone(values.Get())
			r.Key(0, ui.KeyBackspace)
			if !slices.Equal(values.Get(), old) {
				t.Fatal("disabled removed chip")
			}
		})
	}
}
func TestComboboxPreservesNativeEditorSelectionAndNoKeyLeak(t *testing.T) {
	v := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("draft")
	other := ui.NewSignal("")
	prefix := false
	options := []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}
	r := tester(func() {
		if prefix {
			ui.Text("Inserted sibling")
		}
		ComboboxWith(v, q, ComboboxWithProps{Label: "Language", Options: options})
		Input(other, InputProps{Label: "Other"})
	})
	openSelectionCombo(t, r, "Language")
	r.Key(ui.Cmd, ui.KeyA)
	prefix = true
	options = []Option{options[1], options[0]}
	r.Frame()
	r.Type("replacement")
	if q.Get() != "replacement" {
		t.Fatalf("native selection lost=%q", q.Get())
	}
	r.Key(0, ui.KeyTab)
	r.Frame()
	if !r.Focused("Other") {
		t.Fatal("Tab after open lost following native editor")
	}
	r.Type("outside")
	if other.Get() != "outside" {
		t.Fatal("outside native editor lost focus on popup close")
	}
	r.Key(ui.Shift, ui.KeyTab)
	r.Frame()
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEscape)
	r.Frame()
	r.Key(0, ui.KeyTab)
	r.Frame()
	if !r.Focused("Other") {
		t.Fatal("closed popup leaked Context.Key")
	}
}

func legacyComboClick(t *testing.T, r *ui.Tester) {
	t.Helper()
	n, ok := r.AccessByRole(ui.RoleComboBox, "Language")
	if !ok {
		t.Fatal("missing legacy combo")
	}
	r.ClickAt(ui.Point{X: n.Bounds.X + 8, Y: n.Bounds.Y + 8})
	r.Frame()
}
func TestLegacyComboDisabledCannotChooseKeyboard(t *testing.T) {
	value := ui.NewSignal("")
	r := tester(func() {
		Combobox(value, ComboboxProps{Label: "Language", Options: []Option{{Value: "off", Label: "Unavailable", Disabled: true}, {Value: "go", Label: "Go"}}})
	})
	legacyComboClick(t, r)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if value.Get() == "off" {
		t.Fatal("disabled option selected by native Enter")
	}
	t.Logf("value=%q", value.Get())
}
func TestLegacyMultiDisabledSkippedByKeyboard(t *testing.T) {
	selected := testSignalValue([]string{})
	query := ui.NewSignal("")
	r := tester(func() {
		MultiCombobox(selected, query, MultiComboboxProps{Label: "Language", Options: []Option{{Value: "off", Label: "Unavailable", Disabled: true}, {Value: "go", Label: "Go"}}})
	})
	legacyComboClick(t, r)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if !slices.Equal(selected.Get(), []string{"go"}) {
		t.Fatalf("keyboard did not skip disabled option, selected=%v query=%q", selected.Get(), query.Get())
	}
}
func TestLegacyMultiBackspaceOnlyRemovesChipOutsideIME(t *testing.T) {
	selected := testSignalValue([]string{"go"})
	query := ui.NewSignal("")
	r := tester(func() {
		MultiCombobox(selected, query, MultiComboboxProps{Label: "Language", Options: []Option{{Value: "go", Label: "Go"}, {Value: "zh", Label: "中文"}}})
	})
	legacyComboClick(t, r)
	r.Compose("你好", 2)
	r.Key(0, ui.KeyBackspace)
	r.Frame()
	if !slices.Equal(selected.Get(), []string{"go"}) {
		t.Fatalf("IME backspace removed selected chip: selected=%v query=%q", selected.Get(), query.Get())
	}
}
func TestLegacyMultiFinalTextBackspaceDoesNotRemoveChip(t *testing.T) {
	selected := testSignalValue([]string{"go"})
	query := ui.NewSignal("x")
	r := tester(func() {
		MultiCombobox(selected, query, MultiComboboxProps{Label: "Language", Options: []Option{{Value: "go", Label: "Go"}}})
	})
	legacyComboClick(t, r)
	r.Key(0, ui.KeyEnd)
	r.Key(0, ui.KeyBackspace)
	r.Frame()
	if !slices.Equal(selected.Get(), []string{"go"}) || query.Get() != "" {
		t.Fatalf("text backspace mutated chip or query: selected=%v query=%q", selected.Get(), query.Get())
	}
}
func TestLegacyComboAdvertisesListAutocomplete(t *testing.T) {
	value := ui.NewSignal("")
	r := tester(func() {
		Combobox(value, ComboboxProps{Label: "Language", Options: []Option{{Value: "go", Label: "Go"}}})
	})
	a, _ := r.AccessByRole(ui.RoleComboBox, "Language")
	if a.AutoComplete != ui.AutoCompleteList {
		t.Fatalf("AX autocomplete=%v want list", a.AutoComplete)
	}
}

func TestLegacyComboDisabledWhileOpenCannotChoose(t *testing.T) {
	value := ui.NewSignal("")
	disabled := ui.NewSignal(false)
	r := tester(func() {
		Combobox(value, ComboboxProps{Label: "Language", DisabledSource: disabled.Get, Options: []Option{{Value: "go", Label: "Go"}}})
	})
	legacyComboClick(t, r)
	r.Key(0, ui.KeyDown)
	disabled.Set(true)
	r.Frame()
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if value.Get() != "" {
		t.Fatalf("disabled open combo chose %q", value.Get())
	}
	for _, a := range r.AccessAll() {
		if a.Role == ui.RoleListItem {
			t.Fatalf("disabled combo retained option AX %+v", a)
		}
	}
}
func TestLegacyComboCandidateEnterDoesNotChoose(t *testing.T) {
	value := ui.NewSignal("")
	r := tester(func() {
		Combobox(value, ComboboxProps{Label: "Language", Options: []Option{{Value: "zh", Label: "你好"}}})
	})
	legacyComboClick(t, r)
	r.Compose("你好", 2)
	r.Key(0, ui.KeyEnter)
	if value.Get() != "" {
		t.Fatalf("candidate Enter changed the committed value: %q", value.Get())
	}
	r.Type("你好")
	if value.Get() != "你好" {
		t.Fatalf("native text commit did not retain the free-text value: %q", value.Get())
	}
}
func TestLegacyMultiRemoveFocusSurvivesReorder(t *testing.T) {
	selected := testSignalValue([]string{"go", "rust"})
	query := ui.NewSignal("")
	r := tester(func() {
		MultiCombobox(selected, query, MultiComboboxProps{Label: "Language", Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}})
	})
	r.Key(0, ui.KeyTab)
	r.Frame()
	if !r.Focused("Remove Go") {
		t.Fatalf("initial Tab did not focus Remove Go: AX=%+v", r.AccessAll())
	}
	selected.Set([]string{"rust", "go"})
	r.Frame()
	if !r.Focused("Remove Go") {
		t.Fatalf("keyed chip focus moved on reorder: AX=%+v", r.AccessAll())
	}
}
func TestLegacyComboChoiceReportsChanged(t *testing.T) {
	value := ui.NewSignal("")
	changes := 0
	r := tester(func() {
		Combobox(value, ComboboxProps{Label: "Language", Options: []Option{{Value: "go", Label: "Go"}}}).OnChange(func() {
			changes++
		})
	})
	legacyComboClick(t, r)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if value.Get() != "go" || changes != 1 {
		t.Fatalf("choice value=%q Changed count=%d", value.Get(), changes)
	}
}

func TestLegacyComboOpenThenDisableRejectsPointerChoice(t *testing.T) {
	value := ui.NewSignal("")
	disabled := ui.NewSignal(false)
	r := tester(func() {
		Combobox(value, ComboboxProps{Label: "Language", DisabledSource: disabled.Get, Options: []Option{{Value: "go", Label: "Go"}}})
	})
	legacyComboClick(t, r)
	disabled.Set(true)
	r.Frame()
	if a, ok := r.AccessByRole(ui.RoleListItem, "Go"); ok {
		r.ClickAt(ui.Point{X: a.Bounds.X + 8, Y: a.Bounds.Y + 8})
		r.Frame()
	}
	if value.Get() != "" {
		t.Fatalf("disabled combo accepted popup pointer choice %q", value.Get())
	}
}
func TestLegacyMultiCandidateEnterDoesNotAddChip(t *testing.T) {
	selected := testSignalValue([]string{"go"})
	query := ui.NewSignal("")
	r := tester(func() {
		MultiCombobox(selected, query, MultiComboboxProps{Label: "Language", Options: []Option{{Value: "go", Label: "Go"}, {Value: "zh", Label: "你好"}}})
	})
	legacyComboClick(t, r)
	r.Compose("你好", 2)
	r.Key(0, ui.KeyEnter)
	if !slices.Equal(selected.Get(), []string{"go"}) || query.Get() != "" {
		t.Fatalf("candidate Enter changed the committed selection or query: selected=%v query=%q", selected.Get(), query.Get())
	}
	r.Type("你好")
	if !slices.Equal(selected.Get(), []string{"go"}) || query.Get() != "你好" {
		t.Fatalf("native text commit changed the selection or lost the query: selected=%v query=%q", selected.Get(), query.Get())
	}
}

func TestComboboxNativeSizeBoundsAndTextScale(t *testing.T) {
	for _, tc := range []struct {
		name   string
		size   Size
		height float32
	}{{"default", DefaultSize, 36}, {"small", Small, 32}, {"extra-small", ExtraSmall, 24}, {"large", Large, 40}} {
		t.Run(tc.name, func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{})
			q := ui.NewSignal("")
			var handle ui.Element
			var bounds ui.Rect
			r := tester(func() {
				ComboboxWith(v, q, ComboboxWithProps{Label: "Language", Size: tc.size, Options: []Option{{Value: "go", Label: "Go"}}}).Ref(&handle).Style(style.Width(240)).Draw(func(_ *ui.Painter, r ui.Rect) { bounds = r })
			})
			if box := bounds; box.H != tc.height {
				t.Fatalf("native size %s height=%v want%v", tc.name, box.H, tc.height)
			}
			input := selectionComboInput(t, r, "Language")
			if input.Bounds.Y < bounds.Y || input.Bounds.Y+input.Bounds.H > bounds.Y+bounds.H {
				t.Fatal("native editor clipped outside trigger")
			}
		})
	}
	v := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("")
	var handle ui.Element
	var bounds ui.Rect
	r := tester(func() {
		ComboboxWith(v, q, ComboboxWithProps{Label: "Language", Size: ExtraSmall, Options: []Option{{Value: "go", Label: "Go"}}}).Ref(&handle).Style(style.Width(220)).Draw(func(_ *ui.Painter, r ui.Rect) { bounds = r })
	})
	preferences := ui.Preferences{}
	preferences.TextScale = 2
	r.SetPreferences(preferences)
	r.Frame()
	if bounds.H < 34 {
		t.Fatalf("native scaled text clipped by XS height: %v", bounds)
	}
}
func TestComboboxFieldAndInputGroupKeepNativeTargetAndFocusRing(t *testing.T) {
	v := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("")
	var handle ui.Element
	r := tester(func() {
		Field(FieldProps{Label: "Language field", Error: "Choose language", Description: "Select one"}, func() ui.Element {
			return InputGroup(InputGroupProps{Prefix: "Code"}, func() ui.Element {
				return ComboboxWith(v, q, ComboboxWithProps{Options: []Option{{Value: "go", Label: "Go"}}}).Ref(&handle)
			})
		})
	})
	input := selectionComboInput(t, r, "Language field")
	if !input.Invalid || !slices.Contains(input.ErrorMessage, "Choose language") || !slices.Contains(input.DescribedBy, "Select one") {
		t.Fatalf("Field did not name/describe/error native editor: %+v", input)
	}
	r.Key(0, ui.KeyTab)
	r.Type("Go")
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if v.Get() != (ComboboxValue{"go", true}) {
		t.Fatalf("InputGroup native keyboard chose %+v", v.Get())
	}
	q.Set("")
	v.Set(ComboboxValue{})
	var outer ui.Element
	var outerBounds ui.Rect
	r = tester(func() {
		ComboboxWith(v, q, ComboboxWithProps{Label: "Plain", Options: []Option{{Value: "go", Label: "Go"}}}).Ref(&outer).Style(style.Width(240)).Draw(func(_ *ui.Painter, r ui.Rect) { outerBounds = r })
	})
	box := outerBounds
	p := r.Image().RGBAAt(int(box.X)-2, int(box.Y+box.H/2))
	r.Key(0, ui.KeyTab)
	r.Frame()
	focused := r.Image().RGBAAt(int(box.X)-2, int(box.Y+box.H/2))
	if p == focused {
		t.Fatal("keyboard focus did not draw outer input-group ring")
	}
}
func TestComboboxPopupSearchTabOrderAndEscapeReturn(t *testing.T) {
	for _, mode := range []string{"closed", "open", "typed"} {
		t.Run(mode, func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{"go", true})
			q := ui.NewSignal("")
			before, after := ui.NewSignal(""), ui.NewSignal("")
			r := tester(func() {
				Input(before, InputProps{Label: "Before"})
				ComboboxWith(v, q, ComboboxWithProps{Label: "Language", PopupInput: true, Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}})
				Input(after, InputProps{Label: "After"})
			})
			click(t, r, "Language")
			if mode == "closed" {
				r.Key(0, ui.KeyEscape)
				r.Frame()
				if !r.Focused("Language") {
					t.Fatal("Escape did not return popup trigger focus")
				}
			} else if mode == "typed" {
				r.Type("wrong")
			}
			r.Key(0, ui.KeyTab)
			r.Frame()
			if !r.Focused("After") {
				t.Fatalf("popup-input %s Tab did not follow anchor order: %+v", mode, r.AccessAll())
			}
			r.Type("next")
			if after.Get() != "next" {
				t.Fatal("native next editor lost focus")
			}
		})
	}
}

func TestComboboxPopupClearAndMultipleSelectedSummary(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		t.Run(map[bool]string{false: "single", true: "multiple"}[multiple], func(t *testing.T) {
			single := ui.NewSignal(ComboboxValue{"go", true})
			values := testSignalValue([]string{"go", "rust"})
			q := ui.NewSignal("")
			calls := 0
			r := tester(func() {
				p := ComboboxWithProps{Label: "Language", PopupInput: true, ShowClear: true, Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}, OnValueChange: func(ComboboxValue) { calls++ }, OnValuesChange: func([]string) { calls++ }}
				if multiple {
					MultiComboboxWith(values, q, p)
				} else {
					ComboboxWith(single, q, p)
				}
			})
			if multiple && !r.HasText("Go, Rust") {
				t.Fatal("popup multi trigger did not summarize selected labels")
			}
			click(t, r, "Language")
			click(t, r, "Clear Language")
			r.Frame()
			if (multiple && len(values.Get()) != 0) || (!multiple && single.Get().Valid) || q.Get() != "" || calls != 1 {
				t.Fatalf("popup clear single=%+v multi=%v q=%q calls=%d", single.Get(), values.Get(), q.Get(), calls)
			}
			if !r.Focused("Language") {
				t.Fatal("popup clear moved focus away from native search")
			}
		})
	}
}

func TestComboboxPopupButtonGroupMatchesJoinedNativeButtonGeometryAndPixels(t *testing.T) {
	for _, last := range []bool{false, true} {
		t.Run(map[bool]string{false: "first", true: "last"}[last], func(t *testing.T) {
			render := func(combo bool) (*ui.Tester, ui.Rect) {
				value := ui.NewSignal(ComboboxValue{})
				query := ui.NewSignal("")
				var outer ui.Rect
				r := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Style(style.Padding(20)).Children(func() {
						ButtonGroup(func() {
							before := func() { Button("Before", ButtonProps{Variant: Outline}).Style(style.Width(80)) }
							choice := func() {
								var root ui.Element
								if combo {
									root = ComboboxWith(value, query, ComboboxWithProps{Label: "Choice", Placeholder: "Pick", PopupInput: true})
								} else {
									root = Button("Pick", ButtonProps{Variant: Outline, Label: "Choice"})
								}
								root.Style(style.Width(180)).Draw(func(_ *ui.Painter, r ui.Rect) { outer = r })
							}
							if last {
								before()
								choice()
							} else {
								choice()
								before()
							}
						}).Style(style.Width(259))
					})
				}, 320, 100)
				return r, outer
			}
			candidate, outer := render(true)
			reference, wantOuter := render(false)
			got, ok := candidate.AccessByRole(ui.RoleComboBox, "Choice")
			if !ok {
				t.Fatal("missing popup button")
			}
			if got.HasPopup != ui.PopupDialog {
				t.Fatal("popup native button lacks combobox/dialog semantics")
			}
			want, ok := reference.AccessByRole(ui.RoleButton, "Choice")
			if !ok {
				t.Fatal("missing joined native reference")
			}
			if got.Bounds != want.Bounds || outer != wantOuter {
				t.Fatalf("joined trigger=%+v root=%+v; reference trigger=%+v root=%+v", got.Bounds, outer, want.Bounds, wantOuter)
			}
			if strings.Count(strings.Join(candidate.Texts(), "\n"), "Pick") != 1 {
				t.Fatalf("popup trigger rendered its label more than once: %v", candidate.Texts())
			}
			a, b := candidate.Image(), reference.Image()
			x0, y0, w, h := int(want.Bounds.X), int(want.Bounds.Y), int(want.Bounds.W), int(want.Bounds.H)
			for y := 0; y < 10; y++ {
				for x := 0; x < 10; x++ {
					for _, p := range []image.Point{{x0 + x, y0 + y}, {x0 + w - 1 - x, y0 + y}, {x0 + x, y0 + h - 1 - y}, {x0 + w - 1 - x, y0 + h - 1 - y}} {
						if a.RGBAAt(p.X, p.Y) != b.RGBAAt(p.X, p.Y) {
							t.Fatalf("joined border/corner pixel %v differs from ordinary native outlined button", p)
						}
					}
				}
			}
		})
	}
}

func TestComboboxUnhighlightedEnterDismissesAndPreservesNativeSubmission(t *testing.T) {
	for _, tc := range []struct {
		name     string
		selected ComboboxValue
		typed    string
		want     string
	}{{"matching-unselected", ComboboxValue{}, "Go", ""}, {"unmatched-unselected", ComboboxValue{}, "not found", ""}, {"restore-selected-label", ComboboxValue{"go", true}, "Rust", "Go language"}} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(tc.selected)
			query := ui.NewSignal("")
			calls, submits := 0, 0
			r := tester(func() {
				ComboboxWith(value, query, ComboboxWithProps{Label: "Language", Options: []Option{{Value: "go", Label: "Go language"}, {Value: "rust", Label: "Rust language"}}, OnValueChange: func(ComboboxValue) { calls++ }, OnSubmit: func() { submits++ }})
			})
			openSelectionCombo(t, r, "Language")
			r.Key(ui.Cmd, ui.KeyA)
			r.Type(tc.typed)
			if value.Get() != tc.selected || query.Get() != tc.typed || calls != 0 {
				t.Fatalf("typing changed selected value: %+v q=%q calls%d", value.Get(), query.Get(), calls)
			}
			for _, n := range r.AccessAll() {
				if n.Role == ui.RoleListItem && n.Focused {
					t.Fatal("default unexpectedly highlighted an option")
				}
			}
			r.Key(0, ui.KeyEnter)
			r.Frame()
			if selectionComboInput(t, r, "Language").Expanded || value.Get() != tc.selected || calls != 0 {
				t.Fatalf("unhighlighted Enter selected=%+v q=%q want=%q calls%d", value.Get(), query.Get(), tc.want, calls)
			}
			if submits != 1 {
				t.Fatalf("native Enter submission count=%d want1", submits)
			}
			r.Advance(comboMotionDuration)
			r.Frame()
			if query.Get() != tc.want || value.Get() != tc.selected || calls != 0 {
				t.Fatalf("completed Enter exit selected=%+v query=%q want=%q calls%d", value.Get(), query.Get(), tc.want, calls)
			}
		})
	}
	t.Run("multiple", func(t *testing.T) {
		values := testSignalValue([]string{"go"})
		query := ui.NewSignal("")
		submits := 0
		r := tester(func() {
			MultiComboboxWith(values, query, ComboboxWithProps{Label: "Language", Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}, OnSubmit: func() { submits++ }})
		})
		openSelectionCombo(t, r, "Language")
		r.Type("Rust")
		r.Key(0, ui.KeyEnter)
		r.Frame()
		if !slices.Equal(values.Get(), []string{"go"}) || query.Get() != "" || selectionComboInput(t, r, "Language").Expanded || submits != 1 {
			t.Fatalf("unhighlighted multiple Enter values=%v query=%q submits=%d", values.Get(), query.Get(), submits)
		}
	})
	t.Run("highlighted Enter is a choice rather than a submission", func(t *testing.T) {
		value, query := ui.NewSignal(ComboboxValue{}), ui.NewSignal("")
		submits := 0
		r := tester(func() {
			ComboboxWith(value, query, ComboboxWithProps{
				Label: "Language", Options: []Option{{Value: "go", Label: "Go"}}, OnSubmit: func() { submits++ },
			})
		})
		openSelectionCombo(t, r, "Language")
		r.Key(0, ui.KeyDown)
		r.Key(0, ui.KeyEnter)
		if value.Get() != (ComboboxValue{"go", true}) || query.Get() != "Go" || selectionComboInput(t, r, "Language").Expanded || submits != 0 {
			t.Fatalf("highlighted Enter: value=%+v query=%q submits=%d", value.Get(), query.Get(), submits)
		}
	})
	t.Run("canceled dismissal still submits once", func(t *testing.T) {
		state := NewComboboxState(ComboboxState[string]{})
		closes, submits := 0, 0
		r := tester(func() {
			ComboboxRoot(state, ComboboxRootProps[string]{Items: []string{"Go"}, Adapter: ComboboxStringAdapter(),
				OnOpenChange: func(open bool, change *ComboboxChange) {
					if !open {
						closes++
						change.Cancel()
					}
				},
			}, func(b *ComboboxScope[string]) {
				b.Input(ComboboxInputProps{Label: "Language"}).TextInput.OnSubmit(func() { submits++ })
				b.Content(ComboboxContentProps{}, func() {
					b.List(ComboboxListProps{}, func() { b.Item("Go", ComboboxItemProps{}, nil) })
				})
			})
		})
		openSelectionCombo(t, r, "Language")
		r.Key(0, ui.KeyEnter)
		if !state.Peek().Open || state.Peek().Value.Valid || closes != 1 || submits != 1 {
			t.Fatalf("vetoed dismissal: state=%+v close requests=%d submits=%d", state, closes, submits)
		}
	})
	t.Run("composition", func(t *testing.T) {
		value := ui.NewSignal(ComboboxValue{})
		query := ui.NewSignal("")
		r := tester(func() {
			ComboboxWith(value, query, ComboboxWithProps{Label: "Language", Options: []Option{{Value: "zh", Label: "你好"}}})
		})
		openSelectionCombo(t, r, "Language")
		r.Compose("你好", 2)
		r.Key(0, ui.KeyEnter)
		r.Frame()
		if value.Get().Valid || query.Get() != "" || !selectionComboInput(t, r, "Language").Expanded {
			t.Fatalf("IME candidate Enter changed committed state or dismissed popup: %+v %q", value.Get(), query.Get())
		}
		// MyGo forwards composing keys to the IME. Type delivers its committed text.
		r.Type("你好")
		if value.Get().Valid || query.Get() != "你好" || !selectionComboInput(t, r, "Language").Expanded {
			t.Fatalf("IME commit changed choice or dismissed popup: %+v %q", value.Get(), query.Get())
		}
		r.Key(0, ui.KeyEnter)
		r.Frame()
		if value.Get().Valid || selectionComboInput(t, r, "Language").Expanded {
			t.Fatalf("normal second Enter failed unhighlighted dismissal: %+v %q", value.Get(), query.Get())
		}
		r.Advance(comboMotionDuration)
		r.Frame()
		if query.Get() != "" {
			t.Fatalf("completed IME dismissal did not reset query: %q", query.Get())
		}
	})
}
