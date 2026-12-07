package display

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type DataColumn[T any] struct {
	ID, Title string
	Value     func(T) string
	Compare   func(T, T) int
	Width     float32
	// Cell composes arbitrary native content, including row actions/editors.
	// Value remains the sort/search/accessibility representation of that cell.
	Cell func(T)
	// CellSource mounts with a live record reader so text and controls can
	// follow record changes while keeping the same native element.
	CellSource  func(func() T)
	FilterValue func(T) string
	// Filter overrides exact-match OR filtering for this column.
	Filter                                      func(T, []string) bool
	MinWidth, MaxWidth                          float32
	Align                                       mygostyle.Alignment
	Fixed, RowHeader, Unsortable, AlwaysVisible bool
}

// DataTableState owns sorting, column filters/visibility, selection and paging.
// Selection uses stable, comparable row keys. Supply Key when source rows may
// be inserted/replaced; otherwise selection follows their original indices.
type DataTableState struct {
	Query          *ui.Signal[string]
	Sort           *ui.Signal[ui.SortOrder]
	Page, PageSize int
	List           TableViewState
	Hidden         map[string]bool
	Filters        map[string][]string
	Selection      *ui.Set[any]
	revision       *ui.Signal[uint64]
}
type DataTableProps[T any] struct {
	Columns []DataColumn[T]
	Rows    []T
	// RowsSource supplies the current data to filtering, paging and selection.
	// Give Key a stable record identity when the source can change.
	RowsSource                   func() []T
	Key                          func(T) any
	Search                       func(T, string) bool
	Label                        string
	Searchable, ShowColumnToggle bool
	// Selectable enables row checkboxes and a mixed-state header checkbox
	// that toggles the current page without changing other pages' selection.
	Selectable        bool
	FilterPlaceholder string
	// SelectionActions receives selected records from the complete source, not
	// just the visible page. The caller decides what each action does.
	SelectionActions func([]T)
	Toolbar          func()
	Height           float32
}
type DataFacet struct {
	Value string
	Count int
}
type dataRecord[T any] struct {
	value T
	index int
}

func dataColumnID[T any](col DataColumn[T]) string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
}
func columnFilterValue[T any](col DataColumn[T], row T) string {
	if col.FilterValue != nil {
		return col.FilterValue(row)
	}
	if col.Value != nil {
		return col.Value(row)
	}
	return ""
}
func (s *DataTableState) init() {
	if s.Query == nil {
		s.Query = ui.NewSignal("")
	}
	if s.Sort == nil {
		s.Sort = ui.NewSignal(ui.SortOrder{})
	}
	if s.Selection == nil {
		s.Selection = ui.NewSet[any]()
	}
	if s.revision == nil {
		s.revision = ui.NewSignal(uint64(0))
	}
	if s.List.Scroll == nil {
		s.List.Scroll = ui.NewScrollState()
	}
}
func (s *DataTableState) notify() {
	s.init()
	s.revision.Update(func(v uint64) uint64 { return v + 1 })
}
func (s *DataTableState) track() {
	s.init()
	_ = s.revision.Get()
}
func (s *DataTableState) SetPage(page int) {
	s.Page = max(0, page)
	s.notify()
}

func (s *DataTableState) SetFilter(column string, values []string) {
	if s.Filters == nil {
		s.Filters = map[string][]string{}
	}
	if len(values) == 0 {
		delete(s.Filters, column)
	} else {
		s.Filters[column] = slices.Clone(values)
	}
	s.Page = 0
	s.notify()
}
func (s *DataTableState) SetColumnVisible(column string, visible bool) {
	if s.Hidden == nil {
		s.Hidden = map[string]bool{}
	}
	if visible {
		delete(s.Hidden, column)
	} else {
		s.Hidden[column] = true
	}
	s.notify()
}
func dataTableQuery(query string) string { return strings.ToLower(strings.TrimSpace(query)) }

func (p DataTableProps[T]) rows() []T {
	if p.RowsSource != nil {
		return p.RowsSource()
	}
	return p.Rows
}

func dataFiltered[T any](state *DataTableState, p DataTableProps[T], except string) []dataRecord[T] {
	source := p.rows()
	rows := make([]dataRecord[T], 0, len(source))
	state.track()
	query := dataTableQuery(state.Query.Get())
	for index, row := range source {
		match := query == ""
		if !match && p.Search != nil {
			match = p.Search(row, query)
		} else if !match {
			for _, col := range p.Columns {
				if col.Value != nil && strings.Contains(strings.ToLower(col.Value(row)), query) {
					match = true
					break
				}
			}
		}
		if !match {
			continue
		}
		for _, col := range p.Columns {
			id := dataColumnID(col)
			values := state.Filters[id]
			if id == except || len(values) == 0 {
				continue
			}
			accepted := false
			if col.Filter != nil {
				accepted = col.Filter(row, values)
			} else {
				accepted = slices.Contains(values, columnFilterValue(col, row))
			}
			if !accepted {
				match = false
				break
			}
		}
		if match {
			rows = append(rows, dataRecord[T]{row, index})
		}
	}
	return rows
}
func dataRecords[T any](state *DataTableState, p DataTableProps[T]) ([]dataRecord[T], []dataRecord[T]) {
	rows := dataFiltered(state, p, "")
	sortDataRecords(state, p.Columns, rows)
	start := state.pageStart(len(rows))
	end := start + min(state.pageSize(), len(rows)-start)
	return rows[start:end], rows
}

// DataRows returns the filtered, stable-sorted visible page without changing
// caller data. Filters combine with AND across columns, OR within a column.
func DataRows[T any](state *DataTableState, p DataTableProps[T]) ([]T, int) {
	page, all := dataRecords(state, p)
	current := state.pageStart(len(all)) / state.pageSize()
	if state.Page != current {
		state.SetPage(current)
	}
	if state.List.SortBy != nil {
		orders := state.List.SortBy.Peek()
		sort := ui.SortOrder{}
		if len(orders) != 0 {
			sort = orders[0]
		}
		state.Sort.Set(sort)
	}
	rows := make([]T, len(page))
	for i, row := range page {
		rows[i] = row.value
	}
	return rows, len(all)
}

// DataFacetValues counts values after global/other-column filters, ignoring
// the column's own filter so the user can add alternatives without losing them.
func DataFacetValues[T any](state *DataTableState, p DataTableProps[T], column string) []DataFacet {
	var target *DataColumn[T]
	for i := range p.Columns {
		if dataColumnID(p.Columns[i]) == column {
			target = &p.Columns[i]
			break
		}
	}
	if target == nil {
		return nil
	}
	counts := map[string]int{}
	for _, row := range dataFiltered(state, p, column) {
		counts[columnFilterValue(*target, row.value)]++
	}
	values := make([]DataFacet, 0, len(counts))
	for value, count := range counts {
		values = append(values, DataFacet{value, count})
	}
	slices.SortFunc(values, func(a, b DataFacet) int { return cmp.Compare(a.Value, b.Value) })
	return values
}

func tableAction[V ui.StringValue](label V, disabled bool) ui.Element {
	tokens := theme.TokensReader()
	e := motion.ApplyTransition(ui.ButtonBase().Style(mygostyle.Height(32), mygostyle.Padding(0, 12, 0, 12),
		mygostyle.Radius(func() float32 { return tokens().RadiusMD() }), mygostyle.BorderWidth(1),
		mygostyle.BorderColor(func() mygostyle.Color { return tokens().Border }),
		mygostyle.TextColor(func() mygostyle.Color { return tokens().Foreground })).Disabled(disabled))
	e.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		return mygostyle.Hover(mygostyle.Background(tokens().Accent))
	}))
	return e.Children(func() { ui.Text(label).Style(mygostyle.FontSize(13)) })
}
func dataRecordKey[T any](p DataTableProps[T], row dataRecord[T]) any {
	if p.Key != nil {
		key := p.Key(row.value)
		if key != nil && !reflect.ValueOf(key).Comparable() {
			return fmt.Sprint(key)
		}
		return key
	}
	return row.index
}

func dataPageCheckbox[T any](state *DataTableState, p DataTableProps[T], rows func() []dataRecord[T]) {
	read := func() ui.CheckState {
		page := rows()
		count := 0
		for _, row := range page {
			if state.Selection.Has(dataRecordKey(p, row)) {
				count++
			}
		}
		if count == 0 {
			return ui.CheckOff
		}
		if count == len(page) {
			return ui.CheckOn
		}
		return ui.CheckMixed
	}
	value := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(v, _ ui.CheckState) { value.Set(v) })
	control.CheckboxState(value, "Select page", control.CheckboxProps{Content: func() {}}).
		Disabled(func() bool { return len(rows()) == 0 }).OnChange(func() {
		checked := value.Peek() == ui.CheckOn
		for _, row := range rows() {
			key := dataRecordKey(p, row)
			if checked {
				state.Selection.Add(key)
			} else {
				state.Selection.Delete(key)
			}
		}
	})
}

func DataTableFacetFilter(state *DataTableState, column, label string, options []DataFacet) ui.Element {
	return tableAction(func() string {
		state.track()
		if count := len(state.Filters[column]); count > 0 {
			return fmt.Sprintf("%s (%d)", label, count)
		}
		return label
	}, false).Menu(func(m *ui.Menu) {
		for _, option := range options {
			on := slices.Contains(state.Filters[column], option.Value)
			m.Item(option.Value).ID(column + ":" + option.Value).Checked(on).Subtitle(fmt.Sprintf("%d matching rows", option.Count)).
				OnClick(func() {
					values := slices.Clone(state.Filters[column])
					if at := slices.Index(values, option.Value); at >= 0 {
						values = slices.Delete(values, at, at+1)
					} else {
						values = append(values, option.Value)
					}
					state.SetFilter(column, values)
				})
		}
		if len(state.Filters[column]) > 0 {
			m.Separator()
			m.Item("Clear filter").ID("clear:" + column).OnClick(func() { state.SetFilter(column, nil) })
		}
	})
}

func DataTable[T any](state *DataTableState, p DataTableProps[T]) ui.Element {
	if state == nil {
		panic("display.DataTable: state is required")
	}
	state.init()
	tokens := theme.TokensReader()
	look := func() tableStyle { return tableStyleFor(tokens().Style) }
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12))
	type result struct {
		page, all []dataRecord[T]
		keys      []any
		values    map[any]T
	}
	records := ui.NewMemoFunc(func() result {
		page, all := dataRecords(state, p)
		keys := make([]any, 0, len(page))
		values := make(map[any]T, len(page))
		for _, row := range page {
			key := dataRecordKey(p, row)
			keys = append(keys, key)
			if _, exists := values[key]; !exists {
				values[key] = row.value
			}
		}
		return result{page, all, keys, values}
	}, nil)
	rows := func() []dataRecord[T] { return records.Get().page }
	keys := func() []any { return records.Get().keys }
	total := func() int { return len(records.Get().all) }
	ui.Watch(func() int { return state.pageStart(total()) / state.pageSize() }, func(page, _ int) {
		if page != state.Page {
			state.SetPage(page)
		}
	})
	return root.Children(func() {
		var columnsButton ui.Element
		if p.Searchable || p.ShowColumnToggle || p.Toolbar != nil {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).Children(func() {
				if p.Searchable {
					placeholder := p.FilterPlaceholder
					if placeholder == "" {
						placeholder = "Filter rows…"
					}
					ui.TextInputBase(state.Query).Placeholder(placeholder).OnChange(func() { state.SetPage(0) }).
						Label("Filter rows").Style(mygostyle.Height(34), mygostyle.Width(260), mygostyle.MaxWidth(mygostyle.Percent(65)),
						mygostyle.Padding(0, 10), mygostyle.Radius(func() float32 { return tokens().RadiusMD() }),
						mygostyle.BorderWidth(1), mygostyle.BorderColor(func() mygostyle.Color { return tokens().Input }))
				}
				if p.Toolbar != nil {
					p.Toolbar()
				}
				ui.Box().Style(mygostyle.Grow(1))
				if p.ShowColumnToggle {
					columnsButton = tableAction("Columns", false).Menu(func(m *ui.Menu) {
						for _, col := range p.Columns {
							id := dataColumnID(col)
							on := !state.Hidden[id] || col.AlwaysVisible
							m.Item(col.Title).ID(id).Checked(on).Disabled(col.AlwaysVisible).
								OnClick(func() { state.SetColumnVisible(id, !on) })
						}
					})
				}
			})
		}
		visible := func() string {
			state.track()
			var key strings.Builder
			for _, col := range p.Columns {
				if !state.Hidden[dataColumnID(col)] || col.AlwaysVisible {
					key.WriteByte('1')
				} else {
					key.WriteByte('0')
				}
			}
			return key.String()
		}
		ui.DynamicOn(visible, func(signature string) {
			var columns []ui.TableColumn
			var indexes []int
			if p.Selectable {
				columns = append(columns, ui.TableColumn{ID: "__selection", Width: 54, Fixed: true})
				indexes = append(indexes, -1)
			}
			for n, col := range p.Columns {
				if signature[n] == '0' {
					continue
				}
				columns = append(columns, ui.TableColumn{ID: dataColumnID(col), Title: col.Title, Width: col.Width, MinWidth: col.MinWidth, MaxWidth: col.MaxWidth,
					Align: col.Align, Fixed: col.Fixed, RowHeader: col.RowHeader, Sortable: col.sortable()})
				indexes = append(indexes, n)
			}
			if len(columns) == 0 {
				ui.Text("No visible columns.").Style(mygostyle.Padding(20), mygostyle.TextColor(func() mygostyle.Color { return tokens().MutedForeground }))
				return
			}
			settings := state.List
			settings.Sort = state.Sort
			if p.Selectable {
				settings.Selection = state.Selection
			}
			header := settings.HeaderCell
			settings.HeaderCell = func(cell ui.Element, col int) {
				if index := indexes[col]; index < 0 {
					cell.Label("Select")
					dataPageCheckbox(state, p, rows)
				} else {
					dataColumnActions(cell, columnsButton, state, p.Columns[index])
				}
				if header != nil {
					header(cell, col)
				}
			}
			table := virtualTable(&settings, columns, keys, func(key any) any { return key }, func(body ui.Element, key any, col int) {
				index := indexes[col]
				if index < 0 {
					selected := ui.NewSignal(state.Selection.Has(key))
					ui.Watch(func() bool { return state.Selection.Has(key) }, func(on, _ bool) { selected.Set(on) })
					control.Checkbox(selected, fmt.Sprintf("Select row %v", key), control.CheckboxProps{Content: func() {}}).
						OnChange(func() {
							if selected.Peek() {
								state.Selection.Add(key)
							} else {
								state.Selection.Delete(key)
							}
						})
					return
				}
				column := p.Columns[index]
				initial := ui.Untrack(func() T { return records.Get().values[key] })
				value := func() T {
					if row, ok := records.Get().values[key]; ok {
						return row
					}
					return initial
				}
				if column.Cell == nil && column.CellSource == nil {
					if column.Value != nil {
						ui.Text(func() string { return column.Value(value()) })
					}
					return
				}
				if column.Value != nil {
					body.Label(func() string { return column.Value(value()) })
					if column.RowHeader {
						// The native row header uses this label when naming itself.
						body.Role(ui.RoleNone)
					} else {
						body.Role(ui.RoleGroup)
					}
				}
				switch {
				case column.CellSource != nil:
					column.CellSource(value)
				case p.RowsSource != nil:
					record := ui.NewMemoFunc(value, func(a, b T) bool { return reflect.DeepEqual(a, b) })
					ui.Dynamic(func() {
						current := record.Get()
						ui.Untrack(func() struct{} {
							column.Cell(current)
							return struct{}{}
						})
					})
				default:
					column.Cell(initial)
				}
			})
			nativeRows := settings.rows
			state.List.rows = nativeRows
			ui.OnCleanup(func() {
				if state.List.rows == nativeRows {
					state.List.rows = nil
				}
			})
			ui.WatchFunc(keys, func(keys, previous []any) {
				if len(keys) != 0 && len(previous) != 0 {
					nativeRows.ScrollTo(0, mygostyle.Start)
				}
			}, slices.Equal)
			table.Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(func() float32 {
				if tableFinite(p.Height) && p.Height > 0 {
					return p.Height
				}
				return look().virtualHeight(max(len(rows()), 1), &settings)
			}), mygostyle.BorderWidth(1), mygostyle.BorderColor(func() mygostyle.Color { return tokens().Border }),
				mygostyle.Radius(func() float32 { return tokens().Radius })).Label(p.Label)
		})
		ui.WatchFunc(records.Get, func(_, _ result) { state.List.Scroll.ScrollTo(state.List.Scroll.X(), 0) }, nil)
		ui.Show(func() bool { return total() == 0 }, func() { Typography("No results.", Muted) })
		if p.Selectable {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).Children(func() {
				ui.Text(func() string {
					count := 0
					all := records.Get().all
					for _, row := range all {
						if state.Selection.Has(dataRecordKey(p, row)) {
							count++
						}
					}
					return fmt.Sprintf("%d of %d row(s) selected.", count, len(all))
				}).Style(mygostyle.Grow(1), mygostyle.FontSize(13), mygostyle.TextColor(func() mygostyle.Color { return tokens().MutedForeground }))
				tableAction("Clear selection", false).Disabled(func() bool { return state.Selection.Len() == 0 }).
					OnClick(func() { state.Selection.Clear() })
				if p.SelectionActions != nil {
					ui.Dynamic(func() {
						var selected []T
						for i, row := range p.rows() {
							if state.Selection.Has(dataRecordKey(p, dataRecord[T]{row, i})) {
								selected = append(selected, row)
							}
						}
						p.SelectionActions(selected)
					})
				}
			})
		}
		dataTablePager(state, total)
	})
}
