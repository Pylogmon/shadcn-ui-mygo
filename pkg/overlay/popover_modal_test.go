package overlay

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInWindowPopoverModalModes(t *testing.T) {
	for _, tc := range []struct {
		name             string
		mode             PopoverMode
		backgroundUsable bool
	}{
		{name: "modal", mode: PopoverModal},
		{name: "focus only", mode: PopoverTrapFocus, backgroundUsable: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var open bool
			var allowOutside bool
			var backgroundClicks, backgroundShortcuts int
			var requests []PopoverChangeReason
			var scroll ui.ScrollState
			var returnFocus ui.Handle
			r := ui.NewTesterWith(view(func(c *ui.Context) {
				if c.Shortcut(ui.Ctrl, ui.KeyK) {
					backgroundShortcuts++
				}
				ui.Scroll(c).Absolute().Left(12).Top(210).Size(380, 150).TrackScroll(&scroll).Children(func() {
					if ui.Button(c, "Background").Size(120, 32).Clicked() {
						backgroundClicks++
					}
					ui.Box(c).Height(600)
				})
				trigger := ui.Button(c, "Open popup")
				InWindowPopover(c, trigger, &open, PopoverProps{
					Mode:        tc.mode,
					ReturnFocus: &returnFocus,
					OnOpenChange: func(next bool, reason PopoverChangeReason) bool {
						if !next {
							requests = append(requests, reason)
						}
						return allowOutside || reason != PopoverOutsidePress
					},
				}, func() {
					ui.Button(c, "First action")
					InWindowPopoverClose(c, ui.Button(c, "Close popup"))
				}).Label("Settings")
				ui.Button(c, "Return target").Absolute().Left(370).Top(24).Bind(&returnFocus)
				ui.Button(c, "Outside target").Absolute().Left(368).Top(164)
			}), 480, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if err := r.Click("Open popup"); err != nil {
				t.Fatal(err)
			}
			if !open || !r.Focused("First action") {
				t.Fatal("opening did not focus the first popup control")
			}
			if _, ok := r.AccessByRole(ui.RoleButton, "Background"); ok {
				t.Fatal("background action remained in the accessibility tree")
			}
			if _, ok := r.AccessByRole(ui.RoleButton, "Close popup"); !ok {
				t.Fatal("close control was absent from the accessibility tree")
			}
			for _, step := range []struct {
				mods ui.Modifiers
				want string
			}{{0, "Close popup"}, {0, "First action"}, {ui.Shift, "Close popup"}} {
				r.Key(step.mods, ui.KeyTab)
				if !r.Focused(step.want) {
					t.Fatalf("Tab did not stay inside the popup, wanted %q", step.want)
				}
			}
			r.Key(ui.Ctrl, ui.KeyK)
			if backgroundShortcuts != 0 {
				t.Fatal("keyboard shortcut reached the background")
			}
			r.ClickAt(70, 225)
			if !open || !slices.Equal(requests, []PopoverChangeReason{PopoverOutsidePress}) {
				t.Fatalf("outside veto: open=%t requests=%v", open, requests)
			}
			r.Scroll(330, 300, 0, 85)
			if (backgroundClicks == 1) != tc.backgroundUsable || (scroll.Y > 0) != tc.backgroundUsable {
				t.Fatalf("background received clicks=%d scroll=%v", backgroundClicks, scroll.Y)
			}
			r.Key(0, ui.KeyEscape)
			if open || !r.Focused("Return target") || !slices.Equal(requests, []PopoverChangeReason{PopoverOutsidePress, PopoverEscape}) {
				t.Fatalf("Escape: open=%t return target focused=%t requests=%v", open, r.Focused("Return target"), requests)
			}
			if err := r.Click("Open popup"); err != nil {
				t.Fatal(err)
			}
			if err := r.Click("Open popup"); err != nil {
				t.Fatal(err)
			}
			if open || requests[len(requests)-1] != PopoverTriggerPress {
				t.Fatalf("the backdrop intercepted the trigger: open=%t requests=%v", open, requests)
			}
			if err := r.Click("Open popup"); err != nil {
				t.Fatal(err)
			}
			allowOutside = true
			r.ClickAt(416, 180)
			wantFocus := "Return target"
			if tc.backgroundUsable {
				wantFocus = "Outside target"
			}
			if open || !r.Focused(wantFocus) || requests[len(requests)-1] != PopoverOutsidePress {
				t.Fatalf("accepted outside press: open=%t wanted focus=%q requests=%v", open, wantFocus, requests)
			}
		})
	}
}

func TestInWindowPopoverModalWithoutClosePartLeavesFocusUntrapped(t *testing.T) {
	for _, mode := range []PopoverMode{PopoverModal, PopoverTrapFocus} {
		var open bool
		r := ui.NewTesterWith(view(func(c *ui.Context) {
			trigger := ui.Button(c, "Open popup")
			InWindowPopover(c, trigger, &open, PopoverProps{Mode: mode}, func() {
				ui.Button(c, "Popup action")
			})
			ui.Button(c, "Next")
		}), 440, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		if err := r.Click("Open popup"); err != nil {
			t.Fatal(err)
		}
		if !r.Focused("Open popup") {
			t.Fatalf("mode %d moved focus without a close control", mode)
		}
		r.Key(0, ui.KeyTab)
		if !r.Focused("Popup action") {
			t.Fatalf("mode %d lost the popup's place after its anchor", mode)
		}
		r.Key(0, ui.KeyTab)
		if !r.Focused("Next") || !open {
			t.Fatalf("mode %d trapped focus without a close control", mode)
		}
	}
}
