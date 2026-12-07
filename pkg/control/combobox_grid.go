package control

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stored navigation metadata contains values only, never elements or builders.
type comboGridCell struct {
	key         string
	row, column int
}

func (b *ComboboxScope[T]) gridMove(key ui.Key) bool {
	if !b.props.Grid || !b.model.Peek().Open {
		return false
	}
	vertical := key == ui.KeyUp || key == ui.KeyDown
	if !vertical && key != ui.KeyLeft && key != ui.KeyRight {
		return false
	}
	step := 1
	if key == ui.KeyUp || key == ui.KeyLeft && b.ctx.Direction() != ui.RightToLeft || key == ui.KeyRight && b.ctx.Direction() == ui.RightToLeft {
		step = -1
	}

	// Mounted item slots provide the real row and column order. Offscreen
	// items in a uniform virtual grid still have positions in the collection.
	type position struct{ item, row, column int }
	items := b.items.Peek()
	active := b.active.Peek()
	cols := comboGridColumns(b.props.GridColumns)
	positions := make([]position, 0, len(items))
	set := func(i int) { b.highlight(SelectSelection{items[i].option.Value, true}, "keyboard", true) }
	b.pointerHighlight = false
	for i, entry := range items {
		if entry.option.Separator {
			continue
		}
		ordinal := len(positions)
		cell := position{item: i, row: ordinal / cols, column: ordinal % cols}
		if actual, ok := b.gridCells[entry.option.Value]; ok {
			cell.row, cell.column = actual.row, actual.column
		} else if !b.props.Virtualized {
			continue
		}
		positions = append(positions, cell)
	}
	slices.SortStableFunc(positions, func(a, b position) int {
		if a.row != b.row {
			return cmp.Compare(a.row, b.row)
		}
		return cmp.Compare(a.column, b.column)
	})
	current := -1
	if active.Valid {
		current = slices.IndexFunc(positions, func(p position) bool { return items[p.item].option.Value == active.Value })
	}
	if current < 0 {
		if vertical {
			if step < 0 {
				slices.Reverse(positions)
			}
			for _, cell := range positions {
				if b.available(items[cell.item]) {
					set(cell.item)
					break
				}
			}
		}
		return true
	}

	// Group by occupied row, so sparse indexes cannot send the keyboard
	// through a large range of empty rows.
	var rows [][]position
	currentRow, currentCell := 0, 0
	for start, end := 0, 1; end <= len(positions); end++ {
		if end < len(positions) && positions[end].row == positions[start].row {
			continue
		}
		if start <= current && current < end {
			currentRow, currentCell = len(rows), current-start
		}
		rows = append(rows, positions[start:end])
		start = end
	}
	if vertical {
		column := positions[current].column
		for next, tries := currentRow+step, 0; tries < len(rows); tries, next = tries+1, next+step {
			if next < 0 || next >= len(rows) {
				if b.props.NoLoop {
					break
				}
				next = (next + len(rows)) % len(rows)
			}
			cells := rows[next]
			// Ragged rows fall back toward their start, as in the source.
			for i := len(cells) - 1; i >= 0; i-- {
				if cell := cells[i]; cell.column <= column && b.available(items[cell.item]) {
					set(cell.item)
					return true
				}
			}
		}
		return true
	}
	cells := rows[currentRow]
	for next, tries := currentCell+step, 0; tries < len(cells); tries, next = tries+1, next+step {
		if next < 0 || next >= len(cells) {
			if b.props.NoLoop {
				break
			}
			next = (next + len(cells)) % len(cells)
		}
		if b.available(items[cells[next].item]) {
			set(cells[next].item)
			return true
		}
	}
	return true
}

// Row supplies real native row/cell accessibility and row-aware vertical grid
// navigation, including uneven rows. Index is zero based in the filtered grid.
func (b *ComboboxScope[T]) Row(index int, children func()) ui.Element {
	previousRow, previousColumn, previousInside := b.row, b.column, b.inRow
	b.row, b.column, b.inRow = index, 0, true
	defer func() { b.row, b.column, b.inRow = previousRow, previousColumn, previousInside }()
	return ui.Row().Key(struct{ ComboRow int }{index}).Style(style.Width(style.Fill)).Role(ui.RoleRow).RowIndex(index + 1).Children(children)
}

func comboGridColumns(columns int) int {
	if columns <= 0 {
		return 2
	}
	return columns
}
