package desktop

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type hoverBackend struct {
	fakeBackend
	focuses             int
	applicationInactive *ui.Signal[bool]
}
type hoverSurface struct {
	*fakeSurface
	backend *hoverBackend
}

func (b *hoverBackend) Open(s Spec, view func(), closed func()) (Surface, error) {
	surface, err := b.fakeBackend.Open(s, view, closed)
	if err != nil {
		return nil, err
	}
	return &hoverSurface{fakeSurface: surface.(*fakeSurface), backend: b}, nil
}
func (s *hoverSurface) Focus() { s.backend.focuses++ }
func (b *hoverBackend) ApplicationActive() bool {
	return b.applicationInactive == nil || !b.applicationInactive.Get()
}

type focusedHoverBackend struct {
	hoverBackend
	childFocused *ui.Signal[bool]
}
type focusedHoverSurface struct {
	Surface
	backend *focusedHoverBackend
}

func (b *focusedHoverBackend) Open(spec Spec, view func(), closed func()) (Surface, error) {
	surface, err := b.hoverBackend.Open(spec, view, closed)
	if err != nil {
		return nil, err
	}
	return &focusedHoverSurface{Surface: surface, backend: b}, nil
}
func (s *focusedHoverSurface) IsFocused() bool {
	return s.backend.childFocused != nil && s.backend.childFocused.Get()
}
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
	view.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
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
			parent := ui.NewTester(func() {
				c := ui.Current()
				c.SetZoom(1.5)

				anchor := ui.Button("Track tooltip").Style(style.Position(style.Absolute), style.Left(20), style.Top(32), style.Width(100), style.Height(42)).Style(style.X(12), style.Y(8))
				if err := build(host, "track", anchor, "Follow the pointer", TooltipProps{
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
			parent.MoveTo(ui.Point{X: 90, Y: 78})
			if len(backend.surfaces) != 0 {
				t.Fatal("cursor tracking skipped the opening delay")
			}
			parent.MoveTo(ui.Point{X: 102, Y: 84})
			parent.Advance(50 * time.Millisecond)
			if len(backend.surfaces) != 1 {
				t.Fatal("hover did not open one native tooltip")
			}
			surface := backend.surfaces[0]
			if got, want := surface.spec.Anchor, wantAnchor(102, 84); got != want || !surface.spec.IgnoreMouseEvents {
				t.Fatalf("native anchor=%+v, want %+v on a pointer-transparent window", got, want)
			}
			parent.MoveTo(ui.Point{X: 150, Y: 108})
			if got, want := surface.spec.Anchor, wantAnchor(150, 108); got != want || len(backend.surfaces) != 1 {
				t.Fatalf("pointer move anchor=%+v, want %+v without reopening", got, want)
			}
			moves := surface.moves
			parent.Frame()
			if surface.moves != moves {
				t.Fatal("an unmoved pointer repeatedly repositioned the tooltip")
			}
			parent.MoveTo(ui.Point{X: 396, Y: 210})
			if got, want := surface.spec.Anchor, wantAnchor(150, 108); got != want || !host.IsOpen("track") {
				t.Fatalf("close delay moved away from the last point on its anchor or closed early: %+v, want %+v", got, want)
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
			parent.MoveTo(ui.Point{X: 120, Y: 96})
			if backend.surfaces[1].spec.Anchor != keyboardAnchor || !slices.Equal(events, []bool{true, false, true}) {
				t.Fatalf("hover changed the keyboard-opened anchor or emitted extra changes: %+v", events)
			}
		})
	}
}

func TestTooltipHoverDelayCancellationReentryAndContentRefresh(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	text := ui.NewSignal("Helpful tip")
	disabled := ui.NewSignal(false)
	revision := ui.NewSignal(uint64(0))
	var popupErr error
	var events []bool
	p := TooltipProps{OpenDelay: 200 * time.Millisecond, CloseDelay: 100 * time.Millisecond, OnOpenChange: func(open bool) { events = append(events, open) },
		DescriptionSource: text.Get, DisabledSource: disabled.Get, RevisionSource: revision.Get}
	parent := ui.NewTester(func() {
		theme.Apply()

		ui.Column().Style(style.Padding(20)).Children(func() {
			anchor := control.Button("Trigger", control.ButtonProps{})
			popupErr = Tooltip(h, "tip", anchor, text.Peek(), p)
		})
	}, 420, 220)
	moveOver(t, parent, "Trigger")
	parent.Advance(167 * time.Millisecond)
	if len(b.surfaces) != 0 {
		t.Fatal("tooltip opened before delay")
	}
	parent.MoveTo(ui.Point{X: 400, Y: 200})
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
	if parent.HasText(text.Peek()) {
		t.Fatal("tooltip content painted into parent")
	}
	child := ui.NewTester(surface.view, 220, 50)
	if !child.HasText(text.Peek()) {
		t.Fatal("child omitted tooltip content")
	}
	if _, ok := child.AccessByRole(ui.RoleTooltip, text.Peek()); !ok {
		t.Fatal("tooltip native role absent")
	}
	parent.Frame()
	parent.Frame()
	surface.invalidates = 0
	text.Set("Updated tip")
	revision.Set(1)
	parent.Frame()
	if surface.invalidates != 1 {
		t.Fatalf("text change redraws=%d", surface.invalidates)
	}
	child.Frame()
	if !child.HasText(text.Peek()) {
		t.Fatal("open tooltip retained old text")
	}
	parent.Frame()
	if surface.invalidates != 1 {
		t.Fatal("stable tooltip invalidated child again")
	}
	parent.MoveTo(ui.Point{X: 400, Y: 200})
	parent.Advance(60 * time.Millisecond)
	moveOver(t, parent, "Trigger")
	parent.Advance(200 * time.Millisecond)
	if !h.IsOpen("tip") || len(b.surfaces) != 1 {
		t.Fatal("re-entry did not cancel close")
	}
	disabled.Set(true)
	parent.Frame()
	if h.IsOpen("tip") || surface.closes != 1 {
		t.Fatal("disabled tooltip was retained")
	}
	if !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("open-change events %v", events)
	}
	parent.Advance(5 * time.Second)
	if parent.FrameRequested() {
		t.Fatal("closed tooltip scheduled idle frames")
	}
}

func TestTooltipKeyboardEscapeSuppressionAndInactiveWindow(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	parent := ui.NewTester(func() {
		theme.Apply()

		ui.Column().Style(style.Padding(20), style.Gap(12)).Children(func() {
			anchor := control.Button("Trigger", control.ButtonProps{})
			if err := Tooltip(h, "tip", anchor, "Keyboard tip", TooltipProps{OpenDelay: time.Second}); err != nil {
				t.Fatal(err)
			}
			control.Button("Next control", control.ButtonProps{})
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

func TestTooltipAllowsInactiveHoverAndReopensAfterOwnerHides(t *testing.T) {
	backend := &hoverBackend{applicationInactive: ui.NewSignal(true)}
	host := NewHostWithBackend(backend)
	parent := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20), style.Gap(12)).Children(func() {
			anchor := ui.Button("Selection action")
			if err := Tooltip(host, "selection", anchor, "Selection hint", TooltipProps{
				AllowInactiveHover: true, OpenDelay: 50 * time.Millisecond, CloseDelay: 75 * time.Millisecond,
			}); err != nil {
				t.Fatal(err)
			}
			regular := ui.Button("Regular action")
			if err := Tooltip(host, "regular", regular, "Regular hint", TooltipProps{}); err != nil {
				t.Fatal(err)
			}
		})
	}, 420, 220)

	parent.SetWindowActive(false)
	parent.Key(0, ui.KeyTab)
	parent.Advance(time.Second)
	if host.IsPresent("selection") {
		t.Fatal("keyboard focus opened a tooltip in an inactive owner")
	}
	parent.SetWindowActive(true)
	moveOver(t, parent, "Regular action")
	parent.Advance(time.Second)
	if host.IsPresent("regular") || host.IsPresent("selection") {
		t.Fatal("default hover or retained keyboard focus opened a tooltip in a background app")
	}
	parent.SetWindowActive(false)
	moveOver(t, parent, "Selection action")
	if host.IsPresent("selection") {
		t.Fatal("inactive hover skipped the open delay")
	}
	parent.Advance(50 * time.Millisecond)
	if !host.IsOpen("selection") || len(backend.surfaces) != 1 {
		t.Fatal("inactive hover did not open the tooltip")
	}
	first := backend.surfaces[0]
	if first.spec.Focusable || !first.spec.ShowInactive || !first.spec.IgnoreMouseEvents || backend.focuses != 0 {
		t.Fatalf("inactive tooltip changed focus or pointer input: %+v", first.spec)
	}

	parent.MoveTo(ui.Point{X: 400, Y: 200})
	if !host.IsOpen("selection") {
		t.Fatal("pointer leave skipped the close delay")
	}
	parent.Advance(75 * time.Millisecond)
	if host.IsPresent("selection") {
		t.Fatal("inactive tooltip stayed open after pointer leave")
	}
	moveOver(t, parent, "Selection action")
	parent.Advance(50 * time.Millisecond)
	if !host.IsOpen("selection") || len(backend.surfaces) != 2 {
		t.Fatal("hover re-entry did not reopen the tooltip")
	}
	second := backend.surfaces[1]
	host.closeOnHide()
	if host.IsPresent("selection") || second.closes != 1 {
		t.Fatal("hiding the owner retained the tooltip surface")
	}

	parent.SetWindowHidden(true)
	parent.MoveTo(ui.Point{X: 400, Y: 200})
	moveOver(t, parent, "Selection action")
	parent.Advance(time.Second)
	if host.IsPresent("selection") {
		t.Fatal("hover opened a tooltip on a hidden owner")
	}
	parent.MoveTo(ui.Point{X: 400, Y: 200})
	parent.SetWindowHidden(false)
	moveOver(t, parent, "Selection action")
	parent.Advance(50 * time.Millisecond)
	if !host.IsOpen("selection") || len(backend.surfaces) != 3 {
		t.Fatal("showing the owner again lost its tooltip registration")
	}
}

func TestTooltipPressCancelsOpeningAndRearmsAfterPointerReentry(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%t", native), func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			var events []bool
			activations := 0
			parent := ui.NewTester(func() {
				c := ui.Current()
				c.DisableAnimations()

				ui.Column().Style(style.Padding(20)).Children(func() {
					anchor := control.Button("Trigger", control.ButtonProps{})
					anchor.OnClick(func() {
						activations++
					})
					build := Tooltip
					if native {
						build = NativeTooltip
					}
					p := TooltipProps{OpenDelay: 150 * time.Millisecond, CloseDelay: time.Second, OnOpenChange: func(open bool) { events = append(events, open) }}
					if err := build(h, "tip", anchor, "Details", p); err != nil {
						t.Fatal(err)
					}
				})
			}, 420, 200)
			anchor, ok := parent.AccessByRole(ui.RoleButton, "Trigger")
			if !ok || anchor.Description != "Details" {
				t.Fatalf("native description missing: %+v", anchor)
			}
			x, y := anchor.Bounds.X+anchor.Bounds.W/2, anchor.Bounds.Y+anchor.Bounds.H/2
			parent.MoveTo(ui.Point{X: x, Y: y})
			parent.Advance(50 * time.Millisecond)
			parent.Press(ui.Point{X: x, Y: y}, 0)
			parent.Advance(time.Second)
			if h.IsOpen("tip") || len(events) != 0 || activations != 0 {
				t.Fatalf("press did not cancel the pending tooltip: open=%t events=%v clicks=%d", h.IsOpen("tip"), events, activations)
			}
			parent.Release(ui.Point{X: x, Y: y})
			if activations != 1 || !parent.Focused("Trigger") || h.IsOpen("tip") {
				t.Fatal("tooltip interrupted native activation or reopened on release")
			}
			parent.MoveTo(ui.Point{X: 400, Y: 180})
			parent.MoveTo(ui.Point{X: x, Y: y})
			parent.Advance(117 * time.Millisecond)
			if h.IsOpen("tip") {
				t.Fatal("mouse-acquired focus skipped the hover delay")
			}
			parent.Advance(time.Millisecond)
			if !h.IsOpen("tip") || !parent.Focused("Trigger") {
				t.Fatal("re-entry did not restore the tooltip with pointer focus retained")
			}
			parent.Press(ui.Point{X: x, Y: y}, 0)
			if h.IsOpen("tip") || !slices.Equal(events, []bool{true, false}) || activations != 1 {
				t.Fatalf("open tooltip did not close on press: open=%t events=%v clicks=%d", h.IsOpen("tip"), events, activations)
			}
			parent.Release(ui.Point{X: x, Y: y})
			parent.Advance(time.Second)
			if activations != 2 || h.IsOpen("tip") || parent.FrameRequested() {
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
			r := ui.NewTesterWith(func() {
				c := ui.Current()
				c.DisableAnimations()

				anchor := ui.Button("Share")
				anchor.OnClick(func() {
					clicks++
				})
				if err := Tooltip(h, "share", anchor, "Share details", TooltipProps{
					TrackCursorAxis: TooltipCursorBoth, OnOpenChange: func(open bool) { changes = append(changes, open) },
				}); err != nil {
					t.Fatal(err)
				}
				ui.Button("After")
			}, 360, 180, ui.TesterOptions{Preferences: prefs})
			trigger, ok := r.AccessByRole(ui.RoleButton, "Share")
			if !ok || trigger.Description != "Share details" {
				t.Fatalf("missing accessible description: %+v", trigger)
			}
			x, y := trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2
			r.Touch(1, ui.TouchBegan, ui.Point{X: x, Y: y})
			touchOnly := scenario == "touch only"
			if touchOnly {
				r.FingerDown(ui.Point{X: x, Y: y})
			} else {
				// This backend keeps its compatibility pointer at the tap
				// location instead of synthesizing a pointer-leave event.
				r.UsePointer(ui.PointerTouch, .5)
				r.Press(ui.Point{X: x, Y: y}, 0)
			}
			r.Advance(time.Second)
			r.Touch(1, ui.TouchEnded, ui.Point{X: x, Y: y})
			if touchOnly {
				r.FingerUp(ui.Point{X: x, Y: y})
			} else {
				r.Release(ui.Point{X: x, Y: y})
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
				r.MoveTo(ui.Point{X: x + 2, Y: y})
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
			parent := ui.NewTester(func() {
				c := ui.Current()
				c.DisableAnimations()

				ui.Column().Style(style.Padding(20)).Children(func() {
					anchor := control.Button("Trigger", control.ButtonProps{})
					anchor.OnClick(func() {
						activations++
					})
					build := TooltipWith
					if native {
						build = NativeTooltipWith
					}
					p := TooltipProps{Description: "Details", KeepOpenOnPress: true, OnOpenChange: func(open bool) { events = append(events, open) }}
					if err := build(h, "tip", anchor, p, func() { ui.Text("Rich details") }); err != nil {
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
			parent.Press(ui.Point{X: x, Y: y}, 0)
			if !h.IsOpen("tip") || activations != 1 {
				t.Fatal("pointer press dismissed the opted-in tooltip or activated the button early")
			}
			parent.Release(ui.Point{X: x, Y: y})
			if !h.IsOpen("tip") || activations != 2 || !slices.Equal(events, []bool{true}) {
				t.Fatalf("pointer activation disturbed the tooltip: events=%v clicks=%d", events, activations)
			}
			parent.Key(0, ui.KeyEscape)
			parent.Advance(time.Second)
			if h.IsOpen("tip") || !parent.Focused("Trigger") || !slices.Equal(events, []bool{true, false}) || parent.FrameRequested() {
				t.Fatalf("Escape did not dismiss the opted-in tooltip: events=%v", events)
			}
		})
	}
}

func TestTooltipPressInAnchorChildrenLeavesTheNativeButtonInControl(t *testing.T) {
	h := NewHostWithBackend(&fakeBackend{})
	clicked := 0
	r := ui.NewTester(func() {
		c := ui.Current()
		c.DisableAnimations()

		ui.Column().Style(style.Padding(20)).Children(func() {
			wrapper := ui.Box().Style(style.Padding(8)).Children(func() {
				control.Button("Child button", control.ButtonProps{}).OnClick(func() {
					clicked++
				})
			})
			if err := Tooltip(h, "wrapper", wrapper, "Wrapper details", TooltipProps{}); err != nil {
				t.Fatal(err)
			}
		})
	}, 420, 200)
	button, _ := r.AccessByRole(ui.RoleButton, "Child button")
	x, y := button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2
	r.MoveTo(ui.Point{X: x, Y: y})
	if !h.IsOpen("wrapper") {
		t.Fatal("hovering the descendant did not show the wrapper tooltip")
	}
	r.Press(ui.Point{X: x, Y: y}, 0)
	if h.IsOpen("wrapper") || clicked != 0 {
		t.Fatal("press on a descendant did not dismiss the tooltip")
	}
	r.Release(ui.Point{X: x, Y: y})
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
				hoverOnly := ui.NewSignal(true)
				parent := ui.NewTester(func() {
					theme.Apply()

					ui.Column().Style(style.Padding(20)).Children(func() {
						anchor := control.Button("Trigger", control.ButtonProps{})
						p := TooltipProps{HoverOnlySource: hoverOnly.Get, Description: "Helpful hint", OpenDelay: 200 * time.Millisecond, CloseDelay: 100 * time.Millisecond}
						content := func() { ui.Text("Helpful hint") }
						var err error
						switch {
						case native && rich:
							err = NativeTooltipWith(h, "tip", anchor, p, content)
						case native:
							err = NativeTooltip(h, "tip", anchor, "Helpful hint", p)
						case rich:
							err = TooltipWith(h, "tip", anchor, p, content)
						default:
							err = Tooltip(h, "tip", anchor, "Helpful hint", p)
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
				parent.Advance(167 * time.Millisecond)
				if h.IsOpen("tip") {
					t.Fatal("retained focus bypassed the hover delay")
				}
				parent.Advance(time.Millisecond)
				if !h.IsOpen("tip") {
					t.Fatal("hover did not open the focused trigger's tooltip")
				}
				parent.MoveTo(ui.Point{X: 400, Y: 200})
				parent.Advance(67 * time.Millisecond)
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
				parent.MoveTo(ui.Point{X: 400, Y: 200})
				moveOver(t, parent, "Trigger")
				parent.Advance(200 * time.Millisecond)
				if !h.IsOpen("tip") || !parent.Focused("Trigger") {
					t.Fatal("pointer re-entry did not rearm while keyboard focus stayed put")
				}
				parent.MoveTo(ui.Point{X: 400, Y: 200})
				parent.Advance(120 * time.Millisecond)
				// Props can restore the default focus behavior on the same trigger.
				hoverOnly.Set(false)
				parent.Frame()
				if !h.IsOpen("tip") || !parent.Focused("Trigger") {
					t.Fatal("default focus opening was not restored")
				}
				hoverOnly.Set(true)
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
			tokens.Foreground = style.RGB(12, 34, 56)
			parent := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(tokens.Theme())

				ui.Column().Style(style.Padding(20)).Children(func() {
					anchor := control.Button("Trigger", control.ButtonProps{})
					var err error
					if native {
						err = NativeTooltip(h, "tip", anchor, "Description", TooltipProps{})
					} else {
						err = Tooltip(h, "tip", anchor, "Description", TooltipProps{})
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
			child := ui.NewTester(func() { c := ui.Current(); b.surfaces[0].view(); childTheme = *c.Theme() }, 240, 50)
			if native && childTheme.Text == tokens.Foreground {
				t.Fatal("native tooltip inherited shadcn theme")
			}
			if !native && childTheme.Text != tokens.Foreground {
				t.Fatal("shadcn tooltip lost parent tokens")
			}
			child.Advance(400 * time.Millisecond)
			if child.FrameRequested() {
				t.Fatal("tooltip animation did not settle")
			}
		})
	}
}

func TestNativeTooltipPaintsPlatformInverseFallbackAndExplicitColors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		native     *ui.Theme
		fill, text style.Color
	}{
		{name: "light defaults", native: ui.LightTheme(), fill: ui.LightTheme().Text, text: ui.LightTheme().Background},
		{name: "dark defaults", native: ui.DarkTheme(), fill: ui.DarkTheme().Text, text: ui.DarkTheme().Background},
		{name: "explicit inverse", native: func() *ui.Theme {
			n := ui.LightTheme()
			n.Inverse = style.RGB(21, 57, 93)
			n.InverseText = style.RGB(249, 225, 173)
			return n
		}(), fill: style.RGB(21, 57, 93), text: style.RGB(249, 225, 173)},
		{name: "explicit fill only", native: func() *ui.Theme { n := ui.LightTheme(); n.Inverse = style.RGB(21, 57, 93); return n }(), fill: style.RGB(21, 57, 93), text: ui.LightTheme().Background},
		{name: "explicit text only", native: func() *ui.Theme { n := ui.LightTheme(); n.InverseText = style.RGB(249, 225, 173); return n }(), fill: ui.LightTheme().Text, text: style.RGB(249, 225, 173)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			parent := ui.NewTester(func() {
				theme.Apply()

				ui.Column().Style(style.Padding(20)).Children(func() {
					anchor := control.Button("Trigger", control.ButtonProps{})
					if err := NativeTooltip(h, "tip", anchor, "MMMM WWWW", TooltipProps{}); err != nil {
						t.Fatal(err)
					}
				})
			}, 420, 220)
			parent.Key(0, ui.KeyTab)
			if len(b.surfaces) != 1 {
				t.Fatal("native tooltip was not opened")
			}
			child := ui.NewTester(func() { c := ui.Current(); c.SetTheme(tc.native); b.surfaces[0].view() }, 240, 60)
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
			open, visible := ui.NewSignal(false), ui.NewSignal(true)
			var events []bool
			build := HoverCard
			if native {
				build = NativeHoverCard
			}
			parent := ui.NewTester(func() {

				ui.Show(visible, func() {
					anchor := ui.Button("Card anchor").Style(style.Position(style.Absolute), style.Left(32), style.Top(32), style.Width(112), style.Height(36))
					if err := build(host, "bound", anchor, HoverCardProps{
						Open: open, DefaultOpen: true, OpenDelay: 20 * time.Millisecond, CloseDelay: 30 * time.Millisecond,
						OnOpenChange: func(next bool) {
							if open.Get() != next {
								t.Fatal("callback observed stale bound state")
							}
							events = append(events, next)
						},
					}, func() { ui.Text("Preview content") }); err != nil {
						t.Fatal(err)
					}
				})
			}, 420, 220)
			if open.Get() || host.IsOpen("bound") || len(backend.surfaces) != 0 {
				t.Fatal("DefaultOpen overrode a false bound value")
			}
			open.Set(true)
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
			if open.Get() || host.IsOpen("bound") || !slices.Equal(events, []bool{false}) {
				t.Fatalf("native dismissal did not write the bound state once: open=%t events=%v", open.Get(), events)
			}
			child.Frame()
			child.Advance(200 * time.Millisecond)
			parent.Frame()
			if first.closes != 1 || !slices.Equal(events, []bool{false}) {
				t.Fatal("native exit was reversed or sent a duplicate close")
			}
			moveOver(t, parent, "Card anchor")
			parent.Advance(21 * time.Millisecond)
			if !open.Get() || !host.IsOpen("bound") || !slices.Equal(events, []bool{false, true}) {
				t.Fatal("hover did not update the binding and emit its open transition")
			}
			parent.MoveTo(ui.Point{X: 390, Y: 205})
			parent.Advance(31 * time.Millisecond)
			if open.Get() || host.IsOpen("bound") || !slices.Equal(events, []bool{false, true, false}) {
				t.Fatal("ordinary timeouts no longer close a bound preview")
			}
			open.Set(true)
			parent.Frame()
			open.Set(false)
			parent.Frame()
			if host.IsOpen("bound") || len(events) != 3 {
				t.Fatal("explicit close reported a user event")
			}
			open.Set(true)
			parent.Frame()
			first.onClosed()
			parent.Frame()
			if !open.Get() || !host.IsOpen("bound") || len(events) != 3 {
				t.Fatal("a stale native close event changed the reopened preview")
			}
			visible.Set(false)
			parent.Frame()
			if open.Get() || host.IsPresent("bound") || len(events) != 3 {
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
			key := func() string { return "profile" + router.Path() }
			build := HoverCard
			if native {
				build = NativeHoverCard
			}
			var changes []bool
			parent := ui.NewTester(func() {
				c := ui.Current()
				c.DisableAnimations()

				router.View(func(_ *ui.Route) {
					ui.Column().Style(style.Padding(24), style.Gap(12)).Children(func() {
						trigger := ui.Link("Read profile", "/profile")
						if err := build(host, key(), trigger, HoverCardProps{OpenDelay: 60 * time.Millisecond, CloseDelay: -1,
							OnOpenChange: func(next bool) { changes = append(changes, next) }}, func() {
							ui.Button("Profile action")
						}); err != nil {
							t.Fatal(err)
						}
						ui.Button("After link")
					})
				})
			}, 420, 220)
			link, ok := parent.AccessByRole(ui.RoleLink, "Read profile")
			if !ok {
				t.Fatal("missing link")
			}
			x, y := link.Bounds.X+link.Bounds.W/2, link.Bounds.Y+link.Bounds.H/2
			parent.MoveTo(ui.Point{X: x, Y: y})
			parent.Advance(10 * time.Millisecond)
			parent.Touch(1, ui.TouchBegan, ui.Point{X: x, Y: y})
			parent.FingerDown(ui.Point{X: x, Y: y})
			parent.Advance(100 * time.Millisecond)
			parent.Touch(1, ui.TouchEnded, ui.Point{X: x, Y: y})
			parent.FingerUp(ui.Point{X: x, Y: y})
			if router.Location() != "/profile" || len(changes) != 0 || len(backend.surfaces) != 0 {
				t.Fatalf("tap routed to %q and showed preview activity %v", router.Location(), changes)
			}
			parent.Key(0, ui.KeyTab)
			if !parent.Focused("Read profile") {
				parent.Key(ui.Shift, ui.KeyTab)
			}
			if !host.IsOpen(key()) || !parent.Focused("Read profile") {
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
			parent.MoveTo(ui.Point{X: x + 2, Y: y})
			if host.IsOpen(key()) {
				t.Fatal("mouse movement bypassed the hover delay")
			}
			parent.Advance(60 * time.Millisecond)
			if !host.IsOpen(key()) {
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
			const key = "profile"
			var changes []bool
			onOpen := func(open bool) { changes = append(changes, open) }
			parent := ui.NewTester(func() {
				c := ui.Current()
				c.DisableAnimations()

				ui.Column().Style(style.Width(300), style.Height(180)).Children(func() {
					anchor := ui.Button("Profile link").Role(ui.RoleLink).OnClick(func() { router.Push("/profile") }).Style(style.Position(style.Absolute), style.Left(80), style.Top(44), style.Width(125), style.Height(40))
					var err error
					if kind == "hover-card" {
						err = HoverCard(host, key, anchor, HoverCardProps{
							OpenDelay: 60 * time.Millisecond, OnOpenChange: onOpen,
						}, func() { ui.Text("Profile preview") })
					} else {
						err = Tooltip(host, key, anchor, "Profile hint", TooltipProps{
							KeepOpenOnPress: true, OpenDelay: 60 * time.Millisecond, OnOpenChange: onOpen,
						})
					}
					if err != nil {
						t.Fatal(err)
					}

				})
			}, 360, 240)
			link, ok := parent.AccessByRole(ui.RoleLink, "Profile link")
			if !ok {
				t.Fatal("missing link")
			}
			x, y := link.Bounds.X-2, link.Bounds.Y+link.Bounds.H/2
			parent.FingerDown(ui.Point{X: x, Y: y})
			parent.Advance(350 * time.Millisecond)
			if host.IsOpen(key) || len(backend.surfaces) != 0 || len(changes) != 0 {
				t.Fatalf("touch reach opened a mouse preview: %v", changes)
			}
			parent.FingerUp(ui.Point{X: x, Y: y})
			if router.Location() != "/profile" || len(changes) != 0 {
				t.Fatalf("aimed tap should navigate without a preview: location=%q changes=%v", router.Location(), changes)
			}
			parent.MoveTo(ui.Point{X: x + 24, Y: link.Bounds.Y + link.Bounds.H/2})
			parent.Advance(80 * time.Millisecond)
			if !host.IsOpen(key) || !slices.Equal(changes, []bool{true}) {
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
	parent := ui.NewTester(func() {

		if err := NativeTooltip(host, "default", ui.Button("Hint anchor"), "Helpful tip", TooltipProps{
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
	parent := ui.NewTester(func() {

		if err := HoverCard(host, "default", ui.Button("Card anchor"), HoverCardProps{
			DefaultOpen: defaultOpen, OnOpenChange: func(next bool) { events = append(events, next) },
		}, func() { ui.Text("Preview content") }); err != nil {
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
	parent := ui.NewTester(func() {
		theme.Apply()

		ui.Column().Style(style.Padding(20)).Children(func() {
			anchor := control.Button("Profile", control.ButtonProps{})
			if err := HoverCard(h, "profile", anchor, HoverCardProps{Label: "Profile preview", Width: 320, OpenDelay: 100 * time.Millisecond, CloseDelay: 150 * time.Millisecond}, func() {
				ui.Text("Details")
				control.Button("Visit profile", control.ButtonProps{})
			}); err != nil {
				t.Fatal(err)
			}
		})
	}, 420, 220)
	moveOver(t, parent, "Profile")
	parent.Advance(65 * time.Millisecond)
	if len(b.surfaces) != 0 {
		t.Fatal("card opened before hover delay")
	}
	// Both MoveTo and Advance also render one 16 ms test frame.
	parent.Advance(20 * time.Millisecond)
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
	parent.MoveTo(ui.Point{X: 400, Y: 200})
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
	child.MoveTo(ui.Point{X: 600, Y: 400})
	parent.Frame()
	parent.Advance(115 * time.Millisecond)
	if !h.IsOpen("profile") {
		t.Fatal("child leave closed before delay")
	}
	parent.Advance(20 * time.Millisecond)
	parent.Frame()
	if h.IsOpen("profile") || surface.closes != 1 {
		t.Fatal("card did not close after leaving both windows")
	}
	parent.Advance(3 * time.Second)
	if parent.FrameRequested() {
		t.Fatal("closed card left an idle timer loop")
	}
}

func TestHoverCardPointerLeaveClosesWhileChildRemainsDrawnActive(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%v", native), func(t *testing.T) {
			b := &hoverBackend{}
			h := NewHostWithBackend(b)
			parent := ui.NewTester(func() {
				theme.Apply()

				anchor := control.Button("Profile", control.ButtonProps{})
				card := HoverCard
				if native {
					card = NativeHoverCard
				}
				if err := card(h, "profile", anchor, HoverCardProps{OpenDelay: -1, CloseDelay: 50 * time.Millisecond}, func() {
					control.Button("Preview action", control.ButtonProps{})
				}); err != nil {
					t.Fatal(err)
				}
			}, 420, 220)
			moveOver(t, parent, "Profile")
			if len(b.surfaces) != 1 || b.focuses != 0 {
				t.Fatal("pointer opening did not create an inactive child")
			}
			drawnActive := false
			child := ui.NewTester(func() {
				c := ui.Current()
				drawnActive = c.WindowActive().Get()
				b.surfaces[0].view()
			}, 320, 180)
			if !drawnActive {
				t.Fatal("regression requires the drawn-active state inherited from an active parent")
			}
			moveOver(t, child, "Preview action")
			parent.MoveTo(ui.Point{X: 400, Y: 200})
			parent.Frame()
			parent.Advance(100 * time.Millisecond)
			if !h.IsOpen("profile") {
				t.Fatal("pointer inside the child failed to keep the card open")
			}
			child.MoveTo(ui.Point{X: 600, Y: 400})
			parent.Frame()
			parent.Advance(51 * time.Millisecond)
			if h.IsOpen("profile") || b.surfaces[0].closes != 1 || b.focuses != 0 {
				t.Fatal("drawn-active child kept a pointer-only card after both pointers left")
			}
			parent.Advance(time.Second)
			if parent.FrameRequested() {
				t.Fatal("pointer leave left an idle timer loop")
			}
		})
	}
}

func TestHoverCardUsesRealChildFocusThenClosesAfterFocusAndPointerLeave(t *testing.T) {
	b := &focusedHoverBackend{childFocused: ui.NewSignal(false)}
	h := NewHostWithBackend(b)
	parent := ui.NewTester(func() {
		theme.Apply()

		anchor := control.Button("Profile", control.ButtonProps{})
		if err := HoverCard(h, "profile", anchor, HoverCardProps{OpenDelay: -1, CloseDelay: 50 * time.Millisecond}, func() {
			ui.Text("Preview")
		}); err != nil {
			t.Fatal(err)
		}
	}, 420, 220)
	moveOver(t, parent, "Profile")
	child := ui.NewTester(b.surfaces[0].view, 320, 180)
	b.childFocused.Set(true)
	child.Frame()
	parent.MoveTo(ui.Point{X: 400, Y: 200})
	child.MoveTo(ui.Point{X: 600, Y: 400})
	parent.Frame()
	parent.Advance(100 * time.Millisecond)
	if !h.IsOpen("profile") {
		t.Fatal("real focused child was dismissed on pointer leave")
	}
	b.childFocused.Set(false)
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
			b := &focusedHoverBackend{childFocused: ui.NewSignal(false)}
			h := NewHostWithBackend(b)
			value := ui.NewSignal("")
			parent := ui.NewTester(func() {
				theme.Apply()

				ui.Column().Style(style.Padding(16), style.Gap(12)).Children(func() {
					anchor := control.Button("Profile", control.ButtonProps{})
					card := HoverCard
					if native {
						card = NativeHoverCard
					}
					if err := card(h, "profile", anchor, HoverCardProps{Label: "User profile", CloseDelay: 50 * time.Millisecond}, func() {
						control.Button("Visit profile", control.ButtonProps{})
					}); err != nil {
						t.Fatal(err)
					}
					control.Input(value, control.InputProps{Label: "Other input"})
				})
			}, 420, 220)
			parent.Key(0, ui.KeyTab)
			parent.Key(0, ui.KeyDown)
			if b.focuses != 1 {
				t.Fatal("Down did not request the child keyboard")
			}
			b.childFocused.Set(true)
			child := ui.NewTester(b.surfaces[0].view, 320, 180)
			child.Advance(250 * time.Millisecond)
			parent.Frame()
			if !h.IsOpen("profile") || !child.Focused("User profile") {
				t.Fatal("keyboard handoff did not establish real child focus")
			}
			b.childFocused.Set(false)
			child.Frame()
			child.MoveTo(ui.Point{X: 600, Y: 400})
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
			if parent.FrameRequested() {
				t.Fatal("completed handoff left idle timer frames")
			}
		})
	}
}

func TestHoverCardNativeDismissalBeforeChildBlurFramePreservesNewParentFocus(t *testing.T) {
	b := &focusedHoverBackend{childFocused: ui.NewSignal(false)}
	h := NewHostWithBackend(b)
	value := ui.NewSignal("")
	parent := ui.NewTester(func() {
		theme.Apply()

		ui.Column().Style(style.Padding(16), style.Gap(12)).Children(func() {
			anchor := control.Button("Profile", control.ButtonProps{})
			if err := NativeHoverCard(h, "profile", anchor, HoverCardProps{Label: "User profile"}, func() {
				ui.Text("Preview")
			}); err != nil {
				t.Fatal(err)
			}
			control.Input(value, control.InputProps{Label: "Other input"})
		})
	}, 420, 220)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyDown)
	b.childFocused.Set(true)
	child := ui.NewTester(b.surfaces[0].view, 320, 180)
	child.Frame()
	b.childFocused.Set(false)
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
	parent := ui.NewTester(func() {
		theme.Apply()

		ui.Column().Style(style.Padding(20), style.Gap(12)).Children(func() {
			anchor := control.Button("Profile", control.ButtonProps{})
			if err := HoverCard(h, "profile", anchor, HoverCardProps{Label: "User profile"}, func() {
				control.Button("Visit profile", control.ButtonProps{}).OnClick(func() {
					visits++
				})
			}); err != nil {
				t.Fatal(err)
			}
			control.Button("Next", control.ButtonProps{})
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
				b := &hoverBackend{applicationInactive: ui.NewSignal(false)}
				h := NewHostWithBackend(b)
				parent := ui.NewTester(func() {
					theme.Apply()

					anchor := control.Button("Profile", control.ButtonProps{})
					card := HoverCard
					if native {
						card = NativeHoverCard
					}
					if err := card(h, "profile", anchor, HoverCardProps{Label: "User profile"}, func() { control.Button("Visit profile", control.ButtonProps{}) }); err != nil {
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
				renderChild := ui.NewSignal(false)
				child := ui.NewTester(func() {
					ui.Show(renderChild, b.surfaces[0].view)
				}, 320, 180)
				child.SetWindowActive(false)
				renderChild.Set(true)
				child.Frame()
				parent.Frame()
				if !h.IsOpen("profile") {
					t.Fatal("inactive first child frame cancelled keyboard transfer")
				}
				child.Advance(300 * time.Millisecond)
				parent.Advance(300 * time.Millisecond)
				if child.FrameRequested() || parent.FrameRequested() {
					t.Fatal("pending keyboard transfer scheduled idle frames")
				}
				if completed {
					child.SetWindowActive(true)
					parent.Frame()
					if !h.IsOpen("profile") {
						t.Fatal("completed keyboard transfer lost its child")
					}
				}
				b.applicationInactive.Set(true)
				child.SetWindowActive(false)
				parent.Frame()
				if h.IsOpen("profile") || b.surfaces[0].closes != 1 {
					t.Fatal("application deactivation retained the keyboard child")
				}
				parent.Advance(time.Second)
				if parent.FrameRequested() {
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
	parent := ui.NewTester(func() {
		theme.Apply()

		anchor := control.Button("Profile", control.ButtonProps{})
		if err := NativeHoverCard(h, "profile", anchor, HoverCardProps{}, func() { ui.Text("Details") }); err != nil {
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
	tokens.Foreground = style.RGB(12, 34, 56)
	parent := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(tokens.Theme())

		ui.Column().Style(style.Padding(20)).Children(func() {
			anchor := control.Button("Profile", control.ButtonProps{})
			if err := NativeHoverCard(h, "card", anchor, HoverCardProps{Label: "Platform preview", OpenDelay: -1}, func() { ui.Text("Platform content") }); err != nil {
				t.Fatal(err)
			}
		})
	}, 420, 220)
	moveOver(t, parent, "Profile")
	if len(b.surfaces) != 1 {
		t.Fatal("native card did not open")
	}
	var childTheme ui.Theme
	child := ui.NewTester(func() { c := ui.Current(); b.surfaces[0].view(); childTheme = *c.Theme() }, 320, 180)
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
	parent := ui.NewTester(func() {
		theme.Apply()

		ui.Column().Style(style.Padding(20), style.Gap(12)).Children(func() {
			anchor := control.Button("Trigger", control.ButtonProps{})
			if err := HoverCard(h, "card", anchor, HoverCardProps{Label: "Details"}, func() { control.Button("Child action", control.ButtonProps{}) }); err != nil {
				t.Fatal(err)
			}
			control.Button("After trigger", control.ButtonProps{})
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

func TestHoverMissingHostReportsSetupError(t *testing.T) {
	var seen error
	parent := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Padding(20)).Children(func() {
			anchor := control.Button("Trigger", control.ButtonProps{})
			if err := Tooltip(nil, "tip", anchor, "Hint", TooltipProps{}); err != nil {
				seen = err
			}
		})
	}, 420, 220)
	if seen == nil {
		t.Fatal("tooltip setup did not report its missing parent Host")
	}
	moveOver(t, parent, "Trigger")
	if parent.HasText("Hint") {
		t.Fatal("missing provider silently drew parent-window fallback")
	}
}

func TestNonInteractiveHoverCardCannotReceiveChildActions(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	actions := 0
	parent := ui.NewTester(func() {
		theme.Apply()

		ui.Column().Style(style.Padding(20)).Children(func() {
			anchor := control.Button("Trigger", control.ButtonProps{})
			if err := HoverCard(h, "card", anchor, HoverCardProps{NonInteractive: true, OpenDelay: -1, CloseDelay: -1}, func() {
				control.Button("Preview action", control.ButtonProps{}).OnClick(func() {
					actions++
				})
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
	parent.MoveTo(ui.Point{X: 400, Y: 200})
	if h.IsOpen("card") {
		t.Fatal("noninteractive card remained open after parent leave")
	}
}
