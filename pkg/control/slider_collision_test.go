package control

import (
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSliderPushReservesFiniteExtremeGaps(t *testing.T) {
	limit, gap := math.MaxFloat64, math.MaxFloat64/2
	d := sliderLimits(SliderProps{Min: -limit, Max: limit, MinGap: gap}, 4)
	start := []float64{-limit, -gap, 0, gap}
	want := []float64{-gap, 0, gap, limit}
	if got := d.push(start, 0, limit); d.invalid || !slices.Equal(got, want) || !slices.Equal(start, []float64{-limit, -gap, 0, gap}) {
		t.Fatalf("finite extreme push = %v, input=%v, invalid=%v", got, start, d.invalid)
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
