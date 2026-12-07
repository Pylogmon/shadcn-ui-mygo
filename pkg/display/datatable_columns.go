package display

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
)

func (column DataColumn[T]) sortable() bool {
	return !column.Unsortable && !column.RowHeader && (column.Compare != nil || column.Value != nil)
}

func sortDataRecords[T any](state *DataTableState, columns []DataColumn[T], rows []dataRecord[T]) {
	orders := []ui.SortOrder{state.Sort.Get()}
	if state.List.SortBy != nil {
		orders = state.List.SortBy.Get()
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
	order := ui.SortOrder{Column: id, Descending: descending}
	s.Sort.Set(order)
	if s.List.SortBy != nil {
		s.List.SortBy.Set([]ui.SortOrder{order})
	}
}

func dataColumnActions[T any](cell, columnsButton ui.Element, state *DataTableState, column DataColumn[T]) {
	sortable, hideable := column.sortable(), columnsButton.Valid() && !column.AlwaysVisible
	if !sortable && !hideable {
		return
	}
	id, title := dataColumnID(column), column.Title
	if title == "" {
		title = id
	}
	cell.Style(style.PaddingEnd(34))
	trigger := control.Button("", control.ButtonProps{Label: "Column options for " + title, Icon: outlined.MoreHoriz(), Variant: control.Ghost, Size: control.IconExtraSmall}).
		Key("data-table-column-menu").Style(style.Position(style.Absolute), style.InsetEnd(4), style.Top(style.Percent(50)), style.Y(-12))
	open := ui.NewSignal(false)
	trigger.PopoverMenuButton(func(m *ui.Menu) {
		if sortable {
			m.Item("Asc").ID("asc").OnClick(func() { state.sortColumn(id, false) })
			m.Item("Desc").ID("desc").OnClick(func() { state.sortColumn(id, true) })
		}
		if hideable {
			if sortable {
				m.Separator()
			}
			m.Item("Hide").ID("hide").OnClick(func() { state.SetColumnVisible(id, false); columnsButton.Focus() })
		}
	}, ui.PopoverMenuButtonOptions{Open: open})
}
