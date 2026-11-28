package desktop

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type hoverBackend struct {
	fakeBackend
	focuses             int
	applicationInactive bool
}
type hoverSurface struct {
	*fakeSurface
	backend *hoverBackend
}

func (b *hoverBackend) Open(s Spec, view func(*ui.Context), closed func()) (Surface, error) {
	surface, err := b.fakeBackend.Open(s, view, closed)
	if err != nil {
		return nil, err
	}
	return &hoverSurface{fakeSurface: surface.(*fakeSurface), backend: b}, nil
}
func (s *hoverSurface) Focus()                  { s.backend.focuses++ }
func (b *hoverBackend) ApplicationActive() bool { return !b.applicationInactive }

type focusedHoverBackend struct {
	hoverBackend
	childFocused bool
}
type focusedHoverSurface struct {
	Surface
	backend *focusedHoverBackend
}

func (b *focusedHoverBackend) Open(spec Spec, view func(*ui.Context), closed func()) (Surface, error) {
	surface, err := b.hoverBackend.Open(spec, view, closed)
	if err != nil {
		return nil, err
	}
	return &focusedHoverSurface{Surface: surface, backend: b}, nil
}
func (s *focusedHoverSurface) IsFocused() bool { return s.backend.childFocused }
func (s *focusedHoverSurface) Focus() {
	if focus, ok := s.Surface.(interface{ Focus() }); ok {
		focus.Focus()
	}
}

func moveOver(t *testing.T, view *ui.Tester, label string) {
	t.Helper()
	r, ok := view.Find(label)
	if !ok {
		t.Fatalf("%q missing in %v", label, view.Texts())
	}
	view.Move(r.X+r.W/2, r.Y+r.H/2)
}

func TestTooltipCursorTrackingReanchorsTheSameSurfaceAndKeepsKeyboardBounds(t *testing.T) {
	for _, sample := range []struct {
		name   string
		axis   TooltipCursorAxis
		native bool
		offset float32
	}{
		{name: "horizontal", axis: TooltipCursorX},
		{name: "vertical", axis: TooltipCursorY},
		{name: "both styled", axis: TooltipCursorBoth},
		{name: "both platform themed", axis: TooltipCursorBoth, native: true},
		{name: "both with alignment offset", axis: TooltipCursorBoth, offset: -12},
	} {
		t.Run(sample.name, func(t *testing.T) {
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			var events []bool
			build := Tooltip
			if sample.native {
				build = NativeTooltip
			}
			parent := ui.NewTester(func(c *ui.Context) {
				c.SetZoom(1.5)
				host.BeginFrame()
				defer host.EndFrame()
				anchor := ui.Button(c, "Track tooltip").Absolute().Left(20).Top(32).Size(100, 42).Translate(12, 8)
				if err := build(c, host, "track", anchor, "Follow the pointer", TooltipProps{
					TrackCursorAxis: sample.axis, AlignOffset: sample.offset, OpenDelay: 50 * time.Millisecond, CloseDelay: 75 * time.Millisecond,
					OnOpenChange: func(open bool) { events = append(events, open) },
				}); err != nil {
					t.Fatal(err)
				}
			}, 450, 270)
			trigger := ui.Rect{X: 48, Y: 60, W: 150, H: 63}
			wantAnchor := func(x, y float32) ui.Rect {
				r := trigger
				if sample.axis != TooltipCursorY {
					r.X, r.W = x, 0
				}
				if sample.axis != TooltipCursorX {
					r.Y, r.H = y, 0
				}
				r.X += sample.offset * 1.5
				return r
			}
			parent.Move(90, 78)
			if len(backend.surfaces) != 0 {
				t.Fatal("cursor tracking skipped the opening delay")
			}
			parent.Move(102, 84)
			parent.Advance(50 * time.Millisecond)
			if len(backend.surfaces) != 1 {
				t.Fatal("hover did not open one native tooltip")
			}
			surface := backend.surfaces[0]
			if got, want := surface.spec.Anchor, wantAnchor(102, 84); got != want || !surface.spec.IgnoreMouseEvents {
				t.Fatalf("native anchor=%+v, want %+v on a pointer-transparent window", got, want)
			}
			parent.Move(150, 108)
			if got, want := surface.spec.Anchor, wantAnchor(150, 108); got != want || len(backend.surfaces) != 1 {
				t.Fatalf("pointer move anchor=%+v, want %+v without reopening", got, want)
			}
			moves := surface.moves
			parent.Frame()
			if surface.moves != moves {
				t.Fatal("an unmoved pointer repeatedly repositioned the tooltip")
			}
			parent.Move(396, 210)
			if got, want := surface.spec.Anchor, wantAnchor(396, 210); got != want || !host.IsOpen("track") {
				t.Fatalf("close delay stopped tracking or closed early: %+v, want %+v", got, want)
			}
			parent.Advance(75 * time.Millisecond)
			if host.IsOpen("track") || surface.closes != 1 {
				t.Fatal("cursor-tracking tooltip did not close on schedule")
			}
			parent.Key(0, ui.KeyTab)
			keyboardAnchor := trigger
			keyboardAnchor.X += sample.offset * 1.5
			if len(backend.surfaces) != 2 || backend.surfaces[1].spec.Anchor != keyboardAnchor || !parent.Focused("Track tooltip") {
				t.Fatal("keyboard opening did not use the trigger rectangle")
			}
			parent.Move(120, 96)
			if backend.surfaces[1].spec.Anchor != keyboardAnchor || !slices.Equal(events, []bool{true, false, true}) {
				t.Fatalf("hover changed the keyboard-opened anchor or emitted extra changes: %+v", events)
			}
		})
	}
}

func TestTooltipHoverDelayCancellationReentryAndContentRefresh(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	text := "Helpful tip"
	disabled := false
	var popupErr error
	var events []bool
	p := TooltipProps{OpenDelay: 200 * time.Millisecond, CloseDelay: 100 * time.Millisecond, OnOpenChange: func(open bool) { events = append(events, open) }}
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		h.BeginFrame()
		defer h.EndFrame()
		ui.Column(c).Padding(20).Children(func() {
			anchor := control.Button(c, "Trigger", control.ButtonProps{})
			p.Disabled = disabled
			popupErr = Tooltip(c, h, "tip", anchor, text, p)
		})
	}, 420, 220)
	moveOver(t, parent, "Trigger")
	parent.Advance(199 * time.Millisecond)
	if len(b.surfaces) != 0 {
		t.Fatal("tooltip opened before delay")
	}
	parent.Move(400, 200)
	parent.Advance(time.Second)
	if len(b.surfaces) != 0 {
		t.Fatal("cancelled enter timer opened tooltip")
	}
	moveOver(t, parent, "Trigger")
	parent.Advance(200 * time.Millisecond)
	if popupErr != nil || len(b.surfaces) != 1 {
		t.Fatalf("surfaces=%d err=%v", len(b.surfaces), popupErr)
	}
	surface := b.surfaces[0]
	if surface.spec.Focusable || !surface.spec.ShowInactive || !surface.spec.IgnoreMouseEvents || surface.spec.SystemPopover {
		t.Fatalf("tooltip input spec %+v", surface.spec)
	}
	if parent.HasText(text) {
		t.Fatal("tooltip content painted into parent")
	}
	child := ui.NewTester(surface.view, 220, 50)
	if !child.HasText(text) {
		t.Fatal("child omitted tooltip content")
	}
	if _, ok := child.AccessByRole(ui.RoleTooltip, text); !ok {
		t.Fatal("tooltip native role absent")
	}
	parent.Frame()
	parent.Frame()
	surface.invalidates = 0
	text = "Updated tip"
	parent.Frame()
	if surface.invalidates != 1 {
		t.Fatalf("text change redraws=%d", surface.invalidates)
	}
	child.Frame()
	if !child.HasText(text) {
		t.Fatal("open tooltip retained old text")
	}
	parent.Frame()
	if surface.invalidates != 1 {
		t.Fatal("stable tooltip invalidated child again")
	}
	parent.Move(400, 200)
	parent.Advance(60 * time.Millisecond)
	moveOver(t, parent, "Trigger")
	parent.Advance(200 * time.Millisecond)
	if !h.IsOpen("tip") || len(b.surfaces) != 1 {
		t.Fatal("re-entry did not cancel close")
	}
	disabled = true
	parent.Frame()
	if h.IsOpen("tip") || surface.closes != 1 {
		t.Fatal("disabled tooltip was retained")
	}
	if !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("open-change events %v", events)
	}
	parent.Advance(5 * time.Second)
	if parent.FramePending() {
		t.Fatal("closed tooltip scheduled idle frames")
	}
}

func TestTooltipKeyboardEscapeSuppressionAndInactiveWindow(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		h.BeginFrame()
		defer h.EndFrame()
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			anchor := control.Button(c, "Trigger", control.ButtonProps{})
			if err := Tooltip(c, h, "tip", anchor, "Keyboard tip", TooltipProps{OpenDelay: time.Second}); err != nil {
				t.Fatal(err)
			}
			control.Button(c, "Next control", control.ButtonProps{})
		})
	}, 420, 220)
	parent.Key(0, ui.KeyTab)
	if !h.IsOpen("tip") || !parent.Focused("Trigger") {
		t.Fatal("focus did not open immediately without stealing focus")
	}
	parent.Key(0, ui.KeyEscape)
	parent.Frame()
	if h.IsOpen("tip") {
		t.Fatal("Escape did not suppress focused tooltip")
	}
	parent.Advance(2 * time.Second)
	if h.IsOpen("tip") {
		t.Fatal("suppressed tooltip reopened on unchanged focus")
	}
	parent.Key(0, ui.KeyTab)
	parent.Key(ui.Shift, ui.KeyTab)
	if !h.IsOpen("tip") {
		t.Fatal("leaving then re-entering focus did not rearm")
	}
	parent.SetWindowActive(false)
	if h.IsOpen("tip") {
		t.Fatal("inactive parent retained tooltip")
	}
	parent.SetWindowActive(true)
	parent.Frame()
	if h.IsOpen("tip") {
		t.Fatal("activation reopened tooltip without re-entry")
	}
	parent.Key(0, ui.KeyTab)
	parent.Key(ui.Shift, ui.KeyTab)
	if !h.IsOpen("tip") {
		t.Fatal("focus did not rearm after activation")
	}
	parent.SetWindowHidden(true)
	if h.IsOpen("tip") {
		t.Fatal("hidden parent retained tooltip")
	}
}

func TestTooltipPressCancelsOpeningAndRearmsAfterPointerReentry(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%t", native), func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			var events []bool
			activations := 0
			parent := ui.NewTester(func(c *ui.Context) {
				c.DisableAnimations()
				h.BeginFrame()
				defer h.EndFrame()
				ui.Column(c).Padding(20).Children(func() {
					anchor := control.Button(c, "Trigger", control.ButtonProps{})
					if anchor.Clicked() {
						activations++
					}
					build := Tooltip
					if native {
						build = NativeTooltip
					}
					p := TooltipProps{OpenDelay: 150 * time.Millisecond, CloseDelay: time.Second, OnOpenChange: func(open bool) { events = append(events, open) }}
					if err := build(c, h, "tip", anchor, "Details", p); err != nil {
						t.Fatal(err)
					}
				})
			}, 420, 200)
			anchor, ok := parent.AccessByRole(ui.RoleButton, "Trigger")
			if !ok || anchor.Description != "Details" {
				t.Fatalf("native description missing: %+v", anchor)
			}
			x, y := anchor.Bounds.X+anchor.Bounds.W/2, anchor.Bounds.Y+anchor.Bounds.H/2
			parent.Move(x, y)
			parent.Advance(50 * time.Millisecond)
			parent.Press(x, y)
			parent.Advance(time.Second)
			if h.IsOpen("tip") || len(events) != 0 || activations != 0 {
				t.Fatalf("press did not cancel the pending tooltip: open=%t events=%v clicks=%d", h.IsOpen("tip"), events, activations)
			}
			parent.Release(x, y)
			if activations != 1 || !parent.Focused("Trigger") || h.IsOpen("tip") {
				t.Fatal("tooltip interrupted native activation or reopened on release")
			}
			parent.Move(400, 180)
			parent.Move(x, y)
			parent.Advance(149 * time.Millisecond)
			if h.IsOpen("tip") {
				t.Fatal("mouse-acquired focus skipped the hover delay")
			}
			parent.Advance(time.Millisecond)
			if !h.IsOpen("tip") || !parent.Focused("Trigger") {
				t.Fatal("re-entry did not restore the tooltip with pointer focus retained")
			}
			parent.Press(x, y)
			if h.IsOpen("tip") || !slices.Equal(events, []bool{true, false}) || activations != 1 {
				t.Fatalf("open tooltip did not close on press: open=%t events=%v clicks=%d", h.IsOpen("tip"), events, activations)
			}
			parent.Release(x, y)
			parent.Advance(time.Second)
			if activations != 2 || h.IsOpen("tip") || parent.FramePending() {
				t.Fatal("release was lost or left the dismissed tooltip active")
			}
		})
	}
}

func TestTooltipTouchDoesNotOpenBeforeButtonActivation(t *testing.T) {
	for _, scenario := range []string{"touch only", "mouse and touch"} {
		t.Run(scenario, func(t *testing.T) {
			backend := &fakeBackend{}
			h := NewHostWithBackend(backend)
			var changes []bool
			clicks := 0
			prefs := ui.Preferences{NoHover: true, NoAnyHover: scenario == "touch only", Pointer: ui.PointerCoarse}
			r := ui.NewTesterWith(func(c *ui.Context) {
				c.DisableAnimations()
				h.BeginFrame()
				defer h.EndFrame()
				anchor := ui.Button(c, "Share")
				if anchor.Clicked() {
					clicks++
				}
				if err := Tooltip(c, h, "share", anchor, "Share details", TooltipProps{
					TrackCursorAxis: TooltipCursorBoth, OnOpenChange: func(open bool) { changes = append(changes, open) },
				}); err != nil {
					t.Fatal(err)
				}
				ui.Button(c, "After")
			}, 360, 180, ui.TesterOptions{Preferences: prefs})
			trigger, ok := r.AccessByRole(ui.RoleButton, "Share")
			if !ok || trigger.Description != "Share details" {
				t.Fatalf("missing accessible description: %+v", trigger)
			}
			x, y := trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2
			r.TouchDown(1, x, y)
			touchOnly := scenario == "touch only"
			if touchOnly {
				r.FingerDown(x, y)
			} else {
				// This backend keeps its compatibility pointer at the tap
				// location instead of synthesizing a pointer-leave event.
				r.UsePointer(ui.PointerTouch, .5)
				r.Press(x, y)
			}
			r.Advance(time.Second)
			r.TouchUp(1, x, y)
			if touchOnly {
				r.FingerUp(x, y)
			} else {
				r.Release(x, y)
			}
			r.Advance(time.Second)
			if clicks != 1 || len(changes) != 0 || len(backend.surfaces) != 0 {
				t.Fatalf("tap emitted tooltip activity: clicks=%d changes=%v surfaces=%d", clicks, changes, len(backend.surfaces))
			}
			r.Key(0, ui.KeyTab)
			r.Key(ui.Shift, ui.KeyTab)
			if !h.IsOpen("share") || !r.Focused("Share") {
				t.Fatal("keyboard focus did not open the tooltip")
			}
			r.Key(0, ui.KeyTab)
			if !touchOnly {
				r.UsePointer(ui.PointerMouse, 0)
				r.Move(x+2, y)
				if !h.IsOpen("share") {
					t.Fatal("an attached mouse did not open the tooltip after a touch")
				}
			}
		})
	}
}

func TestTooltipKeepOpenOnPressPreservesActivationAndEscape(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%t", native), func(t *testing.T) {
			h := NewHostWithBackend(&fakeBackend{})
			var events []bool
			activations := 0
			parent := ui.NewTester(func(c *ui.Context) {
				c.DisableAnimations()
				h.BeginFrame()
				defer h.EndFrame()
				ui.Column(c).Padding(20).Children(func() {
					anchor := control.Button(c, "Trigger", control.ButtonProps{})
					if anchor.Clicked() {
						activations++
					}
					build := TooltipWith
					if native {
						build = NativeTooltipWith
					}
					p := TooltipProps{Description: "Details", KeepOpenOnPress: true, OnOpenChange: func(open bool) { events = append(events, open) }}
					if err := build(c, h, "tip", anchor, p, func(child *ui.Context) { ui.Text(child, "Rich details") }); err != nil {
						t.Fatal(err)
					}
				})
			}, 420, 200)
			parent.Key(0, ui.KeyTab)
			parent.Key(0, ui.KeyEnter)
			if !h.IsOpen("tip") || activations != 1 || !parent.Focused("Trigger") {
				t.Fatalf("keyboard activation changed the tooltip or focus: events=%v clicks=%d", events, activations)
			}
			anchor, _ := parent.AccessByRole(ui.RoleButton, "Trigger")
			x, y := anchor.Bounds.X+anchor.Bounds.W/2, anchor.Bounds.Y+anchor.Bounds.H/2
			parent.Press(x, y)
			if !h.IsOpen("tip") || activations != 1 {
				t.Fatal("pointer press dismissed the opted-in tooltip or activated the button early")
			}
			parent.Release(x, y)
			if !h.IsOpen("tip") || activations != 2 || !slices.Equal(events, []bool{true}) {
				t.Fatalf("pointer activation disturbed the tooltip: events=%v clicks=%d", events, activations)
			}
			parent.Key(0, ui.KeyEscape)
			parent.Advance(time.Second)
			if h.IsOpen("tip") || !parent.Focused("Trigger") || !slices.Equal(events, []bool{true, false}) || parent.FramePending() {
				t.Fatalf("Escape did not dismiss the opted-in tooltip: events=%v", events)
			}
		})
	}
}

func TestTooltipPressInAnchorChildrenLeavesTheNativeButtonInControl(t *testing.T) {
	h := NewHostWithBackend(&fakeBackend{})
	clicked := 0
	r := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		h.BeginFrame()
		defer h.EndFrame()
		ui.Column(c).Padding(20).Children(func() {
			wrapper := ui.Box(c).Padding(8).Children(func() {
				if control.Button(c, "Child button", control.ButtonProps{}).Clicked() {
					clicked++
				}
			})
			if err := Tooltip(c, h, "wrapper", wrapper, "Wrapper details", TooltipProps{}); err != nil {
				t.Fatal(err)
			}
		})
	}, 420, 200)
	button, _ := r.AccessByRole(ui.RoleButton, "Child button")
	x, y := button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2
	r.Move(x, y)
	if !h.IsOpen("wrapper") {
		t.Fatal("hovering the descendant did not show the wrapper tooltip")
	}
	r.Press(x, y)
	if h.IsOpen("wrapper") || clicked != 0 {
		t.Fatal("press on a descendant did not dismiss the tooltip")
	}
	r.Release(x, y)
	if h.IsOpen("wrapper") || clicked != 1 || !r.Focused("Child button") {
		t.Fatalf("wrapper intercepted its native child's activation: clicks=%d", clicked)
	}
}

func TestTooltipHoverOnlyIgnoresFocusAndRearmsOnPointerReentry(t *testing.T) {
	for _, native := range []bool{false, true} {
		for _, rich := range []bool{false, true} {
			t.Run(fmt.Sprintf("native=%v/rich=%v", native, rich), func(t *testing.T) {
				b := &fakeBackend{}
				h := NewHostWithBackend(b)
				hoverOnly := true
				parent := ui.NewTester(func(c *ui.Context) {
					theme.Apply(c)
					h.BeginFrame()
					defer h.EndFrame()
					ui.Column(c).Padding(20).Children(func() {
						anchor := control.Button(c, "Trigger", control.ButtonProps{})
						p := TooltipProps{HoverOnly: hoverOnly, Description: "Helpful hint", OpenDelay: 200 * time.Millisecond, CloseDelay: 100 * time.Millisecond}
						content := func(child *ui.Context) { ui.Text(child, "Helpful hint") }
						var err error
						switch {
						case native && rich:
							err = NativeTooltipWith(c, h, "tip", anchor, p, content)
						case native:
							err = NativeTooltip(c, h, "tip", anchor, "Helpful hint", p)
						case rich:
							err = TooltipWith(c, h, "tip", anchor, p, content)
						default:
							err = Tooltip(c, h, "tip", anchor, "Helpful hint", p)
						}
						if err != nil {
							t.Fatal(err)
						}
					})
				}, 420, 220)
				parent.Key(0, ui.KeyTab)
				parent.Advance(time.Second)
				trigger, ok := parent.AccessByRole(ui.RoleButton, "Trigger")
				if !ok || !trigger.Focused || trigger.Description != "Helpful hint" || len(b.surfaces) != 0 {
					t.Fatalf("hover-only tooltip changed focus/description or opened on focus: %+v surfaces=%d", trigger, len(b.surfaces))
				}
				moveOver(t, parent, "Trigger")
				parent.Advance(199 * time.Millisecond)
				if h.IsOpen("tip") {
					t.Fatal("retained focus bypassed the hover delay")
				}
				parent.Advance(time.Millisecond)
				if !h.IsOpen("tip") {
					t.Fatal("hover did not open the focused trigger's tooltip")
				}
				parent.Move(400, 200)
				parent.Advance(99 * time.Millisecond)
				if !h.IsOpen("tip") {
					t.Fatal("tooltip closed before the close delay")
				}
				parent.Advance(20 * time.Millisecond)
				if h.IsOpen("tip") || !parent.Focused("Trigger") {
					t.Fatal("focus retained the tooltip after the pointer left")
				}
				moveOver(t, parent, "Trigger")
				parent.Advance(200 * time.Millisecond)
				parent.Key(0, ui.KeyEscape)
				parent.Advance(time.Second)
				if h.IsOpen("tip") {
					t.Fatal("Escape did not suppress a hovered tooltip")
				}
				parent.Move(400, 200)
				moveOver(t, parent, "Trigger")
				parent.Advance(200 * time.Millisecond)
				if !h.IsOpen("tip") || !parent.Focused("Trigger") {
					t.Fatal("pointer re-entry did not rearm while keyboard focus stayed put")
				}
				parent.Move(400, 200)
				parent.Advance(120 * time.Millisecond)
				// Props can restore the default focus behavior on the same trigger.
				hoverOnly = false
				parent.Frame()
				if !h.IsOpen("tip") || !parent.Focused("Trigger") {
					t.Fatal("default focus opening was not restored")
				}
				hoverOnly = true
				parent.Frame()
				parent.Advance(120 * time.Millisecond)
				if h.IsOpen("tip") {
					t.Fatal("enabling HoverOnly retained a focus-only tooltip")
				}
			})
		}
	}
}

func TestTooltipStylePairUsesIndependentPlatformTheme(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(map[bool]string{false: "shadcn", true: "platform"}[native], func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			tokens := theme.Preset("violet", true)
			tokens.Foreground = ui.RGB(12, 34, 56)
			parent := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(tokens.Theme())
				h.BeginFrame()
				defer h.EndFrame()
				ui.Column(c).Padding(20).Children(func() {
					anchor := control.Button(c, "Trigger", control.ButtonProps{})
					var err error
					if native {
						err = NativeTooltip(c, h, "tip", anchor, "Description", TooltipProps{})
					} else {
						err = Tooltip(c, h, "tip", anchor, "Description", TooltipProps{})
					}
					if err != nil {
						t.Fatal(err)
					}
				})
			}, 420, 220)
			parent.Key(0, ui.KeyTab)
			if len(b.surfaces) != 1 {
				t.Fatal("focus did not open tooltip")
			}
			var childTheme ui.Theme
			child := ui.NewTester(func(c *ui.Context) { b.surfaces[0].view(c); childTheme = *c.Theme() }, 240, 50)
			if native && childTheme.Text == tokens.Foreground {
				t.Fatal("native tooltip inherited shadcn theme")
			}
			if !native && childTheme.Text != tokens.Foreground {
				t.Fatal("shadcn tooltip lost parent tokens")
			}
			child.Advance(400 * time.Millisecond)
			if child.FramePending() {
				t.Fatal("tooltip animation did not settle")
			}
		})
	}
}

func TestNativeTooltipPaintsPlatformInverseFallbackAndExplicitColors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		native     *ui.Theme
		fill, text ui.Color
	}{
		{name: "light defaults", native: ui.LightTheme(), fill: ui.LightTheme().Text, text: ui.LightTheme().Background},
		{name: "dark defaults", native: ui.DarkTheme(), fill: ui.DarkTheme().Text, text: ui.DarkTheme().Background},
		{name: "explicit inverse", native: func() *ui.Theme {
			n := ui.LightTheme()
			n.Inverse = ui.RGB(21, 57, 93)
			n.InverseText = ui.RGB(249, 225, 173)
			return n
		}(), fill: ui.RGB(21, 57, 93), text: ui.RGB(249, 225, 173)},
		{name: "explicit fill only", native: func() *ui.Theme { n := ui.LightTheme(); n.Inverse = ui.RGB(21, 57, 93); return n }(), fill: ui.RGB(21, 57, 93), text: ui.LightTheme().Background},
		{name: "explicit text only", native: func() *ui.Theme { n := ui.LightTheme(); n.InverseText = ui.RGB(249, 225, 173); return n }(), fill: ui.LightTheme().Text, text: ui.RGB(249, 225, 173)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			parent := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				h.BeginFrame()
				defer h.EndFrame()
				ui.Column(c).Padding(20).Children(func() {
					anchor := control.Button(c, "Trigger", control.ButtonProps{})
					if err := NativeTooltip(c, h, "tip", anchor, "MMMM WWWW", TooltipProps{}); err != nil {
						t.Fatal(err)
					}
				})
			}, 420, 220)
			parent.Key(0, ui.KeyTab)
			if len(b.surfaces) != 1 {
				t.Fatal("native tooltip was not opened")
			}
			child := ui.NewTester(func(c *ui.Context) { c.SetTheme(tc.native); b.surfaces[0].view(c) }, 240, 60)
			child.Advance(300 * time.Millisecond)
			label, ok := child.Find("MMMM WWWW")
			if !ok {
				t.Fatal("tooltip text missing")
			}
			image := child.Image()
			fill := image.RGBAAt(int(label.X+12), int(label.Y+3))
			if fill.R != tc.fill.R || fill.G != tc.fill.G || fill.B != tc.fill.B || fill.A != 255 {
				t.Fatalf("native tooltip fill=%v want opaque %+v; inverse fields=%+v/%+v", fill, tc.fill, tc.native.Inverse, tc.native.InverseText)
			}
			foregroundPainted := false
			for y := int(label.Y + 6); y < int(label.Y+label.H-6); y++ {
				for x := int(label.X + 12); x < int(label.X+label.W-12); x++ {
					pixel := image.RGBAAt(x, y)
					if pixel.A == 255 && pixel.R == tc.text.R && pixel.G == tc.text.G && pixel.B == tc.text.B {
						foregroundPainted = true
					}
				}
			}
			if !foregroundPainted {
				t.Fatalf("native tooltip painted no opaque foreground pixels of %+v", tc.text)
			}
		})
	}
}

func TestHoverCardBoundOpenTracksInteractionAndNativeDismissal(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(map[bool]string{false: "styled", true: "platform themed"}[native], func(t *testing.T) {
			backend := &presenceBackend{}
			host := NewHostWithBackend(backend)
			open, visible := false, true
			var events []bool
			build := HoverCard
			if native {
				build = NativeHoverCard
			}
			parent := ui.NewTester(func(c *ui.Context) {
				host.BeginFrame()
				defer host.EndFrame()
				if visible {
					anchor := ui.Button(c, "Card anchor").Absolute().Left(32).Top(32).Size(112, 36)
					if err := build(c, host, "bound", anchor, HoverCardProps{
						Open: &open, DefaultOpen: true, OpenDelay: 20 * time.Millisecond, CloseDelay: 30 * time.Millisecond,
						OnOpenChange: func(next bool) {
							if open != next {
								t.Fatal("callback observed stale bound state")
							}
							events = append(events, next)
						},
					}, func(child *ui.Context) { ui.Text(child, "Preview content") }); err != nil {
						t.Fatal(err)
					}
				}
			}, 420, 220)
			if open || host.IsOpen("bound") || len(backend.surfaces) != 0 {
				t.Fatal("DefaultOpen overrode a false bound value")
			}
			open = true
			parent.Frame()
			parent.Advance(time.Second)
			if !host.IsOpen("bound") || len(backend.surfaces) != 1 || len(events) != 0 {
				t.Fatal("explicit opening depended on pointer activity or reported a user event")
			}
			first := backend.surfaces[0]
			child := ui.NewTester(first.view, 320, 180)
			child.Advance(200 * time.Millisecond)
			first.dismiss()
			parent.Frame()
			if open || host.IsOpen("bound") || !slices.Equal(events, []bool{false}) {
				t.Fatalf("native dismissal did not write the bound state once: open=%t events=%v", open, events)
			}
			child.Frame()
			child.Advance(200 * time.Millisecond)
			parent.Frame()
			if first.closes != 1 || !slices.Equal(events, []bool{false}) {
				t.Fatal("native exit was reversed or sent a duplicate close")
			}
			moveOver(t, parent, "Card anchor")
			parent.Advance(21 * time.Millisecond)
			if !open || !host.IsOpen("bound") || !slices.Equal(events, []bool{false, true}) {
				t.Fatal("hover did not update the binding and emit its open transition")
			}
			parent.Move(390, 205)
			parent.Advance(31 * time.Millisecond)
			if open || host.IsOpen("bound") || !slices.Equal(events, []bool{false, true, false}) {
				t.Fatal("ordinary timeouts no longer close a bound preview")
			}
			open = true
			parent.Frame()
			open = false
			parent.Frame()
			if host.IsOpen("bound") || len(events) != 3 {
				t.Fatal("explicit close reported a user event")
			}
			open = true
			parent.Frame()
			first.onClosed()
			parent.Frame()
			if !open || !host.IsOpen("bound") || len(events) != 3 {
				t.Fatal("a stale native close event changed the reopened preview")
			}
			visible = false
			parent.Frame()
			if open || host.IsPresent("bound") || len(events) != 3 {
				t.Fatal("removing the anchor did not clear the bound preview quietly")
			}
		})
	}
}

func TestHoverCardTouchActivatesLinkWithoutPreview(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%t", native), func(t *testing.T) {
			backend := &hoverBackend{}
			host := NewHostWithBackend(backend)
			router := ui.NewRouter("/")
			build := HoverCard
			if native {
				build = NativeHoverCard
			}
			var changes []bool
			parent := ui.NewTester(func(c *ui.Context) {
				c.DisableAnimations()
				host.BeginFrame()
				defer host.EndFrame()
				router.View(c, func(_ *ui.Route) {
					ui.Column(c).Padding(24).Gap(12).Children(func() {
						trigger := ui.Link(c, "Read profile", "/profile")
						if err := build(c, host, "profile", trigger, HoverCardProps{OpenDelay: 60 * time.Millisecond, CloseDelay: -1,
							OnOpenChange: func(next bool) { changes = append(changes, next) }}, func(child *ui.Context) {
							ui.Button(child, "Profile action")
						}); err != nil {
							t.Fatal(err)
						}
						ui.Button(c, "After link")
					})
				})
			}, 420, 220)
			link, ok := parent.AccessByRole(ui.RoleLink, "Read profile")
			if !ok {
				t.Fatal("missing link")
			}
			x, y := link.Bounds.X+link.Bounds.W/2, link.Bounds.Y+link.Bounds.H/2
			parent.Move(x, y)
			parent.Advance(30 * time.Millisecond)
			parent.TouchDown(1, x, y)
			parent.FingerDown(x, y)
			parent.Advance(100 * time.Millisecond)
			parent.TouchUp(1, x, y)
			parent.FingerUp(x, y)
			if router.Location() != "/profile" || len(changes) != 0 || len(backend.surfaces) != 0 {
				t.Fatalf("tap routed to %q and showed preview activity %v", router.Location(), changes)
			}
			parent.Key(0, ui.KeyTab)
			if !parent.Focused("Read profile") {
				parent.Key(ui.Shift, ui.KeyTab)
			}
			if !host.IsOpen("profile") || !parent.Focused("Read profile") {
				t.Fatal("keyboard focus did not open the preview")
			}
			parent.Key(0, ui.KeyDown)
			if backend.focuses != 1 {
				t.Fatal("keyboard input could not enter the child window")
			}
			child := ui.NewTester(backend.surfaces[0].view, 320, 180)
			child.Key(0, ui.KeyEscape)
			parent.Frame()
			parent.Key(0, ui.KeyTab)
			parent.Move(x+2, y)
			if host.IsOpen("profile") {
				t.Fatal("mouse movement bypassed the hover delay")
			}
			parent.Advance(60 * time.Millisecond)
			if !host.IsOpen("profile") {
				t.Fatal("mouse hover did not open after the touch and keyboard use")
			}
		})
	}
}

func TestHoverSurfacesIgnoreNativeTouchAimedAtNearbyLink(t *testing.T) {
	for _, kind := range []string{"hover-card", "tooltip"} {
		t.Run(kind, func(t *testing.T) {
			backend := &hoverBackend{}
			host := NewHostWithBackend(backend)
			router := ui.NewRouter("/")
			var changes []bool
			onOpen := func(open bool) { changes = append(changes, open) }
			parent := ui.NewTester(func(c *ui.Context) {
				c.DisableAnimations()
				host.BeginFrame()
				defer host.EndFrame()
				router.View(c, func(_ *ui.Route) {
					ui.Scroll(c).Size(300, 180).Children(func() {
						anchor := ui.Link(c, "Profile link", "/profile").Absolute().Left(80).Top(44).Size(125, 40)
						var err error
						if kind == "hover-card" {
							err = HoverCard(c, host, "profile", anchor, HoverCardProps{
								OpenDelay: 60 * time.Millisecond, OnOpenChange: onOpen,
							}, func(c *ui.Context) { ui.Text(c, "Profile preview") })
						} else {
							err = Tooltip(c, host, "profile", anchor, "Profile hint", TooltipProps{
								KeepOpenOnPress: true, OpenDelay: 60 * time.Millisecond, OnOpenChange: onOpen,
							})
						}
						if err != nil {
							t.Fatal(err)
						}
						ui.Box(c).Height(420).Shrink(0)
					})
				})
			}, 360, 240)
			link, ok := parent.AccessByRole(ui.RoleLink, "Profile link")
			if !ok {
				t.Fatal("missing link")
			}
			x, y := link.Bounds.X-2, link.Bounds.Y+link.Bounds.H/2
			parent.TouchDown(1, x, y)
			parent.FingerDown(x, y)
			parent.Advance(350 * time.Millisecond)
			if host.IsOpen("profile") || len(backend.surfaces) != 0 || len(changes) != 0 {
				t.Fatalf("touch reach opened a mouse preview: %v", changes)
			}
			parent.TouchUp(1, x, y)
			parent.FingerUp(x, y)
			if router.Location() != "/profile" || len(changes) != 0 {
				t.Fatalf("aimed tap should navigate without a preview: location=%q changes=%v", router.Location(), changes)
			}
			parent.Move(x+24, y)
			parent.Advance(80 * time.Millisecond)
			if !host.IsOpen("profile") || !slices.Equal(changes, []bool{true}) {
				t.Fatalf("a later mouse movement should restore hover: %v", changes)
			}
		})
	}
}

func TestNativeTooltipDefaultOpenAndNativeClose(t *testing.T) {
	backend := &presenceBackend{}
	host := NewHostWithBackend(backend)
	defaultOpen := true
	var events []bool
	parent := ui.NewTester(func(c *ui.Context) {
		host.BeginFrame()
		defer host.EndFrame()
		if err := NativeTooltip(c, host, "default", ui.Button(c, "Hint anchor"), "Helpful tip", TooltipProps{
			DefaultOpen: defaultOpen, OnOpenChange: func(next bool) { events = append(events, next) },
		}); err != nil {
			t.Fatal(err)
		}
	}, 420, 220)
	parent.Advance(time.Second)
	if len(backend.surfaces) != 1 || !host.IsOpen("default") || len(events) != 0 {
		t.Fatal("mount default did not open a stable, quiet native tooltip")
	}
	backend.surfaces[0].dismiss()
	defaultOpen = false
	parent.Frame()
	defaultOpen = true
	parent.Frame()
	if host.IsPresent("default") || !slices.Equal(events, []bool{false}) {
		t.Fatalf("native close replayed the default or failed to notify: %v", events)
	}
}

func TestHoverCardDefaultOpenSeedsOnlyTheFirstMount(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	defaultOpen := true
	var events []bool
	parent := ui.NewTester(func(c *ui.Context) {
		host.BeginFrame()
		defer host.EndFrame()
		if err := HoverCard(c, host, "default", ui.Button(c, "Card anchor"), HoverCardProps{
			DefaultOpen: defaultOpen, OnOpenChange: func(next bool) { events = append(events, next) },
		}, func(child *ui.Context) { ui.Text(child, "Preview content") }); err != nil {
			t.Fatal(err)
		}
	}, 420, 220)
	parent.Advance(time.Second)
	if !host.IsOpen("default") || len(events) != 0 {
		t.Fatal("initial open did not remain visible without interaction")
	}
	parent.Key(0, ui.KeyEscape)
	defaultOpen = false
	parent.Frame()
	defaultOpen = true
	parent.Frame()
	if host.IsOpen("default") || !slices.Equal(events, []bool{false}) {
		t.Fatal("changing DefaultOpen controlled an existing preview")
	}
}

func TestHoverCardPointerGapAndChildKeepAliveWithoutFocusSteal(t *testing.T) {
	b := &hoverBackend{}
	h := NewHostWithBackend(b)
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		h.BeginFrame()
		defer h.EndFrame()
		ui.Column(c).Padding(20).Children(func() {
			anchor := control.Button(c, "Profile", control.ButtonProps{})
			if err := HoverCard(c, h, "profile", anchor, HoverCardProps{Label: "Profile preview", Width: 320, OpenDelay: 100 * time.Millisecond, CloseDelay: 150 * time.Millisecond}, func(child *ui.Context) {
				ui.Text(child, "Details")
				control.Button(child, "Visit profile", control.ButtonProps{})
			}); err != nil {
				t.Fatal(err)
			}
		})
	}, 420, 220)
	moveOver(t, parent, "Profile")
	parent.Advance(99 * time.Millisecond)
	if len(b.surfaces) != 0 {
		t.Fatal("card opened before hover delay")
	}
	// Native timers coalesce to at least a millisecond after the frame that
	// arms them; a simultaneous hover color transition may arm at 99.999 ms.
	parent.Advance(2 * time.Millisecond)
	if len(b.surfaces) != 1 || b.focuses != 0 {
		t.Fatalf("surfaces=%d focus requests=%d", len(b.surfaces), b.focuses)
	}
	surface := b.surfaces[0]
	if !surface.spec.Focusable || !surface.spec.ShowInactive || surface.spec.IgnoreMouseEvents {
		t.Fatalf("interactive hover spec %+v", surface.spec)
	}
	if surface.spec.MinWidth != 320 || surface.spec.MaxWidth != 320 {
		t.Fatal("FitContent lost requested HoverCard width")
	}
	child := ui.NewTester(surface.view, 320, 180)
	child.SetWindowActive(false)
	parent.Move(400, 200)
	parent.Advance(80 * time.Millisecond)
	if !h.IsOpen("profile") {
		t.Fatal("gap grace closed too soon")
	}
	moveOver(t, child, "Visit profile")
	parent.Frame()
	parent.Advance(300 * time.Millisecond)
	if !h.IsOpen("profile") {
		t.Fatal("cross-window pointer entry did not cancel close")
	}
	if b.focuses != 0 {
		t.Fatal("pointer hover took native keyboard")
	}
	child.Move(600, 400)
	parent.Frame()
	parent.Advance(149 * time.Millisecond)
	if !h.IsOpen("profile") {
		t.Fatal("child leave closed before delay")
	}
	parent.Advance(time.Millisecond)
	if h.IsOpen("profile") || surface.closes != 1 {
		t.Fatal("card did not close after leaving both windows")
	}
	parent.Advance(3 * time.Second)
	if parent.FramePending() {
		t.Fatal("closed card left an idle timer loop")
	}
}

func TestHoverCardPointerLeaveClosesWhileChildRemainsDrawnActive(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%v", native), func(t *testing.T) {
			b := &hoverBackend{}
			h := NewHostWithBackend(b)
			parent := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				h.BeginFrame()
				defer h.EndFrame()
				anchor := control.Button(c, "Profile", control.ButtonProps{})
				card := HoverCard
				if native {
					card = NativeHoverCard
				}
				if err := card(c, h, "profile", anchor, HoverCardProps{OpenDelay: -1, CloseDelay: 50 * time.Millisecond}, func(child *ui.Context) {
					control.Button(child, "Preview action", control.ButtonProps{})
				}); err != nil {
					t.Fatal(err)
				}
			}, 420, 220)
			moveOver(t, parent, "Profile")
			if len(b.surfaces) != 1 || b.focuses != 0 {
				t.Fatal("pointer opening did not create an inactive child")
			}
			drawnActive := false
			child := ui.NewTester(func(c *ui.Context) {
				drawnActive = c.WindowActive()
				b.surfaces[0].view(c)
			}, 320, 180)
			if !drawnActive {
				t.Fatal("regression requires the drawn-active state inherited from an active parent")
			}
			moveOver(t, child, "Preview action")
			parent.Move(400, 200)
			parent.Frame()
			parent.Advance(100 * time.Millisecond)
			if !h.IsOpen("profile") {
				t.Fatal("pointer inside the child failed to keep the card open")
			}
			child.Move(600, 400)
			parent.Frame()
			parent.Advance(51 * time.Millisecond)
			if h.IsOpen("profile") || b.surfaces[0].closes != 1 || b.focuses != 0 {
				t.Fatal("drawn-active child kept a pointer-only card after both pointers left")
			}
			parent.Advance(time.Second)
			if parent.FramePending() {
				t.Fatal("pointer leave left an idle timer loop")
			}
		})
	}
}

func TestHoverCardUsesRealChildFocusThenClosesAfterFocusAndPointerLeave(t *testing.T) {
	b := &focusedHoverBackend{}
	h := NewHostWithBackend(b)
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		h.BeginFrame()
		defer h.EndFrame()
		anchor := control.Button(c, "Profile", control.ButtonProps{})
		if err := HoverCard(c, h, "profile", anchor, HoverCardProps{OpenDelay: -1, CloseDelay: 50 * time.Millisecond}, func(child *ui.Context) {
			ui.Text(child, "Preview")
		}); err != nil {
			t.Fatal(err)
		}
	}, 420, 220)
	moveOver(t, parent, "Profile")
	child := ui.NewTester(b.surfaces[0].view, 320, 180)
	b.childFocused = true
	child.Frame()
	parent.Move(400, 200)
	child.Move(600, 400)
	parent.Frame()
	parent.Advance(100 * time.Millisecond)
	if !h.IsOpen("profile") {
		t.Fatal("real focused child was dismissed on pointer leave")
	}
	b.childFocused = false
	child.Frame()
	parent.Frame()
	parent.Advance(51 * time.Millisecond)
	if h.IsOpen("profile") || b.surfaces[0].closes != 1 {
		t.Fatal("child retained the card after true window focus and both pointers left")
	}
}

func TestHoverCardCompletedKeyboardHandoffDoesNotKeepCardAfterChildBlur(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%v", native), func(t *testing.T) {
			b := &focusedHoverBackend{}
			h := NewHostWithBackend(b)
			value := ""
			parent := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				h.BeginFrame()
				defer h.EndFrame()
				ui.Column(c).Padding(16).Gap(12).Children(func() {
					anchor := control.Button(c, "Profile", control.ButtonProps{})
					card := HoverCard
					if native {
						card = NativeHoverCard
					}
					if err := card(c, h, "profile", anchor, HoverCardProps{Label: "User profile", CloseDelay: 50 * time.Millisecond}, func(child *ui.Context) {
						control.Button(child, "Visit profile", control.ButtonProps{})
					}); err != nil {
						t.Fatal(err)
					}
					control.Input(c, &value, control.InputProps{Label: "Other input"})
				})
			}, 420, 220)
			parent.Key(0, ui.KeyTab)
			parent.Key(0, ui.KeyDown)
			if b.focuses != 1 {
				t.Fatal("Down did not request the child keyboard")
			}
			b.childFocused = true
			child := ui.NewTester(b.surfaces[0].view, 320, 180)
			child.Advance(250 * time.Millisecond)
			parent.Frame()
			if !h.IsOpen("profile") || !child.Focused("User profile") {
				t.Fatal("keyboard handoff did not establish real child focus")
			}
			b.childFocused = false
			child.Frame()
			child.Move(600, 400)
			if err := parent.Click("Other input"); err != nil {
				t.Fatal(err)
			}
			parent.Frame()
			parent.Advance(51 * time.Millisecond)
			if h.IsOpen("profile") || b.surfaces[0].closes != 1 {
				t.Fatal("application activity kept a completed keyboard handoff alive after child blur")
			}
			if !parent.Focused("Other input") {
				t.Fatal("closing an unfocused child stole the parent's new input focus")
			}
			parent.Advance(time.Second)
			if parent.FramePending() {
				t.Fatal("completed handoff left idle timer frames")
			}
		})
	}
}

func TestHoverCardNativeDismissalBeforeChildBlurFramePreservesNewParentFocus(t *testing.T) {
	b := &focusedHoverBackend{}
	h := NewHostWithBackend(b)
	value := ""
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		h.BeginFrame()
		defer h.EndFrame()
		ui.Column(c).Padding(16).Gap(12).Children(func() {
			anchor := control.Button(c, "Profile", control.ButtonProps{})
			if err := NativeHoverCard(c, h, "profile", anchor, HoverCardProps{Label: "User profile"}, func(child *ui.Context) {
				ui.Text(child, "Preview")
			}); err != nil {
				t.Fatal(err)
			}
			control.Input(c, &value, control.InputProps{Label: "Other input"})
		})
	}, 420, 220)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyDown)
	b.childFocused = true
	child := ui.NewTester(b.surfaces[0].view, 320, 180)
	child.Frame()
	b.childFocused = false
	if err := parent.Click("Other input"); err != nil {
		t.Fatal(err)
	}
	// Native destruction can deliver OnClosed before a child blur frame had
	// time to update its last-known focus. That stale bit must not steal focus.
	b.surfaces[0].dismiss()
	parent.Frame()
	if h.IsOpen("profile") || !parent.Focused("Other input") {
		t.Fatal("late native focus report stole the parent's newly focused editor")
	}
}

func TestHoverCardKeyboardEntryEscapeAndNativeDismissal(t *testing.T) {
	b := &hoverBackend{}
	h := NewHostWithBackend(b)
	visits := 0
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		h.BeginFrame()
		defer h.EndFrame()
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			anchor := control.Button(c, "Profile", control.ButtonProps{})
			if err := HoverCard(c, h, "profile", anchor, HoverCardProps{Label: "User profile"}, func(child *ui.Context) {
				if control.Button(child, "Visit profile", control.ButtonProps{}).Clicked() {
					visits++
				}
			}); err != nil {
				t.Fatal(err)
			}
			control.Button(c, "Next", control.ButtonProps{})
		})
	}, 420, 220)
	parent.Key(0, ui.KeyTab)
	if !h.IsOpen("profile") || !parent.Focused("Profile") {
		t.Fatal("anchor focus did not open card immediately")
	}
	parent.Key(0, ui.KeyDown)
	if b.focuses != 1 {
		t.Fatalf("keyboard entry native focus requests=%d", b.focuses)
	}
	surface := b.surfaces[0]
	child := ui.NewTester(surface.view, 320, 180)
	if info, ok := child.AccessByRole(ui.RoleGroup, "User profile"); !ok || !info.Focusable {
		t.Fatalf("keyboard group %+v", info)
	}
	child.Key(0, ui.KeyTab)
	child.Key(0, ui.KeyEnter)
	if visits != 1 {
		t.Fatal("child native action could not be reached by keyboard")
	}
	parent.SetWindowActive(false)
	parent.Frame()
	if !h.IsOpen("profile") {
		t.Fatal("focused child was closed with inactive parent")
	}
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if h.IsOpen("profile") {
		t.Fatal("child Escape did not close card")
	}
	parent.SetWindowActive(true)
	if !parent.Focused("Profile") {
		t.Fatal("close did not restore trigger focus")
	}
	parent.Frame()
	if h.IsOpen("profile") {
		t.Fatal("focused trigger reopened dismissed card")
	}
	parent.Key(0, ui.KeyTab)
	parent.Key(ui.Shift, ui.KeyTab)
	if !h.IsOpen("profile") {
		t.Fatal("focus leave/re-entry did not rearm card")
	}
	latest := b.surfaces[len(b.surfaces)-1]
	latest.dismiss()
	parent.Frame()
	if h.IsOpen("profile") {
		t.Fatal("native dismissal reopened from restored focus")
	}
}

func TestHoverCardKeyboardTransferSurvivesInactiveChildFrameButNotAppDeactivation(t *testing.T) {
	for _, native := range []bool{false, true} {
		for _, completed := range []bool{false, true} {
			t.Run(fmt.Sprintf("native=%v/completed=%v", native, completed), func(t *testing.T) {
				b := &hoverBackend{}
				h := NewHostWithBackend(b)
				parent := ui.NewTester(func(c *ui.Context) {
					theme.Apply(c)
					h.BeginFrame()
					defer h.EndFrame()
					anchor := control.Button(c, "Profile", control.ButtonProps{})
					card := HoverCard
					if native {
						card = NativeHoverCard
					}
					if err := card(c, h, "profile", anchor, HoverCardProps{Label: "User profile"}, func(child *ui.Context) { control.Button(child, "Visit profile", control.ButtonProps{}) }); err != nil {
						t.Fatal(err)
					}
				}, 420, 220)
				parent.Key(0, ui.KeyTab)
				parent.Key(0, ui.KeyDown)
				if b.focuses != 1 {
					t.Fatalf("native focus requests=%d", b.focuses)
				}
				parent.SetWindowActive(false)
				if !h.IsOpen("profile") {
					t.Fatal("parent blur cancelled explicit child keyboard entry")
				}
				renderChild := false
				child := ui.NewTester(func(c *ui.Context) {
					if renderChild {
						b.surfaces[0].view(c)
					}
				}, 320, 180)
				child.SetWindowActive(false)
				renderChild = true
				child.Frame()
				parent.Frame()
				if !h.IsOpen("profile") {
					t.Fatal("inactive first child frame cancelled keyboard transfer")
				}
				child.Advance(300 * time.Millisecond)
				parent.Advance(300 * time.Millisecond)
				if child.FramePending() || parent.FramePending() {
					t.Fatal("pending keyboard transfer scheduled idle frames")
				}
				if completed {
					child.SetWindowActive(true)
					parent.Frame()
					if !h.IsOpen("profile") {
						t.Fatal("completed keyboard transfer lost its child")
					}
				}
				b.applicationInactive = true
				child.SetWindowActive(false)
				parent.Frame()
				if h.IsOpen("profile") || b.surfaces[0].closes != 1 {
					t.Fatal("application deactivation retained the keyboard child")
				}
				parent.Advance(time.Second)
				if parent.FramePending() {
					t.Fatal("dismissed keyboard transfer left idle frames")
				}
			})
		}
	}
}

func TestHoverCardKeyboardTransferDoesNotAssumeUnknownApplicationIsActive(t *testing.T) {
	b := &hoverBackend{}
	// Expose only the required Backend methods, not ApplicationActive.
	h := NewHostWithBackend(struct{ Backend }{b})
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		h.BeginFrame()
		defer h.EndFrame()
		anchor := control.Button(c, "Profile", control.ButtonProps{})
		if err := NativeHoverCard(c, h, "profile", anchor, HoverCardProps{}, func(child *ui.Context) { ui.Text(child, "Details") }); err != nil {
			t.Fatal(err)
		}
	}, 420, 220)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyDown)
	if b.focuses != 1 {
		t.Fatal("keyboard did not request native child focus")
	}
	parent.SetWindowActive(false)
	if h.IsOpen("profile") || b.surfaces[0].closes != 1 {
		t.Fatal("unknown application activity kept the inactive child alive")
	}
}

func TestHoverCardAppDeactivationAndNativeStyle(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	tokens := theme.Preset("violet", true)
	tokens.Foreground = ui.RGB(12, 34, 56)
	parent := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(tokens.Theme())
		h.BeginFrame()
		defer h.EndFrame()
		ui.Column(c).Padding(20).Children(func() {
			anchor := control.Button(c, "Profile", control.ButtonProps{})
			if err := NativeHoverCard(c, h, "card", anchor, HoverCardProps{Label: "Platform preview", OpenDelay: -1}, func(child *ui.Context) { ui.Text(child, "Platform content") }); err != nil {
				t.Fatal(err)
			}
		})
	}, 420, 220)
	moveOver(t, parent, "Profile")
	if len(b.surfaces) != 1 {
		t.Fatal("native card did not open")
	}
	var childTheme ui.Theme
	child := ui.NewTester(func(c *ui.Context) { b.surfaces[0].view(c); childTheme = *c.Theme() }, 320, 180)
	child.SetWindowActive(false)
	if childTheme.Text == tokens.Foreground {
		t.Fatal("native card inherited shadcn theme")
	}
	if b.surfaces[0].spec.SystemPopover {
		t.Fatal("hover preview used a focus-stealing NSPopover")
	}
	moveOver(t, child, "Platform content")
	parent.Frame()
	parent.SetWindowActive(false)
	if h.IsOpen("card") {
		t.Fatal("stale pointer hover kept card after app deactivation")
	}
}

func TestHoverCardTabEntryAndBackwardReturn(t *testing.T) {
	b := &hoverBackend{}
	h := NewHostWithBackend(b)
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		h.BeginFrame()
		defer h.EndFrame()
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			anchor := control.Button(c, "Trigger", control.ButtonProps{})
			if err := HoverCard(c, h, "card", anchor, HoverCardProps{Label: "Details"}, func(child *ui.Context) { control.Button(child, "Child action", control.ButtonProps{}) }); err != nil {
				t.Fatal(err)
			}
			control.Button(c, "After trigger", control.ButtonProps{})
		})
	}, 420, 220)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyTab)
	if b.focuses != 1 || parent.Focused("After trigger") {
		t.Fatal("Tab bypassed opened hover content")
	}
	child := ui.NewTester(b.surfaces[0].view, 320, 150)
	child.Key(ui.Shift, ui.KeyTab)
	parent.Frame()
	if h.IsOpen("card") || !parent.Focused("Trigger") {
		t.Fatal("Shift+Tab from entry group did not return to trigger")
	}
}

func TestHoverMissingHostErrorsOnlyWhenOpening(t *testing.T) {
	var seen error
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Padding(20).Children(func() {
			anchor := control.Button(c, "Trigger", control.ButtonProps{})
			if err := Tooltip(c, nil, "tip", anchor, "Hint", TooltipProps{}); err != nil {
				seen = err
			}
		})
	}, 420, 220)
	if seen != nil {
		t.Fatal("closed tooltip required provider")
	}
	moveOver(t, parent, "Trigger")
	if seen == nil {
		t.Fatal("opening did not report missing Host")
	}
	if parent.HasText("Hint") {
		t.Fatal("missing provider silently drew parent-window fallback")
	}
}

func TestNonInteractiveHoverCardCannotReceiveChildActions(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	actions := 0
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		h.BeginFrame()
		defer h.EndFrame()
		ui.Column(c).Padding(20).Children(func() {
			anchor := control.Button(c, "Trigger", control.ButtonProps{})
			if err := HoverCard(c, h, "card", anchor, HoverCardProps{NonInteractive: true, OpenDelay: -1, CloseDelay: -1}, func(child *ui.Context) {
				if control.Button(child, "Preview action", control.ButtonProps{}).Clicked() {
					actions++
				}
			}); err != nil {
				t.Fatal(err)
			}
		})
	}, 420, 220)
	moveOver(t, parent, "Trigger")
	if len(b.surfaces) != 1 || b.surfaces[0].spec.Focusable || !b.surfaces[0].spec.IgnoreMouseEvents {
		t.Fatalf("noninteractive card spec %+v", b.surfaces)
	}
	child := ui.NewTester(b.surfaces[0].view, 320, 150)
	button, ok := child.AccessByRole(ui.RoleButton, "Preview action")
	if !ok || !button.Disabled {
		t.Fatal("noninteractive preview exposed enabled action")
	}
	_ = child.Click("Preview action")
	if actions != 0 {
		t.Fatal("noninteractive preview action ran")
	}
	parent.Move(400, 200)
	if h.IsOpen("card") {
		t.Fatal("noninteractive card remained open after parent leave")
	}
}
