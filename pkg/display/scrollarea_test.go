package display

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func scrollAccess(t *testing.T, r *ui.Tester, role ui.Role, label string) ui.AccessInfo {
	t.Helper()
	e, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q", role, label)
	}
	return e
}

func TestScrollAreaAxesMoveActualNativeContentAndReportAcceptedOffsets(t *testing.T) {
	for _, axis := range []ui.Orientation{ui.Vertical, ui.Horizontal, ui.Horizontal | ui.Vertical} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("axis=%d/rtl=%v", axis, rtl), func(t *testing.T) {
				state, changes := ui.ScrollState{}, 0
				var contentBounds ui.Rect
				var events []ScrollAreaPosition
				r := ui.NewTester(func(c *ui.Context) {
					theme.Apply(c)
					root := ui.Column(c).Padding(20)
					if rtl {
						root.Direction(ui.RightToLeft)
					}
					root.Children(func() {
						parts := ScrollAreaWith(c, ScrollAreaProps{Orientation: axis, State: &state, Label: "Canvas", OnScroll: func(p ScrollAreaPosition) { events = append(events, p) }}, func(child *ui.Context) {
							ui.Box(child).Size(600, 500).Shrink(0).Background(ui.RGB(20, 90, 180)).Draw(func(_ *ui.Painter, bounds ui.Rect) { contentBounds = bounds })
						})
						parts.Root.Size(200, 120)
						if parts.Root.Changed() {
							changes++
						}
					})
				}, 700, 400)
				before := contentBounds
				view := scrollAccess(t, r, ui.RoleScroll, "Canvas")
				dx := float32(120)
				if rtl {
					dx = -dx
				}
				r.Scroll(view.Bounds.X+40, view.Bounds.Y+40, dx, 80)
				after := contentBounds
				x, y := float32(0), float32(0)
				if axis&ui.Horizontal != 0 {
					x = 120
				}
				if axis&ui.Vertical != 0 {
					y = 80
				}
				if state.X != x || state.Y != y || before.Y-after.Y != y || !rtl && before.X-after.X != x || rtl && after.X-before.X != x {
					t.Fatalf("state did not move native content: state=%+v before=%+v after=%+v", state, before, after)
				}
				if len(events) != 1 || changes != 1 || events[0].X != x || events[0].Y != y {
					t.Fatalf("accepted callback/Changed=%+v /%d", events, changes)
				}
				state.X, state.Y = math.MaxFloat32, math.MaxFloat32
				r.Frame()
				if state.X != state.MaxX || state.Y != state.MaxY || len(events) != 2 || events[1].X != state.X || events[1].Y != state.Y {
					t.Fatalf("reported request instead of native clamp: %+v events=%+v", state, events)
				}
				r.Advance(time.Second)
				if r.FramePending() || len(events) != 2 || changes != 2 {
					t.Fatal("settled scrolling retained frames or repeated callbacks")
				}
			})
		}
	}
}

func TestScrollAreaReportsOneSettledPositionPerScrollBurst(t *testing.T) {
	var state ui.ScrollState
	var settled []ScrollAreaPosition
	scrolls := 0
	height := float32(450)
	r := ui.NewTester(func(c *ui.Context) {
		ScrollAreaWith(c, ScrollAreaProps{
			Orientation: ui.Horizontal | ui.Vertical, State: &state, Label: "Document",
			OnScroll:        func(ScrollAreaPosition) { scrolls++ },
			OnScrollSettled: func(position ScrollAreaPosition) { settled = append(settled, position) },
		}, func(child *ui.Context) { ui.Box(child).Size(600, height).Shrink(0) }).Root.Size(200, 100)
	}, 300, 200)
	r.Advance(120 * time.Millisecond)
	if len(settled) != 0 {
		t.Fatal("mount reported a scroll")
	}
	r.Scroll(30, 30, 20, 40)
	r.Advance(80 * time.Millisecond)
	r.Scroll(30, 30, 5, 10)
	r.Advance(40 * time.Millisecond)
	height += 20
	r.Frame()
	r.Advance(59 * time.Millisecond)
	if len(settled) != 0 || scrolls != 2 {
		t.Fatalf("burst settled too early or lost live updates: %+v, scrolls=%d", settled, scrolls)
	}
	r.Advance(1 * time.Millisecond)
	if len(settled) != 1 || settled[0] != (ScrollAreaPosition{X: 25, Y: 50, MaxX: 400, MaxY: 370}) {
		t.Fatalf("final accepted burst position was not reported once: %+v", settled)
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyPageDown)
	r.Advance(120 * time.Millisecond)
	if len(settled) != 2 || settled[1].Y != state.Y || settled[1].Y <= 50 {
		t.Fatalf("native keyboard scroll did not settle: %+v", settled)
	}
	state.X, state.Y = math.MaxFloat32, math.MaxFloat32
	r.Frame()
	r.Advance(time.Second)
	if len(settled) != 3 || settled[2].X != state.MaxX || settled[2].Y != state.MaxY || r.FramePending() {
		t.Fatalf("final clamp was not reported or left pending work: %+v", settled)
	}
}

func TestScrollAreaScrollToFinishesAtItsTargetWhenMotionIsReduced(t *testing.T) {
	for _, delay := range []time.Duration{0, 200 * time.Millisecond} {
		t.Run(delay.String(), func(t *testing.T) {
			var state ui.ScrollState
			var settled []ScrollAreaPosition
			start := true
			r := ui.NewTester(func(c *ui.Context) {
				parts := ScrollAreaWith(c, ScrollAreaProps{
					Orientation: ui.Horizontal | ui.Vertical, State: &state,
					OnScrollSettled: func(position ScrollAreaPosition) { settled = append(settled, position) },
				}, func(child *ui.Context) { ui.Box(child).Size(600, 500).Shrink(0) })
				parts.Root.Size(200, 100)
				if start {
					parts.ScrollTo(c, math.MaxFloat32, 240, ui.Animation{Duration: 500 * time.Millisecond, Delay: delay})
					start = false
				}
			}, 300, 200)
			r.Advance(75 * time.Millisecond)
			if !state.Scrolling() || state.Y >= 240 || len(settled) != 0 {
				t.Fatalf("expected a pending native glide: y=%v scrolling=%t settled=%v", state.Y, state.Scrolling(), settled)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			if state.Scrolling() || state.X != state.MaxX || state.Y != 240 {
				t.Fatalf("changing the motion preference left an unfinished glide: x=%v y=%v scrolling=%t", state.X, state.Y, state.Scrolling())
			}
			r.Advance(100 * time.Millisecond)
			r.Frame() // Apply the invalidation requested by the settled callback.
			if len(settled) != 1 || settled[0].X != state.MaxX || settled[0].Y != 240 || r.FramePending() {
				t.Fatalf("the final native location did not settle exactly once: %v", settled)
			}
		})
	}
}

func TestScrollAreaScrollToUsesCurrentLayoutAndLatestRequest(t *testing.T) {
	var state ui.ScrollState
	height, target := float32(500), float32(0)
	r := ui.NewTester(func(c *ui.Context) {
		parts := ScrollAreaWith(c, ScrollAreaProps{State: &state}, func(child *ui.Context) {
			ui.Box(child).Size(200, height).Shrink(0)
		})
		parts.Root.Size(200, 100)
		if target != 0 {
			parts.ScrollTo(c, 0, target, ui.Animation{Duration: 500 * time.Millisecond})
			target = 0
		}
	}, 300, 200)
	if state.MaxY != 400 {
		t.Fatalf("expected the original extent, got %v", state.MaxY)
	}
	height, target = 700, math.MaxFloat32
	r.Frame()
	r.Advance(550 * time.Millisecond)
	if state.Y != 600 || state.Scrolling() {
		t.Fatalf("request did not use the resized extent: y=%v, scrolling=%t", state.Y, state.Scrolling())
	}
	target = 20
	r.Frame()
	r.Advance(75 * time.Millisecond)
	if state.Y >= 600 || !state.Scrolling() {
		t.Fatal("first request did not move towards its target")
	}
	target = 300
	r.Frame()
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if state.Y != 300 || state.Scrolling() {
		t.Fatalf("preference change did not use the latest target: y=%v, scrolling=%t", state.Y, state.Scrolling())
	}
	target = 120
	r.Frame()
	if state.Y != 120 || state.Scrolling() {
		t.Fatalf("request under reduced motion did not place immediately: y=%v, scrolling=%t", state.Y, state.Scrolling())
	}
}

func TestScrollAreaScrollToDoesNotOutliveUserInputOrItsBinding(t *testing.T) {
	var first, second ui.ScrollState
	state, show, start := &first, true, false
	r := ui.NewTester(func(c *ui.Context) {
		if !show {
			return
		}
		parts := ScrollAreaWith(c, ScrollAreaProps{State: state, Label: "Document"}, func(child *ui.Context) {
			ui.Box(child).Size(200, 500).Shrink(0)
		})
		parts.Root.Size(200, 100)
		if start {
			parts.ScrollTo(c, 0, 360, ui.Animation{Duration: 500 * time.Millisecond})
			start = false
		}
	}, 300, 200)
	begin := func() {
		t.Helper()
		start = true
		r.Frame()
		r.Advance(75 * time.Millisecond)
		if !state.Scrolling() || state.Y >= 360 {
			t.Fatalf("expected a running glide: y=%v, scrolling=%t", state.Y, state.Scrolling())
		}
	}
	begin()
	r.Scroll(30, 30, 0, -30)
	woff := first.Y
	if first.Scrolling() {
		t.Fatal("wheel input did not take over the native glide")
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if first.Y != woff || first.Scrolling() {
		t.Fatalf("preference change resumed a canceled destination: y=%v, scrolling=%t", first.Y, first.Scrolling())
	}
	r.SetPreferences(ui.Preferences{})
	begin()
	firstY, firstHandle := first.Y, first.Handle
	state = &second
	second.Y = 40
	r.Frame()
	if first.Y != firstY || first.Handle != firstHandle || first.Scrolling() || second.Y != 40 || second.Scrolling() {
		t.Fatalf("rebind changed an accepted location or kept a glide: first=%+v second=%+v", first, second)
	}
	begin()
	secondY := second.Y
	show = false
	r.Frame()
	r.Advance(time.Second)
	if second.Y != secondY || second.Scrolling() || r.FramePending() {
		t.Fatalf("unmount kept the active glide: y=%v, scrolling=%t", second.Y, second.Scrolling())
	}
}

func TestScrollAreaScrollToSurvivesReplacingTheViewportWithTheSameState(t *testing.T) {
	var state ui.ScrollState
	key, target := 0, float32(0)
	r := ui.NewTester(func(c *ui.Context) {
		parts := ScrollAreaWith(c.Key(key), ScrollAreaProps{State: &state}, func(child *ui.Context) {
			ui.Box(child).Size(200, 500).Shrink(0)
		})
		parts.Root.Size(200, 100)
		if target != 0 {
			parts.ScrollTo(c, 0, target, ui.Animation{Duration: 500 * time.Millisecond})
			target = 0
		}
	}, 300, 200)
	target = 300
	r.Frame()
	r.Advance(75 * time.Millisecond)
	if !state.Scrolling() {
		t.Fatal("original viewport did not start its glide")
	}
	key, target = 1, 160
	r.Frame()
	r.Advance(550 * time.Millisecond)
	if state.Y != 160 || state.Scrolling() {
		t.Fatalf("removing the old viewport canceled its replacement's glide: y=%v, scrolling=%t", state.Y, state.Scrolling())
	}
}

func TestScrollAreaBoundOffsetTakesOverAnActiveGlide(t *testing.T) {
	var state ui.ScrollState
	var settled []ScrollAreaPosition
	start := false
	r := ui.NewTester(func(c *ui.Context) {
		parts := ScrollAreaWith(c, ScrollAreaProps{State: &state, OnScrollSettled: func(p ScrollAreaPosition) { settled = append(settled, p) }},
			func(c *ui.Context) { ui.Box(c).Size(200, 500).Shrink(0) })
		parts.Root.Size(200, 100)
		if start {
			parts.ScrollTo(c, 0, 360, ui.Animation{Duration: 500 * time.Millisecond})
			start = false
		}
	}, 300, 200)
	start = true
	r.Frame()
	r.Advance(100 * time.Millisecond)
	if !state.Scrolling() || state.Y <= 0 || state.Y >= 360 {
		t.Fatalf("expected an active glide: %+v", state)
	}
	state.Y = 82
	r.Frame()
	if state.Y != 82 || state.Scrolling() {
		t.Fatalf("active glide overwrote a bound scroll offset: %+v", state)
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	r.Advance(600 * time.Millisecond)
	if state.Y != 82 || len(settled) != 1 || settled[0].Y != 82 {
		t.Fatalf("canceled destination came back or settled twice: state=%+v settled=%v", state, settled)
	}
}

func TestScrollAreaSettlementWaitsForDelayedGlidesAndDropsOldBindings(t *testing.T) {
	first, second := ui.ScrollState{}, ui.ScrollState{}
	state, show := &first, true
	var settled []ScrollAreaPosition
	r := ui.NewTester(func(c *ui.Context) {
		if show {
			ScrollAreaWith(c, ScrollAreaProps{
				State: state, OnScrollSettled: func(position ScrollAreaPosition) { settled = append(settled, position) },
			}, func(child *ui.Context) { ui.Box(child).Size(200, 500).Shrink(0) }).Root.Size(200, 100)
		}
	}, 300, 200)
	state.Y = 40
	r.Frame()
	state.ScrollTo(0, 240, ui.Animation{Duration: 200 * time.Millisecond, Delay: 150 * time.Millisecond})
	r.Frame()
	r.Advance(120 * time.Millisecond)
	if len(settled) != 0 || state.Y != 40 || !state.Scrolling() {
		t.Fatalf("delayed native glide settled its starting offset: %+v, offset=%v", settled, state.Y)
	}
	r.Advance(280 * time.Millisecond)
	if len(settled) != 0 || state.Y != 240 {
		t.Fatalf("glide did not reach the destination before settlement: %+v, offset=%v", settled, state.Y)
	}
	r.Advance(120 * time.Millisecond)
	if len(settled) != 1 || settled[0].Y != 240 {
		t.Fatalf("glide did not settle at its destination: %+v", settled)
	}
	state.Y = 150
	r.Frame()
	second.Y = 90
	state = &second
	r.Frame()
	r.Advance(120 * time.Millisecond)
	if len(settled) != 1 {
		t.Fatalf("switching the binding reported the old scroll: %+v", settled)
	}
	state.Y = 120
	r.Frame()
	show = false
	r.Frame()
	r.Advance(120 * time.Millisecond)
	if len(settled) != 1 || r.FramePending() {
		t.Fatalf("unmounted viewport reported a scroll or left frames: %+v", settled)
	}
}

func TestScrollAreaOverflowEdgesUseThresholdsAndLogicalDirection(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			var state ui.ScrollState
			var changes []ScrollAreaOverflow
			var latest ScrollAreaOverflow
			scrolls := 0
			p := ScrollAreaProps{
				Orientation: ui.Horizontal | ui.Vertical, State: &state, Label: "Overview", Scrollbars: ScrollbarsHidden,
				OverflowEdgeThreshold: ScrollAreaEdgeThreshold{XStart: 12, XEnd: 30, YStart: 20, YEnd: 40},
				OnOverflowChange:      func(v ScrollAreaOverflow) { changes = append(changes, v) },
				OnScroll:              func(ScrollAreaPosition) { scrolls++ },
			}
			r := ui.NewTester(func(c *ui.Context) {
				parts := ScrollAreaWith(c, p, func(child *ui.Context) { ui.Box(child).Size(500, 420).Shrink(0) })
				parts.Root.Size(200, 100)
				latest = parts.Overflow
			}, 300, 200)
			if rtl {
				r.SetDirection(ui.RightToLeft)
			}
			check := func(count int, want ScrollAreaOverflow) {
				t.Helper()
				r.Frame()
				if latest != want || len(changes) != count || changes[count-1] != want {
					t.Fatalf("parts=%+v changes=%+v, want %d updates ending in %+v", latest, changes, count, want)
				}
			}
			start := ScrollAreaOverflow{HasX: true, HasY: true, XEnd: true, YEnd: true}
			check(1, start)
			if scrolls != 0 {
				t.Fatal("initial overflow was reported as a scroll")
			}
			state.X, state.Y = 12, 20
			check(1, start)
			view := scrollAccess(t, r, ui.RoleScroll, "Overview").Bounds
			dx := float32(1)
			if rtl {
				dx = -dx
			}
			r.Scroll(view.X+40, view.Y+40, dx, 1)
			if state.X != 13 || state.Y != 21 {
				t.Fatalf("native scroll did not move in the logical direction: %v", state)
			}
			check(2, ScrollAreaOverflow{HasX: true, HasY: true, XStart: true, XEnd: true, YStart: true, YEnd: true})
			state.X, state.Y = state.MaxX-30, state.MaxY-40
			end := ScrollAreaOverflow{HasX: true, HasY: true, XStart: true, YStart: true}
			check(3, end)
			scrollCount := scrolls
			p.OverflowEdgeThreshold.XEnd = 29
			end.XEnd = true
			check(4, end)
			p.OverflowEdgeThreshold.YEnd = float32(math.NaN())
			end.YEnd = true
			check(5, end)
			r.Advance(time.Second)
			if scrolls != scrollCount || len(changes) != 5 || r.FramePending() {
				t.Fatal("threshold-only changes scrolled or left idle frames pending")
			}
		})
	}
}

func TestScrollAreaOverflowTracksContentAndViewportWithoutScrolling(t *testing.T) {
	var changes []ScrollAreaOverflow
	var latest ScrollAreaOverflow
	scrolls, changed := 0, 0
	width, height, viewportWidth := float32(120), float32(90), float32(200)
	r := ui.NewTester(func(c *ui.Context) {
		parts := ScrollAreaWith(c, ScrollAreaProps{Orientation: ui.Horizontal | ui.Vertical,
			OnOverflowChange: func(v ScrollAreaOverflow) { changes = append(changes, v) },
			OnScroll:         func(ScrollAreaPosition) { scrolls++ },
		}, func(child *ui.Context) { ui.Box(child).Size(width, height).Shrink(0) })
		parts.Root.Size(viewportWidth, 100)
		if parts.Root.Changed() {
			changed++
		}
		latest = parts.Overflow
	}, 400, 200)
	check := func(count int, want ScrollAreaOverflow) {
		t.Helper()
		r.Frame()
		if latest != want || len(changes) != count || changes[count-1] != want || scrolls != 0 || changed != 0 {
			t.Fatalf("overflow should follow accepted geometry alone: parts=%+v updates=%+v scrolls=%d changed=%d", latest, changes, scrolls, changed)
		}
	}
	check(1, ScrollAreaOverflow{})
	width, height = 320, 180
	check(2, ScrollAreaOverflow{HasX: true, HasY: true, XEnd: true, YEnd: true})
	viewportWidth = 360
	check(3, ScrollAreaOverflow{HasY: true, YEnd: true})
	height = 80
	check(4, ScrollAreaOverflow{})
}

func TestScrollAreaPreservesParentTextAndCompleteScopedTokens(t *testing.T) {
	custom := theme.Light()
	custom.Primary, custom.Border = ui.RGB(90, 20, 210), ui.RGB(230, 40, 60)
	var inside theme.Tokens
	var nativeBefore, nativeAfter *ui.Theme
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, custom).Fill().Children(func() {
			ui.Column(c).Font("monospace").FontSize(24).TextColor(ui.RGB(10, 40, 190)).Padding(20).Children(func() {
				ui.Box(c).Height(48).Children(func() { ui.Text(c, "Inherited style").Label("Reference text").AlignSelf(ui.Start) })
				nativeBefore = c.Theme()
				ScrollAreaWith(c, ScrollAreaProps{Label: "Styled region"}, func(child *ui.Context) {
					inside = *theme.TokensOf(child)
					ui.Text(child, "Inherited style").Label("Inside text").AlignSelf(ui.Start)
				}).Root.Size(300, 100)
				nativeAfter = c.Theme()
			})
		})
	}, 500, 280)
	out, _ := r.Find("Reference text")
	in, _ := r.Find("Inside text")
	if out.W != in.W || out.H != in.H || in.H < 24 || inside.Primary != custom.Primary || inside.Border != custom.Border || nativeBefore != nativeAfter {
		t.Fatalf("scroll wrapper reset inherited text/theme: outside=%+v inside=%+v tokens=%+v", out, in, inside)
	}
	// Both identical glyph runs must paint the parent's blue rather than the
	// default native Theme.Text. Compare the tight text rectangles row by row.
	im := r.Image()
	for y := 0; y < int(out.H); y++ {
		for x := 0; x < int(out.W); x++ {
			if im.RGBAAt(int(out.X)+x, int(out.Y)+y) != im.RGBAAt(int(in.X)+x, int(in.Y)+y) {
				t.Fatal("scroll wrapper changed the inherited text color or glyphs")
			}
		}
	}
}

func TestScrollAreaNativeKeyboardAndBarsDoNotStealEditorFocus(t *testing.T) {
	state, value := ui.ScrollState{}, "draft"
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Padding(20).Gap(12).Children(func() {
			ScrollAreaWith(c, ScrollAreaProps{State: &state, Label: "Keyboard region"}, func(child *ui.Context) {
				control.Input(child, &value, control.InputProps{Label: "Draft"})
				ui.Box(child).Height(500).Shrink(0)
			}).Root.Size(240, 140)
			ui.Button(c, "After region")
		})
	}, 400, 350)
	r.Key(0, ui.KeyTab)
	if !r.Focused("Keyboard region") {
		t.Fatal("overflowing native viewport was not a keyboard target")
	}
	r.Key(0, ui.KeyPageDown)
	if state.Y <= 0 {
		t.Fatal("native viewport PageDown did not scroll")
	}
	r.Key(0, ui.KeyHome)
	displayClick(t, r, "Draft")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("Edited draft")
	view := scrollAccess(t, r, ui.RoleScroll, "Keyboard region").Bounds
	r.Press(view.X+view.W-5, view.Y+8)
	r.Move(view.X+view.W+30, view.Y+40)
	r.CancelPress()
	if !r.Focused("Draft") || value != "Edited draft" {
		t.Fatalf("thumb capture/cancel stole editor state/focus: value=%q offset=%g", value, state.Y)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("After region") {
		t.Fatal("native scrollbars introduced an unexpected keyboard stop")
	}
	for _, a := range r.AccessAll() {
		if a.Role == ui.RoleSlider {
			t.Fatal("scroll wrapper introduced an independent AX adjustment target")
		}
	}
}

func TestScrollAreaLosingOverflowKeepsItsPlaceInTabOrder(t *testing.T) {
	state, value, contentHeight := ui.ScrollState{}, "draft", float32(320)
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Children(func() {
			ui.Button(c, "Before region")
			ScrollAreaWith(c, ScrollAreaProps{State: &state, Label: "Keyboard region"}, func(child *ui.Context) {
				control.Input(child, &value, control.InputProps{Label: "Draft"})
				ui.Box(child).Height(contentHeight).Shrink(0)
			}).Root.Size(240, 140)
			ui.Button(c, "After region")
		})
	}, 400, 350)

	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyTab)
	if state.MaxY <= 0 || !r.Focused("Keyboard region") {
		t.Fatal("overflowing viewport did not receive focus")
	}
	contentHeight = 20
	r.Frame()
	if state.MaxY != 0 {
		t.Fatalf("content still overflows after shrinking: maxY=%g", state.MaxY)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Draft") {
		t.Fatal("Tab did not advance from the viewport to its editor")
	}
	r.Key(ui.Shift, ui.KeyTab)
	if !r.Focused("Before region") {
		t.Fatal("Shift+Tab did not skip the non-overflowing viewport")
	}

	contentHeight = 320
	r.Frame()
	r.Key(0, ui.KeyTab)
	if !r.Focused("Keyboard region") {
		t.Fatal("viewport did not rejoin tab order when overflow returned")
	}
	contentHeight = 20
	r.Frame()
	r.Key(ui.Shift, ui.KeyTab)
	if !r.Focused("Before region") {
		t.Fatal("Shift+Tab did not move backwards from the shrinking viewport")
	}
}

func TestScrollAreaDefaultNestedBoundaryChainingUsesNativeOffsets(t *testing.T) {
	inner, outer := ui.ScrollState{}, ui.ScrollState{}
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Padding(20).Children(func() {
			ScrollAreaWith(c, ScrollAreaProps{State: &outer, Label: "Outer region"}, func(child *ui.Context) {
				ScrollAreaWith(child, ScrollAreaProps{State: &inner, Label: "Inner region"}, func(nested *ui.Context) {
					ui.Box(nested).FillWidth().Height(400).Shrink(0)
				}).Root.Size(200, 100).Shrink(0)
				ui.Box(child).Height(600).Shrink(0)
			}).Root.Size(260, 220)
		})
	}, 400, 350)
	view := scrollAccess(t, r, ui.RoleScroll, "Inner region").Bounds
	r.Scroll(view.X+30, view.Y+30, 0, 80)
	if inner.Y != 80 || outer.Y != 0 {
		t.Fatal("inner native region did not consume a scroll within its range")
	}
	inner.Y = math.MaxFloat32
	r.Frame()
	r.Scroll(view.X+30, view.Y+30, 0, 80)
	if inner.Y != inner.MaxY || outer.Y != 80 {
		t.Fatalf("edge did not chain outward: inner=%+v outer=%+v", inner, outer)
	}
}

func TestScrollAreaHorizontalPageKeysStayWithTheFocusedViewport(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var strip, page ui.ScrollState
			draft := "abcdef"
			r := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Direction(direction).Children(func() {
					ScrollAreaWith(c, ScrollAreaProps{State: &page, Label: "Document"}, func(c *ui.Context) {
						ScrollAreaWith(c, ScrollAreaProps{State: &strip, Label: "Strip", Orientation: ui.Horizontal}, func(c *ui.Context) {
							control.Input(c, &draft, control.InputProps{Label: "Draft"}).Width(140).Shrink(0)
							ui.Box(c).Width(600).Height(40).Shrink(0)
						}).Root.Size(200, 75).Shrink(0)
						ui.Box(c).Height(500).Shrink(0)
					}).Root.Size(260, 170)
				})
			}, 350, 280)
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyTab)
			if !r.Focused("Strip") {
				t.Fatal("Tab did not reach the inner horizontal viewport")
			}
			r.Key(0, ui.KeyPageDown)
			if strip.X != 160 || page.Y != 0 {
				t.Fatalf("horizontal page forward moved the wrong axis: strip=%+v page=%+v", strip, page)
			}
			r.Key(0, ui.KeyEnd)
			if strip.X != strip.MaxX || page.Y != 0 {
				t.Fatalf("End did not reach the logical end of the strip: strip=%+v page=%+v", strip, page)
			}
			r.Key(0, ui.KeyPageUp)
			if strip.X != strip.MaxX-160 || page.Y != 0 {
				t.Fatalf("horizontal page backward moved the wrong axis: strip=%+v page=%+v", strip, page)
			}
			r.Key(0, ui.KeyHome)
			if strip.X != 0 || page.Y != 0 {
				t.Fatalf("Home did not reach the logical start of the strip: strip=%+v page=%+v", strip, page)
			}
			displayClick(t, r, "Draft")
			r.Key(0, ui.KeyEnd)
			if strip.X != 0 || !r.Focused("Draft") || draft != "abcdef" {
				t.Fatalf("inner editor lost its own navigation: strip=%+v text=%q", strip, draft)
			}
		})
	}
}

func TestScrollAreaDualAxisPageKeysFollowMeasuredOverflow(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var strip, page ui.ScrollState
			draft := "abcdef"
			height := float32(48)
			r := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Direction(direction).Children(func() {
					ScrollAreaWith(c, ScrollAreaProps{State: &page, Label: "Document"}, func(c *ui.Context) {
						ScrollAreaWith(c, ScrollAreaProps{State: &strip, Label: "Canvas", Orientation: ui.Horizontal | ui.Vertical}, func(c *ui.Context) {
							ui.Row(c).Size(600, height).Shrink(0).AlignItems(ui.Start).Children(func() {
								control.Input(c, &draft, control.InputProps{Label: "Draft"}).Width(140).Shrink(0)
							})
						}).Root.Size(200, 75).Shrink(0)
						ui.Box(c).Height(500).Shrink(0)
					}).Root.Size(260, 170)
				})
			}, 350, 280)
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyTab)
			if !r.Focused("Canvas") || strip.MaxX != 400 || strip.MaxY != 0 || page.MaxY <= 0 {
				t.Fatalf("fixture did not focus a horizontally overflowing canvas: canvas=%+v page=%+v", strip, page)
			}
			check := func(x, y float32) {
				t.Helper()
				if strip.X != x || strip.Y != y || page.Y != 0 {
					t.Fatalf("keys moved the wrong viewport or axis: canvas=(%g,%g) page=%g, want (%g,%g)", strip.X, strip.Y, page.Y, x, y)
				}
			}
			r.Key(0, ui.KeyPageDown)
			check(160, 0)
			r.Key(0, ui.KeyEnd)
			check(400, 0)
			r.Key(0, ui.KeyPageUp)
			check(240, 0)
			r.Key(0, ui.KeyHome)
			check(0, 0)

			height = 300
			r.Frame()
			r.Key(0, ui.KeyPageDown)
			check(0, 37.5)
			r.Key(0, ui.KeyEnd)
			check(0, strip.MaxY)
			r.Key(0, ui.KeyHome)
			check(0, 0)

			height = 48
			r.Frame()
			r.Key(0, ui.KeyPageDown)
			check(160, 0)
			r.Key(0, ui.KeyHome)
			check(0, 0)
			displayClick(t, r, "Draft")
			r.Key(0, ui.KeyHome)
			r.Type(">")
			r.Key(0, ui.KeyEnd)
			r.Type("!")
			check(0, 0)
			if !r.Focused("Draft") || draft != ">abcdef!" {
				t.Fatalf("the canvas intercepted the focused editor's input: %q", draft)
			}
		})
	}
}

func TestScrollAreaEmptyContentAndAxisChangesKeepFollowingEditorIdentity(t *testing.T) {
	show, axis, initialized := false, ui.Vertical, 0
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Padding(20).Children(func() {
			ScrollAreaWith(c, ScrollAreaProps{Orientation: axis}, func(child *ui.Context) {
				if show {
					ui.Box(child).Size(500, 400)
				}
			}).Root.Size(240, 100)
			owner := ui.Column(c)
			value := ui.Local(owner, "draft", func() string { initialized++; return "draft" })
			owner.Children(func() { control.Input(c, value, control.InputProps{Label: "Following editor"}) })
		})
	}, 400, 300)
	displayClick(t, r, "Following editor")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("edited")
	show, axis = true, ui.Horizontal|ui.Vertical
	r.Frame()
	if initialized != 1 || !r.Focused("Following editor") || scrollAccess(t, r, ui.RoleTextField, "Following editor").Value != "edited" {
		t.Fatal("empty callback or scrollbar insertion leaked identity")
	}
}

func scrollPointerTester(state *ui.ScrollState, orientation ui.Orientation, rtl bool, onScroll func(ScrollAreaPosition)) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		tokens := theme.Light()
		tokens.Border = ui.RGB(230, 30, 70)
		theme.Scope(c, tokens).Fill().Children(func() {
			root := ui.Column(c).Padding(20)
			if rtl {
				root.Direction(ui.RightToLeft)
			}
			root.Children(func() {
				ScrollAreaWith(c, ScrollAreaProps{Orientation: orientation, State: state, Label: "Pointer region", Scrollbars: ScrollbarsAlways, OnScroll: onScroll}, func(child *ui.Context) {
					ui.Box(child).Size(600, 600).Shrink(0).Background(ui.RGB(20, 80, 180))
				}).Root.Size(200, 120)
			})
		})
	}, 700, 400)
}

func TestScrollAreaCallbackOverrideUsesNextAcceptedNativeOffset(t *testing.T) {
	state := ui.ScrollState{}
	var reports []float32
	r := scrollPointerTester(&state, ui.Vertical, false, func(p ScrollAreaPosition) {
		reports = append(reports, p.Y)
		if len(reports) == 1 {
			state.Y = 0
		}
	})
	view := scrollAccess(t, r, ui.RoleScroll, "Pointer region").Bounds
	r.Scroll(view.X+20, view.Y+20, 0, 100)
	if state.Y != 0 || len(reports) != 2 || reports[0] != 100 || reports[1] != 0 {
		t.Fatalf("reentrant callback swallowed the replacement offset: state=%+v reports=%v", state, reports)
	}
	r.Advance(time.Second)
	if r.FramePending() || len(reports) != 2 {
		t.Fatal("accepted callback replacement created an idle loop")
	}
}

func TestScrollAreaInvalidOrientationMarksRealViewportWithoutDisablingContent(t *testing.T) {
	state, value := ui.ScrollState{}, ""
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Padding(20).Children(func() {
			ScrollAreaWith(c, ScrollAreaProps{Orientation: ui.Orientation(255), State: &state, Label: "Invalid region"}, func(child *ui.Context) {
				control.Input(child, &value, control.InputProps{Label: "Editable child"})
				ui.Box(child).Size(500, 500).Shrink(0)
			}).Root.Size(240, 140)
		})
	}, 400, 300)
	view := scrollAccess(t, r, ui.RoleScroll, "Invalid region")
	if !view.Invalid || view.Disabled || state.MaxX != 0 || state.MaxY <= 0 {
		t.Fatalf("invalid axis was not a finite, usable native fallback: %+v state=%+v", view, state)
	}
	displayClick(t, r, "Editable child")
	r.Type("still editable")
	if value != "still editable" {
		t.Fatal("invalid scroll configuration disabled independent content")
	}
}

func TestScrollAreaMatchesMyGoScrollbarPixelsAndInput(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			for _, axis := range []ui.Orientation{ui.Vertical, ui.Horizontal, ui.Horizontal | ui.Vertical} {
				for _, visibility := range []ScrollbarVisibility{ScrollbarsAuto, ScrollbarsAlways, ScrollbarsHidden} {
					t.Run(fmt.Sprintf("dark=%v/rtl=%v/axis=%d/visibility=%d", dark, rtl, axis, visibility), func(t *testing.T) {
						var states [2]ui.ScrollState
						render := func(reference bool, state *ui.ScrollState) *ui.Tester {
							return ui.NewTester(func(c *ui.Context) {
								tokens := theme.Light()
								if dark {
									tokens = theme.Dark()
								}
								native := tokens.Theme()
								native.Scrollbar, native.ScrollbarWidth = ui.RGB(210, 20, 120), 8
								ui.Themed(c, native).Fill().Background(native.Background).Children(func() {
									root := ui.Column(c).Padding(20)
									if rtl {
										root.Direction(ui.RightToLeft)
									}
									root.Children(func() {
										content := func(c *ui.Context) { ui.Box(c).Size(600, 500).Shrink(0).Background(ui.RGB(20, 80, 180)) }
										if !reference {
											ScrollAreaWith(c, ScrollAreaProps{Orientation: axis, State: state, Scrollbars: visibility, Label: "Parity viewport"}, content).Root.Size(200, 120)
											return
										}
										ui.Box(c).Size(200, 120).Clip().Children(func() {
											var viewport ui.Element
											switch axis {
											case ui.Horizontal:
												viewport = ui.ScrollHorizontal(c)
											case ui.Horizontal | ui.Vertical:
												viewport = ui.ScrollBoth(c)
											default:
												viewport = ui.Scroll(c)
											}
											viewport.Fill().MinWidth(0).MinHeight(0).TrackScroll(state).FocusRing(false).Label("Parity viewport").
												Scrollbars(visibility != ScrollbarsHidden).KeepScrollbars(visibility == ScrollbarsAlways).
												Children(func() { content(c) })
										})
									})
								})
							}, 300, 200)
						}
						actual, reference := render(false, &states[0]), render(true, &states[1])
						view := scrollAccess(t, actual, ui.RoleScroll, "Parity viewport").Bounds
						hoverX, hoverY := view.X+view.W/2, view.Y+view.H/2
						check := func(stage string) {
							t.Helper()
							if states[0].X != states[1].X || states[0].Y != states[1].Y || states[0].MaxX != states[1].MaxX || states[0].MaxY != states[1].MaxY || !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
								t.Fatalf("%s differs from ui.Scroll: actual=%+v reference=%+v", stage, states[0], states[1])
							}
						}
						check("initial")
						actual.Move(hoverX, hoverY)
						reference.Move(hoverX, hoverY)
						check("hover")
						dx := float32(70)
						if rtl {
							dx = -dx
						}
						actual.Scroll(hoverX, hoverY, dx, 50)
						reference.Scroll(hoverX, hoverY, dx, 50)
						check("wheel")
						if visibility != ScrollbarsHidden {
							for i := range states {
								states[i].X, states[i].Y = 0, 0
							}
							actual.Frame()
							reference.Frame()
							x, y := view.X+view.W-6, view.Y+8
							if rtl {
								x = view.X + 6
							}
							if axis == ui.Horizontal {
								x, y = view.X+10, view.Y+view.H-6
								if rtl {
									x = view.X + view.W - 10
								}
							}
							actual.Press(x, y)
							reference.Press(x, y)
							check("press")
							actual.Move(x+dx, y+30)
							reference.Move(x+dx, y+30)
							check("drag")
							if states[0].X == 0 && states[0].Y == 0 {
								t.Fatal("native thumb did not move the content")
							}
							actual.Release(x+dx, y+30)
							reference.Release(x+dx, y+30)
							check("release")
						}
					})
				}
			}
		}
	}
}

func TestScrollAreaVisibilityChangesPreserveEditorAndScrollState(t *testing.T) {
	var state ui.ScrollState
	visibility, initialized := ScrollbarsAuto, 0
	value := "draft"
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ScrollAreaWith(c, ScrollAreaProps{State: &state, Label: "Stateful region", Scrollbars: visibility}, func(child *ui.Context) {
			owner := ui.Column(child)
			ui.Local(owner, "lifecycle", func() bool { initialized++; return true })
			owner.Children(func() {
				control.Input(child, &value, control.InputProps{Label: "Persistent editor"})
				ui.Box(child).Height(600).Shrink(0)
			})
		}).Root.Size(240, 140)
	}, 400, 300)
	displayClick(t, r, "Persistent editor")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("edited")
	for _, next := range []ScrollbarVisibility{ScrollbarsHidden, ScrollbarsAlways, ScrollbarsAuto} {
		visibility = next
		r.Frame()
		if initialized != 1 || !r.Focused("Persistent editor") || value != "edited" {
			t.Fatal("visibility change replaced the editor or lost focus")
		}
		r.Scroll(30, 60, 0, 40)
		if state.Y <= 0 {
			t.Fatal("visibility policy disabled native scrolling")
		}
		state.Y = 0
		r.Frame()
	}
	r.Advance(time.Second)
	if r.FramePending() {
		t.Fatal("settled native viewport retained animation frames")
	}
}
