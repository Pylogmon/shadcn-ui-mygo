package control

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func sliderAccess(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSlider, label)
	if !ok {
		t.Fatalf("missing native slider thumb %q", label)
	}
	return info
}

func TestSliderThumbRingTransitionsThroughHoverAndFocus(t *testing.T) {
	value := ui.NewSignal(50.0)
	r := ui.NewTester(func() {
		tokens := theme.Preset("blue", false)
		tokens.Background, tokens.Ring = s.RGB(0, 0, 0), s.RGB(255, 0, 255)
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(tokens.Background)).Children(func() {
			Slider(value, SliderProps{Label: "Level", Step: 1}).Style(s.Width(200))
			Button("After", ButtonProps{}).Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0))
		})
	}, 260, 80)
	bounds := sliderAccess(t, r, "Level").Bounds
	x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
	ring := func(offset int) uint8 {
		p := r.Image().RGBAAt(int(x), int(bounds.Y)-offset)
		return min(p.R, p.B) - min(p.R, p.B, p.G)
	}
	if initial := ring(1); initial != 0 {
		t.Fatalf("ring before hover = %d", initial)
	}
	r.MoveTo(ui.Point{X: x, Y: y})
	if start := ring(1); start != 0 {
		t.Fatalf("ring jumped on hover to %d", start)
	}
	r.Advance(36 * time.Millisecond)
	partial := ring(1)
	if partial < 30 || partial > 95 || ring(4) != 0 {
		t.Fatalf("mid-enter ring did not interpolate opacity and width: inner=%d outer=%d", partial, ring(4))
	}
	r.MoveTo(ui.Point{X: 1, Y: 1})
	if reversed := ring(1); math.Abs(float64(reversed)-float64(partial)) > 15 {
		t.Fatalf("hover reversal did not continue from the displayed ring: before=%d after=%d", partial, reversed)
	}
	r.Advance(120 * time.Millisecond)
	if ring(1) != 0 || r.FrameRequested() {
		t.Fatal("shortened reversal did not finish and stop requesting frames")
	}
	r.Key(0, ui.KeyTab)
	r.Advance(175 * time.Millisecond)
	full := ring(1)
	if !r.Focused("Level") || full < 125 || ring(4) < 120 || r.FrameRequested() {
		t.Fatalf("keyboard focus ring did not settle at full size: inner=%d outer=%d", full, ring(4))
	}
	r.MoveTo(ui.Point{X: x, Y: y})
	r.Key(0, ui.KeyTab) // Hover keeps the ring visible through loss of focus.
	if ring(1) != full || r.Focused("Level") {
		t.Fatal("hover did not hold the ring after moving keyboard focus")
	}
	r.MoveTo(ui.Point{X: 1, Y: 1})
	r.Advance(36 * time.Millisecond)
	if exiting := ring(1); exiting == 0 || exiting >= full {
		t.Fatalf("ring did not fade after hover left: %d", exiting)
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if ring(1) != 0 || r.FrameRequested() {
		t.Fatal("reduced motion left an active exit")
	}
	r.MoveTo(ui.Point{X: x, Y: y})
	if ring(1) != full || r.FrameRequested() || value.Get() != 50 {
		t.Fatal("reduced-motion hover did not settle immediately or changed the value")
	}
}

func TestSliderPointerOnTouchFirstDesktop(t *testing.T) {
	prefs := ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerFine, NoHover: true}
	for _, test := range []struct {
		name                  string
		pointer               ui.PointerType
		afterPress, afterDrag float64
	}{
		{name: "mouse", pointer: ui.PointerMouse, afterPress: 75, afterDrag: 77},
		{name: "touch", pointer: ui.PointerTouch, afterPress: 30, afterDrag: 75},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := ui.NewSignal(30.0)
			r := tester(func() {
				Slider(value, SliderProps{Label: "Level", Step: 1, ThumbAlignment: SliderThumbCenter}).Style(s.Width(240))
			})
			r.SetPreferences(prefs)
			r.UsePointer(test.pointer, .5)
			group := choiceAccess(t, r, ui.RoleGroup, "Level").Bounds
			track := ui.Point{X: group.X + group.W*.75, Y: group.Y + group.H/2}
			r.Press(track, 0)
			if got := value.Get(); got != test.afterPress {
				t.Errorf("value on track press = %v, want %v", got, test.afterPress)
			}
			r.Release(track)
			if got := value.Get(); got != 75 {
				t.Fatalf("value after track release = %v, want 75", got)
			}

			thumb := sliderAccess(t, r, "Level").Bounds.Center()
			shortMove := ui.Point{X: thumb.X + 5, Y: thumb.Y}
			r.Press(thumb, 0)
			r.MoveTo(shortMove)
			if got := value.Get(); got != test.afterDrag {
				t.Errorf("value during a 5 DIP drag = %v, want %v", got, test.afterDrag)
			}
			r.Release(shortMove)
		})
	}
}

func TestSliderChangeAndCommitFollowNativeInput(t *testing.T) {
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	type event struct {
		values    []float64
		thumb     int
		reason    SliderChangeReason
		committed bool
	}
	var events []event
	record := func(change SliderChange, committed bool) {
		events = append(events, event{slices.Clone(change.Values), change.ThumbIndex, change.Reason, committed})
		change.Values[0] = -1234
	}
	r := tester(func() {
		RangeSlider(low, high, SliderProps{Label: "Prices", Step: 10,
			OnValueChange:    func(change SliderChange) { record(change, false) },
			OnValueCommitted: func(change SliderChange) { record(change, true) },
		}).Style(s.Width(240))
	})
	group := choiceAccess(t, r, ui.RoleGroup, "Prices").Bounds
	x := func(percent float32) float32 { return group.X + 8 + (group.W-16)*percent/100 }
	y := group.Y + group.H/2
	assertSequence := func(want ...event) {
		t.Helper()
		if !slices.EqualFunc(events, want, func(got, want event) bool {
			return slices.Equal(got.values, want.values) && got.thumb == want.thumb && got.reason == want.reason && got.committed == want.committed
		}) {
			t.Fatalf("input notifications=%+v, expected %+v", events, want)
		}
	}
	edit := func(value float64, reason SliderChangeReason, committed bool) event {
		return event{[]float64{20, value}, 1, reason, committed}
	}
	r.Press(ui.Point{X: x(70), Y: y}, 0)
	r.MoveTo(ui.Point{X: x(90), Y: y})
	assertSequence(edit(70, SliderChangeTrackPress, false), edit(90, SliderChangeDrag, false))
	if low.Get() != 20 || high.Get() != 90 {
		t.Fatalf("callback mutated slider binding: %v/%v", low.Get(), high.Get())
	}
	r.Release(ui.Point{X: x(100), Y: y})
	assertSequence(edit(70, SliderChangeTrackPress, false), edit(90, SliderChangeDrag, false),
		edit(100, SliderChangeDrag, false), edit(100, SliderChangeDrag, true))
	events = nil
	r.ClickAt(ui.Point{X: x(100), Y: y})
	assertSequence()
	r.Press(ui.Point{X: x(80), Y: y}, 0)
	r.MoveTo(ui.Point{X: x(60), Y: y})
	r.CancelPress()
	assertSequence(edit(80, SliderChangeTrackPress, false), edit(60, SliderChangeDrag, false), edit(100, SliderChangeCancel, false))
	if low.Get() != 20 || high.Get() != 100 {
		t.Fatalf("the canceled drag did not restore the binding: %v/%v", low.Get(), high.Get())
	}
	events = nil
	r.Key(0, ui.KeyLeft)
	assertSequence(edit(90, SliderChangeKeyboard, false), edit(90, SliderChangeKeyboard, true))
	r.Frame()
	{
		next0, next1 := 120.0, -10.0
		low.Set(next0)
		high.Set(next1)
	}
	r.Frame()
	assertSequence(edit(90, SliderChangeKeyboard, false), edit(90, SliderChangeKeyboard, true))
	if low.Get() != 0 || high.Get() != 100 {
		t.Fatalf("external normalization was lost: %v/%v", low.Get(), high.Get())
	}
}

func TestSliderCanRejectPointerAndKeyboardChanges(t *testing.T) {
	value := ui.NewSignal(50.0)
	var proposed, applied, committed []float64
	changed := 0
	r := tester(func() {
		root := Slider(value, SliderProps{Label: "Level", Step: 10,
			OnBeforeValueChange: func(change SliderChange) bool {
				next := change.Values[0]
				if value.Get() == next || change.ThumbIndex != 0 {
					t.Fatalf("guard observed an already applied or wrong-thumb edit: value=%v proposal=%+v", value.Get(), change)
				}
				proposed = append(proposed, next)
				change.Values[0] = -100
				return next == 60
			},
			OnValueChange:    func(change SliderChange) { applied = append(applied, change.Values[0]) },
			OnValueCommitted: func(change SliderChange) { committed = append(committed, change.Values[0]) },
		}).Style(s.Width(240))
		root.OnChange(func() {
			changed++
		})
	})
	group := choiceAccess(t, r, ui.RoleGroup, "Level").Bounds
	x := func(percent float32) float32 { return group.X + 8 + (group.W-16)*percent/100 }
	y := group.Y + group.H/2
	r.Press(ui.Point{X: x(60), Y: y}, 0)
	r.MoveTo(ui.Point{X: x(90), Y: y})
	r.Release(ui.Point{X: x(100), Y: y})
	if value.Get() != 60 || !slices.Equal(proposed, []float64{60, 90, 100}) ||
		!slices.Equal(applied, []float64{60}) || !slices.Equal(committed, []float64{60}) || changed != 1 {
		t.Fatalf("guard did not retain only the last accepted drag value: value=%v proposed=%v applied=%v committed=%v changes=%d", value.Get(), proposed, applied, committed, changed)
	}
	value.Set(50)
	r.Frame()
	r.Press(ui.Point{X: x(60), Y: y}, 0)
	r.MoveTo(ui.Point{X: x(80), Y: y})
	r.CancelPress()
	if value.Get() != 50 || !slices.Equal(proposed, []float64{60, 90, 100, 60, 80}) ||
		!slices.Equal(applied, []float64{60, 60, 50}) || !slices.Equal(committed, []float64{60}) || changed != 3 {
		t.Fatalf("canceled drag did not restore its origin independently of the guard: value=%v proposed=%v applied=%v committed=%v changes=%d", value.Get(), proposed, applied, committed, changed)
	}
	value.Set(70)
	r.Frame()
	r.Key(0, ui.KeyRight)
	r.Key(0, ui.KeyLeft)
	r.Frame()
	if value.Get() != 60 || !slices.Equal(proposed, []float64{60, 90, 100, 60, 80, 80, 60}) ||
		!slices.Equal(applied, []float64{60, 60, 50, 60}) || !slices.Equal(committed, []float64{60, 60}) || changed != 4 {
		t.Fatalf("guard or normalization changed the keyboard notification contract: value=%v proposed=%v applied=%v committed=%v changes=%d", value.Get(), proposed, applied, committed, changed)
	}
}

func TestSliderGrabPreservesThumbOffset(t *testing.T) {
	for _, tc := range []struct {
		name     string
		vertical bool
		rtl      bool
	}{{name: "horizontal LTR"}, {name: "horizontal RTL", rtl: true}, {name: "vertical", vertical: true}} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(43.0)
			var edits, commits []SliderChange
			r := tester(func() {
				root := Slider(value, SliderProps{Label: "Gain", Vertical: tc.vertical, Step: 1,
					OnValueChange:    func(change SliderChange) { edits = append(edits, change) },
					OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
				})
				if tc.vertical {
					root.Style(s.Height(240))
				} else {
					root.Style(s.Width(240))
				}
			})
			if tc.rtl {
				r.SetDirection(ui.RightToLeft)
			}
			thumb := sliderAccess(t, r, "Gain").Bounds
			group := choiceAccess(t, r, ui.RoleGroup, "Gain").Bounds
			x, y := thumb.X+thumb.W/2, thumb.Y+thumb.H/2
			dx, dy := (group.W-16)*.2, float32(0)
			crossX, crossY := float32(0), float32(1)
			if tc.vertical {
				y += 6
				dx, dy = 0, -(group.H-16)*.2
				crossX, crossY = 1, 0
			} else {
				x += 6
				if tc.rtl {
					dx = -dx
				}
			}
			r.ClickAt(ui.Point{X: x, Y: y})
			if value.Get() != 43 || len(edits) != 0 || len(commits) != 0 || !r.Focused("Gain") {
				t.Fatalf("clicking the outer thumb changed the value: %v, edits=%v commits=%v", value.Get(), edits, commits)
			}
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.MoveTo(ui.Point{X: x + crossX, Y: y + crossY})
			if value.Get() != 43 || len(edits) != 0 {
				t.Fatal("movement perpendicular to the track changed the value")
			}
			r.MoveTo(ui.Point{X: x + dx, Y: y + dy})
			if value.Get() != 63 || len(edits) != 1 || edits[0].Reason != SliderChangeDrag || len(commits) != 0 {
				t.Fatalf("thumb did not follow the original offset: %v, edits=%v commits=%v", value.Get(), edits, commits)
			}
			r.Release(ui.Point{X: x + dx, Y: y + dy})
			if len(edits) != 1 || len(commits) != 1 || commits[0].Reason != SliderChangeDrag || !slices.Equal(commits[0].Values, []float64{63}) {
				t.Fatalf("offset drag did not commit once: edits=%v commits=%v", edits, commits)
			}
		})
	}
}

func TestSliderCenteredThumbEndpointsAndPointerCapture(t *testing.T) {
	for _, tc := range []struct {
		name          string
		vertical, rtl bool
	}{{name: "horizontal"}, {name: "RTL", rtl: true}, {name: "vertical", vertical: true}} {
		t.Run(tc.name, func(t *testing.T) {
			value, alignment := ui.NewSignal(0.0), ui.NewSignal(SliderThumbCenter)
			var commits []SliderChange
			r := tester(func() {
				root := Slider(value, SliderProps{Label: "Level", Step: 1, Vertical: tc.vertical, ThumbAlignmentSource: alignment.Get,
					OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
				})
				if tc.vertical {
					root.Style(s.Height(240))
				} else {
					root.Style(s.Width(240))
				}
			})
			if tc.rtl {
				r.SetDirection(ui.RightToLeft)
			}
			group := choiceAccess(t, r, ui.RoleGroup, "Level").Bounds
			start, length, cross := group.X, group.W, group.Y+group.H/2
			if tc.vertical {
				start, length, cross = group.Y, group.H, group.X+group.W/2
			}
			direction := float32(1)
			if tc.rtl || tc.vertical {
				start += length
				direction = -1
			}
			point := func(axis float32) ui.Point {
				if tc.vertical {
					return ui.Point{X: cross, Y: axis}
				}
				return ui.Point{X: axis, Y: cross}
			}
			check := func(want float64, axis float32) {
				t.Helper()
				thumb := sliderAccess(t, r, "Level")
				position := point(axis)
				x, y := position.X, position.Y
				if value.Get() != want || thumb.Now != want || math.Abs(float64(thumb.Bounds.X+thumb.Bounds.W/2-x)) > .03 ||
					math.Abs(float64(thumb.Bounds.Y+thumb.Bounds.H/2-y)) > .03 {
					t.Fatalf("value=%v thumb=%+v, expected %v centered on (%v, %v)", value.Get(), thumb, want, x, y)
				}
			}
			check(0, start)
			// Grab the part of the thumb extending past the track. The original
			// grab point should stay under the pointer through the whole drag.
			grab := start - 5*direction
			r.Press(point(grab), 0)
			check(0, start)
			r.MoveTo(point(grab + direction*length/4))
			check(25, start+direction*length/4)
			r.Release(point(grab + direction*length/4))
			if len(commits) != 1 || commits[0].Reason != SliderChangeDrag || !r.Focused("Level") {
				t.Fatalf("outer-thumb grab did not capture or commit once: %v", commits)
			}
			r.ClickAt(point(start + direction*length*.75))
			check(75, start+direction*length*.75)
			r.Key(0, ui.KeyEnd)
			check(100, start+direction*length)
			alignment.Set(SliderThumbInset)
			r.Frame()
			check(100, start+direction*(length-8))
			if !r.Focused("Level") || len(commits) != 3 {
				t.Fatalf("geometry change lost focus or committed an edit: %v", commits)
			}
		})
	}
}

func TestRangeSliderPointerCaptureGapAndCancel(t *testing.T) {
	low, high, changes := ui.NewSignal(20.0), ui.NewSignal(80.0), 0
	tt := tester(func() {
		RangeSlider(low, high, SliderProps{Label: "Price", Step: 10, MinGap: 20}).Style(s.Width(240)).OnChange(func() {
			changes++
		})
	})
	lo := sliderAccess(t, tt, "Price minimum")
	hi := sliderAccess(t, tt, "Price maximum")
	if lo.Min != 0 || lo.Max != 60 || hi.Min != 40 || hi.Max != 100 || lo.Step != 10 {
		t.Fatalf("constrained accessibility ranges: low=%+v high=%+v", lo, hi)
	}
	// Start on the track near the upper endpoint; capture keeps this thumb
	// active even after the pointer leaves both the track and the window.
	group, _ := tt.AccessByRole(ui.RoleGroup, "Price")
	tt.Press(ui.Point{X: group.Bounds.X + 200, Y: group.Bounds.Y + 10}, 0)
	tt.MoveTo(ui.Point{X: group.Bounds.X + 400, Y: group.Bounds.Y + 80})
	if low.Get() != 20 || high.Get() != 100 {
		t.Fatalf("nearest-thumb captured drag = [%v %v]", low.Get(), high.Get())
	}
	tt.MoveTo(ui.Point{X: group.Bounds.X - 100, Y: group.Bounds.Y + 80})
	if low.Get() != 20 || high.Get() != 40 {
		t.Fatalf("drag crossed requested gap: [%v %v]", low.Get(), high.Get())
	}
	tt.CancelPress()
	if low.Get() != 20 || high.Get() != 80 {
		t.Fatalf("cancel did not restore controlled endpoints: [%v %v]", low.Get(), high.Get())
	}
	prior := changes
	tt.Frame()
	tt.Frame()
	if changes != prior || changes == 0 {
		t.Fatalf("Changed repeated or missing: %d -> %d", prior, changes)
	}
	// Clicking the lower thumb after the upper thumb had focus must move
	// keyboard focus to the lower slot, rather than keeping the old one.
	lo = sliderAccess(t, tt, "Price minimum")
	tt.ClickAt(ui.Point{X: lo.Bounds.X + 8, Y: lo.Bounds.Y + 8})
	tt.Key(0, ui.KeyEnd)
	if low.Get() != 60 || high.Get() != 80 {
		t.Fatalf("pointer focus followed by End = [%v %v]", low.Get(), high.Get())
	}
}

func TestSliderValuesKeyboardFocusFormattingAndIdentity(t *testing.T) {
	values := testSignalValue([]float64{10, 50, 90})
	middleLabel := ui.NewSignal("Mid")
	p := SliderProps{Label: "Bands", Step: 5, MinStepsBetweenValues: 2,
		ThumbIDs: []string{"bass", "mid", "treble"}, ThumbLabels: []string{"Bass", "Mid", "Treble"},
		ThumbLabel: func(i int) string {
			if i == 1 {
				return middleLabel.Get()
			}
			return ""
		},
		FormatValue: func(i int, v float64) string { return fmt.Sprintf("Band %d: %.0f dB", i+1, v) }}
	tt := tester(func() { SliderValues(values, p).Style(s.Width(240)) })
	mid := sliderAccess(t, tt, "Mid")
	if mid.Value != "Band 2: 50 dB" || mid.Now != 50 || mid.Min != 20 || mid.Max != 80 || mid.Step != 5 {
		t.Fatalf("middle thumb accessibility = %+v", mid)
	}
	tt.Key(0, ui.KeyTab)
	if !sliderAccess(t, tt, "Bass").Focused {
		t.Fatal("first ordered thumb is not a native tab stop")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if !slices.Equal(values.Get(), []float64{10, 80, 90}) || !sliderAccess(t, tt, "Mid").Focused {
		t.Fatalf("middle End or native focus = %v", values.Get())
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	if values.Get()[1] != 25 {
		t.Fatalf("middle Home then Right = %v", values.Get())
	}
	tt.Key(0, ui.KeyPageUp)
	if values.Get()[1] != 35 {
		t.Fatalf("PageUp = %v", values.Get())
	}
	// Replacing the controlled slice and labels keeps the same keyed thumb's
	// native focus. Keys then operate on the new caller-owned storage.
	values.Set([]float64{5, 45, 95})
	middleLabel.Set("Middle")
	tt.Frame()
	if !sliderAccess(t, tt, "Middle").Focused {
		t.Fatal("controlled replacement lost stable thumb focus")
	}
	tt.Key(0, ui.KeyRight)
	if values.Get()[1] != 50 {
		t.Fatalf("new slice binding was not used: %v", values.Get())
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !sliderAccess(t, tt, "Bass").Focused {
		t.Fatal("Shift+Tab did not return to previous thumb")
	}
}

func TestSliderLargeStepUsesPageKeysAndShiftArrows(t *testing.T) {
	values := testSignalValue([]float64{20, 50, 90})
	largeStep := ui.NewSignal(15.0)
	var commits []float64
	r := tester(func() {
		SliderValues(values, SliderProps{Label: "Bands", Step: 5, LargeStepSource: largeStep.Get, MinGap: 10, ThumbCollision: SliderThumbPush,
			ThumbLabels: []string{"Low", "Middle", "High"},
			OnValueCommitted: func(change SliderChange) {
				if change.ThumbIndex != 1 || change.Reason != SliderChangeKeyboard {
					t.Fatalf("wrong keyboard thumb or reason: %+v", change)
				}
				commits = append(commits, change.Values[1])
			},
		})
	})
	check := func(want float64) {
		t.Helper()
		if actual := sliderAccess(t, r, "Middle"); !slices.Equal(values.Get(), []float64{20, want, 90}) || !actual.Focused || actual.Now != want || actual.Step != 5 {
			t.Fatalf("middle step or constraints: values=%v AX=%+v expected %v", values.Get(), actual, want)
		}
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyPageUp)
	check(65)
	r.SetDirection(ui.RightToLeft)
	r.Key(ui.Shift, ui.KeyLeft)
	check(80)
	r.Key(0, ui.KeyPageUp)
	check(80)
	r.Key(ui.Shift, ui.KeyRight)
	check(65)
	r.Key(0, ui.KeyRight)
	check(60)
	r.Key(0, ui.KeyPageDown)
	check(45)
	largeStep.Set(math.Inf(1))
	r.Frame()
	r.Key(0, ui.KeyPageUp)
	check(55)
	if !slices.Equal(commits, []float64{65, 80, 65, 60, 45, 55}) {
		t.Fatalf("large step committed an unexpected sequence: %v", commits)
	}
}

func TestSliderFingerDragInScrollKeepsCrossAxisPanningAndCancels(t *testing.T) {
	value := ui.NewSignal(30.)
	var scroll ui.ScrollState = *ui.NewScrollState()
	var changes, commits []SliderChange
	prefs := ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true}
	r := ui.NewTesterWith(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(&scroll).Children(func() {
			ui.Box().Style(s.Height(65), s.NoShrink(true))
			Slider(value, SliderProps{Label: "Volume", Step: 1,
				OnValueChange:    func(change SliderChange) { changes = append(changes, change) },
				OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
			}).Style(s.Width(270))
			ui.Box().Style(s.Height(450), s.NoShrink(true))
		})
	}, 320, 200, ui.TesterOptions{ReduceMotion: true, Preferences: prefs})
	thumb := func() ui.Rect {
		t.Helper()
		info, ok := r.AccessByRole(ui.RoleSlider, "Volume")
		if !ok || scroll.MaxY() <= 0 {
			t.Fatal("fixture needs a slider inside a native scroll view")
		}
		return info.Bounds
	}
	pressThumb := func() (float32, float32) {
		b := thumb()
		x, y := b.X+b.W/2, b.Y+b.H/2
		r.FingerDown(ui.Point{X: x, Y: y})
		return x, y
	}
	assert := func(want float64, notifications, committed int) {
		t.Helper()
		if value.Get() != want || len(changes) != notifications || len(commits) != committed {
			t.Fatalf("value=%v changes=%v commits=%v, want %v, %d changes and %d commits", value.Get(), changes, commits, want, notifications, committed)
		}
	}
	x, y := pressThumb()
	r.FingerMove(ui.Point{X: x + 50, Y: y + 2})
	if value.Get() <= 45 || scroll.Y() != 0 || len(commits) != 0 {
		t.Fatalf("horizontal touch did not drag slider independently: value=%v outer scroll=%v commits=%v", value.Get(), scroll.Y(), commits)
	}
	accepted := value.Get()
	r.FingerUp(ui.Point{X: x + 50, Y: y + 2})
	assert(accepted, 1, 1)

	x, y = pressThumb()
	r.FingerMove(ui.Point{X: x + 50, Y: y + 1})
	if value.Get() <= accepted {
		t.Fatal("second horizontal gesture did not reach the thumb")
	}
	r.FingerCancel()
	assert(accepted, 3, 1)
	if changes[2].Reason != SliderChangeCancel {
		t.Fatalf("cancellation did not report restoration: %v", changes[2])
	}

	// Start away from the current thumb to expose unintended track presses.
	y = thumb().Y + thumb().H/2
	r.FingerDown(ui.Point{X: 235, Y: y})
	r.FingerMove(ui.Point{X: 237, Y: y - 3})
	r.FingerMove(ui.Point{X: 237, Y: y - 23})
	r.FingerMove(ui.Point{X: 237, Y: y - 55})
	r.FingerUp(ui.Point{X: 237, Y: y - 55})
	assert(accepted, 3, 1)
	if scroll.Y() <= 0 {
		t.Fatal("perpendicular touch did not scroll the parent")
	}

	scroll.ScrollTo(scroll.X(), 0)
	r.Frame()
	y = thumb().Y + thumb().H/2
	r.FingerDown(ui.Point{X: 235, Y: y})
	r.FingerCancel()
	assert(accepted, 3, 1)

	r.FingerDown(ui.Point{X: 235, Y: y})
	assert(accepted, 3, 1)
	r.FingerUp(ui.Point{X: 235, Y: y})
	assert(value.Get(), 4, 2)
	if value.Get() <= accepted || changes[3].Reason != SliderChangeTrackPress || commits[1].Values[0] != value.Get() {
		t.Fatalf("touch tap failed to commit a track press: value=%v change=%v commit=%v", value.Get(), changes[3], commits[1])
	}

	x, y = pressThumb()
	r.FingerMove(ui.Point{X: x - 300, Y: y})
	r.FingerUp(ui.Point{X: x - 300, Y: y})
	assert(0, 5, 3)
}

func TestSliderVerticalFingerDragInHorizontalScroll(t *testing.T) {
	value := ui.NewSignal(40.)
	var scroll ui.ScrollState = *ui.NewScrollState()
	var commits int
	prefs := ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true}
	r := ui.NewTesterWith(func() {
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(&scroll).Children(func() {
			ui.Row().Style(s.Width(750), s.NoShrink(true)).Children(func() {
				ui.Box().Style(s.Width(110), s.NoShrink(true))
				Slider(value, SliderProps{Label: "Level", Vertical: true, Step: 1,
					OnValueCommitted: func(SliderChange) { commits++ },
				})
			})
		})
	}, 330, 210, ui.TesterOptions{ReduceMotion: true, Preferences: prefs})
	node, ok := r.AccessByRole(ui.RoleSlider, "Level")
	if !ok || scroll.MaxX() == 0 {
		t.Fatal("fixture needs a vertical slider inside a horizontal scroll view")
	}
	x, y := node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2
	r.FingerDown(ui.Point{X: x, Y: y})
	r.FingerMove(ui.Point{X: x, Y: y - 40})
	r.FingerUp(ui.Point{X: x, Y: y - 40})
	if value.Get() < 60 || scroll.X() != 0 || commits != 1 {
		t.Fatalf("touch did not follow the vertical track: value=%v outer scroll=%v commits=%d", value.Get(), scroll.X(), commits)
	}
	accepted := value.Get()
	r.FingerDown(ui.Point{X: x, Y: 140})
	r.FingerMove(ui.Point{X: x - 24, Y: 140})
	r.FingerMove(ui.Point{X: x - 54, Y: 140})
	r.FingerUp(ui.Point{X: x - 54, Y: 140})
	if value.Get() != accepted || scroll.X() == 0 || commits != 1 {
		t.Fatalf("touch did not pan across the track: value=%v outer scroll=%v commits=%d", value.Get(), scroll.X(), commits)
	}
}

func TestSliderLocalizedValueTextKeepsTheNativeRange(t *testing.T) {
	low, high := ui.NewSignal(1234.5), ui.NewSignal(1290.25)
	format := SliderValueFormat{Options: &i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2}}
	current := ui.NewSignalFunc(format, nil)
	p := SliderProps{Label: "Bandwidth", Max: 2000, Step: .25,
		FormatSource: current.Get,
	}
	var committed []float64
	p.OnValueCommitted = func(change SliderChange) { committed = change.Values }
	r := tester(func() {
		RangeSlider(low, high, p)
	})
	check := func(lower, upper string) {
		t.Helper()
		first := sliderAccess(t, r, "Bandwidth minimum")
		last := sliderAccess(t, r, "Bandwidth maximum")
		if first.Value != lower || last.Value != upper || first.Now != low.Get() || last.Now != high.Get() ||
			first.Min != 0 || first.Max != high.Get() || last.Min != low.Get() || last.Max != 2000 || first.Step != .25 || last.Step != .25 {
			t.Fatalf("localized native thumbs: lower=%+v upper=%+v, expected %q and %q", first, last, lower, upper)
		}
	}
	r.SetLocale("en-US")
	r.SetRegion(i18n.Region{Locale: "de-DE"})
	check("1.234,50", "1.290,25")
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyRight)
	check("1.234,75", "1.290,25")
	if !slices.Equal(committed, []float64{1234.75, 1290.25}) {
		t.Fatalf("localized keyboard edit committed text or changed the raw values: %v", committed)
	}
	r.SetRegion(i18n.Region{Locale: "fa-IR"})
	check("۱٬۲۳۴٫۷۵", "۱٬۲۹۰٫۲۵")
	format.Locale = "en-US"
	current.Set(format)
	r.Frame()
	check("1,234.75", "1,290.25")
	format.Text = func(index int, _ float64) string { return []string{"Lower rate", "Upper rate"}[index] }
	current.Set(format)
	r.Frame()
	check("Lower rate", "Upper rate")
	current.Set(SliderValueFormat{Locale: "de-DE"})
	r.Frame()
	check("1.234,75", "1.290,25")
	current.Set(SliderValueFormat{})
	r.Frame()
	check("1234.75", "1290.25")
}

func TestSliderReportsReachableEndpointsForOffStepBounds(t *testing.T) {
	for _, fixture := range []struct {
		name                         string
		min, max, step, gap          float64
		low, limit, nextUpperMinimum float64
	}{
		{name: "integer", max: 95, step: 10, gap: 10, low: 40, limit: 80, nextUpperMinimum: 90},
		{name: "offset", min: -15, max: 94, step: 10, gap: 20, low: 25, limit: 65, nextUpperMinimum: 85},
		{name: "decimal", min: .1, max: .95, step: .2, gap: .2, low: .3, limit: .7, nextUpperMinimum: .9},
		{name: "continuous", max: 95, gap: 10, low: 40, limit: 85, nextUpperMinimum: 95},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			low, high := ui.NewSignal(fixture.low), ui.NewSignal(fixture.max)
			var committed []SliderChange
			r := tester(func() {
				RangeSlider(low, high, SliderProps{
					Label: "Budget", Min: fixture.min, Max: fixture.max, Step: fixture.step, MinGap: fixture.gap,
					OnValueCommitted: func(change SliderChange) { committed = append(committed, change) },
				})
			})
			initial := sliderAccess(t, r, "Budget minimum")
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyEnd)
			if low.Get() != initial.Max || math.Abs(low.Get()-fixture.limit) > 1e-12 {
				t.Fatalf("End placed the lower thumb at %v, native range advertised %v, want %v", low.Get(), initial.Max, fixture.limit)
			}
			updated := sliderAccess(t, r, "Budget maximum")
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyHome)
			if high.Get() != updated.Min || math.Abs(high.Get()-fixture.nextUpperMinimum) > 1e-12 {
				t.Fatalf("Home placed the upper thumb at %v, native range advertised %v, want %v", high.Get(), updated.Min, fixture.nextUpperMinimum)
			}
			r.Key(0, ui.KeyEnd)
			if high.Get() != fixture.max || sliderAccess(t, r, "Budget maximum").Max != high.Get() {
				t.Fatalf("the last thumb lost the configured terminal endpoint: %v", high.Get())
			}
			if len(committed) == 0 || committed[0].ThumbIndex != 0 || committed[0].Values[0] != low.Get() || committed[0].Reason != SliderChangeKeyboard {
				t.Fatalf("commits did not preserve the accepted native value: %+v", committed)
			}
		})
	}
}

func TestSliderReachableRangesFollowNeighborEdits(t *testing.T) {
	values := testSignalValue([]float64{.1, .5, .95})
	var commits []SliderChange
	r := tester(func() {
		SliderValues(values, SliderProps{
			Min: .1, Max: .95, Step: .2, MinGap: .2,
			ThumbLabels:      []string{"Low", "Middle", "High"},
			OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
		})
	})
	near := func(got, want float64) bool { return math.Abs(got-want) <= 1e-12 }
	restored := sliderAccess(t, r, "Middle").Max
	if !near(restored, .7) {
		t.Fatalf("middle thumb advertises a value beyond its last step: %v", restored)
	}
	for range 3 {
		r.Key(0, ui.KeyTab)
	}
	r.Key(0, ui.KeyHome)
	if middle := sliderAccess(t, r, "Middle"); !near(middle.Max, .5) || !near(values.Get()[2], .7) || !r.Focused("High") {
		t.Fatalf("moving the high thumb did not update the middle limit: layout=%v, middle=%+v", values.Get(), middle)
	}
	r.Key(0, ui.KeyEnd)
	if maxAfter := sliderAccess(t, r, "Middle").Max; maxAfter != restored {
		t.Fatalf("restoring the adjacent endpoint did not restore the middle limit: %v", maxAfter)
	}
	r.Key(ui.Shift, ui.KeyTab)
	r.Key(0, ui.KeyEnd)
	if values.Get()[1] != restored || !near(sliderAccess(t, r, "Low").Max, .5) || !near(sliderAccess(t, r, "High").Min, .9) {
		t.Fatalf("editing the middle thumb did not refresh both adjacent ranges: %v", values.Get())
	}
	r.Advance(200 * time.Millisecond) // Let the focus ring finish before checking idle behavior.
	r.Key(0, ui.KeyRight)
	if len(commits) != 3 || !slices.Equal(commits[2].Values, values.Get()) || r.FrameRequested() {
		t.Fatalf("a blocked edit committed again or requested a frame: %+v", commits)
	}
}

func TestSliderOrientationAndRTL(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			value := ui.NewSignal(20.0)
			tt := tester(func() {
				ui.Box().Direction(ui.RightToLeft).Children(func() {
					Slider(value, SliderProps{Label: "Level", Step: 10, Vertical: vertical}).Style(s.Width(160), s.Height(160))
				})
			})
			info := sliderAccess(t, tt, "Level")
			if info.Vertical != vertical || info.Horizontal == vertical {
				t.Fatalf("orientation metadata = %+v", info)
			}
			tt.ClickAt(ui.Point{X: info.Bounds.X + 8, Y: info.Bounds.Y + 8})
			tt.Key(0, ui.KeyRight)
			want := 10.0
			if vertical {
				want = 30
			}
			if value.Get() != want {
				t.Fatalf("RTL Right = %v, want %v", value.Get(), want)
			}
			tt.Key(0, ui.KeyUp)
			if value.Get() != want+10 {
				t.Fatalf("Up did not increase: %v", value.Get())
			}
			group, _ := tt.AccessByRole(ui.RoleGroup, "Level")
			if vertical {
				tt.ClickAt(ui.Point{X: group.Bounds.X + group.Bounds.W/2, Y: group.Bounds.Y})
			} else {
				tt.ClickAt(ui.Point{X: group.Bounds.X, Y: group.Bounds.Y + group.Bounds.H/2})
			}
			if value.Get() != 100 {
				t.Fatalf("high endpoint pointer = %v", value.Get())
			}
		})
	}
}

func TestSliderConstraintsNormalizationAndDisabled(t *testing.T) {
	values, changes := testSignalValue([]float64{95, -10, math.NaN()}), 0
	disabled := ui.NewSignal(false)
	limits := ui.NewSignal(SliderLimits{Min: 100, Max: 0, Step: 10, MinGap: 15})
	p := SliderProps{Label: "Values", LimitsSource: limits.Get, DisabledSource: disabled.Get}
	tt := tester(func() {
		SliderValues(values, p).Style(s.Width(240)).OnChange(func() {
			changes++
		})
	})
	if !slices.Equal(values.Get(), []float64{0, 20, 100}) || changes != 0 {
		t.Fatalf("external normalization = %v, changes=%d", values.Get(), changes)
	}
	first := sliderAccess(t, tt, "Values Thumb 1")
	tt.ClickAt(ui.Point{X: first.Bounds.X + 8, Y: first.Bounds.Y + 8})
	tt.Key(0, ui.KeyEnd)
	if values.Get()[0] != 0 || changes != 0 {
		t.Fatalf("blocked thumb generated a change: %v, %d", values.Get(), changes)
	}
	disabled.Set(true)
	tt.Frame()
	last := sliderAccess(t, tt, "Values Thumb 3")
	if !last.Disabled {
		t.Fatal("disabled state missing from native thumb")
	}
	tt.ClickAt(ui.Point{X: last.Bounds.X + 8, Y: last.Bounds.Y + 8})
	tt.Key(0, ui.KeyHome)
	if !slices.Equal(values.Get(), []float64{0, 20, 100}) {
		t.Fatalf("disabled slider changed %v", values.Get())
	}
	disabled.Set(false)
	limits.Update(func(current SliderLimits) SliderLimits { current.MinGap = 60; return current })
	tt.Frame()
	if group, _ := tt.AccessByRole(ui.RoleGroup, "Values"); !group.Invalid || !group.Disabled {
		t.Fatalf("impossible minimum gap not reported: %+v", group)
	}

	// The source disabled treatment is one half-opacity layer for both track
	// and thumb. Native Disabled still blocks input, including inheritance.
	level, explicit, inherited := ui.NewSignal(50.), ui.NewSignal(false), ui.NewSignal(false)
	imageTester := ui.NewTester(func() {
		tokens := theme.Preset("blue", false)
		tokens.Background, tokens.Primary, tokens.Muted = s.RGB(0, 0, 0), s.RGB(255, 255, 255), s.RGB(0, 0, 0)
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Background)).Children(func() {
			ui.Column().Disabled(inherited).Children(func() {
				Slider(level, SliderProps{Label: "Disabled pixels", Step: 1, DisabledSource: explicit.Get}).Style(s.Width(240))
			})
		})
	}, 280, 80)
	pixels := func(want uint8) {
		t.Helper()
		group, ok := imageTester.AccessByRole(ui.RoleGroup, "Disabled pixels")
		if !ok {
			t.Fatal("missing actual source slider pixel group")
		}
		image := imageTester.Image()
		for name, x := range map[string]float32{"track": group.Bounds.X + 40, "thumb": group.Bounds.X + 120} {
			p := color.NRGBAModel.Convert(image.At(int(x), int(group.Bounds.Y+group.Bounds.H/2))).(color.NRGBA)
			if p.R != want || p.G != want || p.B != want || p.A != 255 {
				t.Fatalf("%s explicit=%v inherited=%v pixel=%v want=%d", name, explicit.Get(), inherited.Get(), p, want)
			}
		}
	}
	pixels(255)
	explicit.Set(true)
	imageTester.Frame()
	pixels(128)
	explicit.Set(false)
	inherited.Set(true)
	imageTester.Frame()
	pixels(128)
	thumb := sliderAccess(t, imageTester, "Disabled pixels")
	if !thumb.Disabled {
		t.Fatal("the ancestor disabled state did not reach the native thumb")
	}
	imageTester.ClickAt(ui.Point{X: thumb.Bounds.X + 8, Y: thumb.Bounds.Y + 8})
	imageTester.Key(0, ui.KeyRight)
	if level.Get() != 50 {
		t.Fatal("an ancestor disabled slider accepted pointer or keyboard input")
	}
}

func TestSliderFiniteMetadataEmptyAndConstant(t *testing.T) {
	for _, p := range []SliderProps{
		{Min: math.NaN(), Max: 5}, {Min: 0, Max: math.Inf(1)},
		{Min: 3, Max: 3}, {Min: -math.MaxFloat64, Max: math.MaxFloat64},
		{Step: math.Inf(1)},
	} {
		value := ui.NewSignal(math.Inf(1))
		p.Label = "Finite"
		tt := tester(func() { Slider(value, p).Style(s.Width(240)) })
		info := sliderAccess(t, tt, "Finite")
		for _, v := range []float64{info.Min, info.Max, info.Now, info.Step} {
			if !finite(v) {
				t.Fatalf("nonfinite accessibility value %v from %+v", v, p)
			}
		}
	}
	values := testSignalValue([]float64{})
	tt := tester(func() {
		SliderValues(values, SliderProps{Label: "Empty"}).Style(s.Width(240))
		Slider(nil, SliderProps{Label: "Nil"}).Style(s.Width(240))
	})
	for _, label := range []string{"Empty", "Nil"} {
		if info, ok := tt.AccessByRole(ui.RoleGroup, label); !ok || !info.Disabled {
			t.Fatalf("empty slider %q not inert: %+v", label, info)
		}
	}
}

func TestSliderDecimalStepsAndHugeRange(t *testing.T) {
	values := testSignalValue([]float64{0, .3, .6})
	tt := tester(func() {
		SliderValues(values, SliderProps{Label: "Decimal", Max: 1, Step: .1, MinStepsBetweenValues: 3}).Style(s.Width(240))
	})
	info := sliderAccess(t, tt, "Decimal Thumb 2")
	if math.Abs(values.Get()[1]-.3) > 1e-15 || math.Abs(info.Min-.3) > 1e-15 {
		t.Fatalf("three decimal steps became a larger gap: %v, %+v", values.Get(), info)
	}
	values = testSignalValue([]float64{-math.MaxFloat64, 0, math.MaxFloat64})
	tt = tester(func() {
		SliderValues(values, SliderProps{Label: "Huge", Min: -math.MaxFloat64, Max: math.MaxFloat64, MinGap: math.MaxFloat64}).Style(s.Width(240))
	})
	if !slices.Equal(values.Get(), []float64{-math.MaxFloat64, 0, math.MaxFloat64}) {
		t.Fatalf("finite extreme endpoints overflowed normalization: %v", values.Get())
	}
	for _, label := range []string{"Huge Thumb 1", "Huge Thumb 2", "Huge Thumb 3"} {
		info := sliderAccess(t, tt, label)
		if !finite(info.Min) || !finite(info.Max) || !finite(info.Now) || info.Invalid {
			t.Fatalf("extreme range accessibility = %+v", info)
		}
	}
}
