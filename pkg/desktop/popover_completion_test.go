package desktop

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPopoverCompletionWaitsForAnimationAndNativeClose(t *testing.T) {
	backend := &presenceBackend{}
	host := NewHostWithBackend(backend)
	open := ui.NewSignal(true)
	var events []string
	parent := ui.NewTester(func() {
		anchor := ui.Button("Open")
		err := Popover(host, "motion", anchor, open, PopoverProps{
			OnDismiss: func() { events = append(events, "dismiss") },
			OnOpenChangeComplete: func(shown bool) {
				if shown {
					events = append(events, "entered")
				} else {
					events = append(events, "closed")
				}
			},
		}, func() { ui.Text("Popup details") })
		if err != nil {
			t.Fatal(err)
		}
	}, 400, 240)
	surface := backend.surfaces[0]
	surface.deferClosed = true
	child := ui.NewTester(surface.view, 288, 200)
	child.Advance(50 * time.Millisecond)
	if len(events) != 0 {
		t.Fatalf("enter callback ran during motion: %v", events)
	}
	child.Advance(50 * time.Millisecond)
	child.Frame()
	if !slices.Equal(events, []string{"entered"}) || child.FrameRequested() {
		t.Fatalf("settled entrance did not notify once and go idle: %v", events)
	}

	surface.dismiss()
	parent.Frame()
	child.Frame()
	child.Advance(50 * time.Millisecond)
	open.Set(true)
	parent.Frame()
	child.Frame()
	child.Advance(100 * time.Millisecond)
	child.Frame()
	if !slices.Equal(events, []string{"entered", "entered"}) || surface.closes != 0 || len(backend.surfaces) != 1 {
		t.Fatalf("reversed exit reported a close or recreated the flyout: %v", events)
	}

	surface.dismiss()
	child.Frame()
	child.Advance(100 * time.Millisecond)
	child.Frame()
	if !slices.Equal(events, []string{"entered", "entered", "dismiss"}) || surface.closes != 1 || host.IsPresent("motion") {
		t.Fatalf("completed exit should start native close and report dismissal first: %v", events)
	}
	surface.onClosed()
	surface.onClosed()
	parent.Frame()
	if !slices.Equal(events, []string{"entered", "entered", "dismiss", "closed"}) || open.Get() {
		t.Fatalf("native close did not finish the logical transition once: %v, open=%v", events, open.Get())
	}
}

func TestPopoverCompletionIgnoresOldSurfacesAndAnchorRemoval(t *testing.T) {
	for _, platform := range []bool{false, true} {
		name := "reduced"
		if platform {
			name = "platform"
		}
		t.Run(name, func(t *testing.T) {
			backend := &presenceBackend{}
			host := NewHostWithBackend(backend)
			build := Popover
			if platform {
				build = NativePopover
			}
			visible, open := ui.NewSignal(true), ui.NewSignal(true)
			width := ui.NewSignal(280)
			var states []bool
			parent := ui.NewTesterWith(func() {

				ui.Show(visible, func() {
					anchor := ui.Button("Open")
					err := build(host, "instant", anchor, open, PopoverProps{
						Size: func() (int, int) { return width.Get(), 200 }, OnOpenChangeComplete: func(shown bool) { states = append(states, shown) },
					}, func() { ui.Text("First visible frame") })
					if err != nil {
						t.Fatal(err)
					}
				})
			}, 400, 240, ui.TesterOptions{ReduceMotion: !platform})
			first := backend.surfaces[0]
			if len(states) != 0 {
				t.Fatal("opening reported before a child was painted")
			}
			if platform {
				building := ui.NewSignal(false)
				child := ui.NewTester(func() {
					ui.Show(building, first.view)
				}, 280, 200)
				child.SetWindowHidden(true)
				building.Set(true)
				child.Frame()
				if len(states) != 0 {
					t.Fatal("a hidden fit-content build reported visible readiness")
				}
				child.SetWindowHidden(false)
				child.Frame()
			} else {
				ui.NewTester(first.view, 280, 200).Frame()
			}
			if !slices.Equal(states, []bool{true}) {
				t.Fatalf("first visible frame did not report readiness: %v", states)
			}
			first.deferClosed = true
			width.Set(320)
			parent.Frame()
			replacement := backend.surfaces[1]
			ui.NewTester(replacement.view, 320, 200).Frame()
			first.onClosed()
			if !slices.Equal(states, []bool{true}) || !open.Get() {
				t.Fatal("replacing the native window repeated the same logical entrance")
			}
			replacement.deferClosed = true
			host.Close("instant")
			parent.Frame()
			if len(states) != 1 || replacement.closes != 1 {
				t.Fatal("explicit close reported before the native window closed")
			}
			open.Set(true)
			parent.Frame()
			next := backend.surfaces[2]
			ui.NewTester(next.view, 320, 200).Frame()
			replacement.onClosed()
			if !open.Get() || !slices.Equal(states, []bool{true, true}) {
				t.Fatalf("late native notification reached the reopened popup: %v, open=%v", states, open.Get())
			}
			next.dismiss()
			if open.Get() || !slices.Equal(states, []bool{true, true, false}) {
				t.Fatalf("native dismissal did not report completion: %v, open=%v", states, open.Get())
			}
			open.Set(true)
			parent.Frame()
			last := backend.surfaces[3]
			ui.NewTester(last.view, 320, 200).Frame()
			last.deferClosed = true
			host.Close("instant")
			visible.Set(false)
			parent.Frame()
			last.onClosed()
			if open.Get() || !slices.Equal(states, []bool{true, true, false, true}) {
				t.Fatalf("unmount delivered an extra close notification: %v, open=%v", states, open.Get())
			}
		})
	}
}
