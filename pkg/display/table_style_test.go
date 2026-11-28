package display

import (
	"encoding/json"
	"image/color"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTableStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                 string
		BodyType, HeadType, CaptionType              [2]float32
		HeadHeight, HeadInset, CellInset, CaptionGap float32
		HeadUppercase                                bool
	}
	data, err := os.ReadFile("testdata/shadcn-table/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("table style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want := fixture[preset]
			if len(want.SourceSHA256) != 64 {
				t.Fatal("missing fixed CSS checksum")
			}
			tokens := theme.Light()
			tokens.Style = preset
			selected := 0
			state := ui.ListState{Selected: &selected, RowHeight: 34}
			state.Label = func(row int) string {
				if row == 0 {
					return "Selected record"
				}
				return "Other record"
			}
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Gap(12).Children(func() {
					TableWith(c, TableOptions{Label: "Static"},
						TableHeader(TableRow(TableRowProps{}, TableHead("Invoice"), TableHead("Custom header", TableCellProps{
							Style:   func(cell ui.Element) { cell.Label("Custom header") },
							Content: func(c *ui.Context) { ui.Text(c, "Header").Label("Header sample") },
						}))),
						TableBody(TableRow(TableRowProps{}, TableCell("", TableCellProps{
							Style:   func(cell ui.Element) { cell.Label("Body cell") },
							Content: func(c *ui.Context) { ui.Text(c, "Sample").Label("Static sample") },
						}))), TableCaption("Static caption"))
					Table(c, TableProps{
						Label: "Virtual", Columns: []ui.TableColumn{{ID: "virtual", Title: "Virtual invoice"}},
						State: &state, RowCount: 2, Caption: "Virtual caption",
						CellContent: func(c *ui.Context, row, _ int) {
							if row == 0 {
								ui.Text(c, "Sample").Label("Virtual sample")
								ui.Text(c, "Extra").Label("Virtual sibling")
							}
						},
					})
					ui.Text(c, "Sample").Label("Reference glyphs").AlignSelf(ui.Start).
						FontSize(want.BodyType[0]).LineHeight(want.BodyType[1] / want.BodyType[0])
				})
			}, 400, 350, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			bounds := func(label string) ui.Rect {
				t.Helper()
				b, ok := r.Find(label)
				if !ok {
					t.Fatalf("missing %q", label)
				}
				return b
			}
			static := tableAccess(t, r, ui.RoleTable, "Static").Bounds
			tableAccess(t, r, ui.RoleColumnHeader, "Invoice")
			header := tableAccess(t, r, ui.RoleColumnHeader, "Custom header").Bounds
			cell := tableAccess(t, r, ui.RoleCell, "Body cell").Bounds
			text, reference, caption := bounds("Static sample"), bounds("Reference glyphs"), bounds("Static caption")
			if r.HasText(strings.ToUpper("Invoice")) != want.HeadUppercase {
				t.Fatalf("static built-in title casing differs from source uppercase=%t", want.HeadUppercase)
			}
			if head := bounds("Header sample"); head.X-header.X != want.HeadInset || header.H != want.HeadHeight || head.H != want.HeadType[1] {
				t.Fatalf("static header or title differs from source: header=%+v title=%+v metrics=%+v", header, head, want)
			}
			if text.X-cell.X != want.CellInset || text.Y-cell.Y != want.CellInset || text.W != reference.W || text.H != reference.H {
				t.Fatalf("static body cell differs from source: cell=%+v text=%+v reference=%+v metrics=%+v", cell, text, reference, want)
			}
			if caption.Y-static.Y-static.H != want.CaptionGap || caption.H != want.CaptionType[1] {
				t.Fatalf("static caption differs from source: table=%+v caption=%+v metrics=%+v", static, caption, want)
			}
			virtual := tableAccess(t, r, ui.RoleTable, "Virtual").Bounds
			virtualHeader := tableAccess(t, r, ui.RoleColumnHeader, "Virtual invoice").Bounds
			row := tableAccess(t, r, ui.RoleRow, "Selected record").Bounds
			text, caption = bounds("Virtual sample"), bounds("Virtual caption")
			if sibling := bounds("Virtual sibling"); sibling.X != text.X+text.W || sibling.Y != text.Y {
				t.Fatalf("virtual cell contents are no longer in one row: text=%+v sibling=%+v", text, sibling)
			}
			if virtualHeader.H != want.HeadHeight || row.H != state.RowHeight || text.X-row.X != want.CellInset ||
				text.W != reference.W || text.H != reference.H || caption.Y-virtual.Y-virtual.H != want.CaptionGap || caption.H != want.CaptionType[1] {
				t.Fatalf("virtual styles or fixed row height differ: header=%+v row=%+v text=%+v reference=%+v caption=%+v metrics=%+v", virtualHeader, row, text, reference, caption, want)
			}
			wantPixel := color.RGBA{R: tokens.Muted.R, G: tokens.Muted.G, B: tokens.Muted.B, A: 255}
			if pixel := r.Image().RGBAAt(int(row.X+row.W-20), int(row.Y+row.H/2)); pixel != wantPixel {
				t.Fatalf("selected native row paint = %v, want %v", pixel, wantPixel)
			}
		})
	}
}
