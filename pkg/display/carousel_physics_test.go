package display

import (
	"fmt"
	"image/color"
	"math"

	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type carouselPhysicsState struct {
	Selected, Previous                                             int
	Location, Offset, PreviousLocation, Target, Velocity, Duration float64
	PointerDown                                                    bool
	Event                                                          string
}

func carouselPhysicsSample(api *CarouselController) carouselPhysicsState {
	s := api.Snapshot()
	e := s.Engine
	return carouselPhysicsState{Selected: s.Selected, Previous: s.Previous, Location: e.Location, Offset: e.OffsetLocation, PreviousLocation: e.PreviousLocation, Target: e.Target, Velocity: e.Velocity, Duration: e.Duration, PointerDown: e.PointerDown}
}
func carouselPhysicsTester(api *CarouselController, selected *ui.Signal[int], reduced bool, extra func(), before, after *CarouselSnapshot) *ui.Tester {
	return ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(64)).Children(func() {
			CarouselContainer(selected, CarouselContainerProps{Count: 5, Height: 120, Align: CarouselAlignStart, Controller: api}, func() {
				if before != nil {
					watchCarouselSnapshot(before)
				}
				CarouselContent(CarouselContentProps{Spacing: CarouselValue(float32(0))}, func() {
					for i := range 5 {
						CarouselItem(i, CarouselItemProps{Key: i, Basis: CarouselFraction(.5)}, func() {
							carouselColorSlide(i)
							if i == 0 && extra != nil {
								extra()
							}
						})
					}
				})
				if after != nil {
					watchCarouselSnapshot(after)
				}
			})
		})
	}, 728, 400, ui.TesterOptions{ReduceMotion: reduced})
}
func assertCarouselPhysicsState(t *testing.T, label string, got, want carouselPhysicsState) {
	t.Helper()
	if got.Selected != want.Selected || got.Previous != want.Previous || got.PointerDown != want.PointerDown || got.Event != want.Event {
		t.Fatalf("%s state got=%+v want=%+v", label, got, want)
	}
	a, b := []float64{got.Location, got.Offset, got.PreviousLocation, got.Target, got.Velocity, got.Duration}, []float64{want.Location, want.Offset, want.PreviousLocation, want.Target, want.Velocity, want.Duration}
	for i := range a {
		if math.IsNaN(a[i]) || math.IsInf(a[i], 0) || math.IsNaN(b[i]) || math.IsInf(b[i], 0) || math.Abs(a[i]-b[i]) > 1e-7 {
			t.Fatalf("%s vector%d got=%+v want=%+v", label, i, got, want)
		}
	}
}

func TestCarouselPhysicsOptionsCopyMergeAndMedia(t *testing.T) {
	duration, threshold, free, skip := 40., 12., true, true
	options := CarouselOptions{Duration: &duration, DragThreshold: &threshold, DragFree: &free, SkipSnaps: &skip, Breakpoints: []CarouselBreakpoint{{Key: "wide", When: CarouselMedia{MinWidth: CarouselValue(float32(700))}, Options: CarouselOptions{Duration: CarouselValue(18.), DragThreshold: CarouselValue(0.), DragFree: CarouselValue(false)}}}}
	api, err := NewCarouselController(options)
	if err != nil {
		t.Fatal(err)
	}
	duration, threshold, free, skip = 0, 0, false, false
	base := carouselResolveOptions(api.baseOptions(), CarouselEnvironment{Width: 600})
	wide := carouselResolveOptions(api.baseOptions(), CarouselEnvironment{Width: 800})
	if base.Duration != 40 || base.DragThreshold != 12 || !base.DragFree || !base.SkipSnaps || wide.Duration != 18 || wide.DragThreshold != 0 || wide.DragFree || !wide.SkipSnaps {
		t.Fatalf("copy/partial/media lost physical fields: %+v %+v", base, wide)
	}
	for _, bad := range []float64{-1, math.NaN(), math.Inf(1)} {
		for _, o := range []CarouselOptions{{Duration: CarouselValue(bad)}, {DragThreshold: CarouselValue(bad)}} {
			if o.Validate() == nil {
				t.Fatalf("accepted invalid physical option %+v", o)
			}
		}
	}
	selected := ui.NewSignal(0)
	r := carouselPhysicsTester(api, selected, false, nil, nil, nil)
	if api.EngineSnapshot().Options.Duration != 18 {
		t.Fatal("window media did not resolve source duration")
	}
	api.Configure(CarouselOptions{Duration: CarouselValue(0.), DragFree: CarouselValue(false), SkipSnaps: CarouselValue(false)})
	r.Frame()
	r.Resize(600, 400)
	opts := api.EngineSnapshot().Options
	if opts.Duration != 0 || opts.DragFree || opts.SkipSnaps {
		t.Fatalf("explicit zero/false not applied after media stopped matching: %+v", opts)
	}
}

func TestCarouselPhysicsHiddenAndReducedPolicy(t *testing.T) {
	api, _ := NewCarouselController(CarouselOptions{})
	selected := ui.NewSignal(0)
	r := carouselPhysicsTester(api, selected, false, nil, nil, nil)
	api.ScrollTo(3, false)
	r.Frame()
	r.Advance(50 * time.Millisecond)
	before := api.EngineSnapshot()
	r.SetWindowHidden(true)
	r.Advance(5 * time.Second)
	if got := api.EngineSnapshot(); got.Location != before.Location || got.OffsetLocation != before.OffsetLocation {
		t.Fatal("hidden scheduler advanced")
	}
	r.SetWindowHidden(false)
	resumed := api.EngineSnapshot()
	if math.Abs(resumed.Location-before.Location) > math.Abs(before.Target-before.Location)/2 {
		t.Fatal("visible resume caught up hidden wall time")
	}
	r.Advance(3 * time.Second)
	if r.FrameRequested() || math.Abs(api.EngineSnapshot().Target-api.EngineSnapshot().OffsetLocation) > .001 {
		t.Fatal("resumed physics did not settle")
	}
	reducedAPI, _ := NewCarouselController(CarouselOptions{})
	selected.Set(0)
	reduced := carouselPhysicsTester(reducedAPI, selected, true, nil, nil, nil)
	reducedAPI.ScrollNext(false)
	reduced.Frame()
	if selected.Get() != 1 || reduced.FrameRequested() || reducedAPI.EngineSnapshot().Location != -300 || reducedAPI.EngineSnapshot().OffsetLocation != -300 {
		t.Fatalf("native reduced policy left motion %+v", reducedAPI.Snapshot())
	}
}

func TestCarouselPhysicsCaptureCancelThresholdAndChildButton(t *testing.T) {
	api, _ := NewCarouselController(CarouselOptions{DragThreshold: CarouselValue(500.)})
	selected, clicks := ui.NewSignal(0), 0
	r := carouselPhysicsTester(api, selected, false, func() {
		button := ui.ButtonBase().Style(style.Width(180), style.Height(60)).Label("Child action").Children(func() { ui.Text("Action") })
		button.OnClick(func() {
			clicks++
		})
	}, nil, nil)
	r.Click("Child action")
	if clicks != 1 {
		t.Fatal("carousel stole child tap")
	}
	r.Press(ui.Point{X: 514, Y: 154}, 0)
	r.Advance(20 * time.Millisecond)
	r.MoveTo(ui.Point{X: 364, Y: 154})
	r.Advance(20 * time.Millisecond)
	r.Release(ui.Point{X: 364, Y: 154})
	// This navigation occurs BELOW the configured click threshold: the source
	// navigation threshold and click threshold are distinct contracts.
	if selected.Get() == 0 || api.EngineSnapshot().ClickSuppressed {
		t.Fatalf("click threshold used as navigation threshold: %+v", api.Snapshot())
	}
	r.Advance(3 * time.Second)
	api.Configure(CarouselOptions{DragThreshold: CarouselValue(10.)})
	api.ScrollTo(0, true)
	r.Frame()
	r.Press(ui.Point{X: 514, Y: 154}, 0)
	r.Advance(20 * time.Millisecond)
	r.MoveTo(ui.Point{X: 400, Y: 154})
	if !api.EngineSnapshot().PointerDown || !api.EngineSnapshot().ClickSuppressed {
		t.Fatal("captured threshold/press state missing")
	}
	r.CancelPress()
	r.Advance(3 * time.Second)
	if selected.Get() != 0 || api.EngineSnapshot().PointerDown || math.Abs(api.EngineSnapshot().OffsetLocation) > .001 {
		t.Fatalf("cancel committed a fling: %+v", api.Snapshot())
	}
	// An interactive descendant owns its pointer in the public SDK; its ordinary
	// click remains usable. No parent takeover or click suppression is claimed.
	if !slices.Contains(api.SlidesInView(), 0) {
		t.Fatal("cancel lost slide visibility")
	}
}

func TestCarouselControllerNativeFingerCancelDoesNotThrow(t *testing.T) {
	api, err := NewCarouselController(CarouselOptions{})
	if err != nil {
		t.Fatal(err)
	}
	selected := ui.NewSignal(0)
	r := carouselPhysicsTester(api, selected, true, nil, nil, nil)
	const x, y = 210, 124
	drag := func() {
		r.FingerDown(ui.Point{X: x, Y: y})
		r.Advance(20 * time.Millisecond)
		r.FingerMove(ui.Point{X: 90, Y: y})
		r.Advance(20 * time.Millisecond)
		r.FingerMove(ui.Point{X: 30, Y: y})
		if !api.EngineSnapshot().PointerDown || !api.EngineSnapshot().ClickSuppressed {
			t.Fatalf("native viewport did not capture the touch drag: %+v", api.EngineSnapshot())
		}
	}
	drag()
	r.FingerCancel()
	if selected.Get() != 0 || api.EngineSnapshot().PointerDown || math.Abs(api.EngineSnapshot().OffsetLocation) > .001 {
		t.Fatalf("native cancellation threw the track: %+v", api.Snapshot())
	}
	r.FingerDown(ui.Point{X: x, Y: y})
	r.Advance(20 * time.Millisecond)
	r.FingerMove(ui.Point{X: 90, Y: y})
	r.Advance(20 * time.Millisecond)
	r.FingerUp(ui.Point{X: 30, Y: y})
	if selected.Get() == 0 || api.EngineSnapshot().PointerDown {
		t.Fatalf("normal release outside the viewport did not throw: %+v", api.Snapshot())
	}
}

func TestCarouselSlideActionKeepsClicksAndFollowsDragFromButton(t *testing.T) {
	api, err := NewCarouselController(CarouselOptions{DragThreshold: CarouselValue(10.)})
	if err != nil {
		t.Fatal(err)
	}
	selected, clicks := ui.NewSignal(0), 0
	r := carouselPhysicsTester(api, selected, true, func() {
		button := ui.ButtonBase().Style(style.Width(180), style.Height(45)).Label("Slide action").Children(func() { ui.Text("Action") })
		CarouselSlideAction(button, func() { clicks++ })
	}, nil, nil)
	button, ok := r.AccessByRole(ui.RoleButton, "Slide action")
	if !ok {
		t.Fatal("missing native action")
	}
	x, y := button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2
	if err := r.Click("Slide action"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyEnter)
	if clicks != 2 || selected.Get() != 0 {
		t.Fatalf("pointer tap and keyboard activation: clicks=%d selected=%d", clicks, selected.Get())
	}
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(40 * time.Millisecond)
	r.MoveTo(ui.Point{X: x - 8, Y: y})
	r.Advance(350 * time.Millisecond)
	r.Release(ui.Point{X: x - 8, Y: y})
	if clicks != 3 || selected.Get() != 0 {
		t.Fatalf("movement below the click threshold: clicks=%d selected=%d", clicks, selected.Get())
	}
	api.ScrollTo(0, true)
	r.Frame()
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(40 * time.Millisecond)
	r.MoveTo(ui.Point{X: x - 18, Y: y})
	if state := api.EngineSnapshot(); !state.PointerDown || !state.ClickSuppressed || math.Abs(state.Target+18) > .1 {
		t.Fatalf("button drag did not use the controller's pointer and threshold: %+v", state)
	}
	r.Advance(350 * time.Millisecond)
	r.Release(ui.Point{X: x - 18, Y: y})
	if clicks != 3 || api.EngineSnapshot().PointerDown {
		t.Fatalf("drag within the button activated it or kept capture: clicks=%d", clicks)
	}
	api.ScrollTo(0, true)
	r.Frame()
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(20 * time.Millisecond)
	r.MoveTo(ui.Point{X: x - 70, Y: y})
	r.Advance(20 * time.Millisecond)
	r.MoveTo(ui.Point{X: x - 150, Y: y})
	if got := api.EngineSnapshot().Target; math.Abs(got+150) > .1 {
		t.Fatalf("button moved with the slide and distorted pointer samples: target=%v", got)
	}
	r.Release(ui.Point{X: x - 150, Y: y})
	if selected.Get() == 0 || clicks != 3 || api.EngineSnapshot().PointerDown {
		t.Fatalf("release beyond the button failed to navigate without clicking: selected=%d clicks=%d", selected.Get(), clicks)
	}
}

func TestCarouselSlideActionFingerDragLeavesCrossAxisScrolling(t *testing.T) {
	api, err := NewCarouselController(CarouselOptions{DragThreshold: CarouselValue(10.)})
	if err != nil {
		t.Fatal(err)
	}
	var scroll ui.ScrollState = *ui.NewScrollState()
	var (
		selected *ui.Signal[int] = ui.NewSignal(0)
		clicks   int
	)
	r := ui.NewTesterWith(func() {
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).TrackScroll(&scroll).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(32), style.NoShrink(true)).Children(func() {
				CarouselContainer(selected, CarouselContainerProps{Count: 4, Height: 120, Align: CarouselAlignStart, Controller: api}, func() {
					CarouselContent(CarouselContentProps{}, func() {
						for i := range 4 {
							CarouselItem(i, CarouselItemProps{Key: i, Basis: CarouselFraction(.5)}, func() {
								carouselColorSlide(i)
								if i == 0 {
									button := ui.ButtonBase().Style(style.Width(190), style.Height(44)).Label("Slide action").Children(func() { ui.Text("Action") })
									CarouselSlideAction(button, func() { clicks++ })
								}
							})
						}
					})
				})
				ui.Box().Style(style.Height(440), style.NoShrink(true))
			})
		})
	}, 600, 260, ui.TesterOptions{ReduceMotion: true, Preferences: ui.Preferences{Pointer: ui.PointerCoarse}})
	press := func() (float32, float32) {
		t.Helper()
		button, ok := r.AccessByRole(ui.RoleButton, "Slide action")
		if !ok || scroll.MaxY() <= 0 {
			t.Fatal("fixture needs an action inside a carousel in a native scroll view")
		}
		x, y := button.Bounds.X+button.Bounds.W*.75, button.Bounds.Y+button.Bounds.H/2
		r.FingerDown(ui.Point{X: x, Y: y})
		return x, y
	}
	x, y := press()
	r.FingerUp(ui.Point{X: x, Y: y})
	if clicks != 1 || selected.Get() != 0 {
		t.Fatalf("tap did not activate the button once: clicks=%d selected=%d", clicks, selected.Get())
	}
	x, y = press()
	r.FingerMove(ui.Point{X: x - 9, Y: y})
	r.Advance(200 * time.Millisecond)
	r.FingerUp(ui.Point{X: x - 9, Y: y})
	if clicks != 2 || selected.Get() != 0 {
		t.Fatalf("touch movement below the carousel threshold lost the click: clicks=%d selected=%d", clicks, selected.Get())
	}
	api.ScrollTo(0, true)
	r.Frame()

	x, y = press()
	r.Advance(20 * time.Millisecond)
	r.FingerMove(ui.Point{X: x - 78, Y: y})
	r.Advance(20 * time.Millisecond)
	r.FingerMove(ui.Point{X: x - 150, Y: y})
	if state := api.EngineSnapshot(); !state.PointerDown || math.Abs(state.Target+150) > .1 || scroll.Y() != 0 {
		t.Fatalf("along-axis touch did not drag the carousel: engine=%+v scroll=%v", state, scroll.Y())
	}
	r.FingerUp(ui.Point{X: x - 150, Y: y})
	if selected.Get() == 0 || clicks != 2 || api.EngineSnapshot().PointerDown {
		t.Fatalf("swipe did not navigate without activating the button: selected=%d clicks=%d", selected.Get(), clicks)
	}
	api.ScrollTo(0, true)
	r.Frame()
	x, y = press()
	r.FingerMove(ui.Point{X: x - 90, Y: y})
	r.FingerCancel()
	if state := api.EngineSnapshot(); state.PointerDown || state.Target != 0 || clicks != 2 || selected.Get() != 0 {
		t.Fatalf("system cancellation committed the gesture: engine=%+v clicks=%d selected=%d", state, clicks, selected.Get())
	}
	button, ok := r.AccessByRole(ui.RoleButton, "Slide action")
	if !ok {
		t.Fatal("missing action after canceling the swipe")
	}
	x, y = button.Bounds.X+button.Bounds.W*.75, button.Bounds.Y+button.Bounds.H/2
	r.Touch(1, ui.TouchBegan, ui.Point{X: x, Y: y})
	r.FingerDown(ui.Point{X: x, Y: y})
	r.Touch(2, ui.TouchBegan, ui.Point{X: x + 40, Y: y + 12})
	r.Touch(2, ui.TouchMoved, ui.Point{X: x + 60, Y: y + 12})
	if api.EngineSnapshot().PointerDown {
		t.Fatal("the two-finger move left the action gesture captured")
	}
	r.Touch(1, ui.TouchEnded, ui.Point{X: x, Y: y})
	r.FingerUp(ui.Point{X: x, Y: y})
	r.Touch(2, ui.TouchEnded, ui.Point{X: x + 60, Y: y + 12})
	if clicks != 2 || selected.Get() != 0 {
		t.Fatalf("lifting after a two-finger gesture activated the action: clicks=%d selected=%d", clicks, selected.Get())
	}

	x, y = press()
	r.FingerMove(ui.Point{X: x + 2, Y: y - 3})
	r.FingerMove(ui.Point{X: x + 2, Y: y - 24})
	r.FingerMove(ui.Point{X: x + 2, Y: y - 55})
	r.FingerUp(ui.Point{X: x + 2, Y: y - 55})
	if scroll.Y() <= 0 || clicks != 2 || selected.Get() != 0 || api.EngineSnapshot().PointerDown {
		t.Fatalf("perpendicular touch did not scroll the page alone: scroll=%v selected=%d clicks=%d", scroll.Y(), selected.Get(), clicks)
	}
}

func TestCarouselPhysicsPinchDoesNotRestartFromRemainingFinger(t *testing.T) {
	api, err := NewCarouselController(CarouselOptions{})
	if err != nil {
		t.Fatal(err)
	}
	selected := ui.NewSignal(0)
	r := carouselPhysicsTester(api, selected, false, nil, nil, nil)
	var events []CarouselEventType
	listener := NewCarouselListener(func(_ *CarouselController, e CarouselEventType) { events = append(events, e) })
	api.On(CarouselPointerDown, listener)
	api.On(CarouselPointerUp, listener)
	r.Touch(1, ui.TouchBegan, ui.Point{X: 514, Y: 124})
	r.FingerDown(ui.Point{X: 514, Y: 124})
	r.Advance(20 * time.Millisecond)
	r.Touch(1, ui.TouchMoved, ui.Point{X: 304, Y: 124})
	r.FingerMove(ui.Point{X: 304, Y: 124})
	r.Touch(2, ui.TouchBegan, ui.Point{X: 344, Y: 144})
	if !api.EngineSnapshot().PointerDown {
		t.Fatal("a stationary second contact ended the drag")
	}
	r.Advance(20 * time.Millisecond)
	r.Touch(2, ui.TouchMoved, ui.Point{X: 380, Y: 144})
	if api.EngineSnapshot().PointerDown || !slices.Equal(events, []CarouselEventType{CarouselPointerDown, CarouselPointerUp}) {
		t.Fatalf("pinch did not release exactly once: %v", events)
	}
	r.Touch(1, ui.TouchEnded, ui.Point{X: 304, Y: 124})
	r.FingerUp(ui.Point{X: 304, Y: 124})
	r.FingerDown(ui.Point{X: 380, Y: 144})
	r.Touch(2, ui.TouchMoved, ui.Point{X: 420, Y: 144})
	r.FingerMove(ui.Point{X: 420, Y: 144})
	r.Touch(2, ui.TouchEnded, ui.Point{X: 420, Y: 144})
	r.FingerUp(ui.Point{X: 420, Y: 144})
	if len(events) != 2 {
		t.Fatalf("remaining finger restarted the drag: %v", events)
	}
	r.Touch(3, ui.TouchBegan, ui.Point{X: 514, Y: 124})
	r.FingerDown(ui.Point{X: 514, Y: 124})
	if !api.EngineSnapshot().PointerDown {
		t.Fatal("a fresh touch could not capture the viewport")
	}
	r.Touch(3, ui.TouchCanceled, ui.Point{})
	r.FingerCancel()
	if api.EngineSnapshot().PointerDown || !slices.Equal(events, []CarouselEventType{CarouselPointerDown, CarouselPointerUp, CarouselPointerDown, CarouselPointerUp}) {
		t.Fatalf("fresh touch did not complete its own lifecycle: %v", events)
	}
}

func assertCarouselPhysicsPaint(t *testing.T, r *ui.Tester, offset float64, loop bool) {
	t.Helper()
	im := r.Image()
	colors := []color.RGBA{{R: 220, A: 255}, {G: 170, A: 255}, {B: 220, A: 255}, {R: 200, G: 100, A: 255}, {R: 170, B: 170, A: 255}}
	for _, x := range []float64{80, 180, 400, 550} {
		point := x - offset
		if loop {
			point = math.Mod(math.Mod(point, 1500)+1500, 1500)
		}
		index := int(math.Floor(point / 300))
		if index < 0 || index >= 5 || math.Mod(point, 300) < 2 || math.Mod(point, 300) > 298 {
			continue
		}
		if got := im.RGBAAt(64+int(x), 124); got != colors[index] {
			t.Fatalf("native paint offset%.9f x%.0f got%+v expected slide%d=%+v", offset, x, got, index, colors[index])
		}
	}
	for i := range 5 {
		start := float64(i*300) + offset
		if loop {
			for start >= 600 {
				start -= 1500
			}
			for start+300 <= 0 {
				start += 1500
			}
		}
		intersects := start < 600-.01 && start+300 > .01
		_, visible := r.AccessByRole(ui.RoleGroup, fmt.Sprintf("Slide %d of 5", i+1))
		if intersects != visible {
			t.Fatalf("native AX offset%.9f slide%d start%.9f visible%v expected%v", offset, i, start, visible, intersects)
		}
	}
}

func TestCarouselPhysicsNativeAxesAndSingleSnap(t *testing.T) {
	for _, mode := range []struct {
		name      string
		axis      CarouselAxis
		direction CarouselDirection
	}{{"rtl", CarouselHorizontal, CarouselRTL}, {"vertical", CarouselVertical, CarouselLTR}, {"verticalRTL", CarouselVertical, CarouselRTL}} {
		t.Run(mode.name, func(t *testing.T) {
			api, _ := NewCarouselController(CarouselOptions{Axis: &mode.axis, Direction: &mode.direction})
			selected := ui.NewSignal(0)
			r := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(64)).Children(func() {
					CarouselContainer(selected, CarouselContainerProps{Count: 5, Height: 600, Controller: api, Align: CarouselAlignStart}, func() {
						CarouselContent(CarouselContentProps{Spacing: CarouselValue(float32(0))}, func() {
							for i := range 5 {
								CarouselItem(i, CarouselItemProps{Key: i, Basis: CarouselFraction(.5)}, func() { carouselColorSlide(i) })
							}
						})
					})
				})
			}, 728, 728)
			x, y, mx, my := float32(514), float32(364), float32(364), float32(364)
			if mode.axis == CarouselVertical {
				x, y, mx, my = 364, 514, 364, 364
			} else {
				x, mx = 214, 364
			}
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.Advance(20 * time.Millisecond)
			r.MoveTo(ui.Point{X: mx, Y: my})
			r.Advance(20 * time.Millisecond)
			r.Release(ui.Point{X: mx, Y: my})
			if selected.Get() != 1 || api.EngineSnapshot().PointerDown {
				t.Fatalf("axis drag did not choose logical next %+v", api.Snapshot())
			}
			r.Advance(5 * time.Second)
			// Upstream settles against the previous rendered offset, then interpolates;
			// the final pose can retain a tiny overshoot instead of exact snapping.
			if r.FrameRequested() || math.Abs(api.EngineSnapshot().OffsetLocation+300) > .01 {
				t.Fatalf("axis drag did not settle: %+v", api.Snapshot())
			}
		})
	}
	api, _ := NewCarouselController(CarouselOptions{})
	selected, count := ui.NewSignal(0), ui.NewSignal(1)
	r := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			CarouselContainer(selected, CarouselContainerProps{Height: 120, Controller: api}, func() {
				CarouselContentFor(CarouselContentProps{Spacing: CarouselValue(float32(0))}, func() []int {
					if count.Get() == 0 {
						return nil
					}
					return []int{0}
				}, func(int) CarouselItemProps { return CarouselItemProps{} }, func(int) {
					ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
				})
			})
		})
	}, 600, 200)
	r.Press(ui.Point{X: 400, Y: 60}, 0)
	r.Advance(20 * time.Millisecond)
	r.MoveTo(ui.Point{X: 300, Y: 60})
	if !api.EngineSnapshot().PointerDown || api.EngineSnapshot().Target >= 0 {
		t.Fatal("source one-snap carousel could not drag")
	}
	r.Release(ui.Point{X: 700, Y: 60})
	r.Advance(5 * time.Second)
	if selected.Get() != 0 || math.Abs(api.EngineSnapshot().OffsetLocation) > .001 {
		t.Fatal("single-snap bounds did not restore")
	}
	count.Set(0)
	r.Frame()
	r.Press(ui.Point{X: 100, Y: 60}, 0)
	r.MoveTo(ui.Point{X: 200, Y: 60})
	r.Release(ui.Point{X: 200, Y: 60})
	if api.EngineSnapshot().PointerDown || len(api.ScrollSnapList()) != 0 {
		t.Fatal("empty inventory captured a drag")
	}
}
