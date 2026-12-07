package display

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestResizableFingerCaptureInScrollingPanelCommitsAndCancels(t *testing.T) {
	layout := testSignalValue(ResizableLayout{"a": 50, "b": 50})
	scroll := *ui.NewScrollState()
	var commits []ResizableLayout
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(&scroll).Children(func() {
			ResizablePanelGroup(layout, ResizablePanelGroupProps{
				Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b"}}, WithHandle: true,
				OnLayoutCommitted: func(l ResizableLayout) { commits = append(commits, l) },
			}).Style(s.Width(301), s.Height(140), s.Grow(0), s.NoShrink(true))
			ui.Box().Style(s.Height(400))
		})
	}, 320, 250, ui.TesterOptions{ReduceMotion: true, Preferences: ui.Preferences{Pointer: ui.PointerCoarse}})
	if scroll.MaxY() <= 0 {
		t.Fatal("the splitter fixture must be inside a vertically scrollable view")
	}
	start := func() (float32, float32) {
		b := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
		return b.X + b.W/2 + 8, b.Y + b.H/2
	}
	x, y := start()
	r.FingerDown(ui.Point{X: x, Y: y})
	r.FingerMove(ui.Point{X: x + 30, Y: y - 12})
	if layout.Get()["a"] != 60 || len(commits) != 0 || scroll.Y() != 0 {
		t.Fatalf("coarse grip did not capture touch inside the scroll view: layout=%v commits=%v scrollY=%g", layout.Get(), commits, scroll.Y())
	}
	r.FingerUp(ui.Point{X: x + 30, Y: y - 12})
	if len(commits) != 1 || commits[0]["a"] != 60 {
		t.Fatalf("finger release did not commit exactly once: %v", commits)
	}
	x, y = start()
	r.FingerDown(ui.Point{X: x, Y: y})
	r.FingerMove(ui.Point{X: x + 30, Y: y - 12})
	if layout.Get()["a"] != 70 {
		t.Fatalf("second finger drag did not update the live layout: %v", layout.Get())
	}
	r.FingerCancel()
	if layout.Get()["a"] != 60 || len(commits) != 1 || scroll.Y() != 0 {
		t.Fatalf("touch cancellation did not restore the layout: layout=%v commits=%v scrollY=%g", layout.Get(), commits, scroll.Y())
	}
	r.FingerDown(ui.Point{X: 50, Y: 120})
	r.FingerMove(ui.Point{X: 50, Y: 94})
	r.FingerMove(ui.Point{X: 50, Y: 54})
	r.FingerUp(ui.Point{X: 50, Y: 54})
	if scroll.Y() <= 0 || layout.Get()["a"] != 60 || len(commits) != 1 {
		t.Fatalf("touch outside the splitter did not scroll normally: layout=%v commits=%v scrollY=%g", layout.Get(), commits, scroll.Y())
	}
}

func TestResizableDisableCursorPreservesPointerAndKeyboardResize(t *testing.T) {
	for _, axis := range []string{"horizontal", "vertical"} {
		t.Run(axis, func(t *testing.T) {
			layout := testSignalValue(ResizableLayout{"a": 50, "b": 50})
			cursorDisabled := ui.NewSignal(false)
			p := ResizablePanelGroupProps{
				Panels:              []ResizablePanelProps{{ID: "a"}, {ID: "b"}},
				Vertical:            axis == "vertical",
				DisableCursorSource: cursorDisabled.Get,
			}
			r := panelTester(layout, &p, nil, false)
			bounds := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
			outX, outY := x+20, y
			cursor, key := s.CursorResizeEW, ui.KeyRight
			if p.Vertical {
				outX, outY = x, y+20
				cursor, key = s.CursorResizeNS, ui.KeyDown
			}
			r.MoveTo(ui.Point{X: x, Y: y})
			if got := r.Cursor(); got != cursor {
				t.Fatalf("splitter cursor is %v, want %v", got, cursor)
			}
			cursorDisabled.Set(true)
			r.Frame()
			r.MoveTo(ui.Point{X: x, Y: y})
			if got := r.Cursor(); got != s.CursorDefault {
				t.Fatalf("resize cursor is still active: %v", got)
			}
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.MoveTo(ui.Point{X: outX, Y: outY})
			r.Release(ui.Point{X: outX, Y: outY})
			size := layout.Get()["a"]
			if size <= 50 || !r.Focused("Resize a") {
				t.Fatalf("drag failed with the cursor disabled: %v", layout.Get())
			}
			r.Key(0, key)
			if layout.Get()["a"] != size+2 {
				t.Fatalf("keyboard resize failed with the cursor disabled: %v", layout.Get())
			}
		})
	}
}
