package display

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type TableProps struct {
	Columns            []ui.TableColumn
	Rows               [][]string
	Caption            string
	Label, Description string
	// State keeps native virtualization, focus, row keys, column sizing and
	// optional selection in application state. Nil uses viewport-local state.
	State *TableViewState
	// Height bounds the native viewport. Zero keeps the compatible ten-row
	// preview limit. RowCount permits a lazy CellContent without allocating Rows.
	Height   float32
	RowCount int
	// Count follows a changing virtual row count when CellContent is supplied.
	Count       func() int
	CellContent func(int, int)
}

// Table preserves the native virtualized table entry point. It builds only
// visible rows, using State.Key for stable item identity. TableWith provides
// the source's composable static headers, footer, spans and arbitrary cells.
func Table(p TableProps) ui.Element {
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(16))
	tokens := theme.TokensReader()
	look := func() tableStyle { return tableStyleFor(tokens().Style) }
	font := theme.ControlFontSizeReader()
	state := p.State
	if state == nil {
		state = &TableViewState{}
	}
	key := state.Key
	if key == nil {
		key = func(i int) any { return i }
	}
	n := len(p.Rows)
	if p.CellContent != nil && p.RowCount > 0 {
		n = p.RowCount
	}
	invalidHeight := math.IsNaN(float64(p.Height)) || math.IsInf(float64(p.Height), 0) || p.Height < 0 || p.Height > tableMaxDimension
	invalid := p.RowCount < 0 || invalidHeight
	explicitHeight := p.Height > 0 && !invalid
	height := func() float32 {
		if explicitHeight {
			return p.Height
		}
		return look().virtualHeight(min(n, 10), state)
	}
	columns := append([]ui.TableColumn(nil), p.Columns...)
	for i := range columns {
		for _, value := range []*float32{&columns[i].Width, &columns[i].MinWidth, &columns[i].MaxWidth} {
			if !tableFinite(*value) || *value < 0 || *value > tableMaxDimension {
				*value = 0
				invalid = true
			}
		}
		if columns[i].MaxWidth > 0 && columns[i].MaxWidth < columns[i].MinWidth {
			columns[i].MaxWidth = columns[i].MinWidth
			invalid = true
		}
	}
	return root.Children(func() {
		virtualTable(state, columns, func() []int {
			if p.CellContent != nil && p.Count != nil {
				return tableIndexes(p.Count())
			}
			return tableIndexes(n)
		}, key, func(_ ui.Element, row, col int) {
			if p.CellContent != nil {
				p.CellContent(row, col)
			} else if row < len(p.Rows) && col < len(p.Rows[row]) {
				ui.Text(p.Rows[row][col]).Style(s.SingleLine(true))
			}
		}).Style(s.Width(s.Fill), s.Height(height)).Label(p.Label).Description(p.Description).Invalid(invalid)
		if p.Caption != "" {
			ui.Text(p.Caption).Style(s.FontSize(func() float32 { return font(look().font, 0) }),
				s.LineHeight(func() float32 { return look().line }), s.TextColor(func() s.Color { return tokens().MutedForeground }),
				s.AlignSelf(s.Center))
		}
	})
}
