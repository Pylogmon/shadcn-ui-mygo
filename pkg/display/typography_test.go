package display

import (
	"image/color"
	"slices"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTypographyUsesPinnedNativeLineMetricsAndH2Divider(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(400), s.Padding(20), s.Gap(8)).Children(func() {
			Typography("Heading", H2).Label("Heading two")
			Typography("A paragraph", Paragraph).Label("Paragraph")
			Typography("Small", Small).Label("Small text")
		})
	}, 500, 300)
	for _, sample := range []struct {
		name   string
		height float32
	}{{"Heading two", 45}, {"Paragraph", 28}} {
		bounds, ok := r.Find(sample.name)
		if !ok || bounds.H != sample.height {
			t.Fatalf("pinned line metrics for %q: %+v want height=%g", sample.name, bounds, sample.height)
		}
	}
}

func typographyTester(view func(), width, height int) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() { view() })
	}, float32(width), float32(height))
}

func TestTypographyProseSourceSpacingHeadingLevelsAndNoScopeLeak(t *testing.T) {
	r := typographyTester(func() {
		TypographyProse(func() {
			Typography("First", H1)
			Typography("Opening paragraph", Paragraph)
			Typography("Second", H2)
			Typography("Another paragraph", Paragraph)
			Typography("Third", H3)
			Typography("Fourth", H4)
		}).Label("Prose")
		Typography("Outside prose", Paragraph)
	}, 600, 650)
	for i, name := range []string{"First", "Second", "Third", "Fourth"} {
		h, ok := r.AccessByRole(ui.RoleHeading, name)
		if !ok || h.Level != i+1 {
			t.Fatalf("native heading %q=%+v", name, h)
		}
	}
	for _, gap := range []struct {
		before, after string
		value         float32
	}{{"First", "Opening paragraph", 24}, {"Opening paragraph", "Second", 40}, {"Second", "Another paragraph", 24}, {"Another paragraph", "Third", 32}, {"Third", "Fourth", 32}} {
		a, _ := r.Find(gap.before)
		b, _ := r.Find(gap.after)
		if b.Y-a.Y-a.H != gap.value {
			t.Fatalf("source flow %s→%s=%g want%g", gap.before, gap.after, b.Y-a.Y-a.H, gap.value)
		}
	}
	prose, _ := r.Find("Prose")
	outside, _ := r.Find("Outside prose")
	if outside.Y != prose.Y+prose.H {
		t.Fatal("prose spacing leaked to sibling typography")
	}
}

func TestTypographyH2DividerAndQuoteUseSemanticPixelsInBothDirections(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			var tokens *theme.Tokens
			r := ui.NewTester(func() {
				controller := theme.Controller{Mode: theme.LightMode}
				if dark {
					controller.Mode = theme.DarkMode
				}
				controller.Apply()
				tokens = theme.TokensOf()
				root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12), s.Background(tokens.Background))
				if rtl {
					root.Direction(ui.RightToLeft)
				}
				root.Children(func() {
					Typography("Section", H2).Label("Section frame")
					TypographyRich(Blockquote, func() { ui.Text("Quoted words") }).Label("Quote frame")
				})
			}, 500, 250)
			h, _ := r.Find("Section frame")
			q, _ := r.Find("Quote frame")
			im := r.Image()
			want := typographyComposite(tokens.Background, tokens.Border)
			if got := im.RGBAAt(int(h.X+8), int(h.Y+h.H-1)); got != want {
				t.Fatalf("H2 actual divider=%v want=%v", got, want)
			}
			x := q.X
			if rtl {
				x = q.X + q.W - 1
			}
			if got := im.RGBAAt(int(x), int(q.Y+q.H/2)); got != want {
				t.Fatalf("quote logical border=%v want=%v", got, want)
			}
			left, right := q.X+q.W, q.X
			for py := int(q.Y); py < int(q.Y+q.H); py++ {
				for px := int(q.X + 2); px < int(q.X+q.W-2); px++ {
					p := im.RGBAAt(px, py)
					if typographyInk(p, tokens.Background, tokens.Foreground) {
						left = min(left, float32(px))
						right = max(right, float32(px+1))
					}
				}
			}
			inset := left - q.X
			if rtl {
				inset = q.X + q.W - right
			}
			if inset < 24 || inset > 32 {
				t.Fatalf("actual quote ink ignored 24+2 logical inset: rtl=%v inset=%g", rtl, inset)
			}
		}
	}
}

// typographyInk reports whether p is at least half way from bg to fg, so
// antialiased glyph edges count as ink. Thin italic strokes may never reach
// the exact foreground color with some fonts, such as on Linux.
func typographyInk(p color.RGBA, bg, fg s.Color) bool {
	d := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	full := max(d(fg.R, bg.R), d(fg.G, bg.G), d(fg.B, bg.B))
	return max(d(p.R, bg.R), d(p.G, bg.G), d(p.B, bg.B))*2 >= full
}

func typographyComposite(bg, fg s.Color) color.RGBA {
	blend := func(b, f uint8) uint8 { return uint8((int(f)*int(fg.A) + int(b)*(255-int(fg.A)) + 127) / 255) }
	return color.RGBA{R: blend(bg.R, fg.R), G: blend(bg.G, fg.G), B: blend(bg.B, fg.B), A: 255}
}

func TestTypographyRichNativeLinksWrapRouteAndUseEnterOnly(t *testing.T) {
	router := ui.NewRouter("/docs/current")
	r := typographyTester(func() {
		router.View(func(_ *ui.Route) {
			TypographyRich(Paragraph, func() {
				ui.Text("Read ")
				TypographyLink("the native typography documentation", "../guide")
				ui.Text(" and install ")
				TypographyCode("native/ui")
				ui.Text(" today.")
			})
		})
	}, 260, 240)
	if !r.HasText("Read the native typography documentation and install native/ui today.") {
		t.Fatalf("inline children did not join one paragraph: %v", r.Texts())
	}
	link, ok := r.AccessByRole(ui.RoleLink, "the native typography documentation")
	if !ok || link.Bounds.H < 28 {
		t.Fatal("native link did not wrap with the paragraph")
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused(link.Name) {
		t.Fatal("native inline link missing from Tab order")
	}
	current := router.Location()
	r.Key(0, ui.KeySpace)
	if router.Location() != current || len(r.OpenedURLs()) != 0 {
		t.Fatalf("Space activated a native Link: location=%q initial=%q urls=%v", router.Location(), current, r.OpenedURLs())
	}
	r.Key(0, ui.KeyEnter)
	if router.Path() != "/guide" || len(r.OpenedURLs()) != 0 {
		t.Fatalf("native inline Router action=%s urls=%v", router.Location(), r.OpenedURLs())
	}
}

func TestTypographyInlineLinkPaintsReadableColorOnTheActualSurface(t *testing.T) {
	palette := theme.Preset("blue", true)
	palette.Primary = s.RGB(34, 48, 205)
	surface := s.RGB(25, 25, 28)
	var readable s.Color
	r := ui.NewTesterWith(func() {
		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Background(surface)).Children(func() {
			theme.WithSurface(surface, func() {
				readable = theme.ReadableForeground(palette.Primary)
				TypographyRich(Paragraph, func() {
					ui.Text("Read ")
					TypographyLink("the guide", "https://example.com/guide")
				})
			})
		})
	}, 360, 140, ui.TesterOptions{Dark: true})
	if theme.Contrast(palette.Primary, surface) >= 4.5 || theme.Contrast(readable, surface) < 4.5 {
		t.Fatalf("test needs corrected 4.5:1 contrast on the carrying surface: raw=%v resolved=%v", palette.Primary, readable)
	}
	link, ok := r.AccessByRole(ui.RoleLink, "the guide")
	if !ok {
		t.Fatal("missing native inline link")
	}
	want := color.RGBA{R: readable.R, G: readable.G, B: readable.B, A: 255}
	image := r.Image()
	for y := int(link.Bounds.Y); y < int(link.Bounds.Y+link.Bounds.H); y++ {
		for x := int(link.Bounds.X); x < int(link.Bounds.X+link.Bounds.W); x++ {
			if image.RGBAAt(x, y) == want {
				return
			}
		}
	}
	t.Fatalf("link did not paint the corrected color %v in %v", want, link.Bounds)
}

func TestTypographyInlineCodeKeepsNativePaddedBackgroundAndSelection(t *testing.T) {
	var tokens *theme.Tokens
	r := typographyTester(func() {
		tokens = theme.TokensOf()
		TypographyRich(Paragraph, func() {
			ui.Text("Before ")
			TypographyCode("sample").Label("Inline code")
			ui.Text(" after")
		}).Selectable().Label("Selectable paragraph")
	}, 600, 180)
	code, _ := r.Find("Inline code")
	before, _ := r.Find("Before ")
	if code.X <= before.X+before.W || code.W <= 40 {
		t.Fatalf("inline code had no actual layout padding: before=%+v code=%+v", before, code)
	}
	muted := 0
	im := r.Image()
	for y := int(code.Y); y < int(code.Y+code.H); y++ {
		for x := int(code.X); x < int(code.X+code.W); x++ {
			p := im.RGBAAt(x, y)
			if p.R == tokens.Muted.R && p.G == tokens.Muted.G && p.B == tokens.Muted.B {
				muted++
			}
		}
	}
	if muted < 100 {
		t.Fatal("native inline code background was lost by text merging")
	}
	if err := r.Click("Selectable paragraph"); err != nil {
		t.Fatal(err)
	}
	r.Key(ui.Cmd, ui.KeyA)
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != "Before sample after" {
		t.Fatalf("native rich selection/copy=%q", r.Clipboard())
	}
}

func TestTypographyListNativeSemanticsLogicalMarkersAndCollapsedSpacing(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		r := typographyTester(func() {
			root := ui.Column().Style(s.Width(s.Fill))
			if rtl {
				root.Direction(ui.RightToLeft)
			}
			root.Children(func() {
				TypographyProse(func() {
					Typography("Introduction", Paragraph)
					TypographyList([]TypographyListItem{{Key: "a", Text: "First item"}, {Key: "b", Text: "Second item"}}, TypographyListProps{Label: "Instructions"})
					Typography("Following paragraph", Paragraph)
				})
			})
		}, 500, 300)
		list, ok := r.AccessByRole(ui.RoleList, "Instructions")
		if !ok {
			t.Fatal("list has no native semantics")
		}
		intro, _ := r.Find("Introduction")
		first, _ := r.Find("First item")
		second, _ := r.Find("Second item")
		after, _ := r.Find("Following paragraph")
		if first.Y-intro.Y-intro.H != 32 || second.Y-first.Y-first.H != 8 || after.Y-second.Y-second.H != 24 {
			t.Fatalf("list spacing intro=%+v first=%+v second=%+v after=%+v", intro, first, second, after)
		}
		inset := first.X - list.Bounds.X
		if rtl {
			inset = list.Bounds.X + list.Bounds.W - first.X - first.W
		}
		if inset != 24 {
			t.Fatalf("list logical inset=%g", inset)
		}
		items := 0
		for _, node := range r.AccessAll() {
			if node.Role == ui.RoleListItem {
				items++
			}
			if node.Name == "•" {
				t.Fatal("decorative bullet duplicated AX")
			}
		}
		if items != 2 {
			t.Fatalf("native list item count=%d", items)
		}
	}
}

func TestTypographyKeyedListRetainsRealInteractiveChildren(t *testing.T) {
	items := []string{"a", "b"}
	draft := ui.NewSignal("draft")
	created := 0
	r := typographyTester(func() {
		var entries []TypographyListItem
		for _, key := range items {
			entries = append(entries, TypographyListItem{Key: key, Content: func() {
				if key == "a" {
					ui.TextInput(draft).Label("List editor")
					func() bool { created++; return true }()
				} else {
					TypographyLink("Guide", "https://example.com/guide")
				}
			}})
		}
		TypographyList(entries)
	}, 500, 240)
	if err := r.Click("List editor"); err != nil {
		t.Fatal(err)
	}
	r.Type("!")
	items = slices.Clone(items)
	slices.Reverse(items)
	r.Frame()
	if created != 1 || !r.Focused("List editor") || draft.Get() != "draft!" {
		t.Fatal("list reordering replaced the editor or moved focus")
	}
}

func TestTypographyTableNativeHeadersRowsZebraAndConstrainedScroll(t *testing.T) {
	var tokens *theme.Tokens
	var scroll ui.ScrollState = *ui.NewScrollState()
	r := typographyTester(func() {
		tokens = theme.TokensOf()
		TypographyTable(TypographyTableProps{Label: "Treasury", MinWidth: 560,
			Columns: []TypographyTableColumn{{Key: "treasury", Title: "Treasury"}, {Key: "people", Title: "People", Align: s.End}},
			Rows:    []TypographyTableRow{{Key: "one", Cells: []string{"Empty", "Overflowing"}}, {Key: "two", Cells: []string{"Modest", "Satisfied"}}, {Key: "three", Cells: []string{"Full", "Ecstatic"}}}}).TrackScroll(&scroll)
	}, 400, 320)
	table, ok := r.AccessByRole(ui.RoleTable, "Treasury")
	if !ok || table.RowCount != 4 || table.ColumnCount != 2 {
		t.Fatalf("table native model=%+v", table)
	}
	head, ok := r.AccessByRole(ui.RoleColumnHeader, "Treasury")
	if !ok {
		t.Fatal("native column header missing")
	}
	if head.Bounds.W != 279 {
		t.Fatalf("column collapsed in a narrow native viewport: %+v", head.Bounds)
	}
	modest, found := r.AccessByRole(ui.RoleCell, "Modest")
	if !found {
		t.Fatalf("cell not named Modest: %v", r.AccessAll())
	}
	pixel := r.Image().RGBAAt(int(modest.Bounds.X+4), int(modest.Bounds.Y+4))
	if pixel.R != tokens.Muted.R || pixel.G != tokens.Muted.G || pixel.B != tokens.Muted.B {
		t.Fatalf("even source row has no themed zebra: %v", pixel)
	}
	viewport := ui.Rect{}
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleScroll {
			viewport = node.Bounds
			break
		}
	}
	if viewport.W != 360 || table.Bounds.W != viewport.W || scroll.MaxX() < 200 {
		t.Fatalf("table did not remain in a bounded scroll viewport: viewport=%+v table=%+v horizontal reach=%v", viewport, table.Bounds, scroll.MaxX())
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("static native table scheduled idle frames")
	}
}

func TestTypographyTableTextWidthsAreSharedAndKeepWordsReadable(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		var scroll ui.ScrollState = *ui.NewScrollState()
		r := typographyTester(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Direction(direction).Children(func() {
				TypographyTable(TypographyTableProps{Label: "Text columns", SizeColumnsToText: true,
					Columns: []TypographyTableColumn{{Title: "ID"}, {Title: "Main topic"}},
					Rows:    []TypographyTableRow{{Cells: []string{"One", "Internationalization supports text in many languages"}}},
				}).TrackScroll(&scroll)
			})
		}, 580, 310)
		info := func(role ui.AccessRole, label string) ui.AccessInfo {
			t.Helper()
			value, ok := r.AccessByRole(role, label)
			if !ok {
				t.Fatalf("missing role %v, text %q", role, label)
			}
			return value
		}
		head, topic := info(ui.RoleColumnHeader, "ID"), info(ui.RoleColumnHeader, "Main topic")
		cell := info(ui.RoleCell, "Internationalization supports text in many languages")
		if topic.Bounds.W <= head.Bounds.W || cell.Bounds.W != topic.Bounds.W || (topic.Bounds.X < head.Bounds.X) != (direction == ui.RightToLeft) {
			t.Fatalf("measured widths must agree in both rows and mirror in RTL: %+v, %+v, %+v", head.Bounds, topic.Bounds, cell.Bounds)
		}
		r.Resize(170, 310)
		scroll.ScrollTo(0, scroll.Y())
		r.Frame()
		head, topic = info(ui.RoleColumnHeader, "ID"), info(ui.RoleColumnHeader, "Main topic")
		cell = info(ui.RoleCell, "Internationalization supports text in many languages")
		viewport := info(ui.RoleScroll, "")
		topicWidth := viewport.Bounds.W + scroll.MaxX() - head.Bounds.W - 2 // The table has a one-DIP border on each side.
		if topicWidth < 160 || cell.Bounds.W != topic.Bounds.W || viewport.Bounds.W != 130 || scroll.MaxX() <= 0 {
			t.Fatalf("narrow table clipped its longest word or grew the viewport: head=%v topic=%v cell=%v viewport=%v", head.Bounds, topic.Bounds, cell.Bounds, viewport.Bounds)
		}
		delta := float32(65)
		if direction == ui.RightToLeft {
			delta = -delta
		}
		r.Scroll(ui.Point{X: viewport.Bounds.X + viewport.Bounds.W/2, Y: viewport.Bounds.Y + 16}, delta, 0)
		if moved := info(ui.RoleColumnHeader, "Main topic"); moved.Bounds == topic.Bounds || scroll.X() == 0 {
			t.Fatalf("narrow table did not move with native horizontal scrolling in direction %v: before=%v after=%v scroll=%g of %g", direction, topic.Bounds, moved.Bounds, scroll.X(), scroll.MaxX())
		}
	}
}

func TestTypographyTableStableRowAndColumnKeysAndEmptyCallbacks(t *testing.T) {
	rows := testSignalValue([]TypographyTableRow{{Key: "alpha"}, {Key: "beta"}})
	columns := testSignalValue([]TypographyTableColumn{{Key: "one", Title: "One"}, {Key: "two", Title: "Two"}})
	draft := ui.NewSignal("saved")
	created := 0
	show := ui.NewSignal(false)
	r := typographyTester(func() {
		TypographyRich(Paragraph, func() {
			ui.Show(show, func() { ui.Text("Now present") })
		})
		TypographyTable(TypographyTableProps{ColumnsSource: columns.Get, RowsSource: rows.Get, CellContent: func(row, col int) {
			if rows.Peek()[row].Key == "alpha" && columns.Peek()[col].Key == "one" {
				ui.TextInput(draft).Label("Table editor")
				created++
			}
		}})
	}, 600, 400)
	if err := r.Click("Table editor"); err != nil {
		t.Fatal(err)
	}
	r.Key(ui.Cmd, ui.KeyRight)
	r.Type("!")
	before, _ := r.Find("Table editor")
	rows.Set([]TypographyTableRow{{Key: "beta"}, {Key: "alpha"}})
	columns.Set([]TypographyTableColumn{{Key: "two", Title: "Two"}, {Key: "one", Title: "One"}})
	show.Set(true)
	r.Frame()
	after, _ := r.Find("Table editor")
	if !r.HasText("Now present") || after.X <= before.X || after.Y <= before.Y || created != 1 || !r.Focused("Table editor") || draft.Get() != "saved!" {
		t.Fatal("empty callbacks or table reordering lost native editor identity")
	}
}

func TestTypographyOrderedListLargeStartStaysFinite(t *testing.T) {
	r := typographyTester(func() {
		TypographyList([]TypographyListItem{{Text: "One"}, {Text: "Two"}}, TypographyListProps{Ordered: true, Start: int(^uint(0)>>1) - 1})
	}, 500, 200)
	if !r.HasText(strconv.Itoa(int(^uint(0)>>1)) + ".") {
		t.Fatal("ordered marker overflowed")
	}
	marker, _ := r.Find(strconv.Itoa(int(^uint(0)>>1)) + ".")
	text, _ := r.Find("Two")
	if marker.W < 100 || marker.X+marker.W > text.X-7 {
		t.Fatal("long ordered marker was truncated or overlapped list text")
	}
	r = typographyTester(func() {
		TypographyList([]TypographyListItem{{Text: "One"}, {Text: "Two"}}, TypographyListProps{Label: "Invalid range", Ordered: true, Start: int(^uint(0) >> 1)})
	}, 500, 200)
	list, _ := r.AccessByRole(ui.RoleList, "Invalid range")
	if !list.Invalid || !r.HasText("1.") || !r.HasText("2.") {
		t.Fatal("overflowed numbering range did not use an explicit invalid finite fallback")
	}
}
