package overlay

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/layouttest"
)

func TestDrawerFitContentGrowsAndClampsWithStableBodyFocus(t *testing.T) {
	open := true
	draft := "Draft"
	bodyHeight := float32(44)
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		Drawer(c, &open, DrawerProps{Title: "Fit drawer", FitContent: true, Footer: func() { ui.Button(c, "Pinned footer") }}, func() {
			ui.TextInput(c, &draft).Label("Drawer draft")
			ui.Box(c).Height(bodyHeight)
			ui.Button(c, "Last body action")
		})
	}), 620, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	panel := func() ui.Rect {
		t.Helper()
		d, ok := r.AccessByRole(ui.RoleDialog, "Fit drawer")
		if !ok {
			t.Fatal("fit drawer is missing")
		}
		return d.Bounds
	}
	initial := panel()
	if initial.H >= 290 || initial.Y+initial.H != 500 {
		t.Fatalf("short drawer should hug its content and bottom edge: %v", initial)
	}
	if err := r.Click("Drawer draft"); err != nil {
		t.Fatal(err)
	}
	r.Type("x")
	bodyHeight += 70
	r.Frame()
	if grown := panel(); grown.H != initial.H+70 || grown.Y+grown.H != 500 || !r.Focused("Drawer draft") || draft == "Draft" {
		t.Fatalf("content change lost natural geometry or editor identity: start=%v now=%v draft=%q", initial, grown, draft)
	}
	bodyHeight = 750
	r.Frame()
	if capped := panel(); capped.H != 404 || capped.Y != 96 {
		t.Fatalf("tall drawer should leave the source's 96 DIP clearance: %v", capped)
	}
	footer, ok := r.AccessByRole(ui.RoleButton, "Pinned footer")
	if !ok || footer.Bounds.Y+footer.Bounds.H >= 500 {
		t.Fatalf("footer should remain outside the scrolling body: %v", footer)
	}
	r.SetSize(620, 380)
	if capped := panel(); capped.H != 284 || capped.Y != 96 {
		t.Fatalf("window resize should update the cap: %v", capped)
	}
	body, ok := r.AccessByRole(ui.RoleScroll, "Drawer content")
	if !ok || body.Bounds.H <= 0 {
		t.Fatalf("body should still provide a real scroll viewport: %v", body)
	}
	r.Scroll(body.Bounds.X+20, body.Bounds.Y+20, 0, 1200)
	last, ok := r.AccessByRole(ui.RoleButton, "Last body action")
	if !ok || last.Bounds.Y < body.Bounds.Y || last.Bounds.Y+last.Bounds.H > body.Bounds.Y+body.Bounds.H {
		t.Fatalf("scrolling could not reveal the final action: last=%v body=%v", last.Bounds, body.Bounds)
	}
}

func TestDrawerFitContentUsesMeasuredSwipeExtent(t *testing.T) {
	open := true
	changes := 0
	var completed []bool
	r := ui.NewTester(view(func(c *ui.Context) {
		Drawer(c, &open, DrawerProps{Title: "Measured drawer", FitContent: true, HandleOnly: true, Side: Top,
			HideHeader: true, HideClose: true, NoScroll: true, OnOpenChange: func(bool) { changes++ },
			OnOpenChangeComplete: func(next bool) { completed = append(completed, next) }}, func() {
			ui.Box(c).Height(80)
		})
	}), 600, 500)
	if len(completed) != 0 {
		t.Fatal("initial measurement completed before the drawer animated in")
	}
	r.Advance(650 * time.Millisecond)
	d, ok := r.AccessByRole(ui.RoleDialog, "Measured drawer")
	resize, resizeOK := r.AccessByRole(ui.RoleSlider, "Resize drawer")
	if !ok || !resizeOK || d.Bounds.Y != 0 || d.Bounds.H != 113 || len(completed) != 1 || !completed[0] {
		t.Fatalf("top drawer should use native body height plus chrome: dialog=%v handle=%v", d.Bounds, resize.Bounds)
	}
	x, y := resize.Bounds.X+resize.Bounds.W/2, resize.Bounds.Y+resize.Bounds.H/2
	r.Press(x, y)
	r.Advance(300 * time.Millisecond)
	r.Move(x, y-52)
	r.Advance(300 * time.Millisecond)
	r.CancelPress()
	r.Advance(500 * time.Millisecond)
	if d, ok := r.AccessByRole(ui.RoleDialog, "Measured drawer"); !ok || d.Bounds.Y != 0 || !open || changes != 0 {
		t.Fatalf("canceling the measured swipe did not restore its origin: %v", d.Bounds)
	}
	r.Press(x, y)
	r.Advance(300 * time.Millisecond)
	r.Move(x, y-52)
	r.Advance(300 * time.Millisecond)
	r.Release(x, y-52)
	if open || changes != 1 {
		t.Fatalf("slow swipe beyond a third of the measured height should close once: open=%v changes=%d", open, changes)
	}
	r.Advance(550 * time.Millisecond)
	if _, ok := r.AccessByRole(ui.RoleDialog, "Measured drawer"); ok || r.FramePending() {
		t.Fatal("closing a fitted drawer retained a surface or an idle frame")
	}
	if len(completed) != 2 || completed[1] {
		t.Fatalf("measured drawer did not complete its swipe-to-close: %v", completed)
	}
}

func TestDrawerFitContentEntersFromItsMeasuredEdge(t *testing.T) {
	open := false
	r := ui.NewTester(view(func(c *ui.Context) {
		Drawer(c, &open, DrawerProps{Title: "Fitted entrance", FitContent: true, HideHeader: true, HideClose: true, NoScroll: true}, func() {
			ui.Box(c).Height(120)
		})
	}), 600, 500)
	open = true
	r.Frame()
	if first, ok := r.AccessByRole(ui.RoleDialog, "Fitted entrance"); ok && first.Bounds.Y < 499 {
		t.Fatalf("fitted drawer flashed before the first measured animation frame: %v", first.Bounds)
	}
	r.Advance(100 * time.Millisecond)
	if middle, ok := r.AccessByRole(ui.RoleDialog, "Fitted entrance"); !ok || middle.Bounds.Y <= 347 || middle.Bounds.Y >= 500 {
		t.Fatalf("fitted drawer should paint an intermediate pose from the bottom: %v", middle.Bounds)
	}
	r.Advance(430 * time.Millisecond)
	if end, ok := r.AccessByRole(ui.RoleDialog, "Fitted entrance"); !ok || end.Bounds.Y != 347 || end.Bounds.H != 153 || r.FramePending() {
		t.Fatalf("fitted entrance did not settle to the real height and stop frames: %v", end.Bounds)
	}
}

func TestDrawerFitHeightAnimatesAndReversesAroundFixedEdge(t *testing.T) {
	for _, side := range []Placement{Top, Bottom} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			open := true
			draft, spacer := "Draft", float32(42)
			r := ui.NewTester(view(func(c *ui.Context) {
				Drawer(c, &open, DrawerProps{Title: "Fitted resize", FitContent: true, Side: side,
					Footer: func() { ui.Button(c, "Footer action") }}, func() {
					ui.TextInput(c, &draft).Label("Fitted editor")
					ui.Box(c).Height(spacer)
				})
			}), 670, 540)
			r.Advance(600 * time.Millisecond)
			if err := r.Click("Fitted editor"); err != nil {
				t.Fatal(err)
			}
			r.Type("x")
			panel := func() ui.Rect {
				t.Helper()
				n, ok := r.AccessByRole(ui.RoleDialog, "Fitted resize")
				if !ok {
					t.Fatal("fitted drawer is missing")
				}
				edge := n.Bounds.Y
				if side == Bottom {
					edge = n.Bounds.Y + n.Bounds.H - 540
				}
				if math.Abs(float64(edge)) > .1 {
					t.Fatalf("resize moved the fixed edge: %v", n.Bounds)
				}
				return n.Bounds
			}
			initial := panel()
			spacer += 190
			r.Frame()
			if first := panel(); first != initial {
				t.Fatalf("height change skipped the already painted pose: before=%v after=%v", initial, first)
			}
			r.Advance(115 * time.Millisecond)
			r.Frame()
			mid := panel()
			if mid.H <= initial.H || mid.H >= initial.H+190 {
				t.Fatalf("drawer did not show an intermediate height: %v", mid)
			}
			footer, ok := r.AccessByRole(ui.RoleButton, "Footer action")
			if !ok || footer.Bounds.Y+footer.Bounds.H > mid.Y+mid.H {
				t.Fatalf("footer did not lay out inside the animated height: %+v", footer)
			}
			spacer = 42
			r.Frame()
			if reversed := panel(); reversed != mid {
				t.Fatalf("reversal jumped away from the current height: before=%v after=%v", mid, reversed)
			}
			r.Advance(500 * time.Millisecond)
			if got := panel(); got != initial || !r.Focused("Fitted editor") || draft == "Draft" || r.FramePending() {
				t.Fatalf("height reversal lost focus, draft or idle state: bounds=%v draft=%q pending=%v", got, draft, r.FramePending())
			}
			spacer = 800
			r.Frame()
			r.Advance(120 * time.Millisecond)
			if got := panel(); got.H <= initial.H || got.H >= 444 {
				t.Fatalf("the cap should be approached during motion: %v", got)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			if got := panel(); got.H != 444 || r.FramePending() {
				t.Fatalf("reduced motion should use the final capped height immediately: %v pending=%v", got, r.FramePending())
			}
		})
	}
}

func TestDrawerFitHeightDoesNotCancelSwipeMidTransition(t *testing.T) {
	open, spacer := true, float32(70)
	var layout layouttest.BoundsProbe
	r := ui.NewTester(view(func(c *ui.Context) {
		panel := Drawer(c, &open, DrawerProps{Title: "Fitted swipe", FitContent: true, HandleOnly: true, NoScroll: true,
			HideHeader: true, HideClose: true}, func() { ui.Box(c).Height(spacer) })
		if panel.Valid() {
			layout.Bind(c, panel)
		}
	}), 620, 550)
	r.Advance(580 * time.Millisecond)
	spacer = 270
	r.Frame()
	r.Advance(125 * time.Millisecond)
	r.Frame()
	before, ok := r.AccessByRole(ui.RoleDialog, "Fitted swipe")
	handle, handleOK := r.AccessByRole(ui.RoleSlider, "Resize drawer")
	if !ok || !handleOK || before.Bounds.H <= 139 || before.Bounds.H >= 339 {
		t.Fatalf("expected to press while height was moving: panel=%v handle=%v", before.Bounds, handle.Bounds)
	}
	height := layout.Bounds().H
	x, y := handle.Bounds.X+handle.Bounds.W/2, handle.Bounds.Y+handle.Bounds.H/2
	r.Press(x, y)
	r.Move(x, y+35)
	r.Advance(150 * time.Millisecond)
	held, ok := r.AccessByRole(ui.RoleDialog, "Fitted swipe")
	if !ok || math.Abs(float64(layout.Bounds().H-height)) > .1 || math.Abs(float64(held.Bounds.Y-before.Bounds.Y-35)) > .2 {
		t.Fatalf("captured swipe changed height or lost the pointer: height=%v -> %v before=%v held=%v", height, layout.Bounds().H, before.Bounds, held.Bounds)
	}
	r.CancelPress()
	r.Advance(520 * time.Millisecond)
	settled, ok := r.AccessByRole(ui.RoleDialog, "Fitted swipe")
	if !ok || !open || settled.Bounds.Y != 211 || settled.Bounds.H != 339 || r.FramePending() {
		t.Fatalf("cancel did not restore the edge and finish the height change: %v pending=%v", settled.Bounds, r.FramePending())
	}
}

func TestDrawerFitHeightKeepsPaintedHeightDuringExit(t *testing.T) {
	open, spacer := true, float32(100)
	var drawn ui.Rect
	r := ui.NewTester(view(func(c *ui.Context) {
		Drawer(c, &open, DrawerProps{Title: "Fitted exit", FitContent: true, NoScroll: true, HideHeader: true, HideClose: true}, func() {
			ui.Box(c).Height(spacer)
		}).DrawOver(func(_ *ui.Painter, bounds ui.Rect) { drawn = bounds })
	}), 620, 550)
	r.Advance(550 * time.Millisecond)
	spacer = 290
	r.Frame()
	r.Advance(90 * time.Millisecond)
	r.Frame()
	before := drawn
	if before.H <= 133 || before.H >= 323 {
		t.Fatalf("expected to close partway through the height change: %v", before)
	}
	open = false
	r.Frame()
	if drawn.H != before.H {
		t.Fatalf("exit jumped to a height that was never shown: before=%v after=%v", before, drawn)
	}
	r.Advance(90 * time.Millisecond)
	if drawn.H != before.H {
		t.Fatalf("exit continued changing the drawer height: before=%v after=%v", before, drawn)
	}
	open = true
	r.Frame()
	r.Advance(515 * time.Millisecond)
	if pane, ok := r.AccessByRole(ui.RoleDialog, "Fitted exit"); !ok || pane.Bounds.H != 323 || pane.Bounds.Y != 227 || r.FramePending() {
		t.Fatalf("reopening should settle at the new content height: %v pending=%v", pane.Bounds, r.FramePending())
	}
}

func TestDrawerNativeDragCancelClickAndVelocity(t *testing.T) {
	for _, handleOnly := range []bool{false, true} {
		t.Run(fmt.Sprint("handleOnly=", handleOnly), func(t *testing.T) {
			open, clicks, index, changed := true, 0, 1, -1
			r := ui.NewTester(view(func(c *ui.Context) {
				Drawer(c, &open, DrawerProps{Title: "Drag drawer", Size: 360, HandleOnly: handleOnly, ShowSwipeHandle: true,
					SnapPoints: []DrawerSnapPoint{{Size: 180}, {Size: 360}}, ActiveSnap: &index, OnSnapChange: func(i int) { changed = i }}, func() {
					if ui.Button(c, "Drawer action").Clicked() {
						clicks++
					}
				})
			}), 600, 600)
			r.Advance(time.Second)
			if err := r.Click("Drawer action"); err != nil {
				t.Fatal(err)
			}
			if clicks != 1 || !open || index != 1 {
				t.Fatalf("click was interpreted as a drag: clicks=%d open=%v index=%d", clicks, open, index)
			}
			dragOrigin := func() (float32, float32) {
				if handleOnly {
					h, _ := r.AccessByRole(ui.RoleSlider, "Resize drawer")
					return h.Bounds.X + h.Bounds.W/2, h.Bounds.Y + h.Bounds.H/2
				}
				p, _ := r.AccessByRole(ui.RoleDialog, "Drag drawer")
				return p.Bounds.X + p.Bounds.W/2, p.Bounds.Y + 24
			}
			x, y := dragOrigin()
			r.Press(x, y)
			r.Advance(20 * time.Millisecond)
			r.Move(x, y+120)
			moved, _ := r.AccessByRole(ui.RoleDialog, "Drag drawer")
			if moved.Bounds.Y < 330 {
				t.Fatalf("native drag did not move panel: %+v", moved.Bounds)
			}
			r.CancelPress()
			r.Advance(time.Second)
			settled, _ := r.AccessByRole(ui.RoleDialog, "Drag drawer")
			if !open || index != 1 || changed != -1 || math.Abs(float64(settled.Bounds.Y-240)) > 1 {
				t.Fatalf("cancel changed snap/dismissed: open=%v index=%d callback=%d box=%+v", open, index, changed, settled.Bounds)
			}
			// Window blur cancels native capture just like pointercancel.
			x, y = dragOrigin()
			r.Press(x, y)
			r.Move(x, y+110)
			r.SetFocused(false)
			r.Advance(time.Second)
			settled, _ = r.AccessByRole(ui.RoleDialog, "Drag drawer")
			if !open || index != 1 || changed != -1 || math.Abs(float64(settled.Bounds.Y-240)) > 1 {
				t.Fatal("window blur did not cancel native drag")
			}
			r.SetFocused(true)
			// A quick flick projects past the dismissal threshold, although
			// the actual displacement is less than a snap interval.
			x, y = dragOrigin()
			r.Press(x, y)
			r.Advance(10 * time.Millisecond)
			r.Move(x, y+80)
			r.Advance(10 * time.Millisecond)
			r.Release(x, y+100)
			if open {
				t.Fatal("fast native flick was not projected to dismissal")
			}
			r.Advance(time.Second)
			if _, ok := r.AccessByRole(ui.RoleDialog, "Drag drawer"); ok || r.FramePending() {
				t.Fatal("dismissed drawer retained content or animation frames")
			}
		})
	}
}

func TestDrawerNativeFingerCancelKeepsSnapAndOpenState(t *testing.T) {
	for _, handleOnly := range []bool{false, true} {
		t.Run(fmt.Sprint("handleOnly=", handleOnly), func(t *testing.T) {
			open, index, changes, dismissals := true, 1, 0, 0
			r := ui.NewTesterWith(view(func(c *ui.Context) {
				Drawer(c, &open, DrawerProps{
					Title: "Touch drawer", HideHeader: true, HideClose: true, HandleOnly: handleOnly,
					SnapPoints: []DrawerSnapPoint{{Size: 180}, {Size: 360}}, ActiveSnap: &index,
					KeepSnapOnDismiss: true,
					OnSnapChange:      func(int) { changes++ },
					OnBeforeDismiss: func(reason ModalDismissReason) bool {
						if reason == ModalDismissSwipe {
							dismissals++
						}
						return true
					},
				}, nil)
			}), 600, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			dialog := func() ui.AccessInfo {
				t.Helper()
				a, ok := r.AccessByRole(ui.RoleDialog, "Touch drawer")
				if !ok {
					t.Fatal("missing open drawer")
				}
				return a
			}
			drag := func(distance float32) (x, y float32) {
				start := dialog().Bounds
				x, y = start.X+100, start.Y+16
				if handleOnly {
					grip, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
					if !ok {
						t.Fatal("missing swipe handle")
					}
					x, y = grip.Bounds.X+grip.Bounds.W/2, grip.Bounds.Y+grip.Bounds.H/2
				}
				r.FingerDown(x, y)
				r.FingerMove(x, y+distance)
				if got := dialog().Bounds.Y - start.Y; got < distance-1 {
					t.Fatalf("native drag did not move the panel: travel=%v want=%v", got, distance)
				}
				return x, y + distance
			}
			start := dialog().Bounds.Y
			for _, distance := range []float32{125, 280} {
				drag(distance)
				r.FingerCancel()
				if !open || index != 1 || changes != 0 || dismissals != 0 || dialog().Bounds.Y != start {
					t.Fatalf("canceled finger changed the drawer: open=%v index=%d changes=%d dismissals=%d", open, index, changes, dismissals)
				}
			}
			x, y := drag(125)
			r.Advance(200 * time.Millisecond)
			r.FingerUp(x, y)
			if !open || index != 0 || changes != 1 {
				t.Fatalf("completed swipe should change to the compact snap once: open=%v index=%d changes=%d", open, index, changes)
			}
			x, y = drag(100)
			r.Advance(200 * time.Millisecond)
			r.FingerUp(x, y)
			if open || dismissals != 1 {
				t.Fatalf("completed swipe past the threshold should dismiss once: open=%v dismissals=%d", open, dismissals)
			}
		})
	}
}

func TestDrawerNonModalLetsBackgroundReceiveOutsidePress(t *testing.T) {
	open, actions, changes := true, 0, 0
	r := ui.NewTester(view(func(c *ui.Context) {
		if ui.Button(c, "Background action").Clicked() {
			actions++
		}
		Drawer(c, &open, DrawerProps{Title: "Nonmodal", Size: 240, NonModal: true, DisableSwipe: true,
			OnOpenChange: func(bool) { changes++ }}, func() { ui.Button(c, "Nonmodal action") })
	}), 600, 600)
	r.Advance(time.Second)
	if err := r.Click("Background action"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || open || changes != 1 {
		t.Fatalf("outside press not delivered/dismissed once: actions=%d open=%v changes=%d", actions, open, changes)
	}
	r.Advance(time.Second)
	if _, ok := r.AccessByRole(ui.RoleDialog, "Nonmodal"); ok || r.FramePending() {
		t.Fatal("nonmodal drawer retained a panel or frame")
	}
}

func TestDrawerSnapPointsControlledKeyboardAndInvalidArrays(t *testing.T) {
	open, index, callbacks := true, 0, 0
	points := []DrawerSnapPoint{{Size: 120}, {Fraction: .5}, {Fraction: 1}}
	r := ui.NewTester(view(func(c *ui.Context) {
		Drawer(c, &open, DrawerProps{Title: "Snaps", HandleOnly: true, SnapPoints: points, ActiveSnap: &index,
			OnSnapChange: func(int) { callbacks++ }}, func() { ui.Button(c, "Snap action") })
	}), 600, 600)
	r.Advance(time.Second)
	d, _ := r.AccessByRole(ui.RoleDialog, "Snaps")
	if math.Abs(float64(d.Bounds.Y-480)) > 1 {
		t.Fatalf("DIP snap visible extent is wrong: %+v", d.Bounds)
	}
	index = 1
	r.Frame()
	r.Advance(time.Second)
	d, _ = r.AccessByRole(ui.RoleDialog, "Snaps")
	if callbacks != 0 || math.Abs(float64(d.Bounds.Y-300)) > 1 {
		t.Fatalf("controlled fraction failed or reported user callback: callbacks=%d box=%+v", callbacks, d.Bounds)
	}
	if err := r.Click("Resize drawer"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyEnd)
	r.Advance(time.Second)
	d, _ = r.AccessByRole(ui.RoleDialog, "Snaps")
	if index != 2 || callbacks != 1 || math.Abs(float64(d.Bounds.Y-16)) > 1 {
		t.Fatalf("handle keyboard snap failed: index=%d callbacks=%d box=%+v", index, callbacks, d.Bounds)
	}
	// Invalid arrays remain visibly usable and marked invalid, but never
	// silently reorder points or write an unrelated controlled index.
	points = []DrawerSnapPoint{{Size: 200}, {Size: 100}}
	index = 7
	r.Frame()
	r.Advance(time.Second)
	d, _ = r.AccessByRole(ui.RoleDialog, "Snaps")
	h, _ := r.AccessByRole(ui.RoleSlider, "Resize drawer")
	if !d.Invalid || !h.Disabled || index != 7 {
		t.Fatalf("invalid snap array silently normalized: dialog=%+v handle=%+v index=%d", d, h, index)
	}
}

func TestDrawerReducedMotionAndSides(t *testing.T) {
	for _, side := range []Placement{Bottom, Top, Left, Right} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			open := false
			r := ui.NewTester(view(func(c *ui.Context) {
				Drawer(c, &open, DrawerProps{Title: "Side drawer", Side: side, Size: 240, HandleOnly: true}, func() { ui.Button(c, "Side action") })
			}), 600, 500)
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			open = true
			r.Frame()
			d, ok := r.AccessByRole(ui.RoleDialog, "Side drawer")
			if !ok || r.FramePending() {
				t.Fatal("reduced-motion opening did not settle immediately")
			}
			handle, _ := r.AccessByRole(ui.RoleSlider, "Resize drawer")
			if (side == Top || side == Bottom) && !handle.Vertical || (side == Left || side == Right) && !handle.Horizontal {
				t.Fatalf("handle accessibility orientation differs from native drag axis: vertical=%v horizontal=%v", handle.Vertical, handle.Horizontal)
			}
			wantX, wantY := float32(0), float32(0)
			if side == Bottom {
				wantY = 260
			} else if side == Right {
				wantX = 360
			}
			if math.Abs(float64(d.Bounds.X-wantX))+math.Abs(float64(d.Bounds.Y-wantY)) > 1 {
				t.Fatalf("wrong physical side: %+v", d.Bounds)
			}
			open = false
			r.Frame()
			if _, ok := r.AccessByRole(ui.RoleDialog, "Side drawer"); ok || r.FramePending() {
				t.Fatal("reduced-motion closing retained a panel or frame")
			}
		})
	}
}

func TestDrawerScrollBoundariesDoNotDragOrDismiss(t *testing.T) {
	open, actions := true, 0
	r := ui.NewTester(view(func(c *ui.Context) {
		Drawer(c, &open, DrawerProps{Title: "Scrollable drawer", Size: 360, ShowSwipeHandle: true}, func() {
			for i := 0; i < 40; i++ {
				ui.Text(c, fmt.Sprintf("Drawer row %02d", i)).Height(30)
			}
			if ui.Button(c, "Final drawer action").Clicked() {
				actions++
			}
		})
	}), 600, 600)
	r.Advance(time.Second)
	d, _ := r.AccessByRole(ui.RoleDialog, "Scrollable drawer")
	body, _ := r.Access("Drawer content")
	x, y := body.Bounds.X+body.Bounds.W/2, body.Bounds.Y+body.Bounds.H/2
	// Overscroll at each end keeps the panel anchored and preserves content
	// scrolling. Native child scroll never hands its pointer gesture to a
	// parent Draggable; a swipe begins on the handle or panel background.
	r.Scroll(x, y, 0, -2000)
	r.Advance(500 * time.Millisecond)
	top, _ := r.AccessByRole(ui.RoleDialog, "Scrollable drawer")
	if !open || top.Bounds != d.Bounds {
		t.Fatal("scrolling beyond the top moved/dismissed drawer")
	}
	r.Scroll(x, y, 0, 4000)
	r.Advance(500 * time.Millisecond)
	bottom, _ := r.AccessByRole(ui.RoleDialog, "Scrollable drawer")
	last, _ := r.AccessByRole(ui.RoleButton, "Final drawer action")
	if !open || bottom.Bounds != d.Bounds || last.Bounds.Y < body.Bounds.Y || last.Bounds.Y+last.Bounds.H > body.Bounds.Y+body.Bounds.H+1 {
		t.Fatalf("bottom scrolling moved panel or did not reveal final action: drawer=%+v body=%+v final=%+v", bottom.Bounds, body.Bounds, last.Bounds)
	}
	if err := r.Click("Final drawer action"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || !open {
		t.Fatal("scrolled content action lost to drawer gesture")
	}
}

func TestDrawerTouchPassesFromContentScrollToPanel(t *testing.T) {
	for _, side := range []Placement{Bottom, Top} {
		t.Run(map[Placement]string{Bottom: "bottom", Top: "top"}[side], func(t *testing.T) {
			open, dismissed := true, 0
			r := ui.NewTesterWith(view(func(c *ui.Context) {
				Drawer(c, &open, DrawerProps{Title: "Swipe from the body", Side: side, Size: 360,
					OnBeforeDismiss: func(reason ModalDismissReason) bool {
						if reason == ModalDismissSwipe {
							dismissed++
						}
						return true
					},
				}, func() {
					for i := 0; i < 24; i++ {
						ui.Text(c, fmt.Sprintf("Touch row %02d", i)).Height(30).Shrink(0)
					}
				})
			}), 600, 650, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			body, _ := r.Access("Drawer content")
			start, _ := r.AccessByRole(ui.RoleDialog, "Swipe from the body")
			sign := float32(1)
			if side == Top {
				sign = -1
			}
			edge := func(d ui.AccessInfo) float32 {
				if side == Top {
					return d.Bounds.Y + d.Bounds.H
				}
				return d.Bounds.Y
			}
			nearEdge := body.Bounds.Y + 32
			if side == Top {
				nearEdge = body.Bounds.Y + body.Bounds.H - 32
			}
			x, y := body.Bounds.X+100, nearEdge
			if side == Top {
				r.Scroll(x, y, 0, 5000)
			}
			var id uint64
			begin := func() {
				id++
				r.Scroll(x, y, 0, sign*60)
				r.TouchDown(id, x, y)
				r.FingerDown(x, y)
			}
			move := func(distance float32) {
				r.TouchMove(id, x, y+sign*distance)
				r.FingerMove(x, y+sign*distance)
				r.Advance(16 * time.Millisecond)
			}
			begin()
			move(20)
			move(55)
			beforeEdge, _ := r.AccessByRole(ui.RoleDialog, "Swipe from the body")
			if edge(beforeEdge) != edge(start) {
				t.Fatalf("panel moved before the body reached its edge: start=%v got=%v", edge(start), edge(beforeEdge))
			}
			move(105)
			held, _ := r.AccessByRole(ui.RoleDialog, "Swipe from the body")
			if !open || sign*(edge(held)-edge(start)) < 24 {
				t.Fatalf("the rest of the drag should move the panel at the edge: start=%v got=%v", edge(start), edge(held))
			}
			r.TouchCancel(id)
			r.FingerCancel()
			restored, _ := r.AccessByRole(ui.RoleDialog, "Swipe from the body")
			if !open || dismissed != 0 || edge(restored) != edge(start) {
				t.Fatalf("cancel should restore the drawer without a dismissal: open=%v dismissals=%d at=%v", open, dismissed, edge(restored))
			}
			begin()
			move(20)
			move(240)
			firstCrossing, _ := r.AccessByRole(ui.RoleDialog, "Swipe from the body")
			if !open || sign*(edge(firstCrossing)-edge(start)) < 100 {
				t.Fatalf("the first native scroll movement lost its distance past the edge: start=%v got=%v", edge(start), edge(firstCrossing))
			}
			r.TouchUp(id, x, y+sign*240)
			r.FingerUp(x, y+sign*240)
			if open || dismissed != 1 {
				t.Fatalf("release past the dismissal threshold should close once: open=%v dismissals=%d", open, dismissed)
			}
		})
	}
}

func TestDrawerTouchKeepsNativeNestedContentGestures(t *testing.T) {
	open, clicks := true, 0
	var inner ui.ScrollState
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		Drawer(c, &open, DrawerProps{Title: "Drawer with nested scroll", Size: 360}, func() {
			ui.Scroll(c).FillWidth().Height(130).Shrink(0).Label("Nested drawer list").TrackScroll(&inner).Children(func() {
				if ui.Button(c, "Nested action").Clicked() {
					clicks++
				}
				ui.Box(c).Height(600).Shrink(0)
			})
			ui.Box(c).Height(600).Shrink(0)
		})
	}), 600, 650, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	body, _ := r.Access("Drawer content")
	outerX, outerY := body.Bounds.X+100, body.Bounds.Y+body.Bounds.H-35
	beforeScroll, _ := r.Access("Nested drawer list")
	r.Scroll(outerX, outerY, 0, 35)
	nested, _ := r.Access("Nested drawer list")
	if nested.Bounds.Y != body.Bounds.Y || nested.Bounds.H != beforeScroll.Bounds.H-35 {
		t.Fatalf("fixture did not scroll the outer drawer body: before=%v after=%v", beforeScroll.Bounds, nested.Bounds)
	}
	start, _ := r.AccessByRole(ui.RoleDialog, "Drawer with nested scroll")
	x, y := nested.Bounds.X+100, nested.Bounds.Y+45
	r.Scroll(x, y, 0, 60)
	r.TouchDown(1, x, y)
	r.FingerDown(x, y)
	for _, d := range []float32{20, 55, 140} {
		r.TouchMove(1, x, y+d)
		r.FingerMove(x, y+d)
		r.Advance(16 * time.Millisecond)
	}
	r.TouchUp(1, x, y+140)
	r.FingerUp(x, y+140)
	r.Advance(time.Second)
	if result, _ := r.AccessByRole(ui.RoleDialog, "Drawer with nested scroll"); !open || result.Bounds.Y != start.Bounds.Y || inner.Y != 0 {
		t.Fatalf("nested scrolling should keep the drawer anchored: open=%v drawer=%v inner=%v", open, result.Bounds, inner.Y)
	}
	if result, _ := r.Access("Nested drawer list"); result.Bounds != nested.Bounds {
		t.Fatalf("a nested pan also moved the outer drawer body: before=%v after=%v", nested.Bounds, result.Bounds)
	}
	r.Scroll(outerX, outerY, 0, -5000)
	action, _ := r.AccessByRole(ui.RoleButton, "Nested action")
	x, y = action.Bounds.X+action.Bounds.W/2, action.Bounds.Y+action.Bounds.H/2
	r.TouchDown(2, x, y)
	r.FingerDown(x, y)
	r.TouchUp(2, x, y)
	r.FingerUp(x, y)
	if clicks != 1 || !open {
		t.Fatalf("the nested action should stay tappable: clicks=%d open=%v", clicks, open)
	}
}

func TestDrawerNestedAndExitReversal(t *testing.T) {
	outer, inner := true, false
	r := ui.NewTester(view(func(c *ui.Context) {
		Drawer(c, &outer, DrawerProps{Title: "Outer drawer", Size: 420, HandleOnly: true}, func() {
			ui.Button(c, "Outer drawer action")
			Drawer(c, &inner, DrawerProps{Title: "Inner drawer", Size: 240, HandleOnly: true}, func() { ui.Button(c, "Inner drawer action") })
		})
	}), 600, 600)
	r.Advance(time.Second)
	inner = true
	r.Frame()
	r.Advance(time.Second)
	for i := 0; i < 6; i++ {
		r.Key(0, ui.KeyTab)
		if r.Focused("Outer drawer action") {
			t.Fatal("Tab escaped nested drawer")
		}
	}
	inner = false
	r.Frame()
	r.Advance(100 * time.Millisecond)
	inner = true
	r.Frame()
	r.Advance(time.Second)
	if err := r.Click("Inner drawer action"); err != nil {
		t.Fatal(err)
	}
	if !r.Focused("Inner drawer action") || r.FramePending() {
		t.Fatal("reopened nested drawer remained inert or animated indefinitely")
	}
	inner = false
	r.Frame()
	r.Advance(time.Second)
	d, ok := r.AccessByRole(ui.RoleDialog, "Outer drawer")
	if !ok || math.Abs(float64(d.Bounds.Y-180)) > 1 || r.FramePending() {
		t.Fatalf("parent did not unstack after nested removal: %+v", d.Bounds)
	}
}

func TestDrawerReconfigurationCancelsCapturedNativeDrag(t *testing.T) {
	for _, change := range []string{"disable", "handle", "panel", "snap", "controlled", "sequential"} {
		t.Run(change, func(t *testing.T) {
			open, disabled, handleOnly, index, callbacks := true, false, false, 1, 0
			sequential := false
			if change == "panel" {
				handleOnly = true
			}
			draft, draftInitializations := "Keep this draft", 0
			points := []DrawerSnapPoint{{Size: 180}, {Size: 360}}
			r := ui.NewTester(view(func(c *ui.Context) {
				Drawer(c, &open, DrawerProps{Title: "Dynamic drawer", Size: 360, ShowSwipeHandle: true, DisableSwipe: disabled, HandleOnly: handleOnly,
					SnapPoints: points, SnapToSequentialPoints: sequential, ActiveSnap: &index, OnSnapChange: func(int) { callbacks++ }}, func() {
					editor := ui.TextInputBase(c, &draft).Label("Dynamic draft").Height(32)
					ui.Local(editor, "draft-state", func() int { draftInitializations++; return 0 })
					ui.Button(c, "Dynamic action")
				})
			}), 600, 600)
			r.Advance(time.Second)
			d, _ := r.AccessByRole(ui.RoleDialog, "Dynamic drawer")
			x, y := d.Bounds.X+d.Bounds.W/2, d.Bounds.Y+8
			if handleOnly {
				h, _ := r.AccessByRole(ui.RoleSlider, "Resize drawer")
				x, y = h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
			}
			r.Press(x, y)
			r.Advance(20 * time.Millisecond)
			r.Move(x, y+120)
			switch change {
			case "disable":
				disabled = true
			case "handle":
				handleOnly = true
			case "panel":
				handleOnly = false
			case "snap":
				points = []DrawerSnapPoint{{Size: 150}, {Size: 300}}
			case "controlled":
				index = 0
			case "sequential":
				sequential = true
			}
			r.Frame()
			// Re-enable before release as well: old native capture must not
			// resume when the old driver becomes eligible again.
			if change == "disable" {
				disabled = false
				r.Frame()
			}
			r.Advance(20 * time.Millisecond)
			r.Move(x, y+230)
			r.Release(x, y+240)
			r.Advance(time.Second)
			d, _ = r.AccessByRole(ui.RoleDialog, "Dynamic drawer")
			wantY := float32(240)
			if change == "snap" {
				wantY = 300
			}
			wantIndex := 1
			if change == "controlled" {
				wantY, wantIndex = 420, 0
			}
			if !open || index != wantIndex || callbacks != 0 || math.Abs(float64(d.Bounds.Y-wantY)) > 1 || r.FramePending() {
				t.Fatalf("stale captured drag survived configuration change: open=%v index=%d callbacks=%d box=%+v", open, index, callbacks, d.Bounds)
			}
			if draftInitializations != 1 || draft != "Keep this draft" {
				t.Fatalf("gesture reconfiguration discarded native editor state: initializations=%d value=%q", draftInitializations, draft)
			}
		})
	}
}
