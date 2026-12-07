package overlay

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInWindowPopoverModal(t *testing.T) {
	var open *ui.Signal[bool] = ui.NewSignal(false)
	var allowOutside bool
	var backgroundClicks, backgroundShortcuts int
	var requests []PopoverChangeReason
	var scroll ui.ScrollState = *ui.NewScrollState()
	var returnFocus ui.Element
	r := ui.NewTesterWith(view(func() {
		// TODO(mygo 1.0): this handler changes backgroundShortcuts, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() {
			backgroundShortcuts++
		})
		ui.ScrollView().Style(s.Position(s.Absolute), s.Left(12), s.Top(210), s.Width(380), s.Height(150)).TrackScroll(&scroll).Children(func() {
			// TODO(mygo 1.0): this handler changes backgroundClicks, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			ui.Button("Background").Style(s.Width(120), s.Height(32)).OnClick(func() {
				backgroundClicks++
			})
			ui.Box().Style(s.Height(600))
		})
		trigger := ui.Button("Open popup")
		InWindowPopover(trigger, open, PopoverProps{ConfigurePanel: func(panel ui.Element) { panel.Label("Settings") },
			Mode:        PopoverModal,
			ReturnFocus: &returnFocus,
			OnOpenChange: func(next bool, reason PopoverChangeReason) bool {
				if !next {
					requests = append(requests, reason)
				}
				return allowOutside || reason != PopoverOutsidePress
			},
		}, func() {
			ui.Button("First action")
			InWindowPopoverClose(ui.Button("Close popup"))
		})
		ui.Button("Return target").Style(s.Position(s.Absolute), s.Left(370), s.Top(24)).Ref(&returnFocus)
		ui.Button("Outside target").Style(s.Position(s.Absolute), s.Left(368), s.Top(164))
	}), 480, 400, ui.TesterOptions{ReduceMotion: true})
	trigger, ok := r.Find("Open popup")
	if !ok {
		t.Fatal("missing native trigger before opening")
	}
	if err := r.Click("Open popup"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() || !r.Focused("First action") {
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
	r.ClickAt(ui.Point{X: 70, Y: 225})
	if !open.Get() || !slices.Equal(requests, []PopoverChangeReason{PopoverOutsidePress}) {
		t.Fatalf("outside veto: open=%t requests=%v", open.Get(), requests)
	}
	r.Scroll(ui.Point{X: 330, Y: 300}, 0, 85)
	if backgroundClicks != 0 || scroll.Y() != 0 {
		t.Fatalf("background received clicks=%d scroll=%v", backgroundClicks, scroll.Y())
	}
	r.Key(0, ui.KeyEscape)
	if open.Get() || !r.Focused("Return target") || !slices.Equal(requests, []PopoverChangeReason{PopoverOutsidePress, PopoverEscape}) {
		t.Fatalf("Escape: open=%t return target focused=%t requests=%v", open.Get(), r.Focused("Return target"), requests)
	}
	if err := r.Click("Open popup"); err != nil {
		t.Fatal(err)
	}
	r.ClickAt(ui.Point{X: trigger.X + trigger.W/2, Y: trigger.Y + trigger.H/2})
	if open.Get() || requests[len(requests)-1] != PopoverTriggerPress {
		t.Fatalf("the backdrop intercepted the trigger: open=%t requests=%v", open.Get(), requests)
	}
	if err := r.Click("Open popup"); err != nil {
		t.Fatal(err)
	}
	allowOutside = true
	r.ClickAt(ui.Point{X: 416, Y: 180})
	if open.Get() || !r.Focused("Return target") || requests[len(requests)-1] != PopoverOutsidePress {
		t.Fatalf("accepted outside press: open=%t return target focused=%t requests=%v", open.Get(), r.Focused("Return target"), requests)
	}
}

func TestInWindowPopoverModalWithoutClosePartLeavesFocusUntrapped(t *testing.T) {
	for _, mode := range []PopoverMode{PopoverModal, PopoverTrapFocus} {
		var open *ui.Signal[bool] = ui.NewSignal(false)
		r := ui.NewTesterWith(view(func() {
			trigger := ui.Button("Open popup")
			InWindowPopover(trigger, open, PopoverProps{Mode: mode}, func() {
				ui.Button("Popup action")
			})
			ui.Button("Next")
		}), 440, 360, ui.TesterOptions{ReduceMotion: true})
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
		if !r.Focused("Next") || !open.Get() {
			t.Fatalf("mode %d trapped focus without a close control", mode)
		}
	}
}
