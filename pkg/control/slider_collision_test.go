package control

import (
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSliderPressChoosesTheVisibleThumbAndCanLeaveTheMaximum(t *testing.T) {
	for _, layout := range []string{"LTR", "RTL", "vertical"} {
		t.Run(layout, func(t *testing.T) {
			for _, tc := range []struct {
				name         string
				initial      []float64
				tabs, index  int
				press, delta float32
				want         []float64
			}{
				{"shared minimum", []float64{0, 0, 0}, 0, 2, 0, 25, []float64{0, 0, 25}},
				{"shared maximum", []float64{100, 100, 100}, 3, 0, 100, -25, []float64{75, 100, 100}},
				{"overlap", []float64{40, 45, 80}, 0, 1, 42, 20, []float64{40, 65, 80}},
				{"focused overlap", []float64{40, 45, 80}, 1, 0, 42, -20, []float64{20, 45, 80}},
				{"track tie", []float64{25, 75, 90}, 1, 1, 50, 0, []float64{25, 50, 90}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					values := testSignalValue(slices.Clone(tc.initial))
					var commits []SliderChange
					labels := []string{"Low", "Middle", "High"}
					r := tester(func() {
						slider := SliderValues(values, SliderProps{Label: "Bands", Step: 1, Vertical: layout == "vertical",
							ThumbLabels: labels, OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
						})
						if layout == "vertical" {
							slider.Style(s.Height(240))
						} else {
							slider.Style(s.Width(240))
						}
					})
					if layout == "RTL" {
						r.SetDirection(ui.RightToLeft)
					}
					for range tc.tabs {
						r.Key(0, ui.KeyTab)
					}
					bounds := choiceAccess(t, r, ui.RoleGroup, "Bands").Bounds
					point := func(value float32) ui.Point {
						switch layout {
						case "RTL":
							return ui.Point{X: bounds.X + bounds.W - 8 - (bounds.W-16)*(value/100), Y: bounds.Y + bounds.H/2}
						case "vertical":
							return ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H - 8 - (bounds.H-16)*(value/100)}
						default:
							return ui.Point{X: bounds.X + 8 + (bounds.W-16)*(value/100), Y: bounds.Y + bounds.H/2}
						}
					}
					r.Press(point(tc.press), 0)
					want, reason := tc.want, SliderChangeTrackPress
					if tc.delta != 0 {
						want, reason = tc.initial, SliderChangeDrag
					}
					if !slices.Equal(values.Get(), want) || !r.Focused(labels[tc.index]) || len(commits) != 0 {
						t.Fatalf("press values=%v want=%v focus=%s commits=%v", values.Get(), want, labels[tc.index], commits)
					}
					r.Release(point(tc.press + tc.delta))
					if !slices.Equal(values.Get(), tc.want) || len(commits) != 1 || commits[0].ThumbIndex != tc.index || commits[0].Reason != reason {
						t.Fatalf("release values=%v want=%v thumb=%d reason=%v commits=%v", values.Get(), tc.want, tc.index, reason, commits)
					}
				})
			}
		})
	}
}

func TestSliderPushReservesFiniteExtremeGaps(t *testing.T) {
	limit, gap := math.MaxFloat64, math.MaxFloat64/2
	d := sliderLimits(SliderProps{Min: -limit, Max: limit, MinGap: gap}, 4)
	start := []float64{-limit, -gap, 0, gap}
	want := []float64{-gap, 0, gap, limit}
	if got := d.push(start, 0, limit, nil); d.invalid || !slices.Equal(got, want) || !slices.Equal(start, []float64{-limit, -gap, 0, gap}) {
		t.Fatalf("finite extreme push = %v, input=%v, invalid=%v", got, start, d.invalid)
	}
}

func TestSliderPushCanReachTheLastDecimalStep(t *testing.T) {
	values := testSignalValue([]float64{.1, .4, .7})
	var committed []float64
	r := tester(func() {
		SliderValues(values, SliderProps{Label: "Decimal", Max: 1, Step: .1, MinStepsBetweenValues: 3,
			ThumbCollision:   SliderThumbPush,
			OnValueCommitted: func(change SliderChange) { committed = change.Values },
		}).Style(s.Width(240))
	})
	first := sliderAccess(t, r, "Decimal Thumb 1").Bounds
	group := choiceAccess(t, r, ui.RoleGroup, "Decimal").Bounds
	y := group.Y + group.H/2
	r.Press(ui.Point{X: first.X + first.W/2, Y: y}, 0)
	r.Release(ui.Point{X: group.X + group.W - 8, Y: y})
	r.Frame()
	want := []float64{.4, .7, 1}
	if !slices.EqualFunc(values.Get(), want, func(got, want float64) bool { return math.Abs(got-want) < 1e-14 }) || !slices.Equal(committed, values.Get()) {
		t.Fatalf("decimal push missed the last valid step or committed a different value: values=%v committed=%v expected %v", values.Get(), committed, want)
	}
}

func TestSliderPushKeepsDisplacedNeighborsAndRestoresOnCancel(t *testing.T) {
	values := testSignalValue([]float64{20, 50, 70})
	var commits []SliderChange
	r := tester(func() {
		SliderValues(values, SliderProps{Label: "Bands", Step: 10, MinGap: 10, ThumbCollision: SliderThumbPush,
			ThumbLabels:      []string{"Low", "Middle", "High"},
			OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
		}).Style(s.Width(240))
	})
	group := choiceAccess(t, r, ui.RoleGroup, "Bands").Bounds
	x := func(percent float32) float32 { return group.X + 8 + (group.W-16)*percent/100 }
	y := group.Y + group.H/2
	check := func(want []float64, focused string) {
		t.Helper()
		if !slices.Equal(values.Get(), want) || !r.Focused(focused) {
			t.Fatalf("values=%v expected %v, focus expected on %s", values.Get(), want, focused)
		}
		for i, name := range []string{"Low", "Middle", "High"} {
			if info := sliderAccess(t, r, name); info.Now != want[i] {
				t.Fatalf("%s exposed %v, expected %v", name, info.Now, want[i])
			}
		}
	}
	r.Press(ui.Point{X: x(20), Y: y}, 0)
	r.MoveTo(ui.Point{X: x(100), Y: y})
	check([]float64{80, 90, 100}, "Low")
	r.MoveTo(ui.Point{X: x(40), Y: y})
	check([]float64{40, 90, 100}, "Low")
	r.Release(ui.Point{X: x(40), Y: y})
	if len(commits) != 1 || commits[0].ThumbIndex != 0 || !slices.Equal(commits[0].Values, values.Get()) {
		t.Fatalf("push should commit the ordered values once at the original thumb: %v", commits)
	}
	r.Key(0, ui.KeyEnd)
	check([]float64{80, 90, 100}, "Low")
	r.Press(ui.Point{X: x(100), Y: y}, 0)
	r.MoveTo(ui.Point{X: x(0), Y: y})
	check([]float64{0, 10, 20}, "High")
	r.CancelPress()
	check([]float64{80, 90, 100}, "High")
	if len(commits) != 2 || commits[1].Reason != SliderChangeKeyboard {
		t.Fatalf("a canceled push committed: %v", commits)
	}
}

func TestSliderSwapTransfersFocusOnlyForAcceptedChanges(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		name := "LTR"
		if rtl {
			name = "RTL"
		}
		t.Run(name, func(t *testing.T) {
			values := testSignalValue([]float64{20, 50, 80})
			allow := false
			var proposed, edits, commits []SliderChange
			r := tester(func() {
				SliderValues(values, SliderProps{Label: "Bands", Step: 5, MinGap: 10, ThumbCollision: SliderThumbSwap,
					ThumbIDs:    []string{"low", "mid", "high"},
					ThumbLabels: []string{"Low", "Middle", "High"},
					OnBeforeValueChange: func(change SliderChange) bool {
						proposed = append(proposed, change)
						return allow
					},
					OnValueChange:    func(change SliderChange) { edits = append(edits, change) },
					OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
				}).Style(s.Width(240))
			})
			if rtl {
				r.SetDirection(ui.RightToLeft)
			}
			group := choiceAccess(t, r, ui.RoleGroup, "Bands").Bounds
			x := func(percent float32) float32 {
				if rtl {
					percent = 100 - percent
				}
				return group.X + 8 + (group.W-16)*percent/100
			}
			y := group.Y + group.H/2
			check := func(want []float64, focused string) {
				t.Helper()
				if !slices.Equal(values.Get(), want) || !r.Focused(focused) {
					t.Fatalf("values=%v expected %v, focus expected on %s", values.Get(), want, focused)
				}
				for i, name := range []string{"Low", "Middle", "High"} {
					if info := sliderAccess(t, r, name); info.Now != want[i] {
						t.Fatalf("%s exposed %v, expected %v", name, info.Now, want[i])
					}
				}
			}
			r.Press(ui.Point{X: x(20), Y: y}, 0)
			r.MoveTo(ui.Point{X: x(60), Y: y})
			check([]float64{20, 50, 80}, "Low")
			if len(proposed) != 1 || proposed[0].ThumbIndex != 1 || !slices.Equal(proposed[0].Values, []float64{40, 60, 80}) || len(edits) != 0 {
				t.Fatalf("rejected swap proposal or focus: proposed=%v applied=%v", proposed, edits)
			}
			allow = true
			r.MoveTo(ui.Point{X: x(65), Y: y})
			check([]float64{40, 65, 80}, "Middle")
			r.MoveTo(ui.Point{X: x(95), Y: y})
			check([]float64{40, 70, 95}, "High")
			r.CancelPress()
			check([]float64{20, 50, 80}, "Low")
			if len(commits) != 0 || len(edits) != 3 || edits[0].ThumbIndex != 1 || edits[1].ThumbIndex != 2 ||
				edits[2].Reason != SliderChangeCancel || edits[2].ThumbIndex != 0 {
				t.Fatalf("swap cancellation notifications: edits=%v commits=%v", edits, commits)
			}
			r.Press(ui.Point{X: x(20), Y: y}, 0)
			r.MoveTo(ui.Point{X: x(60), Y: y})
			r.MoveTo(ui.Point{X: x(95), Y: y})
			r.MoveTo(ui.Point{X: x(65), Y: y})
			check([]float64{40, 65, 80}, "Middle")
			r.MoveTo(ui.Point{X: x(25), Y: y})
			check([]float64{25, 50, 80}, "Low")
			r.Release(ui.Point{X: x(25), Y: y})
			if len(commits) != 1 || commits[0].ThumbIndex != 0 || !slices.Equal(commits[0].Values, values.Get()) {
				t.Fatalf("swap did not commit once at the final slot: %v", commits)
			}
		})
	}
}

func TestSliderSwapStopsUsingOldValuesWhenThumbCountChanges(t *testing.T) {
	values := testSignalValue([]float64{20, 50, 80})
	commits := 0
	r := tester(func() {
		SliderValues(values, SliderProps{Label: "Bands", Step: 5, MinGap: 10, ThumbCollision: SliderThumbSwap,
			OnValueCommitted: func(SliderChange) { commits++ },
		}).Style(s.Width(240))
	})
	group := choiceAccess(t, r, ui.RoleGroup, "Bands").Bounds
	x := func(percent float32) float32 { return group.X + 8 + (group.W-16)*percent/100 }
	y := group.Y + group.H/2
	r.Press(ui.Point{X: x(20), Y: y}, 0)
	r.MoveTo(ui.Point{X: x(60), Y: y})
	if !slices.Equal(values.Get(), []float64{40, 60, 80}) {
		t.Fatalf("initial handoff did not happen: %v", values.Get())
	}
	values.Set([]float64{5, 25, 45, 85})
	r.Frame()
	r.MoveTo(ui.Point{X: x(95), Y: y})
	r.CancelPress()
	if !slices.Equal(values.Get(), []float64{5, 25, 45, 85}) || commits != 0 {
		t.Fatalf("old gesture changed the new thumb list: values=%v commits=%d", values.Get(), commits)
	}
}
