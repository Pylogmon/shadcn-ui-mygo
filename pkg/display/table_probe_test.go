package display

import (
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"math"
	"testing"
	"time"
)

func TestTableStaticRTLSpansShareActualWidthsAndNativeIndices(t *testing.T) {
	r := ui.NewTesterWith(func() {
		theme.Apply()
		TableWith(TableOptions{Label: "Spans", Columns: []TableColumn{{Width: 100}, {Width: 110}, {Width: 120}}},
			TableHeader(TableRow(TableRowProps{Key: "h"}, TableHead("First"), TableHead("Second"), TableHead("Third"))),
			TableBody(TableRow(TableRowProps{Key: "r"}, TableCell("Wide", TableCellProps{ColSpan: 2}), TableCell("Last"))),
		)
	}, 400, 180, ui.TesterOptions{ReduceMotion: true})
	r.SetDirection(ui.RightToLeft)
	first, _ := r.AccessByRole(ui.RoleColumnHeader, "First")
	second, _ := r.AccessByRole(ui.RoleColumnHeader, "Second")
	wide, _ := r.AccessByRole(ui.RoleCell, "Wide")
	if math.Abs(float64(wide.Bounds.W-first.Bounds.W-second.Bounds.W)) > .1 || wide.ColumnSpan != 2 || wide.ColumnIndex != 1 || wide.RowIndex != 2 || math.Abs(float64(wide.Bounds.X-second.Bounds.X)) > .1 {
		t.Fatalf("RTL span/index mismatch: first=%v second=%v wide=%+v", first.Bounds, second.Bounds, wide)
	}
}

func TestTableStaticContentShrinkAndIMEKeepRealIdentity(t *testing.T) {
	value, wide := ui.NewSignal(""), ui.NewSignal(true)
	var scroll ui.ScrollState = *ui.NewScrollState()
	r := ui.NewTesterWith(func() {
		theme.Apply()
		opts := TableOptions{Scroll: &scroll, SectionsSource: func() []TableSection {
			text := "short"
			if wide.Get() {
				text = "A long unbroken table column that creates horizontal overflow"
			}
			return []TableSection{TableBody(TableRow(TableRowProps{Key: "r"}, TableCell(text, TableCellProps{Key: "text"}), TableCell("", TableCellProps{Key: "editor", Content: func() {
				ui.TextInput(value).Label("IME editor").Style(s.Width(120))
			}})))}
		}}
		TableWith(opts)
	}, 400, 180, ui.TesterOptions{ReduceMotion: true})
	scroll.ScrollTo(scroll.MaxX(), scroll.Y())
	r.Frame()
	if err := r.Click("IME editor"); err != nil {
		t.Fatal(err)
	}
	r.Compose("文", 1)
	wide.Set(false)
	r.Advance(48 * time.Millisecond)
	r.Compose("文档", 2)
	r.Type("文档")
	if value.Get() != "文档" || !r.Focused("IME editor") || scroll.MaxX() != 0 {
		t.Fatalf("width shrink lost actual editor/IME: value=%q focus=%v max=%v", value.Get(), r.Focused("IME editor"), scroll.MaxX())
	}
	if r.FrameRequested() {
		t.Fatal("reduced static table did not settle")
	}
}

func TestTableStaticNativeCancelDoesNotInvokeAction(t *testing.T) {
	clicked, builds, slots := 0, 0, 0
	r := ui.NewTesterWith(func() {
		builds++
		theme.Apply()
		TableWith(TableOptions{}, TableBody(TableRow(TableRowProps{}, TableCell("", TableCellProps{Content: func() {
			slots++
			ui.Button("Real action").OnClick(func() {
				clicked++
			})
		}}))))
	}, 400, 180, ui.TesterOptions{ReduceMotion: true})
	button, _ := r.Find("Real action")
	r.Press(ui.Point{X: button.X + 10, Y: button.Y + 10}, 0)
	r.CancelPress()
	r.Advance(time.Second)
	if clicked != 0 || builds != slots || r.FrameRequested() {
		t.Fatalf("cancel/callback/idle failed: clicks=%d builds=%d slots=%d frame=%v", clicked, builds, slots, r.FrameRequested())
	}
}

func TestTableStaticReducedMotionStopsActiveHoverTransition(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		TableWith(TableOptions{}, TableBody(TableRow(TableRowProps{}, TableCell("Hover"))))
	}, 400, 180)
	cell, _ := r.AccessByRole(ui.RoleCell, "Hover")
	r.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W - 8, Y: cell.Bounds.Y + cell.Bounds.H/2})
	r.Advance(50 * time.Millisecond)
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if r.FrameRequested() {
		t.Fatal("active row hover kept requesting frames after reduced-motion preference")
	}
}

func TestTableStaticLateSecondTableDoesNotPingPongCorrectionFrames(t *testing.T) {
	second := ui.NewSignal(false)
	builds := 0
	r := ui.NewTesterWith(func() {
		c := ui.Current()
		builds++
		theme.Apply()
		ui.Column().Children(func() {
			TableWith(TableOptions{}, TableBody(TableRow(TableRowProps{}, TableCell("First table"))))
			ui.Show(second, func() { TableWith(TableOptions{}, TableBody(TableRow(TableRowProps{}, TableCell("Second table")))) })
			ui.Box().Style(s.Width(1), s.Height(1)).Draw(func(_ *ui.Painter, _ ui.Rect) {
				if !second.Peek() {
					c.Post(func() { second.Set(true) })
				}
			})
		})
	}, 400, 200, ui.TesterOptions{ReduceMotion: true})
	r.Advance(64 * time.Millisecond)
	if !second.Peek() || r.FrameRequested() {
		t.Fatalf("independent tables did not settle: second=%v builds=%d pending=%v", second, builds, r.FrameRequested())
	}
}

func TestTableStaticSharedWaveSettlesAcrossOffscreenMountReorderAndWidths(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprint(reduced), func(t *testing.T) {
			ids := testSignalValue([]string{"a"})
			widths := map[string]*ui.Signal[float32]{"a": ui.NewSignal(float32(130)), "b": ui.NewSignal(float32(160)), "c": ui.NewSignal(float32(220))}
			values := map[string]*ui.Signal[string]{"a": ui.NewSignal(""), "b": ui.NewSignal(""), "c": ui.NewSignal("")}
			layout := make(tableTestLayout)
			r := ui.NewTesterWith(func() {
				theme.Apply()
				ui.Column().Style(s.Width(400), s.Height(1000), s.NoShrink(true)).Children(func() {
					ui.Box().Style(s.Height(260), s.NoShrink(true))
					ui.For(ids, func(id string) string { return id }, func(id string) {
						columns, cells := make([]TableColumn, 10), make([]TableCellProps, 10)
						for i := range columns {
							columns[i].Width = 100
							cells[i] = TableCell("short")
						}
						cells[9] = TableCell("", TableCellProps{Key: "editor", Style: layout.track(id),
							Content: func() {
								ui.TextInput(values[id]).Style(s.Width(widths[id])).Label("Editor " + id)
							}})
						TableWith(TableOptions{Label: "Table " + id, Columns: columns}, TableBody(TableRow(TableRowProps{Key: id}, cells...))).Style(s.Height(50), s.NoShrink(true))
					})
				})
			}, 400, 200, ui.TesterOptions{ReduceMotion: reduced})
			check := func(stage string) {
				t.Helper()
				r.Advance(64 * time.Millisecond)
				if r.FrameRequested() {
					t.Fatalf("%s left static window busy", stage)
				}
				current := ""
				found := map[string]bool{}
				for _, node := range r.AccessAll() {
					if node.Role == ui.RoleTable {
						current = node.Name
					}
					if node.Role == ui.RoleCell && node.ColumnIndex == 10 {
						for _, id := range ids.Peek() {
							if current == "Table "+id {
								want := max(float32(100), widths[id].Peek()+16)
								if box := layout.bounds(id); !node.Offscreen || math.Abs(float64(box.W-want)) > .1 {
									t.Fatalf("%s ignored offscreen %s content: got=%v want=%v", stage, id, box, want)
								}
								found[id] = true
							}
						}
					}
				}
				if len(found) != len(ids.Peek()) {
					t.Fatalf("%s lost native rows: found=%v ids=%v", stage, found, ids.Peek())
				}
			}
			check("initial")
			for i, next := range [][]string{{"a", "b"}, {"c", "a", "b"}, {"b", "c", "a"}, {"c", "a"}, {"a"}, {}, {"b", "c"}} {
				ids.Set(next)
				check(fmt.Sprintf("mount/reorder%d", i))
			}
			widths["b"].Set(330)
			widths["c"].Set(500)
			check("grow same keys")
			widths["b"].Set(90)
			widths["c"].Set(120)
			check("shrink same keys")
		})
	}
}

func TestTableStaticLateFirstTableDoesNotResetOtherWaveParticipants(t *testing.T) {
	ids := []string{"old"}
	changed := ui.NewSignal(false)
	r := ui.NewTesterWith(func() {
		c := ui.Current()
		theme.Apply()
		ui.Column().Children(func() {
			ui.For(func() []string {
				if changed.Get() {
					return []string{"new", "old"}
				}
				return ids
			}, func(id string) string { return id }, func(id string) {
				TableWith(TableOptions{Label: id}, TableBody(TableRow(TableRowProps{}, TableCell(id))))
			})
			ui.Box().Style(s.Width(1), s.Height(1)).Draw(func(_ *ui.Painter, _ ui.Rect) {
				if !changed.Peek() {
					c.Post(func() { changed.Set(true) })
				}
			})
		})
	}, 400, 200, ui.TesterOptions{ReduceMotion: true})
	r.Advance(64 * time.Millisecond)
	if !r.HasText("new") || r.FrameRequested() {
		t.Fatal("prepending a new table before previous wave participant prevented settling")
	}
}

func TestTableStaticTransformedTableMeasurementsUseLayoutCoordinates(t *testing.T) {
	r := ui.NewTesterWith(func() {
		theme.Apply()
		TableWith(TableOptions{}, TableBody(TableRow(TableRowProps{}, TableCell("Scaled native content")))).Style(s.Scale(.75))
	}, 400, 200, ui.TesterOptions{ReduceMotion: true})
	r.Advance(64 * time.Millisecond)
	if r.FrameRequested() {
		t.Fatal("transformed Bounds fought untransformed Draw widths and never settled")
	}
}
