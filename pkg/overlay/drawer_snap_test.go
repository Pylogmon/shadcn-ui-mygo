package overlay

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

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
			open, index := true, 2
			var snaps []int
			closed := 0
			r := ui.NewTesterWith(view(func(c *ui.Context) {
				Drawer(c, &open, DrawerProps{Title: "Sequential drawer", Side: test.side, HandleOnly: true, HideClose: true,
					SnapPoints: []DrawerSnapPoint{{Size: 120}, {Size: 250}, {Size: 400}}, SnapToSequentialPoints: true,
					ActiveSnap: &index, OnSnapChange: func(i int) { snaps = append(snaps, i) },
					OnOpenChange: func(value bool) {
						if !value {
							closed++
						}
					}}, nil)
			}), 640, 660, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r.UsePointer(test.device, .5)
			flick := func(distance float32) {
				t.Helper()
				h, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
				if !ok {
					t.Fatal("missing native drag handle")
				}
				x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
				delta := drawerPoint(distance, test.side)
				r.Press(x, y)
				r.Advance(10 * time.Millisecond)
				r.Move(x+delta.X, y+delta.Y)
				r.Advance(10 * time.Millisecond)
				r.Release(x+delta.X, y+delta.Y)
			}
			for _, next := range []int{1, 2, 1, 0} {
				distance := float32(32)
				if next > index {
					distance = -distance
				}
				flick(distance)
				if !open || index != next {
					t.Fatalf("short flick should move one stop toward %d: open=%v index=%d", next, open, index)
				}
			}
			flick(32)
			if open || closed != 1 || !slices.Equal(snaps, []int{1, 2, 1, 0}) {
				t.Fatalf("outward flick at the smallest stop should close once: open=%v callbacks=%v closed=%d", open, snaps, closed)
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
			open, index := true, test.initial
			changed := 0
			attempted := 0
			r := ui.NewTesterWith(view(func(c *ui.Context) {
				Drawer(c, &open, DrawerProps{Title: "Distance drawer", HandleOnly: true, HideClose: true,
					SnapPoints: []DrawerSnapPoint{{Size: 120}, {Size: 250}, {Size: 400}}, SnapToSequentialPoints: true,
					ActiveSnap: &index, DismissThreshold: test.threshold, PreventSwipeDismiss: test.protect,
					OnBeforeDismiss: func(reason ModalDismissReason) bool {
						if reason != ModalDismissSwipe || !open {
							t.Fatalf("unexpected swipe proposal: reason=%v open=%v", reason, open)
						}
						attempted++
						return !test.veto
					},
					OnSnapChange: func(int) { changed++ }}, nil)
			}), 640, 660, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			h, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
			if !ok {
				t.Fatal("missing native drag handle")
			}
			x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
			r.Press(x, y)
			r.Advance(300 * time.Millisecond)
			r.Move(x, y+test.distance)
			r.Advance(330 * time.Millisecond)
			r.Release(x, y+test.distance)
			wantChanges := 0
			if test.initial != test.want {
				wantChanges = 1
			}
			if index != test.want || open != !test.closed || changed != wantChanges {
				t.Fatalf("distance resolved to open=%v index=%d callbacks=%d", open, index, changed)
			}
			wantAttempts := 0
			if test.closed || test.veto {
				wantAttempts = 1
			}
			if attempted != wantAttempts {
				t.Fatalf("swipe proposed %d closes, want %d", attempted, wantAttempts)
			}
			if open {
				h, _ = r.AccessByRole(ui.RoleSlider, "Resize drawer")
				if h.Value != fmt.Sprintf("Snap %d of 3", test.want+1) {
					t.Fatalf("accessibility did not update to the committed stop: %v", h.Value)
				}
			}
		})
	}
}
