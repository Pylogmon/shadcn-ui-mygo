package desktop

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestDesktopMenuAndSelectLeaveParentFocusOnNativeDismiss(t *testing.T) {
	for _, kind := range []string{"dropdown", "select"} {
		t.Run(kind, func(t *testing.T) {
			for _, motion := range []string{"immediate", "animated"} {
				t.Run(motion, func(t *testing.T) {
					backend := &presenceBackend{}
					host := NewHostWithBackend(backend)
					var trigger ui.Element
					opts := ui.TesterOptions{ReduceMotion: motion == "immediate"}
					parent := ui.NewTesterWith(func() {
						theme.Apply()
						var err error
						if kind == "dropdown" {
							trigger = control.Button("Trigger", control.ButtonProps{})
							err = DropdownMenu(host, "popup", trigger, ui.NewSignal(false), &MenuState{}, MenuProps{Items: []overlay.MenuItem{{Key: "one", Label: "One"}}})
						} else {
							trigger, err = Select(host, "popup", ui.NewSignal("one"), control.SelectProps{Label: "Trigger", Options: []control.Option{{Value: "one", Label: "One"}}})
						}
						if err != nil {
							t.Fatal(err)
						}
						control.Button("Other control", control.ButtonProps{})
					}, 320, 180, opts)
					if err := parent.Click("Trigger"); err != nil {
						t.Fatal(err)
					}
					if len(backend.surfaces) != 1 || trigger.FocusVisible() {
						t.Fatal("pointer did not open the popup without a trigger focus ring")
					}
					surface := backend.surfaces[0]
					child := ui.NewTesterWith(surface.view, 260, 180, opts)
					child.Advance(200 * time.Millisecond)
					if err := parent.Click("Other control"); err != nil {
						t.Fatal(err)
					}
					surface.dismiss()
					child.Advance(200 * time.Millisecond)
					parent.Advance(200 * time.Millisecond)
					if host.IsPresent("popup") || trigger.FocusVisible() || !parent.Focused("Other control") {
						t.Fatal("outside dismissal stole pointer focus or painted a ring on the trigger")
					}
					parent.Key(ui.Shift, ui.KeyTab)
					parent.Key(0, ui.KeyDown)
					if len(backend.surfaces) != 2 || !host.IsOpen("popup") {
						t.Fatal("keyboard did not reopen the popup")
					}
					child = ui.NewTesterWith(backend.surfaces[1].view, 260, 180, opts)
					child.Advance(200 * time.Millisecond)
					child.Key(0, ui.KeyEscape)
					parent.Frame()
					child.Advance(200 * time.Millisecond)
					parent.Advance(200 * time.Millisecond)
					if host.IsPresent("popup") || !trigger.FocusVisible() {
						t.Fatal("Escape did not close the popup and return visible keyboard focus")
					}
				})
			}
		})
	}
}
