package overlay

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func commandSelected(r *ui.Tester) (ui.AccessInfo, bool) {
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleListItem && info.Selected {
			return info, true
		}
	}
	return ui.AccessInfo{}, false
}

func requireCommandHighlight(t *testing.T, r *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	selected, ok := commandSelected(r)
	if !ok || selected.Name != name || selected.Disabled {
		t.Fatalf("highlight = %+v, want enabled %q", selected, name)
	}
	count := 0
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleListItem && info.Selected {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("%d selected options", count)
	}
	return selected
}

func TestCommandDefaultActiveKeyWaitsForResultsAndRevealsOnce(t *testing.T) {
	query, initial, loading := ui.NewSignal(""), "target", ui.NewSignal(true)
	items := ui.NewSignalFunc([]CommandItem(nil), nil)
	var picks []string
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{ItemsSource: items.Get, LoadingState: loading, DefaultActiveKey: initial, AutoFocus: true, MaxHeight: 80,
			OnSelect: func(item CommandItem) { picks = append(picks, item.Value) }})
	}), 480, 340)
	initial = "replacement"
	loading.Set(false)
	r.Frame()
	if _, ok := commandSelected(r); ok {
		t.Fatal("empty results acquired a highlight")
	}
	results := []CommandItem{{Label: "First"}, {Key: "replacement", Label: "Second"}}
	for i := range 16 {
		results = append(results, CommandItem{Label: fmt.Sprintf("Item %d", i)})
	}
	items.Set(append(results, CommandItem{Key: "target", Value: "chosen", Label: "Last"}))
	r.Frame()
	if last := requireCommandHighlight(t, r, "Last"); last.Offscreen || !last.Focused || len(picks) != 0 {
		t.Fatalf("initial native highlight=%+v choices=%v", last, picks)
	}
	r.Key(0, ui.KeyEnter)
	if !slices.Equal(picks, []string{"chosen"}) || !r.Focused("Search commands") {
		t.Fatalf("Enter did not use the initial highlight: %v", picks)
	}
	r.Type("Fir")
	requireCommandHighlight(t, r, "First")
	query.Set("")
	r.Frame()
	requireCommandHighlight(t, r, "First")
}

func TestCommandDefaultActiveKeyDefersToControlledSearchAndDisabledOptions(t *testing.T) {
	items := []CommandItem{{Label: "First"}, {Key: "disabled", Label: "Disabled", Disabled: true}, {Label: "Target"}}
	for _, tc := range []struct {
		name, initial, want string
		active              *ui.Signal[string]
		editWhileLoading    bool
	}{
		{name: "disabled", initial: "disabled", want: "First"},
		{name: "missing", initial: "missing", want: "First"},
		{name: "controlled", initial: "Target", active: ui.NewSignal("First"), want: "First"},
		{name: "changed query", initial: "Target", editWhileLoading: true, want: "First"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query, loading := ui.NewSignal(""), ui.NewSignal(tc.editWhileLoading)
			r := ui.NewTester(view(func() {
				Command(query, CommandProps{Items: items, DefaultActiveKey: tc.initial, ActiveKey: tc.active,
					LoadingState: loading, AutoFocus: true, NoFilter: true})
			}), 320, 220)
			if loading.Peek() {
				r.Type("new query")
				loading.Set(false)
				r.Frame()
			}
			requireCommandHighlight(t, r, tc.want)
		})
	}
}

func TestCommandSuperArrowsRevealEdgesAndPreserveBindingsAndComposition(t *testing.T) {
	query, selected := ui.NewSignal("draft"), ""
	items := []CommandItem{
		{Label: "Disabled first", Disabled: true}, {Label: "Open", Group: "File"}, {Label: "Close", Group: "File"},
		{Label: "Copy", Group: "Edit"}, {Label: "Paste", Group: "Edit"}, {Label: "Disabled last", Disabled: true},
	}
	source := ui.NewSignalFunc(items, nil)
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{ItemsSource: source.Get, NoFilter: true, AutoFocus: true, MaxHeight: 84, DefaultActiveKey: "Close",
			OnSelect: func(item CommandItem) { selected = item.Value }})
	}), 480, 340)
	requireCommandHighlight(t, r, "Close")
	r.Key(ui.Super|ui.Alt, ui.KeyDown)
	if last := requireCommandHighlight(t, r, "Paste"); last.Offscreen {
		t.Fatalf("edge navigation failed to reveal last enabled command: %+v", last)
	}
	r.Key(ui.Super, ui.KeyUp)
	requireCommandHighlight(t, r, "Open")
	r.Key(ui.Super|ui.Shift, ui.KeyDown)
	requireCommandHighlight(t, r, "Open")
	if query.Get() != "draft" {
		t.Fatalf("edge navigation changed editor text: %q", query.Get())
	}
	r.Compose("中文", 2)
	r.Key(ui.Super, ui.KeyDown)
	requireCommandHighlight(t, r, "Open")
	r.Compose("", 0)
	queryAfterComposition := query.Get()
	items[2].Binding = &CommandBinding{Modifiers: ui.Super, Key: ui.KeyDown}
	source.Set(items)
	r.Frame()
	r.Key(ui.Super, ui.KeyDown)
	requireCommandHighlight(t, r, "Open")
	if selected != "Close" || query.Get() != queryAfterComposition || !r.Focused("Search commands") {
		t.Fatalf("edge navigation affected a binding or the editor: selection=%q query=%q", selected, query.Get())
	}
}

func TestCommandQueryChangeReportsNativeEditsBeforeFiltering(t *testing.T) {
	query := ui.NewSignal("")
	var edits, seen []string
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{AutoFocus: true, Items: []CommandItem{{Label: "Open"}, {Label: "日本"}},
			OnQueryChange: func(value string) {
				if query.Get() != value {
					t.Fatalf("callback saw native value %q before binding %q", value, query.Get())
				}
				edits = append(edits, value)
				if value == "o" {
					query.Set("open")
				}
			},
			Filter: func(item CommandItem, value string) float64 {
				seen = append(seen, value)
				return CommandScore(item.Label, value)
			}})
	}), 480, 340)
	r.Type("o")
	if query.Get() != "open" || !slices.Equal(edits, []string{"o"}) || len(seen) == 0 || slices.Contains(seen, "o") {
		t.Fatalf("filter did not use the accepted callback state: query=%q edits=%v filters=%v", query.Get(), edits, seen)
	}
	requireCommandHighlight(t, r, "Open")
	query.Set("")
	r.Frame()
	r.Compose("にほん", 3)
	if len(edits) != 1 {
		t.Fatalf("programmatic update or IME preedit notified: %v", edits)
	}
	r.Type("日本")
	if query.Get() != "日本" || !slices.Equal(edits, []string{"o", "日本"}) {
		t.Fatalf("IME commit: query=%q edits=%v", query.Get(), edits)
	}
	requireCommandHighlight(t, r, "日本")
}

func TestCommandDynamicDisabledResultCannotStayHighlighted(t *testing.T) {
	query := ui.NewSignal("")
	items := []CommandItem{{Value: "first", Label: "First"}, {Value: "second", Label: "Second"}}
	source := ui.NewSignalFunc(items, nil)
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{AutoFocus: true, ItemsSource: source.Get})
	}), 480, 400)
	items[0].Disabled = true
	source.Set(items)
	r.Frame()
	selected, ok := commandSelected(r)
	if !ok || selected.Name != "Second" || selected.Disabled {
		t.Fatalf("highlight did not move off the disabled result: %+v", selected)
	}
	items[1].Disabled = true
	source.Set(items)
	r.Frame()
	r.Key(0, ui.KeyDown)
	if selected, ok := commandSelected(r); ok {
		t.Fatalf("all-disabled list selected an option: %+v", selected)
	}
}

func TestCommandFiltersAfterReadingNativeEditor(t *testing.T) {
	query := ui.NewSignal("b")
	var filtered []string
	var selections []string
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{
			AutoFocus: true, Items: []CommandItem{{Label: "Beta"}, {Label: "Book"}},
			Filter: func(item CommandItem, text string) float64 {
				filtered = append(filtered, text)
				return CommandScore(item.Label, text)
			},
			OnSelect: func(item CommandItem) { selections = append(selections, item.Label) },
		})
	}), 480, 400)
	filtered = nil
	r.Type("e")
	if query.Get() != "be" || len(filtered) == 0 {
		t.Fatalf("native edit was not filtered: query=%q queries=%v", query.Get(), filtered)
	}
	for _, got := range filtered {
		if got != "be" {
			t.Fatalf("filter saw a stale query after native typing: %v", filtered)
		}
	}
	requireCommandHighlight(t, r, "Beta")
	r.Key(0, ui.KeyEnter)
	if !slices.Equal(selections, []string{"Beta"}) {
		t.Fatalf("Enter delivered the wrong command: %v", selections)
	}
}

func TestCommandNativeKeysUseTheCurrentQuery(t *testing.T) {
	items := []CommandItem{{Label: "Alpha"}, {Label: "Beta First"}, {Label: "Beta Disabled", Disabled: true},
		{Label: "Beta Second"}, {Label: "Beta Third"}}
	for _, moves := range []int{0, 2} {
		query := ui.NewSignal("")
		chosen := ""
		r := ui.NewTester(view(func() {
			Command(query, CommandProps{Items: items, AutoFocus: true, OnSelect: func(item CommandItem) { chosen = item.Label }})
		}), 440, 250)
		r.Compose("beta", 4)
		r.Key(0, ui.KeyEnter)
		if chosen != "" {
			t.Fatal("candidate Enter selected a command")
		}
		r.Type("beta")
		for range moves {
			r.Key(0, ui.KeyDown)
		}
		r.Key(0, ui.KeyEnter)
		want := "Beta First"
		if moves == 2 {
			want = "Beta Third"
		}
		if chosen != want {
			t.Fatalf("moves=%d selected=%q want=%q", moves, chosen, want)
		}
	}
}

func TestCommandDisabledHighlightNeverActivatesItsRow(t *testing.T) {
	query, active := ui.NewSignal("beta"), ui.NewSignal("first")
	value := ""
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{ActiveKey: active, AutoFocus: true, Items: []CommandItem{
			{Key: "first", Label: "Beta First", Disabled: true}, {Key: "next", Label: "Beta Next"},
		}, OnSelect: func(item CommandItem) { value = item.Key }})
	}), 440, 250)
	disabled, ok := r.AccessByRole(ui.RoleListItem, "Beta First")
	if !ok || !disabled.Disabled {
		t.Fatal("disabled option is missing")
	}
	r.ClickAt(disabled.Bounds.Center())
	if value != "" {
		t.Fatal("disabled option was activated")
	}
}

func TestCommandEndScrollsHighlightedResultIntoView(t *testing.T) {
	query, selected := ui.NewSignal(""), ""
	items := make([]CommandItem, 300)
	for i := range items {
		items[i] = CommandItem{Value: fmt.Sprint(i), Label: fmt.Sprintf("Command %03d", i)}
	}
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{OnSelect: func(item CommandItem) {
			value := item.Value
			selected = value
		}, AutoFocus: true, Width: 360, Items: items})
	}), 480, 400)
	r.Key(0, ui.KeyEnd)
	last, ok := commandSelected(r)
	if !ok || last.Name != "Command 299" || last.Bounds.Y < 40 || last.Bounds.Y+last.Bounds.H > 400 {
		t.Fatalf("End did not expose the last result: %+v", last)
	}
	r.Key(0, ui.KeyEnter)
	if selected != "299" {
		t.Fatalf("End/Enter chose %q", selected)
	}
}

func TestCommandTenThousandRowsAreVirtualAndFocusTracksVisibleOption(t *testing.T) {
	query := ui.NewSignal("")
	items := make([]CommandItem, 10000)
	for i := range items {
		items[i] = CommandItem{Value: fmt.Sprint(i), Label: fmt.Sprintf("Command %05d", i)}
	}
	items[len(items)-1].Keywords = []string{"unique last"}
	built := 0
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{Items: items, Width: 360, AutoFocus: true, ItemContent: func(item CommandItem, active bool) {
			built++
			ui.Text(item.Label)
		}})
	}), 480, 400)
	if built <= 0 || built > 50 {
		t.Fatalf("initial mount built %d of 10000 options; list is not virtual", built)
	}
	initial := built
	r.Frame()
	if built != initial {
		t.Fatalf("idle frame rebuilt %d option rows", built-initial)
	}
	if !r.Focused("Search commands") {
		t.Fatal("native input does not hold keyboard focus")
	}
	if _, active := r.TextCaret(); !active {
		t.Fatal("native input did not expose an IME caret")
	}
	built = 0
	r.Key(0, ui.KeyEnd)
	last := requireCommandHighlight(t, r, "Command 09999")
	if !last.Focused || last.Offscreen || last.PosInSet != 10000 || last.SetSize != 10000 || last.Bounds.H <= 0 || last.Bounds.Y+last.Bounds.H > 360 {
		t.Fatalf("last option was not revealed/active for AX: %+v", last)
	}
	if built > 100 {
		t.Fatalf("End built %d rows instead of jumping virtually", built)
	}
	if _, exists := r.AccessByRole(ui.RoleListItem, "Command 00000"); exists {
		t.Fatal("initial option still mounted after virtual jump to End")
	}
	input, _ := r.AccessByRole(ui.RoleComboBox, "Search commands")
	if input.HasPopup != ui.PopupListBox || input.AutoComplete != ui.AutoCompleteList || !input.Expanded || len(input.Controls) != 1 || input.Controls[0] != "Commands" {
		t.Fatalf("combobox/list relationship = %+v", input)
	}
	r.Key(0, ui.KeyHome)
	requireCommandHighlight(t, r, "Command 00000")
	// Actual native scrolling builds a later slice while preserving keyboard focus.
	list, _ := r.AccessByRole(ui.RoleList, "Commands")
	r.Scroll(ui.Point{X: list.Bounds.X + 20, Y: list.Bounds.Y + 20}, 0, 600)
	if _, exists := r.AccessByRole(ui.RoleListItem, "Command 00000"); exists {
		t.Fatal("wheel did not move the virtual viewport")
	}
	if !r.Focused("Search commands") {
		t.Fatal("scroll transferred native keyboard focus")
	}
	r.Key(0, ui.KeyHome)
	if first := requireCommandHighlight(t, r, "Command 00000"); first.Offscreen || !first.Focused {
		t.Fatalf("Home did not reveal an already-active item after manual scroll: %+v", first)
	}
	// A unique alias isolates viewport reset from the default fuzzy matcher's
	// intentional repeated-key tolerance (09999 can also match 00999).
	query.Set("uniquelast")
	r.Frame()
	result := requireCommandHighlight(t, r, "Command 09999")
	if result.PosInSet != 1 || result.SetSize != 1 || !result.Focused || result.Offscreen {
		t.Fatalf("filtered result did not reset scrolling and AX positions: %+v", result)
	}
}

func TestCommandStableKeysDuplicateValuesAndAsyncChanges(t *testing.T) {
	query := ui.NewSignal("")
	items := []CommandItem{{Key: "one", Value: "same", Label: "First"}, {Key: "two", Value: "same", Label: "Second"}, {Key: "three", Label: "Third"}}
	var picked []string
	source := ui.NewSignalFunc(items, nil)
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{ItemsSource: source.Get, AutoFocus: true, OnSelect: func(item CommandItem) { picked = append(picked, item.Key) }})
	}), 480, 400)
	r.Key(0, ui.KeyDown)
	requireCommandHighlight(t, r, "Second")
	items = []CommandItem{items[1], items[2], items[0]}
	source.Set(items)
	r.Frame()
	requireCommandHighlight(t, r, "Second")
	r.KeyPress(0, ui.KeyEnter)
	r.Frame()
	r.KeyPress(0, ui.KeyEnter)
	r.KeyRelease(0, ui.KeyEnter)
	if len(picked) != 1 || picked[0] != "two" {
		t.Fatalf("duplicate value/stable key selection = %v", picked)
	}
	items = items[1:]
	source.Set(items)
	r.Frame()
	requireCommandHighlight(t, r, "Third")
	query.Set("First")
	r.Frame()
	requireCommandHighlight(t, r, "First")
	// Server-side filtering keeps even nonmatching labels with NoFilter.
	query.Set("server query")
	r = ui.NewTester(view(func() { Command(query, CommandProps{ItemsSource: source.Get, AutoFocus: true, NoFilter: true}) }), 480, 400)
	requireCommandHighlight(t, r, "Third")
}

func TestCommandControlledHighlightKeepsActivationSeparate(t *testing.T) {
	query, active := ui.NewSignal(""), ui.NewSignal("last")
	items := []CommandItem{
		{Key: "first", Value: "duplicate", Label: "First"},
		{Key: "second", Value: "duplicate", Label: "Second"},
		{Label: "Locked", Disabled: true},
		{Label: "Run project"},
	}
	for i := range 60 {
		items = append(items, CommandItem{Label: fmt.Sprintf("Option %02d", i)})
	}
	items = append(items, CommandItem{Key: "last", Label: "Last"})
	accept, disableHover := false, ui.NewSignal(true)
	var requests, picks []string
	source := ui.NewSignalFunc(items, nil)
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{
			AutoFocus: true, MaxHeight: 160, ActiveKey: active, ItemsSource: source.Get, DisablePointerSelectionSource: disableHover.Get,
			OnActiveChange: func(key string) {
				requests = append(requests, key)
				if accept {
					active.Set(key)
				}
			},
			OnSelect: func(item CommandItem) { picks = append(picks, item.Label) },
		})
	}), 480, 400)
	if last := requireCommandHighlight(t, r, "Last"); !last.Focused || last.Offscreen {
		t.Fatalf("initial external highlight was not revealed to accessibility: %+v", last)
	}
	active.Set("second")
	r.Frame()
	requireCommandHighlight(t, r, "Second")
	r.Key(0, ui.KeyDown)
	requireCommandHighlight(t, r, "Second")
	r.Key(0, ui.KeyEnter)
	if !slices.Equal(requests, []string{"Run project"}) || !slices.Equal(picks, []string{"Second"}) {
		t.Fatalf("rejected arrow request changed Enter target: requests=%v picks=%v", requests, picks)
	}
	list, _ := r.AccessByRole(ui.RoleList, "Commands")
	r.Scroll(list.Bounds.Center(), 0, -48)
	if err := r.Click("First"); err != nil {
		t.Fatal(err)
	}
	requireCommandHighlight(t, r, "Second")
	if !slices.Equal(requests, []string{"Run project", "first"}) || !slices.Equal(picks, []string{"Second", "First"}) {
		t.Fatalf("click did not independently activate the requested option: requests=%v picks=%v", requests, picks)
	}
	accept = true
	disableHover.Set(false)
	r.Frame()
	run, ok := r.AccessByRole(ui.RoleListItem, "Run project")
	if !ok || run.Offscreen {
		t.Fatalf("missing visible pointer target: %+v", run)
	}
	r.MoveTo(ui.Point{X: run.Bounds.X + 12, Y: run.Bounds.Y + 12})
	requireCommandHighlight(t, r, "Run project")
	query.Set("first")
	r.Frame()
	requireCommandHighlight(t, r, "First")
	query.Set("no such command")
	r.Frame()
	r.Key(0, ui.KeyEnter)
	if active.Get() != "" || len(picks) != 2 {
		t.Fatalf("empty query result left an executable highlight: active=%q picks=%v", active.Get(), picks)
	}
	query.Set("")
	r.Frame()
	requireCommandHighlight(t, r, "First")
	active.Set("last")
	last := items[len(items)-1]
	items = items[:len(items)-1]
	source.Set(items)
	r.Frame()
	r.Key(0, ui.KeyEnter)
	if _, ok := commandSelected(r); ok || len(picks) != 2 || active.Get() != "last" {
		t.Fatalf("missing external key selected a fallback: active=%q picks=%v", active.Get(), picks)
	}
	items = append(items, last)
	source.Set(items)
	r.Frame()
	requireCommandHighlight(t, r, "Last")
	if !slices.Equal(requests, []string{"Run project", "first", "Run project", "first", "", "first"}) || !r.Focused("Search commands") {
		t.Fatalf("controlled highlight requests=%v input focused=%v", requests, r.Focused("Search commands"))
	}
}

func TestCommandDialogControlledHighlightWaitsForLoading(t *testing.T) {
	open, loading := ui.NewSignal(true), ui.NewSignal(true)
	query, active, chosen := ui.NewSignal(""), ui.NewSignal(""), ""
	var requests []string
	r := ui.NewTesterWith(view(func() {
		CommandDialog(open, query, CommandProps{
			Items: []CommandItem{{Label: "Alpha"}, {Label: "Beta"}}, LoadingState: loading,
			ActiveKey: active,
			OnActiveChange: func(key string) {
				requests = append(requests, key)
				active.Set(key)
			},
			OnSelect: func(item CommandItem) { chosen = item.Value },
		})
	}), 480, 400, ui.TesterOptions{ReduceMotion: true})
	r.Type("beta")
	r.Key(0, ui.KeyEnter)
	if query.Get() != "beta" || chosen != "" || len(requests) != 0 || !open.Get() {
		t.Fatalf("loading handled highlight or activation: query=%q requests=%v chosen=%q open=%v", query.Get(), requests, chosen, open.Get())
	}
	loading.Set(false)
	r.Frame()
	requireCommandHighlight(t, r, "Beta")
	loading.Set(true)
	query.Set("alpha")
	r.Frame()
	if active.Get() != "Beta" || len(requests) != 1 {
		t.Fatalf("loading changed the caller's key: active=%q requests=%v", active.Get(), requests)
	}
	loading.Set(false)
	r.Frame()
	requireCommandHighlight(t, r, "Alpha")
	r.Key(0, ui.KeyEnter)
	if !slices.Equal(requests, []string{"Beta", "Alpha"}) || chosen != "Alpha" || open.Get() {
		t.Fatalf("post-loading Enter did not finish the dialog: requests=%v chosen=%q open=%v", requests, chosen, open.Get())
	}
}

func TestCommandKeyboardLoopBoundsPagesAndNativeEditing(t *testing.T) {
	query := ui.NewSignal("")
	items := make([]CommandItem, 20)
	for i := range items {
		items[i] = CommandItem{Label: fmt.Sprintf("Option %02d", i), Disabled: i == 1 || i == 19}
	}
	noLoop := ui.NewSignal(false)
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{Items: items, AutoFocus: true, MaxHeight: 160, NoLoopSource: noLoop.Get, NoFilter: true})
	}), 480, 400)
	r.Key(0, ui.KeyUp)
	requireCommandHighlight(t, r, "Option 18")
	r.Key(0, ui.KeyDown)
	requireCommandHighlight(t, r, "Option 00")
	r.Key(0, ui.KeyDown)
	requireCommandHighlight(t, r, "Option 02")
	r.Key(0, ui.KeyPageDown)
	requireCommandHighlight(t, r, "Option 06")
	r.Key(0, ui.KeyPageUp)
	requireCommandHighlight(t, r, "Option 02")
	noLoop.Set(true)
	r.Frame()
	r.Key(0, ui.KeyEnd)
	r.Key(0, ui.KeyDown)
	requireCommandHighlight(t, r, "Option 18")
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyUp)
	requireCommandHighlight(t, r, "Option 00")
	r.Type("alpha beta")
	r.Key(0, ui.KeyLeft)
	r.Type("X")
	if query.Get() != "alpha betXa" {
		t.Fatalf("native caret/text keys were intercepted: %q", query.Get())
	}
	r.Key(ui.Super, ui.KeyA)
	r.Type("new query")
	if query.Get() != "new query" {
		t.Fatalf("native select-all was intercepted: %q", query.Get())
	}
}

func TestCommandAltArrowsMoveBetweenEligibleGroups(t *testing.T) {
	query := ui.NewSignal("")
	chosen := ""
	noLoop := ui.NewSignal(false)
	items := []CommandItem{
		{Label: "Quick action"},
		{Label: "Open", Group: "File"},
		{Label: "Close", Group: "File"},
		{Label: "Disabled tool", Group: "Tools", Disabled: true},
		{Label: "Edit locked", Group: "Edit", Disabled: true},
		{Label: "Copy", Group: "Edit"},
		{Label: "Paste", Group: "Edit"},
	}
	source := ui.NewSignalFunc(items, nil)
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{OnSelect: func(item CommandItem) {
			value := item.Value
			chosen = value
		}, ItemsSource: source.Get, AutoFocus: true, MaxHeight: 112, NoFilter: true, NoLoopSource: noLoop.Get})
	}), 480, 340)
	for _, step := range []struct {
		key  ui.Key
		want string
	}{
		{ui.KeyDown, "Open"}, // An ungrouped row uses ordinary navigation.
		{ui.KeyDown, "Copy"}, // Skip a disabled section and disabled first row.
		{ui.KeyUp, "Open"},   // Backward motion also lands on the first row.
		{ui.KeyDown, "Copy"},
		{ui.KeyDown, "Paste"}, // Last section falls back to one row.
		{ui.KeyDown, "Quick action"},
	} {
		r.Key(ui.Alt, step.key)
		if active := requireCommandHighlight(t, r, step.want); active.Offscreen {
			t.Fatalf("Alt arrow did not reveal %q", step.want)
		}
	}
	noLoop.Set(true)
	r.Frame()
	r.Key(ui.Alt, ui.KeyUp)
	requireCommandHighlight(t, r, "Quick action")
	r.Compose("中文", 2)
	r.Key(ui.Alt, ui.KeyDown)
	requireCommandHighlight(t, r, "Quick action")
	r.Compose("", 0)
	r.Key(ui.Alt, ui.KeyDown)
	r.Key(ui.Alt|ui.Shift, ui.KeyDown)
	requireCommandHighlight(t, r, "Open")
	items[0].Binding = &CommandBinding{Modifiers: ui.Alt, Key: ui.KeyDown}
	source.Set(items)
	r.Frame()
	r.Key(ui.Alt, ui.KeyDown)
	requireCommandHighlight(t, r, "Open")
	if !r.Focused("Search commands") || chosen != "Quick action" {
		t.Fatalf("group navigation affected editor focus or the explicit binding: %q", chosen)
	}
}

func TestCommandOptInVimBindingsPreserveInputAndCustomBindings(t *testing.T) {
	query := ui.NewSignal("draft")
	vim := ui.NewSignal(false)
	items := []CommandItem{
		{Label: "Open", Group: "File"},
		{Label: "Close", Group: "File"},
		{Label: "Copy", Group: "Edit"},
		{Label: "Paste", Group: "Edit"},
	}
	var picked []string
	source := ui.NewSignalFunc(items, nil)
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{
			ItemsSource: source.Get, AutoFocus: true, NoFilter: true, VimBindingsSource: vim.Get,
			OnSelect: func(item CommandItem) { picked = append(picked, item.Value) },
		})
	}), 480, 340)
	r.Key(ui.Ctrl, ui.KeyN)
	requireCommandHighlight(t, r, "Open")
	vim.Set(true)
	r.Frame()
	for _, step := range []struct {
		mods ui.Modifiers
		key  ui.Key
		want string
	}{
		{ui.Ctrl, ui.KeyN, "Close"},
		{ui.Ctrl, ui.KeyJ, "Copy"},
		{ui.Ctrl, ui.KeyP, "Close"},
		{ui.Ctrl, ui.KeyK, "Open"},
		{ui.Ctrl | ui.Alt, ui.KeyJ, "Copy"},
		{ui.Ctrl | ui.Alt, ui.KeyK, "Open"},
		{ui.Ctrl | ui.Shift, ui.KeyJ, "Open"},
	} {
		r.Key(step.mods, step.key)
		requireCommandHighlight(t, r, step.want)
	}
	items[3].Binding = &CommandBinding{Modifiers: ui.Ctrl, Key: ui.KeyJ}
	source.Set(items)
	r.Frame()
	r.Key(ui.Ctrl, ui.KeyJ)
	requireCommandHighlight(t, r, "Open")
	if len(picked) != 1 || picked[0] != "Paste" || query.Get() != "draft" || !r.Focused("Search commands") {
		t.Fatalf("Vim navigation displaced an explicit binding or edited the query: picked=%v query=%q", picked, query.Get())
	}
	r.Compose("中文", 2)
	r.Key(ui.Ctrl, ui.KeyN)
	requireCommandHighlight(t, r, "Open")
}

func TestCommandBindingsCompositionDisabledAndOnce(t *testing.T) {
	query := ui.NewSignal("")
	items := []CommandItem{{Value: "first", Label: "First"}, {Value: "run", Label: "Run", Shortcut: "⌘K", Binding: &CommandBinding{Modifiers: ui.Super, Key: ui.KeyK}}, {Label: "Disabled", Disabled: true, Binding: &CommandBinding{Modifiers: ui.Super, Key: ui.KeyD}}}
	var picks []string
	disabled := ui.NewSignal(false)
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{OnSelect: func(item CommandItem) {
			selected := item.Value
			picks = append(picks, selected)
		}, Items: items, AutoFocus: true, DisabledSource: disabled.Get, NoFilter: true})
	}), 480, 400)
	r.KeyPress(ui.Super, ui.KeyK)
	r.Frame()
	r.KeyPress(ui.Super, ui.KeyK)
	r.KeyRelease(ui.Super, ui.KeyK)
	r.Key(ui.Super|ui.Shift, ui.KeyK)
	r.Key(ui.Super, ui.KeyD)
	if len(picks) != 1 || picks[0] != "run" {
		t.Fatalf("shortcut did not activate exactly once with exact modifiers: %v", picks)
	}
	if option, _ := r.AccessByRole(ui.RoleListItem, "Run"); option.KeyShortcuts == "" {
		t.Fatal("real shortcut was not exposed to AX")
	}
	r.Compose("中文", 2)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Key(ui.Super, ui.KeyK)
	if len(picks) != 1 {
		t.Fatalf("IME composition activated command: %v", picks)
	}
	requireCommandHighlight(t, r, "First")
	r.Compose("", 0)
	r.Key(0, ui.KeyDown)
	requireCommandHighlight(t, r, "Run")
	r.Key(0, ui.KeyEnter)
	if len(picks) != 2 || picks[1] != "run" {
		t.Fatalf("post-composition submit = %v", picks)
	}
	queryBeforeDisable := query.Get()
	disabled.Set(true)
	r.Frame()
	r.Key(ui.Super, ui.KeyK)
	r.Key(0, ui.KeyEnter)
	r.Type("ignored")
	if len(picks) != 2 || query.Get() != queryBeforeDisable {
		t.Fatalf("disabled command accepted input: picks=%v query=%q", picks, query.Get())
	}
	if _, ok := commandSelected(r); ok {
		t.Fatal("disabled command retained active option")
	}
}

func TestCommandGroupsCustomContentFilteringEmptyAndLoading(t *testing.T) {
	query := ui.NewSignal("")
	loading := ui.NewSignal(false)
	items := []CommandItem{{Label: "Print", Group: "Documents", Keywords: []string{"paper"}}, {Separator: true}, {Label: "Settings", Description: "Preferences", Group: "Tools", Checked: true}}
	picks := 0
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{Items: items, AutoFocus: true, LoadingState: loading, LoadingLabel: "Fetching results",
			ItemContent:    func(item CommandItem, active bool) { ui.Text("Custom " + item.Label) },
			EmptyContent:   func() { ui.Text("Nothing matches").Role(ui.RoleStatus) },
			LoadingContent: func() { ui.Text("Fetching results").Role(ui.RoleStatus) },
			OnSelect:       func(CommandItem) { picks++ },
		})
	}), 480, 400)
	if _, ok := r.AccessByRole(ui.RoleHeading, "Documents"); !ok {
		t.Fatal("missing first group heading")
	}
	if _, ok := r.AccessByRole(ui.RoleHeading, "Tools"); !ok {
		t.Fatal("missing second group heading")
	}
	if _, ok := r.AccessByRole(ui.RoleSeparator, ""); !ok {
		t.Fatal("missing separator")
	}
	if _, ok := r.AccessNamed("Custom Settings"); !ok {
		t.Fatal("custom row builder not used")
	}
	query.Set("paper")
	r.Frame()
	requireCommandHighlight(t, r, "Print")
	if _, ok := r.AccessByRole(ui.RoleHeading, "Tools"); ok {
		t.Fatal("empty group was still rendered")
	}
	if _, ok := r.AccessByRole(ui.RoleSeparator, ""); ok {
		t.Fatal("search rendered an orphan separator")
	}
	query.Set("unmatched")
	r.Frame()
	r.Key(0, ui.KeyEnter)
	if _, ok := r.AccessByRole(ui.RoleStatus, "Nothing matches"); !ok || picks != 0 {
		t.Fatal("empty custom status or inertness failed")
	}
	{
		next0 := ""
		query.Set(next0)
		loading.Set(true)
	}
	r.Frame()
	r.Key(0, ui.KeyEnter)
	if _, ok := r.AccessByRole(ui.RoleProgress, "Fetching results"); !ok || picks != 0 {
		t.Fatal("custom loading name or inertness failed")
	}
	if _, ok := r.AccessByRole(ui.RoleStatus, "Fetching results"); ok {
		t.Fatal("custom loading content announced a duplicate status")
	}
	if selected, ok := commandSelected(r); ok {
		t.Fatalf("loading selected a result: %+v", selected)
	}
	loading.Set(false)
	r.Frame()
	requireCommandHighlight(t, r, "Print")
	query.Set("match")
	r = ui.NewTester(view(func() {
		Command(query, CommandProps{Items: items, AutoFocus: true, Filter: func(item CommandItem, query string) float64 {
			if item.Label == "Settings" {
				return 2
			}
			return 1
		}})
	}), 480, 400)
	requireCommandHighlight(t, r, "Settings")
}

func TestCommandLoadingReportsNativeProgress(t *testing.T) {
	query := ui.NewSignal("")
	loading := ui.NewSignal(true)
	percentage := ui.NewSignal(-1.0)
	picks := 0
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{
			Items: []CommandItem{{Label: "Edit"}}, AutoFocus: true, LoadingState: loading, ProgressSource: percentage.Get,
			OnSelect: func(CommandItem) { picks++ },
		})
	}), 420, 260)
	checkProgress := func(want float64) {
		t.Helper()
		node, ok := r.AccessByRole(ui.RoleProgress, "Loading commands…")
		if !ok || !node.Busy || node.Min != 0 || node.Max != 100 || node.Now != want {
			t.Fatalf("progress = %+v, want a busy 0–100 range with value %v", node, want)
		}
	}
	checkProgress(-1)
	r.Type("Ed")
	r.Key(0, ui.KeyEnter)
	if picks != 0 || query.Get() != "Ed" || !r.Focused("Search commands") {
		t.Fatalf("loading submitted a command or blocked the editor: picks=%v query=%q", picks, query.Get())
	}
	for _, step := range []struct{ value, want float64 }{
		{0, 0}, {35, 35}, {100, 100}, {140, 100}, {-1, -1}, {math.NaN(), -1}, {math.Inf(1), -1},
	} {
		percentage.Set(step.value)
		r.Frame()
		checkProgress(step.want)
	}
	loading.Set(false)
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleProgress, "Loading commands…"); ok {
		t.Fatal("finished loading left a native progress node")
	}
	requireCommandHighlight(t, r, "Edit")
	r.Key(0, ui.KeyEnter)
	if picks != 1 || !r.Focused("Search commands") {
		t.Fatal("the results did not become actionable on completion")
	}
}

func TestCommandForceMountKeepsActionsAlongsideEmptyResults(t *testing.T) {
	query := ui.NewSignal("")
	items := []CommandItem{
		{Label: "Open help", Group: "Help", ForceMount: true},
		{Label: "Locked help", Group: "Help", ForceMount: true, Disabled: true},
		{Label: "Open project", Group: "Projects"},
		{Label: "Close project", Group: "Projects"},
	}
	var picked []string
	const maxHeight = 112
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{
			Items: items, AutoFocus: true, MaxHeight: maxHeight,
			Filter: func(item CommandItem, query string) float64 {
				if item.ForceMount {
					t.Fatal("force-mounted actions should bypass the filter")
				}
				if query == "project" && item.Label == "Open project" {
					return 1
				}
				return 0
			},
			OnSelect: func(item CommandItem) { picked = append(picked, item.Value) },
		})
	}), 320, 250)
	requireCommandHighlight(t, r, "Open help")
	query.Set("unmatched")
	r.Frame()
	help := requireCommandHighlight(t, r, "Open help")
	status, hasStatus := r.AccessByRole(ui.RoleStatus, "No results found.")
	list, hasList := r.AccessByRole(ui.RoleList, "Commands")
	if !hasStatus || !hasList || help.Offscreen || help.SetSize != 2 ||
		list.Bounds.H+status.Bounds.H > maxHeight {
		t.Fatalf("retained actions and empty state did not fit together: action=%+v status=%+v list=%+v", help, status, list)
	}
	if _, ok := r.AccessByRole(ui.RoleHeading, "Help"); !ok {
		t.Fatal("the retained action lost its group heading")
	}
	r.Key(0, ui.KeyDown)
	requireCommandHighlight(t, r, "Open help")
	r.Key(0, ui.KeyEnter)
	if len(picked) != 1 || picked[0] != "Open help" || query.Get() != "unmatched" {
		t.Fatalf("the fallback action did not use native selection: picked=%v query=%q", picked, query.Get())
	}
	query.Set("project")
	r.Frame()
	if match := requireCommandHighlight(t, r, "Open project"); match.SetSize != 3 {
		t.Fatalf("positive matches or retained items disappeared: %+v", match)
	}
	if _, ok := r.AccessByRole(ui.RoleStatus, "No results found."); ok {
		t.Fatal("the status stayed visible with a matching result")
	}
	r.Key(ui.Alt, ui.KeyDown)
	requireCommandHighlight(t, r, "Open help")
}

func TestCommandRetainedGroupsUseStableKeysAndRespectItemFiltering(t *testing.T) {
	query, heading := ui.NewSignal(""), ui.NewSignal("Workspace")
	items := []CommandItem{
		{Label: "Open project", GroupKey: "projects"},
		{Label: "Close project", GroupKey: "projects"},
		{Label: "Open folder", GroupKey: "files"},
		{Label: "Browse folders", GroupKey: "files"},
		{Label: "Open help", GroupKey: "help"},
		{Label: "Locked help", GroupKey: "help", Disabled: true},
		{Label: "Contact support", GroupKey: "help", FilterInForcedGroup: true},
		{Label: "File history", GroupKey: "history"},
		{Label: "Recent commands", GroupKey: "history"},
		{Label: "Clear selection", GroupKey: "finish", Group: "Finish"},
	}
	var chosen string
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{
			Items: items, AutoFocus: true, MaxHeight: 480, NoLoop: true,
			GroupsSource: func() map[string]CommandGroup {
				return map[string]CommandGroup{
					"projects": {Label: heading.Get()},
					"files":    {Label: heading.Get()},
					"help":     {Label: "Help", ForceMount: true},
				}
			},
			Filter: func(item CommandItem, query string) float64 {
				if item.GroupKey == "help" && !item.FilterInForcedGroup {
					t.Fatal("a retained group action reached the filter")
				}
				if query == "support" && item.Label == "Contact support" {
					return 1
				}
				return 0
			},
			OnSelect: func(item CommandItem) { chosen = item.Value },
		})
	}), 360, 580)
	requireCommandHighlight(t, r, "Open project")
	r.Key(ui.Alt, ui.KeyDown)
	requireCommandHighlight(t, r, "Open folder")
	heading.Set("Translated workspace")
	r.Frame()
	requireCommandHighlight(t, r, "Open folder")
	headings := 0
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleHeading && info.Name == heading.Peek() {
			headings++
		}
	}
	if headings != 2 {
		t.Fatalf("same heading should label two groups, found %d", headings)
	}
	r.Key(ui.Alt, ui.KeyDown)
	requireCommandHighlight(t, r, "Open help")
	r.Key(ui.Alt, ui.KeyDown)
	requireCommandHighlight(t, r, "File history")
	r.Key(ui.Alt, ui.KeyDown)
	requireCommandHighlight(t, r, "Clear selection")
	r.Key(ui.Alt, ui.KeyUp)
	requireCommandHighlight(t, r, "File history")
	r.Key(ui.Alt, ui.KeyUp)
	requireCommandHighlight(t, r, "Open help")

	query.Set("unmatched")
	r.Frame()
	if help := requireCommandHighlight(t, r, "Open help"); help.SetSize != 2 {
		t.Fatalf("only the two retained group commands should remain: %+v", help)
	}
	if _, found := r.AccessByRole(ui.RoleStatus, "No results found."); !found {
		t.Fatal("retained group commands incorrectly counted as matches")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if chosen != "Open help" || !r.Focused("Search commands") {
		t.Fatalf("expected native keyboard access to the retained enabled command, got %q", chosen)
	}
	query.Set("support")
	r.Frame()
	if match := requireCommandHighlight(t, r, "Contact support"); match.SetSize != 3 || match.PosInSet != 1 {
		t.Fatalf("item-specific filtering did not rank the matching support item first: %+v", match)
	}
	if _, found := r.AccessByRole(ui.RoleStatus, "No results found."); found {
		t.Fatal("a real match did not remove the empty status")
	}
}

func TestCommandAlwaysRenderSeparatorsKeepVirtualOptionPositions(t *testing.T) {
	query, chosen := ui.NewSignal(""), ""
	always := CommandItem{Separator: true, AlwaysRender: true}
	items := []CommandItem{
		always,
		{Label: "Alpha", Group: "First group"},
		{Separator: true}, always,
		{Label: "Beta low", Group: "Second group"},
		{Label: "Beta high", Group: "Second group"},
		always,
	}
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{
			AutoFocus: true, Items: items,
			Filter: func(item CommandItem, query string) float64 {
				if query != "match" {
					return 0
				}
				switch item.Label {
				case "Beta high":
					return 3
				case "Beta low":
					return 2
				default:
					return 1
				}
			},
			OnSelect: func(item CommandItem) { chosen = item.Value },
		})
	}), 480, 400)
	check := func(wantSeparators int, wantOptions []string) {
		t.Helper()
		var names []string
		separators := 0
		for _, info := range r.AccessAll() {
			switch info.Role {
			case ui.RoleSeparator:
				separators++
			case ui.RoleListItem:
				names = append(names, info.Name)
				if info.PosInSet != len(names) || info.SetSize != len(wantOptions) {
					t.Fatalf("separator changed option position: %+v", info)
				}
			}
		}
		if separators != wantSeparators || !slices.Equal(names, wantOptions) {
			t.Fatalf("query %q has %d separators and options %v, want %d and %v", query.Get(), separators, names, wantSeparators, wantOptions)
		}
	}
	check(4, []string{"Alpha", "Beta low", "Beta high"})
	query.Set("match")
	r.Frame()
	check(3, []string{"Beta high", "Beta low", "Alpha"})
	r.Key(0, ui.KeyEnd)
	requireCommandHighlight(t, r, "Alpha")
	r.Key(0, ui.KeyEnter)
	if chosen != "Alpha" {
		t.Fatalf("trailing separators intercepted choice: %q", chosen)
	}
	{
		next0 := "empty"
		query.Set(next0)
		chosen = ""
	}
	r.Frame()
	check(3, nil)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if chosen != "" || !r.HasText("No results found.") {
		t.Fatalf("separator-only list changed empty state: chosen=%q", chosen)
	}
}

func TestCommandPointerSelectionKeepsNativeInputAndDoesNotOverrideKeyboard(t *testing.T) {
	query, chosen := ui.NewSignal(""), ""
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{OnSelect: func(item CommandItem) {
			v := item.Value
			chosen = v
		}, AutoFocus: true, Items: []CommandItem{{Label: "First"}, {Label: "Second"}, {Label: "Third"}}})
	}), 480, 400)
	second, _ := r.AccessByRole(ui.RoleListItem, "Second")
	r.MoveTo(ui.Point{X: second.Bounds.X + 10, Y: second.Bounds.Y + 10})
	requireCommandHighlight(t, r, "Second")
	r.Key(0, ui.KeyDown)
	r.Frame()
	requireCommandHighlight(t, r, "Third")
	r.ClickAt(ui.Point{X: second.Bounds.X + 10, Y: second.Bounds.Y + 10})
	if chosen != "Second" || !r.Focused("Search commands") {
		t.Fatalf("click: chosen=%q input focus=%v", chosen, r.Focused("Search commands"))
	}
	requireCommandHighlight(t, r, "Second")
}

func TestCommandDisablePointerSelectionRetainsClickAndKeyboard(t *testing.T) {
	query := ui.NewSignal("")
	disableHover := ui.NewSignal(true)
	var picked []string
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{
			AutoFocus: true, DisablePointerSelectionSource: disableHover.Get,
			Items:    []CommandItem{{Label: "First"}, {Label: "Second"}, {Label: "Third"}, {Label: "Locked", Disabled: true}},
			OnSelect: func(item CommandItem) { picked = append(picked, item.Value) },
		})
	}), 480, 400)
	move := func(label string, offset float32) {
		t.Helper()
		row, ok := r.AccessByRole(ui.RoleListItem, label)
		if !ok {
			t.Fatalf("missing option %q", label)
		}
		r.MoveTo(ui.Point{X: row.Bounds.X + offset, Y: row.Bounds.Y + 12})
	}
	move("Second", 12)
	requireCommandHighlight(t, r, "First")
	r.Key(0, ui.KeyDown)
	move("Third", 12)
	requireCommandHighlight(t, r, "Second")
	if len(picked) != 0 {
		t.Fatalf("moving the pointer committed a command: %v", picked)
	}
	if err := r.Click("Third"); err != nil {
		t.Fatal(err)
	}
	requireCommandHighlight(t, r, "Third")
	r.Key(0, ui.KeyEnter)
	if len(picked) != 2 || picked[0] != "Third" || picked[1] != "Third" || !r.Focused("Search commands") {
		t.Fatalf("click and Enter did not each invoke the same item with input focused: %v", picked)
	}
	disableHover.Set(false)
	r.Frame()
	move("Second", 14)
	requireCommandHighlight(t, r, "Second")
	move("Locked", 12)
	requireCommandHighlight(t, r, "Second")
}

func TestCommandDialogHiddenHeaderMetadataAndSelectionClosesOnce(t *testing.T) {
	query, open := ui.NewSignal(""), ui.NewSignal(false)
	var picks []string
	r := ui.NewTester(view(func() {
		// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Button("Open commands").OnClick(func() {
			open.Set(true)
		})
		CommandDialog(open, query, CommandProps{OnSelect: func(item CommandItem) {
			selected := item.Value
			picks = append(picks, selected)
		}, Items: []CommandItem{{Label: "Run task"}}, DialogTitle: "Actions", DialogDescription: "Choose a task"})
	}), 640, 480)
	if err := r.Click("Open commands"); err != nil {
		t.Fatal(err)
	}
	r.Advance(time.Second)
	dialog, ok := r.AccessByRole(ui.RoleDialog, "Actions")
	if !ok || dialog.Description != "Choose a task" {
		t.Fatalf("dialog metadata=%+v", dialog)
	}
	if _, ok := r.AccessByRole(ui.RoleHeading, "Actions"); ok {
		t.Fatal("CommandDialog rendered its screen-reader-only header")
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Close dialog"); ok {
		t.Fatal("CommandDialog close button should be opt-in")
	}
	if !r.Focused("Search commands") {
		t.Fatal("CommandDialog did not focus native input")
	}
	r.KeyPress(0, ui.KeyEnter)
	r.KeyRelease(0, ui.KeyEnter)
	r.Advance(time.Second)
	if open.Get() || len(picks) != 1 || picks[0] != "Run task" || !r.Focused("Open commands") {
		t.Fatalf("dialog open=%v picks=%v return focus=%v", open.Get(), picks, r.Focused("Open commands"))
	}
}

func TestCommandDialogDropsSelectionWhenItsOwnerClosesDuringTheSameBuild(t *testing.T) {
	query, open, active := ui.NewSignal(""), ui.NewSignal(true), "first"
	var picked []string
	r := ui.NewTester(view(func() {
		c := ui.Current()
		c.DisableAnimations()
		CommandDialog(open, query, CommandProps{
			Items:                   []CommandItem{{Label: "First", Key: "first"}, {Label: "Second", Key: "second"}},
			ActiveKey:               ui.NewSignal[string](active),
			DisablePointerSelection: true,
			OnActiveChange:          func(string) { open.Set(false) },
			OnSelect:                func(item CommandItem) { picked = append(picked, item.Key) },
		})
	}), 640, 480)
	requireCommandHighlight(t, r, "First")
	option, ok := r.AccessByRole(ui.RoleListItem, "Second")
	if !ok {
		t.Fatal("missing second command")
	}
	r.ClickAt(ui.Point{X: option.Bounds.X + 16, Y: option.Bounds.Y + 12})
	if open.Get() || len(picked) != 0 {
		t.Fatalf("closing the palette should cancel the queued selection: open=%t picked=%v", open.Get(), picked)
	}
}

func TestCommandOptionsAreNotTabStopsAndBlurClearsComposition(t *testing.T) {
	query := ui.NewSignal("")
	picked := ""
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{OnSelect: func(item CommandItem) {
			value := item.Value
			picked = value
		}, AutoFocus: true, NoFilter: true, Items: []CommandItem{{Label: "First"}, {Label: "Second"}}})
		ui.Button("Next field")
	}), 480, 400)
	r.Key(0, ui.KeyTab)
	if !r.Focused("Next field") {
		t.Fatal("Tab stopped at a virtual command option")
	}
	r.Key(ui.Shift, ui.KeyTab)
	if !r.Focused("Search commands") {
		t.Fatal("Shift+Tab did not return to the native input")
	}
	// MyGo's input method owns Tab during composition. Move focus with the pointer.
	r.Compose("marked", 6)
	if err := r.Click("Next field"); err != nil {
		t.Fatal(err)
	}
	if !r.Focused("Next field") {
		t.Fatal("the next field did not take focus while composing")
	}
	r.Key(ui.Shift, ui.KeyTab)
	if !r.Focused("Search commands") {
		t.Fatal("Shift+Tab did not return to the native input")
	}
	r.Key(0, ui.KeyDown)
	requireCommandHighlight(t, r, "Second")
	r.Key(0, ui.KeyEnter)
	if picked != "Second" {
		t.Fatalf("blur left composition/selection stuck: %q", picked)
	}
}

func TestCommandAncestorDisabledNeverAutoFocusesOrSubmits(t *testing.T) {
	query, picked := ui.NewSignal(""), ""
	r := ui.NewTester(view(func() {
		ui.Button("Enabled outside").AutoFocus()
		ui.Column().Disabled(true).Children(func() {
			Command(query, CommandProps{AutoFocus: true, Items: []CommandItem{{Label: "Unavailable"}}, OnSelect: func(item CommandItem) { picked = item.Value }})
		})
	}), 480, 400)
	if !r.Focused("Enabled outside") {
		t.Fatal("command autofocus escaped its disabled ancestor")
	}
	r.Key(0, ui.KeyEnter)
	r.Type("should not type")
	if query.Get() != "" || picked != "" {
		t.Fatalf("disabled ancestor accepted query=%q pick=%q", query.Get(), picked)
	}
	if _, ok := commandSelected(r); ok {
		t.Fatal("disabled ancestor kept a selected option")
	}
}

func TestCommandCharacterBindingNeverTakesTextInput(t *testing.T) {
	query, picked := ui.NewSignal(""), ""
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{OnSelect: func(item CommandItem) {
			value := item.Value
			picked = value
		}, AutoFocus: true, NoFilter: true, Items: []CommandItem{{Label: "Should not run", Binding: &CommandBinding{Key: ui.KeyK}}}})
	}), 480, 400)
	r.Key(0, ui.KeyK)
	r.Type("k")
	if picked != "" || query.Get() != "k" {
		t.Fatalf("plain character binding intercepted editing: pick=%q query=%q", picked, query.Get())
	}
	if option, _ := r.AccessByRole(ui.RoleListItem, "Should not run"); option.KeyShortcuts != "" {
		t.Fatal("AX advertised a character binding that cannot run")
	}
}

func TestCommandDialogUsesTopThirdAndConstrainedVirtualViewport(t *testing.T) {
	for _, size := range [][2]int{{640, 480}, {400, 240}, {240, 100}, {180, 64}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			query, open := ui.NewSignal(""), ui.NewSignal(true)
			items := make([]CommandItem, 100)
			for i := range items {
				items[i] = CommandItem{Label: fmt.Sprintf("Action %03d", i)}
			}
			r := ui.NewTester(view(func() { CommandDialog(open, query, CommandProps{Items: items, ShowClose: true}) }), float32(size[0]), float32(size[1]))
			r.Advance(time.Second)
			panel, ok := r.AccessByRole(ui.RoleDialog, "Command palette")
			if !ok || panel.Bounds.X < 0 || panel.Bounds.Y < 0 || panel.Bounds.X+panel.Bounds.W > float32(size[0])+1 || panel.Bounds.Y+panel.Bounds.H > float32(size[1])-15 {
				t.Fatalf("palette escaped the remaining viewport: %+v", panel)
			}
			if size[1] >= 240 && math.Abs(float64(panel.Bounds.Y-float32(size[1])/3)) > 1 {
				t.Fatalf("palette top=%g, want third of %d", panel.Bounds.Y, size[1])
			}
			if size[0] == 640 && math.Abs(float64(panel.Bounds.W-448)) > 1 {
				t.Fatalf("default palette width=%g", panel.Bounds.W)
			}
			if panel.Bounds.X < 15 || panel.Bounds.X+panel.Bounds.W > float32(size[0])-15 {
				t.Fatalf("palette lost horizontal viewport margins: %+v", panel)
			}
			r.Key(0, ui.KeyEnd)
			last := requireCommandHighlight(t, r, "Action 099")
			list, _ := r.AccessByRole(ui.RoleList, "Commands")
			if list.Bounds.Y+list.Bounds.H > panel.Bounds.Y+panel.Bounds.H+1 {
				t.Fatalf("list escaped palette: list=%+v panel=%+v", list, panel)
			}
			if size[1] <= 64 && last.Focused {
				t.Fatalf("offscreen option held AX focus: %+v", last)
			}
			closeButton, ok := r.AccessByRole(ui.RoleButton, "Close dialog")
			if !ok {
				t.Fatal("opt-in close button missing")
			}
			input, _ := r.AccessByRole(ui.RoleComboBox, "Search commands")
			if input.Bounds.X+input.Bounds.W > closeButton.Bounds.X || closeButton.Bounds.Y+closeButton.Bounds.H > panel.Bounds.Y+panel.Bounds.H {
				t.Fatalf("close button obscures input or leaves palette: input=%v close=%v panel=%v", input.Bounds, closeButton.Bounds, panel.Bounds)
			}
			if err := r.Click("Close dialog"); err != nil {
				t.Fatal(err)
			}
			if open.Get() {
				t.Fatal("opt-in close button did not close the palette")
			}
		})
	}
}

func TestCommandDialogKeepsOpenAndFitsLogicalCloseWithExplicitWidth(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			var opener ui.Element
			query, open, selections := ui.NewSignal(""), ui.NewSignal(false), 0
			r := ui.NewTester(view(func() {
				// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				ui.Button("Open example").Ref(&opener).OnClick(func() {
					open.Set(true)
				})
				CommandDialog(open, query, CommandProps{
					Items: []CommandItem{{Label: "Run task"}}, Width: 560, ShowClose: true,
					KeepOpenOnSelect: true, ReturnFocus: &opener,
					OnSelect: func(CommandItem) { selections++ },
				})
			}), 252, 230)
			r.SetDirection(direction)
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			if err := r.Click("Open example"); err != nil {
				t.Fatal(err)
			}
			find := func(role ui.AccessRole, name string) ui.Rect {
				t.Helper()
				access, ok := r.AccessByRole(role, name)
				if !ok {
					t.Fatalf("missing %q", name)
				}
				return access.Bounds
			}
			panel := find(ui.RoleDialog, "Command palette")
			search := find(ui.RoleComboBox, "Search commands")
			close := find(ui.RoleButton, "Close dialog")
			list := find(ui.RoleList, "Commands")
			if list.X < panel.X || list.X+list.W > panel.X+panel.W || search.X < panel.X || search.X+search.W > panel.X+panel.W {
				t.Fatalf("explicit width widened the contents beyond the constrained dialog: panel=%v input=%v list=%v", panel, search, list)
			}
			if direction == ui.RightToLeft && close.X+close.W > search.X || direction == ui.LeftToRight && search.X+search.W > close.X {
				t.Fatalf("the close button overlapped the input: close=%v input=%v", close, search)
			}
			r.Type("run")
			r.Key(0, ui.KeyEnter)
			if !open.Get() || selections != 1 || query.Get() != "run" || !r.Focused("Search commands") {
				t.Fatalf("keep-open selection changed focus, query or callbacks: open=%t query=%q selections=%d", open.Get(), query.Get(), selections)
			}
			if err := r.Click("Close dialog"); err != nil {
				t.Fatal(err)
			}
			if open.Get() || !r.Focused("Open example") {
				t.Fatal("the close button did not return focus to the intended opener")
			}
		})
	}
}

func TestCommandPageKeysAccountForDescriptionsAndSectionHeaders(t *testing.T) {
	query := ui.NewSignal("")
	items := make([]CommandItem, 1000)
	for i := range items {
		items[i] = CommandItem{Label: fmt.Sprintf("Command %03d", i), Description: "A second line", Group: fmt.Sprintf("Section %03d", i)}
	}
	r := ui.NewTester(view(func() { Command(query, CommandProps{Items: items, AutoFocus: true, MaxHeight: 160}) }), 480, 400)
	r.Key(0, ui.KeyEnd)
	requireCommandHighlight(t, r, "Command 999")
	r.Key(0, ui.KeyPageUp)
	previous, ok := commandSelected(r)
	if !ok || previous.PosInSet < 998 || previous.PosInSet >= 1000 || previous.Offscreen || !previous.Focused {
		t.Fatalf("PageUp jumped more than the 160-DIP viewport of 76-DIP rows: %+v", previous)
	}
	r.Key(0, ui.KeyPageDown)
	requireCommandHighlight(t, r, "Command 999")
}

func TestCommandScoresKeepSectionsContiguousAndDoNotMoveSeparatorToTop(t *testing.T) {
	query := ui.NewSignal("")
	items := []CommandItem{{Label: "A low", Group: "A"}, {Label: "A high", Group: "A"}, {Separator: true}, {Label: "B middle", Group: "B"}}
	r := ui.NewTester(view(func() {
		Command(query, CommandProps{Items: items, AutoFocus: true, Filter: func(item CommandItem, query string) float64 {
			switch item.Label {
			case "A high":
				return 3
			case "B middle":
				return 2
			default:
				return 1
			}
		}})
	}), 480, 400)
	// An empty upstream search keeps registration order and its separators.
	var emptyNames []string
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleListItem {
			emptyNames = append(emptyNames, info.Name)
		}
	}
	if fmt.Sprint(emptyNames) != "[A low A high B middle]" {
		t.Fatalf("empty search lost registration order: %v", emptyNames)
	}
	query.Set("rank")
	r.Frame()
	var names []string
	groupA := 0
	firstOptionY, separatorY := float32(0), float32(0)
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleListItem {
			names = append(names, info.Name)
			if firstOptionY == 0 {
				firstOptionY = info.Bounds.Y
			}
		}
		if info.Role == ui.RoleHeading && info.Name == "A" {
			groupA++
		}
		if info.Role == ui.RoleSeparator {
			separatorY = info.Bounds.Y
		}
	}
	if fmt.Sprint(names) != "[A high A low B middle]" || groupA != 1 || separatorY != 0 {
		t.Fatalf("scores fragmented a section: options=%v A-headings=%d separatorY=%g firstY=%g", names, groupA, separatorY, firstOptionY)
	}
}

func TestCommandOffscreenOverscanNeverBecomesActiveDescendant(t *testing.T) {
	query := ui.NewSignal("")
	items := make([]CommandItem, 100)
	for i := range items {
		items[i] = CommandItem{Label: fmt.Sprintf("Result %03d", i)}
	}
	r := ui.NewTester(view(func() { Command(query, CommandProps{Items: items, AutoFocus: true, MaxHeight: 160}) }), 480, 400)
	list, _ := r.AccessByRole(ui.RoleList, "Commands")
	// Stay in the list's right padding, so scrolling does not hover an option.
	r.Scroll(ui.Point{X: list.Bounds.X + list.Bounds.W - 2, Y: list.Bounds.Y + 20}, 0, 40)
	first, exists := r.AccessByRole(ui.RoleListItem, "Result 000")
	if !exists || !first.Selected || !first.Offscreen || first.Focused {
		t.Fatalf("overscan option captured AX focus after scroll: %+v", first)
	}
	input, _ := r.AccessByRole(ui.RoleComboBox, "Search commands")
	if !input.Focused || !r.Focused("Search commands") {
		t.Fatal("offscreen active option did not leave AX and keyboard focus on input")
	}
	r.Key(0, ui.KeyHome)
	if first := requireCommandHighlight(t, r, "Result 000"); !first.Focused || first.Offscreen {
		t.Fatalf("Home did not restore visible active descendant: %+v", first)
	}
}
