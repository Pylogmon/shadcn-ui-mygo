package display

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
)

type tableRowIdentity struct{ section, row tableIdentity }
type tableColumnRange struct{ start, end int }
type tableRowBorderKey struct{}

// An occupied column stores the first row after its spanning cell. A cell
// starts at the next contiguous run so it never covers a cell above it.
func tableCellSlot(occupied []int, row, start, span, limit int) (int, int) {
	for start < limit {
		end := start + min(span, limit-start)
		if start >= len(occupied) {
			return start, end - start
		}
		blocked := slices.IndexFunc(occupied[start:min(end, len(occupied))], func(until int) bool { return until > row })
		if blocked == -1 {
			return start, end - start
		}
		start += blocked + 1
	}
	return limit, 0
}

func tableSpanCrossings(occupied []int, row int) []tableColumnRange {
	var crossings []tableColumnRange
	for col, until := range occupied {
		if until <= row+1 {
			continue
		}
		if last := len(crossings) - 1; last >= 0 && crossings[last].end == col {
			crossings[last].end++
		} else {
			crossings = append(crossings, tableColumnRange{col, col + 1})
		}
	}
	return crossings
}

func (layout *tableLayout) keepSpanMeasurements(rows map[tableRowIdentity]bool, cells map[tableCellIdentity]bool) {
	if len(cells) == 0 {
		layout.rowHeights, layout.spanHeights = nil, nil
		return
	}
	if layout.rowHeights == nil {
		layout.rowHeights = make(map[tableRowIdentity]float32)
		layout.spanHeights = make(map[tableCellIdentity]float32)
	}
	for key := range layout.rowHeights {
		if !rows[key] {
			delete(layout.rowHeights, key)
		}
	}
	for key := range layout.spanHeights {
		if !cells[key] {
			delete(layout.spanHeights, key)
		}
	}
}

func (layout *tableLayout) spanRowOffsets(section tablePreparedSection) []float32 {
	if !section.hasRowSpans {
		return nil
	}
	offsets := make([]float32, len(section.rows)+1)
	for i, row := range section.rows {
		offsets[i+1] = offsets[i] + layout.rowHeights[tableRowIdentity{section.key, row.key}]
	}
	return offsets
}

func (layout *tableLayout) placeSpanRow(c *ui.Context, element ui.Element, section tablePreparedSection, row tablePreparedRow, i int, offsets []float32) {
	key := tableRowIdentity{section.key, row.key}
	services := c.Services()
	update := func(height float32) {
		if tableFinite(height) && math.Abs(float64(layout.rowHeights[key]-height)) > .1 {
			layout.rowHeights[key] = height
			services.Invalidate()
		}
	}
	update(element.LayoutBounds().H)
	element.Draw(func(_ *ui.Painter, bounds ui.Rect) { update(bounds.H) })
	minimum := float32(0)
	for _, cell := range row.cells {
		if cell.rowSpan > 1 {
			// Following rows keep their natural height. The originating row
			// supplies any space the real spanning cell still needs.
			following := offsets[i+cell.rowSpan] - offsets[i+1]
			minimum = max(minimum, layout.spanHeights[cell.key]-following)
			element.ZIndex(1)
		}
	}
	if minimum > 0 {
		element.MinHeight(minimum)
	}
}

func (layout *tableLayout) measureSpanHeight(services ui.Services, cell tablePreparedCell, height float32) {
	if cell.props.kind != tableCell {
		height = max(40, height)
	}
	if tableFinite(height) && math.Abs(float64(layout.spanHeights[cell.key]-height)) > .1 {
		layout.spanHeights[cell.key] = height
		services.Invalidate()
	}
}

func tableSpanningRowBorder(c *ui.Context, border ui.Color, offsets []float32, crossings []tableColumnRange) {
	rtl := c.Direction() == ui.RightToLeft
	ui.Box(c.Key(tableRowBorderKey{})).Absolute().Start(0).End(0).Bottom(0).Height(1).
		Role(ui.RoleNone).AccessHidden(true).IgnoreInput(true).Draw(func(painter *ui.Painter, bounds ui.Rect) {
		paint := func(start, end float32) {
			end = min(end, bounds.W)
			if end <= start {
				return
			}
			x := bounds.X + start
			if rtl {
				x = bounds.X + bounds.W - end
			}
			painter.Fill(ui.Rect{X: x, Y: bounds.Y, W: end - start, H: bounds.H}, border, 0)
		}
		start := float32(0)
		for _, span := range crossings {
			paint(start, offsets[span.start])
			start = offsets[span.end]
		}
		paint(start, bounds.W)
	})
}
