package display

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
)

func (column DataColumn[T]) sortable() bool {
	return !column.Unsortable && !column.RowHeader && (column.Compare != nil || column.Value != nil)
}

func sortDataRecords[T any](state *DataTableState, columns []DataColumn[T], rows []dataRecord[T]) {
	orders := []ui.SortOrder{state.Sort}
	if state.List.SortBy != nil {
		orders = *state.List.SortBy
		state.Sort = ui.SortOrder{}
		if len(orders) > 0 {
			state.Sort = orders[0]
		}
	}
	type comparison struct {
		compare    func(T, T) int
		descending bool
	}
	var comparisons []comparison
	for _, order := range orders {
		if order.Column == "" {
			continue
		}
		for _, column := range columns {
			if dataColumnID(column) != order.Column || !column.sortable() {
				continue
			}
			fn := column.Compare
			if fn == nil && column.Value != nil {
				value := column.Value
				fn = func(a, b T) int { return cmp.Compare(value(a), value(b)) }
			}
			comparisons = append(comparisons, comparison{fn, order.Descending})
			break
		}
	}
	if len(comparisons) == 0 {
		return
	}
	slices.SortStableFunc(rows, func(a, b dataRecord[T]) int {
		for _, column := range comparisons {
			left, right := a.value, b.value
			if column.descending {
				left, right = right, left
			}
			if result := column.compare(left, right); result != 0 {
				return result
			}
		}
		return 0
	})
}

func (s *DataTableState) sortColumn(id string, descending bool) {
	s.Sort = ui.SortOrder{Column: id, Descending: descending}
	if s.List.SortBy != nil {
		*s.List.SortBy = []ui.SortOrder{s.Sort}
	}
}

func dataColumnActions[T any](c *ui.Context, cell, columnsButton ui.Element, state *DataTableState, column DataColumn[T]) {
	sortable := column.sortable()
	hideable := columnsButton.Valid() && !column.AlwaysVisible
	if !sortable && !hideable {
		return
	}
	id, title := dataColumnID(column), column.Title
	if title == "" {
		title = id
	}
	// The table's own title and sort indicator retain their direct-click and
	// drag behavior. The menu has a stable target at the logical end.
	cell.PaddingEnd(34)
	trigger := control.Button(c.Key("data-table-column-menu"), "", control.ButtonProps{
		Label: "Column options for " + title, Icon: outlined.MoreHoriz(), Variant: control.Ghost, Size: control.IconExtraSmall,
	}).Absolute().End(4).TopPercent(50).Translate(0, -12)
	open := ui.Local(trigger, "shadcn.display.data-table.column-menu", func() bool { return false })
	// A native table otherwise claims Enter and arrow keys for its rows.
	enter, down, up := trigger.Shortcut(0, ui.KeyEnter), trigger.Shortcut(0, ui.KeyDown), trigger.Shortcut(0, ui.KeyUp)
	if enter || down || up {
		*open = true
	}
	chosen := ""
	trigger.PopoverMenuButton(func(m *ui.Menu) {
		if sortable {
			if m.Item("Asc").ID("asc").Chosen() {
				chosen = "asc"
			}
			if m.Item("Desc").ID("desc").Chosen() {
				chosen = "desc"
			}
		}
		if hideable {
			if sortable {
				m.Separator()
			}
			if m.Item("Hide").ID("hide").Chosen() {
				chosen = "hide"
			}
		}
	}, ui.PopoverMenuButtonOptions{Open: open})
	switch chosen {
	case "asc", "desc":
		state.sortColumn(id, chosen == "desc")
		trigger.Focus()
	case "hide":
		state.SetColumnVisible(id, false)
		columnsButton.Focus()
	default:
		return
	}
	c.Invalidate()
}
