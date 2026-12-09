package display

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// TableWith renders a table with natural-height rows, shared column widths,
// horizontal overflow, cell spans and native cell contents. Live descriptions
// keep the controls for the same section, row and cell keys mounted.
func TableWith(p TableOptions, sections ...TableSection) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	fontSize := theme.ControlFontSizeReader()
	fonts := theme.FontRolesReader()
	look := func() tableStyle { return tableStyleFor(tokens().Style) }
	font := func() float32 { return fontSize(look().font, 0) }
	headingFont := func() float32 {
		if look().headerUppercase {
			return fontSize(12, 0)
		}
		return font()
	}
	invalidMinimum := false
	minimum := tableNonnegative(p.MinWidth, &invalidMinimum)
	description := ui.NewMemoFunc(func() tableDescription {
		columns := p.Columns
		if p.ColumnsSource != nil {
			columns = p.ColumnsSource()
		}
		if p.SectionsSource != nil {
			return prepareTable(columns, p.SectionsSource())
		}
		return prepareTable(columns, sections)
	}, nil)
	viewport := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0))
	if p.Scroll != nil {
		viewport.TrackScroll(p.Scroll)
	}
	layout := &tableLayout{
		widths: make(map[tableCellIdentity]float32), rowHeights: make(map[tableRowIdentity]float32),
		spanHeights: make(map[tableCellIdentity]float32), revision: ui.NewSignal(uint64(0)).OwnedWrite(),
	}
	caption := func() string { return description.Get().caption }
	captionWidth := ui.NewMemo(func() float32 {
		width := float32(0)
		attributes := s.Of(s.Font(fonts().Body), s.FontSize(font()))
		for _, word := range strings.Fields(caption()) {
			width = max(width, c.ShapeText(word, attributes, 0).Width)
		}
		return width
	})
	viewportSize := viewport.Size()
	metrics := ui.NewMemoFunc(func() tableTracks {
		return layout.tracks(description.Get(), look().padding, minimum, viewportSize.Get().Width, captionWidth.Get())
	}, func(a, b tableTracks) bool {
		return a.total == b.total && slices.Equal(a.offsets, b.offsets)
	})
	invalid := func() bool { return invalidMinimum || description.Get().invalid }
	return viewport.Invalid(invalid).Children(func() {
		ui.Column().Style(s.Width(func() float32 { return metrics.Get().total }), s.MinWidth(0), s.Gap(0)).Children(func() {
			label := func() string {
				if p.Label != "" {
					return p.Label
				}
				return caption()
			}
			table := ui.Column().Style(s.Width(s.Fill), s.Gap(0), s.FontSize(font),
				s.LineHeight(func() float32 { return look().line }), s.TextColor(func() s.Color { return tokens().Foreground })).
				Role(ui.RoleTable).Label(label).Description(p.Description).Invalid(invalid)
			ui.Watch(func() [2]int { d := description.Get(); return [2]int{d.rows, len(d.columns)} }, func(size, _ [2]int) {
				table.RowCount(size[0]).ColumnCount(size[1])
			})
			render := tableRenderer{context: c, layout: layout, tokens: tokens, look: look, headingFont: headingFont,
				tracks: metrics.Get, description: description.Get}
			table.Children(func() {
				ui.ForStore(func() []tablePreparedSection { return description.Get().sections },
					func(section tablePreparedSection) tableIdentity { return section.key }, render.section)
			})
			ui.Show(func() bool { return caption() != "" }, func() {
				ui.Box().Style(s.Height(16))
				ui.Text(caption).Style(s.Width(s.Fill), s.TextAlign(s.Center), s.FontSize(font),
					s.LineHeight(func() float32 { return look().line }), s.TextColor(func() s.Color { return tokens().MutedForeground }))
			})
		})
	})
}

type tableRenderer struct {
	context     *ui.Context
	layout      *tableLayout
	tokens      func() *theme.Tokens
	look        func() tableStyle
	headingFont func() float32
	tracks      func() tableTracks
	description func() tableDescription
}

func (r tableRenderer) section(section *ui.Store[tablePreparedSection]) {
	group := ui.Column().Style(s.Width(s.Fill), s.Gap(0)).Role(ui.RoleNone)
	if section.Peek().kind == tableFooter {
		group.Style(s.Background(func() s.Color { return r.tokens().Muted.Alpha(.5) }), s.FontWeight(500))
		group.DrawOver(func(painter *ui.Painter, bounds ui.Rect) {
			painter.Fill(ui.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: min(float32(1), bounds.H)}, r.tokens().Border, 0)
		})
		ui.Effect(func() { _ = r.tokens(); group.Repaint() })
	}
	group.Children(func() {
		ui.ForStore(func() []tablePreparedRow { return section.Get().rows }, func(row tablePreparedRow) tableIdentity { return row.key },
			func(row *ui.Store[tablePreparedRow]) { r.row(section, row) })
	})
}

func (r tableRenderer) row(section *ui.Store[tablePreparedSection], row *ui.Store[tablePreparedRow]) {
	native := ui.Box().Style(s.Width(s.Fill), s.Gap(0), s.Align(s.Stretch),
		s.Columns(func() s.TrackList { return s.Tracks(r.tracks().tracks...) })).Role(ui.RoleRow)
	r.layout.placeSpanRow(native, section, row)
	ui.Watch(func() int { return row.Get().index }, func(index, _ int) { native.RowIndex(index) })
	selected := func() bool {
		p := row.Get().props
		if p.SelectedState != nil {
			return p.SelectedState()
		}
		return p.Selected
	}
	expanded := func() bool {
		p := row.Get().props
		if p.ExpandedState != nil {
			return p.ExpandedState()
		}
		return p.Expanded != nil && *p.Expanded
	}
	native.AccessSelected(selected).Style(
		s.Dynamic(func() s.Attr {
			tokens := r.tokens()
			p := row.Get()
			var attrs []s.Attr
			if p.border && len(p.crossings) == 0 {
				attrs = append(attrs, s.Shadow(s.BoxShadow{Y: -1, Color: tokens.Border, Inset: true}))
			}
			muted := tokens.Muted.Alpha(.5)
			if expanded() {
				attrs = append(attrs, s.Background(muted))
			}
			attrs = append(attrs, s.Hover(s.Background(muted)))
			if selected() {
				attrs = append(attrs, s.Background(tokens.Muted))
			}
			return s.Of(attrs...)
		}),
		motion.Feedback(ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(.4, 0, .2, 1)}, Colors: true}),
	)
	if style := row.Peek().props.Style; style != nil {
		style(native)
	}
	native.Children(func() {
		ui.Show(func() bool { p := row.Get(); return p.border && len(p.crossings) > 0 }, func() {
			tableSpanningRowBorder(func() s.Color { return r.tokens().Border }, func() []float32 { return r.tracks().offsets },
				func() []tableColumnRange { return row.Get().crossings })
		})
		ui.ForStore(func() []tablePreparedCell { return row.Get().cells }, func(cell tablePreparedCell) tableCellIdentity { return cell.key },
			func(cell *ui.Store[tablePreparedCell]) { r.cell(section, row, cell) })
	})
}

func tableCellPadding(p TableCellProps, padding float32) s.Edges {
	vertical := float32(0)
	if p.kind == tableCell {
		vertical = padding
	}
	right := padding
	if p.Checkbox {
		right = 0
	}
	return s.Pad(vertical, right, vertical, padding)
}

func (r tableRenderer) cell(section *ui.Store[tablePreparedSection], row *ui.Store[tablePreparedRow], cell *ui.Store[tablePreparedCell]) {
	key := cell.Peek().key
	align := func() s.Alignment {
		p := cell.Get()
		if p.props.Align != nil {
			return *p.props.Align
		}
		columns := r.description().columns
		if p.col < len(columns) {
			return columns[p.col].Align
		}
		return s.Start
	}
	pad := func() s.Edges { return tableCellPadding(cell.Get().props, r.look().padding) }
	box := ui.Column().Style(s.ColumnStart(func() int { return cell.Get().col + 1 }),
		s.ColumnSpan(func() int { return cell.Get().span }), s.RowSpan(func() int { return cell.Get().rowSpan }),
		s.MinWidth(0), s.Padding(pad), s.Justify(s.Center), s.Align(align),
		s.Dynamic(func() s.Attr {
			p := cell.Get()
			if p.props.kind != tableCell {
				headingAttrs := s.Of(s.FontWeight(500), s.MinHeight(r.look().header))
				if r.look().headerUppercase {
					size := r.headingFont()
					headingAttrs = s.Of(headingAttrs, s.FontSize(size), s.LineHeight(16.0/12), s.LetterSpacing(size*.05), s.TextColor(r.tokens().MutedForeground))
				}
				return headingAttrs
			}
			if p.props.Medium {
				return s.FontWeight(500)
			}
			return s.Attr{}
		}),
		s.Dynamic(func() s.Attr {
			p := cell.Get()
			if p.rowSpan < 2 {
				return s.Attr{}
			}
			at := row.Get().sectionIndex
			offsets := r.tracks().offsets
			if p.col+p.span >= len(offsets) {
				return s.Attr{}
			}
			rows := r.layout.spanRowOffsets(section.Get())
			if at+p.rowSpan >= len(rows) {
				return s.Attr{}
			}
			return s.Of(s.Position(s.Absolute), s.Top(0), s.InsetStart(offsets[p.col]), s.Width(offsets[p.col+p.span]-offsets[p.col]),
				s.Height(max(rows[at+p.rowSpan]-rows[at], r.layout.spanHeights[key])))
		})).Label(func() string {
		p := cell.Get().props
		if p.Content == nil {
			return p.Text
		}
		return ""
	})
	ui.Watch(func() [3]int {
		p := cell.Get()
		return [3]int{row.Get().index, p.col + 1, int(p.props.kind)}
	}, func(positions, _ [3]int) {
		roles := [...]ui.AccessRole{ui.RoleCell, ui.RoleColumnHeader, ui.RoleRowHeader}
		box.Role(roles[positions[2]]).RowIndex(positions[0]).ColumnIndex(positions[1])
	})
	if style := cell.Peek().props.Style; style != nil {
		style(box)
	}
	box.Children(func() {
		content := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleNone)
		content.Children(func() {
			inner := ui.Row().Style(s.AlignSelf(align), s.NoShrink(true), s.MinWidth(0), s.Align(s.Center))
			inner.Children(func() {
				ui.Show(func() bool { return cell.Get().props.Content != nil }, func() {
					cell.Peek().props.Content()
				}, func() {
					ui.Show(func() bool { return cell.Get().props.Text != "" }, func() {
						ui.Text(func() string {
							p := cell.Get().props
							if p.kind != tableCell && r.look().headerUppercase {
								return cases.Upper(language.Make(r.context.Locale())).String(p.Text)
							}
							return p.Text
						}).Style(s.NoWrap(true), s.MaxLines(1)).AccessHidden(true)
					})
				})
			})
			var pending bool
			var measured ui.Size
			publish := func() {
				pending = false
				if !box.Valid() {
					return
				}
				p := cell.Peek()
				padding := ui.Untrack(pad)
				outer, middle := box.LayoutBounds(), content.LayoutBounds()
				insets := padding.Left + padding.Right
				if outer.W > 0 {
					insets = max(0, outer.W-middle.W)
				}
				r.layout.measureCellWidth(key, measured.Width+insets)
				if p.rowSpan > 1 {
					minimumHeight := float32(0)
					if p.props.kind != tableCell {
						minimumHeight = ui.Untrack(r.look).header
					}
					r.layout.measureSpanHeight(key, max(minimumHeight, measured.Height+padding.Top+padding.Bottom))
				}
			}
			content.Measure(func(maxW, maxH float32) (float32, float32) {
				width, height := inner.MeasureWithin(1e30, 1e30)
				next := ui.Size{Width: width, Height: height}
				if next != measured {
					measured = next
					if !pending {
						pending = true
						r.context.Post(publish)
					}
				}
				return inner.MeasureWithin(maxW, maxH)
			})
			boxSize, contentSize, innerSize := box.Size(), content.Size(), inner.Size()
			ui.Effect(func() {
				_ = boxSize.Get()
				_ = contentSize.Get()
				_ = innerSize.Get()
				width, height := inner.MeasureWithin(1e30, 1e30)
				measured = ui.Size{Width: width, Height: height}
				publish()
			})

		})
	})
	ui.OnCleanup(func() {
		delete(r.layout.widths, key)
		delete(r.layout.spanHeights, key)
	})
}
