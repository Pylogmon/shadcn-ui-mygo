package display

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type tableRowIdentity struct{ section, row tableIdentity }
type tableColumnRange struct{ start, end int }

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

func (layout *tableLayout) spanRowOffsets(section tablePreparedSection) []float32 {
	_ = layout.revision.Get()
	offsets := make([]float32, len(section.rows)+1)
	for i, row := range section.rows {
		offsets[i+1] = offsets[i] + layout.rowHeights[tableRowIdentity{section.key, row.key}]
	}
	return offsets
}

func (layout *tableLayout) placeSpanRow(element ui.Element, section *ui.Store[tablePreparedSection], row *ui.Store[tablePreparedRow]) {
	key := tableRowIdentity{section.Peek().key, row.Peek().key}
	size := element.Size()
	ui.Watch(func() float32 { return size.Get().Height }, func(height, _ float32) {
		if tableFinite(height) && math.Abs(float64(layout.rowHeights[key]-height)) > .1 {
			layout.rowHeights[key] = height
			layout.update()
		}
	})
	element.Style(s.MinHeight(func() float32 {
		section, row := section.Get(), row.Get()
		if !section.hasRowSpans {
			return 0
		}
		offsets := layout.spanRowOffsets(section)
		minimum := float32(0)
		for _, cell := range row.cells {
			at := row.sectionIndex
			if cell.rowSpan > 1 && at+cell.rowSpan < len(offsets) {
				following := offsets[at+cell.rowSpan] - offsets[at+1]
				minimum = max(minimum, layout.spanHeights[cell.key]-following)
			}
		}
		return minimum
	}), s.ZIndex(func() int {
		if slices.ContainsFunc(row.Get().cells, func(cell tablePreparedCell) bool { return cell.rowSpan > 1 }) {
			return 1
		}
		return 0
	}))
	ui.OnCleanup(func() { delete(layout.rowHeights, key) })
}

func (layout *tableLayout) measureSpanHeight(key tableCellIdentity, height float32) {
	if tableFinite(height) && math.Abs(float64(layout.spanHeights[key]-height)) > .1 {
		layout.spanHeights[key] = height
		layout.update()
	}
}

func tableSpanningRowBorder(border func() s.Color, offsets func() []float32, crossings func() []tableColumnRange) {
	type segment struct {
		first, last int
	}
	segments := func() []segment {
		end := len(offsets()) - 1
		if end < 1 {
			return nil
		}
		var result []segment
		start := 0
		for _, span := range crossings() {
			if span.end > end {
				break
			}
			if span.start > start {
				result = append(result, segment{start, span.start})
			}
			start = span.end
		}
		if start < end {
			result = append(result, segment{start, end})
		}
		return result
	}
	ui.For(segments, func(item segment) segment { return item }, func(item segment) {
		ui.Box().Style(s.Position(s.Absolute), s.InsetStart(func() float32 {
			columns := offsets()
			if item.first < len(columns) {
				return columns[item.first]
			}
			return 0
		}), s.Bottom(0), s.Height(1), s.Width(func() float32 {
			columns := offsets()
			if item.last < len(columns) {
				return columns[item.last] - columns[item.first]
			}
			return 0
		}), s.Background(border)).Role(ui.RoleNone).AccessHidden(true).IgnoreInput(true)
	})
}
