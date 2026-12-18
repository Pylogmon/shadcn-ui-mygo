package display

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func scrollAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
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
				state, changes := *ui.NewScrollState(), 0
				var content ui.Element
				var events []ScrollAreaPosition
				r := ui.NewTester(func() {
					theme.Apply()
					root := ui.Column().Style(s.Padding(20))
					if rtl {
						root.Direction(ui.RightToLeft)
					}
					root.Children(func() {
						parts := ScrollAreaWith(ScrollAreaProps{Orientation: axis, State: &state, Label: "Canvas", OnScroll: func(p ScrollAreaPosition) { events = append(events, p) }}, func() {
							content = ui.Box().Style(s.Width(600), s.Height(500), s.NoShrink(true), s.Background(s.RGB(20, 90, 180)))
						})
						parts.Root.Style(s.Width(200), s.Height(120))
						parts.Root.OnChange(func() {
							changes++
						})
					})
				}, 700, 400)
				before := content.Bounds()
				view := scrollAccess(t, r, ui.RoleScroll, "Canvas")
				dx := float32(120)
				if rtl {
					dx = -dx
				}
				r.Scroll(ui.Point{X: view.Bounds.X + 40, Y: view.Bounds.Y + 40}, dx, 80)
				after := content.Bounds()
				x, y := float32(0), float32(0)
				if axis&ui.Horizontal != 0 {
					x = 120
				}
				if axis&ui.Vertical != 0 {
					y = 80
				}
				if state.X() != x || state.Y() != y || before.Y-after.Y != y || !rtl && before.X-after.X != x || rtl && after.X-before.X != x {
					t.Fatalf("state did not move native content: state=%+v before=%+v after=%+v", state, before, after)
				}
				if len(events) != 1 || changes != 1 || events[0].X != x || events[0].Y != y {
					t.Fatalf("accepted callback/Changed=%+v /%d", events, changes)
				}
				state.ScrollTo(math.MaxFloat32, math.MaxFloat32)
				r.Frame()
				if state.X() != state.MaxX() || state.Y() != state.MaxY() || len(events) != 2 || events[1].X != state.X() || events[1].Y != state.Y() {
					t.Fatalf("reported request instead of native clamp: %+v events=%+v", state, events)
				}
				r.Advance(time.Second)
				if r.FrameRequested() || len(events) != 2 || changes != 2 {
					t.Fatal("settled scrolling retained frames or repeated callbacks")
				}
			})
		}
	}
}

func TestScrollAreaReportsOneSettledPositionPerScrollBurst(t *testing.T) {
	var state ui.ScrollState = *ui.NewScrollState()
	var settled []ScrollAreaPosition
	scrolls := 0
	height := ui.NewSignal(float32(450))
	r := ui.NewTester(func() {
		ScrollAreaWith(ScrollAreaProps{
			Orientation: ui.Horizontal | ui.Vertical, State: &state, Label: "Document",
			OnScroll:        func(ScrollAreaPosition) { scrolls++ },
			OnScrollSettled: func(position ScrollAreaPosition) { settled = append(settled, position) },
		}, func() { ui.Box().Style(s.Width(600), s.Height(height.Get), s.NoShrink(true)) }).Root.Style(s.Width(200), s.Height(100))
	}, 300, 200)
	r.Advance(120 * time.Millisecond)
	if len(settled) != 0 {
		t.Fatal("mount reported a scroll")
	}
	r.Scroll(ui.Point{X: 30, Y: 30}, 20, 40)
	r.Advance(60 * time.Millisecond)
	r.Scroll(ui.Point{X: 30, Y: 30}, 5, 10)
	r.Advance(24 * time.Millisecond)
	height.Set(470)
	r.Frame()
	r.Advance(59 * time.Millisecond)
	if len(settled) != 0 || scrolls != 2 {
		t.Fatalf("burst settled too early or lost live updates: %+v, scrolls=%d", settled, scrolls)
	}
	r.Advance(26 * time.Millisecond)
	if len(settled) != 1 || settled[0] != (ScrollAreaPosition{X: 25, Y: 50, MaxX: 400, MaxY: 370}) {
		t.Fatalf("final accepted burst position was not reported once: %+v", settled)
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyPageDown)
	r.Advance(120 * time.Millisecond)
	if len(settled) != 2 || settled[1].Y != state.Y() || settled[1].Y <= 50 {
		t.Fatalf("native keyboard scroll did not settle: %+v", settled)
	}
	state.ScrollTo(math.MaxFloat32, math.MaxFloat32)
	r.Frame()
	r.Advance(time.Second)
	if len(settled) != 3 || settled[2].X != state.MaxX() || settled[2].Y != state.MaxY() || r.FrameRequested() {
		t.Fatalf("final clamp was not reported or left pending work: %+v", settled)
	}
}

func TestScrollAreaScrollToFinishesAtItsTargetWhenMotionIsReduced(t *testing.T) {
	for _, delay := range []time.Duration{0, 200 * time.Millisecond} {
		t.Run(delay.String(), func(t *testing.T) {
			var state ui.ScrollState = *ui.NewScrollState()
			var settled []ScrollAreaPosition
			start := true
			r := ui.NewTester(func() {
				parts := ScrollAreaWith(ScrollAreaProps{
					Orientation: ui.Horizontal | ui.Vertical, State: &state,
					OnScrollSettled: func(position ScrollAreaPosition) { settled = append(settled, position) },
				}, func() { ui.Box().Style(s.Width(600), s.Height(500), s.NoShrink(true)) })
				parts.Root.Style(s.Width(200), s.Height(100))
				if start {
					parts.ScrollTo(math.MaxFloat32, 240, ui.Animation{Duration: 500 * time.Millisecond, Delay: delay})
					start = false
				}
			}, 300, 200)
			r.Advance(75 * time.Millisecond)
			if !state.Scrolling() || state.Y() >= 240 || len(settled) != 0 {
				t.Fatalf("expected a pending native glide: y=%v scrolling=%t settled=%v", state.Y(), state.Scrolling(), settled)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			if state.Scrolling() || state.X() != state.MaxX() || state.Y() != 240 {
				t.Fatalf("changing the motion preference left an unfinished glide: x=%v y=%v scrolling=%t", state.X(), state.Y(), state.Scrolling())
			}
			r.Advance(100 * time.Millisecond)
			r.Frame() // Apply the invalidation requested by the settled callback.
			if len(settled) != 1 || settled[0].X != state.MaxX() || settled[0].Y != 240 || r.FrameRequested() {
				t.Fatalf("the final native location did not settle exactly once: %v", settled)
			}
		})
	}
}

func TestScrollAreaScrollToUsesCurrentLayoutAndLatestRequest(t *testing.T) {
	var state ui.ScrollState = *ui.NewScrollState()
	height := ui.NewSignal(float32(500))
	var parts ScrollAreaParts
	r := ui.NewTester(func() {
		parts = ScrollAreaWith(ScrollAreaProps{State: &state}, func() {
			ui.Box().Style(s.Width(200), s.Height(height.Get), s.NoShrink(true))
		})
		parts.Root.Style(s.Width(200), s.Height(100))
	}, 300, 200)
	if state.MaxY() != 400 {
		t.Fatalf("expected the original extent, got %v", state.MaxY())
	}
	glide := ui.Animation{Duration: 500 * time.Millisecond}
	height.Set(700)
	parts.ScrollTo(0, math.MaxFloat32, glide)
	r.Frame()
	r.Advance(550 * time.Millisecond)
	if state.Y() != 600 || state.Scrolling() {
		t.Fatalf("request did not use the resized extent: y=%v, scrolling=%t", state.Y(), state.Scrolling())
	}
	parts.ScrollTo(0, 20, glide)
	r.Frame()
	r.Advance(75 * time.Millisecond)
	if state.Y() >= 600 || !state.Scrolling() {
		t.Fatal("first request did not move towards its target")
	}
	parts.ScrollTo(0, 300, glide)
	r.Frame()
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if state.Y() != 300 || state.Scrolling() {
		t.Fatalf("preference change did not use the latest target: y=%v, scrolling=%t", state.Y(), state.Scrolling())
	}
	parts.ScrollTo(0, 120, glide)
	r.Frame()
	if state.Y() != 120 || state.Scrolling() {
		t.Fatalf("request under reduced motion did not place immediately: y=%v, scrolling=%t", state.Y(), state.Scrolling())
	}
}

func TestScrollAreaScrollToDoesNotOutliveUserInputOrItsBinding(t *testing.T) {
	var first, second ui.ScrollState = *ui.NewScrollState(), *ui.NewScrollState()
	state, show := ui.NewSignal(&first), ui.NewSignal(true)
	var parts ScrollAreaParts
	r := ui.NewTester(func() {
		ui.Show(show, func() {
			ui.DynamicOn(state.Get, func(bound *ui.ScrollState) {
				parts = ScrollAreaWith(ScrollAreaProps{State: bound, Label: "Document"}, func() {
					ui.Box().Style(s.Width(200), s.Height(500), s.NoShrink(true))
				})
				parts.Root.Style(s.Width(200), s.Height(100))
			})
		})
	}, 300, 200)
	begin := func() {
		t.Helper()
		parts.ScrollTo(0, 360, ui.Animation{Duration: 500 * time.Millisecond})
		r.Frame()
		r.Advance(75 * time.Millisecond)
		if bound := state.Peek(); !bound.Scrolling() || bound.Y() >= 360 {
			t.Fatalf("expected a running glide: y=%v, scrolling=%t", bound.Y(), bound.Scrolling())
		}
	}
	begin()
	r.Scroll(ui.Point{X: 30, Y: 30}, 0, -30)
	woff := first.Y()
	if first.Scrolling() {
		t.Fatal("wheel input did not take over the native glide")
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if first.Y() != woff || first.Scrolling() {
		t.Fatalf("preference change resumed a canceled destination: y=%v, scrolling=%t", first.Y(), first.Scrolling())
	}
	r.SetPreferences(ui.Preferences{})
	begin()
	firstY := first.Y()
	state.Set(&second)
	second.ScrollTo(second.X(), 40)
	r.Frame()
	if first.Y() != firstY || second.Y() != 40 || second.Scrolling() {
		t.Fatalf("rebind changed an accepted location or kept a glide: first=%+v second=%+v", first, second)
	}
	begin()
	secondY := second.Y()
	show.Set(false)
	r.Frame()
	r.Advance(time.Second)
	if second.Y() != secondY || r.FrameRequested() {
		t.Fatalf("unmount kept the active glide: y=%v, scrolling=%t", second.Y(), second.Scrolling())
	}
	show.Set(true)
	r.Frame()
	if second.Y() != secondY || second.Scrolling() {
		t.Fatal("remount resumed an old glide")
	}
}

func TestScrollAreaScrollToSurvivesReplacingTheViewportWithTheSameState(t *testing.T) {
	var state ui.ScrollState = *ui.NewScrollState()
	target := ui.NewSignal(float32(0))
	r := ui.NewTester(func() {
		ui.DynamicOn(target.Get, func(destination float32) {
			parts := ScrollAreaWith(ScrollAreaProps{State: &state}, func() {
				ui.Box().Style(s.Width(200), s.Height(500), s.NoShrink(true))
			})
			parts.Root.Style(s.Width(200), s.Height(100))
			if destination != 0 {
				parts.ScrollTo(0, destination, ui.Animation{Duration: 500 * time.Millisecond})
			}
		})
	}, 300, 200)
	target.Set(300)
	r.Frame()
	r.Advance(75 * time.Millisecond)
	if !state.Scrolling() {
		t.Fatal("original viewport did not start its glide")
	}
	target.Set(160)
	r.Frame()
	r.Advance(550 * time.Millisecond)
	if state.Y() != 160 || state.Scrolling() {
		t.Fatalf("removing the old viewport canceled its replacement's glide: y=%v, scrolling=%t", state.Y(), state.Scrolling())
	}
}

func TestScrollAreaBoundOffsetTakesOverAnActiveGlide(t *testing.T) {
	var state ui.ScrollState = *ui.NewScrollState()
	var settled []ScrollAreaPosition
	var parts ScrollAreaParts
	r := ui.NewTester(func() {
		parts = ScrollAreaWith(ScrollAreaProps{State: &state, OnScrollSettled: func(p ScrollAreaPosition) { settled = append(settled, p) }},
			func() { ui.Box().Style(s.Width(200), s.Height(500), s.NoShrink(true)) })
		parts.Root.Style(s.Width(200), s.Height(100))
	}, 300, 200)
	parts.ScrollTo(0, 360, ui.Animation{Duration: 500 * time.Millisecond})
	r.Frame()
	r.Advance(100 * time.Millisecond)
	if !state.Scrolling() || state.Y() <= 0 || state.Y() >= 360 {
		t.Fatalf("expected an active glide: %+v", state)
	}
	state.ScrollTo(state.X(), 82)
	r.Frame()
	if state.Y() != 82 || state.Scrolling() {
		t.Fatalf("active glide overwrote a bound scroll offset: %+v", state)
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	r.Advance(600 * time.Millisecond)
	if state.Y() != 82 || len(settled) != 1 || settled[0].Y != 82 {
		t.Fatalf("canceled destination came back or settled twice: state=%+v settled=%v", state, settled)
	}
}

func TestScrollAreaSettlementWaitsForDelayedGlidesAndDropsOldBindings(t *testing.T) {
	first, second := *ui.NewScrollState(), *ui.NewScrollState()
	state, show := &first, ui.NewSignal(true)
	binding := ui.NewSignal(state)
	var settled []ScrollAreaPosition
	r := ui.NewTester(func() {
		ui.Show(show, func() {
			ui.DynamicOn(binding.Get, func(bound *ui.ScrollState) {
				ScrollAreaWith(ScrollAreaProps{
					State: bound, OnScrollSettled: func(position ScrollAreaPosition) { settled = append(settled, position) },
				}, func() { ui.Box().Style(s.Width(200), s.Height(500), s.NoShrink(true)) }).Root.Style(s.Width(200), s.Height(100))
			})
		})
	}, 300, 200)
	state.ScrollTo(state.X(), 40)
	r.Frame()
	state.ScrollTo(0, 240, ui.Animation{Duration: 200 * time.Millisecond, Delay: 150 * time.Millisecond})
	r.Frame()
	r.Advance(120 * time.Millisecond)
	if len(settled) != 0 || state.Y() != 40 || !state.Scrolling() {
		t.Fatalf("delayed native glide settled its starting offset: %+v, offset=%v", settled, state.Y())
	}
	r.Advance(280 * time.Millisecond)
	if len(settled) != 0 || state.Y() != 240 {
		t.Fatalf("glide did not reach the destination before settlement: %+v, offset=%v", settled, state.Y())
	}
	r.Advance(120 * time.Millisecond)
	if len(settled) != 1 || settled[0].Y != 240 {
		t.Fatalf("glide did not settle at its destination: %+v", settled)
	}
	state.ScrollTo(state.X(), 150)
	r.Frame()
	second.ScrollTo(second.X(), 90)
	state = &second
	binding.Set(state)
	r.Frame()
	r.Advance(120 * time.Millisecond)
	if len(settled) != 1 {
		t.Fatalf("switching the binding reported the old scroll: %+v", settled)
	}
	state.ScrollTo(state.X(), 120)
	r.Frame()
	show.Set(false)
	r.Frame()
	r.Advance(120 * time.Millisecond)
	if len(settled) != 1 || r.FrameRequested() {
		t.Fatalf("unmounted viewport reported a scroll or left frames: %+v", settled)
	}
}

func TestScrollAreaOverflowEdgesUseThresholdsAndLogicalDirection(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			var state ui.ScrollState = *ui.NewScrollState()
			var changes []ScrollAreaOverflow
			var latest func() ScrollAreaOverflow
			scrolls := 0
			threshold := ui.NewSignal(ScrollAreaEdgeThreshold{XStart: 12, XEnd: 30, YStart: 20, YEnd: 40})
			p := ScrollAreaProps{
				Orientation: ui.Horizontal | ui.Vertical, State: &state, Label: "Overview", Scrollbars: ScrollbarsHidden,
				OverflowEdgeThresholdSource: threshold.Get,
				OnOverflowChange:            func(v ScrollAreaOverflow) { changes = append(changes, v) },
				OnScroll:                    func(ScrollAreaPosition) { scrolls++ },
			}
			r := ui.NewTester(func() {
				parts := ScrollAreaWith(p, func() { ui.Box().Style(s.Width(500), s.Height(420), s.NoShrink(true)) })
				parts.Root.Style(s.Width(200), s.Height(100))
				latest = parts.Overflow
			}, 300, 200)
			if rtl {
				r.SetDirection(ui.RightToLeft)
			}
			check := func(count int, want ScrollAreaOverflow) {
				t.Helper()
				r.Frame()
				r.Frame()
				if latest() != want || len(changes) != count || changes[count-1] != want {
					t.Fatalf("parts=%+v changes=%+v, want %d updates ending in %+v", latest(), changes, count, want)
				}
			}
			start := ScrollAreaOverflow{HasX: true, HasY: true, XEnd: true, YEnd: true}
			check(1, start)
			if scrolls != 0 {
				t.Fatal("initial overflow was reported as a scroll")
			}
			state.ScrollTo(12, 20)
			check(1, start)
			view := scrollAccess(t, r, ui.RoleScroll, "Overview").Bounds
			dx := float32(1)
			if rtl {
				dx = -dx
			}
			r.Scroll(ui.Point{X: view.X + 40, Y: view.Y + 40}, dx, 1)
			if state.X() != 13 || state.Y() != 21 {
				t.Fatalf("native scroll did not move in the logical direction: %v", state)
			}
			check(2, ScrollAreaOverflow{HasX: true, HasY: true, XStart: true, XEnd: true, YStart: true, YEnd: true})
			state.ScrollTo(state.MaxX()-30, state.MaxY()-40)
			end := ScrollAreaOverflow{HasX: true, HasY: true, XStart: true, YStart: true}
			check(3, end)
			scrollCount := scrolls
			threshold.Update(func(v ScrollAreaEdgeThreshold) ScrollAreaEdgeThreshold { v.XEnd = 29; return v })
			end.XEnd = true
			check(4, end)
			threshold.Update(func(v ScrollAreaEdgeThreshold) ScrollAreaEdgeThreshold { v.YEnd = float32(math.NaN()); return v })
			end.YEnd = true
			check(5, end)
			r.Advance(time.Second)
			if scrolls != scrollCount || len(changes) != 5 || r.FrameRequested() {
				t.Fatal("threshold-only changes scrolled or left idle frames pending")
			}
		})
	}
}

func TestScrollAreaOverflowTracksContentAndViewportWithoutScrolling(t *testing.T) {
	var changes []ScrollAreaOverflow
	var latest func() ScrollAreaOverflow
	scrolls, changed := 0, 0
	width, height, viewportWidth := ui.NewSignal(float32(120)), ui.NewSignal(float32(90)), ui.NewSignal(float32(200))
	r := ui.NewTester(func() {
		parts := ScrollAreaWith(ScrollAreaProps{Orientation: ui.Horizontal | ui.Vertical,
			OnOverflowChange: func(v ScrollAreaOverflow) { changes = append(changes, v) },
			OnScroll:         func(ScrollAreaPosition) { scrolls++ },
		}, func() { ui.Box().Style(s.Width(width.Get), s.Height(height.Get), s.NoShrink(true)) })
		parts.Root.Style(s.Width(viewportWidth.Get), s.Height(100))
		parts.Root.OnChange(func() {
			changed++
		})
		latest = parts.Overflow
	}, 400, 200)
	check := func(count int, want ScrollAreaOverflow) {
		t.Helper()
		r.Frame()
		r.Frame()
		if latest() != want || len(changes) != count || changes[count-1] != want || scrolls != 0 || changed != 0 {
			t.Fatalf("overflow should follow accepted geometry alone: parts=%+v updates=%+v scrolls=%d changed=%d", latest(), changes, scrolls, changed)
		}
	}
	check(1, ScrollAreaOverflow{})
	width.Set(320)
	height.Set(180)
	check(2, ScrollAreaOverflow{HasX: true, HasY: true, XEnd: true, YEnd: true})
	viewportWidth.Set(360)
	check(3, ScrollAreaOverflow{HasY: true, YEnd: true})
	height.Set(80)
	check(4, ScrollAreaOverflow{})
}

func TestScrollAreaPreservesParentTextAndCompleteScopedTokens(t *testing.T) {
	custom := theme.Light()
	custom.Primary, custom.Border = s.RGB(90, 20, 210), s.RGB(230, 40, 60)
	var inside theme.Tokens
	var nativeBefore, nativeAfter *ui.Theme
	r := ui.NewTester(func() {
		c := ui.Current()
		theme.Scope(custom).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Font("monospace"), s.FontSize(24), s.TextColor(s.RGB(10, 40, 190)), s.Padding(20)).Children(func() {
				ui.Box().Style(s.Height(48)).Children(func() { ui.Text("Inherited style").Label("Reference text").Style(s.AlignSelf(s.Start)) })
				nativeBefore = c.Theme()
				ScrollAreaWith(ScrollAreaProps{Label: "Styled region"}, func() {
					inside = *theme.TokensOf()
					ui.Text("Inherited style").Label("Inside text").Style(s.AlignSelf(s.Start))
				}).Root.Style(s.Width(300), s.Height(100))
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
	state, value := *ui.NewScrollState(), ui.NewSignal("draft")
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			ScrollAreaWith(ScrollAreaProps{State: &state, Label: "Keyboard region"}, func() {
				control.Input(value, control.InputProps{Label: "Draft"})
				ui.Box().Style(s.Height(500), s.NoShrink(true))
			}).Root.Style(s.Width(240), s.Height(140))
			ui.Button("After region")
		})
	}, 400, 350)
	r.Key(0, ui.KeyTab)
	if !r.Focused("Keyboard region") {
		t.Fatal("overflowing native viewport was not a keyboard target")
	}
	r.Key(0, ui.KeyPageDown)
	if state.Y() <= 0 {
		t.Fatal("native viewport PageDown did not scroll")
	}
	r.Key(0, ui.KeyHome)
	displayClick(t, r, "Draft")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("Edited draft")
	view := scrollAccess(t, r, ui.RoleScroll, "Keyboard region").Bounds
	r.Press(ui.Point{X: view.X + view.W - 5, Y: view.Y + 8}, 0)
	r.MoveTo(ui.Point{X: view.X + view.W + 30, Y: view.Y + 40})
	r.CancelPress()
	if !r.Focused("Draft") || value.Get() != "Edited draft" {
		t.Fatalf("thumb capture/cancel stole editor state/focus: value=%q offset=%g", value.Get(), state.Y())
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
	state, value, contentHeight := *ui.NewScrollState(), ui.NewSignal("draft"), ui.NewSignal(float32(320))
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Children(func() {
			ui.Button("Before region")
			ScrollAreaWith(ScrollAreaProps{State: &state, Label: "Keyboard region"}, func() {
				control.Input(value, control.InputProps{Label: "Draft"})
				ui.Box().Style(s.Height(contentHeight.Get), s.NoShrink(true))
			}).Root.Style(s.Width(240), s.Height(140))
			ui.Button("After region")
		})
	}, 400, 350)

	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyTab)
	if state.MaxY() <= 0 || !r.Focused("Keyboard region") {
		t.Fatal("overflowing viewport did not receive focus")
	}
	contentHeight.Set(20)
	r.Frame()
	if state.MaxY() != 0 {
		t.Fatalf("content still overflows after shrinking: maxY=%g", state.MaxY())
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Draft") {
		t.Fatal("Tab did not advance from the viewport to its editor")
	}
	r.Key(ui.Shift, ui.KeyTab)
	if !r.Focused("Before region") {
		t.Fatal("Shift+Tab did not skip the non-overflowing viewport")
	}

	contentHeight.Set(320)
	r.Frame()
	r.Key(0, ui.KeyTab)
	if !r.Focused("Keyboard region") {
		t.Fatal("viewport did not rejoin tab order when overflow returned")
	}
	contentHeight.Set(20)
	r.Frame()
	r.Key(ui.Shift, ui.KeyTab)
	if !r.Focused("Before region") {
		t.Fatal("Shift+Tab did not move backwards from the shrinking viewport")
	}
}

func TestScrollAreaDefaultNestedBoundaryChainingUsesNativeOffsets(t *testing.T) {
	inner, outer := *ui.NewScrollState(), *ui.NewScrollState()
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20)).Children(func() {
			ScrollAreaWith(ScrollAreaProps{State: &outer, Label: "Outer region"}, func() {
				ScrollAreaWith(ScrollAreaProps{State: &inner, Label: "Inner region"}, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(400), s.NoShrink(true))
				}).Root.Style(s.Width(200), s.Height(100), s.NoShrink(true))
				ui.Box().Style(s.Height(600), s.NoShrink(true))
			}).Root.Style(s.Width(260), s.Height(220))
		})
	}, 400, 350)
	view := scrollAccess(t, r, ui.RoleScroll, "Inner region").Bounds
	r.Scroll(ui.Point{X: view.X + 30, Y: view.Y + 30}, 0, 80)
	if inner.Y() != 80 || outer.Y() != 0 {
		t.Fatal("inner native region did not consume a scroll within its range")
	}
	inner.ScrollTo(inner.X(), math.MaxFloat32)
	r.Frame()
	r.Scroll(ui.Point{X: view.X + 30, Y: view.Y + 30}, 0, 80)
	if inner.Y() != inner.MaxY() || outer.Y() != 80 {
		t.Fatalf("edge did not chain outward: inner=%+v outer=%+v", inner, outer)
	}
}

func TestScrollAreaHorizontalPageKeysStayWithTheFocusedViewport(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var strip, page ui.ScrollState = *ui.NewScrollState(), *ui.NewScrollState()
			draft := ui.NewSignal("abcdef")
			r := ui.NewTester(func() {
				ui.Column().Direction(direction).Children(func() {
					ScrollAreaWith(ScrollAreaProps{State: &page, Label: "Document"}, func() {
						ScrollAreaWith(ScrollAreaProps{State: &strip, Label: "Strip", Orientation: ui.Horizontal}, func() {
							control.Input(draft, control.InputProps{Label: "Draft"}).Style(s.Width(140), s.NoShrink(true))
							ui.Box().Style(s.Width(600), s.Height(40), s.NoShrink(true))
						}).Root.Style(s.Width(200), s.Height(75), s.NoShrink(true))
						ui.Box().Style(s.Height(500), s.NoShrink(true))
					}).Root.Style(s.Width(260), s.Height(170))
				})
			}, 350, 280)
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyTab)
			if !r.Focused("Strip") {
				t.Fatal("Tab did not reach the inner horizontal viewport")
			}
			r.Key(0, ui.KeyPageDown)
			if strip.X() != 160 || page.Y() != 0 {
				t.Fatalf("horizontal page forward moved the wrong axis: strip=%+v page=%+v", strip, page)
			}
			r.Key(0, ui.KeyEnd)
			if strip.X() != strip.MaxX() || page.Y() != 0 {
				t.Fatalf("End did not reach the logical end of the strip: strip=%+v page=%+v", strip, page)
			}
			r.Key(0, ui.KeyPageUp)
			if strip.X() != strip.MaxX()-160 || page.Y() != 0 {
				t.Fatalf("horizontal page backward moved the wrong axis: strip=%+v page=%+v", strip, page)
			}
			r.Key(0, ui.KeyHome)
			if strip.X() != 0 || page.Y() != 0 {
				t.Fatalf("Home did not reach the logical start of the strip: strip=%+v page=%+v", strip, page)
			}
			displayClick(t, r, "Draft")
			r.Key(0, ui.KeyEnd)
			if strip.X() != 0 || !r.Focused("Draft") || draft.Get() != "abcdef" {
				t.Fatalf("inner editor lost its own navigation: strip=%+v text=%q", strip, draft.Get())
			}
		})
	}
}

func TestScrollAreaDualAxisPageKeysFollowMeasuredOverflow(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var strip, page ui.ScrollState = *ui.NewScrollState(), *ui.NewScrollState()
			draft := ui.NewSignal("abcdef")
			height := ui.NewSignal(float32(48))
			r := ui.NewTester(func() {
				ui.Column().Direction(direction).Children(func() {
					ScrollAreaWith(ScrollAreaProps{State: &page, Label: "Document"}, func() {
						ScrollAreaWith(ScrollAreaProps{State: &strip, Label: "Canvas", Orientation: ui.Horizontal | ui.Vertical}, func() {
							ui.Row().Style(s.Width(600), s.Height(height.Get), s.NoShrink(true), s.Align(s.Start)).Children(func() {
								control.Input(draft, control.InputProps{Label: "Draft"}).Style(s.Width(140), s.NoShrink(true))
							})
						}).Root.Style(s.Width(200), s.Height(75), s.NoShrink(true))
						ui.Box().Style(s.Height(500), s.NoShrink(true))
					}).Root.Style(s.Width(260), s.Height(170))
				})
			}, 350, 280)
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyTab)
			if !r.Focused("Canvas") || strip.MaxX() != 400 || strip.MaxY() != 0 || page.MaxY() <= 0 {
				t.Fatalf("fixture did not focus a horizontally overflowing canvas: canvas=%+v page=%+v", strip, page)
			}
			check := func(x, y float32) {
				t.Helper()
				if strip.X() != x || strip.Y() != y || page.Y() != 0 {
					t.Fatalf("keys moved the wrong viewport or axis: canvas=(%g,%g) page=%g, want (%g,%g)", strip.X(), strip.Y(), page.Y(), x, y)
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

			height.Set(300)
			r.Frame()
			r.Key(0, ui.KeyPageDown)
			check(0, 37.5)
			r.Key(0, ui.KeyEnd)
			check(0, strip.MaxY())
			r.Key(0, ui.KeyHome)
			check(0, 0)

			height.Set(48)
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
			if !r.Focused("Draft") || draft.Get() != ">abcdef!" {
				t.Fatalf("the canvas intercepted the focused editor's input: %q", draft.Get())
			}
		})
	}
}

func TestScrollAreaEmptyContentAndAxisChangesKeepFollowingEditorIdentity(t *testing.T) {
	axis := ui.NewSignal(ui.Vertical)
	initialized := 0
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20)).Children(func() {
			ui.DynamicOn(axis.Get, func(orientation ui.Orientation) {
				ScrollAreaWith(ScrollAreaProps{Orientation: orientation}, func() {
					if orientation&ui.Horizontal != 0 {
						ui.Box().Style(s.Width(500), s.Height(400))
					}
				}).Root.Style(s.Width(240), s.Height(100))
			})
			owner := ui.Column()
			value := ui.NewSignal(func() string { initialized++; return "draft" }())
			owner.Children(func() { control.Input(value, control.InputProps{Label: "Following editor"}) })
		})
	}, 400, 300)
	displayClick(t, r, "Following editor")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("edited")
	axis.Set(ui.Horizontal | ui.Vertical)
	r.Frame()
	if initialized != 1 || !r.Focused("Following editor") || scrollAccess(t, r, ui.RoleTextField, "Following editor").Value != "edited" {
		t.Fatal("empty callback or scrollbar insertion leaked identity")
	}
}

func scrollPointerTester(state *ui.ScrollState, orientation ui.Orientation, rtl bool, onScroll func(ScrollAreaPosition)) *ui.Tester {
	return ui.NewTester(func() {
		tokens := theme.Light()
		tokens.Border = s.RGB(230, 30, 70)
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			root := ui.Column().Style(s.Padding(20))
			if rtl {
				root.Direction(ui.RightToLeft)
			}
			root.Children(func() {
				ScrollAreaWith(ScrollAreaProps{Orientation: orientation, State: state, Label: "Pointer region", Scrollbars: ScrollbarsAlways, OnScroll: onScroll}, func() {
					ui.Box().Style(s.Width(600), s.Height(600), s.NoShrink(true), s.Background(s.RGB(20, 80, 180)))
				}).Root.Style(s.Width(200), s.Height(120))
			})
		})
	}, 700, 400)
}

func TestScrollAreaCallbackOverrideUsesNextAcceptedNativeOffset(t *testing.T) {
	state := *ui.NewScrollState()
	var reports []float32
	r := scrollPointerTester(&state, ui.Vertical, false, func(p ScrollAreaPosition) {
		reports = append(reports, p.Y)
		if len(reports) == 1 {
			state.ScrollTo(state.X(), 0)
		}
	})
	view := scrollAccess(t, r, ui.RoleScroll, "Pointer region").Bounds
	r.Scroll(ui.Point{X: view.X + 20, Y: view.Y + 20}, 0, 100)
	r.Frame()
	if state.Y() != 0 || len(reports) != 2 || reports[0] != 100 || reports[1] != 0 {
		t.Fatalf("reentrant callback swallowed the replacement offset: state=%+v reports=%v", state, reports)
	}
	r.Advance(time.Second)
	if r.FrameRequested() || len(reports) != 2 {
		t.Fatal("accepted callback replacement created an idle loop")
	}
}

func TestScrollAreaInvalidOrientationMarksRealViewportWithoutDisablingContent(t *testing.T) {
	state, value := *ui.NewScrollState(), ui.NewSignal("")
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20)).Children(func() {
			ScrollAreaWith(ScrollAreaProps{Orientation: ui.Orientation(255), State: &state, Label: "Invalid region"}, func() {
				control.Input(value, control.InputProps{Label: "Editable child"})
				ui.Box().Style(s.Width(500), s.Height(500), s.NoShrink(true))
			}).Root.Style(s.Width(240), s.Height(140))
		})
	}, 400, 300)
	view := scrollAccess(t, r, ui.RoleScroll, "Invalid region")
	if !view.Invalid || view.Disabled || state.MaxX() != 0 || state.MaxY() <= 0 {
		t.Fatalf("invalid axis was not a finite, usable native fallback: %+v state=%+v", view, state)
	}
	displayClick(t, r, "Editable child")
	r.Type("still editable")
	if value.Get() != "still editable" {
		t.Fatal("invalid scroll configuration disabled independent content")
	}
}

func TestScrollAreaMatchesMyGoScrollbarPixelsAndInput(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			for _, axis := range []ui.Orientation{ui.Vertical, ui.Horizontal, ui.Horizontal | ui.Vertical} {
				for _, visibility := range []ScrollbarVisibility{ScrollbarsAuto, ScrollbarsAlways, ScrollbarsHidden} {
					t.Run(fmt.Sprintf("dark=%v/rtl=%v/axis=%d/visibility=%d", dark, rtl, axis, visibility), func(t *testing.T) {
						states := [2]ui.ScrollState{*ui.NewScrollState(), *ui.NewScrollState()}
						render := func(reference bool, state *ui.ScrollState) *ui.Tester {
							return ui.NewTester(func() {
								tokens := theme.Light()
								if dark {
									tokens = theme.Dark()
								}
								native := tokens.Theme()
								native.Scrollbar, native.ScrollbarWidth = s.RGB(210, 20, 120), 8
								ui.Themed(native).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(native.Background)).Children(func() {
									root := ui.Column().Style(s.Padding(20))
									if rtl {
										root.Direction(ui.RightToLeft)
									}
									root.Children(func() {
										content := func() {
											ui.Box().Style(s.Width(600), s.Height(500), s.NoShrink(true), s.Background(s.RGB(20, 80, 180)))
										}
										if !reference {
											ScrollAreaWith(ScrollAreaProps{Orientation: axis, State: state, Scrollbars: visibility, Label: "Parity viewport"}, content).Root.Style(s.Width(200), s.Height(120))
											return
										}
										ui.Box().Style(s.Width(200), s.Height(120), s.Overflow(s.Clip)).Children(func() {
											var viewport ui.Element
											switch axis {
											case ui.Horizontal:
												viewport = ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX))
											case ui.Horizontal | ui.Vertical:
												viewport = ui.ScrollView().Style(s.Overflow(s.ScrollBoth))
											default:
												viewport = ui.ScrollView()
											}
											viewport.Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).TrackScroll(state).FocusRing(false).Label("Parity viewport").
												Scrollbars(visibility != ScrollbarsHidden).KeepScrollbars(visibility == ScrollbarsAlways).
												Children(func() { content() })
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
							if states[0].X() != states[1].X() || states[0].Y() != states[1].Y() || states[0].MaxX() != states[1].MaxX() || states[0].MaxY() != states[1].MaxY() || !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
								t.Fatalf("%s differs from ui.Scroll: actual=%+v reference=%+v", stage, states[0], states[1])
							}
						}
						check("initial")
						initial := bytes.Clone(actual.Image().Pix)
						actual.SetPreferences(ui.Preferences{AlwaysShowScrollbars: true})
						reference.SetPreferences(ui.Preferences{AlwaysShowScrollbars: true})
						check("system always shows scrollbars")
						if changed := !bytes.Equal(initial, actual.Image().Pix); changed != (visibility == ScrollbarsAuto) {
							t.Fatal("only automatic scrollbars should change with the system preference")
						}
						actual.SetPreferences(ui.Preferences{})
						reference.SetPreferences(ui.Preferences{})
						check("system preference restored")
						actual.MoveTo(ui.Point{X: hoverX, Y: hoverY})
						reference.MoveTo(ui.Point{X: hoverX, Y: hoverY})
						check("hover")
						dx := float32(70)
						if rtl {
							dx = -dx
						}
						actual.Scroll(ui.Point{X: hoverX, Y: hoverY}, dx, 50)
						reference.Scroll(ui.Point{X: hoverX, Y: hoverY}, dx, 50)
						check("wheel")
						if visibility != ScrollbarsHidden {
							for i := range states {
								states[i].ScrollTo(0, 0)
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
							actual.Press(ui.Point{X: x, Y: y}, 0)
							reference.Press(ui.Point{X: x, Y: y}, 0)
							check("press")
							actual.MoveTo(ui.Point{X: x + dx, Y: y + 30})
							reference.MoveTo(ui.Point{X: x + dx, Y: y + 30})
							check("drag")
							if states[0].X() == 0 && states[0].Y() == 0 {
								t.Fatal("native thumb did not move the content")
							}
							actual.Release(ui.Point{X: x + dx, Y: y + 30})
							reference.Release(ui.Point{X: x + dx, Y: y + 30})
							check("release")
						}
					})
				}
			}
		}
	}
}

func TestScrollAreaVisibilityChangesPreserveEditorAndScrollState(t *testing.T) {
	var state ui.ScrollState = *ui.NewScrollState()
	visibility := ui.NewSignal(ScrollbarsAuto)
	initialized := 0
	value := ui.NewSignal("draft")
	r := ui.NewTester(func() {
		theme.Apply()
		ScrollAreaWith(ScrollAreaProps{State: &state, Label: "Stateful region", ScrollbarsSource: visibility.Get}, func() {
			owner := ui.Column()
			func() bool { initialized++; return true }()
			owner.Children(func() {
				control.Input(value, control.InputProps{Label: "Persistent editor"})
				ui.Box().Style(s.Height(600), s.NoShrink(true))
			})
		}).Root.Style(s.Width(240), s.Height(140))
	}, 400, 300)
	displayClick(t, r, "Persistent editor")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("edited")
	for _, next := range []ScrollbarVisibility{ScrollbarsHidden, ScrollbarsAlways, ScrollbarsAuto} {
		visibility.Set(next)
		r.Frame()
		if initialized != 1 || !r.Focused("Persistent editor") || value.Get() != "edited" {
			t.Fatal("visibility change replaced the editor or lost focus")
		}
		r.Scroll(ui.Point{X: 30, Y: 60}, 0, 40)
		if state.Y() <= 0 {
			t.Fatal("visibility policy disabled native scrolling")
		}
		state.ScrollTo(state.X(), 0)
		r.Frame()
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("settled native viewport retained animation frames")
	}
}
