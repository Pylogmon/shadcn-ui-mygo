package display

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestDataTableSelectionPersistsAcrossPagesAndSort(t *testing.T) {
	p := records()
	p.Selectable, p.Searchable = true, true
	var actionRecords []testRecord
	p.SelectionActions = func(selected []testRecord) { actionRecords = selected }
	state := DataTableState{PageSize: 2}
	tt := displayTester(func() { DataTable(&state, p) })
	displayClick(t, tt, "Select row 1")
	if !state.Selection.Has(1) || state.Selection.Len() != 1 {
		t.Fatalf("checkbox selection=%v", state.Selection.PeekKeys())
	}
	checkbox, ok := tt.AccessByRole(ui.RoleCheckBox, "Select row 1")
	if !ok || !checkbox.Checked {
		t.Fatalf("row checkbox did not expose selection: %+v", checkbox)
	}
	tt.Key(0, ui.KeySpace)
	if state.Selection.Has(1) {
		t.Fatal("keyboard Space did not clear the focused row checkbox")
	}
	tt.Key(0, ui.KeySpace)
	if !state.Selection.Has(1) {
		t.Fatal("keyboard Space did not select the focused row checkbox")
	}
	displayClick(t, tt, "Next")
	displayClick(t, tt, "Select row 4")
	if !state.Selection.Has(1) || !state.Selection.Has(4) || len(actionRecords) != 2 {
		t.Fatalf("page selection=%v action=%v", state.Selection.PeekKeys(), actionRecords)
	}
	displayClick(t, tt, "Size")
	if state.Sort.Peek() != (ui.SortOrder{Column: "size"}) || !state.Selection.Has(1) || !state.Selection.Has(4) {
		t.Fatalf("clicking the header title did not sort with keyed selections intact: sort=%+v", state.Sort)
	}
	state.Query.Set("Cat")
	tt.Frame()
	if !tt.HasText("1 of 1 row(s) selected.") {
		t.Fatalf("filtered selection count=%v", tt.Texts())
	}
	displayClick(t, tt, "Clear selection")
	if state.Selection.Len() != 0 || len(actionRecords) != 0 {
		t.Fatalf("clear selection=%d action=%v", state.Selection.Len(), actionRecords)
	}
}

func TestDataTablePageCheckboxIsMixedAndOnlyTogglesCurrentRows(t *testing.T) {
	p := records()
	p.Selectable = true
	var actions []testRecord
	p.SelectionActions = func(selected []testRecord) { actions = selected }
	state := DataTableState{PageSize: 2, Selection: ui.NewSet[any](1, 4)}
	state.List.HeaderCell = func(cell ui.Element, col int) {
		if col == 2 {
			cell.Description("Size in meters")
		}
	}
	tt := displayTester(func() { DataTable(&state, p) })
	pageCheckbox := func() ui.AccessInfo {
		t.Helper()
		box, ok := tt.AccessByRole(ui.RoleCheckBox, "Select page")
		if !ok {
			t.Fatal("missing the native page checkbox")
		}
		return box
	}
	row, _ := tt.AccessByRole(ui.RoleCheckBox, "Select row 1")
	if box := pageCheckbox(); !box.Mixed || !box.Focusable || box.Bounds.Y >= row.Bounds.Y {
		t.Fatalf("partially selected page did not expose a mixed header checkbox: %+v", box)
	}
	if size, ok := tt.AccessByRole(ui.RoleColumnHeader, "Size"); !ok || size.Description != "Size in meters" {
		t.Fatalf("the caller's header customization was lost: %+v", size)
	}
	displayClick(t, tt, "Select page")
	if !pageCheckbox().Checked || !slices.Equal(actions, []testRecord{p.Rows[0], p.Rows[1], p.Rows[3]}) {
		t.Fatalf("selecting the mixed page: selection=%v actions=%v", state.Selection.PeekKeys(), actions)
	}
	tt.Key(0, ui.KeySpace)
	if box := pageCheckbox(); box.Checked || box.Mixed || !box.Focused || state.Selection.Len() != 1 || !state.Selection.Has(4) {
		t.Fatalf("clearing the page lost focus or a different page's selection: box=%+v selection=%v", box, state.Selection.PeekKeys())
	}
	displayClick(t, tt, "Next")
	if !pageCheckbox().Mixed {
		t.Fatal("the page checkbox did not follow the next page")
	}
	state.Query.Set("no matching record")
	tt.Frame()
	if box := pageCheckbox(); !box.Disabled || box.Checked || box.Mixed || state.Selection.Len() != 1 {
		t.Fatalf("no-results page advertised an operable checkbox or changed selection: %+v", box)
	}
}

func TestDataTablePageCheckboxUsesTheCurrentFilterDuringPress(t *testing.T) {
	p := records()
	p.Selectable = true
	state := DataTableState{PageSize: 2}

	tt := displayTester(func() { DataTable(&state, p) })
	box, ok := tt.AccessByRole(ui.RoleCheckBox, "Select page")
	if !ok {
		t.Fatal("missing page checkbox")
	}
	x, y := box.Bounds.X+box.Bounds.W/2, box.Bounds.Y+box.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	state.SetFilter("name", []string{"Bee"})
	tt.Release(ui.Point{X: x, Y: y})
	if state.Selection.Len() != 2 || !state.Selection.Has(1) || !state.Selection.Has(3) || tt.HasText("Ant") {
		t.Fatalf("the header selected old rows after the toolbar filtered the page: selection=%v", state.Selection.PeekKeys())
	}
}

func TestDataTablePagerResizesPagesAndKeepsFocusAtTheBoundaries(t *testing.T) {
	p := records()
	p.Rows = nil
	for i := 1; i <= 56; i++ {
		p.Rows = append(p.Rows, testRecord{ID: i, Name: fmt.Sprintf("Record %d", i)})
	}
	p.Searchable, p.Selectable, p.Height = true, true, 240
	p.Label = "Records"
	state := DataTableState{Page: 3, Selection: ui.NewSet[any](2, 31)}
	tt := ui.NewTester(func() {
		c := ui.Current()
		theme.Apply()
		c.DisableAnimations()
		ui.Column().Style(s.Padding(16)).Children(func() { DataTable(&state, p) })
	}, 1100, 520)
	trigger, ok := tt.AccessByRole(ui.RoleComboBox, "Rows per page")
	if !ok || trigger.Value != "10" || !tt.HasText("Page 4 of 6") {
		t.Fatalf("missing the default page size or count: %+v", trigger)
	}
	clickAccessible(t, tt, ui.RoleComboBox, "Rows per page")
	for _, label := range []string{"10", "20", "25", "30", "40", "50"} {
		if _, ok := tt.AccessByRole(ui.RoleListItem, label); !ok {
			t.Fatalf("missing page size %s", label)
		}
	}
	clickAccessible(t, tt, ui.RoleListItem, "25")
	page, _ := DataRows(&state, p)
	if state.PageSize != 25 || state.Page != 1 || !slices.Contains(page, p.Rows[30]) || !tt.HasText("Page 2 of 3") || !state.Selection.Has(2) || !state.Selection.Has(31) {
		t.Fatalf("resizing did not keep the old top row and selection: page=%d size=%d rows=%v", state.Page, state.PageSize, page)
	}
	box, _ := tt.AccessByRole(ui.RoleTable, "Records")
	tt.Scroll(ui.Point{X: box.Bounds.X + box.Bounds.W/2, Y: box.Bounds.Y + box.Bounds.H/2}, 0, 600)
	if first, _ := state.List.VisibleRows(); first <= 0 {
		t.Fatal("the table did not scroll away from its first row")
	}
	displayClick(t, tt, "Go to last page")
	if state.Page != 2 || !tt.Focused("Page 3 of 3") {
		t.Fatal("the final page did not take focus from its disabled button")
	}
	if first, _ := state.List.VisibleRows(); first != 0 {
		t.Fatalf("the new page inherited the previous page's scroll position: first visible row %d", first)
	}
	displayClick(t, tt, "Go to first page")
	if state.Page != 0 || !tt.Focused("Page 1 of 3") {
		t.Fatal("the first page did not take focus from its disabled button")
	}
	displayClick(t, tt, "Next")
	clickAccessible(t, tt, ui.RoleComboBox, "Rows per page")
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Go to first page") {
		t.Fatal("the wide pager's first-page button was not in keyboard order")
	}
	tt.Resize(600, 520)
	if _, shown := tt.AccessByRole(ui.RoleButton, "Go to first page"); shown || !tt.Focused("Page 2 of 3") {
		t.Fatal("shrinking did not hide the endpoint and preserve focus on the page status")
	}
	tt.Resize(1024, 520)
	if err := tt.Focus("Go to last page"); err != nil {
		t.Fatal(err)
	}
	tt.Resize(1023, 520)
	if !tt.Focused("Page 2 of 3") {
		t.Fatal("hiding the remounted last-page button lost focus")
	}
	tt.Resize(1100, 520)
	if err := tt.Focus("Next"); err != nil {
		t.Fatal(err)
	}
	tt.Resize(600, 520)
	if !tt.Focused("Next") {
		t.Fatal("hiding the endpoints moved focus off a visible button")
	}
	displayClick(t, tt, "Filter rows")
	tt.Type("no results here")
	previous, _ := tt.AccessByRole(ui.RoleButton, "Previous")
	next, _ := tt.AccessByRole(ui.RoleButton, "Next")
	if !tt.HasText("Page 0 of 0") || !previous.Disabled || !next.Disabled || state.Page != 0 {
		t.Fatalf("empty results left an operable page navigation: page=%d previous=%+v next=%+v", state.Page, previous, next)
	}
}

func TestDataTablePageSizeClampsStalePagesWithoutOverflow(t *testing.T) {
	state := DataTableState{Page: math.MaxInt, PageSize: math.MaxInt - 1}
	if pages := state.PageCount(math.MaxInt); pages != 2 {
		t.Fatalf("page count at the largest row count = %d", pages)
	}
	state.SetPageSize(25, math.MaxInt)
	if state.Page != (math.MaxInt-1)/25 || state.PageSize != 25 {
		t.Fatalf("resizing a stale page at the integer limit: page=%d size=%d", state.Page, state.PageSize)
	}
	state.SetPageSize(0, 4)
	if state.Page != (math.MaxInt-1)/25 || state.PageSize != 25 {
		t.Fatal("a nonpositive size mutated the current pagination settings")
	}
	state.SetPageSize(20, 0)
	if state.Page != 0 || state.PageCount(0) != 0 || state.PageSize != 20 {
		t.Fatalf("resizing empty results: page=%d size=%d", state.Page, state.PageSize)
	}
}

func TestDataTableChangedPageContentsReturnToItsFirstRow(t *testing.T) {
	for _, change := range []string{"search", "facet", "sort", "page size"} {
		t.Run(change, func(t *testing.T) {
			p := records()
			p.Rows = nil
			for i := 1; i <= 80; i++ {
				group := "Drop"
				if i%2 == 0 {
					group = "Keep"
				}
				p.Rows = append(p.Rows, testRecord{ID: i, Name: fmt.Sprintf("%s %02d", group, i), Size: i})
			}
			p.Columns[0].FilterValue = func(r testRecord) string { return r.Name[:4] }
			p.Searchable, p.Selectable, p.Height = true, true, 150
			p.Label = "Records"
			state := DataTableState{PageSize: 20, Selection: ui.NewSet[any](1, 2)}
			if change == "facet" {
				state.SetFilter("name", []string{"Drop"})
			}
			tt := displayTester(func() { DataTable(&state, p) })
			body := tableAccess(t, tt, ui.RoleTable, "Records").Bounds
			tt.Scroll(ui.Point{X: body.X + body.W/2, Y: body.Y + body.H/2}, 0, 320)
			before, _ := state.List.VisibleRows()
			if before <= 0 {
				t.Fatal("fixture did not scroll the virtual page")
			}
			state.Selection.Add(21)
			tt.Frame()
			if after, _ := state.List.VisibleRows(); after != before {
				t.Fatalf("selection alone moved the viewport: first=%d, before=%d", after, before)
			}
			firstID := 1
			switch change {
			case "search":
				firstID = 2
				displayClick(t, tt, "Filter rows")
				tt.Type("Keep")
			case "facet":
				firstID = 2
				state.SetFilter("name", []string{"Keep"})
				tt.Frame()
			case "sort":
				firstID = 80
				state.Sort.Set(ui.SortOrder{Column: "size", Descending: true})
				tt.Frame()
			case "page size":
				state.SetPageSize(25, len(p.Rows))
				tt.Frame()
			}
			if after, _ := state.List.VisibleRows(); after != 0 || state.Page != 0 {
				t.Errorf("changed content kept the old scroll position: first=%d, before=%d, page=%d", after, before, state.Page)
			}
			if !tt.HasText(p.Rows[firstID-1].Name) {
				t.Errorf("the changed page did not show its first record: %v", tt.Texts())
			}
			if checkbox := tableAccess(t, tt, ui.RoleCheckBox, "Select page"); checkbox.Mixed != (change != "sort") || checkbox.Checked {
				t.Errorf("page checkbox did not follow the changed page: %+v", checkbox)
			}
			if state.Selection.Len() != 3 || !state.Selection.Has(1) || !state.Selection.Has(2) || !state.Selection.Has(21) {
				t.Error("changing the page contents did not preserve keyed selection")
			}
		})
	}
}

func TestDataTableColumnVisibilityAndCustomRowAction(t *testing.T) {
	p := records()
	p.ShowColumnToggle = true
	clicked := 0
	p.Columns[0].Cell = func(row testRecord) {
		ui.ButtonBase().Label(fmt.Sprintf("Inspect %d", row.ID)).Children(func() { ui.Text(row.Name) }).OnClick(func() {
			clicked = row.ID
		})
	}
	state := DataTableState{}
	tt := displayTester(func() { DataTable(&state, p) })
	displayClick(t, tt, "Inspect 2")
	if clicked != 2 {
		t.Fatal("custom cell action did not run")
	}
	displayClick(t, tt, "Columns")
	if err := tt.ChooseMenuItem("Size"); err != nil {
		t.Fatal(err)
	}
	if !state.Hidden["size"] {
		t.Fatal("column popup did not hide Size")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Size") {
		t.Fatalf("hidden column still rendered: %v", tt.Texts())
	}
	state.SetColumnVisible("name", false)
	tt.Frame()
	if !tt.HasText("No visible columns.") {
		t.Fatalf("all-hidden state %v", tt.Texts())
	}
	state.SetColumnVisible("size", true)
	tt.Frame()
	if !tt.HasText("Size") {
		t.Fatal("column did not return")
	}
}

func TestDataTableCustomCellKeepsTheValueAndControlsAccessible(t *testing.T) {
	p := records()
	p.Label = "Records"
	rows := testSignalValue(p.Rows[:1])
	p.RowsSource = rows.Get
	inspected, editorMounts := 0, 0
	draft, units := ui.NewSignal("draft"), ui.NewSignal("kg")
	p.Columns[0].RowHeader = true
	p.Columns[0].Cell = func(row testRecord) {
		ui.Button("Inspect").OnClick(func() {
			inspected = row.ID
		})
	}
	p.Columns[1].Value = func(row testRecord) string { return fmt.Sprintf("%d %s", row.Size, units.Get()) }
	p.Columns[1].CellSource = func(row func() testRecord) {
		editorMounts++
		ui.TextInput(draft).Label("Edit amount")
		ui.Text(func() string { return fmt.Sprintf("Amount %d", row().Size) })
	}
	state := DataTableState{}
	palette := ui.NewSignal(false)
	tt := displayTester(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			tokens := theme.Light()
			if palette.Get() {
				tokens = theme.Dark()
				tokens.Border = s.RGB(30, 145, 200)
			}
			return tokens
		}).Children(func() { DataTable(&state, p) })
	})
	if _, ok := tt.AccessByRole(ui.RoleRowHeader, "Bee"); !ok {
		t.Error("the custom row header lost its record name")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Bee"); ok {
		t.Error("the row header repeated its record name in a second accessible node")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "2 kg"); !ok {
		t.Error("the custom cell lost its canonical value")
	}
	displayClick(t, tt, "Inspect")
	if inspected != 1 {
		t.Fatal("the row header action was not usable")
	}
	displayClick(t, tt, "Edit amount")
	units.Set("lb")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "2 lb"); !ok || !tt.Focused("Edit amount") {
		t.Error("the accessible value did not update independently of the focused editor")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "2 kg"); ok {
		t.Error("the cell retained its previous accessible value")
	}
	rows.Set([]testRecord{{ID: 1, Name: "Bee", Size: 8}})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "8 lb"); !ok || !tt.Focused("Edit amount") || !tt.HasText("Amount 8") {
		t.Fatal("updating a record did not update its value in the retained native cell")
	}
	mounts := editorMounts
	palette.Set(true)
	tt.Frame()
	if editorMounts != mounts || !tt.Focused("Edit amount") {
		t.Fatalf("restyling disturbed the native cell editor: mounts=%d/%d", mounts, editorMounts)
	}
	table := tableAccess(t, tt, ui.RoleTable, "Records")
	header := tableAccess(t, tt, ui.RoleColumnHeader, "Size")
	pixel := tt.Image().RGBAAt(int(table.Bounds.X+table.Bounds.W)-8, int(header.Bounds.Y+header.Bounds.H))
	if pixel != (color.RGBA{30, 145, 200, 255}) {
		t.Fatalf("the native header separator kept the original palette: %v", pixel)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ready")
	if draft.Get() != "ready" {
		t.Fatalf("the cell editor stopped receiving input: %q", draft.Get())
	}
}

func TestDataTableColumnActionsAreKeyboardOperableAndRestoreFocus(t *testing.T) {
	p := records()
	p.ShowColumnToggle, p.Selectable = true, true
	p.Columns[0].AlwaysVisible = true
	p.Columns = append(p.Columns, DataColumn[testRecord]{
		ID: "preview", Title: "Preview", AlwaysVisible: true,
		Cell: func(r testRecord) { ui.Text(r.Name) },
	})
	state := DataTableState{Selection: ui.NewSet[any](1)}
	var sortOrder *ui.Signal[[]ui.SortOrder] = testSignalValue(*new([]ui.SortOrder))
	state.List.SortBy = sortOrder
	tt := displayTester(func() { DataTable(&state, p) })
	const menu = "Column options for Size"
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, menu); !ok {
		t.Fatal("missing a native menu for the sortable column")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Column options for Preview"); ok {
		t.Fatal("a protected display-only column offered sorting actions")
	}
	menuFocused := func() bool {
		node, _ := tt.AccessByRole(ui.RoleMenuButton, menu)
		return node.Focused
	}
	for i := 0; i < 12 && !menuFocused(); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !menuFocused() {
		t.Fatal("Tab did not reach the column menu")
	}
	tt.Key(0, ui.KeyEnter)
	_, hasDescending := tt.AccessByRole(ui.RoleMenuItem, "Desc")
	if state.Sort.Peek().Column != "" || !hasDescending {
		trigger, _ := tt.AccessByRole(ui.RoleMenuButton, menu)
		t.Fatalf("opening the column menu unexpectedly sorted or had no descending action: sort=%+v menu=%v expanded=%t focused=%t visible Desc=%t", state.Sort, tt.Menu(), trigger.Expanded, trigger.Focused, tt.HasText("Desc"))
	}
	tt.Key(0, ui.KeyEscape)
	_, hasDescending = tt.AccessByRole(ui.RoleMenuItem, "Desc")
	if hasDescending || !menuFocused() || state.Sort.Peek().Column != "" {
		t.Fatal("Escape did not close the menu and return focus without sorting")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	header, _ := tt.AccessByRole(ui.RoleColumnHeader, "Size")
	rows, _ := DataRows(&state, p)
	if header.Sort != ui.SortDescending || rows[0].ID != 4 || !slices.Equal(sortOrder.Get(), []ui.SortOrder{state.Sort.Peek()}) || !state.Selection.Has(1) || !menuFocused() {
		t.Fatalf("descending: state=%+v header sort=%v rows=%v selected=%t focused=%t", state.Sort, header.Sort, rows, state.Selection.Has(1), menuFocused())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, visible := tt.AccessByRole(ui.RoleColumnHeader, "Size"); visible || !state.Hidden["size"] || !tt.Focused("Columns") {
		t.Fatalf("hiding the active header did not return focus to Columns: hidden=%v", state.Hidden)
	}
	tt.Key(0, ui.KeyEnter)
	if err := tt.ChooseMenuItem("Size"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	header, visible := tt.AccessByRole(ui.RoleColumnHeader, "Size")
	if !visible || header.Sort != ui.SortDescending {
		t.Fatalf("restoring the hidden sorted column lost its sort state: %+v", header)
	}
	displayClick(t, tt, "Column options for Name")
	if _, hide := tt.AccessByRole(ui.RoleMenuItem, "Hide"); hide {
		t.Fatal("the protected column offered a Hide action")
	}
}

func TestDataRowsUsesNativeMultiColumnSortAndStableTies(t *testing.T) {
	p := records()
	p.Rows = append(p.Rows, testRecord{ID: 5, Name: "Bee", Size: 3})
	order := testSignalValue([]ui.SortOrder{{Column: "name"}, {Column: "size", Descending: true}})
	state := DataTableState{}
	state.List.SortBy = order
	rows, _ := DataRows(&state, p)
	var ids []int
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	if !slices.Equal(ids, []int{2, 3, 5, 1, 4}) || state.Sort.Peek() != order.Get()[0] {
		t.Fatalf("the native sort priority did not reach the row model: ids=%v first sort=%+v", ids, state.Sort)
	}
}

func TestDataTableFacetFiltersComposeAndCountAlternatives(t *testing.T) {
	p := records()
	state := DataTableState{Page: 1, PageSize: 2}
	state.SetFilter("name", []string{"Bee"})
	rows, total := DataRows(&state, p)
	if total != 2 || state.Page != 0 || len(rows) != 2 {
		t.Fatalf("facet result=%v total=%d page=%d", rows, total, state.Page)
	}
	facets := DataFacetValues(&state, p, "name")
	if !slices.Equal(facets, []DataFacet{{"Ant", 1}, {"Bee", 2}, {"Cat", 1}}) {
		t.Fatalf("facet counts=%+v", facets)
	}
	state.SetFilter("size", []string{"3"})
	rows, total = DataRows(&state, p)
	if total != 1 || rows[0].ID != 3 {
		t.Fatalf("AND filters=%v total=%d", rows, total)
	}
	state.Query.Set("Bee")
	facets = DataFacetValues(&state, p, "size")
	if !slices.Equal(facets, []DataFacet{{"2", 1}, {"3", 1}}) {
		t.Fatalf("global-filtered alternatives=%+v", facets)
	}
	state.SetFilter("size", nil)
	tt := displayTester(func() {
		DataTableFacetFilter(&state, "size", "Sizes", DataFacetValues(&state, p, "size"))
		DataTable(&state, p)
	})
	displayClick(t, tt, "Sizes")
	if err := tt.ChooseMenuItem("3"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(state.Filters["size"], []string{"3"}) {
		t.Fatalf("popup facet filter=%v", state.Filters)
	}
	rows, total = DataRows(&state, p)
	if total != 1 || rows[0].ID != 3 {
		t.Fatalf("popup did not filter=%v", rows)
	}
}

func TestDataTableSearchInputAndFallbackSelectionIdentity(t *testing.T) {
	p := records()
	p.Key = nil
	p.Selectable = true
	p.Searchable = true
	state := DataTableState{PageSize: 2}
	tt := displayTester(func() { DataTable(&state, p) })
	displayClick(t, tt, "Select row 0")
	displayClick(t, tt, "Next")
	displayClick(t, tt, "Select page")
	if !state.Selection.Has(0) || !state.Selection.Has(2) || !state.Selection.Has(3) || state.Selection.Has(1) {
		t.Fatalf("fallback keys=%v", state.Selection.PeekKeys())
	}
	displayClick(t, tt, "Filter rows")
	tt.Type("Ant")
	if state.Page != 0 || !tt.HasText("Ant") || tt.HasText("Cat") {
		t.Fatalf("search page=%d texts=%v", state.Page, tt.Texts())
	}
	if !state.Selection.Has(0) || !state.Selection.Has(3) {
		t.Fatal("filtering lost nonvisible source selections")
	}
}
