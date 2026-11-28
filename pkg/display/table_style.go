package display

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type tableStyle struct {
	font, line      float32
	padding, header float32
	headerUppercase bool
}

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

func (s tableStyle) cellFont(c *ui.Context, header bool) float32 {
	if header && s.headerUppercase {
		return theme.ControlFontSize(c, 12, 0)
	}
	return theme.ControlFontSize(c, s.font, 0)
}

func (s tableStyle) headerText(c *ui.Context, text string) string {
	if s.headerUppercase {
		return cases.Upper(language.Make(c.Locale())).String(text)
	}
	return text
}

// virtualTable updates native paint and header metrics without replacing the
// ListState, which MyGo also uses when building rows during layout.
func virtualTable(c *ui.Context, state *ui.ListState, columns []ui.TableColumn, count int, content func(ui.Element, int, int)) ui.Element {
	tokens := theme.TokensOf(c)
	style := tableStyleFor(tokens.Style)
	nativeParent := c.Theme()
	font, headerFont := style.cellFont(c, false), style.cellFont(c, true)
	scope := theme.NativeAppearanceScope(c, func(native *ui.Theme) {
		native.Spacing = style.header / 8
		native.SurfaceHover = tokens.Muted.Alpha(.5)
		native.Accent, native.InactiveAccent, native.AccentText = tokens.Muted, tokens.Muted, tokens.Foreground
		if !style.headerUppercase {
			native.TextMuted = tokens.Foreground
		}
	}).FillWidth().MinWidth(0)
	var table ui.Element
	scope.Children(func() {
		header := state.HeaderCell
		defer func() { state.HeaderCell = header }()
		state.HeaderCell = func(cell ui.Element, column int) {
			cell.Padding(0, style.padding).FontSize(headerFont).LineHeight(style.line)
			if style.headerUppercase {
				cell.LineHeight(16.0 / 12).LetterSpacing(headerFont * .05)
			}
			if header != nil {
				header(cell, column)
			}
		}
		table = ui.Table(c, state, columns, count, func(row, column int) {
			// Native cells derive their inset from Spacing. Extend the visual
			// area back to the source inset while restoring the theme for
			// controls inside it. The native cell still owns input and clipping.
			horizontal := style.padding - c.Theme().Space(2.5)
			vertical := float32(0)
			if state.RowHeight <= 0 {
				vertical = style.padding - c.Theme().Space(1.5)
			}
			var body ui.Element
			if state.CellSelect && state.CellsStyle.CellText != ui.Transparent {
				// Inherit the caller's selected-cell text color from the native cell.
				body = ui.Row(c)
			} else {
				body = ui.Themed(c, nativeParent).Background(ui.Transparent).Row()
			}
			if align := columns[column].Align; align == ui.Center || align == ui.End {
				body.Justify(align)
			}
			body.Grow(1).MinWidth(0).Margin(vertical, horizontal).AlignItems(ui.Center).
				FontSize(font).LineHeight(style.line).Children(func() { content(body, row, column) })
		}).FillWidth().FontSize(font).LineHeight(style.line)
	})
	return table
}

func (s tableStyle) virtualHeight(rowCount int, state *ui.ListState) float32 {
	rowHeight := s.header
	if tableFinite(state.RowHeight) && state.RowHeight > 0 {
		rowHeight = state.RowHeight
	}
	return min(tableMaxDimension, s.header+1+float32(rowCount)*rowHeight)
}
