package desktop

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTooltipMotionUsesObservedSideAndSourceDuration(t *testing.T) {
	backend := &tooltipGeometryBackend{
		anchor: ui.Rect{X: 30, Y: 100, W: 40, H: 20}, content: ui.Rect{X: 80, Y: 84, W: 160, H: 52}, known: true,
	}
	host := NewHostWithBackend(backend)
	open := true
	ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		err := TooltipWith(c, host, "hint", ui.Button(c, "Trigger"), TooltipProps{Open: &open, Side: TooltipLeft, Description: "Motion hint"}, func(child *ui.Context) {
			ui.Text(child, "Animated body")
		})
		if err != nil {
			t.Fatal(err)
		}
	}, 320, 160)
	child := ui.NewTester(backend.surfaces[0].view, 160, 52)
	child.Advance(45 * time.Millisecond)
	middle, midOK := child.Find("Animated body")
	child.Advance(125 * time.Millisecond)
	settled, settledOK := child.Find("Animated body")
	if !midOK || !settledOK || settled.X-middle.X < 3 || child.FramePending() {
		t.Fatalf("tooltip did not settle from the actual right-side attachment: mid=%+v settled=%+v", middle, settled)
	}

	native := &presenceBackend{}
	host = NewHostWithBackend(native)
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		err := Tooltip(c, host, "hint", ui.Button(c, "Trigger"), "Motion hint", TooltipProps{Open: &open})
		if err != nil {
			t.Fatal(err)
		}
	}, 320, 160)
	surface := native.surfaces[0]
	child = ui.NewTester(surface.view, 160, 52)
	child.Advance(200 * time.Millisecond)
	open = false
	parent.Frame()
	child.Frame()
	child.Advance(120 * time.Millisecond)
	if surface.closes != 0 || !host.IsPresent("hint") {
		t.Fatal("tooltip surface closed before the 150 ms source exit")
	}
	if _, found := child.AccessByRole(ui.RoleTooltip, "Motion hint"); found {
		t.Fatal("closing tooltip remained accessible")
	}
	child.Advance(50 * time.Millisecond)
	if surface.closes != 1 || host.IsPresent("hint") {
		t.Fatal("tooltip surface was not retired once the exit finished")
	}
}

func TestTooltipRestyleKeepsItsNativeWindowAndTriggerFocus(t *testing.T) {
	tokens := theme.Light()
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	options := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
	parent := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			anchor := ui.Button(c, "Save")
			err := TooltipWith(c, host, "tip", anchor, TooltipProps{Description: "Save changes"}, func(child *ui.Context) {
				display.Kbd(child, "S")
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}, 320, 160, options)
	parent.Key(0, ui.KeyTab)
	if len(backend.surfaces) != 1 {
		t.Fatal("keyboard did not open a tooltip")
	}
	surface := backend.surfaces[0]
	child := ui.NewTesterWith(surface.view, 90, 54, options)
	before, ok := child.Find("S")
	if !ok || before.H != 20 {
		t.Fatalf("expected the Vega keycap, got %+v", before)
	}
	tokens.Style, tokens.Radius = theme.StyleSera, 14
	parent.Frame()
	child.Frame()
	after, ok := child.Find("S")
	trigger, found := parent.AccessByRole(ui.RoleButton, "Save")
	if len(backend.surfaces) != 1 || surface.closes != 0 || surface.invalidates == 0 ||
		!ok || after.H != 22 || !found || trigger.Description != "Save changes" || !parent.Focused("Save") {
		t.Fatalf("live theme change lost the window, key style, description or parent keyboard focus: key=%+v trigger=%+v", after, trigger)
	}
	parent.Key(0, ui.KeyEscape)
	if host.IsOpen("tip") || !parent.Focused("Save") {
		t.Fatal("Escape lost the trigger or failed to close the restyled tooltip")
	}
}
