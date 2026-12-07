package overlay

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type toastGestureProbe struct {
	toastEntry
	gesture *toastGesture
}

func (p *toastGestureProbe) offset() ui.Point {
	return ui.Point{X: p.gesture.x.Peek(), Y: p.gesture.y.Peek()}
}

func (p *toastGestureProbe) swiping() bool { return p.gesture.dragging.Peek() }
func (p *toastGestureProbe) exited() bool  { return p.gesture.exit.Peek() != (ui.Point{}) }

func (p *toastGestureProbe) bind(root ui.Element, props ToasterProps, position ToastPosition) {
	if p.revision == nil {
		p.revision = ui.NewSignal(uint64(0))
	}
	view := &toastViewport{dragging: ui.NewSignal(false)}
	p.gesture = bindToastSwipe(root, &p.toastEntry, toastSwipeDirections(props, position), view, func(reason toastReason) { p.pending = reason })
	root.Style(s.X(p.gesture.x.Get), s.Y(p.gesture.y.Get))
}

func toastGestureTester(entry *toastGestureProbe, props *ToasterProps, position *ToastPosition, actions ...func()) *ui.Tester {
	return ui.NewTester(func() {
		root := ui.Box().Style(s.Position(s.Absolute), s.Left(100), s.Top(100), s.Width(200), s.Height(80)).Label("Swipe toast")
		entry.bind(root, *props, *position)
		root.Children(func() {
			ui.Button("Toast action").Style(s.Width(80), s.Height(30)).OnClick(func() {
				if len(actions) > 0 {
					actions[0]()
				}
			})
		})
	}, 600, 400)
}

func TestToastSwipeDistanceAndVelocityBoundaries(t *testing.T) {
	for _, test := range []struct {
		name     string
		distance float32
		elapsed  time.Duration
		dismiss  bool
	}{
		{"short slow", 44, time.Second, false},
		{"distance exactly 45", 45, time.Second, true},
		{"velocity exactly point11", 11, 100 * time.Millisecond, false},
		{"velocity above point11", 12, 100 * time.Millisecond, true},
		{"quick short flick", 10, 50 * time.Millisecond, true},
		{"press-and-release without waiting", 4, 0, true},
		{"axis dead zone", 1, 0, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
			props, position := ToasterProps{}, ToastBottomRight
			r := toastGestureTester(entry, &props, &position)
			r.Press(ui.Point{X: 220, Y: 150}, 0)
			// Press, move and the explicit Advance's final frame account for
			// 48ms on the MyGo tester clock before the release is delivered.
			if test.elapsed > 48*time.Millisecond {
				r.Advance(test.elapsed - 48*time.Millisecond)
			}
			r.MoveTo(ui.Point{X: 220 + test.distance, Y: 150})
			r.Release(ui.Point{X: 220 + test.distance, Y: 150})
			if got := entry.pending == toastDismiss; got != test.dismiss {
				t.Fatalf("dismiss=%v want=%v drag=%v", got, test.dismiss, entry.offset())
			}
			if !test.dismiss {
				r.Advance(400 * time.Millisecond)
				if entry.offset() != (ui.Point{}) || entry.swiping() || r.FrameRequested() {
					t.Fatalf("short swipe failed to settle: drag=%v swiping=%v pendingFrame=%v", entry.offset(), entry.swiping(), r.FrameRequested())
				}
			}
		})
	}
}

func TestToastSwipeDefaultDirectionsArePhysicalInLTRAndRTL(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, test := range []struct {
			position ToastPosition
			delta    ui.Point
		}{
			{ToastTopLeft, ui.Point{X: -60}},
			{ToastTopLeft, ui.Point{Y: -60}},
			{ToastTopCenter, ui.Point{Y: -60}},
			{ToastTopRight, ui.Point{X: 60}},
			{ToastTopRight, ui.Point{Y: -60}},
			{ToastBottomLeft, ui.Point{X: -60}},
			{ToastBottomLeft, ui.Point{Y: 60}},
			{ToastBottomCenter, ui.Point{Y: 60}},
			{ToastBottomRight, ui.Point{X: 60}},
			{ToastBottomRight, ui.Point{Y: 60}},
		} {
			t.Run(string(test.position)+"/"+map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction]+"/"+map[bool]string{true: "horizontal", false: "vertical"}[test.delta.X != 0], func(t *testing.T) {
				entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
				props, position := ToasterProps{}, test.position
				r := toastGestureTester(entry, &props, &position)
				r.SetDirection(direction)
				r.Press(ui.Point{X: 220, Y: 150}, 0)
				r.Advance(time.Second)
				r.MoveTo(ui.Point{X: 220 + test.delta.X, Y: 150 + test.delta.Y})
				if entry.offset() != test.delta {
					t.Fatalf("physical direction reversed: drag=%v want=%v", entry.offset(), test.delta)
				}
				r.Release(ui.Point{X: 220 + test.delta.X, Y: 150 + test.delta.Y})
				if entry.pending != toastDismiss {
					t.Fatal("default outward swipe did not dismiss")
				}
			})
		}
	}
}

func TestToastSwipeOppositeDirectionUsesSourceDampingAndResets(t *testing.T) {
	entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
	props, position := ToasterProps{}, ToastBottomRight
	r := toastGestureTester(entry, &props, &position)
	r.Press(ui.Point{X: 220, Y: 150}, 0)
	r.Advance(time.Second)
	r.MoveTo(ui.Point{X: 120, Y: 150})
	want := float32(-100) / 6.5
	if math.Abs(float64(entry.offset().X-want)) > .001 || entry.offset().Y != 0 {
		t.Fatalf("opposite swipe did not use source damping: got=%v wantX=%v", entry.offset(), want)
	}
	r.Release(ui.Point{X: 120, Y: 150})
	if entry.pending != toastNone {
		t.Fatal("slow damped reverse swipe dismissed")
	}
	r.Advance(200 * time.Millisecond)
	if entry.offset().X <= want || entry.offset().X >= 0 || !r.FrameRequested() {
		t.Fatalf("source400ms return did not interpolate: drag=%v pendingFrame=%v", entry.offset(), r.FrameRequested())
	}
	r.Advance(200 * time.Millisecond)
	if entry.offset() != (ui.Point{}) || r.FrameRequested() {
		t.Fatal("opposite swipe did not finish returning")
	}
}

func TestToastSwipeAxisLocksAtFirstMovement(t *testing.T) {
	entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
	props, position := ToasterProps{}, ToastBottomRight
	r := toastGestureTester(entry, &props, &position)
	r.Press(ui.Point{X: 220, Y: 150}, 0)
	r.MoveTo(ui.Point{X: 223, Y: 152})
	if entry.offset() != (ui.Point{X: 3}) {
		t.Fatalf("first movement did not lockX: drag=%v", entry.offset())
	}
	r.Advance(time.Second)
	r.MoveTo(ui.Point{X: 230, Y: 250})
	if entry.offset() != (ui.Point{X: 10}) {
		t.Fatalf("later dominantY changed locked axis: drag=%v", entry.offset())
	}
	r.Release(ui.Point{X: 230, Y: 250})
	if entry.pending != toastNone {
		t.Fatal("unlocked vertical delta incorrectly dismissed")
	}
}

func TestToastSwipeExplicitDirectionsAndEmptyDirections(t *testing.T) {
	for _, test := range []struct {
		name       string
		directions []ToastSwipeDirection
		delta      ui.Point
		want       ui.Point
	}{
		{"override", []ToastSwipeDirection{ToastSwipeLeft}, ui.Point{X: -60}, ui.Point{X: -60}},
		{"empty disables", []ToastSwipeDirection{}, ui.Point{X: 60}, ui.Point{}},
		{"vertical excludes horizontal", []ToastSwipeDirection{ToastSwipeTop}, ui.Point{X: 60}, ui.Point{}},
		{"center horizontal unavailable", nil, ui.Point{X: 60}, ui.Point{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
			props, position := ToasterProps{SwipeDirections: test.directions}, ToastBottomCenter
			r := toastGestureTester(entry, &props, &position)
			r.Press(ui.Point{X: 220, Y: 150}, 0)
			r.Advance(time.Second)
			r.MoveTo(ui.Point{X: 220 + test.delta.X, Y: 150 + test.delta.Y})
			if entry.offset() != test.want {
				t.Fatalf("directions drag=%v want=%v", entry.offset(), test.want)
			}
			r.Release(ui.Point{X: 220 + test.delta.X, Y: 150 + test.delta.Y})
			if (entry.pending == toastDismiss) != (test.want != (ui.Point{})) {
				t.Fatalf("directions dismissal=%v", entry.pending)
			}
		})
	}
}

func TestToastSwipeDoesNotStartOnNativeChildButton(t *testing.T) {
	entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
	props, position := ToasterProps{}, ToastBottomRight
	clicked := 0
	r := toastGestureTester(entry, &props, &position, func() { clicked++ })
	button, ok := r.Find("Toast action")
	if !ok {
		t.Fatal("missing action")
	}
	x, y := button.X+button.W/2, button.Y+button.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 300, Y: y})
	r.Release(ui.Point{X: x + 300, Y: y})
	if entry.offset() != (ui.Point{}) || entry.pending != toastNone || entry.swiping() || clicked != 0 {
		t.Fatalf("child button began toast swipe: drag=%v pending=%v swiping=%v clicks=%d", entry.offset(), entry.pending, entry.swiping(), clicked)
	}
	if err := r.Click("Toast action"); err != nil {
		t.Fatal(err)
	}
	if clicked != 1 || entry.pending != toastNone {
		t.Fatal("gesture registration suppressed native action click")
	}
}

func TestToastSwipeSelectableContentKeepsNativeTextSelection(t *testing.T) {
	entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
	var selection ui.Element
	r := ui.NewTester(func() {
		theme.Apply()
		root := ui.Box().Style(s.Position(s.Absolute), s.Left(100), s.Top(100), s.Width(200), s.Height(80))
		entry.bind(root, ToasterProps{}, ToastBottomRight)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		root.Children(func() {
			selection = ui.Column().Selectable().Children(func() { ui.Text("Selectable toast details").Style(s.Width(200), s.Height(30)) })
		})
	}, 600, 400)
	text, ok := r.Find("Selectable toast details")
	if !ok {
		t.Fatal("missing selectable custom content")
	}
	r.Press(ui.Point{X: text.X + 2, Y: text.Y + 10}, 0)
	r.MoveTo(ui.Point{X: text.X + 100, Y: text.Y + 10})
	r.Release(ui.Point{X: text.X + 100, Y: text.Y + 10})
	parts := selection.SelectedTexts()
	if len(parts) == 0 || entry.offset() != (ui.Point{}) || entry.pending != toastNone || entry.swiping() {
		t.Fatalf("toast stole native selection: selection=%v drag=%v pending=%v swiping=%v", parts, entry.offset(), entry.pending, entry.swiping())
	}
}

func TestToastSwipeSecondaryButtonDoesNotStart(t *testing.T) {
	entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
	props, position := ToasterProps{}, ToastBottomRight
	r := toastGestureTester(entry, &props, &position)
	r.PressButton(ui.Point{X: 220, Y: 150}, 1, 1)
	r.MoveTo(ui.Point{X: 500, Y: 150})
	r.ReleaseButton(ui.Point{X: 500, Y: 150}, 1)
	if entry.offset() != (ui.Point{}) || entry.pending != toastNone || entry.swiping() {
		t.Fatalf("secondary press swiped: drag=%v pending=%v swiping=%v", entry.offset(), entry.pending, entry.swiping())
	}
}

func TestToastSwipeLoadingAndNonDismissibleDoNotStart(t *testing.T) {
	disabled := false
	for _, test := range []struct {
		name  string
		entry toastEntry
	}{
		{"loading", toastEntry{model: ui.Toast{ID: "loading", Type: "loading"}}},
		{"non dismissible", toastEntry{model: ui.Toast{ID: "fixed"}, options: ToastOptions{Dismissible: &disabled}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			entry := &toastGestureProbe{toastEntry: test.entry}
			props, position := ToasterProps{}, ToastBottomRight
			r := toastGestureTester(entry, &props, &position)
			r.Press(ui.Point{X: 220, Y: 150}, 0)
			r.MoveTo(ui.Point{X: 500, Y: 150})
			r.Release(ui.Point{X: 500, Y: 150})
			if entry.offset() != (ui.Point{}) || entry.pending != toastNone || entry.swiping() {
				t.Fatalf("ineligible toast swiped: drag=%v pending=%v swiping=%v", entry.offset(), entry.pending, entry.swiping())
			}
		})
	}
}

func TestToastSwipeCancelAndWindowBlurNeverDismiss(t *testing.T) {
	for _, blur := range []bool{false, true} {
		t.Run(map[bool]string{false: "pointer cancel", true: "window blur"}[blur], func(t *testing.T) {
			entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
			props, position := ToasterProps{}, ToastBottomRight
			r := toastGestureTester(entry, &props, &position)
			r.Press(ui.Point{X: 220, Y: 150}, 0)
			r.Advance(100 * time.Millisecond)
			r.MoveTo(ui.Point{X: 320, Y: 150})
			if blur {
				r.SetFocused(false)
			} else {
				r.CancelPress()
			}
			if entry.pending != toastNone || entry.swiping() {
				t.Fatalf("canceled capture dismissed: pending=%v swiping=%v", entry.pending, entry.swiping())
			}
			r.Advance(400 * time.Millisecond)
			if entry.offset() != (ui.Point{}) || r.FrameRequested() {
				t.Fatal("canceled capture did not return to rest")
			}
		})
	}
}

func TestToastNativeFingerCancelRollsBackBothLayouts(t *testing.T) {
	for _, layout := range []ToastLayout{ToastLayoutBase, ToastLayoutSonner} {
		t.Run(map[ToastLayout]string{ToastLayoutBase: "base", ToastLayoutSonner: "sonner"}[layout], func(t *testing.T) {
			entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "touch"}, options: ToastOptions{Layout: layout}}}
			props, position := ToasterProps{}, ToastBottomRight
			r := toastGestureTester(entry, &props, &position)
			drag := func() {
				r.FingerDown(ui.Point{X: 220, Y: 150})
				r.Advance(100 * time.Millisecond)
				r.FingerMove(ui.Point{X: 320, Y: 150})
				if entry.offset().X < 45 || !entry.swiping() {
					t.Fatalf("native finger never crossed the dismissal distance: drag=%v swiping=%v", entry.offset(), entry.swiping())
				}
			}
			drag()
			r.FingerCancel()
			if entry.pending != toastNone || entry.exited() || entry.swiping() {
				t.Fatalf("system canceled the finger but the toast dismissed: pending=%v", entry.pending)
			}
			r.Advance(600 * time.Millisecond)
			if entry.offset() != (ui.Point{}) || r.FrameRequested() {
				t.Fatalf("canceled native swipe did not return to rest: drag=%v", entry.offset())
			}
			drag()
			r.FingerUp(ui.Point{X: 320, Y: 150})
			if entry.pending != toastDismiss || !entry.exited() {
				t.Fatal("a subsequent completed swipe did not dismiss")
			}
		})
	}
}

func TestToastSwipeUpdateCancelsOldCaptureUntilNextPress(t *testing.T) {
	entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
	props, position := ToasterProps{}, ToastBottomRight
	r := toastGestureTester(entry, &props, &position)
	r.Press(ui.Point{X: 220, Y: 150}, 0)
	r.MoveTo(ui.Point{X: 250, Y: 150})
	entry.revision.Update(func(version uint64) uint64 { return version + 1 })
	r.Frame()
	r.MoveTo(ui.Point{X: 400, Y: 150})
	r.Release(ui.Point{X: 400, Y: 150})
	if entry.offset() != (ui.Point{}) || entry.pending != toastNone || entry.swiping() {
		t.Fatal("old capture affected updated notification")
	}
	r.Press(ui.Point{X: 220, Y: 150}, 0)
	r.MoveTo(ui.Point{X: 280, Y: 150})
	r.Release(ui.Point{X: 280, Y: 150})
	if entry.pending != toastDismiss {
		t.Fatal("fresh press did not recover after update")
	}
}

func TestToastSwipeReducedMotionReturnIsImmediate(t *testing.T) {
	entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
	props, position := ToasterProps{}, ToastBottomRight
	r := toastGestureTester(entry, &props, &position)
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	r.Press(ui.Point{X: 220, Y: 150}, 0)
	r.Advance(time.Second)
	r.MoveTo(ui.Point{X: 250, Y: 150})
	r.Release(ui.Point{X: 250, Y: 150})
	if entry.offset() != (ui.Point{}) || entry.pending != toastNone || r.FrameRequested() {
		t.Fatalf("reduced return moved: drag=%v pending=%v frame=%v", entry.offset(), entry.pending, r.FrameRequested())
	}
}

func TestToastSwipeExitMovesOneToastWidthInPhysicalDirection(t *testing.T) {
	entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
	props, position := ToasterProps{}, ToastBottomLeft
	r := toastGestureTester(entry, &props, &position)
	r.Press(ui.Point{X: 220, Y: 150}, 0)
	r.Advance(time.Second)
	r.MoveTo(ui.Point{X: 160, Y: 150})
	r.Release(ui.Point{X: 160, Y: 150})
	if entry.offset() != (ui.Point{X: -60}) || entry.pending != toastDismiss {
		t.Fatalf("wrong swipe exit start: drag=%v pending=%v", entry.offset(), entry.pending)
	}
	if target := entry.gesture.exit.Peek(); target != (ui.Point{X: -260}) {
		t.Fatalf("wrong physical exit destination: %v", target)
	}
}

func TestToastSwipeUnmountClearsModelGesture(t *testing.T) {
	entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
	mounted := ui.NewSignal(true)
	r := ui.NewTester(func() {
		ui.Show(mounted, func() {
			root := ui.Box().Style(s.Position(s.Absolute), s.Left(100), s.Top(100), s.Width(200), s.Height(80))
			entry.bind(root, ToasterProps{}, ToastBottomRight)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		})
	}, 600, 400)
	r.Press(ui.Point{X: 220, Y: 150}, 0)
	r.MoveTo(ui.Point{X: 250, Y: 150})
	mounted.Set(false)
	r.Frame()
	if entry.swiping() || entry.pending != toastNone || r.FrameRequested() {
		t.Fatalf("unmount left captured model state: drag=%v swiping=%v pending=%v", entry.offset(), entry.swiping(), entry.pending)
	}
}

func TestToastSwipeRendererDismissalCallbacksAndExitGeometry(t *testing.T) {
	state := &ToasterState{}
	closed, dismissed := 0, 0
	fill := s.RGB(211, 49, 127)
	state.Show(ui.Toast{ID: "swipe", Title: "Swiped notification", Timeout: -1, OnClose: func() { closed++ }}, ToastOptions{
		OnDismiss: func(ui.Toast) { dismissed++ }, Unstyled: true,
		Content: func() { ui.Box().Style(s.Width(s.Fill), s.Height(50), s.Background(fill)) },
	})
	r := ui.NewTester(func() {
		theme.Apply()
		ToasterWith(ToasterProps{State: state, Position: ToastBottomLeft})
	}, 800, 500)
	r.Advance(500 * time.Millisecond)
	before := baseMotionPixels(r, fill)
	if before.Empty() {
		t.Fatal("renderer did not paint the application notification")
	}
	x, y := float32((before.Min.X+before.Max.X)/2), float32((before.Min.Y+before.Max.Y)/2)
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(time.Second)
	r.MoveTo(ui.Point{X: x - 60, Y: y})
	r.Release(ui.Point{X: x - 60, Y: y})
	if closed != 1 || dismissed != 1 || len(state.Toasts()) != 0 {
		t.Fatalf("renderer failed to accept swipe once: close=%d dismiss=%d live=%v", closed, dismissed, state.Toasts())
	}
	r.Advance(201 * time.Millisecond)
	if drawn := baseMotionPixels(r, fill); !drawn.Empty() || closed != 1 || dismissed != 1 {
		t.Fatalf("renderer did not finish dismissal once: bounds=%v close=%d dismiss=%d", drawn, closed, dismissed)
	}
}

func TestToastSwipeDistanceThresholdCapturesOutsideAndDismisses(t *testing.T) {
	entry := &toastGestureProbe{toastEntry: toastEntry{model: ui.Toast{ID: "swipe"}}}
	props, position := ToasterProps{}, ToastBottomRight
	r := toastGestureTester(entry, &props, &position)
	r.Press(ui.Point{X: 220, Y: 150}, 0)
	r.Advance(time.Second)
	r.MoveTo(ui.Point{X: 420, Y: 150})
	if entry.offset() != (ui.Point{X: 200}) || !entry.swiping() {
		t.Fatalf("native capture did not move outside root: drag=%v swiping=%v", entry.offset(), entry.swiping())
	}
	r.Release(ui.Point{X: 420, Y: 150})
	if entry.pending != toastDismiss || entry.swiping() {
		t.Fatalf("completed swipe not dismissed: pending=%v swiping=%v", entry.pending, entry.swiping())
	}
}
