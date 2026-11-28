package display

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// TableColumn sizes a shared static column. Width is its preferred width;
// unbroken text and native controls can make it wider. Zero shares surplus
// room with other automatic columns. Align uses MyGo's logical alignment.
type TableColumn struct {
	Key                       string
	Width, MinWidth, MaxWidth float32
	Align                     ui.Align
}

type TableOptions struct {
	Label, Description string
	Columns            []TableColumn
	MinWidth           float32
	// Scroll is caller-owned horizontal position. Nil uses MyGo's local scroll.
	Scroll *ui.ScrollState
}

// TableCellProps holds a cell's content. Content replaces Text and builds
// actual native controls in the keyed cell; it is never called to measure it.
type TableCellProps struct {
	Key, Text string
	Content   func(*ui.Context)
	// Style configures the actual native cell after its source defaults. It
	// runs once during the current build; do not retain the Element.
	Style   func(ui.Element)
	ColSpan int
	// RowSpan covers consecutive rows in this section. Zero uses one row.
	RowSpan int
	Align   *ui.Align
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
	// Style configures the live native row before its cells are built.
	Style func(ui.Element)
	// Expanded follows a child control's aria-expanded state for the source's
	// :has([aria-expanded=true]) background. The child owns its AX action.
	Expanded *bool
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
type tableLayoutKey struct{}
type tableCaptionMeasureKey struct{}
type tableLayout struct {
	viewportWidth float32
	captionWidth  float32
	widths        map[tableCellIdentity]float32
	rowHeights    map[tableRowIdentity]float32
	spanHeights   map[tableCellIdentity]float32
	primed        bool
}

type tableProbeCoordinatorKey struct{}
type tableProbeSentinelKey struct{ layout *tableLayout }
type tableProbeCoordinator struct {
	wave       *tableProbeWave
	correction bool
}
type tableProbeWave struct {
	seen     map[*tableLayout]bool
	drawn    bool
	followup bool
}

// All static tables in one window share a post-layout correction wave. A
// callback in the window overlay paints even when its table is clipped out;
// it carries no drawing, input or accessibility content. A repeated table
// before painting marks another native build pass, and invalidates callbacks
// from the abandoned pass. Only the latest wave may request one follow-up.
func tableProbe(c *ui.Context, layout *tableLayout, captionMeasure ui.Element) {
	coordinator := ui.Local(c.Root(), tableProbeCoordinatorKey{}, func() tableProbeCoordinator { return tableProbeCoordinator{} })
	wave := coordinator.wave
	if wave == nil || wave.drawn || wave.seen[layout] {
		wave = &tableProbeWave{seen: map[*tableLayout]bool{}, followup: !coordinator.correction}
		coordinator.wave = wave
	}
	wave.seen[layout] = true
	if !layout.primed {
		layout.primed = true
		wave.followup = true
	}
	services := c.Services()
	ui.Overlay(c, func() {
		ui.Box(c).Key(tableProbeSentinelKey{layout}).Absolute().Left(0).Top(0).Size(1, 1).
			Role(ui.RoleNone).AccessHidden(true).IgnoreInput(true).PassThrough().
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				if coordinator.wave != wave {
					return
				}
				if captionMeasure.Valid() {
					if width := captionMeasure.LayoutBounds().W; tableFinite(width) && math.Abs(float64(layout.captionWidth-width)) > .1 {
						layout.captionWidth = width
						services.Invalidate()
					}
				}
				if wave.drawn {
					return
				}
				wave.drawn = true
				coordinator.correction = wave.followup
				if wave.followup {
					services.Invalidate()
				}
			})
	})
}

type tablePreparedCell struct {
	props              TableCellProps
	key                tableCellIdentity
	col, span, rowSpan int
}
type tablePreparedRow struct {
	props     TableRowProps
	key       tableIdentity
	cells     []tablePreparedCell
	crossings []tableColumnRange
	index     int
}
type tablePreparedSection struct {
	kind        tableSectionKind
	key         tableIdentity
	rows        []tablePreparedRow
	hasRowSpans bool
}

type tableWidthConstraint struct{ start, span int }

func (layout *tableLayout) measureCellWidth(services ui.Services, key tableCellIdentity, width float32) {
	previous, measured := layout.widths[key]
	if tableFinite(width) && (!measured || math.Abs(float64(previous-width)) > .1) {
		layout.widths[key] = width
		services.Invalidate()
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

// TableWith is the static source table: natural-height rows, shared measured
// columns, horizontal overflow, cell spans and real native cell contents.
// It adds no selection, sorting, filtering or expansion behavior. Applications
// own those states and actions. For large/lazy data use the virtualized Table.
func TableWith(c *ui.Context, p TableOptions, sections ...TableSection) ui.Element {
	t := theme.TokensOf(c)
	style := tableStyleFor(t.Style)
	font, headingFont := style.cellFont(c, false), style.cellFont(c, true)
	padding := style.padding
	invalid := false
	minimum := tableNonnegative(p.MinWidth, &invalid)
	// Grid cell indexes use int16 in the public runtime. Bound invalid inputs
	// before passing them into native layout; static tables are not virtual data.
	const maxTracks = 32767
	n := min(len(p.Columns), maxTracks)
	invalid = invalid || len(p.Columns) > maxTracks
	limit := n
	if limit == 0 {
		limit = maxTracks
	}
	prepared := make([]tablePreparedSection, 0, len(sections))
	caption := ""
	rowIndex := 0
	sectionSeen := map[string]int{}
	active := map[tableCellIdentity]bool{}
	var activeSpanRows map[tableRowIdentity]bool
	var activeSpans map[tableCellIdentity]bool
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
			pr := tablePreparedRow{props: row, key: rk, index: rowIndex}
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
				if cell.Align != nil && *cell.Align > ui.End {
					value := ui.Start
					cell.Align = &value
					invalid = true
				}
				name := cell.Key
				if name == "" && col < len(p.Columns) {
					name = p.Columns[col].Key
				}
				ck := tableCellIdentity{sk, rk, tableIdentityFor(5, name, j, cellSeen)}
				pr.cells = append(pr.cells, tablePreparedCell{cell, ck, col, span, rowSpan})
				active[ck] = true
				if rowSpan > 1 {
					ps.hasRowSpans = true
					if activeSpans == nil {
						activeSpans = make(map[tableCellIdentity]bool)
					}
					activeSpans[ck] = true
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
		if ps.hasRowSpans {
			if activeSpanRows == nil {
				activeSpanRows = make(map[tableRowIdentity]bool)
			}
			for _, row := range ps.rows {
				activeSpanRows[tableRowIdentity{sk, row.key}] = true
			}
		}
		prepared = append(prepared, ps)
	}
	columns := make([]TableColumn, n)
	copy(columns, p.Columns)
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
		if col.Align > ui.End {
			col.Align = ui.Start
			invalid = true
		}
	}
	viewport := ui.ScrollHorizontal(c).FillWidth().MinWidth(0)
	if p.Scroll != nil {
		for _, offset := range []*float32{&p.Scroll.X, &p.Scroll.Y} {
			if !tableFinite(*offset) {
				*offset = 0
				invalid = true
			}
		}
		viewport.TrackScroll(p.Scroll)
	}
	layout := ui.Local(viewport, tableLayoutKey{}, func() tableLayout { return tableLayout{widths: map[tableCellIdentity]float32{}} })
	if caption == "" {
		layout.captionWidth = 0
	}
	if width := viewport.LayoutBounds().W; tableFinite(width) && width > 0 {
		layout.viewportWidth = width
	}
	for key := range layout.widths {
		if !active[key] {
			delete(layout.widths, key)
		}
	}
	layout.keepSpanMeasurements(activeSpanRows, activeSpans)
	widths := make([]float32, n)
	for i, col := range columns {
		widths[i] = max(1, col.Width, col.MinWidth)
		if col.MaxWidth > 0 {
			widths[i] = min(widths[i], col.MaxWidth)
		}
	}
	var spanWidths map[tableWidthConstraint]float32
	for _, section := range prepared {
		for _, row := range section.rows {
			for _, cell := range row.cells {
				want, ok := layout.widths[cell.key]
				if !ok {
					want = 2 * padding
					if cell.props.Checkbox {
						want = padding
					}
				}
				if !ok && cell.props.Content == nil {
					weight := 400
					if cell.props.Medium || cell.props.kind != tableCell || section.kind == tableFooter {
						weight = 500
					}
					text, size, tracking := cell.props.Text, font, float32(0)
					if cell.props.kind != tableCell {
						text, size = style.headerText(c, text), headingFont
						if style.headerUppercase {
							tracking = headingFont * .05
						}
					}
					width, _ := c.MeasureText(0, ui.Span{Text: text, Size: size, Weight: weight, LetterSpacing: tracking, NoLetterSpacing: tracking == 0})
					want += width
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
	available := max(minimum, layout.viewportWidth, layout.captionWidth, total)
	if total < available && n > 0 {
		growth := tableGrowEvenly
		if slices.ContainsFunc(columns, func(col TableColumn) bool { return col.Width == 0 }) {
			growth = tableGrowAutomatic
		}
		growTableColumns(columns, widths, available-total, growth)
	}
	// An empty table and capped columns still keep the source w-full surface.
	total = available
	tracks := make([]ui.Track, n)
	offsets := make([]float32, n+1)
	for i, width := range widths {
		tracks[i] = ui.Fixed(width)
		offsets[i+1] = offsets[i] + width
	}
	services := c.Services()
	viewport.Draw(func(_ *ui.Painter, r ui.Rect) {
		if tableFinite(r.W) && math.Abs(float64(layout.viewportWidth-r.W)) > .1 {
			layout.viewportWidth = r.W
			services.Invalidate()
		}
	})
	var captionMeasure ui.Element
	result := viewport.Invalid(invalid).Children(func() {
		ui.Column(c).Width(max(total, minimum)).MinWidth(0).Gap(0).Children(func() {
			label := p.Label
			if label == "" {
				label = caption
			}
			table := ui.Column(c).FillWidth().Gap(0).FontSize(font).LineHeight(style.line).TextColor(t.Foreground).
				Role(ui.RoleTable).Label(label).Description(p.Description).RowCount(rowIndex).ColumnCount(n).Invalid(invalid)
			table.Children(func() {
				for _, section := range prepared {
					group := ui.Column(c.Key(section.key)).FillWidth().Gap(0).Role(ui.RoleNone)
					if section.kind == tableFooter {
						group.Background(t.Muted.Alpha(.5)).FontWeight(500)
						border := t.Border
						group.DrawOver(func(painter *ui.Painter, bounds ui.Rect) {
							painter.Fill(ui.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: min(float32(1), bounds.H)}, border, 0)
						})
					}
					group.Children(func() {
						rowOffsets := layout.spanRowOffsets(section)
						for i, row := range section.rows {
							r := ui.Grid(c.Key(row.key)).FillWidth().ColumnTracks(tracks...).Gap(0).AlignItems(ui.Stretch).Role(ui.RoleRow).RowIndex(row.index)
							if section.hasRowSpans {
								layout.placeSpanRow(c, r, section, row, i, rowOffsets)
							}
							border := section.kind == tableHeader || i < len(section.rows)-1
							if border && len(row.crossings) == 0 {
								r.InsetShadow(0, -1, 0, 0, t.Border)
							}
							if row.props.Selected {
								r.Background(t.Muted).AccessSelected(true)
							} else if r.Hovered() || row.props.Expanded != nil && *row.props.Expanded {
								r.Background(t.Muted.Alpha(.5))
							}
							if !motion.Reduced(c) {
								r.Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(.4, 0, .2, 1), Colors: true})
							}
							if row.props.Style != nil {
								row.props.Style(r)
							}
							r.Children(func() {
								if border && len(row.crossings) > 0 {
									tableSpanningRowBorder(c, t.Border, offsets, row.crossings)
								}
								for _, cell := range row.cells {
									pc := cell.props
									align := columns[cell.col].Align
									if pc.Align != nil {
										align = *pc.Align
									}
									if align > ui.End {
										align = ui.Start
									}
									// The source explicitly text-left on th; td inherits direction.
									if pc.kind != tableCell && pc.Align == nil && columns[cell.col].Align == ui.Start && c.Direction() == ui.RightToLeft {
										align = ui.End
									}
									box := ui.Column(c.Key(cell.key.Cell)).ColumnStart(cell.col + 1).ColumnSpan(cell.span).MinWidth(0).Padding(padding).Justify(ui.Center).AlignItems(align).
										Role(ui.RoleCell).RowIndex(row.index).ColumnIndex(cell.col + 1)
									if cell.rowSpan > 1 {
										left, right := offsets[cell.col], offsets[cell.col+cell.span]
										height := rowOffsets[i+cell.rowSpan] - rowOffsets[i]
										box.Absolute().Start(left).Top(0).Width(right - left).Height(max(height, layout.spanHeights[cell.key])).RowSpan(cell.rowSpan)
									}
									if pc.Checkbox {
										box.Padding(padding, 0, padding, padding)
									}
									minimumHeight, verticalPadding := float32(0), 2*padding
									if pc.kind != tableCell {
										minimumHeight, verticalPadding = style.header, 0
										box.FontWeight(500).PaddingY(0).MinHeight(minimumHeight)
										if style.headerUppercase {
											box.FontSize(headingFont).LineHeight(16.0 / 12).LetterSpacing(headingFont * .05).TextColor(t.MutedForeground)
										}
										if pc.kind == tableHead {
											box.Role(ui.RoleColumnHeader)
										} else {
											box.Role(ui.RoleRowHeader)
										}
									} else if pc.Medium {
										box.FontWeight(500)
									}
									if pc.Content == nil {
										box.Label(pc.Text)
									}
									if pc.Style != nil {
										pc.Style(box)
									}
									box.Children(func() {
										// The full-width wrapper measures the cell's content box. The row
										// inside it still measures the native content at its natural width.
										contentBox := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleNone)
										contentBox.Children(func() {
											inner := ui.Row(c).AlignSelf(align).Shrink(0).MinWidth(0).AlignItems(ui.Center)
											inner.Children(func() {
												if pc.Content != nil {
													pc.Content(c)
												} else if pc.Text != "" {
													text := pc.Text
													if pc.kind != tableCell {
														text = style.headerText(c, text)
													}
													ui.Text(c, text).NoWrap().MaxLines(1).Role(ui.RoleNone)
												}
											})
											measure := func(bounds ui.Rect) {
												if cell.rowSpan > 1 {
													layout.measureSpanHeight(services, cell.key, max(minimumHeight, bounds.H+verticalPadding))
												}
												if width := box.LayoutBounds().W; width > 0 {
													insets := max(0, width-contentBox.LayoutBounds().W)
													layout.measureCellWidth(services, cell.key, bounds.W+insets)
												}
											}
											// Offscreen cells are still laid out even when Draw is culled.
											measure(inner.LayoutBounds())
											inner.Draw(func(_ *ui.Painter, bounds ui.Rect) { measure(bounds) })
										})
									})
								}
							})
						}
					})
				}
			})
			if caption != "" {
				// The text shrinks to its native min-content width in a zero-width
				// row. Keep this measurement out of the actual table and AX tree.
				ui.Row(c.Key(tableCaptionMeasureKey{})).Absolute().Start(0).Top(0).Size(0, 0).Invisible().Children(func() {
					captionMeasure = ui.Text(c, caption).Shrink(1).FontSize(font)
				})
				ui.Box(c.Key(tableIdentity{Kind: 8})).Height(16)
				ui.Text(c.Key(tableIdentity{Kind: 7}), caption).FillWidth().TextAlign(ui.Center).FontSize(font).LineHeight(style.line).TextColor(t.MutedForeground)
			}
		})
	})
	tableProbe(c, layout, captionMeasure)
	return result
}
