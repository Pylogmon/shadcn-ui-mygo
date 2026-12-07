package overlay

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDrawerSnapDefaultAndCancelableUserChanges(t *testing.T) {
	for _, controlled := range []bool{false, true} {
		t.Run(fmt.Sprintf("controlled=%v", controlled), func(t *testing.T) {
			open, accept := ui.NewSignal(true), false
			initial, index := 1, ui.NewSignal(1)
			var binding *ui.Signal[int]
			if controlled {
				initial, binding = 2, index
			}
			var committed []int
			type change struct {
				index  int
				reason DrawerSnapChangeReason
			}
			var requested []change
			r := ui.NewTesterWith(view(func() {
				Drawer(open, DrawerProps{Title: "Guarded stops", HandleOnly: true, HideClose: true,
					SnapPoints:  []DrawerSnapPoint{{Size: 120}, {Size: 250}, {Size: 400}},
					DefaultSnap: initial, ActiveSnap: binding, PreventSwipeDismiss: true, SnapToSequentialPoints: true,
					OnBeforeSnapChange: func(next int, reason DrawerSnapChangeReason) bool {
						requested = append(requested, change{next, reason})
						if binding != nil && binding.Peek() == next {
							t.Fatal("the requested index was committed before its guard")
						}
						return accept
					},
					OnSnapChange: func(next int) { committed = append(committed, next) },
				}, nil)
			}), 640, 660, ui.TesterOptions{ReduceMotion: true})
			handle := func(want int) ui.AccessInfo {
				t.Helper()
				info, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
				if !ok || info.Value != fmt.Sprintf("Snap %d of 3", want+1) ||
					controlled && index.Peek() != want {
					t.Fatalf("visible stop=%q bound=%d, want index %d", info.Value, index, want)
				}
				return info
			}
			initial = 0
			r.Frame()
			start := handle(1)
			r.Key(0, ui.KeyEnd)
			handle(1)
			x, y := start.Bounds.X+start.Bounds.W/2, start.Bounds.Y+start.Bounds.H/2
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.Advance(250 * time.Millisecond)
			r.MoveTo(ui.Point{X: x, Y: y + 110})
			r.Advance(250 * time.Millisecond)
			r.Release(ui.Point{X: x, Y: y + 110})
			if after := handle(1); after.Bounds != start.Bounds || !r.Focused("Resize drawer") {
				t.Fatalf("rejected swipe missed its starting position or focus: start=%v after=%v", start.Bounds, after.Bounds)
			}
			if !slices.Equal(requested, []change{{2, DrawerSnapKeyboard}, {0, DrawerSnapSwipe}}) || len(committed) != 0 {
				t.Fatalf("rejected requests=%v committed=%v", requested, committed)
			}
			accept = true
			r.Key(0, ui.KeyEnd)
			handle(2)
			if !slices.Equal(committed, []int{2}) {
				t.Fatalf("accepted key produced commits %v", committed)
			}
			if controlled {
				index.Set(0)
				r.Frame()
				handle(0)
				if len(requested) != 3 || len(committed) != 1 {
					t.Fatalf("programmatic changes reported input: requests=%v committed=%v", requested, committed)
				}
			}
		})
	}
}

func TestDrawerSnapResetOnUserDismissal(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		reason                ModalDismissReason
		vetoDismiss, keepSnap bool
		vetoReset             bool
	}{
		{name: "escape", reason: ModalDismissEscape},
		{name: "outside", reason: ModalDismissOutsidePress},
		{name: "footer", reason: ModalDismissCloseButton},
		{name: "swipe", reason: ModalDismissSwipe},
		{name: "veto close", reason: ModalDismissEscape, vetoDismiss: true},
		{name: "veto reset", reason: ModalDismissEscape, vetoReset: true},
		{name: "keep", reason: ModalDismissEscape, keepSnap: true},
		{name: "application close"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open, index := ui.NewSignal(true), ui.NewSignal(1)
			var events []string
			r := ui.NewTesterWith(view(func() {
				Drawer(open, DrawerProps{Title: "Reset drawer", HandleOnly: true, HideClose: true,
					SnapPoints: []DrawerSnapPoint{{Size: 120}, {Size: 250}, {Size: 400}}, ActiveSnap: index,
					KeepSnapOnDismiss: tc.keepSnap,
					OnBeforeDismiss: func(reason ModalDismissReason) bool {
						if reason != tc.reason || !open.Get() || index.Get() != 1 {
							t.Fatalf("unexpected dismissal: reason=%v open=%t snap=%d", reason, open.Get(), index.Get())
						}
						events = append(events, "dismiss")
						return !tc.vetoDismiss
					},
					OnOpenChange: func(next bool) {
						if next || open.Get() || index.Get() != 1 {
							t.Fatalf("close event order: next=%t open=%t snap=%d", next, open.Get(), index.Get())
						}
						events = append(events, "close")
					},
					OnBeforeSnapChange: func(next int, reason DrawerSnapChangeReason) bool {
						if reason != DrawerSnapReset || open.Get() || index.Get() != 1 || next != 0 {
							t.Fatalf("unexpected reset: reason=%v open=%t snap=%d proposed=%d", reason, open.Get(), index.Get(), next)
						}
						events = append(events, "reset request")
						return !tc.vetoReset
					},
					OnSnapChange: func(next int) {
						if next != 0 || index.Get() != next {
							t.Fatalf("reset commit index=%d binding=%d", next, index.Get())
						}
						events = append(events, "reset applied")
					},
					Footer: func() { DrawerClose(ui.Button("Finish")) },
				}, nil)
			}), 640, 660, ui.TesterOptions{ReduceMotion: true})
			switch tc.reason {
			case ModalDismissEscape:
				r.Key(0, ui.KeyEscape)
			case ModalDismissOutsidePress:
				r.ClickAt(ui.Point{X: 10, Y: 10})
			case ModalDismissCloseButton:
				if err := r.Click("Finish"); err != nil {
					t.Fatal(err)
				}
			case ModalDismissSwipe:
				h, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
				if !ok {
					t.Fatal("missing swipe handle")
				}
				x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
				r.Press(ui.Point{X: x, Y: y}, 0)
				r.Advance(250 * time.Millisecond)
				r.MoveTo(ui.Point{X: x, Y: y + 220})
				r.Advance(250 * time.Millisecond)
				r.Release(ui.Point{X: x, Y: y + 220})
			default:
				open.Set(false)
				r.Frame()
			}
			var want []string
			expected := 1
			if tc.reason != 0 {
				want = append(want, "dismiss")
				if !tc.vetoDismiss {
					want = append(want, "close")
					if !tc.keepSnap {
						want = append(want, "reset request")
						if !tc.vetoReset {
							expected = 0
							want = append(want, "reset applied")
						}
					}
				}
			}
			if index.Get() != expected || open.Get() != tc.vetoDismiss || !slices.Equal(events, want) {
				t.Fatalf("open=%t snap=%d events=%v, want snap=%d events=%v", open.Get(), index.Get(), events, expected, want)
			}
			open.Set(true)
			r.Frame()
			handle, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
			if !ok || handle.Now != float64(expected) {
				t.Fatalf("reopening did not use the expected stop: %+v", handle)
			}
		})
	}
}

func TestDrawerSequentialFlickStepsThroughVisiblePositions(t *testing.T) {
	for _, test := range []struct {
		name   string
		side   Placement
		device ui.PointerType
	}{
		{"bottom mouse", Bottom, ui.PointerMouse},
		{"top touch", Top, ui.PointerTouch},
		{"right mouse", Right, ui.PointerMouse},
	} {
		t.Run(test.name, func(t *testing.T) {
			open, index := ui.NewSignal(true), ui.NewSignal(2)
			var snaps []int
			closed := 0
			r := ui.NewTesterWith(view(func() {
				Drawer(open, DrawerProps{Title: "Sequential drawer", Side: test.side, HandleOnly: true, HideClose: true,
					SnapPoints: []DrawerSnapPoint{{Size: 120}, {Size: 250}, {Size: 400}}, SnapToSequentialPoints: true,
					ActiveSnap: index, OnSnapChange: func(i int) { snaps = append(snaps, i) },
					OnOpenChange: func(value bool) {
						if !value {
							closed++
						}
					}}, nil)
			}), 640, 660, ui.TesterOptions{ReduceMotion: true})
			r.UsePointer(test.device, .5)
			flick := func(distance float32) {
				t.Helper()
				h, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
				if !ok {
					t.Fatal("missing native drag handle")
				}
				x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
				delta := drawerPoint(distance, test.side)
				r.Press(ui.Point{X: x, Y: y}, 0)
				r.Advance(10 * time.Millisecond)
				r.MoveTo(ui.Point{X: x + delta.X, Y: y + delta.Y})
				r.Advance(10 * time.Millisecond)
				r.Release(ui.Point{X: x + delta.X, Y: y + delta.Y})
			}
			for _, next := range []int{1, 2, 1, 0} {
				distance := float32(32)
				if next > index.Get() {
					distance = -distance
				}
				flick(distance)
				if !open.Get() || index.Get() != next {
					t.Fatalf("short flick should move one stop toward %d: open=%v index=%d", next, open.Get(), index.Get())
				}
			}
			flick(32)
			if open.Get() || closed != 1 || !slices.Equal(snaps, []int{1, 2, 1, 0}) {
				t.Fatalf("outward flick at the smallest stop should close once: open=%v callbacks=%v closed=%d", open.Get(), snaps, closed)
			}
		})
	}
}

func TestDrawerSequentialSnapUsesDistanceAndHonorsDismissalPolicy(t *testing.T) {
	for _, test := range []struct {
		name      string
		initial   int
		distance  float32
		threshold float32
		protect   bool
		veto      bool
		want      int
		closed    bool
	}{
		{"long drag crosses multiple stops", 2, 265, 0, false, false, 0, false},
		{"between stops favors the more open stop", 2, 215, 0, false, false, 1, false},
		{"halfway tie stays open", 0, 60, 0, false, false, 0, false},
		{"past halfway closes", 0, 65, 0, false, false, 0, true},
		{"custom threshold", 0, 58, .4, false, false, 0, true},
		{"protected from swipe dismissal", 0, 90, 0, true, false, 0, false},
		{"vetoed long swipe returns to the current stop", 2, 355, 0, false, true, 2, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			open, index := ui.NewSignal(true), ui.NewSignal(test.initial)
			changed := 0
			attempted := 0
			r := ui.NewTesterWith(view(func() {
				Drawer(open, DrawerProps{Title: "Distance drawer", HandleOnly: true, HideClose: true,
					SnapPoints: []DrawerSnapPoint{{Size: 120}, {Size: 250}, {Size: 400}}, SnapToSequentialPoints: true,
					ActiveSnap: index, DismissThreshold: test.threshold, PreventSwipeDismiss: test.protect,
					OnBeforeDismiss: func(reason ModalDismissReason) bool {
						if reason != ModalDismissSwipe || !open.Get() {
							t.Fatalf("unexpected swipe proposal: reason=%v open=%v", reason, open.Get())
						}
						attempted++
						return !test.veto
					},
					OnSnapChange: func(int) { changed++ }}, nil)
			}), 640, 660, ui.TesterOptions{ReduceMotion: true})
			h, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
			if !ok {
				t.Fatal("missing native drag handle")
			}
			x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.Advance(300 * time.Millisecond)
			r.MoveTo(ui.Point{X: x, Y: y + test.distance})
			r.Advance(330 * time.Millisecond)
			r.Release(ui.Point{X: x, Y: y + test.distance})
			wantChanges := 0
			if test.initial != test.want {
				wantChanges = 1
			}
			if index.Get() != test.want || open.Get() != !test.closed || changed != wantChanges {
				t.Fatalf("distance resolved to open=%v index=%d callbacks=%d", open.Get(), index.Get(), changed)
			}
			wantAttempts := 0
			if test.closed || test.veto {
				wantAttempts = 1
			}
			if attempted != wantAttempts {
				t.Fatalf("swipe proposed %d closes, want %d", attempted, wantAttempts)
			}
			if open.Get() {
				h, _ = r.AccessByRole(ui.RoleSlider, "Resize drawer")
				if h.Value != fmt.Sprintf("Snap %d of 3", test.want+1) {
					t.Fatalf("accessibility did not update to the committed stop: %v", h.Value)
				}
			}
		})
	}
}
