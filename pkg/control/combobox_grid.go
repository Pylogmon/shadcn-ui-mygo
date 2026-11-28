package control

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"
)

// Stored navigation metadata contains values only, never elements or builders.
type comboGridCell struct {
	key         string
	row, column int
}

func (s *comboRuntime) gridMove(key ui.Key) bool {
	if !s.grid || !s.open {
		return false
	}
	vertical := key == ui.KeyUp || key == ui.KeyDown
	if !vertical && key != ui.KeyLeft && key != ui.KeyRight {
		return false
	}
	step := 1
	if key == ui.KeyUp || key == ui.KeyLeft && s.direction != ui.RightToLeft || key == ui.KeyRight && s.direction == ui.RightToLeft {
		step = -1
	}

	// Mounted item slots provide the real row and column order. Offscreen
	// items in a uniform virtual grid still have positions in the collection.
	type position struct{ item, row, column int }
	registered := make(map[string]comboGridCell, len(s.gridCells))
	for _, cell := range s.gridCells {
		registered[cell.key] = cell
	}
	cols := comboGridColumns(s.gridColumns)
	positions := make([]position, 0, len(s.items))
	for i, entry := range s.items {
		if entry.option.Separator {
			continue
		}
		ordinal := len(positions)
		cell := position{item: i, row: ordinal / cols, column: ordinal % cols}
		if actual, ok := registered[entry.option.Value]; ok {
			cell.row, cell.column = actual.row, actual.column
		} else if !s.gridVirtualized {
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
	if s.hasActive {
		current = slices.IndexFunc(positions, func(p position) bool { return s.items[p.item].option.Value == s.active })
	}
	if current < 0 {
		if vertical {
			if step < 0 {
				slices.Reverse(positions)
			}
			for _, cell := range positions {
				if s.eligible(cell.item) {
					s.setActive(cell.item)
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
				if s.noLoop {
					break
				}
				next = (next + len(rows)) % len(rows)
			}
			cells := rows[next]
			// Ragged rows fall back toward their start, as in the source.
			for i := len(cells) - 1; i >= 0; i-- {
				if cell := cells[i]; cell.column <= column && s.eligible(cell.item) {
					s.setActive(cell.item)
					return true
				}
			}
		}
		return true
	}
	cells := rows[currentRow]
	for next, tries := currentCell+step, 0; tries < len(cells); tries, next = tries+1, next+step {
		if next < 0 || next >= len(cells) {
			if s.noLoop {
				break
			}
			next = (next + len(cells)) % len(cells)
		}
		if s.eligible(cells[next].item) {
			s.setActive(cells[next].item)
			return true
		}
	}
	return true
}

// Row supplies real native row/cell accessibility and row-aware vertical grid
// navigation, including uneven rows. Index is zero based in the filtered grid.
func (b *ComboboxScope[T]) Row(c *ui.Context, index int, children func()) ui.Element {
	f := b.f
	f.check()
	previousRow, previousColumn, previousInside := f.row, f.itemIndex, f.inRow
	f.row, f.itemIndex, f.inRow = index, 0, true
	defer func() { f.row, f.itemIndex, f.inRow = previousRow, previousColumn, previousInside }()
	return ui.Row(c.Key(struct{ ComboRow int }{index})).FillWidth().Role(ui.RoleRow).RowIndex(index + 1).Children(children)
}

func comboGridColumns(columns int) int {
	if columns <= 0 {
		return 2
	}
	return columns
}
