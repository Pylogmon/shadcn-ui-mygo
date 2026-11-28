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
	open := true
	var events []string
	parent := ui.NewTester(func(c *ui.Context) {
		anchor := ui.Button(c, "Open")
		err := Popover(c, host, "motion", anchor, &open, PopoverProps{
			OnDismiss: func() { events = append(events, "dismiss") },
			OnOpenChangeComplete: func(shown bool) {
				if shown {
					events = append(events, "entered")
				} else {
					events = append(events, "closed")
				}
			},
		}, func(child *ui.Context) { ui.Text(child, "Popup details") })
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
	if !slices.Equal(events, []string{"entered"}) || child.FramePending() {
		t.Fatalf("settled entrance did not notify once and go idle: %v", events)
	}

	surface.dismiss()
	parent.Frame()
	child.Frame()
	child.Advance(50 * time.Millisecond)
	open = true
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
	if !slices.Equal(events, []string{"entered", "entered", "dismiss", "closed"}) || open {
		t.Fatalf("native close did not finish the logical transition once: %v, open=%v", events, open)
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
			visible, open := true, true
			width := 280
			var states []bool
			parent := ui.NewTesterWith(func(c *ui.Context) {
				host.BeginFrame()
				defer host.EndFrame()
				if !visible {
					return
				}
				anchor := ui.Button(c, "Open")
				err := build(c, host, "instant", anchor, &open, PopoverProps{
					Width: width, OnOpenChangeComplete: func(shown bool) { states = append(states, shown) },
				}, func(child *ui.Context) { ui.Text(child, "First visible frame") })
				if err != nil {
					t.Fatal(err)
				}
			}, 400, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: !platform}})
			first := backend.surfaces[0]
			if len(states) != 0 {
				t.Fatal("opening reported before a child was painted")
			}
			if platform {
				building := false
				child := ui.NewTester(func(c *ui.Context) {
					if building {
						first.view(c)
					}
				}, 280, 200)
				child.SetWindowHidden(true)
				building = true
				child.Frame()
				if len(states) != 0 {
					t.Fatal("a hidden fit-content build reported visible readiness")
				}
				child.SetWindowHidden(false)
				child.Frame()
			} else {
				ui.NewTester(first.view, 280, 200)
			}
			if !slices.Equal(states, []bool{true}) {
				t.Fatalf("first visible frame did not report readiness: %v", states)
			}
			first.deferClosed = true
			width = 320
			parent.Frame()
			replacement := backend.surfaces[1]
			ui.NewTester(replacement.view, 320, 200)
			first.onClosed()
			if !slices.Equal(states, []bool{true}) || !open {
				t.Fatal("replacing the native window repeated the same logical entrance")
			}
			replacement.deferClosed = true
			host.Close("instant")
			parent.Frame()
			if len(states) != 1 || replacement.closes != 1 {
				t.Fatal("explicit close reported before the native window closed")
			}
			open = true
			parent.Frame()
			next := backend.surfaces[2]
			ui.NewTester(next.view, 320, 200)
			replacement.onClosed()
			if !open || !slices.Equal(states, []bool{true, true}) {
				t.Fatalf("late native notification reached the reopened popup: %v, open=%v", states, open)
			}
			next.dismiss()
			if open || !slices.Equal(states, []bool{true, true, false}) {
				t.Fatalf("native dismissal did not report completion: %v, open=%v", states, open)
			}
			open = true
			parent.Frame()
			last := backend.surfaces[3]
			ui.NewTester(last.view, 320, 200)
			last.deferClosed = true
			host.Close("instant")
			visible = false
			parent.Frame()
			last.onClosed()
			if open || !slices.Equal(states, []bool{true, true, false, true}) {
				t.Fatalf("unmount delivered an extra close notification: %v, open=%v", states, open)
			}
		})
	}
}
