package display

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TableColumn sizes a shared static column. Width is its preferred width;
// unbroken text and native controls can make it wider. Zero shares surplus
// room with other automatic columns. Align uses MyGo's logical alignment.
type TableColumn struct {
	Key                       string
	Width, MinWidth, MaxWidth float32
	Align                     s.Alignment
}

type TableOptions struct {
	Label, Description string
	Columns            []TableColumn
	// ColumnsSource and SectionsSource provide live descriptions when set.
	ColumnsSource  func() []TableColumn
	SectionsSource func() []TableSection
	MinWidth       float32
	// Scroll is caller-owned horizontal position. Nil uses MyGo's local scroll.
	Scroll *ui.ScrollState
}

// TableCellProps holds a cell's content. Content replaces Text and builds
// actual native controls in the keyed cell; it is never called to measure it.
type TableCellProps struct {
	Key, Text string
	Content   func()
	// Style configures the actual native cell after its source defaults. It
	// runs once during the current build; do not retain the Element.
	Style   func(ui.Element)
	ColSpan int
	// RowSpan covers consecutive rows in this section. Zero uses one row.
	RowSpan int
	Align   *s.Alignment
	// Checkbox is the public equivalent of CSS :has([role=checkbox]): it
	// removes physical right padding, including in RTL. MyGo exposes no
	// descendant-role query; set this when custom content contains a checkbox.
	Checkbox bool
	Medium   bool
	kind     tableCellKind
}

type TableRowProps struct {
	Key      string
	Cells    []TableCellProps
	Selected bool
	// SelectedState provides live selection when supplied.
	SelectedState func() bool
	// Style configures the live native row before its cells are built.
	Style func(ui.Element)
	// Expanded follows a child control's aria-expanded state for the source's
	// :has([aria-expanded=true]) background. The child owns its AX action.
	Expanded      *bool
	ExpandedState func() bool
}

type TableSection struct {
	rows    []TableRowProps
	kind    tableSectionKind
	caption string
}

type tableSectionKind uint8

const (
	tableHeader tableSectionKind = iota
	tableBody
	tableFooter
	tableCaption
)

type tableCellKind uint8

const (
	tableCell tableCellKind = iota
	tableHead
	tableRowHead
)

// The compound constructors are descriptions, not widgets or retained frame
// objects. TableWith renders them together so all sections share column sizes.
func TableHeader(rows ...TableRowProps) TableSection {
	return TableSection{rows: rows, kind: tableHeader}
}
func TableBody(rows ...TableRowProps) TableSection { return TableSection{rows: rows, kind: tableBody} }
func TableFooter(rows ...TableRowProps) TableSection {
	return TableSection{rows: rows, kind: tableFooter}
}
func TableCaption(text string) TableSection { return TableSection{kind: tableCaption, caption: text} }
func TableRow(props TableRowProps, cells ...TableCellProps) TableRowProps {
	if len(cells) > 0 {
		props.Cells = cells
	}
	return props
}
func TableCell(text string, options ...TableCellProps) TableCellProps {
	return tableDescribeCell(text, tableCell, options)
}
func TableHead(text string, options ...TableCellProps) TableCellProps {
	return tableDescribeCell(text, tableHead, options)
}
func TableRowHead(text string, options ...TableCellProps) TableCellProps {
	return tableDescribeCell(text, tableRowHead, options)
}
func tableDescribeCell(text string, kind tableCellKind, options []TableCellProps) TableCellProps {
	p := TableCellProps{}
	if len(options) > 0 {
		p = options[0]
	}
	p.Text, p.kind = text, kind
	return p
}

type tableIdentity struct {
	Kind    uint8
	Name    string
	Ordinal int
}
type tableCellIdentity struct{ Section, Row, Cell tableIdentity }
type tableLayout struct {
	widths      map[tableCellIdentity]float32
	rowHeights  map[tableRowIdentity]float32
	spanHeights map[tableCellIdentity]float32
	revision    *ui.Signal[uint64]
}

func (l *tableLayout) update() { l.revision.Update(func(v uint64) uint64 { return v + 1 }) }

type tablePreparedCell struct {
	props              TableCellProps
	key                tableCellIdentity
	col, span, rowSpan int
}
type tablePreparedRow struct {
	props        TableRowProps
	key          tableIdentity
	cells        []tablePreparedCell
	crossings    []tableColumnRange
	index        int
	sectionIndex int
	border       bool
}
type tablePreparedSection struct {
	kind        tableSectionKind
	key         tableIdentity
	rows        []tablePreparedRow
	hasRowSpans bool
}

type tableWidthConstraint struct{ start, span int }

func (layout *tableLayout) measureCellWidth(key tableCellIdentity, width float32) {
	previous, measured := layout.widths[key]
	if tableFinite(width) && (!measured || math.Abs(float64(previous-width)) > .1) {
		layout.widths[key] = width
		layout.update()
	}
}

type tableColumnGrowth uint8

const (
	tableGrowEvenly tableColumnGrowth = iota
	tableGrowAutomatic
	tableGrowByWidth
)

func (growth tableColumnGrowth) weight(column TableColumn, width float32) float64 {
	switch {
	case growth == tableGrowAutomatic && column.Width != 0:
		return 0
	case growth == tableGrowByWidth:
		return float64(width)
	default:
		return 1
	}
}

// growTableColumns divides extra width by weight until each column's cap.
// Uncapped columns share any width that the capped columns cannot take.
func growTableColumns(columns []TableColumn, widths []float32, extra float32, growth tableColumnGrowth) {
	if extra <= 0 {
		return
	}
	type columnCap struct{ room, weight float64 }
	var caps []columnCap
	var totalWeight float64
	for i, col := range columns {
		weight := growth.weight(col, widths[i])
		if weight == 0 || col.MaxWidth > 0 && widths[i] >= col.MaxWidth {
			continue
		}
		totalWeight += weight
		if col.MaxWidth > 0 {
			caps = append(caps, columnCap{room: float64(col.MaxWidth) - float64(widths[i]), weight: weight})
		}
	}
	if totalWeight == 0 {
		return
	}
	remaining := float64(extra)
	share := remaining / totalWeight
	slices.SortFunc(caps, func(a, b columnCap) int { return cmp.Compare(a.room/a.weight, b.room/b.weight) })
	for _, cap := range caps {
		if cap.room >= share*cap.weight || totalWeight <= cap.weight {
			break
		}
		remaining -= cap.room
		totalWeight -= cap.weight
		share = remaining / totalWeight
	}
	for i, col := range columns {
		weight := growth.weight(col, widths[i])
		if weight == 0 {
			continue
		}
		width := float32(float64(widths[i]) + share*weight)
		if col.MaxWidth > 0 {
			width = min(width, col.MaxWidth)
		}
		widths[i] = width
	}
}

func tableFinite(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}

// Native bounds are float32 DIPs. Above this point even a one-DIP step is
// lost, and summing column widths can overflow. Such dimensions are invalid
// layout inputs rather than useful table sizes; virtual row counts stay free.
const tableMaxDimension float32 = 1 << 24

func tableNonnegative(value float32, invalid *bool) float32 {
	if !tableFinite(value) || value < 0 || value > tableMaxDimension {
		*invalid = true
		return 0
	}
	return value
}
func tableIdentityFor(kind uint8, name string, index int, seen map[string]int) tableIdentity {
	if name == "" {
		name = "index:" + strconv.Itoa(index)
	} else {
		name = "key:" + name
	}
	ordinal := seen[name]
	seen[name]++
	return tableIdentity{kind, name, ordinal}
}

type tableDescription struct {
	sections []tablePreparedSection
	columns  []TableColumn
	caption  string
	rows     int
	invalid  bool
}

func prepareTable(sourceColumns []TableColumn, sections []TableSection) tableDescription {
	invalid := false
	// Grid cell indexes use int16 in the public runtime. Bound invalid inputs
	// before passing them into native layout; static tables are not virtual data.
	const maxTracks = 32767
	n := min(len(sourceColumns), maxTracks)
	invalid = invalid || len(sourceColumns) > maxTracks
	limit := n
	if limit == 0 {
		limit = maxTracks
	}
	prepared := make([]tablePreparedSection, 0, len(sections))
	caption := ""
	rowIndex := 0
	sectionSeen := map[string]int{}
	for _, section := range sections {
		if section.kind == tableCaption {
			caption = section.caption
			continue
		}
		sk := tableIdentityFor(uint8(section.kind), strconv.Itoa(int(section.kind)), 0, sectionSeen)
		ps := tablePreparedSection{kind: section.kind, key: sk}
		rowSeen := map[string]int{}
		var occupied []int
		for i, row := range section.rows {
			rk := tableIdentityFor(4, row.Key, i, rowSeen)
			rowIndex++
			pr := tablePreparedRow{props: row, key: rk, index: rowIndex, sectionIndex: i, border: section.kind == tableHeader || i < len(section.rows)-1}
			cellSeen := map[string]int{}
			col := 0
			for j, cell := range row.Cells {
				requested := max(1, cell.ColSpan)
				var span int
				col, span = tableCellSlot(occupied, i, col, requested, limit)
				if span == 0 {
					invalid = true
					break
				}
				invalid = invalid || cell.ColSpan < 0 || cell.RowSpan < 0 || span < requested
				rowSpan := min(max(1, cell.RowSpan), len(section.rows)-i, maxTracks)
				if cell.Align != nil && *cell.Align > s.End {
					value := s.Start
					cell.Align = &value
					invalid = true
				}
				name := cell.Key
				if name == "" && col < len(sourceColumns) {
					name = sourceColumns[col].Key
				}
				ck := tableCellIdentity{sk, rk, tableIdentityFor(5, name, j, cellSeen)}
				pr.cells = append(pr.cells, tablePreparedCell{cell, ck, col, span, rowSpan})
				if rowSpan > 1 {
					ps.hasRowSpans = true
					if end := col + span; len(occupied) < end {
						occupied = append(occupied, make([]int, end-len(occupied))...)
					}
					for k := col; k < col+span; k++ {
						occupied[k] = i + rowSpan
					}
				}
				col += span
			}
			n = max(n, col)
			pr.crossings = tableSpanCrossings(occupied, i)
			ps.rows = append(ps.rows, pr)
		}
		prepared = append(prepared, ps)
	}
	columns := make([]TableColumn, n)
	copy(columns, sourceColumns)
	for i := range columns {
		col := &columns[i]
		col.Width = tableNonnegative(col.Width, &invalid)
		col.MinWidth = tableNonnegative(col.MinWidth, &invalid)
		col.MaxWidth = tableNonnegative(col.MaxWidth, &invalid)
		if col.MaxWidth > 0 && col.MaxWidth < col.MinWidth {
			col.MaxWidth = col.MinWidth
			invalid = true
		}
		if col.MaxWidth > 0 {
			col.MaxWidth = max(1, col.MaxWidth)
		}
		if col.Align > s.End {
			col.Align = s.Start
			invalid = true
		}
	}
	return tableDescription{prepared, columns, caption, rowIndex, invalid}
}

type tableTracks struct {
	total   float32
	tracks  []s.Track
	offsets []float32
}

func (layout *tableLayout) tracks(description tableDescription, padding, minimum, viewportWidth, captionWidth float32) tableTracks {
	_ = layout.revision.Get()
	columns := description.columns
	n := len(columns)
	widths := make([]float32, n)
	for i, col := range columns {
		widths[i] = max(1, col.Width, col.MinWidth)
		if col.MaxWidth > 0 {
			widths[i] = min(widths[i], col.MaxWidth)
		}
	}
	var spanWidths map[tableWidthConstraint]float32
	for _, section := range description.sections {
		for _, row := range section.rows {
			for _, cell := range row.cells {
				want, ok := layout.widths[cell.key]
				if !ok {
					want = tableCellPadding(cell.props, padding).Left + tableCellPadding(cell.props, padding).Right
				}
				if cell.span == 1 {
					if cap := columns[cell.col].MaxWidth; cap > 0 {
						want = min(want, cap)
					}
					widths[cell.col] = max(widths[cell.col], want)
					continue
				}
				if spanWidths == nil {
					spanWidths = make(map[tableWidthConstraint]float32)
				}
				span := tableWidthConstraint{start: cell.col, span: cell.span}
				spanWidths[span] = max(spanWidths[span], want)
			}
		}
	}
	// Resolve narrower spans first. Shared column sizes are independent of
	// the order of rows and sections, including where spans overlap.
	spans := make([]tableWidthConstraint, 0, len(spanWidths))
	for span := range spanWidths {
		spans = append(spans, span)
	}
	slices.SortFunc(spans, func(a, b tableWidthConstraint) int {
		if a.span == b.span {
			return a.start - b.start
		}
		return a.span - b.span
	})
	for _, span := range spans {
		end := span.start + span.span
		tracks := widths[span.start:end]
		extra := spanWidths[span]
		for _, width := range tracks {
			extra -= width
		}
		growTableColumns(columns[span.start:end], tracks, extra, tableGrowByWidth)
	}

	total := float32(0)
	for _, width := range widths {
		total += width
	}
	available := max(minimum, viewportWidth, captionWidth, total)
	if total < available && n > 0 {
		growth := tableGrowEvenly
		if slices.ContainsFunc(columns, func(col TableColumn) bool { return col.Width == 0 }) {
			growth = tableGrowAutomatic
		}
		growTableColumns(columns, widths, available-total, growth)
	}
	// An empty table and capped columns still keep the source w-full surface.
	total = available
	tracks := make([]s.Track, n)
	offsets := make([]float32, n+1)
	for i, width := range widths {
		tracks[i] = s.Fixed(width)
		offsets[i+1] = offsets[i] + width
	}
	return tableTracks{total, tracks, offsets}
}
