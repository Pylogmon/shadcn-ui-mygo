package overlay

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestInWindowTooltipHoverOnlyKeepsDescriptionWithoutFocusOpening(t *testing.T) {
	hoverOnly := true
	r := ui.NewTester(view(func(c *ui.Context) {
		anchor := ui.Button(c, "Trigger")
		InWindowTooltip(c, anchor, "Helpful hint", TooltipProps{HoverOnly: hoverOnly})
	}), 600, 300)
	r.Key(0, ui.KeyTab)
	r.Advance(time.Second)
	trigger, ok := r.AccessByRole(ui.RoleButton, "Trigger")
	if !ok || !trigger.Focused || trigger.Description != "Helpful hint" || r.HasText("Helpful hint") {
		t.Fatalf("focus-only trigger lost its description or opened a tooltip: %+v", trigger)
	}
	r.Move(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	r.Advance(time.Second)
	if !r.HasText("Helpful hint") {
		t.Fatal("hover did not open the tooltip")
	}
	r.Move(580, 280)
	r.Advance(time.Second)
	if r.HasText("Helpful hint") || !r.Focused("Trigger") {
		t.Fatal("focus retained the tooltip after the pointer left")
	}
	hoverOnly = false
	r.Frame()
	r.Advance(time.Second)
	if !r.HasText("Helpful hint") || !r.Focused("Trigger") {
		t.Fatal("default keyboard tooltip behavior was not restored")
	}
}

func TestInWindowTooltipUsesSharedInverseBubble(t *testing.T) {
	tokens := theme.Light()
	tokens.Radius = 14
	tokens.Foreground, tokens.Primary = ui.RGB(20, 60, 100), ui.RGB(200, 0, 0)
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			anchor := ui.Button(c, "Trigger").Absolute().Left(50).Top(50)
			InWindowTooltip(c, anchor, "Helpful hint", TooltipProps{}).Role(ui.RoleGroup).Label("Bubble")
		})
	}, 320, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Key(0, ui.KeyTab)
	r.Advance(time.Second)
	bounds := dialogBounds(t, r, ui.RoleGroup, "Bubble")
	vegaImage := r.Image()
	vegaCorner := vegaImage.RGBAAt(int(bounds.X), int(bounds.Y))
	vegaCenter := vegaImage.RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y+2))
	tokens.Style = theme.StyleLyra
	r.Frame()
	bounds = dialogBounds(t, r, ui.RoleGroup, "Bubble")
	lyraCorner := r.Image().RGBAAt(int(bounds.X), int(bounds.Y))
	if vegaCenter.R != 20 || vegaCenter.B != 100 || vegaCorner == lyraCorner ||
		lyraCorner.R != 20 || lyraCorner.B != 100 || !r.Focused("Trigger") {
		t.Fatalf("window tooltip did not preserve inverse color and focus across corners: Vega %v %v, Lyra %v", vegaCorner, vegaCenter, lyraCorner)
	}
}

func TestInWindowTooltipRespectsTouchOnlyPreferencesAndKeepsKeyboard(t *testing.T) {
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		anchor := ui.Button(c, "Share")
		InWindowTooltip(c, anchor, "Share details", TooltipProps{})
	}), 400, 220, ui.TesterOptions{Preferences: ui.Preferences{NoHover: true, NoAnyHover: true, Pointer: ui.PointerCoarse}})
	trigger, ok := r.AccessByRole(ui.RoleButton, "Share")
	if !ok || trigger.Description != "Share details" {
		t.Fatalf("missing accessible description: %+v", trigger)
	}
	r.Move(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	r.Advance(time.Second)
	if r.HasText("Share details") {
		t.Fatal("pointer hover opened a tooltip on a device without hover")
	}
	r.Key(0, ui.KeyTab)
	r.Advance(time.Second)
	if !r.HasText("Share details") || !r.Focused("Share") {
		t.Fatal("keyboard focus did not open the tooltip")
	}
}
