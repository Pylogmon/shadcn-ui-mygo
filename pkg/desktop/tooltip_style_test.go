package desktop

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTooltipMotionUsesObservedSideAndSourceDuration(t *testing.T) {
	backend := &tooltipGeometryBackend{
		anchor: ui.Rect{X: 30, Y: 100, W: 40, H: 20}, content: ui.Rect{X: 80, Y: 84, W: 160, H: 52}, known: true,
	}
	host := NewHostWithBackend(backend)
	open := ui.NewSignal(true)
	ui.NewTester(func() {
		theme.Apply()
		err := TooltipWith(host, "hint", ui.Button("Trigger"), TooltipProps{Open: open, Side: TooltipLeft, Description: "Motion hint"}, func() {
			ui.Text("Animated body")
		})
		if err != nil {
			t.Fatal(err)
		}
	}, 320, 160)
	child := ui.NewTester(backend.surfaces[0].view, 160, 52)
	child.Advance(13 * time.Millisecond)
	middle, midOK := child.Find("Animated body")
	child.Advance(125 * time.Millisecond)
	settled, settledOK := child.Find("Animated body")
	if !midOK || !settledOK || settled.X-middle.X < 3 || child.FrameRequested() {
		t.Fatalf("tooltip did not settle from the actual right-side attachment: mid=%+v settled=%+v", middle, settled)
	}

	native := &presenceBackend{}
	host = NewHostWithBackend(native)
	parent := ui.NewTester(func() {
		theme.Apply()
		err := Tooltip(host, "hint", ui.Button("Trigger"), "Motion hint", TooltipProps{Open: open})
		if err != nil {
			t.Fatal(err)
		}
	}, 320, 160)
	surface := native.surfaces[0]
	child = ui.NewTester(surface.view, 160, 52)
	child.Advance(200 * time.Millisecond)
	open.Set(false)
	parent.Frame()
	child.Frame()
	child.Advance(85 * time.Millisecond)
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
	appearance := ui.NewSignal(theme.StyleVega)
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	options := ui.TesterOptions{ReduceMotion: true}
	parent := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			tokens := theme.Light()
			tokens.Style = appearance.Get()
			if tokens.Style == theme.StyleSera {
				tokens.Radius = 14
			}
			return tokens
		}).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			anchor := ui.Button("Save")
			err := TooltipWith(host, "tip", anchor, TooltipProps{Description: "Save changes"}, func() {
				display.Kbd("S")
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
	appearance.Set(theme.StyleSera)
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
