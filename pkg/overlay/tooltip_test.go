package overlay

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestInWindowTooltipHoverOnlyKeepsDescriptionWithoutFocusOpening(t *testing.T) {
	hoverOnly := ui.NewSignal(true)
	r := ui.NewTester(view(func() {
		anchor := ui.Button("Trigger")
		InWindowTooltip(anchor, "Helpful hint", TooltipProps{HoverOnlySource: hoverOnly.Get})
	}), 600, 300)
	r.Key(0, ui.KeyTab)
	r.Advance(time.Second)
	trigger, ok := r.AccessByRole(ui.RoleButton, "Trigger")
	if !ok || !trigger.Focused || trigger.Description != "Helpful hint" || r.HasText("Helpful hint") {
		t.Fatalf("focus-only trigger lost its description or opened a tooltip: %+v", trigger)
	}
	r.MoveTo(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
	r.Advance(time.Second)
	if !r.HasText("Helpful hint") {
		t.Fatal("hover did not open the tooltip")
	}
	if _, ok := r.AccessByRole(ui.RoleTooltip, "Helpful hint"); !ok {
		t.Fatal("the tooltip has no accessible name")
	}
	r.MoveTo(ui.Point{X: 580, Y: 280})
	r.Advance(time.Second)
	if r.HasText("Helpful hint") || !r.Focused("Trigger") {
		t.Fatal("focus retained the tooltip after the pointer left")
	}
	hoverOnly.Set(false)
	r.Frame()
	r.Advance(time.Second)
	if !r.HasText("Helpful hint") || !r.Focused("Trigger") {
		t.Fatal("default keyboard tooltip behavior was not restored")
	}
}

func TestInWindowTooltipUsesSharedInverseBubble(t *testing.T) {
	initial := *theme.Light()
	initial.Radius = 14
	initial.Foreground, initial.Primary = s.RGB(20, 60, 100), s.RGB(200, 0, 0)
	tokens := ui.NewSignal(initial)
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens { value := tokens.Get(); return &value }).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			anchor := ui.Button("Trigger").Style(s.Position(s.Absolute), s.Left(50), s.Top(50))
			InWindowTooltip(anchor, "Helpful hint", TooltipProps{ConfigurePanel: func(panel ui.Element) { panel.Role(ui.RoleGroup).Label("Bubble") }})
		})
	}, 320, 180, ui.TesterOptions{ReduceMotion: true})
	r.Key(0, ui.KeyTab)
	r.Advance(time.Second)
	bounds := dialogBounds(t, r, ui.RoleGroup, "Bubble")
	vegaImage := r.Image()
	// The anchor's native font metrics can put the bubble between pixels.
	corner := func(b ui.Rect) (int, int) {
		return int(math.Round(float64(b.X))), int(math.Round(float64(b.Y)))
	}
	vegaCorner := vegaImage.RGBAAt(corner(bounds))
	vegaCenter := vegaImage.RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y+2))
	tokens.Update(func(value theme.Tokens) theme.Tokens { value.Style = theme.StyleLyra; return value })
	r.Frame()
	bounds = dialogBounds(t, r, ui.RoleGroup, "Bubble")
	lyraCorner := r.Image().RGBAAt(corner(bounds))
	if vegaCenter.R != 20 || vegaCenter.B != 100 || vegaCorner == lyraCorner ||
		lyraCorner.R != 20 || lyraCorner.B != 100 || !r.Focused("Trigger") {
		t.Fatalf("window tooltip did not preserve inverse color and focus across corners: Vega %v %v, Lyra %v", vegaCorner, vegaCenter, lyraCorner)
	}
}

func TestInWindowTooltipRespectsTouchOnlyPreferencesAndKeepsKeyboard(t *testing.T) {
	r := ui.NewTesterWith(view(func() {
		anchor := ui.Button("Share")
		InWindowTooltip(anchor, "Share details", TooltipProps{})
	}), 400, 220, ui.TesterOptions{Preferences: ui.Preferences{NoHover: true, NoAnyHover: true, Pointer: ui.PointerCoarse}})
	trigger, ok := r.AccessByRole(ui.RoleButton, "Share")
	if !ok || trigger.Description != "Share details" {
		t.Fatalf("missing accessible description: %+v", trigger)
	}
	r.MoveTo(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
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

func TestInWindowTooltipIneligibleAnchorDoesNotHideAnotherHint(t *testing.T) {
	t.Run("touch-only pointer", func(t *testing.T) {
		r := ui.NewTesterWith(view(func() {
			InWindowTooltip(ui.Button("Save"), "Save details", TooltipProps{})
			InWindowTooltip(ui.Button("Share"), "Share details", TooltipProps{})
		}), 400, 220, ui.TesterOptions{ReduceMotion: true, Preferences: ui.Preferences{NoHover: true, NoAnyHover: true, Pointer: ui.PointerCoarse}})
		r.Key(0, ui.KeyTab)
		r.Advance(time.Second)
		if !r.Focused("Save") || !r.HasText("Save details") {
			t.Fatal("keyboard focus did not open the first hint")
		}
		share, ok := r.Find("Share")
		if !ok {
			t.Fatal("missing the other button")
		}
		r.MoveTo(ui.Point{X: share.X + share.W/2, Y: share.Y + share.H/2})
		if !r.HasText("Save details") {
			t.Fatal("keyboard hint vanished as the pointer entered the other button")
		}
		r.Advance(time.Second)
		if !r.Focused("Save") || !r.HasText("Save details") || r.HasText("Share details") {
			t.Fatal("touch-only hover displaced a keyboard hint")
		}
		r.SetPreferences(ui.Preferences{ReduceMotion: true})
		r.Advance(time.Second)
		if !r.Focused("Save") || !r.HasText("Share details") || r.HasText("Save details") {
			t.Fatal("the hover hint did not take over when the window gained a hover-capable pointer")
		}
	})

	t.Run("hover-only keyboard focus", func(t *testing.T) {
		r := ui.NewTester(view(func() {
			InWindowTooltip(ui.Button("Save"), "Save details", TooltipProps{})
			InWindowTooltip(ui.Button("Share"), "Share details", TooltipProps{HoverOnly: true})
		}), 400, 220)
		save, ok := r.Find("Save")
		if !ok {
			t.Fatal("missing the hovered button")
		}
		r.MoveTo(ui.Point{X: save.X + save.W/2, Y: save.Y + save.H/2})
		r.Advance(time.Second)
		if !r.HasText("Save details") {
			t.Fatal("pointer hover did not open the first hint")
		}
		r.Key(0, ui.KeyTab)
		r.Key(0, ui.KeyTab)
		r.Advance(time.Second)
		if !r.Focused("Share") || !r.HasText("Save details") || r.HasText("Share details") {
			t.Fatal("hover-only keyboard focus displaced a hover hint")
		}
	})
}
