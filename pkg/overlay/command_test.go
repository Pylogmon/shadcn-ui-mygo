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
		if info.Role == ui.RoleOption && info.Selected {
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
		if info.Role == ui.RoleOption && info.Selected {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("%d selected options", count)
	}
	return selected
}

func TestCommandDefaultActiveKeyWaitsForResultsAndRevealsOnce(t *testing.T) {
	query, initial, loading := "", "target", true
	var items []CommandItem
	var picks []string
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{Items: items, Loading: loading, DefaultActiveKey: initial, AutoFocus: true, MaxHeight: 80,
			OnSelect: func(item CommandItem) { picks = append(picks, item.Value) }})
	}), 480, 340)
	initial, loading = "replacement", false
	r.Frame()
	if _, ok := commandSelected(r); ok {
		t.Fatal("empty results acquired a highlight")
	}
	items = []CommandItem{{Label: "First"}, {Key: "replacement", Label: "Second"}}
	for i := range 16 {
		items = append(items, CommandItem{Label: fmt.Sprintf("Item %d", i)})
	}
	items = append(items, CommandItem{Key: "target", Value: "chosen", Label: "Last"})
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
	query = ""
	r.Frame()
	requireCommandHighlight(t, r, "First")
}

func TestCommandDefaultActiveKeyDefersToControlledSearchAndDisabledOptions(t *testing.T) {
	items := []CommandItem{{Label: "First"}, {Key: "disabled", Label: "Disabled", Disabled: true}, {Label: "Target"}}
	for _, tc := range []struct {
		name, initial, want string
		active              *string
		editWhileLoading    bool
	}{
		{name: "disabled", initial: "disabled", want: "First"},
		{name: "missing", initial: "missing", want: "First"},
		{name: "controlled", initial: "Target", active: new("First"), want: "First"},
		{name: "changed query", initial: "Target", editWhileLoading: true, want: "First"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query, loading := "", tc.editWhileLoading
			r := ui.NewTester(view(func(c *ui.Context) {
				Command(c, &query, CommandProps{Items: items, DefaultActiveKey: tc.initial, ActiveKey: tc.active,
					Loading: loading, AutoFocus: true, NoFilter: true})
			}), 320, 220)
			if loading {
				r.Type("new query")
				loading = false
				r.Frame()
			}
			requireCommandHighlight(t, r, tc.want)
		})
	}
}

func TestCommandSuperArrowsRevealEdgesAndPreserveBindingsAndComposition(t *testing.T) {
	query, selected := "draft", ""
	items := []CommandItem{
		{Label: "Disabled first", Disabled: true}, {Label: "Open", Group: "File"}, {Label: "Close", Group: "File"},
		{Label: "Copy", Group: "Edit"}, {Label: "Paste", Group: "Edit"}, {Label: "Disabled last", Disabled: true},
	}
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{Items: items, NoFilter: true, AutoFocus: true, MaxHeight: 84, DefaultActiveKey: "Close",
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
	if query != "draft" {
		t.Fatalf("edge navigation changed editor text: %q", query)
	}
	r.Compose("中文", 2)
	r.Key(ui.Super, ui.KeyDown)
	requireCommandHighlight(t, r, "Open")
	r.Compose("", 0)
	queryAfterComposition := query
	items[2].Binding = &CommandBinding{Modifiers: ui.Super, Key: ui.KeyDown}
	r.Frame()
	r.Key(ui.Super, ui.KeyDown)
	requireCommandHighlight(t, r, "Open")
	if selected != "Close" || query != queryAfterComposition || !r.Focused("Search commands") {
		t.Fatalf("edge navigation affected a binding or the editor: selection=%q query=%q", selected, query)
	}
}

func TestCommandQueryChangeReportsNativeEditsBeforeFiltering(t *testing.T) {
	query := ""
	var edits, seen []string
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{AutoFocus: true, Items: []CommandItem{{Label: "Open"}, {Label: "日本"}},
			OnQueryChange: func(value string) {
				if query != value {
					t.Fatalf("callback saw native value %q before binding %q", value, query)
				}
				edits = append(edits, value)
				if value == "o" {
					query = "open"
				}
			},
			Filter: func(item CommandItem, value string) float64 {
				seen = append(seen, value)
				return CommandScore(item.Label, value)
			}})
	}), 480, 340)
	r.Type("o")
	if query != "open" || !slices.Equal(edits, []string{"o"}) || len(seen) == 0 || slices.Contains(seen, "o") {
		t.Fatalf("filter did not use the accepted callback state: query=%q edits=%v filters=%v", query, edits, seen)
	}
	requireCommandHighlight(t, r, "Open")
	query = ""
	r.Frame()
	r.Compose("にほん", 3)
	if len(edits) != 1 {
		t.Fatalf("programmatic update or IME preedit notified: %v", edits)
	}
	r.Type("日本")
	if query != "日本" || !slices.Equal(edits, []string{"o", "日本"}) {
		t.Fatalf("IME commit: query=%q edits=%v", query, edits)
	}
	requireCommandHighlight(t, r, "日本")
}

func TestCommandDynamicDisabledResultCannotStayHighlighted(t *testing.T) {
	query := ""
	items := []CommandItem{{Value: "first", Label: "First"}, {Value: "second", Label: "Second"}}
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{AutoFocus: true, Items: items})
	}), 480, 400)
	items[0].Disabled = true
	r.Frame()
	selected, ok := commandSelected(r)
	if !ok || selected.Name != "Second" || selected.Disabled {
		t.Fatalf("highlight did not move off the disabled result: %+v", selected)
	}
	items[1].Disabled = true
	r.Frame()
	r.Key(0, ui.KeyDown)
	if selected, ok := commandSelected(r); ok {
		t.Fatalf("all-disabled list selected an option: %+v", selected)
	}
}

func TestCommandFiltersAfterReadingNativeEditor(t *testing.T) {
	query := "b"
	var filtered []string
	var selections []string
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{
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
	if query != "be" || len(filtered) == 0 {
		t.Fatalf("native edit was not filtered: query=%q queries=%v", query, filtered)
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

func TestCommandReplaysEditorKeysInOrderAgainstTheAcceptedQuery(t *testing.T) {
	items := []CommandItem{{Label: "Alpha"}, {Label: "Beta First"}, {Label: "Beta Disabled", Disabled: true},
		{Label: "Beta Second"}, {Label: "Beta Third"}}
	for _, tc := range []struct {
		name, want string
		queries    []string
		keys       []ui.Key
	}{
		{name: "new query and Enter", want: "Beta First", queries: []string{"beta"}, keys: []ui.Key{ui.KeyEnter}},
		{name: "two arrows then Enter", want: "Beta Third", queries: []string{"beta", "beta", "beta"}, keys: []ui.Key{ui.KeyDown, ui.KeyDown, ui.KeyEnter}},
		{name: "stale arrow and Enter", want: "Beta First", queries: []string{"be", "beta"}, keys: []ui.Key{ui.KeyDown, ui.KeyEnter}},
		{name: "commit supersedes Enter", queries: []string{"be"}, keys: []ui.Key{ui.KeyEnter}},
		{name: "two Enter keys", want: "Beta First", queries: []string{"beta", "beta"}, keys: []ui.Key{ui.KeyEnter, ui.KeyEnter}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := CommandProps{Items: items}
			s := commandState{enabled: true, position: -1}
			s.items, _ = commandEntries(p, "")
			s.ensureActive("")
			for i, key := range tc.keys {
				s.queueEditorAction(key, false, tc.queries[i])
			}
			query := "beta"
			s.items, _ = commandEntries(p, query)
			s.ensureActive(query)
			got := ""
			if i := s.takeSelection(&query, func() {}); i >= 0 {
				got = s.items[i].item.Label
			}
			if got != tc.want || len(s.actions) != 0 {
				t.Fatalf("got %q want %q, leftover actions=%v", got, tc.want, s.actions)
			}
		})
	}
}

func TestCommandEnterDoesNotRunAReplacementForADisabledHighlight(t *testing.T) {
	query := "beta"
	p := CommandProps{Items: []CommandItem{{Label: "Beta First"}, {Label: "Beta Next"}}}
	s := commandState{enabled: true, position: -1}
	s.items, _ = commandEntries(p, query)
	s.ensureActive(query)
	s.queueEditorAction(ui.KeyEnter, false, query)
	p.Items[0].Disabled = true
	s.items, _ = commandEntries(p, query)
	s.ensureActive(query)
	if s.items[s.position].item.Label != "Beta Next" {
		t.Fatal("expected the list to recover its highlight")
	}
	if i := s.takeSelection(&query, func() {}); i >= 0 {
		t.Fatalf("a stale Enter activated a different item: %q", s.items[i].item.Label)
	}
}

func TestCommandEndScrollsHighlightedResultIntoView(t *testing.T) {
	query, selected := "", ""
	items := make([]CommandItem, 300)
	for i := range items {
		items[i] = CommandItem{Value: fmt.Sprint(i), Label: fmt.Sprintf("Command %03d", i)}
	}
	r := ui.NewTester(view(func(c *ui.Context) {
		if value := Command(c, &query, CommandProps{AutoFocus: true, Width: 360, Items: items}); value != "" {
			selected = value
		}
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
	query := ""
	items := make([]CommandItem, 10000)
	for i := range items {
		items[i] = CommandItem{Value: fmt.Sprint(i), Label: fmt.Sprintf("Command %05d", i)}
	}
	items[len(items)-1].Keywords = []string{"unique last"}
	built := 0
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{Items: items, Width: 360, AutoFocus: true, ItemContent: func(row *ui.Context, item CommandItem, active bool) {
			built++
			ui.Text(row, item.Label)
		}})
	}), 480, 400)
	built = 0
	r.Frame()
	if built <= 0 || built > 50 {
		t.Fatalf("one frame built %d of 10000 options; list is not virtual", built)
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
	if _, exists := r.AccessByRole(ui.RoleOption, "Command 00000"); exists {
		t.Fatal("initial option still mounted after virtual jump to End")
	}
	input, _ := r.AccessByRole(ui.RoleComboBox, "Search commands")
	if input.HasPopup != ui.PopupListBox || input.AutoComplete != ui.AutoCompleteList || !input.Expanded || len(input.Controls) != 1 || input.Controls[0] != "Commands" {
		t.Fatalf("combobox/list relationship = %+v", input)
	}
	r.Key(0, ui.KeyHome)
	requireCommandHighlight(t, r, "Command 00000")
	// Actual native scrolling builds a later slice while preserving keyboard focus.
	list, _ := r.AccessByRole(ui.RoleListBox, "Commands")
	r.Scroll(list.Bounds.X+20, list.Bounds.Y+20, 0, 600)
	if _, exists := r.AccessByRole(ui.RoleOption, "Command 00000"); exists {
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
	query = "uniquelast"
	r.Frame()
	result := requireCommandHighlight(t, r, "Command 09999")
	if result.PosInSet != 1 || result.SetSize != 1 || !result.Focused || result.Offscreen {
		t.Fatalf("filtered result did not reset scrolling and AX positions: %+v", result)
	}
}

func TestCommandStableKeysDuplicateValuesAndAsyncChanges(t *testing.T) {
	query := ""
	items := []CommandItem{{Key: "one", Value: "same", Label: "First"}, {Key: "two", Value: "same", Label: "Second"}, {Key: "three", Label: "Third"}}
	var picked []string
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{Items: items, AutoFocus: true, OnSelect: func(item CommandItem) { picked = append(picked, item.Key) }})
	}), 480, 400)
	r.Key(0, ui.KeyDown)
	requireCommandHighlight(t, r, "Second")
	items = []CommandItem{items[1], items[2], items[0]}
	r.Frame()
	requireCommandHighlight(t, r, "Second")
	r.Key(0, ui.KeyEnter)
	r.Frame()
	r.KeyRepeat(0, ui.KeyEnter)
	if len(picked) != 1 || picked[0] != "two" {
		t.Fatalf("duplicate value/stable key selection = %v", picked)
	}
	items = items[1:]
	r.Frame()
	requireCommandHighlight(t, r, "Third")
	query = "First"
	r.Frame()
	requireCommandHighlight(t, r, "First")
	// Server-side filtering keeps even nonmatching labels with NoFilter.
	query = "server query"
	r = ui.NewTester(view(func(c *ui.Context) { Command(c, &query, CommandProps{Items: items, AutoFocus: true, NoFilter: true}) }), 480, 400)
	requireCommandHighlight(t, r, "Third")
}

func TestCommandControlledHighlightKeepsActivationSeparate(t *testing.T) {
	query, active := "", "last"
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
	accept, disableHover := false, true
	var requests, picks []string
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{
			AutoFocus: true, MaxHeight: 160, ActiveKey: &active, Items: items, DisablePointerSelection: disableHover,
			OnActiveChange: func(key string) {
				requests = append(requests, key)
				if accept {
					active = key
				}
			},
			OnSelect: func(item CommandItem) { picks = append(picks, item.Label) },
		})
	}), 480, 400)
	if last := requireCommandHighlight(t, r, "Last"); !last.Focused || last.Offscreen {
		t.Fatalf("initial external highlight was not revealed to accessibility: %+v", last)
	}
	active = "second"
	r.Frame()
	requireCommandHighlight(t, r, "Second")
	r.Key(0, ui.KeyDown)
	requireCommandHighlight(t, r, "Second")
	r.Key(0, ui.KeyEnter)
	if !slices.Equal(requests, []string{"Run project"}) || !slices.Equal(picks, []string{"Second"}) {
		t.Fatalf("rejected arrow request changed Enter target: requests=%v picks=%v", requests, picks)
	}
	if err := r.Click("First"); err != nil {
		t.Fatal(err)
	}
	requireCommandHighlight(t, r, "Second")
	if !slices.Equal(requests, []string{"Run project", "first"}) || !slices.Equal(picks, []string{"Second", "First"}) {
		t.Fatalf("click did not independently activate the requested option: requests=%v picks=%v", requests, picks)
	}
	accept, disableHover = true, false
	r.Frame()
	run, ok := r.AccessByRole(ui.RoleOption, "Run project")
	if !ok || run.Offscreen {
		t.Fatalf("missing visible pointer target: %+v", run)
	}
	r.Move(run.Bounds.X+12, run.Bounds.Y+12)
	requireCommandHighlight(t, r, "Run project")
	query = "first"
	r.Frame()
	requireCommandHighlight(t, r, "First")
	query = "no such command"
	r.Frame()
	r.Key(0, ui.KeyEnter)
	if active != "" || len(picks) != 2 {
		t.Fatalf("empty query result left an executable highlight: active=%q picks=%v", active, picks)
	}
	query = ""
	r.Frame()
	requireCommandHighlight(t, r, "First")
	active = "last"
	last := items[len(items)-1]
	items = items[:len(items)-1]
	r.Frame()
	r.Key(0, ui.KeyEnter)
	if _, ok := commandSelected(r); ok || len(picks) != 2 || active != "last" {
		t.Fatalf("missing external key selected a fallback: active=%q picks=%v", active, picks)
	}
	items = append(items, last)
	r.Frame()
	requireCommandHighlight(t, r, "Last")
	if !slices.Equal(requests, []string{"Run project", "first", "Run project", "first", "", "first"}) || !r.Focused("Search commands") {
		t.Fatalf("controlled highlight requests=%v input focused=%v", requests, r.Focused("Search commands"))
	}
}

func TestCommandDialogControlledHighlightWaitsForLoading(t *testing.T) {
	open, loading := true, true
	query, active, chosen := "", "", ""
	var requests []string
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		CommandDialog(c, &open, &query, CommandProps{
			Items: []CommandItem{{Label: "Alpha"}, {Label: "Beta"}}, Loading: loading,
			ActiveKey: &active,
			OnActiveChange: func(key string) {
				requests = append(requests, key)
				active = key
			},
			OnSelect: func(item CommandItem) { chosen = item.Value },
		})
	}), 480, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Type("beta")
	r.Key(0, ui.KeyEnter)
	if query != "beta" || chosen != "" || len(requests) != 0 || !open {
		t.Fatalf("loading handled highlight or activation: query=%q requests=%v chosen=%q open=%v", query, requests, chosen, open)
	}
	loading = false
	r.Frame()
	requireCommandHighlight(t, r, "Beta")
	loading, query = true, "alpha"
	r.Frame()
	if active != "Beta" || len(requests) != 1 {
		t.Fatalf("loading changed the caller's key: active=%q requests=%v", active, requests)
	}
	loading = false
	r.Frame()
	requireCommandHighlight(t, r, "Alpha")
	r.Key(0, ui.KeyEnter)
	if !slices.Equal(requests, []string{"Beta", "Alpha"}) || chosen != "Alpha" || open {
		t.Fatalf("post-loading Enter did not finish the dialog: requests=%v chosen=%q open=%v", requests, chosen, open)
	}
}

func TestCommandKeyboardLoopBoundsPagesAndNativeEditing(t *testing.T) {
	query := ""
	items := make([]CommandItem, 20)
	for i := range items {
		items[i] = CommandItem{Label: fmt.Sprintf("Option %02d", i), Disabled: i == 1 || i == 19}
	}
	noLoop := false
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{Items: items, AutoFocus: true, MaxHeight: 160, NoLoop: noLoop, NoFilter: true})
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
	noLoop = true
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
	if query != "alpha betXa" {
		t.Fatalf("native caret/text keys were intercepted: %q", query)
	}
	r.Key(ui.Super, ui.KeyA)
	r.Type("new query")
	if query != "new query" {
		t.Fatalf("native select-all was intercepted: %q", query)
	}
}

func TestCommandAltArrowsMoveBetweenEligibleGroups(t *testing.T) {
	query := ""
	chosen := ""
	noLoop := false
	items := []CommandItem{
		{Label: "Quick action"},
		{Label: "Open", Group: "File"},
		{Label: "Close", Group: "File"},
		{Label: "Disabled tool", Group: "Tools", Disabled: true},
		{Label: "Edit locked", Group: "Edit", Disabled: true},
		{Label: "Copy", Group: "Edit"},
		{Label: "Paste", Group: "Edit"},
	}
	r := ui.NewTester(view(func(c *ui.Context) {
		if value := Command(c, &query, CommandProps{Items: items, AutoFocus: true, MaxHeight: 112, NoFilter: true, NoLoop: noLoop}); value != "" {
			chosen = value
		}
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
	noLoop = true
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
	r.Frame()
	r.Key(ui.Alt, ui.KeyDown)
	requireCommandHighlight(t, r, "Open")
	if !r.Focused("Search commands") || chosen != "Quick action" {
		t.Fatalf("group navigation affected editor focus or the explicit binding: %q", chosen)
	}
}

func TestCommandOptInVimBindingsPreserveInputAndCustomBindings(t *testing.T) {
	query := "draft"
	vim := false
	items := []CommandItem{
		{Label: "Open", Group: "File"},
		{Label: "Close", Group: "File"},
		{Label: "Copy", Group: "Edit"},
		{Label: "Paste", Group: "Edit"},
	}
	var picked []string
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{
			Items: items, AutoFocus: true, NoFilter: true, VimBindings: vim,
			OnSelect: func(item CommandItem) { picked = append(picked, item.Value) },
		})
	}), 480, 340)
	r.Key(ui.Ctrl, ui.KeyN)
	requireCommandHighlight(t, r, "Open")
	vim = true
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
	r.Frame()
	r.Key(ui.Ctrl, ui.KeyJ)
	requireCommandHighlight(t, r, "Open")
	if len(picked) != 1 || picked[0] != "Paste" || query != "draft" || !r.Focused("Search commands") {
		t.Fatalf("Vim navigation displaced an explicit binding or edited the query: picked=%v query=%q", picked, query)
	}
	r.Compose("中文", 2)
	r.Key(ui.Ctrl, ui.KeyN)
	requireCommandHighlight(t, r, "Open")
}

func TestCommandBindingsCompositionDisabledAndOnce(t *testing.T) {
	query := ""
	items := []CommandItem{{Value: "first", Label: "First"}, {Value: "run", Label: "Run", Shortcut: "⌘K", Binding: &CommandBinding{Modifiers: ui.Super, Key: ui.KeyK}}, {Label: "Disabled", Disabled: true, Binding: &CommandBinding{Modifiers: ui.Super, Key: ui.KeyD}}}
	var picks []string
	disabled := false
	r := ui.NewTester(view(func(c *ui.Context) {
		if selected := Command(c, &query, CommandProps{Items: items, AutoFocus: true, Disabled: disabled, NoFilter: true}); selected != "" {
			picks = append(picks, selected)
		}
	}), 480, 400)
	r.Key(ui.Super, ui.KeyK)
	r.Frame()
	r.KeyRepeat(ui.Super, ui.KeyK)
	r.Key(ui.Super|ui.Shift, ui.KeyK)
	r.Key(ui.Super, ui.KeyD)
	if len(picks) != 1 || picks[0] != "run" {
		t.Fatalf("shortcut did not activate exactly once with exact modifiers: %v", picks)
	}
	if option, _ := r.AccessByRole(ui.RoleOption, "Run"); option.KeyShortcuts == "" {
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
	queryBeforeDisable := query
	disabled = true
	r.Frame()
	r.Key(ui.Super, ui.KeyK)
	r.Key(0, ui.KeyEnter)
	r.Type("ignored")
	if len(picks) != 2 || query != queryBeforeDisable {
		t.Fatalf("disabled command accepted input: picks=%v query=%q", picks, query)
	}
	if _, ok := commandSelected(r); ok {
		t.Fatal("disabled command retained active option")
	}
}

func TestCommandGroupsCustomContentFilteringEmptyAndLoading(t *testing.T) {
	query := ""
	loading := false
	items := []CommandItem{{Label: "Print", Group: "Documents", Keywords: []string{"paper"}}, {Separator: true}, {Label: "Settings", Description: "Preferences", Group: "Tools", Checked: true}}
	picks := 0
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{Items: items, AutoFocus: true, Loading: loading, LoadingLabel: "Fetching results",
			ItemContent:    func(row *ui.Context, item CommandItem, active bool) { ui.Text(row, "Custom "+item.Label) },
			EmptyContent:   func(c *ui.Context) { ui.Text(c, "Nothing matches").Role(ui.RoleStatus) },
			LoadingContent: func(c *ui.Context) { ui.Text(c, "Fetching results").Role(ui.RoleStatus) },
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
	if _, ok := r.Access("Custom Settings"); !ok {
		t.Fatal("custom row builder not used")
	}
	query = "paper"
	r.Frame()
	requireCommandHighlight(t, r, "Print")
	if _, ok := r.AccessByRole(ui.RoleHeading, "Tools"); ok {
		t.Fatal("empty group was still rendered")
	}
	if _, ok := r.AccessByRole(ui.RoleSeparator, ""); ok {
		t.Fatal("search rendered an orphan separator")
	}
	query = "unmatched"
	r.Frame()
	r.Key(0, ui.KeyEnter)
	if _, ok := r.AccessByRole(ui.RoleStatus, "Nothing matches"); !ok || picks != 0 {
		t.Fatal("empty custom status or inertness failed")
	}
	query, loading = "", true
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
	loading = false
	r.Frame()
	requireCommandHighlight(t, r, "Print")
	query = "match"
	r = ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{Items: items, AutoFocus: true, Filter: func(item CommandItem, query string) float64 {
			if item.Label == "Settings" {
				return 2
			}
			return 1
		}})
	}), 480, 400)
	requireCommandHighlight(t, r, "Settings")
}

func TestCommandLoadingReportsNativeProgress(t *testing.T) {
	query := ""
	loading := true
	var percentage *float64
	picks := 0
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{
			Items: []CommandItem{{Label: "Edit"}}, AutoFocus: true, Loading: loading, LoadingProgress: percentage,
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
	if picks != 0 || query != "Ed" || !r.Focused("Search commands") {
		t.Fatalf("loading submitted a command or blocked the editor: picks=%v query=%q", picks, query)
	}
	for _, step := range []struct{ value, want float64 }{
		{0, 0}, {35, 35}, {100, 100}, {140, 100}, {-1, -1}, {math.NaN(), -1}, {math.Inf(1), -1},
	} {
		percentage = &step.value
		r.Frame()
		checkProgress(step.want)
	}
	loading = false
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
	query := ""
	items := []CommandItem{
		{Label: "Open help", Group: "Help", ForceMount: true},
		{Label: "Locked help", Group: "Help", ForceMount: true, Disabled: true},
		{Label: "Open project", Group: "Projects"},
		{Label: "Close project", Group: "Projects"},
	}
	var picked []string
	const maxHeight = 112
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{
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
	query = "unmatched"
	r.Frame()
	help := requireCommandHighlight(t, r, "Open help")
	status, hasStatus := r.AccessByRole(ui.RoleStatus, "No results found.")
	list, hasList := r.AccessByRole(ui.RoleListBox, "Commands")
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
	if len(picked) != 1 || picked[0] != "Open help" || query != "unmatched" {
		t.Fatalf("the fallback action did not use native selection: picked=%v query=%q", picked, query)
	}
	query = "project"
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
	query, heading := "", "Workspace"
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
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{
			Items: items, AutoFocus: true, MaxHeight: 480, NoLoop: true,
			Groups: map[string]CommandGroup{
				"projects": {Label: heading},
				"files":    {Label: heading},
				"help":     {Label: "Help", ForceMount: true},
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
	heading = "Translated workspace"
	r.Frame()
	requireCommandHighlight(t, r, "Open folder")
	headings := 0
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleHeading && info.Name == heading {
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

	query = "unmatched"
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
	query = "support"
	r.Frame()
	if match := requireCommandHighlight(t, r, "Contact support"); match.SetSize != 3 || match.PosInSet != 1 {
		t.Fatalf("item-specific filtering did not rank the matching support item first: %+v", match)
	}
	if _, found := r.AccessByRole(ui.RoleStatus, "No results found."); found {
		t.Fatal("a real match did not remove the empty status")
	}
}

func TestCommandAlwaysRenderSeparatorsKeepVirtualOptionPositions(t *testing.T) {
	query, chosen := "", ""
	always := CommandItem{Separator: true, AlwaysRender: true}
	items := []CommandItem{
		always,
		{Label: "Alpha", Group: "First group"},
		{Separator: true}, always,
		{Label: "Beta low", Group: "Second group"},
		{Label: "Beta high", Group: "Second group"},
		always,
	}
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{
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
			case ui.RoleOption:
				names = append(names, info.Name)
				if info.PosInSet != len(names) || info.SetSize != len(wantOptions) {
					t.Fatalf("separator changed option position: %+v", info)
				}
			}
		}
		if separators != wantSeparators || !slices.Equal(names, wantOptions) {
			t.Fatalf("query %q has %d separators and options %v, want %d and %v", query, separators, names, wantSeparators, wantOptions)
		}
	}
	check(4, []string{"Alpha", "Beta low", "Beta high"})
	query = "match"
	r.Frame()
	check(3, []string{"Beta high", "Beta low", "Alpha"})
	r.Key(0, ui.KeyEnd)
	requireCommandHighlight(t, r, "Alpha")
	r.Key(0, ui.KeyEnter)
	if chosen != "Alpha" {
		t.Fatalf("trailing separators intercepted choice: %q", chosen)
	}
	query, chosen = "empty", ""
	r.Frame()
	check(3, nil)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if chosen != "" || !r.HasText("No results found.") {
		t.Fatalf("separator-only list changed empty state: chosen=%q", chosen)
	}
}

func TestCommandPointerSelectionKeepsNativeInputAndDoesNotOverrideKeyboard(t *testing.T) {
	query, chosen := "", ""
	r := ui.NewTester(view(func(c *ui.Context) {
		if v := Command(c, &query, CommandProps{AutoFocus: true, Items: []CommandItem{{Label: "First"}, {Label: "Second"}, {Label: "Third"}}}); v != "" {
			chosen = v
		}
	}), 480, 400)
	second, _ := r.AccessByRole(ui.RoleOption, "Second")
	r.Move(second.Bounds.X+10, second.Bounds.Y+10)
	requireCommandHighlight(t, r, "Second")
	r.Key(0, ui.KeyDown)
	r.Frame()
	requireCommandHighlight(t, r, "Third")
	r.ClickAt(second.Bounds.X+10, second.Bounds.Y+10)
	if chosen != "Second" || !r.Focused("Search commands") {
		t.Fatalf("click: chosen=%q input focus=%v", chosen, r.Focused("Search commands"))
	}
	requireCommandHighlight(t, r, "Second")
}

func TestCommandDisablePointerSelectionRetainsClickAndKeyboard(t *testing.T) {
	query := ""
	disableHover := true
	var picked []string
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{
			AutoFocus: true, DisablePointerSelection: disableHover,
			Items:    []CommandItem{{Label: "First"}, {Label: "Second"}, {Label: "Third"}, {Label: "Locked", Disabled: true}},
			OnSelect: func(item CommandItem) { picked = append(picked, item.Value) },
		})
	}), 480, 400)
	move := func(label string, offset float32) {
		t.Helper()
		row, ok := r.AccessByRole(ui.RoleOption, label)
		if !ok {
			t.Fatalf("missing option %q", label)
		}
		r.Move(row.Bounds.X+offset, row.Bounds.Y+12)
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
	disableHover = false
	r.Frame()
	move("Second", 14)
	requireCommandHighlight(t, r, "Second")
	move("Locked", 12)
	requireCommandHighlight(t, r, "Second")
}

func TestCommandDialogHiddenHeaderMetadataAndSelectionClosesOnce(t *testing.T) {
	query, open := "", false
	var picks []string
	r := ui.NewTester(view(func(c *ui.Context) {
		if ui.Button(c, "Open commands").Clicked() {
			open = true
		}
		if selected := CommandDialog(c, &open, &query, CommandProps{Items: []CommandItem{{Label: "Run task"}}, DialogTitle: "Actions", DialogDescription: "Choose a task"}); selected != "" {
			picks = append(picks, selected)
		}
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
	r.Key(0, ui.KeyEnter)
	r.KeyRepeat(0, ui.KeyEnter)
	r.Advance(time.Second)
	if open || len(picks) != 1 || picks[0] != "Run task" || !r.Focused("Open commands") {
		t.Fatalf("dialog open=%v picks=%v return focus=%v", open, picks, r.Focused("Open commands"))
	}
}

func TestCommandDialogDropsSelectionWhenItsOwnerClosesDuringTheSameBuild(t *testing.T) {
	query, open, active := "", true, "first"
	var picked []string
	r := ui.NewTester(view(func(c *ui.Context) {
		c.DisableAnimations()
		if choice := CommandDialog(c, &open, &query, CommandProps{
			Items:                   []CommandItem{{Label: "First", Key: "first"}, {Label: "Second", Key: "second"}},
			ActiveKey:               &active,
			DisablePointerSelection: true,
			OnActiveChange:          func(string) { open = false },
			OnSelect:                func(item CommandItem) { picked = append(picked, item.Key) },
		}); choice != "" {
			picked = append(picked, choice)
		}
	}), 640, 480)
	requireCommandHighlight(t, r, "First")
	option, ok := r.AccessByRole(ui.RoleOption, "Second")
	if !ok {
		t.Fatal("missing second command")
	}
	r.ClickAt(option.Bounds.X+16, option.Bounds.Y+12)
	if open || len(picked) != 0 {
		t.Fatalf("closing the palette should cancel the queued selection: open=%t picked=%v", open, picked)
	}
}

func TestCommandOptionsAreNotTabStopsAndBlurClearsComposition(t *testing.T) {
	query := ""
	picked := ""
	r := ui.NewTester(view(func(c *ui.Context) {
		if value := Command(c, &query, CommandProps{AutoFocus: true, NoFilter: true, Items: []CommandItem{{Label: "First"}, {Label: "Second"}}}); value != "" {
			picked = value
		}
		ui.Button(c, "Next field")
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
	query, picked := "", ""
	r := ui.NewTester(view(func(c *ui.Context) {
		ui.Button(c, "Enabled outside").AutoFocus()
		ui.Column(c).Disabled(true).Children(func() {
			picked = Command(c, &query, CommandProps{AutoFocus: true, Items: []CommandItem{{Label: "Unavailable"}}})
		})
	}), 480, 400)
	if !r.Focused("Enabled outside") {
		t.Fatal("command autofocus escaped its disabled ancestor")
	}
	r.Key(0, ui.KeyEnter)
	r.Type("should not type")
	if query != "" || picked != "" {
		t.Fatalf("disabled ancestor accepted query=%q pick=%q", query, picked)
	}
	if _, ok := commandSelected(r); ok {
		t.Fatal("disabled ancestor kept a selected option")
	}
}

func TestCommandCharacterBindingNeverTakesTextInput(t *testing.T) {
	query, picked := "", ""
	r := ui.NewTester(view(func(c *ui.Context) {
		if value := Command(c, &query, CommandProps{AutoFocus: true, NoFilter: true, Items: []CommandItem{{Label: "Should not run", Binding: &CommandBinding{Key: ui.KeyK}}}}); value != "" {
			picked = value
		}
	}), 480, 400)
	r.TypeKey(0, ui.KeyK, "k")
	if picked != "" || query != "k" {
		t.Fatalf("plain character binding intercepted editing: pick=%q query=%q", picked, query)
	}
	if option, _ := r.AccessByRole(ui.RoleOption, "Should not run"); option.KeyShortcuts != "" {
		t.Fatal("AX advertised a character binding that cannot run")
	}
}

func TestCommandDialogUsesTopThirdAndConstrainedVirtualViewport(t *testing.T) {
	for _, size := range [][2]int{{640, 480}, {400, 240}, {240, 100}, {180, 64}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			query, open := "", true
			items := make([]CommandItem, 100)
			for i := range items {
				items[i] = CommandItem{Label: fmt.Sprintf("Action %03d", i)}
			}
			r := ui.NewTester(view(func(c *ui.Context) { CommandDialog(c, &open, &query, CommandProps{Items: items, ShowClose: true}) }), size[0], size[1])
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
			list, _ := r.AccessByRole(ui.RoleListBox, "Commands")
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
			if open {
				t.Fatal("opt-in close button did not close the palette")
			}
		})
	}
}

func TestCommandDialogKeepsOpenAndFitsLogicalCloseWithExplicitWidth(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			var opener ui.Handle
			query, open, selections := "", false, 0
			r := ui.NewTester(view(func(c *ui.Context) {
				if ui.Button(c, "Open example").Bind(&opener).Clicked() {
					open = true
				}
				CommandDialog(c, &open, &query, CommandProps{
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
			find := func(role ui.Role, name string) ui.Rect {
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
			list := find(ui.RoleListBox, "Commands")
			if list.X < panel.X || list.X+list.W > panel.X+panel.W || search.X < panel.X || search.X+search.W > panel.X+panel.W {
				t.Fatalf("explicit width widened the contents beyond the constrained dialog: panel=%v input=%v list=%v", panel, search, list)
			}
			if direction == ui.RightToLeft && close.X+close.W > search.X || direction == ui.LeftToRight && search.X+search.W > close.X {
				t.Fatalf("the close button overlapped the input: close=%v input=%v", close, search)
			}
			r.Type("run")
			r.Key(0, ui.KeyEnter)
			if !open || selections != 1 || query != "run" || !r.Focused("Search commands") {
				t.Fatalf("keep-open selection changed focus, query or callbacks: open=%t query=%q selections=%d", open, query, selections)
			}
			if err := r.Click("Close dialog"); err != nil {
				t.Fatal(err)
			}
			if open || !r.Focused("Open example") {
				t.Fatal("the close button did not return focus to the intended opener")
			}
		})
	}
}

func TestCommandPageKeysAccountForDescriptionsAndSectionHeaders(t *testing.T) {
	query := ""
	items := make([]CommandItem, 1000)
	for i := range items {
		items[i] = CommandItem{Label: fmt.Sprintf("Command %03d", i), Description: "A second line", Group: fmt.Sprintf("Section %03d", i)}
	}
	r := ui.NewTester(view(func(c *ui.Context) { Command(c, &query, CommandProps{Items: items, AutoFocus: true, MaxHeight: 160}) }), 480, 400)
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
	query := ""
	items := []CommandItem{{Label: "A low", Group: "A"}, {Label: "A high", Group: "A"}, {Separator: true}, {Label: "B middle", Group: "B"}}
	r := ui.NewTester(view(func(c *ui.Context) {
		Command(c, &query, CommandProps{Items: items, AutoFocus: true, Filter: func(item CommandItem, query string) float64 {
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
		if info.Role == ui.RoleOption {
			emptyNames = append(emptyNames, info.Name)
		}
	}
	if fmt.Sprint(emptyNames) != "[A low A high B middle]" {
		t.Fatalf("empty search lost registration order: %v", emptyNames)
	}
	query = "rank"
	r.Frame()
	var names []string
	groupA := 0
	firstOptionY, separatorY := float32(0), float32(0)
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleOption {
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
	query := ""
	items := make([]CommandItem, 100)
	for i := range items {
		items[i] = CommandItem{Label: fmt.Sprintf("Result %03d", i)}
	}
	r := ui.NewTester(view(func(c *ui.Context) { Command(c, &query, CommandProps{Items: items, AutoFocus: true, MaxHeight: 160}) }), 480, 400)
	list, _ := r.AccessByRole(ui.RoleListBox, "Commands")
	// Stay in the list's right padding, so scrolling does not hover an option.
	r.Scroll(list.Bounds.X+list.Bounds.W-2, list.Bounds.Y+20, 0, 40)
	first, exists := r.AccessByRole(ui.RoleOption, "Result 000")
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
