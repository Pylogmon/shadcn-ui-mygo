package display

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type tableStyle struct {
	font, line      float32
	padding, header float32
	headerUppercase bool
}

// Use a separate fill so checked rows can keep their native selection color.
var virtualTableRowStyle = mygostyle.Of(
	mygostyle.Hover(ui.GradientFill(ui.LinearGradient{From: mygostyle.Palette.SurfaceHover, To: mygostyle.Palette.SurfaceHover})),
	mygostyle.Checked(ui.GradientFill(nil)),
)

func tableStyleFor(preset theme.Style) tableStyle {
	s := tableStyle{font: 14, line: 20.0 / 14, padding: 8, header: 40}
	switch preset.Normalized() {
	case theme.StyleLyra, theme.StyleMira:
		s.font, s.line = 12, 16.0/12
	case theme.StyleMaia, theme.StyleLuma:
		s.padding, s.header = 12, 48
	case theme.StyleSera:
		s.padding, s.header, s.headerUppercase = 12, 48, true
	}
	return s
}

// TableViewState supplies native table bindings and sizing for virtual rows.
type TableViewState struct {
	Key        func(int) any
	RowHeight  float32
	HeaderCell func(ui.Element, int)
	Sort       *ui.Signal[ui.SortOrder]
	SortBy     *ui.Signal[[]ui.SortOrder]
	Columns    *ui.Signal[ui.TableLayout]
	Selection  *ui.Set[any]
	Selected   *ui.Signal[any]
	Cells      *ui.Signal[ui.ColumnRange]
	CellsStyle ui.CellsStyle
	Scroll     *ui.ScrollState
	// Reorder lets the user drag rows. The caller moves them before the row
	// at index to, or to the end when to equals the row count. Indices refer
	// to displayed rows (the current page in a DataTable).
	Reorder func(rows []int, to int)
	rows    interface {
		Visible() (int, int)
		ScrollToEnd()
		ScrollTo(int, mygostyle.Alignment, ...ui.Animation)
	}
}

// VisibleRows reports the native viewport's current first and last row.
func (s *TableViewState) VisibleRows() (first, last int) {
	if s.rows == nil {
		return 0, 0
	}
	return s.rows.Visible()
}

// ScrollToEnd reveals the last row in the mounted table.
func (s *TableViewState) ScrollToEnd() {
	if s.rows != nil {
		s.rows.ScrollToEnd()
	}
}

func tableIndexes(count int) []int {
	rows := make([]int, max(0, count))
	for index := range rows {
		rows[index] = index
	}
	return rows
}

func virtualTable[T any](state *TableViewState, columns []ui.TableColumn, rows func() []T, key func(T) any, content func(ui.Element, T, int)) ui.Element {
	tokens := theme.TokensReader()
	look := func() tableStyle { return tableStyleFor(tokens().Style) }
	line := func() float32 { return look().line }
	fontSize := theme.ControlFontSizeReader()
	font := func() float32 { return fontSize(look().font, 0) }
	nativeParent := ui.Untrack(ui.Current().Theme)
	menus := theme.MenuSource()
	bodyTheme := ui.NewMemo(func() *ui.Theme {
		if menus != nil {
			return theme.ThemeWithMenusFrom(tokens, menus)
		}
		if nativeParent.Focus != mygostyle.Transparent {
			native := *nativeParent
			native.Focus = mygostyle.Transparent
			return &native
		}
		return nativeParent
	})
	livePalette := theme.TokensSource() != nil
	scope := theme.NativeAppearanceScope(func(native *ui.Theme) {
		t, current := tokens(), look()
		native.Spacing = current.header / 8
		native.SurfaceHover = t.Muted.Alpha(.5)
		native.Accent, native.InactiveAccent, native.AccentText = t.Muted, t.Muted, t.Foreground
		if livePalette {
			native.Text, native.TextMuted, native.Border = t.Foreground, t.MutedForeground, t.Border
		}
		if !current.headerUppercase {
			native.TextMuted = t.Foreground
		}
	}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0))
	var table ui.Element
	scope.Children(func() {
		vt := ui.Table(rows, key, columns, func(row T, column int) {
			var body ui.Element
			if state.Cells != nil && state.CellsStyle.CellText != mygostyle.Transparent {
				body = ui.Row()
			} else {
				body = ui.Themed(bodyTheme).Style(mygostyle.Background(mygostyle.Transparent), mygostyle.Direction(mygostyle.Horizontal))
			}
			if align := columns[column].Align; align == mygostyle.Center || align == mygostyle.End {
				body.Style(mygostyle.Justify(align))
			}
			body.Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Dynamic(func() mygostyle.Attr {
				current := look()
				spacing := current.header / 8
				horizontal := current.padding - 2.5*spacing
				vertical := float32(0)
				if state.RowHeight <= 0 {
					vertical = current.padding - 1.5*spacing
				}
				return mygostyle.Margin(vertical, horizontal)
			}), mygostyle.Align(mygostyle.Center), mygostyle.FontSize(font), mygostyle.LineHeight(line)).
				Children(func() { content(body, row, column) })
		}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.FontSize(font), mygostyle.LineHeight(line))
		vt.Rows.RowStyle(virtualTableRowStyle)
		styleTableFocus(vt.Rows.Element, tokens)
		vt.HeaderCell(func(cell ui.Element, column int) {
			styleTableFocus(cell, tokens)
			cell.Style(mygostyle.Dynamic(func() mygostyle.Attr {
				current := look()
				attrs := mygostyle.Of(mygostyle.Padding(0, current.padding), mygostyle.FontSize(font()), mygostyle.LineHeight(current.line))
				if current.headerUppercase {
					size := fontSize(12, 0)
					return mygostyle.Of(attrs, mygostyle.FontSize(size), mygostyle.LineHeight(16.0/12), mygostyle.LetterSpacing(size*.05))
				}
				return attrs
			}))
			if state.HeaderCell != nil {
				state.HeaderCell(cell, column)
			}
		})
		if state.RowHeight > 0 {
			vt.RowHeight(state.RowHeight)
		}
		if state.SortBy != nil {
			vt.SortBy(state.SortBy)
		} else if state.Sort != nil {
			vt.Sort(state.Sort)
		}
		if state.Columns != nil {
			vt.Columns(state.Columns)
		}
		if state.Selection != nil {
			vt.SelectMany(state.Selection)
		} else if state.Selected != nil {
			vt.Select(state.Selected)
		}
		if state.Cells != nil {
			vt.CellSelect(state.Cells).CellsStyle(state.CellsStyle)
		}
		if state.Reorder != nil {
			vt.Reorder(state.Reorder)
		}
		table = vt.Element
		state.rows = vt.Rows
		ui.OnCleanup(func() {
			if state.rows == vt.Rows {
				state.rows = nil
			}
		})
		if state.Scroll != nil {
			vt.Rows.TrackScroll(state.Scroll)
		}
	})
	return table
}

func styleTableFocus(target ui.Element, tokens func() *theme.Tokens) {
	target.FocusRing(false).DrawOver(func(p *ui.Painter, bounds ui.Rect) {
		if target.FocusVisible() {
			p.Border(bounds, tokens().FocusRingColor(), 2, 0)
		}
	})
}

func (s tableStyle) virtualHeight(count int, state *TableViewState) float32 {
	rowHeight := s.header
	if tableFinite(state.RowHeight) && state.RowHeight > 0 {
		rowHeight = state.RowHeight
	}
	return min(tableMaxDimension, s.header+1+float32(count)*rowHeight)
}
