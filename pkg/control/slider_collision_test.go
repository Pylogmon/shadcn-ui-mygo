package control

import (
	"math"
	"slices"
	"testing"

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
					values := slices.Clone(tc.initial)
					var commits []SliderChange
					labels := []string{"Low", "Middle", "High"}
					r := tester(func(c *ui.Context) {
						slider := SliderValues(c, &values, SliderProps{Label: "Bands", Step: 1, Vertical: layout == "vertical",
							ThumbLabels: labels, OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
						})
						if layout == "vertical" {
							slider.Height(240)
						} else {
							slider.Width(240)
						}
					})
					if layout == "RTL" {
						r.SetDirection(ui.RightToLeft)
					}
					for range tc.tabs {
						r.Key(0, ui.KeyTab)
					}
					bounds := choiceAccess(t, r, ui.RoleGroup, "Bands").Bounds
					point := func(value float32) (float32, float32) {
						switch layout {
						case "RTL":
							return bounds.X + bounds.W - 8 - (bounds.W-16)*(value/100), bounds.Y + bounds.H/2
						case "vertical":
							return bounds.X + bounds.W/2, bounds.Y + bounds.H - 8 - (bounds.H-16)*(value/100)
						default:
							return bounds.X + 8 + (bounds.W-16)*(value/100), bounds.Y + bounds.H/2
						}
					}
					r.Press(point(tc.press))
					want, reason := tc.want, SliderChangeTrackPress
					if tc.delta != 0 {
						want, reason = tc.initial, SliderChangeDrag
					}
					if !slices.Equal(values, want) || !r.Focused(labels[tc.index]) || len(commits) != 0 {
						t.Fatalf("press values=%v want=%v focus=%s commits=%v", values, want, labels[tc.index], commits)
					}
					r.Release(point(tc.press + tc.delta))
					if !slices.Equal(values, tc.want) || len(commits) != 1 || commits[0].ThumbIndex != tc.index || commits[0].Reason != reason {
						t.Fatalf("release values=%v want=%v thumb=%d reason=%v commits=%v", values, tc.want, tc.index, reason, commits)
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
	values := []float64{.1, .4, .7}
	var committed []float64
	r := tester(func(c *ui.Context) {
		SliderValues(c, &values, SliderProps{Label: "Decimal", Max: 1, Step: .1, MinStepsBetweenValues: 3,
			ThumbCollision:   SliderThumbPush,
			OnValueCommitted: func(change SliderChange) { committed = change.Values },
		}).Width(240)
	})
	first := sliderAccess(t, r, "Decimal Thumb 1").Bounds
	group := choiceAccess(t, r, ui.RoleGroup, "Decimal").Bounds
	y := group.Y + group.H/2
	r.Press(first.X+first.W/2, y)
	r.Release(group.X+group.W-8, y)
	r.Frame()
	want := []float64{.4, .7, 1}
	if !slices.EqualFunc(values, want, func(got, want float64) bool { return math.Abs(got-want) < 1e-14 }) || !slices.Equal(committed, values) {
		t.Fatalf("decimal push missed the last valid step or committed a different value: values=%v committed=%v expected %v", values, committed, want)
	}
}

func TestSliderPushKeepsDisplacedNeighborsAndRestoresOnCancel(t *testing.T) {
	values := []float64{20, 50, 70}
	var commits []SliderChange
	r := tester(func(c *ui.Context) {
		SliderValues(c, &values, SliderProps{Label: "Bands", Step: 10, MinGap: 10, ThumbCollision: SliderThumbPush,
			ThumbLabels:      []string{"Low", "Middle", "High"},
			OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
		}).Width(240)
	})
	group := choiceAccess(t, r, ui.RoleGroup, "Bands").Bounds
	x := func(percent float32) float32 { return group.X + 8 + (group.W-16)*percent/100 }
	y := group.Y + group.H/2
	check := func(want []float64, focused string) {
		t.Helper()
		if !slices.Equal(values, want) || !r.Focused(focused) {
			t.Fatalf("values=%v expected %v, focus expected on %s", values, want, focused)
		}
		for i, name := range []string{"Low", "Middle", "High"} {
			if info := sliderAccess(t, r, name); info.Now != want[i] {
				t.Fatalf("%s exposed %v, expected %v", name, info.Now, want[i])
			}
		}
	}
	r.Press(x(20), y)
	r.Move(x(100), y)
	check([]float64{80, 90, 100}, "Low")
	r.Move(x(40), y)
	check([]float64{40, 90, 100}, "Low")
	r.Release(x(40), y)
	if len(commits) != 1 || commits[0].ThumbIndex != 0 || !slices.Equal(commits[0].Values, values) {
		t.Fatalf("push should commit the ordered values once at the original thumb: %v", commits)
	}
	r.Key(0, ui.KeyEnd)
	check([]float64{80, 90, 100}, "Low")
	r.Press(x(100), y)
	r.Move(x(0), y)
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
			values := []float64{20, 50, 80}
			allow := false
			var proposed, edits, commits []SliderChange
			r := tester(func(c *ui.Context) {
				SliderValues(c, &values, SliderProps{Label: "Bands", Step: 5, MinGap: 10, ThumbCollision: SliderThumbSwap,
					ThumbIDs:    []string{"low", "mid", "high"},
					ThumbLabels: []string{"Low", "Middle", "High"},
					OnBeforeValueChange: func(change SliderChange) bool {
						proposed = append(proposed, change)
						return allow
					},
					OnValueChange:    func(change SliderChange) { edits = append(edits, change) },
					OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
				}).Width(240)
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
				if !slices.Equal(values, want) || !r.Focused(focused) {
					t.Fatalf("values=%v expected %v, focus expected on %s", values, want, focused)
				}
				for i, name := range []string{"Low", "Middle", "High"} {
					if info := sliderAccess(t, r, name); info.Now != want[i] {
						t.Fatalf("%s exposed %v, expected %v", name, info.Now, want[i])
					}
				}
			}
			r.Press(x(20), y)
			r.Move(x(60), y)
			check([]float64{20, 50, 80}, "Low")
			if len(proposed) != 1 || proposed[0].ThumbIndex != 1 || !slices.Equal(proposed[0].Values, []float64{40, 60, 80}) || len(edits) != 0 {
				t.Fatalf("rejected swap proposal or focus: proposed=%v applied=%v", proposed, edits)
			}
			allow = true
			r.Move(x(65), y)
			check([]float64{40, 65, 80}, "Middle")
			r.Move(x(95), y)
			check([]float64{40, 70, 95}, "High")
			r.CancelPress()
			check([]float64{20, 50, 80}, "Low")
			if len(commits) != 0 || len(edits) != 3 || edits[0].ThumbIndex != 1 || edits[1].ThumbIndex != 2 ||
				edits[2].Reason != SliderChangeCancel || edits[2].ThumbIndex != 0 {
				t.Fatalf("swap cancellation notifications: edits=%v commits=%v", edits, commits)
			}
			r.Press(x(20), y)
			r.Move(x(60), y)
			r.Move(x(95), y)
			r.Move(x(65), y)
			check([]float64{40, 65, 80}, "Middle")
			r.Move(x(25), y)
			check([]float64{25, 50, 80}, "Low")
			r.Release(x(25), y)
			if len(commits) != 1 || commits[0].ThumbIndex != 0 || !slices.Equal(commits[0].Values, values) {
				t.Fatalf("swap did not commit once at the final slot: %v", commits)
			}
		})
	}
}

func TestSliderSwapStopsUsingOldValuesWhenThumbCountChanges(t *testing.T) {
	values := []float64{20, 50, 80}
	commits := 0
	r := tester(func(c *ui.Context) {
		SliderValues(c, &values, SliderProps{Label: "Bands", Step: 5, MinGap: 10, ThumbCollision: SliderThumbSwap,
			OnValueCommitted: func(SliderChange) { commits++ },
		}).Width(240)
	})
	group := choiceAccess(t, r, ui.RoleGroup, "Bands").Bounds
	x := func(percent float32) float32 { return group.X + 8 + (group.W-16)*percent/100 }
	y := group.Y + group.H/2
	r.Press(x(20), y)
	r.Move(x(60), y)
	if !slices.Equal(values, []float64{40, 60, 80}) {
		t.Fatalf("initial handoff did not happen: %v", values)
	}
	values = []float64{5, 25, 45, 85}
	r.Frame()
	r.Move(x(95), y)
	r.CancelPress()
	if !slices.Equal(values, []float64{5, 25, 45, 85}) || commits != 0 {
		t.Fatalf("old gesture changed the new thumb list: values=%v commits=%d", values, commits)
	}
}
