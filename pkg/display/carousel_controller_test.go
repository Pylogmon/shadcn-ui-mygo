package display

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCarouselControllerListenerIdentityAndSourceEmitSnapshot(t *testing.T) {
	api, err := NewCarouselController(CarouselOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var trace []string
	b := NewCarouselListener(func(*CarouselController, CarouselEventType) { trace = append(trace, "B") })
	c := NewCarouselListener(func(*CarouselController, CarouselEventType) { trace = append(trace, "C") })
	a := NewCarouselListener(func(api *CarouselController, _ CarouselEventType) {
		trace = append(trace, "A")
		api.Off(CarouselSelect, b).On(CarouselSelect, c)
	})
	api.On(CarouselSelect, a).On(CarouselSelect, b).On(CarouselSelect, b).Emit(CarouselSelect)
	trace = append(trace, "|")
	api.Emit(CarouselSelect)
	if !slices.Equal(trace, []string{"A", "B", "B", "|", "A", "C"}) {
		t.Fatalf("official EventHandler trace mismatch: %v", trace)
	}
	api.On(CarouselDestroy, NewCarouselListener(func(api *CarouselController, _ CarouselEventType) { api.On(CarouselSelect, b) }))
	api.Destroy()
	trace = nil
	api.Emit(CarouselSelect)
	if len(trace) != 0 {
		t.Fatal("destroy callback's new subscription escaped source clear")
	}
	api.On(CarouselSelect, b).Emit(CarouselSelect)
	if !slices.Equal(trace, []string{"B"}) {
		t.Fatal("explicit On/Emit after Destroy was incorrectly disabled")
	}
	if err := api.ReInit(CarouselOptions{}); err == nil {
		t.Fatal("destroyed engine silently reactivated")
	}
}

func TestCarouselControllerPartialOptionsValidateAtomically(t *testing.T) {
	api, err := NewCarouselController(CarouselOptions{Loop: CarouselValue(true), Active: CarouselValue(true)})
	if err != nil {
		t.Fatal(err)
	}
	if err := api.Configure(CarouselOptions{Loop: CarouselValue(false), StartIndex: CarouselValue(0)}); err != nil {
		t.Fatal(err)
	}
	r := carouselResolveOptions(api.baseOptions(), CarouselEnvironment{})
	if r.Loop || !r.Active || r.StartIndex != 0 || r.SlidesToScroll.Count != 1 {
		t.Fatalf("partial false/zero/default lost: %+v", r)
	}
	err = api.Configure(CarouselOptions{Loop: CarouselValue(true), Duration: CarouselValue(-1.0)})
	var problem *CarouselOptionError
	if !errors.As(err, &problem) || problem.Code != CarouselInvalidOption || problem.Field != "Duration" {
		t.Fatalf("invalid source duration was silently accepted: %v", err)
	}
	if carouselResolveOptions(api.baseOptions(), CarouselEnvironment{}).Loop {
		t.Fatal("invalid patch partly changed configuration")
	}
	patch := CarouselOptions{Breakpoints: []CarouselBreakpoint{
		{Key: "medium", When: CarouselMedia{MinWidth: CarouselValue(float32(400))}, Options: CarouselOptions{Loop: CarouselValue(true)}},
		{Key: "large", When: CarouselMedia{MinWidth: CarouselValue(float32(600))}, Options: CarouselOptions{Loop: CarouselValue(false)}},
	}}
	if err := api.Configure(patch); err != nil {
		t.Fatal(err)
	}
	if !carouselResolveOptions(api.baseOptions(), CarouselEnvironment{Width: 500}).Loop || carouselResolveOptions(api.baseOptions(), CarouselEnvironment{Width: 700}).Loop {
		t.Fatal("ordered matching media patches lost source precedence")
	}
}

func carouselControllerTester(api *CarouselController, selected *ui.Signal[int], props *CarouselContainerProps, count *ui.Signal[int], reduction ...bool) *ui.Tester {
	reduced := true
	if len(reduction) > 0 {
		reduced = reduction[0]
	}
	tester := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(64)).Children(func() {
			CarouselContainer(selected, *props, func() {
				CarouselContentFor(CarouselContentProps{}, func() []int {
					length := props.Count
					if count != nil {
						length = count.Get()
					}
					var keys []int
					for i := range length {
						keys = append(keys, i)
					}
					return keys
				}, func(int) CarouselItemProps { return CarouselItemProps{Basis: CarouselFraction(.5)} }, carouselColorSlide)
				CarouselPrevious(CarouselControlProps{})
				CarouselNext(CarouselControlProps{})
			})
		})
	}, 728, 400, ui.TesterOptions{ReduceMotion: reduced})
	tester.Frame()
	return tester
}

func TestCarouselControllerNativeJumpMatchesOfficialEngineTrace(t *testing.T) {
	api, err := NewCarouselController(CarouselOptions{})
	if err != nil {
		t.Fatal(err)
	}
	selected := ui.NewSignal(0)
	p := CarouselContainerProps{Count: 5, Height: 120, Align: CarouselAlignStart, Controller: api}
	r := carouselControllerTester(api, selected, &p, nil)
	if !api.Snapshot().Ready {
		t.Fatal("controller did not bind the resolved native layout")
	}
	if got := api.ScrollSnapList(); len(got) != 4 || got[0] != 0 || got[3] != 1 {
		t.Fatalf("normalized source snap list=%v", got)
	}
	var trace []string
	listener := NewCarouselListener(func(api *CarouselController, event CarouselEventType) {
		trace = append(trace, fmt.Sprintf("%s:%d:%d:%.3f", event, api.SelectedScrollSnap(), api.PreviousScrollSnap(), api.ScrollProgress()))
	})
	api.On(CarouselScroll, listener).On(CarouselSelect, listener).On(CarouselSettle, listener)
	api.ScrollNext(true)
	if api.SelectedScrollSnap() != 0 {
		t.Fatal("queued native command changed committed state before its owner frame")
	}
	r.Frame()
	if !slices.Equal(trace, []string{"scroll:0:0:0.333", "select:1:0:0.333"}) {
		t.Fatalf("official jump trace mismatch: %v", trace)
	}
	if selected.Get() != 1 || r.FrameRequested() {
		t.Fatalf("jump did not commit/stop: selected=%d pending=%v", selected.Get(), r.FrameRequested())
	}
	if api.RootHandle() == (ui.Element{}) || api.ContainerHandle() == (ui.Element{}) || api.RegionHandle() == api.RootHandle() || len(api.SlideHandles()) != 5 {
		t.Fatal("source viewport/track/item handle mapping missing")
	}
}

func TestCarouselControllerReInitFIFOAndCurrentErrorRecovery(t *testing.T) {
	api, _ := NewCarouselController(CarouselOptions{})
	selected := ui.NewSignal(0)
	valid := CarouselOptions{Loop: CarouselValue(false)}
	options := ui.NewSignal(&valid)
	p := CarouselContainerProps{Count: 5, Height: 120, Align: CarouselAlignStart, Controller: api, OptionsSource: options.Get}
	r := carouselControllerTester(api, selected, &p, nil)
	var states []int
	listener := NewCarouselListener(func(api *CarouselController, _ CarouselEventType) { states = append(states, api.SelectedScrollSnap()) })
	api.On(CarouselReInit, listener)
	api.ReInit(CarouselOptions{StartIndex: CarouselValue(1)})
	api.ReInit(CarouselOptions{StartIndex: CarouselValue(2)})
	r.Frame()
	if !slices.Equal(states, []int{1, 2}) || api.PreviousScrollSnap() != 2 {
		t.Fatalf("queued configuration read the final desired state early: %v state=%+v", states, api.Snapshot())
	}
	states = nil
	api.Configure(CarouselOptions{Loop: CarouselValue(true)})
	api.ScrollTo(4, true)
	api.Configure(CarouselOptions{Loop: CarouselValue(false)})
	var selections []int
	api.On(CarouselSelect, NewCarouselListener(func(api *CarouselController, _ CarouselEventType) {
		selections = append(selections, api.SelectedScrollSnap())
	}))
	r.Frame()
	if !slices.Equal(selections, []int{4}) || !slices.Equal(states, []int{2, 3}) {
		t.Fatalf("configure/scroll/configure lost intermediate source state: select=%v reinit=%v", selections, states)
	}
	states = nil
	invalid := CarouselOptions{Duration: CarouselValue(-1.0)}
	options.Set(&invalid)
	r.Frame()
	if api.Snapshot().Error == nil {
		t.Fatal("invalid frame options were not reported")
	}
	options.Set(&valid)
	r.Frame()
	if api.Snapshot().Error != nil || len(states) != 0 || api.SelectedScrollSnap() != 3 {
		t.Fatalf("restoring old valid props left an error or reinitialized: error=%v states=%v", api.Snapshot().Error, states)
	}
}

func TestCarouselControllerDisabledWatchersKeepEngineAndLiveLayoutSeparate(t *testing.T) {
	api, _ := NewCarouselController(CarouselOptions{WatchResize: CarouselValue(false), WatchSlides: CarouselValue(false)})
	selected := ui.NewSignal(0)
	p := CarouselContainerProps{Count: 5, Height: 120, Align: CarouselAlignStart, Controller: api}
	count := ui.NewSignal(5)
	r := carouselControllerTester(api, selected, &p, count)
	before := api.Snapshot()
	firstBefore, _ := r.AccessByRole(ui.RoleGroup, "Slide 1 of 5")
	events := 0
	api.On(CarouselReInit, NewCarouselListener(func(*CarouselController, CarouselEventType) { events++ }))
	r.Resize(928, 400)
	r.Frame()
	after := api.Snapshot()
	viewport, _ := r.AccessByRole(ui.RoleGroup, "Slides")
	first, _ := r.AccessByRole(ui.RoleGroup, "Slide 1 of 5")
	if !slices.Equal(before.SnapOffsets, after.SnapOffsets) || events != 0 || viewport.Bounds.W != 800 || first.Bounds.W-firstBefore.Bounds.W != 100 {
		t.Fatalf("watchResize=false froze native layout or rebuilt engine: before=%v after=%v events=%d viewport=%+v item=%+v", before.SnapOffsets, after.SnapOffsets, events, viewport.Bounds, first.Bounds)
	}
	count.Set(4)
	r.Frame()
	if len(api.SlideHandles()) != 5 || len(api.ScrollSnapList()) != 4 || events != 0 {
		t.Fatal("watchSlides=false silently refreshed the engine's node inventory")
	}
	api.ReInit(CarouselOptions{})
	r.Frame()
	if len(api.SlideHandles()) != 4 || len(api.ScrollSnapList()) != 3 || events != 1 {
		t.Fatalf("manual reInit did not resolve the current native layout: %+v events=%d", api.Snapshot(), events)
	}
}

func TestCarouselControllerOwnerLeaseUnmountAndSameWindowMove(t *testing.T) {
	api, _ := NewCarouselController(CarouselOptions{})
	owner, duplicate := ui.NewSignal("a"), ui.NewSignal(false)
	selected := ui.NewSignal(0)
	destroyed := 0
	api.On(CarouselDestroy, NewCarouselListener(func(*CarouselController, CarouselEventType) { destroyed++ }))
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(64)).Children(func() {
			build := func(key string) {
				CarouselContainer(selected, CarouselContainerProps{Key: key, Label: key, Count: 3, Height: 80, Controller: api}, func() {
					CarouselContent(CarouselContentProps{}, func() {
						for i := range 3 {
							CarouselItem(i, CarouselItemProps{}, func() { ui.Textf("item%d", i) })
						}
					})
				})
			}
			ui.DynamicOn(owner.Get, func(key string) {
				if key != "" {
					build(key)
				}
			})
			ui.Show(duplicate, func() { build("duplicate") })
		})
	}, 600, 400, ui.TesterOptions{ReduceMotion: true})
	generation := api.Snapshot().Generation
	duplicate.Set(true)
	r.Frame()
	var problem *CarouselOptionError
	if !errors.As(api.Snapshot().Error, &problem) || problem.Code != CarouselAlreadyBound || !api.Snapshot().Ready {
		t.Fatalf("double binding stole the owner or omitted typed error: %+v", api.Snapshot())
	}
	if err := r.Focus("duplicate"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyRight)
	if api.SelectedScrollSnap() != 0 {
		t.Fatal("a rejected owner still controlled the accepted engine")
	}
	duplicate.Set(false)
	r.Frame()
	if destroyed != 0 || !api.Snapshot().Ready {
		t.Fatal("failed second owner's cleanup destroyed the live owner")
	}
	owner.Set("b")
	r.Frame()
	if destroyed != 0 || !api.Snapshot().Ready || api.Snapshot().Generation <= generation {
		t.Fatalf("old lease destroyed a same-window replacement: destroyed=%d state=%+v", destroyed, api.Snapshot())
	}
	owner.Set("")
	r.Frame()
	if destroyed != 1 || !api.Snapshot().Destroyed {
		t.Fatalf("final owner did not destroy exactly once: %d %+v", destroyed, api.Snapshot())
	}
}

func TestCarouselControllerSmoothClockAndLoopInlineRender(t *testing.T) {
	api, _ := NewCarouselController(CarouselOptions{})
	selected := ui.NewSignal(0)
	p := CarouselContainerProps{Count: 5, Height: 120, Align: CarouselAlignStart, Controller: api}
	r := carouselControllerTester(api, selected, &p, nil, false)
	var trace []CarouselEventType
	var selectedOffset float64
	listener := NewCarouselListener(func(api *CarouselController, event CarouselEventType) {
		trace = append(trace, event)
		if event == CarouselSelect {
			selectedOffset = api.EngineSnapshot().OffsetLocation
		}
	})
	api.On(CarouselSelect, listener).On(CarouselScroll, listener).On(CarouselSettle, listener)
	api.ScrollNext(false)
	r.Frame()
	if !slices.Equal(trace, []CarouselEventType{CarouselSelect, CarouselScroll}) || selectedOffset != 0 {
		t.Fatalf("the smooth selection changed its pose before its first native frame: %v offset=%v", trace, selectedOffset)
	}
	r.Frame()
	if !slices.Equal(trace, []CarouselEventType{CarouselSelect, CarouselScroll, CarouselScroll}) {
		t.Fatalf("the second native frame did not advance the smooth motion: %v", trace)
	}
	trace = nil
	api.ScrollTo(2, true)
	r.Frame()
	if !slices.Equal(trace, []CarouselEventType{CarouselScroll, CarouselSelect, CarouselSettle}) {
		t.Fatalf("inline jump or preexisting RAF emitted at the wrong point: %v", trace)
	}
	r.Advance(17 * time.Millisecond)
	if !slices.Equal(trace, []CarouselEventType{CarouselScroll, CarouselSelect, CarouselSettle}) || r.FrameRequested() {
		t.Fatalf("the preexisting RAF did not stop after settling the jump: %v", trace)
	}
	loop, _ := NewCarouselController(CarouselOptions{Loop: CarouselValue(true)})
	selected = ui.NewSignal(0)
	p.Controller = loop
	r = carouselControllerTester(loop, selected, &p, nil, false)
	var scroll, selection CarouselControllerSnapshot
	loop.On(CarouselScroll, NewCarouselListener(func(api *CarouselController, _ CarouselEventType) { scroll = api.Snapshot() })).On(CarouselSelect, NewCarouselListener(func(api *CarouselController, _ CarouselEventType) { selection = api.Snapshot() }))
	loop.ScrollTo(4, true)
	r.Frame()
	if scroll.Selected != 0 || math.Abs(scroll.Progress+.2) > .0001 || scroll.Engine.OffsetLocation != 0 || selection.Selected != 4 || math.Abs(selection.Progress-.8) > .0001 || math.Abs(selection.Engine.Location+selection.Engine.Content*.8) > .001 {
		t.Fatalf("source loop inline-render coordinate wrap mismatch: scroll=%+v select=%+v", scroll, selection)
	}
}

func TestCarouselControllerResizeUsesReInitBaselineAndEveryDeliveryHook(t *testing.T) {
	api, _ := NewCarouselController(CarouselOptions{})
	selected := ui.NewSignal(0)
	width := ui.NewSignal(float32(600))
	spacing := float32(0)
	hooks, resizes := 0, 0
	allow := true
	api.On(CarouselResize, NewCarouselListener(func(*CarouselController, CarouselEventType) { resizes++ }))
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(32), s.Width(func() float32 { return width.Get() + 64 })).Children(func() {
			CarouselContainer(selected, CarouselContainerProps{Count: 5, Height: 80, Align: CarouselAlignStart, Controller: api, Hooks: CarouselWatchHooks{BeforeResize: func(*CarouselController, CarouselResizeEvent) bool { hooks++; return allow }}}, func() {
				CarouselContent(CarouselContentProps{Spacing: &spacing}, func() {
					for i := range 5 {
						CarouselItem(i, CarouselItemProps{Basis: CarouselFraction(.5)}, func() { carouselColorSlide(i) })
					}
				})
			})
		})
	}, 800, 250)
	hooks, resizes = 0, 0
	width.Set(600.25)
	r.Frame()
	if hooks != 1 || resizes != 0 {
		t.Fatalf("subthreshold delivery hook=%d resize=%d", hooks, resizes)
	}
	width.Set(600.5)
	r.Frame()
	if hooks != 2 || resizes != 1 || api.EngineSnapshot().Viewport != 600.5 {
		t.Fatalf("cumulative .5 never reached the observer's init baseline: hook=%d resize=%d viewport=%v", hooks, resizes, api.EngineSnapshot().Viewport)
	}
	allow = false
	width.Set(600.75)
	r.Frame()
	width.Set(601)
	r.Frame()
	allow = true
	width.Set(601.25)
	r.Frame()
	if hooks != 5 || resizes != 2 || api.EngineSnapshot().Viewport != 601.25 {
		t.Fatalf("veto incorrectly reset the observer baseline: hook=%d resize=%d viewport=%v", hooks, resizes, api.EngineSnapshot().Viewport)
	}
}
