package display

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestResizableFingerCaptureInScrollingPanelCommitsAndCancels(t *testing.T) {
	layout := ResizableLayout{"a": 50, "b": 50}
	scroll := ui.ScrollState{}
	var commits []ResizableLayout
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		ui.Scroll(c).Fill().TrackScroll(&scroll).Children(func() {
			ResizablePanelGroup(c, &layout, ResizablePanelGroupProps{
				Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b"}}, WithHandle: true,
				OnLayoutCommitted: func(l ResizableLayout) { commits = append(commits, l) },
			}).Width(301).Height(140).Grow(0).Shrink(0)
			ui.Box(c).Height(400)
		})
	}, 320, 250, ui.TesterOptions{Preferences: ui.Preferences{Pointer: ui.PointerCoarse, ReduceMotion: true}})
	if scroll.MaxY <= 0 {
		t.Fatal("the splitter fixture must be inside a vertically scrollable view")
	}
	start := func() (float32, float32) {
		b := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
		return b.X + b.W/2 + 8, b.Y + b.H/2
	}
	x, y := start()
	r.FingerDown(x, y)
	r.FingerMove(x+30, y-36)
	if layout["a"] != 60 || len(commits) != 0 || scroll.Y != 0 {
		t.Fatalf("coarse grip did not capture touch inside the scroll view: layout=%v commits=%v scrollY=%g", layout, commits, scroll.Y)
	}
	r.FingerUp(x+30, y-36)
	if len(commits) != 1 || commits[0]["a"] != 60 {
		t.Fatalf("finger release did not commit exactly once: %v", commits)
	}
	x, y = start()
	r.FingerDown(x, y)
	r.FingerMove(x+30, y-36)
	if layout["a"] != 70 {
		t.Fatalf("second finger drag did not update the live layout: %v", layout)
	}
	r.FingerCancel()
	if layout["a"] != 60 || len(commits) != 1 || scroll.Y != 0 {
		t.Fatalf("touch cancellation did not restore the layout: layout=%v commits=%v scrollY=%g", layout, commits, scroll.Y)
	}
	r.FingerDown(50, 120)
	r.FingerMove(50, 94)
	r.FingerMove(50, 54)
	r.FingerUp(50, 54)
	if scroll.Y <= 0 || layout["a"] != 60 || len(commits) != 1 {
		t.Fatalf("touch outside the splitter did not scroll normally: layout=%v commits=%v scrollY=%g", layout, commits, scroll.Y)
	}
}

func TestResizableDisableCursorPreservesPointerAndKeyboardResize(t *testing.T) {
	for _, axis := range []string{"horizontal", "vertical"} {
		t.Run(axis, func(t *testing.T) {
			layout := ResizableLayout{"a": 50, "b": 50}
			p := ResizablePanelGroupProps{
				Panels:   []ResizablePanelProps{{ID: "a"}, {ID: "b"}},
				Vertical: axis == "vertical",
			}
			r := panelTester(&layout, &p, nil, false)
			bounds := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
			outX, outY := x+20, y
			cursor, key := ui.CursorResizeEW, ui.KeyRight
			if p.Vertical {
				outX, outY = x, y+20
				cursor, key = ui.CursorResizeNS, ui.KeyDown
			}
			r.Move(x, y)
			if got := r.Cursor(); got != cursor {
				t.Fatalf("splitter cursor is %v, want %v", got, cursor)
			}
			p.DisableCursor = true
			r.Frame()
			if got := r.Cursor(); got != ui.CursorDefault {
				t.Fatalf("resize cursor is still active: %v", got)
			}
			r.Press(x, y)
			r.Move(outX, outY)
			r.Release(outX, outY)
			size := layout["a"]
			if size <= 50 || !r.Focused("Resize a") {
				t.Fatalf("drag failed with the cursor disabled: %v", layout)
			}
			r.Key(0, key)
			if layout["a"] != size+2 {
				t.Fatalf("keyboard resize failed with the cursor disabled: %v", layout)
			}
		})
	}
}
