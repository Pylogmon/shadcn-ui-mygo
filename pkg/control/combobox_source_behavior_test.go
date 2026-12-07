package control

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func comboBehaviorOpen(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	for _, n := range r.AccessAll() {
		if n.Name == label && (n.Role == ui.RoleComboBox || n.Role == ui.RoleButton) {
			r.ClickAt(ui.Point{X: n.Bounds.X + 8, Y: n.Bounds.Y + n.Bounds.H/2})
			r.Advance(120 * time.Millisecond)
			r.Frame()
			return
		}
	}
	t.Fatalf("missing native trigger/editor %q", label)
}

func comboBehaviorActive(r *ui.Tester) string {
	for _, n := range r.AccessAll() {
		if n.Role == ui.RoleListItem && n.Focused {
			return n.Name
		}
	}
	return ""
}

func TestComboboxSourceExternalEmptyInputClearsOnlySingle(t *testing.T) {
	for _, mode := range []string{"single", "popup", "multiple", "readonly", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{"go", true})
			values := testSignalValue([]string{"go"})
			q := ui.NewSignal("")
			changes := 0
			r := tester(func() {
				p := ComboboxWithProps{Label: "Source", PopupInput: mode == "popup", ReadOnly: mode == "readonly", Disabled: mode == "disabled", Options: []Option{{Value: "go", Label: "Go"}}, OnValueChange: func(ComboboxValue) { changes++ }, OnValuesChange: func([]string) { changes++ }}
				if mode == "multiple" {
					MultiComboboxWith(values, q, p)
				} else {
					ComboboxWith(v, q, p)
				}
			})
			comboBehaviorOpen(t, r, "Source")
			if mode == "multiple" {
				r.Type("x")
			}
			r.Key(ui.Cmd, ui.KeyA)
			r.Key(0, ui.KeyBackspace)
			r.Frame()
			if mode == "single" {
				if v.Get().Valid || q.Get() != "" || changes != 1 {
					t.Fatalf("empty native edit value=%+v query=%q calls=%d", v.Get(), q.Get(), changes)
				}
			} else if !v.Get().Valid || !slices.Equal(values.Get(), []string{"go"}) || changes != 0 {
				t.Fatalf("%s empty edit mutated selection %+v/%v calls%d", mode, v.Get(), values.Get(), changes)
			}
		})
	}
}

func TestComboboxSourceDefaultTrimAndCustomRawFilter(t *testing.T) {
	for _, custom := range []bool{false, true} {
		t.Run(map[bool]string{false: "default-trim", true: "custom-raw"}[custom], func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{})
			q := ui.NewSignal("")
			received := ""
			r := tester(func() {
				p := ComboboxWithProps{Label: "Source", Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}}
				if custom {
					p.Filter = func(o Option, raw string) bool { received = raw; return o.Value == "go" }
				}
				ComboboxWith(v, q, p)
			})
			comboBehaviorOpen(t, r, "Source")
			r.Type("  Go  ")
			r.Frame()
			if _, ok := r.AccessByRole(ui.RoleListItem, "Go"); !ok {
				t.Fatalf("whitespace query did not retain Go: %q", q.Get())
			}
			if q.Get() != "  Go  " || custom && received != q.Get() {
				t.Fatalf("query was normalized in editor/custom callback: q=%q callback=%q", q.Get(), received)
			}
		})
	}
}

func TestComboboxSourceCompositionKeepsCommittedResultsAndEvents(t *testing.T) {
	for _, popup := range []bool{false, true} {
		t.Run(map[bool]string{false: "external", true: "popup"}[popup], func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{"go", true})
			q := ui.NewSignal("")
			inputs, changes := 0, 0
			r := tester(func() {
				ComboboxWith(v, q, ComboboxWithProps{Label: "Source", PopupInput: popup, AutoHighlight: true, Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}, OnInputChange: func(string) { inputs++ }, OnValueChange: func(ComboboxValue) { changes++ }})
			})
			comboBehaviorOpen(t, r, "Source")
			r.Key(ui.Cmd, ui.KeyA)
			r.Compose("Ru", 2)
			r.Frame()
			if _, ok := r.AccessByRole(ui.RoleListItem, "Go"); !ok {
				t.Fatal("preedit prematurely filtered committed list")
			}
			if _, ok := r.AccessByRole(ui.RoleStatus, "No items found."); ok {
				t.Fatal("preedit prematurely displayed empty state")
			}
			if inputs != 0 || changes != 0 || v.Get() != (ComboboxValue{"go", true}) {
				t.Fatalf("preedit published events/value: inputs%d changes%d value%+v", inputs, changes, v.Get())
			}
			r.Type("Rust")
			r.Frame()
			if q.Get() != "Rust" || inputs != 1 || changes != 0 {
				t.Fatalf("composition commit query=%q inputCalls%d valueCalls%d", q.Get(), inputs, changes)
			}
			if _, ok := r.AccessByRole(ui.RoleListItem, "Go"); ok {
				t.Fatal("commit did not update filtered results")
			}
			if _, ok := r.AccessByRole(ui.RoleListItem, "Rust"); !ok {
				t.Fatal("commit lost matching option")
			}
		})
	}
}

func TestComboboxSourceLoopIncludesInputOnlyInManualMode(t *testing.T) {
	for _, auto := range []bool{false, true} {
		for _, noLoop := range []bool{false, true} {
			t.Run(map[bool]string{false: "manual", true: "auto"}[auto]+map[bool]string{false: "/loop", true: "/no-loop"}[noLoop], func(t *testing.T) {
				v := ui.NewSignal(ComboboxValue{})
				q := ui.NewSignal("")
				r := tester(func() {
					ComboboxWith(v, q, ComboboxWithProps{Label: "Source", AutoHighlight: auto, NoLoop: noLoop, Options: []Option{{Value: "off", Label: "Unavailable", Disabled: true}, {Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}})
				})
				comboBehaviorOpen(t, r, "Source")
				if got := comboBehaviorActive(r); got != "" {
					t.Fatalf("pointer open unselected active=%q", got)
				}
				want := []string{"Alpha", "Beta", "", "Alpha"}
				if auto {
					want = []string{"Alpha", "Beta", "Alpha", "Beta"}
				}
				if noLoop {
					want = []string{"Alpha", "Beta", "Beta", "Beta"}
				}
				for i, label := range want {
					r.Key(0, ui.KeyDown)
					r.Frame()
					if got := comboBehaviorActive(r); got != label {
						t.Fatalf("Down%d active=%q want%q", i+1, got, label)
					}
				}
			})
		}
	}
}

func TestComboboxResolvesPendingEditorKeysAgainstCurrentInput(t *testing.T) {
	for _, tc := range []struct {
		name, queryAtKey, wantQuery, wantHighlight string
		keys                                       []ui.Key
		wantOpen, grid                             bool
	}{
		{name: "Escape after editing", queryAtKey: "Ru", wantQuery: "Go", keys: []ui.Key{ui.KeyEscape}},
		{name: "edit after Escape", queryAtKey: "Go", wantQuery: "Ru", keys: []ui.Key{ui.KeyEscape}, wantOpen: true},
		{name: "two downward moves", queryAtKey: "Ru", wantQuery: "Ru", wantHighlight: "Run", keys: []ui.Key{ui.KeyDown, ui.KeyDown}, wantOpen: true},
		{name: "up from filtered input", queryAtKey: "Ru", wantQuery: "Ru", wantHighlight: "Run", keys: []ui.Key{ui.KeyUp}, wantOpen: true},
		{name: "two grid row moves", queryAtKey: "Ru", wantQuery: "Ru", wantHighlight: "Run", keys: []ui.Key{ui.KeyDown, ui.KeyDown}, wantOpen: true, grid: true},
		{name: "edit after navigation", queryAtKey: "Go", wantQuery: "Ru", keys: []ui.Key{ui.KeyDown}, wantOpen: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ComboboxSelection[string]{Value: "Go", Valid: true}
			state := NewComboboxState(ComboboxState[string]{Value: selected, Query: "Go"})
			var openChanges []bool
			adapter := ComboboxStringAdapter()
			adapter.Disabled = func(value string) bool { return value == "Rust" }
			r := tester(func() {
				ComboboxRoot(state, ComboboxRootProps[string]{
					Items: []string{"Go", "Rust", "Ruby", "Run"}, Adapter: adapter, Grid: tc.grid,
					OnOpenChange: func(open bool, _ *ComboboxChange) { openChanges = append(openChanges, open) },
				}, func(b *ComboboxScope[string]) {
					b.Input(ComboboxInputProps{Label: "Language"})
					b.Content(ComboboxContentProps{}, func() {
						b.List(ComboboxListProps{}, func() {
							b.Collection(func(value string, index int) {
								if tc.grid {
									b.Row(index, func() { b.Item(value, ComboboxItemProps{}, nil) })
								} else {
									b.Item(value, ComboboxItemProps{}, nil)
								}
							})
						})
					})
				})
			})
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			comboBehaviorOpen(t, r, "Language")
			r.Key(ui.Cmd, ui.KeyA)
			openChanges = nil
			if tc.queryAtKey == "Ru" {
				r.Type("Ru")
			}
			for _, key := range tc.keys {
				r.Key(0, key)
			}
			if tc.queryAtKey != "Ru" {
				r.Type("Ru")
			}
			r.Frame()
			highlight := ""
			for _, n := range r.AccessAll() {
				if n.Focused && (n.Role == ui.RoleListItem || n.Role == ui.RoleCell) {
					highlight = n.Name
				}
			}
			if state.Peek().Open != tc.wantOpen || state.Peek().Query != tc.wantQuery || state.Peek().Value != selected || highlight != tc.wantHighlight {
				t.Fatalf("state=%+v highlight=%q, want open=%t query=%q highlight=%q", state, highlight, tc.wantOpen, tc.wantQuery, tc.wantHighlight)
			}
			var expected []bool
			if tc.name == "edit after Escape" {
				expected = []bool{false, true}
			} else if !tc.wantOpen {
				expected = []bool{false}
			}
			if !slices.Equal(openChanges, expected) {
				t.Fatalf("the visibility changed unexpectedly: %v, want %v", openChanges, expected)
			}
		})
	}
}

func TestComboboxSourceOpensAtSelectedValueAndReveals(t *testing.T) {
	for _, openBy := range []string{"pointer", "down", "up"} {
		t.Run(openBy, func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{"item-29", true})
			q := ui.NewSignal("")
			options := make([]Option, 30)
			for i := range options {
				options[i] = Option{Value: "item-" + strings.Repeat("x", i)}
			}
			options[29] = Option{Value: "item-29", Label: "Selected last"}
			r := tester(func() {
				ComboboxWith(v, q, ComboboxWithProps{Label: "Source", MaxHeight: 150, Options: options})
			})
			if openBy == "pointer" {
				comboBehaviorOpen(t, r, "Source")
			} else {
				n := selectionComboInput(t, r, "Source")
				r.ClickAt(ui.Point{X: n.Bounds.X + 8, Y: n.Bounds.Y + n.Bounds.H/2})
				r.Key(0, ui.KeyEscape)
				r.Advance(120 * time.Millisecond)
				key := ui.KeyDown
				if openBy == "up" {
					key = ui.KeyUp
				}
				r.Key(0, key)
				r.Advance(120 * time.Millisecond)
				r.Frame()
			}
			if got := comboBehaviorActive(r); got != "Selected last" {
				t.Fatalf("%s open active=%q", openBy, got)
			}
			n, ok := r.AccessByRole(ui.RoleListItem, "Selected last")
			list, _ := r.AccessByRole(ui.RoleList, "Source options")
			if !ok || n.Offscreen || n.Bounds.Y < list.Bounds.Y || n.Bounds.Y+n.Bounds.H > list.Bounds.Y+list.Bounds.H+.1 {
				t.Fatalf("selected option not revealed: %+v list%+v", n, list)
			}
		})
	}
}

func TestComboboxSourcePointerLeaveResetsOnlyPointerHighlight(t *testing.T) {
	for _, auto := range []bool{false, true} {
		t.Run(map[bool]string{false: "manual", true: "auto"}[auto], func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{})
			q := ui.NewSignal("")
			r := tester(func() {
				ComboboxWith(v, q, ComboboxWithProps{Label: "Source", AutoHighlight: auto, Options: []Option{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}})
			})
			comboBehaviorOpen(t, r, "Source")
			b, _ := r.AccessByRole(ui.RoleListItem, "Beta")
			r.MoveTo(ui.Point{X: b.Bounds.X + 12, Y: b.Bounds.Y + b.Bounds.H/2})
			r.Frame()
			if comboBehaviorActive(r) != "Beta" {
				t.Fatal("pointer did not highlight Beta")
			}
			r.MoveTo(ui.Point{X: 390, Y: 340})
			r.Frame()
			if got := comboBehaviorActive(r); got != "" {
				t.Fatalf("pointer leave retained %q", got)
			}
			r.Key(0, ui.KeyDown)
			r.Frame()
			r.MoveTo(ui.Point{X: 389, Y: 340})
			r.Frame()
			if comboBehaviorActive(r) != "Alpha" {
				t.Fatal("outside pointer movement cleared keyboard highlight")
			}
		})
	}
}

func TestComboboxSourceChipPrintableKeysUseNativeEditor(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods ui.Modifiers
		key  ui.Key
		text string
	}{{"digit", 0, ui.Key1, "1"}, {"symbol", ui.Shift, ui.Key1, "!"}, {"punctuation", 0, ui.KeySlash, "/"}, {"unicode", 0, ui.KeyUnknown, "中"}} {
		t.Run(tc.name, func(t *testing.T) {
			values := testSignalValue([]string{"go"})
			q := ui.NewSignal("")
			r := tester(func() {
				MultiComboboxWith(values, q, ComboboxWithProps{Label: "Source", Options: []Option{{Value: "go", Label: "Go"}}})
			})
			comboBehaviorOpen(t, r, "Source")
			r.Key(0, ui.KeyHome)
			r.Key(0, ui.KeyLeft)
			r.Frame()
			if !r.Focused("Go") {
				t.Fatal("chip did not focus")
			}
			r.Key(tc.mods, tc.key)
			r.Type(tc.text)
			r.Frame()
			if q.Get() != tc.text || !r.Focused("Source") || !slices.Equal(values.Get(), []string{"go"}) {
				t.Fatalf("printable key lost native input q=%q selected=%v focus=%v", q.Get(), values.Get(), r.AccessAll())
			}
			r.Command("undo")
			r.Frame()
			if q.Get() != "" {
				t.Fatalf("native undo after chip typing=%q, editor=%+v", q.Get(), selectionComboInput(t, r, "Source"))
			}
		})
	}
}

func TestComboboxSourcePopupTriggerAXAndTypeahead(t *testing.T) {
	v := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("")
	calls := 0
	r := tester(func() {
		ComboboxWith(v, q, ComboboxWithProps{Label: "Source", PopupInput: true, Options: []Option{{Value: "react", Label: "React"}, {Value: "rust", Label: "Rust"}, {Value: "go", Label: "Go"}}, OnValueChange: func(ComboboxValue) { calls++ }})
	})
	n, ok := r.AccessByRole(ui.RoleComboBox, "Source")
	if !ok || n.HasPopup != ui.PopupDialog {
		t.Fatalf("popup trigger source AX=%+v all%v", n, r.AccessAll())
	}
	comboBehaviorOpen(t, r, "Source")
	if _, ok := r.AccessByRole(ui.RoleDialog, ""); !ok {
		found := false
		for _, a := range r.AccessAll() {
			found = found || a.Role == ui.RoleDialog
		}
		if !found {
			t.Fatal("popup input lacks dialog container")
		}
	}
	r.Key(0, ui.KeyEscape)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	r.Key(0, ui.KeyR)
	r.Type("r")
	r.Frame()
	if v.Get().Value != "react" || q.Get() != "" || calls != 1 {
		t.Fatalf("closed typeahead v%+v q%q calls%d", v.Get(), q.Get(), calls)
	}
	r.Key(0, ui.KeyR)
	r.Type("r")
	r.Frame()
	if v.Get().Value != "rust" || calls != 2 {
		t.Fatalf("rapid first-letter cycle %+v calls%d", v.Get(), calls)
	}
	r.Advance(751 * time.Millisecond)
	r.Key(0, ui.KeyG)
	r.Type("g")
	r.Frame()
	if v.Get().Value != "go" || calls != 3 {
		t.Fatalf("expired typing session %+v calls%d", v.Get(), calls)
	}
	n, _ = r.AccessByRole(ui.RoleComboBox, "Source")
	if n.Expanded {
		t.Fatal("closed typeahead opened popup")
	}
}

func TestComboboxSourceFilteredCollectionsHaveNoOrphanSeparators(t *testing.T) {
	v := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("")
	r := tester(func() {
		ComboboxWith(v, q, ComboboxWithProps{Label: "Source", Options: []Option{{Value: "a", Label: "Alpha", Group: "First"}, {Separator: true}, {Value: "b", Label: "Beta", Group: "Second"}, {Separator: true}, {Value: "c", Label: "Charlie", Group: "Third"}}})
	})
	comboBehaviorOpen(t, r, "Source")
	r.Type("zz")
	r.Frame()
	for _, n := range r.AccessAll() {
		if n.Role == ui.RoleSeparator || n.Role == ui.RoleGroup && (n.Name == "First" || n.Name == "Second" || n.Name == "Third") {
			t.Fatalf("empty filtered collection retained %+v", n)
		}
	}
	if _, ok := r.AccessByRole(ui.RoleStatus, "No items found."); !ok {
		t.Fatal("empty status missing")
	}
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("Beta")
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleGroup, "Second"); !ok {
		t.Fatal("matching group missing")
	}
	for _, n := range r.AccessAll() {
		if n.Role == ui.RoleSeparator {
			t.Fatal("single remaining group retained orphan separator")
		}
	}
}

func TestComboboxSourceCompositionRetainsPreviouslyFilteredCollection(t *testing.T) {
	for _, popup := range []bool{false, true} {
		t.Run(map[bool]string{false: "external", true: "popup"}[popup], func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{})
			q := ui.NewSignal("")
			inputs := []string{}
			r := tester(func() {
				ComboboxWith(v, q, ComboboxWithProps{Label: "Source", PopupInput: popup, AutoHighlight: true, Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}}, OnInputChange: func(value string) { inputs = append(inputs, value) }})
			})
			comboBehaviorOpen(t, r, "Source")
			r.Type("Ru")
			r.Key(ui.Cmd, ui.KeyA)
			r.Compose("Go", 2)
			r.Frame()
			if !slices.Equal(inputs, []string{"Ru"}) {
				t.Fatalf("preedit emitted changes %v", inputs)
			}
			if _, ok := r.AccessByRole(ui.RoleListItem, "Rust"); !ok {
				t.Fatal("preedit discarded last committed result")
			}
			if _, ok := r.AccessByRole(ui.RoleListItem, "Go"); ok {
				t.Fatal("preedit introduced uncommitted result")
			}
			r.Type("Go")
			r.Frame()
			if !slices.Equal(inputs, []string{"Ru", "Go"}) {
				t.Fatalf("commit events=%v", inputs)
			}
			if _, ok := r.AccessByRole(ui.RoleListItem, "Go"); !ok {
				t.Fatal("commit did not replace filtered collection")
			}
		})
	}
}

func TestComboboxSourceCutClearsSingleValueOnce(t *testing.T) {
	v := ui.NewSignal(ComboboxValue{"go", true})
	q := ui.NewSignal("")
	changes := 0
	r := tester(func() {
		ComboboxWith(v, q, ComboboxWithProps{Label: "Source", Options: []Option{{Value: "go", Label: "Go"}}, OnValueChange: func(ComboboxValue) { changes++ }})
	})
	comboBehaviorOpen(t, r, "Source")
	r.Key(ui.Cmd, ui.KeyA)
	r.Command("cut")
	r.Frame()
	if v.Get().Valid || q.Get() != "" || changes != 1 {
		t.Fatalf("native cut value%+v query%q calls%d", v.Get(), q.Get(), changes)
	}
	r.Frame()
	if changes != 1 {
		t.Fatal("idle repeated empty-input selection event")
	}
}

func TestComboboxSourcePointerPaddingAndTouch(t *testing.T) {
	for _, touch := range []bool{false, true} {
		t.Run(map[bool]string{false: "mouse-padding", true: "touch-no-hover"}[touch], func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{})
			q := ui.NewSignal("")
			r := tester(func() {
				ComboboxWith(v, q, ComboboxWithProps{Label: "Source", Options: []Option{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}})
			})
			comboBehaviorOpen(t, r, "Source")
			if touch {
				r.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true})
				r.UsePointer(ui.PointerTouch, 0)
			}
			n, _ := r.AccessByRole(ui.RoleListItem, "Beta")
			r.MoveTo(ui.Point{X: n.Bounds.X + 12, Y: n.Bounds.Y + n.Bounds.H/2})
			r.Frame()
			if touch {
				if comboBehaviorActive(r) != "" {
					t.Fatal("touch pointer acquired hover highlight")
				}
				return
			}
			if comboBehaviorActive(r) != "Beta" {
				t.Fatal("mouse did not highlight item")
			}
			list, _ := r.AccessByRole(ui.RoleList, "Source options")
			r.MoveTo(ui.Point{X: list.Bounds.X + 1, Y: n.Bounds.Y + n.Bounds.H/2})
			r.Frame()
			if got := comboBehaviorActive(r); got != "" {
				t.Fatalf("item leave into list padding retained %q", got)
			}
		})
	}
}

func TestComboboxSourcePopupTypeaheadPrefixSpaceCaseAndExpiry(t *testing.T) {
	v := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("")
	r := tester(func() {
		ComboboxWith(v, q, ComboboxWithProps{Label: "Source", PopupInput: true, Options: []Option{{Value: "nh", Label: "New Hampshire"}, {Value: "ny", Label: "New York"}, {Value: "go", Label: "Go"}}})
	})
	r.Key(0, ui.KeyTab)
	r.Key(ui.Shift, ui.KeyN)
	r.Type("N")
	r.Key(0, ui.KeyE)
	r.Type("e")
	r.Key(0, ui.KeyW)
	r.Type("w")
	r.Key(0, ui.KeySpace)
	r.Type(" ")
	r.Key(0, ui.KeyY)
	r.Type("y")
	r.Frame()
	if v.Get().Value != "ny" || selectionComboInput(t, r, "Source").Expanded || q.Get() != "" {
		t.Fatalf("multi-key closed prefix failed v%+v q%q", v.Get(), q.Get())
	}
	r.Advance(750 * time.Millisecond)
	r.Key(0, ui.KeySpace)
	r.Frame()
	if !selectionComboInput(t, r, "Source").Expanded {
		t.Fatal("expired typeahead session swallowed native Space activation")
	}
}

func TestComboboxSourcePopupTypeaheadUsesCommittedUnicodeText(t *testing.T) {
	for _, test := range []struct {
		name    string
		options []Option
		text    []string
		want    []string
	}{
		{"key is separate from native text", []Option{{Value: "alpha", Label: "Alpha"}, {Value: "eclair", Label: "Éclair"}}, []string{"é"}, []string{"eclair"}},
		{"capital dotted I expands", []Option{{Value: "plain", Label: "Izmir"}, {Value: "dot", Label: "İzmir"}}, []string{"İ"}, []string{"dot"}},
		{"Greek sigma lowercases in context", []Option{{Value: "middle", Label: "ΟΣΑ"}, {Value: "final", Label: "ΟΣ Κ"}}, []string{"Ο", "Σ"}, []string{"middle", "final"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{})
			q := ui.NewSignal("")
			var events []string
			r := tester(func() {
				ComboboxWith(v, q, ComboboxWithProps{Label: "Unicode", Locale: "tr", PopupInput: true, Options: test.options,
					OnValueChange: func(value ComboboxValue) { events = append(events, value.Value) },
				})
			})
			r.Key(0, ui.KeyTab)
			for _, text := range test.text {
				r.Key(0, ui.KeyA)
				r.Type(text)
			}
			if !slices.Equal(events, test.want) || v.Get().Value != test.want[len(test.want)-1] || q.Get() != "" || selectionComboInput(t, r, "Unicode").Expanded {
				t.Fatalf("closed typeahead applied a different key, callback order or query: value=%+v events=%q query=%q", v.Get(), events, q.Get())
			}
		})
	}
}

func TestComboboxSourcePopupTypeaheadKeepsBaseDisabledLabelRule(t *testing.T) {
	v := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("")
	calls := 0
	r := tester(func() {
		ComboboxWith(v, q, ComboboxWithProps{Label: "Source", PopupInput: true, Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust", Disabled: true}, {Value: "swift", Label: "Swift"}}, OnValueChange: func(ComboboxValue) { calls++ }})
	})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyR)
	r.Type("r")
	r.Frame()
	if v.Get() != (ComboboxValue{"rust", true}) || calls != 1 {
		t.Fatalf("closed Base typeahead should not inherit open-list disabledIndices: %+v calls%d", v.Get(), calls)
	}
	comboBehaviorOpen(t, r, "Source")
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if calls != 1 {
		t.Fatal("open disabled option accepted Enter")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if v.Get().Value != "swift" || calls != 2 {
		t.Fatalf("open navigation did not skip disabled value %+v calls%d", v.Get(), calls)
	}
}

func TestComboboxSourcePopupTypeaheadReadonlyDisabledMultipleAndIME(t *testing.T) {
	for _, mode := range []string{"readonly", "disabled", "multiple", "ime"} {
		t.Run(mode, func(t *testing.T) {
			v := ui.NewSignal(ComboboxValue{})
			values := testSignalValue([]string{})
			q := ui.NewSignal("")
			calls := 0
			r := tester(func() {
				p := ComboboxWithProps{Label: "Source", PopupInput: true, ReadOnly: mode == "readonly", Disabled: mode == "disabled", Options: []Option{{Value: "rust", Label: "Rust"}}, OnValueChange: func(ComboboxValue) { calls++ }, OnValuesChange: func([]string) { calls++ }}
				if mode == "multiple" {
					MultiComboboxWith(values, q, p)
				} else {
					ComboboxWith(v, q, p)
				}
			})
			r.Key(0, ui.KeyTab)
			if mode == "ime" {
				r.Compose("r", 1)
				r.Type("r")
			} else {
				r.Key(0, ui.KeyR)
				r.Type("r")
			}
			r.Frame()
			if v.Get().Valid || len(values.Get()) != 0 || q.Get() != "" || calls != 0 {
				t.Fatalf("%s triggered typeahead v%+v values%v query%q calls%d", mode, v.Get(), values.Get(), q.Get(), calls)
			}
		})
	}
}

func TestComboboxPopupReadOnlyTriggerKeepsFocusAndExposesSelection(t *testing.T) {
	options := []Option{{Value: "go", Label: "Go"}, {Value: "rs", Label: "Rust"}}
	for _, tc := range []struct {
		name, value                  string
		multiple, disabled, readOnly bool
	}{
		{name: "single", value: "Go", readOnly: true},
		{name: "multiple", value: "Go, Rust", multiple: true, readOnly: true},
		{name: "disabled", value: "Go", disabled: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, values, query, changes := ui.NewSignal(ComboboxValue{"go", true}), testSignalValue([]string{"go", "rs"}), ui.NewSignal(""), 0
			r := tester(func() {
				p := ComboboxWithProps{Label: "Language", PopupInput: true, ReadOnly: tc.readOnly, Disabled: tc.disabled, Options: options,
					OnValueChange: func(ComboboxValue) { changes++ }, OnValuesChange: func([]string) { changes++ },
					OnOpenChange: func(bool) { changes++ },
				}
				ui.Button("Before")
				if tc.multiple {
					MultiComboboxWith(values, query, p)
				} else {
					ComboboxWith(value, query, p)
				}
				ui.Button("After")
			})
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyTab)
			trigger, ok := r.AccessByRole(ui.RoleComboBox, "Language")
			if !ok || trigger.Focused == tc.disabled || trigger.Disabled != tc.disabled || trigger.ReadOnly != tc.readOnly || trigger.Value != tc.value {
				t.Errorf("popup trigger AX state: %+v", trigger)
			}
			if !tc.disabled {
				r.Key(0, ui.KeyDown)
				r.Key(0, ui.KeyR)
				r.Type("r")
				r.Key(0, ui.KeyEnter)
				r.Key(0, ui.KeySpace)
				comboBehaviorOpen(t, r, "Language")
				if !r.Focused("Language") {
					t.Error("read-only trigger lost focus")
				}
				r.Key(0, ui.KeyTab)
			}
			if !r.Focused("After") || changes != 0 || query.Get() != "" || value.Get().Value != "go" || !slices.Equal(values.Get(), []string{"go", "rs"}) {
				t.Fatalf("non-editable trigger changed selection, popup or traversal: changes=%d value=%+v values=%v query=%q", changes, value.Get(), values.Get(), query.Get())
			}
		})
	}
}

func TestComboboxSourcePopupTypeaheadDoubleLetterLabelsDisableCycling(t *testing.T) {
	v := ui.NewSignal(ComboboxValue{})
	q := ui.NewSignal("")
	r := tester(func() {
		ComboboxWith(v, q, ComboboxWithProps{Label: "Source", PopupInput: true, Options: []Option{{Value: "react", Label: "React"}, {Value: "rust", Label: "Rust"}, {Value: "llama", Label: "Llama"}}})
	})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyR)
	r.Type("r")
	r.Key(0, ui.KeyR)
	r.Type("r")
	r.Frame()
	if v.Get().Value != "react" {
		t.Fatalf("double-letter label did not disable rapid cycling: %+v", v.Get())
	}
	r.Key(0, ui.KeyL)
	r.Type("l")
	r.Key(0, ui.KeyL)
	r.Type("l")
	r.Frame()
	if v.Get().Value != "llama" {
		t.Fatalf("double-letter prefix did not match: %+v", v.Get())
	}
}
