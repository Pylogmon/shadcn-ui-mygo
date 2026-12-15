package display

import (
	"math"
	"strconv"
	"strings"
	"sync"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type TextStyle int

const (
	Paragraph TextStyle = iota
	H1
	H2
	H3
	H4
	Lead
	Large
	Small
	Muted
	Blockquote
	InlineCode
)

type TypographyProps struct {
	// AlignSelf positions the text block across its parent's axis; zero is Start.
	AlignSelf mygostyle.Alignment
}

type typographyFlow struct {
	count     int
	bottom    float32
	suspended bool
}

var typographyFlows sync.Map // map[*ui.Context]*typographyFlow

func typographyFlowOf() *typographyFlow {
	if flow, ok := typographyFlows.Load(ui.Current()); ok {
		return flow.(*typographyFlow)
	}
	return nil
}

// TypographyProse supplies spacing for the document's native text, links and lists.
func TypographyProse(content func()) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(0),
		mygostyle.FontSize(16), mygostyle.LineHeight(1.5), mygostyle.TextColor(func() mygostyle.Color { return tokens().Foreground })).
		Role(ui.RoleArticle)
	previous, nested := typographyFlows.Swap(c, &typographyFlow{})
	defer func() {
		if nested {
			typographyFlows.Store(c, previous)
		} else {
			typographyFlows.Delete(c)
		}
	}()
	return root.Children(func() {
		if content != nil {
			content()
		}
	})
}

func typographyFlowBlock(e ui.Element, style TextStyle) ui.Element {
	s := typographyFlowOf()
	if s == nil || s.suspended {
		return e
	}
	top, bottom := float32(0), float32(0)
	switch style {
	case Paragraph, Lead:
		if s.count > 0 {
			top = 24
		}
	case H2:
		if s.count > 0 {
			top = 40
		}
	case H3, H4:
		if s.count > 0 {
			top = 32
		}
	case Blockquote:
		top = 24
	}
	e.Style(mygostyle.Margin(max(0, top-s.bottom), 0, bottom, 0))
	s.count++
	s.bottom = bottom
	return e
}

func typographyFlowContainer(e ui.Element, content func()) ui.Element {
	s := typographyFlowOf()
	if s == nil || s.suspended {
		return e.Children(content)
	}
	e.Style(mygostyle.Margin(max(0, float32(24)-s.bottom), 0, 24, 0))
	s.count++
	s.bottom = 24
	s.suspended = true
	defer func() { s.suspended = false }()
	return e.Children(content)
}

func typographyAppearance(e ui.Element, style TextStyle) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	e.Style(mygostyle.MinWidth(0), mygostyle.TextColor(func() mygostyle.Color { return tokens().Foreground }), mygostyle.FontSize(16), mygostyle.FontWeight(400), mygostyle.LetterSpacing(0), mygostyle.TextAlign(mygostyle.Start), mygostyle.LineHeight(1.5))
	switch style {
	case H1:
		e.Style(mygostyle.FontSize(36), mygostyle.FontWeight(800), mygostyle.LineHeight(40.0/36.0), mygostyle.LetterSpacing(-.9), mygostyle.Balance(true)).Role(ui.RoleHeading).Level(1)
	case H2:
		e.Style(mygostyle.FontSize(30), mygostyle.FontWeight(600), mygostyle.FixedLineHeight(36), mygostyle.LetterSpacing(-.75), mygostyle.Padding(0, 0, 8, 0), mygostyle.BorderColor(func() mygostyle.Color { return tokens().Border }), mygostyle.BorderWidth(0, 0, 1, 0)).Role(ui.RoleHeading).Level(2)
	case H3:
		e.Style(mygostyle.FontSize(24), mygostyle.FontWeight(600), mygostyle.LineHeight(4.0/3.0), mygostyle.LetterSpacing(-.6)).Role(ui.RoleHeading).Level(3)
	case H4:
		e.Style(mygostyle.FontSize(20), mygostyle.FontWeight(600), mygostyle.LineHeight(1.4), mygostyle.LetterSpacing(-.5)).Role(ui.RoleHeading).Level(4)
	case Paragraph:
		e.Style(mygostyle.LineHeight(1.75))
	case Lead:
		e.Style(mygostyle.FontSize(20), mygostyle.LineHeight(1.4), mygostyle.TextColor(func() mygostyle.Color { return tokens().MutedForeground }))
	case Large:
		e.Style(mygostyle.FontSize(18), mygostyle.FontWeight(600), mygostyle.LineHeight(28.0/18.0))
	case Small:
		e.Style(mygostyle.FontSize(14), mygostyle.FontWeight(500), mygostyle.LineHeight(1))
	case Muted:
		e.Style(mygostyle.FontSize(14), mygostyle.LineHeight(20.0/14.0), mygostyle.TextColor(func() mygostyle.Color { return tokens().MutedForeground }))
	case Blockquote:
		e.Style(mygostyle.Italic(true), mygostyle.PaddingStart(24), mygostyle.BorderColor(func() mygostyle.Color { return tokens().Border }))
		e.Style(mygostyle.Dynamic(func() mygostyle.Attr {
			if c.Direction() == ui.RightToLeft {
				return mygostyle.BorderWidth(0, 2, 0, 0)
			}
			return mygostyle.BorderWidth(0, 0, 0, 2)
		}))
	case InlineCode:
		e.Style(mygostyle.FontSize(14), mygostyle.FontWeight(600), mygostyle.Font("monospace"), mygostyle.LineHeight(1.5))
	}
	return typographyFlowBlock(e, style)
}

func Typography(text string, style TextStyle) ui.Element {
	if style == InlineCode {
		return TypographyWith(text, style, TypographyProps{})
	}
	return typographyAppearance(ui.Text(text), style)
}

// TypographyWith adds explicit outer alignment, including content-sized
// InlineCode. Typography keeps its existing default layout for every style.
func TypographyWith(text string, style TextStyle, p TypographyProps) ui.Element {
	if style == InlineCode {
		return typographyAppearance(ui.Spans([]ui.Span{TypographyCodeSpan(text)}), style).Style(mygostyle.AlignSelf(max(mygostyle.Start, p.AlignSelf)))
	}
	return typographyAppearance(ui.Text(text), style).Style(mygostyle.AlignSelf(max(mygostyle.Start, p.AlignSelf)))
}

// TypographyRich wraps native inline Text/Link/RichText children as one
// paragraph. Arbitrary layout controls belong outside this text-only callback.
func TypographyRich(style TextStyle, content func()) ui.Element {
	root := typographyAppearance(ui.RichText(func() {}), style)
	s := typographyFlowOf()
	if s != nil {
		previous := s.suspended
		s.suspended = true
		defer func() { s.suspended = previous }()
	}
	root.Children(func() {
		if content != nil {
			content()
		}
	})
	bound := false
	ui.Watch(root.Size().Get, func(size, _ ui.Size) {
		if !bound && size.Width > 0 {
			bound = true
			// MyGo installs its native inline link navigation during layout.
			root.OnKey(func(event ui.KeyEvent) bool { return event.Key == ui.KeySpace && event.Mods == 0 })
		}
	})
	return root
}

// TypographyCodeSpan has real native inline padding and rounded background;
// ordinary element padding is not preserved by MyGo inline text merging.
func TypographyCodeSpan(text string) ui.Span {
	tokens := ui.Untrack(theme.TokensOf)
	return ui.Span{Text: text, Style: mygostyle.Of(mygostyle.LetterSpacing(0), mygostyle.Font("monospace"), mygostyle.FontSize(14), mygostyle.FontWeight(600), mygostyle.TextColor(tokens.Foreground), mygostyle.Background(tokens.Muted), mygostyle.Radius(4), mygostyle.Padding(3.2, 4.8))}
}

func TypographyCode(text string) ui.Element {
	return TypographyCodeWith(text, TypographyProps{})
}

func TypographyCodeWith(text string, p TypographyProps) ui.Element {
	return ui.Spans([]ui.Span{TypographyCodeSpan(text)}).Style(mygostyle.AlignSelf(max(mygostyle.Start, p.AlignSelf)), mygostyle.MinWidth(0), mygostyle.FontSize(14), mygostyle.LineHeight(1.5))
}

func TypographyLink(text, url string) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	color := ui.Untrack(func() mygostyle.Color { return theme.ReadableForeground(t.Primary) })
	tokens := theme.TokensReader()
	return ui.Link(text, url).FocusRing(false).
		Style(mygostyle.FontWeight(500), mygostyle.TextColor(color), mygostyle.Underline(true), mygostyle.UnderlineOffset(4),
			mygostyle.Dynamic(func() mygostyle.Attr {
				return mygostyle.FocusVisible(mygostyle.Shadow(mygostyle.BoxShadow{Spread: 3, Color: tokens().FocusRingColor().Alpha(.5)}))
			}))
}

type TypographyListItem struct {
	Key, Text string
	Content   func()
}
type TypographyListProps struct {
	Label   string
	Ordered bool
	Start   int
}
type typographyItemKey struct {
	kind    uint8
	key     string
	ordinal int
}

func TypographyList(items []TypographyListItem, options ...TypographyListProps) ui.Element {
	c := ui.Current()
	p := TypographyListProps{}
	if len(options) > 0 {
		p = options[0]
	}
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(8), mygostyle.Padding(8, 0, 0, 0), mygostyle.PaddingStart(24), mygostyle.FontSize(16), mygostyle.LineHeight(1.5), mygostyle.TextColor(ui.Untrack(theme.TokensOf).Foreground)).Role(ui.RoleList).Label(p.Label)

	start := p.Start
	if start == 0 {
		start = 1
	}
	if len(items) > 0 && start > math.MaxInt-(len(items)-1) {
		start = 1
		root.Invalid(true)
	}
	markerWidth, indent := float32(16), float32(24)
	if p.Ordered {
		for i := range items {
			width := ui.ShapeText(strconv.Itoa(start+i)+".", mygostyle.Of(mygostyle.Font(c.Theme().Font), mygostyle.FontSize(16), mygostyle.FontWeight(400)), 0).Width
			markerWidth = max(markerWidth, width)
		}
		indent = max(indent, markerWidth+8)
		root.Style(mygostyle.PaddingStart(indent))
	}
	return typographyFlowContainer(root, func() {
		occurrences := map[string]int{}
		for i, item := range items {
			key := item.Key
			if key == "" {
				key = "index:" + strconv.Itoa(i)
			} else {
				key = "key:" + key
			}
			ordinal := occurrences[key]
			occurrences[key]++
			ui.Column().Key(typographyItemKey{0, key, ordinal}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Role(ui.RoleListItem).PositionInSet(i+1, len(items)).Children(func() {
				marker := "•"
				if p.Ordered {
					marker = strconv.Itoa(start+i) + "."
				}
				mark := ui.Text(marker).Key(typographyItemKey{1, "marker", 0}).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Width(markerWidth), mygostyle.TextAlign(mygostyle.End)).IgnoreInput(true).AccessHidden(true)
				if ui.Untrack(c.Direction) == ui.RightToLeft {
					mark.Style(mygostyle.Right(mygostyle.Offset(-indent)))
				} else {
					mark.Style(mygostyle.Left(mygostyle.Offset(-indent)))
				}
				ui.Column().Key(typographyItemKey{2, "content", 0}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(func() {
					if item.Content != nil {
						item.Content()
					} else {
						ui.Text(item.Text)
					}
				})
			})
		}
	})
}

type TypographyTableColumn struct {
	Key, Title string
	Align      mygostyle.Alignment
}
type TypographyTableRow struct {
	Key   string
	Cells []string
}
type TypographyTableProps struct {
	Label         string
	Columns       []TypographyTableColumn
	Rows          []TypographyTableRow
	ColumnsSource func() []TypographyTableColumn
	RowsSource    func() []TypographyTableRow
	// MinWidth permits a readable horizontally scrolling table in a narrow
	// native viewport. Zero lets equal columns wrap inside the available width.
	MinWidth float32
	// SizeColumnsToText distributes width using the measured text in headers
	// and plain cells. It keeps the longest word readable in a narrow viewport.
	SizeColumnsToText bool
	// CellContent builds the controls at the cell’s initial coordinates.
	CellContent func(int, int)
}

type typographyTableColumn struct {
	TypographyTableColumn
	key   tableIdentity
	index int
}

type typographyTableRow struct {
	TypographyTableRow
	key   tableIdentity
	index int
}

func TypographyTable(p TypographyTableProps) ui.Element {
	c := ui.Current()
	t := theme.TokensReader()
	viewport := ui.ScrollView().Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Overflow(mygostyle.ScrollX), mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0))
	invalid := false
	minimum := tableNonnegative(p.MinWidth, &invalid)
	viewport.Invalid(invalid)
	columns := ui.NewMemoFunc(func() []typographyTableColumn {
		source := p.Columns
		if p.ColumnsSource != nil {
			source = p.ColumnsSource()
		}
		seen := make(map[string]int)
		result := make([]typographyTableColumn, len(source))
		for i, column := range source {
			result[i] = typographyTableColumn{column, tableIdentityFor(1, column.Key, i, seen), i}
		}
		return result
	}, nil)
	rows := ui.NewMemoFunc(func() []typographyTableRow {
		if len(columns.Get()) == 0 {
			return nil
		}
		source := p.Rows
		if p.RowsSource != nil {
			source = p.RowsSource()
		}
		seen := make(map[string]int)
		result := make([]typographyTableRow, 1, len(source)+1)
		for i, row := range source {
			result = append(result, typographyTableRow{row, tableIdentityFor(1, row.Key, i, seen), i + 1})
		}
		return result
	}, nil)
	type sizing struct {
		columns mygostyle.TrackList
		width   float32
	}
	width := viewport.Size()
	font := ui.Untrack(c.Theme).Font
	size := ui.NewMemoFunc(func() sizing {
		columnData := columns.Get()
		if !p.SizeColumnsToText {
			return sizing{mygostyle.Repeat(len(columnData), mygostyle.Fr(1)), minimum}
		}
		tracks, textMinimum := typographyTextTracks(c, font, columnData, rows.Get(), p.CellContent != nil)
		return sizing{mygostyle.Tracks(tracks...), max(minimum, textMinimum, width.Get().Width)}
	}, nil)
	return typographyFlowContainer(viewport, func() {
		table := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(func() float32 { return size.Get().width }),
			mygostyle.Gap(0), mygostyle.BorderWidth(func() float32 {
				if len(columns.Get()) == 0 {
					return 0
				}
				return 1
			}), mygostyle.BorderColor(func() mygostyle.Color { return t().Border }),
			mygostyle.FontSize(16), mygostyle.LineHeight(1.5), mygostyle.TextColor(func() mygostyle.Color { return t().Foreground })).
			Role(ui.RoleTable).Label(p.Label)
		ui.Watch(func() [2]int { return [2]int{len(rows.Get()), len(columns.Get())} }, func(count, _ [2]int) {
			table.RowCount(count[0]).ColumnCount(count[1])
		})
		table.Children(func() {
			ui.ForStore(rows, func(row typographyTableRow) tableIdentity { return row.key }, func(row *ui.Store[typographyTableRow]) {
				header := row.Peek().index == 0
				r := ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(0),
					mygostyle.Columns(func() mygostyle.TrackList { return size.Get().columns }),
					mygostyle.BorderColor(func() mygostyle.Color { return t().Border }),
					mygostyle.Dynamic(func() mygostyle.Attr {
						if row.Get().index < len(rows.Get())-1 {
							return mygostyle.BorderWidth(0, 0, 1, 0)
						}
						return mygostyle.BorderWidth(0)
					}),
					mygostyle.Background(func() mygostyle.Color {
						if !header && row.Get().index%2 == 0 {
							return t().Muted
						}
						return mygostyle.Transparent
					})).Role(ui.RoleRow)
				ui.Watch(func() int { return row.Get().index + 1 }, func(index, _ int) { r.RowIndex(index) })
				r.Children(func() {
					ui.ForStore(columns, func(column typographyTableColumn) tableIdentity { return column.key }, func(column *ui.Store[typographyTableColumn]) {
						direction := ui.Untrack(c.Direction)
						cell := ui.Column().Style(mygostyle.MinWidth(0), mygostyle.Padding(8, 16),
							mygostyle.TextAlign(func() mygostyle.Alignment {
								align := column.Get().Align
								if align == 0 {
									return mygostyle.Start
								}
								return align
							}),
							mygostyle.BorderColor(func() mygostyle.Color { return t().Border }),
							mygostyle.Dynamic(func() mygostyle.Attr {
								if column.Get().index >= len(columns.Get())-1 {
									return mygostyle.BorderWidth(0)
								}
								if direction == ui.RightToLeft {
									return mygostyle.BorderWidth(0, 0, 0, 1)
								}
								return mygostyle.BorderWidth(0, 1, 0, 0)
							})).Role(ui.RoleCell)
						ui.Watch(func() int { return column.Get().index + 1 }, func(index, _ int) { cell.ColumnIndex(index) })
						text := func() string {
							if header {
								return column.Get().Title
							}
							cells, i := row.Get().Cells, column.Get().index
							if i < len(cells) {
								return cells[i]
							}
							return ""
						}
						if header {
							cell.Role(ui.RoleColumnHeader).Style(mygostyle.FontWeight(700))
						}
						if header || p.CellContent == nil {
							cell.Label(text).Children(func() { ui.Text(text).AccessHidden(true) })
						} else {
							cell.Children(func() { p.CellContent(row.Peek().index-1, column.Peek().index) })
						}
					})
				})
			})
		})
	})
}

func typographyTextTracks(c *ui.Context, font string, columns []typographyTableColumn, rows []typographyTableRow, customContent bool) ([]mygostyle.Track, float32) {
	tracks := make([]mygostyle.Track, len(columns))
	minimum := float32(2) // Table's outer border.
	for i, column := range columns {
		var preferred, longestWord float32
		measure := func(text string, weight int) {
			attrs := mygostyle.Of(mygostyle.Font(font), mygostyle.FontSize(16), mygostyle.FontWeight(mygostyle.Weight(weight)))
			width := c.ShapeText(text, attrs, 0).Width
			preferred = max(preferred, width)
			for _, word := range strings.Fields(text) {
				width = c.ShapeText(word, attrs, 0).Width
				longestWord = max(longestWord, width)
			}
		}
		measure(column.Title, 700)
		if !customContent {
			for _, row := range rows {
				if i < len(row.Cells) {
					measure(row.Cells[i], 400)
				}
			}
		}
		padding := float32(32)
		if i < len(columns)-1 {
			padding++
		}
		columnMin := float32(math.Ceil(float64(longestWord))) + padding
		tracks[i] = mygostyle.Fr(preferred + padding).Min(columnMin)
		minimum += columnMin
	}
	return tracks, minimum
}
