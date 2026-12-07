package display

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func carouselComposedTester(selected *ui.Signal[int], props *CarouselContainerProps, spacing *float32, basis func(int) CarouselBasis, snapshot *CarouselSnapshot, content func(int), reduced bool) *ui.Tester {
	tester := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(64)).Children(func() {
			CarouselContainer(selected, *props, func() {
				CarouselContent(CarouselContentProps{Spacing: spacing}, func() {
					for i := range props.Count {
						CarouselItem(i, CarouselItemProps{Key: fmt.Sprintf("item-%d", i), BasisSource: func() CarouselBasis { return basis(i) }}, func() { content(i) })
					}
				})
				CarouselPrevious(CarouselControlProps{})
				CarouselNext(CarouselControlProps{})
				watchCarouselSnapshot(snapshot)
			})
		})
	}, 600, 500, ui.TesterOptions{ReduceMotion: reduced})
	// The viewport publishes its measured extent after its first layout.
	tester.Frame()
	return tester
}

func watchCarouselSnapshot(target *CarouselSnapshot) {
	ui.WatchFunc(CarouselSnapshotReader(), func(current, _ CarouselSnapshot) {
		*target = current
	}, nil)
}

var carouselTestColors = []s.Color{s.RGB(220, 0, 0), s.RGB(0, 170, 0), s.RGB(0, 0, 220), s.RGB(200, 100, 0), s.RGB(170, 0, 170)}

func carouselColorSlide(i int) {
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(carouselTestColors[i]))
}

func TestCarouselCompositionMeasuredFractionsSpacingAndSnapSelection(t *testing.T) {
	selected, calls := ui.NewSignal(4), 0
	props := CarouselContainerProps{Count: 5, Height: 120, Align: CarouselAlignStart, OnSelect: func(int) { calls++ }}
	var snapshot CarouselSnapshot
	r := carouselComposedTester(selected, &props, nil, func(int) CarouselBasis { return CarouselFraction(.5) }, &snapshot, carouselColorSlide, true)
	if selected.Get() != 3 || len(snapshot.Snaps) != 4 || snapshot.SlideCount != 5 || snapshot.CanScrollNext {
		t.Fatalf("selected slide count was used for snaps: selected=%d snapshot=%+v", selected.Get(), snapshot)
	}
	if calls != 0 {
		t.Fatal("geometry normalization emitted a user selection")
	}
	if !slices.Equal(snapshot.Visible, []int{3, 4}) {
		t.Fatalf("last two items visible=%v", snapshot.Visible)
	}
	viewport, _ := r.AccessByRole(ui.RoleGroup, "Slides")
	if snapshot.Snaps[1] != -(viewport.Bounds.W+16)/2 {
		t.Fatalf("basis did not use measured native viewport: snaps=%v viewport=%+v", snapshot.Snaps, viewport.Bounds)
	}
	previous, _ := r.AccessByRole(ui.RoleButton, "Previous slide")
	next, _ := r.AccessByRole(ui.RoleButton, "Next slide")
	if previous.Bounds.X != viewport.Bounds.X-48 || next.Bounds.X != viewport.Bounds.X+viewport.Bounds.W+16 || previous.Bounds.Y+previous.Bounds.H/2 != viewport.Bounds.Y+viewport.Bounds.H/2 {
		t.Fatalf("controls are not independently outside/centered: previous=%+v next=%+v viewport=%+v", previous.Bounds, next.Bounds, viewport.Bounds)
	}
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleStatus {
			t.Fatal("composed primitive added an unrequested status")
		}
	}
	if err := r.Click("Previous slide"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != 2 || calls != 1 {
		t.Fatalf("previous did not select a snap exactly once: selected=%d calls=%d", selected.Get(), calls)
	}
	selected.Set(0)
	r.Frame()
	im := r.Image()
	y := int(viewport.Bounds.Y + viewport.Bounds.H/2)
	red, green := color.RGBA{R: 220, A: 255}, color.RGBA{G: 170, A: 255}
	if im.RGBAAt(int(viewport.Bounds.X+30), y) != red || im.RGBAAt(int(viewport.Bounds.X+viewport.Bounds.W-30), y) != green {
		t.Fatal("two native items did not paint across the viewport")
	}
	gap := im.RGBAAt(int(viewport.Bounds.X+(viewport.Bounds.W+16)/2-8), y)
	if gap == red || gap == green {
		t.Fatal("default source spacing was not compensated between item contents")
	}
	r.Resize(780, 500)
	viewport, _ = r.AccessByRole(ui.RoleGroup, "Slides")
	if snapshot.Snaps[1] != -(viewport.Bounds.W+16)/2 || selected.Get() != 0 {
		t.Fatalf("resize left stale geometry: %+v viewport=%+v", snapshot, viewport.Bounds)
	}
}

func TestCarouselCompositionPartialVisibleEditorsRemainNative(t *testing.T) {
	selected := ui.NewSignal(0)
	props := CarouselContainerProps{Count: 5, Height: 120, Align: CarouselAlignStart, Duration: 600 * time.Millisecond}
	values := []*ui.Signal[string]{ui.NewSignal("alpha"), ui.NewSignal("beta"), ui.NewSignal("gamma"), ui.NewSignal("delta"), ui.NewSignal("epsilon")}
	var snapshot CarouselSnapshot
	r := carouselComposedTester(selected, &props, nil, func(int) CarouselBasis { return CarouselFraction(.5) }, &snapshot, func(i int) {
		ui.TextInput(values[i]).Label(fmt.Sprintf("Editor %d", i))
	}, false)
	if _, ok := r.AccessByRole(ui.RoleTextField, "Editor 1"); !ok {
		t.Fatal("second visible editor was hidden")
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Editor 2"); ok {
		t.Fatal("fully offscreen editor was exposed")
	}
	if err := r.Click("Editor 1"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyLeft)
	r.Type("X")
	if selected.Get() != 0 || values[1].Get() == "beta" || values[0].Get() != "alpha" {
		t.Fatalf("second item was not independently editable: selected=%d values=%v", selected.Get(), values)
	}
	if err := r.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	r.Advance(100 * time.Millisecond)
	if !slices.Equal(snapshot.Visible, []int{0, 1, 2}) {
		t.Fatalf("partial items were dropped during motion: %v", snapshot.Visible)
	}
	for _, index := range snapshot.Visible {
		if _, ok := r.AccessByRole(ui.RoleTextField, fmt.Sprintf("Editor %d", index)); !ok {
			t.Fatalf("visible editor %d missing from AX", index)
		}
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Editor 3"); ok {
		t.Fatal("completely offscreen editor became an AX/input target")
	}
	r.Advance(2 * time.Second)
	if _, ok := r.AccessByRole(ui.RoleTextField, "Editor 0"); ok {
		t.Fatal("departed editor remained exposed after settling")
	}
}

func TestCarouselCompositionVerticalRTLAndChangingBasis(t *testing.T) {
	for _, axis := range []string{"vertical", "rtl"} {
		t.Run(axis, func(t *testing.T) {
			selected := ui.NewSignal(0)
			props := CarouselContainerProps{Count: 5, Height: 270, Align: CarouselAlignStart, Vertical: axis == "vertical"}
			spacing, fraction := float32(4), ui.NewSignal(float32(.5))
			var snapshot CarouselSnapshot
			r := carouselComposedTester(selected, &props, &spacing, func(int) CarouselBasis { return CarouselFraction(fraction.Get()) }, &snapshot, carouselColorSlide, true)
			if axis == "rtl" {
				r.SetDirection(ui.RightToLeft)
			}
			viewport, _ := r.AccessByRole(ui.RoleGroup, "Slides")
			if len(snapshot.Snaps) != 4 || !slices.Equal(snapshot.Visible, []int{0, 1}) {
				t.Fatalf("two-up source geometry: %+v", snapshot)
			}
			im := r.Image()
			x, y := int(viewport.Bounds.X+viewport.Bounds.W/2), int(viewport.Bounds.Y+30)
			if axis == "rtl" {
				if px := im.RGBAAt(int(viewport.Bounds.X+viewport.Bounds.W-30), int(viewport.Bounds.Y+100)); px != (color.RGBA{R: 220, A: 255}) {
					t.Fatalf("RTL first item did not paint on right: %v", px)
				}
			} else if px := im.RGBAAt(x, y); px != (color.RGBA{R: 220, A: 255}) {
				first, _ := r.AccessByRole(ui.RoleGroup, "Slide 1 of 5")
				second, _ := r.AccessByRole(ui.RoleGroup, "Slide 2 of 5")
				t.Fatalf("vertical first item did not paint above second: %v viewport=%v slide1=%v slide2=%v", px, viewport.Bounds, first.Bounds, second.Bounds)
			}
			selected.Set(3)
			r.Frame()
			fraction.Set(1.0 / 3)
			r.Frame()
			if selected.Get() != 2 || len(snapshot.Snaps) != 3 || snapshot.CanScrollNext {
				t.Fatalf("three-up reinit did not clamp to snap count: selected=%d snapshot=%+v", selected.Get(), snapshot)
			}
		})
	}
}

func TestCarouselCompositionStableKeysAndScopeIsolation(t *testing.T) {
	selected := ui.NewSignal(0)
	ids := []string{"a", "b", "c"}
	values := map[string]*ui.Signal[string]{}
	created := map[string]int{}
	for _, id := range ids {
		value := id
		values[id] = ui.NewSignal(value)
	}
	rows := ui.NewSignalFunc(ids, slices.Equal)
	var nested, outer CarouselSnapshot
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(64)).Children(func() {
			CarouselContainer(selected, CarouselContainerProps{Height: 100, Align: CarouselAlignStart}, func() {
				CarouselContentFor(CarouselContentProps{}, rows.Get, func(string) CarouselItemProps {
					return CarouselItemProps{Basis: CarouselFraction(.5)}
				}, func(id string) {
					created[id]++
					ui.TextInput(values[id]).Label("Key " + id)
				})
				innerSelected := ui.NewSignal(0)
				CarouselContainer(innerSelected, CarouselContainerProps{Key: "inner", Count: 0}, func() { watchCarouselSnapshot(&nested) })
				watchCarouselSnapshot(&outer)
			})
		})
	}, 600, 400)
	r.Frame()
	if nested.SlideCount != 0 || outer.SlideCount != 3 || len(outer.Snaps) != 2 {
		t.Fatalf("nested scope leaked: outer=%+v nested=%+v", outer, nested)
	}
	if err := r.Click("Key b"); err != nil {
		t.Fatal(err)
	}
	r.Type("X")
	r.Key(ui.Cmd, ui.KeyA)
	rows.Set([]string{"b", "a", "c"})
	r.Frame()
	if !r.Focused("Key b") {
		t.Fatal("reordering a still-visible keyed editor lost native focus")
	}
	r.Type("Y")
	if created["a"] != 1 || created["b"] != 1 || created["c"] != 1 || values["b"].Peek() != "Y" || values["a"].Peek() != "a" {
		t.Fatalf("keyed state/input moved with positional item: created=%v a=%q b=%q", created, values["a"].Peek(), values["b"].Peek())
	}
	value := "d"
	values["d"] = ui.NewSignal(value)
	rows.Set([]string{"b", "a", "c", "d"})
	r.Frame()
	if !r.Focused("Key b") || created["b"] != 1 || created["d"] != 1 || len(outer.Snaps) != 3 {
		t.Fatalf("appending an item stole a still-visible editor: focused=%v created=%v snapshot=%+v", r.Focused("Key b"), created, outer)
	}
	// Invalid keys are a safe positional fallback, never a native hash panic.
	keys := []any{[]string{"bad"}, map[string]int{"bad": 1}, struct{ Value any }{[]int{1}}, math.NaN(), "duplicate", "duplicate"}
	keyCreated := make([]int, len(keys))
	r = ui.NewTester(func() {
		CarouselContainer(selected, CarouselContainerProps{Count: len(keys), Height: 80}, func() {
			CarouselContent(CarouselContentProps{}, func() {
				for i, key := range keys {
					CarouselItem(i, CarouselItemProps{Key: key}, func() {
						ui.Box()
						func() int { keyCreated[i]++; return 1 }()
					})
				}
			})
		})
	}, 300, 200)
	r.Frame()
	for i, created := range keyCreated {
		if created != 1 {
			t.Fatalf("invalid/duplicate key %d did not retain a distinct positional item: %v", i, keyCreated)
		}
	}
}

func TestCarouselCompositionInstantAndLayoutChangesAtSameClock(t *testing.T) {
	selected := ui.NewSignal(0)
	fraction := ui.NewSignal(float32(.5))
	props := CarouselContainerProps{Count: 5, Height: 120, Align: CarouselAlignStart, Duration: -1}
	var snapshot CarouselSnapshot
	r := carouselComposedTester(selected, &props, nil, func(int) CarouselBasis { return CarouselFraction(fraction.Get()) }, &snapshot, carouselColorSlide, false)
	selected.Set(3)
	r.Frame() // No Advance: negative duration must not become a 1ms tween.
	if !slices.Equal(snapshot.Visible, []int{3, 4}) || r.FrameRequested() {
		t.Fatalf("instant selection retained old pose: %+v pending=%v", snapshot, r.FrameRequested())
	}
	fraction.Set(1.0 / 3)
	r.Frame()
	if selected.Get() != 2 || len(snapshot.Snaps) != 3 || !slices.Equal(snapshot.Visible, []int{2, 3, 4}) || r.FrameRequested() {
		t.Fatalf("same-clock reconfiguration retained old pose: selected=%d %+v pending=%v", selected.Get(), snapshot, r.FrameRequested())
	}
	viewport, _ := r.AccessByRole(ui.RoleGroup, "Slides")
	if px := r.Image().RGBAAt(int(viewport.Bounds.X+30), int(viewport.Bounds.Y+60)); px != (color.RGBA{B: 220, A: 255}) {
		t.Fatalf("instant geometry snapshot and actual pixels diverged: %v", px)
	}
}

func TestCarouselCompositionLoopOptionReinitializesVirtualSnap(t *testing.T) {
	selected, spacing := ui.NewSignal(0), float32(0)
	controller, err := NewCarouselController(CarouselOptions{Loop: CarouselValue(true)})
	if err != nil {
		t.Fatal(err)
	}
	props := CarouselContainerProps{Count: 5, Height: 100, Align: CarouselAlignStart, Controller: controller, Duration: -1}
	var snapshot CarouselSnapshot
	r := carouselComposedTester(selected, &props, &spacing, func(int) CarouselBasis { return CarouselFraction(.5) }, &snapshot, carouselColorSlide, false)
	if err := r.Click("Previous slide"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != 4 || !snapshot.Loop {
		t.Fatalf("loop did not wrap by snap: selected=%d %+v", selected.Get(), snapshot)
	}
	if err := r.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	if err := controller.Configure(CarouselOptions{Loop: CarouselValue(false)}); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if selected.Get() != 0 || snapshot.Loop || !slices.Equal(snapshot.Visible, []int{0, 1}) || snapshot.CanScrollPrevious || len(snapshot.Snaps) != 4 {
		t.Fatalf("loop reinit retained an unrelated virtual occurrence: selected=%d %+v", selected.Get(), snapshot)
	}
}

func TestCarouselCompositionMixedLoopRapidRetargetKeepsViewportPainted(t *testing.T) {
	for _, axis := range []string{"horizontal", "rtl", "vertical"} {
		t.Run(axis, func(t *testing.T) {
			selected, spacing := ui.NewSignal(0), float32(0)
			controller, _ := NewCarouselController(CarouselOptions{})
			props := CarouselContainerProps{Count: 4, Height: 210, Vertical: axis == "vertical", Loop: true, Duration: 600 * time.Millisecond, Controller: controller}
			var snapshot CarouselSnapshot
			sizes := []float32{180, 260, 210, 280}
			r := carouselComposedTester(selected, &props, &spacing, func(i int) CarouselBasis { return CarouselFixed(sizes[i]) }, &snapshot, carouselColorSlide, false)
			if axis == "rtl" {
				r.SetDirection(ui.RightToLeft)
			}
			if !snapshot.Loop {
				t.Fatalf("valid mixed geometry did not loop: %+v", snapshot)
			}
			viewport, _ := r.AccessByRole(ui.RoleGroup, "Slides")
			pixels := func() []color.RGBA {
				im := r.Image()
				var row []color.RGBA
				length := int(viewport.Bounds.W)
				if props.Vertical {
					length = int(viewport.Bounds.H)
				}
				for at := 2; at < length-2; at++ {
					x, y := int(viewport.Bounds.X)+at, int(viewport.Bounds.Y+viewport.Bounds.H/2)
					if props.Vertical {
						x, y = int(viewport.Bounds.X+viewport.Bounds.W/2), int(viewport.Bounds.Y)+at
					}
					row = append(row, im.RGBAAt(x, y))
				}
				return row
			}
			painted := func() {
				t.Helper()
				missing := 0
				for _, px := range pixels() {
					if px != (color.RGBA{R: 220, A: 255}) && px != (color.RGBA{G: 170, A: 255}) && px != (color.RGBA{B: 220, A: 255}) && px != (color.RGBA{R: 200, G: 100, A: 255}) {
						missing++
					}
				}
				// Each independently painted fractional boundary can antialias
				// one pixel. Mixed multi-item views contain more than one.
				if missing > max(2, len(snapshot.Visible)) {
					t.Fatalf("zero-gap loop lost %d pixels", missing)
				}
			}
			painted()
			var selectedOffset float64
			controller.On(CarouselSelect, NewCarouselListener(func(api *CarouselController, _ CarouselEventType) {
				selectedOffset = api.EngineSnapshot().OffsetLocation
			}))
			for _, action := range []string{"Previous slide", "Next slide", "Next slide", "Next slide", "Previous slide", "Next slide"} {
				before := controller.EngineSnapshot().OffsetLocation
				selectedOffset = math.NaN()
				if err := r.Click(action); err != nil {
					t.Fatal(err)
				}
				if selectedOffset != before {
					t.Fatalf("%s changed the track pose before the next native frame: from %v to %v", action, before, selectedOffset)
				}
				painted()
				for range 4 {
					r.Advance(25 * time.Millisecond)
					painted()
				}
			}
			r.Advance(8 * time.Second)
			painted()
			final := controller.EngineSnapshot()
			if r.FrameRequested() || math.Abs(final.OffsetLocation-final.Target) >= .001 {
				t.Fatalf("retargeted composed loop did not settle: offset=%v target=%v pending=%v", final.OffsetLocation, final.Target, r.FrameRequested())
			}
		})
	}
}

func TestCarouselCompositionCancellationHiddenAndReducedMotion(t *testing.T) {
	selected, spacing := ui.NewSignal(0), float32(0)
	controller, _ := NewCarouselController(CarouselOptions{})
	props := CarouselContainerProps{Count: 5, Height: 120, Align: CarouselAlignStart, Controller: controller}
	var snapshot CarouselSnapshot
	r := carouselComposedTester(selected, &props, &spacing, func(int) CarouselBasis { return CarouselFraction(.5) }, &snapshot, carouselColorSlide, false)
	viewport, _ := r.AccessByRole(ui.RoleGroup, "Slides")
	x, y := viewport.Bounds.X+viewport.Bounds.W*.7, viewport.Bounds.Y+60
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x - 100, Y: y})
	r.CancelPress()
	if selected.Get() != 0 {
		t.Fatal("cancelled multi-item drag selected a snap")
	}
	r.Advance(time.Second)
	if err := r.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	r.SetWindowHidden(true)
	hiddenPosition := controller.EngineSnapshot().OffsetLocation
	r.Advance(time.Hour)
	if selected.Get() != 1 || r.FrameRequested() || controller.EngineSnapshot().OffsetLocation != hiddenPosition {
		t.Fatalf("hidden native carousel did not suspend: selected=%d pending=%v engine=%+v", selected.Get(), r.FrameRequested(), controller.EngineSnapshot())
	}
	r.SetWindowHidden(false)
	if math.Abs(controller.EngineSnapshot().OffsetLocation-hiddenPosition) > 40 {
		t.Fatal("resuming motion advanced by the time spent hidden")
	}
	r.Advance(3 * time.Second)
	if !slices.Equal(snapshot.Visible, []int{1, 2}) || r.FrameRequested() {
		t.Fatalf("restored native motion did not settle: %+v pending=%v engine=%+v", snapshot, r.FrameRequested(), controller.EngineSnapshot())
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := r.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != 2 || !slices.Equal(snapshot.Visible, []int{2, 3}) || r.FrameRequested() {
		t.Fatalf("reduced motion did not settle: selected=%d %+v pending=%v", selected.Get(), snapshot, r.FrameRequested())
	}
}

func TestCarouselCompositionSnapshotsBeforeContentSampleResolvedMotion(t *testing.T) {
	for _, mode := range []string{"horizontal", "rtl", "vertical"} {
		t.Run(mode, func(t *testing.T) {
			selected := ui.NewSignal(2)
			rows := ui.NewSignalFunc([]int{0, 1, 2, 3, 4}, slices.Equal)
			fraction := ui.NewSignal(float32(.5))
			var before, after CarouselSnapshot
			r := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(64)).Children(func() {
					CarouselContainer(selected, CarouselContainerProps{Height: 150, Vertical: mode == "vertical", Align: CarouselAlignStart, Duration: 600 * time.Millisecond}, func() {
						watchCarouselSnapshot(&before)
						CarouselPrevious(CarouselControlProps{})
						CarouselNext(CarouselControlProps{})
						CarouselContentFor(CarouselContentProps{}, rows.Get, func(int) CarouselItemProps {
							return CarouselItemProps{BasisSource: func() CarouselBasis { return CarouselFraction(fraction.Get()) }}
						}, carouselColorSlide)
						watchCarouselSnapshot(&after)
					})
				})
			}, 600, 500)
			r.Frame()
			if mode == "rtl" {
				r.SetDirection(ui.RightToLeft)
			}
			consistent := func(stage string) {
				t.Helper()
				if before.SelectedSnap != after.SelectedSnap || !slices.Equal(before.Snaps, after.Snaps) || !slices.Equal(before.Visible, after.Visible) {
					t.Fatalf("%s: before=%+v after=%+v", stage, before, after)
				}
				count := len(rows.Peek())
				for i := range count {
					_, exists := r.AccessByRole(ui.RoleGroup, fmt.Sprintf("Slide %d of %d", i+1, count))
					if exists != slices.Contains(before.Visible, i) {
						t.Fatalf("%s: before-content visible=%v differs from actual AX item %d=%v", stage, before.Visible, i, exists)
					}
				}
			}
			consistent("initial selected snap two")
			if !slices.Equal(before.Visible, []int{2, 3}) {
				t.Fatalf("pre-content snapshot incorrectly used pose zero: %+v", before)
			}
			if err := r.Click("Next slide"); err != nil {
				t.Fatal(err)
			}
			for _, elapsed := range []time.Duration{20 * time.Millisecond, 30 * time.Millisecond} {
				r.Advance(elapsed)
				consistent(fmt.Sprintf("motion %v", elapsed))
			}
			fraction.Set(1.0 / 3)
			r.Frame()
			consistent("new basis")
			rows.Set([]int{0, 1})
			r.Frame()
			consistent("new count")
			if selected.Get() != 0 || len(before.Snaps) != 1 || !slices.Equal(before.Visible, []int{0, 1}) {
				t.Fatalf("reconfigured pre-content snapshot did not converge: selected=%d %+v", selected.Get(), before)
			}
			next, _ := r.AccessByRole(ui.RoleButton, "Next slide")
			if !next.Disabled {
				t.Fatal("a control preceding Content did not converge at a one-snap boundary")
			}
		})
	}
}

func TestCarouselCompositionTinyBasisUsesActualPaddingFloor(t *testing.T) {
	for _, mode := range []string{"horizontal", "rtl", "vertical"} {
		for _, basis := range []CarouselBasis{CarouselFixed(4), CarouselFraction(.01)} {
			t.Run(fmt.Sprintf("%s/%v", mode, basis), func(t *testing.T) {
				selected := ui.NewSignal(0)
				var snapshot CarouselSnapshot
				var items [3]ui.Element
				r := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(32)).Children(func() {
						CarouselContainer(selected, CarouselContainerProps{Count: 3, Height: 120, Vertical: mode == "vertical", Align: CarouselAlignStart}, func() {
							CarouselContent(CarouselContentProps{}, func() {
								for i := range 3 {
									items[i] = CarouselItem(i, CarouselItemProps{Basis: basis}, nil)
								}
							})
							watchCarouselSnapshot(&snapshot)
						})
					})
				}, 664, 300)
				if mode == "rtl" {
					r.SetDirection(ui.RightToLeft)
				}
				if !slices.Equal(snapshot.Visible, []int{1, 2}) || len(snapshot.Snaps) != 1 {
					t.Fatalf("geometry did not use the native/CSS padding minimum: %+v", snapshot)
				}
				for i := range 3 {
					bounds := items[i].LayoutBounds()
					_, exists := r.AccessByRole(ui.RoleGroup, fmt.Sprintf("Slide %d of 3", i+1))
					if exists != (i > 0) {
						t.Fatalf("tiny item's actual visibility and AX differ: item%d=%v bounds=%+v", i, exists, bounds)
					}
					if i > 0 {
						size := bounds.W
						if mode == "vertical" {
							size = bounds.H
						}
						if size != 16 {
							t.Fatalf("native outer used size=%v, want padding floor16", size)
						}
					}
				}
			})
		}
	}
}
