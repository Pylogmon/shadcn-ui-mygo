package display

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/layouttest"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTableStaticStyleHooksConfigureLiveNativeRowsAndCells(t *testing.T) {
	builds, rows, cells := 0, 0, 0
	background := s.RGB(20, 55, 100)
	foreground := s.RGB(230, 40, 30)
	r := ui.NewTesterWith(func() {
		builds++
		theme.Apply()
		TableWith(TableOptions{Label: "Styled"}, TableBody(TableRow(TableRowProps{Key: "value", Style: func(row ui.Element) {
			rows++
			if !row.Valid() {
				t.Fatal("row style received an expired frame element")
			}
			row.Style(s.Height(56), s.Background(background))
		}}, TableCell("Value", TableCellProps{Style: func(cell ui.Element) {
			cells++
			cell.Label("Styled value").Description("Native cell description").Style(s.FontSize(18), s.TextColor(foreground))
		}}))))
	}, 300, 180, ui.TesterOptions{ReduceMotion: true})
	cell := tableAccess(t, r, ui.RoleCell, "Styled value")
	if cell.Bounds.H != 56 || cell.Description != "Native cell description" || rows != builds || cells != builds {
		t.Fatalf("live styling did not reach native geometry/metadata or ran outside its build: cell=%+v callbacks=%d/%d builds=%d", cell, rows, cells, builds)
	}
	image := r.Image()
	if pixel := image.RGBAAt(2, 25); pixel != (color.RGBA{20, 55, 100, 255}) {
		t.Fatalf("row style did not override the actual source background: %v", pixel)
	}
	colored := 0
	for y := 0; y < 56; y++ {
		for x := 0; x < 100; x++ {
			pixel := image.RGBAAt(x, y)
			if pixel.R > 100 && int(pixel.R) > int(pixel.B)*2 {
				colored++
			}
		}
	}
	if colored < 10 {
		t.Fatal("cell style did not change its actual native glyph colors")
	}
}

func TestTableCompatibleCaptionUsesSourceMargin(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		Table(TableProps{Columns: []ui.TableColumn{{Title: "Invoice"}}, Rows: [][]string{{"INV001"}}, Caption: "Recent invoices"})
	}, 480, 300)
	caption, ok := r.Find("Recent invoices")
	if !ok {
		t.Fatal("caption missing")
	}
	var bounds ui.Rect
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleTable {
			bounds = node.Bounds
			break
		}
	}
	if gap := caption.Y - (bounds.Y + bounds.H); math.Abs(float64(gap-16)) > .1 {
		t.Fatalf("source caption margin is 16 DIP, got %g", gap)
	}
}

func tableAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := r.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing native role %v %q: %+v", role, name, r.AccessAll())
	}
	return a
}

type tableTestLayout map[string]*layouttest.BoundsProbe

func (layout tableTestLayout) bind(name string, e ui.Element) {
	probe := layout[name]
	if probe == nil {
		probe = new(layouttest.BoundsProbe)
		layout[name] = probe
	}
	probe.Bind(e)
}

func (layout tableTestLayout) track(name string) func(ui.Element) {
	return func(e ui.Element) { layout.bind(name, e) }
}

func (layout tableTestLayout) bounds(name string) ui.Rect {
	if probe := layout[name]; probe != nil {
		return probe.Bounds()
	}
	return ui.Rect{}
}

func TestTableStaticCompoundSectionsShareColumnsAndFooterSpan(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		TableWith(TableOptions{Label: "Invoices", Columns: []TableColumn{{Key: "invoice", Width: 100}, {Key: "status"}, {Key: "amount", Align: s.End}}},
			TableCaption("Recent invoices"),
			TableHeader(TableRow(TableRowProps{Key: "head"}, TableHead("Invoice"), TableHead("Status"), TableHead("Amount"))),
			TableBody(TableRow(TableRowProps{Key: "one"}, TableRowHead("INV001"), TableCell("Paid"), TableCell("$250.00"))),
			TableFooter(TableRow(TableRowProps{Key: "total"}, TableCell("Total", TableCellProps{ColSpan: 2}), TableCell("$250.00"))),
		)
	}, 480, 300)
	table := tableAccess(t, r, ui.RoleTable, "Invoices")
	if table.RowCount != 3 || table.ColumnCount != 3 {
		t.Fatalf("native table dimensions=%+v", table)
	}
	head := tableAccess(t, r, ui.RoleColumnHeader, "Invoice")
	rowHead := tableAccess(t, r, ui.RoleRowHeader, "INV001")
	if math.Abs(float64(head.Bounds.W-100)) > .1 || head.Bounds.X != rowHead.Bounds.X || head.Bounds.W != rowHead.Bounds.W {
		t.Fatalf("column width did not carry across sections: head=%v body=%v", head.Bounds, rowHead.Bounds)
	}
	if head.Bounds.H != 40 {
		t.Fatalf("source header height=%g, want40", head.Bounds.H)
	}
	total := tableAccess(t, r, ui.RoleCell, "Total")
	if total.ColumnSpan != 2 || total.ColumnIndex != 1 || total.RowIndex != 3 || total.Bounds.W <= head.Bounds.W {
		t.Fatalf("native footer span/index was lost: span=%d col=%d row=%d width=%g first=%g", total.ColumnSpan, total.ColumnIndex, total.RowIndex, total.Bounds.W, head.Bounds.W)
	}
	caption, _ := r.Find("Recent invoices")
	if gap := caption.Y - table.Bounds.Y - table.Bounds.H; math.Abs(float64(gap-16)) > .1 {
		t.Fatalf("source caption margin=%g, want16", gap)
	}
	for _, a := range r.AccessAll() {
		if a.Role == ui.RoleRow && a.RowIndex == 1 && a.Bounds.H != 40 {
			t.Fatalf("source header row height=%g, want40", a.Bounds.H)
		}
	}
}

func TestTableStaticCaptionReservesOnlyItsUnbreakableWidth(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			const large = "InvoiceMeasurementReferenceIdentifier"
			const wrapper = "The last invoice is awaiting a reply from the account owner."
			const viewportWidth = 150
			caption := ui.NewSignal(large)
			var scroll ui.ScrollState = *ui.NewScrollState()
			var intrinsic float32
			layout := make(tableTestLayout)
			r := ui.NewTesterWith(func() {
				theme.Apply()
				intrinsic = ui.ShapeText(large, s.FontSize(14), 0).Width
				TableWith(TableOptions{Label: "Invoices", Scroll: &scroll, SectionsSource: func() []TableSection {
					return []TableSection{
						TableBody(TableRow(TableRowProps{}, TableCell("One", TableCellProps{Style: layout.track("One")}), TableCell("Two", TableCellProps{Style: layout.track("Two")}))),
						TableCaption(caption.Get()),
					}
				}})
			}, viewportWidth, 200, ui.TesterOptions{ReduceMotion: true})
			r.SetDirection(direction)
			captionBounds, ok := r.Find(large)
			if !ok {
				t.Fatal("caption did not render")
			}
			visibleCaptions := 0
			for _, text := range r.Texts() {
				if text == large {
					visibleCaptions++
				}
			}
			if visibleCaptions != 1 {
				t.Fatalf("expected one visible caption, got %d", visibleCaptions)
			}
			table := tableAccess(t, r, ui.RoleTable, "Invoices")
			first, second := layout.bounds("One"), layout.bounds("Two")
			if table.Bounds.W != viewportWidth || math.Abs(float64(scroll.MaxX()-(intrinsic-viewportWidth))) > .1 ||
				math.Abs(float64(first.W+second.W-intrinsic)) > .1 || captionBounds.H > 22 {
				t.Errorf("unbreakable caption did not widen the table: caption=%+v table=%+v reach=%v intrinsic=%v", captionBounds, table.Bounds, scroll.MaxX(), intrinsic)
			}
			scroll.ScrollTo(scroll.MaxX(), scroll.Y())
			r.Frame()
			caption.Set(wrapper)
			r.Advance(48 * time.Millisecond)
			wrapped, ok := r.Find(wrapper)
			if table := tableAccess(t, r, ui.RoleTable, "Invoices"); !ok || wrapped.H <= 22 || table.Bounds.W != viewportWidth || scroll.X() != 0 || scroll.MaxX() != 0 {
				t.Errorf("ordinary caption should wrap in the viewport: caption=%+v table=%+v scroll=%+v", wrapped, table.Bounds, scroll)
			}
		})
	}
}

func TestTableStaticRowSpanReservesColumnsAndPreservesNativeControls(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			contentHeight := ui.NewSignal(float32(124))
			value := ui.NewSignal("draft")
			r := ui.NewTester(func() {
				theme.Apply()
				TableWith(TableOptions{Label: "Schedules"},
					TableHeader(TableRow(TableRowProps{}, TableHead("Team"), TableHead("Morning"), TableHead("Afternoon"))),
					TableBody(
						TableRow(TableRowProps{Key: "monday"},
							TableRowHead("", TableCellProps{Key: "team", RowSpan: 2, Style: func(cell ui.Element) { cell.Label("Team A") },
								Content: func() {
									ui.Column().Style(s.Width(110), s.Height(contentHeight), s.Justify(s.End)).Children(func() {
										ui.TextInput(value).Style(s.Width(s.Fill)).Label("Team name")
									})
								}}), TableCell("Monday morning"), TableCell("Monday afternoon")),
						TableRow(TableRowProps{Key: "tuesday", Selected: true}, TableCell("Tuesday", TableCellProps{ColSpan: 2}))),
					TableFooter(TableRow(TableRowProps{}, TableCell("Total", TableCellProps{ColSpan: 3}))),
				)
				ui.Button("After table")
			}, 540, 400)
			r.SetDirection(direction)
			r.Advance(64 * time.Millisecond)
			team := tableAccess(t, r, ui.RoleRowHeader, "Team A")
			monday := tableAccess(t, r, ui.RoleCell, "Monday morning")
			tuesday := tableAccess(t, r, ui.RoleCell, "Tuesday")
			total := tableAccess(t, r, ui.RoleCell, "Total")
			table := tableAccess(t, r, ui.RoleTable, "Schedules")
			if table.Invalid || table.RowCount != 4 || table.ColumnCount != 3 || team.RowSpan != 2 || team.RowIndex != 2 || team.ColumnIndex != 1 ||
				tuesday.RowIndex != 3 || tuesday.ColumnIndex != 2 || tuesday.ColumnSpan != 2 || total.ColumnIndex != 1 {
				t.Fatalf("unexpected table coordinates or spans: table=%+v team=%+v Tuesday=%+v Total=%+v", table, team, tuesday, total)
			}
			if team.Bounds.H < contentHeight.Peek() || math.Abs(float64(team.Bounds.Y+team.Bounds.H-tuesday.Bounds.Y-tuesday.Bounds.H)) > .25 ||
				math.Abs(float64(monday.Bounds.Y+monday.Bounds.H-tuesday.Bounds.Y)) > .25 {
				t.Fatalf("row heights did not cover the spanning cell: team=%v Monday=%v Tuesday=%v", team.Bounds, monday.Bounds, tuesday.Bounds)
			}
			if direction == ui.LeftToRight && team.Bounds.X+team.Bounds.W > tuesday.Bounds.X+.25 ||
				direction == ui.RightToLeft && tuesday.Bounds.X+tuesday.Bounds.W > team.Bounds.X+.25 {
				t.Fatalf("spanning cell overlaps the next logical column: team=%v Tuesday=%v", team.Bounds, tuesday.Bounds)
			}
			field := tableAccess(t, r, ui.RoleTextField, "Team name").Bounds
			if field.Y+field.H/2 <= tuesday.Bounds.Y {
				t.Fatalf("test editor never reached the next row: field=%v Tuesday=%v", field, tuesday.Bounds)
			}
			r.ClickAt(ui.Point{X: field.X + field.W/2, Y: field.Y + field.H/2})
			if !r.Focused("Team name") {
				t.Fatal("the next row intercepted a click in the spanning cell")
			}
			r.Key(ui.Cmd, ui.KeyA)
			contentHeight.Set(44)
			r.Advance(64 * time.Millisecond)
			r.Type("updated")
			if value.Get() != "updated" || !r.Focused("Team name") || tableAccess(t, r, ui.RoleRowHeader, "Team A").Bounds.H >= team.Bounds.H {
				t.Fatalf("shrinking spanning content lost selection, focus or row reflow: value=%q", value.Get())
			}
			r.Key(0, ui.KeyTab)
			if !r.Focused("After table") {
				t.Fatal("the spanning control changed the table's Tab exit")
			}
			r.Advance(time.Second)
			if r.FrameRequested() {
				t.Fatal("settled spans kept the table drawing")
			}
		})
	}
}

func TestTableStaticCombinedSpanFindsAFreeColumnRun(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		TableWith(TableOptions{Label: "Combined spans"},
			TableHeader(
				TableRow(TableRowProps{}, TableHead("Name"), TableHead("Availability", TableCellProps{ColSpan: 2, RowSpan: 8})),
				TableRow(TableRowProps{}, TableHead("Follow-up", TableCellProps{ColSpan: 2})),
			),
			TableBody(TableRow(TableRowProps{}, TableCell("First cell in body"))),
		)
	}, 500, 280)
	table := tableAccess(t, r, ui.RoleTable, "Combined spans")
	availability := tableAccess(t, r, ui.RoleColumnHeader, "Availability")
	followup := tableAccess(t, r, ui.RoleColumnHeader, "Follow-up")
	body := tableAccess(t, r, ui.RoleCell, "First cell in body")
	if table.Invalid || table.ColumnCount != 5 || availability.ColumnIndex != 2 || availability.ColumnSpan != 2 || availability.RowSpan != 2 ||
		followup.ColumnIndex != 4 || followup.ColumnSpan != 2 || body.ColumnIndex != 1 || availability.Bounds.Y+availability.Bounds.H > body.Bounds.Y+.25 {
		t.Fatalf("combined span overlapped a slot or crossed a section: table=%+v availability=%+v follow-up=%+v body=%+v", table, availability, followup, body)
	}
}

func TestTableStaticSpanRedistributesWidthAroundCappedColumns(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var scroll ui.ScrollState = *ui.NewScrollState()
			layout := make(tableTestLayout)
			wideFirst, allCapped := ui.NewSignal(true), ui.NewSignal(false)
			r := ui.NewTester(func() {
				theme.Apply()
				options := TableOptions{Scroll: &scroll, ColumnsSource: func() []TableColumn {
					columns := []TableColumn{{Width: 54, MaxWidth: 54}, {MaxWidth: 100}, {}}
					if allCapped.Get() {
						columns[2].MaxWidth = 70
					}
					return columns
				}, SectionsSource: func() []TableSection {
					wide := TableRow(TableRowProps{Key: "wide"}, TableCell("", TableCellProps{ColSpan: 3,
						Style: layout.track("Wide cell"),
						Content: func() {
							layout.bind("Wide action", ui.Button("Wide action").Style(s.Width(270), s.NoShrink(true)))
						},
					}))
					regular := TableRow(TableRowProps{Key: "regular"}, TableCell("A", TableCellProps{Style: layout.track("A")}), TableCell("B", TableCellProps{
						Style:   layout.track("Middle cell"),
						Content: func() { ui.Box().Style(s.Width(110), s.NoShrink(true)) },
					}), TableCell("Last cell", TableCellProps{Style: layout.track("Last cell")}))
					rows := []TableRowProps{wide, regular}
					if !wideFirst.Get() {
						rows[0], rows[1] = rows[1], rows[0]
					}
					return []TableSection{TableBody(rows...)}
				}}
				TableWith(options)
			}, 214, 200)
			r.SetDirection(direction)
			r.Advance(64 * time.Millisecond)
			assertWidth := func(expected float32) {
				t.Helper()
				wide := layout.bounds("Wide cell")
				if math.Abs(float64(wide.W-expected)) > .5 || math.Abs(float64(scroll.MaxX()-(expected-214))) > .5 {
					t.Fatalf("width=%v scroll reach=%v, want %v and %v", wide.W, scroll.MaxX(), expected, expected-214)
				}
				for label, width := range map[string]float32{"A": 54, "Middle cell": 100, "Last cell": expected - 154} {
					if cell := layout.bounds(label); math.Abs(float64(cell.W-width)) > .5 {
						t.Fatalf("%s width=%v want %v", label, cell.W, width)
					}
				}
			}
			assertWidth(286)
			wideFirst.Set(false)
			r.Advance(48 * time.Millisecond)
			assertWidth(286)
			before := layout.bounds("Wide action")
			scroll.ScrollTo(scroll.MaxX(), scroll.Y())
			r.Frame()
			after := layout.bounds("Wide action")
			if math.Abs(math.Abs(float64(after.X-before.X))-72) > .5 {
				t.Fatalf("horizontal scroll did not expose the other end of the action: before=%v after=%v", before, after)
			}
			allCapped.Set(true)
			r.Advance(48 * time.Millisecond)
			assertWidth(224)
			if math.Abs(float64(scroll.X()-10)) > .5 {
				t.Fatalf("scroll position was not clamped after the columns narrowed: x=%v", scroll.X())
			}
		})
	}
}

func TestTableStaticSpansGrowColumnsInProportionToTheirMeasuredWidths(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var scroll ui.ScrollState = *ui.NewScrollState()
			layout := make(tableTestLayout)
			overlap, reversed, capped := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			cell := func(label string, width float32, span int) TableCellProps {
				return TableCell("", TableCellProps{ColSpan: span,
					Style:   layout.track(label),
					Content: func() { ui.Box().Style(s.Width(width-16), s.Height(12), s.NoShrink(true)) },
				})
			}
			r := ui.NewTester(func() {
				theme.Apply()
				options := TableOptions{Scroll: &scroll, ColumnsSource: func() []TableColumn {
					columns := make([]TableColumn, 3)
					if capped.Get() {
						columns[0].MaxWidth = 48
					}
					return columns
				}, SectionsSource: func() []TableSection {
					regular := TableRow(TableRowProps{Key: "regular"}, cell("First", 40, 1), cell("Middle", 80, 1), cell("Last", 40, 1))
					left := TableRow(TableRowProps{Key: "left"}, cell("First and middle", 160, 2), cell("Last copy", 40, 1))
					right := TableRow(TableRowProps{Key: "right"}, cell("First copy", 40, 1), cell("Middle and last", 160, 2))
					rows := []TableRowProps{regular, left}
					if overlap.Get() {
						rows = append(rows, right)
						if reversed.Get() {
							rows[1], rows[2] = rows[2], rows[1]
						}
					}
					return []TableSection{TableBody(rows...)}
				}}
				TableWith(options)
			}, 178, 200)
			r.SetDirection(direction)
			r.Advance(64 * time.Millisecond)
			check := func(want ...float32) {
				t.Helper()
				var total float32
				for i, label := range []string{"First", "Middle", "Last"} {
					width := layout.bounds(label).W
					if math.Abs(float64(width-want[i])) > .1 {
						t.Errorf("%s width=%v, want %v", label, width, want[i])
					}
					total += want[i]
				}
				if math.Abs(float64(scroll.MaxX()-(total-178))) > .1 {
					t.Errorf("horizontal reach=%v, want %v", scroll.MaxX(), total-178)
				}
			}
			check(160.0/3, 320.0/3, 40)
			overlap.Set(true)
			r.Advance(48 * time.Millisecond)
			check(160.0/3, 1280.0/11, 480.0/11)
			reversed.Set(true)
			r.Advance(48 * time.Millisecond)
			check(160.0/3, 1280.0/11, 480.0/11)
			overlap.Set(false)
			capped.Set(true)
			r.Advance(48 * time.Millisecond)
			check(48, 112, 40)
		})
	}
}

func TestTableStaticTracksMeasureStyledCellPadding(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var scroll ui.ScrollState = *ui.NewScrollState()
			layout := make(tableTestLayout)
			padding := ui.NewSignal([2]float32{44, 28})
			showAction, span := ui.NewSignal(true), ui.NewSignal(1)
			clicks := 0
			r := ui.NewTesterWith(func() {
				theme.Apply()
				TableWith(TableOptions{Label: "Padded table", Scroll: &scroll, SectionsSource: func() []TableSection {
					return []TableSection{TableBody(TableRow(TableRowProps{},
						TableCell("", TableCellProps{
							ColSpan: span.Get(),
							Style: func(cell ui.Element) {
								layout.bind("Action cell", cell.Label("Action cell").Style(s.Padding(func() s.Edges { leftRight := padding.Get(); return s.Pad(8, leftRight[1], 8, leftRight[0]) })))
							},
							Content: func() {
								ui.Show(showAction, func() {
									layout.bind("Open", ui.Button("Open").Style(s.Width(100), s.NoShrink(true)).OnClick(func() { clicks++ }))
								})
							},
						}),
						TableCell("", TableCellProps{
							Style:   layout.track("Adjacent cell"),
							Content: func() { ui.Box().Style(s.Width(36), s.Height(10)) },
						}),
					))}
				}})
			}, 160, 180, ui.TesterOptions{ReduceMotion: true})
			r.SetDirection(direction)
			r.Advance(64 * time.Millisecond)
			check := func(width, reach float32) {
				t.Helper()
				leftRight := padding.Peek()
				left, right := leftRight[0], leftRight[1]
				cell, other, button := layout.bounds("Action cell"), layout.bounds("Adjacent cell"), layout.bounds("Open")
				if cell.W != width || other.W != 52 || scroll.MaxX() != reach ||
					button.X-cell.X != left || cell.X+cell.W-button.X-button.W != right {
					t.Errorf("styled padding did not size the shared track: direction=%v cell=%+v button=%+v other=%+v reach=%v", direction, cell, button, other, scroll.MaxX())
				}
			}
			check(172, 64)
			padding.Set([2]float32{12, 10})
			r.Advance(48 * time.Millisecond)
			check(122, 14)
			if err := r.Click("Open"); err != nil || clicks != 1 {
				t.Fatalf("native action was not usable after changing the padding: clicks=%d error=%v", clicks, err)
			}
			showAction.Set(false)
			span.Set(2)
			padding.Set([2]float32{44, 28})
			r.Resize(80, 180)
			r.Advance(48 * time.Millisecond)
			cell := tableAccess(t, r, ui.RoleCell, "Action cell")
			if cell.ColumnSpan != 2 || layout.bounds("Action cell").W != 72 || scroll.MaxX() != 44 {
				t.Errorf("an empty spanning cell lost its padding width: width=%v span=%d reach=%v", cell.Bounds.W, cell.ColumnSpan, scroll.MaxX())
			}
		})
	}
}

func TestTableStaticSelectedExpandedAndLastBorderPixels(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			tokens := theme.Light()
			if dark {
				tokens = theme.Dark()
			}
			expanded, collapsed := true, false
			r := ui.NewTester(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
					TableWith(TableOptions{Label: "States"}, TableBody(
						TableRow(TableRowProps{Key: "selected", Selected: true}, TableCell("Selected")),
						TableRow(TableRowProps{Key: "expanded", Expanded: &expanded}, TableCell("Expanded")),
						TableRow(TableRowProps{Key: "collapsed", Expanded: &collapsed}, TableCell("Collapsed")),
					))
				})
			}, 400, 260)
			selected := tableAccess(t, r, ui.RoleCell, "Selected")
			expand := tableAccess(t, r, ui.RoleCell, "Expanded")
			collapse := tableAccess(t, r, ui.RoleCell, "Collapsed")
			pixel := func(a ui.AccessInfo) color.RGBA {
				return r.Image().RGBAAt(int(a.Bounds.X+a.Bounds.W-4), int(a.Bounds.Y+a.Bounds.H/2))
			}
			want := color.RGBA{tokens.Muted.R, tokens.Muted.G, tokens.Muted.B, 255}
			if got := pixel(selected); got != want {
				t.Fatalf("selected pixel=%v want=%v", got, want)
			}
			base := color.RGBA{tokens.Background.R, tokens.Background.G, tokens.Background.B, 255}
			if got := pixel(collapse); got != base {
				t.Fatalf("collapsed aria-expanded=false applied source expanded background: %v want=%v", got, base)
			}
			if got := pixel(expand); got == base || got == want {
				t.Fatalf("expanded background did not paint source muted/50: %v", got)
			}
			bottom := r.Image().RGBAAt(int(collapse.Bounds.X+collapse.Bounds.W-4), int(collapse.Bounds.Y+collapse.Bounds.H-1))
			if bottom != base {
				t.Fatalf("last body row still has a bottom border: %v want=%v", bottom, base)
			}
		})
	}
}

func TestTableStaticCustomNativeControlsKeepIdentityAcrossRowInsertion(t *testing.T) {
	rows := []string{"one", "two"}
	values := map[string]*ui.Signal[string]{"one": ui.NewSignal(""), "two": ui.NewSignal(""), "before": ui.NewSignal("")}
	clicked := 0
	r := ui.NewTester(func() {
		theme.Apply()
		body := make([]TableRowProps, 0, len(rows))
		for _, id := range rows {
			body = append(body, TableRow(TableRowProps{Key: id}, TableCell(id), TableCell("", TableCellProps{Key: "editor", Content: func() {
				control.Input(values[id], control.InputProps{Label: "Edit " + id}).Style(s.Width(120))
			}}), TableCell("", TableCellProps{Content: func() {
				control.Button("Save "+id, control.ButtonProps{Size: control.Small}).OnClick(func() {
					clicked++
				})
			}})))
		}
		TableWith(TableOptions{Label: "Editable"}, TableBody(body...))
	}, 600, 320)
	if err := r.Click("Edit two"); err != nil {
		t.Fatal(err)
	}
	r.Type("draft")
	r.Key(ui.Cmd, ui.KeyA)
	rows = append([]string{"before"}, rows...)
	r.Frame()
	if !r.Focused("Edit two") || values["two"].Peek() != "draft" {
		t.Fatal("keyed row insertion replaced the live native editor")
	}
	r.Type("replacement")
	if values["two"].Peek() != "replacement" {
		t.Fatalf("native selection was lost on insertion: %q", values["two"].Peek())
	}
	if err := r.Click("Save two"); err != nil {
		t.Fatal(err)
	}
	if clicked != 1 {
		t.Fatal("native cell action did not execute once")
	}
}

func TestTableStaticEmptyCustomSlotDoesNotMoveSiblingEditor(t *testing.T) {
	show := false
	value := ui.NewSignal("")
	r := ui.NewTester(func() {
		theme.Apply()
		TableWith(TableOptions{}, TableBody(TableRow(TableRowProps{Key: "one"},
			TableCell("", TableCellProps{Key: "optional", Content: func() {
				if show {
					ui.Text("Now visible")
				}
			}}),
			TableCell("", TableCellProps{Key: "editor", Content: func() {
				control.Input(value, control.InputProps{Label: "Stable editor"}).Style(s.Width(140))
			}}),
		)))
	}, 500, 240)
	if err := r.Click("Stable editor"); err != nil {
		t.Fatal(err)
	}
	r.Type("before")
	show = true
	r.Frame()
	r.Type(" after")
	if value.Get() != "before after" || !r.Focused("Stable editor") {
		t.Fatalf("empty custom slot moved native sibling identity: %q", value.Get())
	}
}

func TestTableVirtualPathBuildsOnlyVisibleLazyRows(t *testing.T) {
	var state TableViewState
	state.Key = func(row int) any { return row }
	built := map[int]bool{}
	r := ui.NewTester(func() {
		theme.Apply()
		Table(TableProps{Label: "Large", Columns: []ui.TableColumn{{Title: "Record", ID: "record"}}, State: &state, Height: 200, RowCount: 100000, CellContent: func(row, col int) { built[row] = true; ui.Textf("Row %d", row) }})
	}, 500, 320)
	if len(built) > 40 || !r.HasText("Row 0") || built[99999] {
		t.Fatalf("lazy path eagerly built data: count=%d last=%v", len(built), built[99999])
	}
	state.ScrollToEnd()
	r.Frame()
	r.Advance(time.Second)
	if !r.HasText("Row 99999") || len(built) > 80 {
		t.Fatalf("native virtual scroll did not reach100k end cheaply: count=%d", len(built))
	}
}

func TestTableStaticHeaderSharesBodyHorizontalPadding(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			r := ui.NewTester(func() {
				theme.Apply()
				checkbox := func(label string) TableCellProps {
					return TableCellProps{Checkbox: true, Content: func() {
						control.Checkbox(ui.NewSignal(false), "", control.CheckboxProps{}).Label(label)
					}}
				}
				text := func(label string) TableCellProps {
					return TableCellProps{Content: func() { ui.Text(label) }}
				}
				editAction := TableCellProps{Content: func() {
					control.Button("Edit", control.ButtonProps{Variant: control.Ghost})
				}}
				TableWith(TableOptions{Columns: []TableColumn{{Width: 40, Align: s.Center}, {}, {Align: s.End}}},
					TableHeader(TableRow(TableRowProps{}, TableHead("", checkbox("Select all")),
						TableHead("", text("Name")), TableHead("", text("Actions")))),
					TableBody(TableRow(TableRowProps{}, TableCell("", checkbox("Select row")),
						TableCell("", text("Invoice")), TableCell("", editAction))),
				)
			}, 360, 180)
			r.SetDirection(direction)

			headerCheckbox := tableAccess(t, r, ui.RoleCheckBox, "Select all").Bounds
			rowCheckbox := tableAccess(t, r, ui.RoleCheckBox, "Select row").Bounds
			if math.Abs(float64(headerCheckbox.X-rowCheckbox.X)) > .1 {
				t.Errorf("checkboxes are misaligned: header=%v row=%v", headerCheckbox, rowCheckbox)
			}
			for _, pair := range []struct {
				header, body string
				align        s.Alignment
			}{{"Name", "Invoice", s.Start}, {"Actions", "Edit", s.End}} {
				header, foundHeader := r.Find(pair.header)
				body, foundBody := r.Find(pair.body)
				if !foundHeader || !foundBody {
					t.Fatalf("missing table content: header=%q body=%q", pair.header, pair.body)
				}
				headerEdge, bodyEdge := header.X, body.X
				if (pair.align == s.End) != (direction == ui.RightToLeft) {
					headerEdge += header.W
					bodyEdge += body.W
				}
				if math.Abs(float64(headerEdge-bodyEdge)) > .1 {
					t.Errorf("%q and %q are misaligned: header=%v body=%v", pair.header, pair.body, header, body)
				}
			}
		})
	}
}

func TestTableStaticCheckboxSpacingUsesPhysicalRightInLTRAndRTL(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			checked := ui.NewSignal(false)
			r := ui.NewTester(func() {
				theme.Apply()
				TableWith(TableOptions{Label: "Selection", Columns: []TableColumn{{Width: 24}, {}}},
					TableBody(TableRow(TableRowProps{Key: "item"}, TableCell("", TableCellProps{Checkbox: true, Content: func() {
						control.Checkbox(checked, "", control.CheckboxProps{}).Label("Select item")
					}}), TableCell("Item"))),
				)
			}, 300, 180)
			r.SetDirection(direction)
			check := tableAccess(t, r, ui.RoleCheckBox, "Select item")
			var cell ui.AccessInfo
			for _, a := range r.AccessAll() {
				if a.Role == ui.RoleCell && a.ColumnIndex == 1 {
					cell = a
					break
				}
			}
			if math.Abs(float64(cell.Bounds.X+cell.Bounds.W-check.Bounds.X-check.Bounds.W)) > .1 || cell.Bounds.W != 24 {
				t.Fatalf("checkbox kept physical right padding in direction%d: cell=%v checkbox=%v", direction, cell.Bounds, check.Bounds)
			}
			if err := r.Click("Select item"); err != nil {
				t.Fatal(err)
			}
			if !checked.Get() {
				t.Fatal("custom native checkbox did not update caller state")
			}
		})
	}
}

func TestTableStaticOverflowScrollsWithoutWrappingCells(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var scroll ui.ScrollState = *ui.NewScrollState()
			var start layouttest.BoundsProbe
			r := ui.NewTester(func() {
				theme.Apply()
				TableWith(TableOptions{Label: "Wide", Scroll: &scroll, MinWidth: 640, Columns: []TableColumn{{Width: 320}, {Width: 320}}},
					TableBody(TableRow(TableRowProps{}, TableCell("Start", TableCellProps{Style: func(e ui.Element) { start.Bind(e) }}), TableCell("End"))))
			}, 260, 180)
			r.SetDirection(direction)
			if scroll.MaxX() < 379 || scroll.MaxY() != 0 {
				t.Fatalf("table did not create native horizontal overflow: %+v", scroll)
			}
			before := start.Bounds()
			scroll.ScrollTo(scroll.MaxX(), scroll.Y())
			r.Frame()
			after := start.Bounds()
			if math.Abs(float64(after.X-before.X)) < 379 || after.H != before.H || !tableAccess(t, r, ui.RoleCell, "Start").Offscreen {
				t.Fatalf("native horizontal scrolling did not move nowrap content: beforeX=%g afterX=%g H=%g->%g scrollX=%g maxX=%g", before.X, after.X, before.H, after.H, scroll.X(), scroll.MaxX())
			}
		})
	}
}

func TestTableStaticRendersWholeArabicCell(t *testing.T) {
	const transfer = "تحويل بنكي"
	render := func(reference bool) *ui.Tester {
		r := ui.NewTester(func() {
			theme.Apply()
			cell := TableCell(transfer)
			if reference {
				cell.Content = func() {
					ui.Text(transfer).Style(s.NoWrap(true)).Role(ui.RoleNone)
				}
			}
			TableWith(TableOptions{Columns: []TableColumn{{Width: 140}, {Width: 100}}},
				TableBody(TableRow(TableRowProps{}, cell, TableCell("$350.00"))))
		}, 240, 80)
		r.SetDirection(ui.RightToLeft)
		return r
	}
	actual := render(false)
	bounds := tableAccess(t, actual, ui.RoleCell, transfer).Bounds
	got, want := actual.Image(), render(true).Image()
	for y := int(bounds.Y); y < int(bounds.Y+bounds.H); y++ {
		for x := int(bounds.X); x < int(bounds.X+bounds.W); x++ {
			if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
				t.Fatalf("the RTL cell differed from the full unwrapped Arabic text at (%d, %d)", x, y)
			}
		}
	}
}

func TestTableStaticColumnMaximumSurvivesSurplusSpace(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		TableWith(TableOptions{Columns: []TableColumn{{Width: 60, MaxWidth: 80}, {MaxWidth: 100}}}, TableBody(TableRow(TableRowProps{}, TableCell("First"), TableCell("Second"))))
	}, 480, 200)
	first := tableAccess(t, r, ui.RoleCell, "First")
	second := tableAccess(t, r, ui.RoleCell, "Second")
	if first.Bounds.W > 80 || second.Bounds.W > 100 {
		t.Fatalf("surplus violated column maximums: first=%g second=%g", first.Bounds.W, second.Bounds.W)
	}
}

func TestTableStaticInvalidDimensionsPreserveNativeEditing(t *testing.T) {
	for _, value := range []float32{float32(math.NaN()), float32(math.Inf(1)), -1, math.MaxFloat32} {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			draft := ui.NewSignal("")
			r := ui.NewTester(func() {
				theme.Apply()
				TableWith(TableOptions{Label: "Invalid", MinWidth: value, Columns: []TableColumn{{Width: value, MinWidth: value, MaxWidth: value}}}, TableBody(TableRow(TableRowProps{}, TableCell("", TableCellProps{Content: func() { control.Input(draft, control.InputProps{Label: "Draft"}).Style(s.Width(120)) }}))))
			}, 400, 220)
			table := tableAccess(t, r, ui.RoleTable, "Invalid")
			if !table.Invalid {
				t.Fatal("invalid geometry was not exposed on native table")
			}
			for _, a := range r.AccessAll() {
				for _, v := range []float32{a.Bounds.X, a.Bounds.Y, a.Bounds.W, a.Bounds.H} {
					if !tableFinite(v) {
						t.Fatalf("nonfinite native bounds: %v", a.Bounds)
					}
				}
			}
			if err := r.Click("Draft"); err != nil {
				t.Fatal(err)
			}
			r.Type("safe")
			if draft.Get() != "safe" {
				t.Fatal("invalid dimensions disabled actual editor")
			}
		})
	}
}

func TestTableStaticSelectPopupWorksOutsideItsRowAndKeepsFocus(t *testing.T) {
	assignee := ui.NewSignal("sarah")
	r := ui.NewTesterWith(func() {
		theme.Apply()
		TableWith(TableOptions{Label: "Tasks"}, TableBody(TableRow(TableRowProps{Key: "task"}, TableCell("Design homepage"), TableCell("", TableCellProps{Content: func() {
			control.Select(assignee, control.SelectProps{Label: "Assignee", Size: control.Small, Options: []control.Option{{Value: "sarah", Label: "Sarah Chen"}, {Value: "marcus", Label: "Marcus Rodriguez"}}}).Style(s.Width(160))
		}}))))
	}, 480, 300, ui.TesterOptions{ReduceMotion: true})
	trigger := tableAccess(t, r, ui.RoleComboBox, "Assignee")
	if trigger.HasPopup != ui.PopupListBox || trigger.AutoComplete != ui.AutoCompleteNone {
		t.Fatalf("Select is not a no-editor combobox/listbox trigger: %+v", trigger)
	}
	if trigger.Bounds.W != 160 || trigger.Bounds.H != 32 {
		t.Fatalf("source select dimensions=%v", trigger.Bounds)
	}
	if err := r.Click("Assignee"); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.AccessByRole(ui.RoleList, ""); !ok {
		t.Fatal("missing native listbox")
	}
	for _, item := range r.AccessAll() {
		if item.Role == ui.RoleTextField {
			t.Fatal("no-editor Select introduced an editable field")
		}
	}
	option := tableAccess(t, r, ui.RoleListItem, "Marcus Rodriguez")
	if option.Bounds.Y <= trigger.Bounds.Y+trigger.Bounds.H {
		t.Fatal("native listbox did not escape the table row")
	}
	if err := r.Click("Marcus Rodriguez"); err != nil {
		t.Fatal(err)
	}
	if assignee.Get() != "marcus" || !r.Focused("Assignee") {
		t.Fatal("native select did not update caller state and restore focus")
	}
}

func TestTableStaticFooterAndHoverUseSourceLayeredPixels(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			tokens := theme.Light()
			if dark {
				tokens = theme.Dark()
			}
			tokens.Background = s.RGB(220, 240, 250)
			tokens.Muted = s.RGB(30, 60, 90)
			r := ui.NewTesterWith(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
					TableWith(TableOptions{}, TableBody(TableRow(TableRowProps{}, TableCell("Body"))), TableFooter(TableRow(TableRowProps{}, TableCell("Footer"))))
				})
			}, 400, 220, ui.TesterOptions{ReduceMotion: true})
			footer := tableAccess(t, r, ui.RoleCell, "Footer")
			x, y := int(footer.Bounds.X+footer.Bounds.W-5), int(footer.Bounds.Y+footer.Bounds.H/2)
			colorOf := func(c s.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }
			background := tokens.Muted.Alpha(.5).Over(tokens.Background)
			if got := r.Image().RGBAAt(x, y); got != colorOf(background) {
				t.Fatalf("footer background=%v want=%v", got, colorOf(background))
			}
			r.MoveTo(ui.Point{X: float32(x), Y: float32(y)})
			want := tokens.Muted.Alpha(.5).Over(background)
			if got := r.Image().RGBAAt(x, y); got != colorOf(want) {
				t.Fatalf("footer hover did not layer row over section: got=%v want=%v", got, colorOf(want))
			}
		})
	}
}

func TestTableStaticHoverAnimatesAndReducedMotionSettles(t *testing.T) {
	render := func(reduced bool) *ui.Tester {
		return ui.NewTesterWith(func() {
			tokens := theme.Light()
			tokens.Muted = s.RGB(20, 40, 60)
			theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() { TableWith(TableOptions{}, TableBody(TableRow(TableRowProps{}, TableCell("Hover row")))) })
		}, 400, 220, ui.TesterOptions{ReduceMotion: reduced})
	}
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprint(reduced), func(t *testing.T) {
			r := render(reduced)
			cell := tableAccess(t, r, ui.RoleCell, "Hover row")
			x, y := int(cell.Bounds.X+cell.Bounds.W-5), int(cell.Bounds.Y+cell.Bounds.H/2)
			before := r.Image().RGBAAt(x, y)
			r.MoveTo(ui.Point{X: float32(x), Y: float32(y)})
			r.Advance(75 * time.Millisecond)
			middle := r.Image().RGBAAt(x, y)
			r.Advance(100 * time.Millisecond)
			after := r.Image().RGBAAt(x, y)
			if before == after {
				t.Fatal("hover did not change actual native pixels")
			}
			if reduced {
				if middle != after || r.FrameRequested() {
					t.Fatal("reduced motion kept animating")
				}
			} else if middle == before || middle == after {
				t.Fatal("source color transition did not interpolate")
			}
		})
	}
}

func TestTableVirtualKeyPreservesNativeEditorAcrossRowInsertion(t *testing.T) {
	ids := []string{"one", "two"}
	drafts := map[string]*ui.Signal[string]{"one": ui.NewSignal(""), "two": ui.NewSignal(""), "before": ui.NewSignal("")}
	var state TableViewState
	state.Key = func(row int) any { return ids[row] }
	r := ui.NewTester(func() {
		theme.Apply()
		Table(TableProps{Label: "Virtual editors", State: &state, Columns: []ui.TableColumn{{ID: "draft", Title: "Draft"}}, Count: func() int { return len(ids) }, Height: 220, CellContent: func(row, col int) {
			id := ids[row]
			control.Input(drafts[id], control.InputProps{Label: "Draft " + id}).Style(s.Width(160))
		}})
	}, 440, 280)
	if err := r.Click("Draft two"); err != nil {
		t.Fatal(err)
	}
	r.Type("selected")
	r.Key(ui.Cmd, ui.KeyA)
	ids = append([]string{"before"}, ids...)
	r.Frame()
	r.Type("kept")
	if drafts["two"].Peek() != "kept" || !r.Focused("Draft two") {
		t.Fatal("native virtual row key did not retain editor selection/focus")
	}
}

func TestTableVirtualReorderMovesCallerRows(t *testing.T) {
	items := ui.NewSignalFunc([]string{"Alpha", "Beta", "Gamma", "Delta"}, slices.Equal)
	state := TableViewState{Key: func(row int) any { return items.Peek()[row] }}
	calls := 0
	state.Reorder = func(rows []int, to int) {
		calls++
		if !slices.Equal(rows, []int{0}) || to != 4 {
			t.Fatalf("reorder rows=%v to=%d, want [0] before index 4", rows, to)
		}
		items.Set(ui.MoveItems(items.Peek(), rows, to))
	}
	r := ui.NewTester(func() {
		theme.Apply()
		Table(TableProps{
			State:   &state,
			Columns: []ui.TableColumn{{Title: "Name"}},
			Height:  220,
			Count:   func() int { return len(items.Get()) },
			CellContent: func(row, _ int) {
				ui.Text(items.Peek()[row])
			},
		})
	}, 400, 260)
	first := tableAccess(t, r, ui.RoleRow, "Alpha").Bounds
	last := tableAccess(t, r, ui.RoleRow, "Delta").Bounds
	r.Drag(first.Center(), ui.Point{X: last.Center().X, Y: last.Y + last.H*.75})
	if calls != 1 || !slices.Equal(items.Peek(), []string{"Beta", "Gamma", "Delta", "Alpha"}) {
		t.Fatalf("after drag, reorder calls=%d items=%v", calls, items.Peek())
	}
	if moved := tableAccess(t, r, ui.RoleRow, "Alpha").Bounds; moved.Y != last.Y {
		t.Fatalf("moved row Y=%g, want %g", moved.Y, last.Y)
	}
}

func TestTableVirtualHoverPaintsAcrossColumns(t *testing.T) {
	for _, component := range []string{"Table", "DataTable"} {
		t.Run(component, func(t *testing.T) {
			tokens := theme.Light()
			tokens.Background = s.RGB(220, 240, 250)
			tokens.Muted = s.RGB(30, 60, 90)
			state := TableViewState{Selection: ui.NewSet[any](1)}
			r := ui.NewTesterWith(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
					if component == "Table" {
						Table(TableProps{
							State:   &state,
							Columns: []ui.TableColumn{{Title: "Name", Width: 150}, {Title: "Details"}},
							Rows:    [][]string{{"Alpha", "First"}, {"Beta", "Second"}},
						})
						return
					}
					DataTable(&DataTableState{List: state}, DataTableProps[string]{
						Columns: []DataColumn[string]{
							{Title: "Name", Width: 150, Value: func(value string) string { return value }},
							{Title: "Details", Value: func(string) string { return "First" }},
						},
						Rows: []string{"Alpha", "Beta"},
					})
				})
			}, 400, 180, ui.TesterOptions{ReduceMotion: true})
			alpha, ok := r.Find("Alpha")
			if !ok {
				t.Fatal("missing row content")
			}
			const x = 250 // Blank space in the second column.
			y := int(alpha.Center().Y)
			before := r.Image().RGBAAt(x, y)
			r.MoveTo(alpha.Center())
			hover := tokens.Muted.Alpha(.5).Over(tokens.Background)
			if got, want := r.Image().RGBAAt(x, y), (color.RGBA{hover.R, hover.G, hover.B, 255}); got != want || got == before {
				t.Fatalf("hovered pixel=%v, want %v (before %v)", got, want, before)
			}
			r.MoveTo(ui.Point{X: x, Y: 10})
			if got := r.Image().RGBAAt(x, y); got != before {
				t.Fatalf("pixel after pointer leaves the row=%v, want %v", got, before)
			}
			beta, ok := r.Find("Beta")
			if !ok {
				t.Fatal("missing selected row content")
			}
			y = int(beta.Center().Y)
			selected := r.Image().RGBAAt(x, y)
			r.MoveTo(beta.Center())
			if got := r.Image().RGBAAt(x, y); got != selected || got == before {
				t.Fatalf("hovered selected pixel=%v, want selection %v over background %v", got, selected, before)
			}
		})
	}
}

func TestTableStaticEmptyCellsAndBodyKeepSourceGeometry(t *testing.T) {
	for _, custom := range []bool{false, true} {
		t.Run(fmt.Sprint(custom), func(t *testing.T) {
			cell := TableCell("")
			if custom {
				cell.Content = func() {}
			}
			r := ui.NewTester(func() {
				theme.Apply()
				TableWith(TableOptions{Label: "Empty cell"}, TableBody(TableRow(TableRowProps{}, cell)))
			}, 400, 180)
			empty := tableAccess(t, r, ui.RoleCell, "")
			if empty.Bounds.H != 16 {
				t.Fatalf("empty source td should contain padding only: height=%g", empty.Bounds.H)
			}
		})
	}
	r := ui.NewTester(func() {
		theme.Apply()
		TableWith(TableOptions{Label: "Empty body"}, TableHeader(TableRow(TableRowProps{}, TableHead("Name"))), TableBody(), TableCaption("No records yet"))
	}, 400, 180)
	table := tableAccess(t, r, ui.RoleTable, "Empty body")
	if table.RowCount != 1 || table.Bounds.H != 40 {
		t.Fatalf("empty body injected extra content: rows=%d height=%g", table.RowCount, table.Bounds.H)
	}
}

func TestTableStaticCustomContentRunsOncePerNativeBuild(t *testing.T) {
	builds, callbacks := 0, 0
	r := ui.NewTester(func() {
		builds++
		theme.Apply()
		TableWith(TableOptions{}, TableBody(TableRow(TableRowProps{}, TableCell("", TableCellProps{Content: func() { callbacks++; control.Button("Only once", control.ButtonProps{}) }}))))
	}, 400, 180)
	r.Frame()
	if builds != callbacks {
		t.Fatalf("custom native content was invoked for measurement: builds=%d callbacks=%d", builds, callbacks)
	}
}

func TestTableStaticRemovedContentReleasesIntrinsicColumnWidth(t *testing.T) {
	wide := ui.NewSignal(true)
	var scroll ui.ScrollState = *ui.NewScrollState()
	r := ui.NewTester(func() {
		theme.Apply()
		TableWith(TableOptions{Scroll: &scroll, SectionsSource: func() []TableSection {
			rows := []TableRowProps{TableRow(TableRowProps{Key: "short"}, TableCell("Short"))}
			if wide.Get() {
				rows = append(rows, TableRow(TableRowProps{Key: "wide"}, TableCell("A very long unbroken native table label that must overflow the window")))
			}
			return []TableSection{TableBody(rows...)}
		}})
	}, 200, 180)
	r.Advance(48 * time.Millisecond)
	if scroll.MaxX() <= 100 {
		t.Fatal("unbroken source content was wrapped or squeezed")
	}
	wide.Set(false)
	r.Advance(48 * time.Millisecond)
	if scroll.MaxX() != 0 {
		t.Fatalf("unmounted content retained a stale intrinsic width: %g", scroll.MaxX())
	}
}

func TestTableStaticOversizedCallerScrollKeepsBoundsAndEditorFinite(t *testing.T) {
	scroll := *ui.NewScrollState()
	scroll.ScrollTo(math.MaxFloat32, math.MaxFloat32)
	draft := ui.NewSignal("")
	r := ui.NewTester(func() {
		theme.Apply()
		TableWith(TableOptions{Label: "Invalid scroll", Scroll: &scroll}, TableBody(TableRow(TableRowProps{}, TableCell("", TableCellProps{Content: func() {
			control.Input(draft, control.InputProps{Label: "Scroll draft"}).Style(s.Width(120))
		}}))))
	}, 400, 180)
	if !tableFinite(scroll.X()) || !tableFinite(scroll.Y()) {
		t.Fatal("caller scroll poisoned native offsets")
	}
	for _, a := range r.AccessAll() {
		if !tableFinite(a.Bounds.X) || !tableFinite(a.Bounds.Y) || !tableFinite(a.Bounds.W) || !tableFinite(a.Bounds.H) {
			t.Fatal("invalid scroll poisoned native bounds")
		}
	}
	if err := r.Click("Scroll draft"); err != nil {
		t.Fatal(err)
	}
	r.Type("kept")
	if draft.Get() != "kept" {
		t.Fatal("invalid scroll disabled native editing")
	}
}

func TestTableStaticFooterTopBorderRemainsAboveSelectedRow(t *testing.T) {
	tokens := theme.Light()
	tokens.Border = s.RGB(210, 30, 90)
	tokens.Muted = s.RGB(30, 60, 90)
	r := ui.NewTester(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
			TableWith(TableOptions{}, TableFooter(TableRow(TableRowProps{Selected: true}, TableCell("Selected footer"))))
		})
	}, 400, 180)
	cell := tableAccess(t, r, ui.RoleCell, "Selected footer")
	got := r.Image().RGBAAt(int(cell.Bounds.X+cell.Bounds.W-4), int(cell.Bounds.Y))
	want := color.RGBA{tokens.Border.R, tokens.Border.G, tokens.Border.B, 255}
	if got != want {
		t.Fatalf("selected footer covered source top border: got=%v want=%v", got, want)
	}
}

func TestTableStaticOffscreenCustomContentContributesToSharedWidth(t *testing.T) {
	columns := make([]TableColumn, 10)
	cells := make([]TableCellProps, 10)
	for i := range columns {
		columns[i].Width = 100
		cells[i] = TableCell("short")
	}
	value := ui.NewSignal("wide")
	cells[9] = TableCell("", TableCellProps{Key: "offscreen", Content: func() {
		ui.TextInput(value).Style(s.Width(300)).Label("Offscreen editor")
	}})
	var scroll ui.ScrollState = *ui.NewScrollState()
	r := ui.NewTesterWith(func() {
		theme.Apply()
		TableWith(TableOptions{Columns: columns, Scroll: &scroll}, TableBody(TableRow(TableRowProps{}, cells...)))
	}, 400, 180, ui.TesterOptions{ReduceMotion: true})
	var last ui.AccessInfo
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleCell && node.ColumnIndex == 10 {
			last = node
		}
	}
	if !last.Offscreen || scroll.MaxX() < 815 {
		t.Fatalf("offscreen native width was ignored: lastCell=%v scrollMax=%v", last.Bounds, scroll.MaxX())
	}
	scroll.ScrollTo(scroll.MaxX(), scroll.Y())
	r.Frame()
	if editor := tableAccess(t, r, ui.RoleTextField, "Offscreen editor"); editor.Bounds.W < 300 {
		t.Fatalf("scrolling did not reveal the full editor: %v", editor.Bounds)
	}
}

func TestTableStaticOffscreenSameKeyCustomWidthChangeReconciles(t *testing.T) {
	columns := make([]TableColumn, 10)
	for i := range columns {
		columns[i].Width = 100
	}
	width := ui.NewSignal(float32(300))
	value := ui.NewSignal("wide")
	var last layouttest.BoundsProbe
	r := ui.NewTesterWith(func() {
		theme.Apply()
		cells := make([]TableCellProps, 10)
		for i := range cells {
			cells[i] = TableCell("short")
		}
		cells[9] = TableCell("", TableCellProps{Key: "offscreen", Style: func(e ui.Element) { last.Bind(e) },
			Content: func() {
				ui.TextInput(value).Style(s.Width(width)).Label("Resizable offscreen editor")
			}})
		TableWith(TableOptions{Columns: columns}, TableBody(TableRow(TableRowProps{Key: "stable row"}, cells...)))
	}, 400, 180, ui.TesterOptions{ReduceMotion: true})
	width.Set(500)
	r.Advance(48 * time.Millisecond)
	if last.Bounds().W < 516 {
		t.Fatalf("offscreen same-key native width change stayed stale: cell=%v", last.Bounds())
	}
}
