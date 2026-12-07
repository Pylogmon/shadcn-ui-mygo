package control

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSliderLocalDefaultsLatchAndAcceptNativeInput(t *testing.T) {
	for _, tc := range []struct {
		name    string
		initial []float64
		want    []float64
		build   func(SliderProps) ui.Element
	}{
		{"single", []float64{78}, []float64{80}, func(p SliderProps) ui.Element { return Slider(nil, p) }},
		{"range", []float64{81, 24}, []float64{20, 80}, func(p SliderProps) ui.Element { return RangeSlider(nil, nil, p) }},
		{"list", []float64{77, 42, 16}, []float64{20, 40, 80}, func(p SliderProps) ui.Element { return SliderValues(nil, p) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defaults, visible := slices.Clone(tc.initial), ui.NewSignal(true)
			labels := []string{"First", "Second", "Third"}
			var commits []SliderChange
			r := tester(func() {
				ui.Show(visible, func() {
					tc.build(SliderProps{Label: "Local", Step: 10, MinGap: 10, DefaultValues: defaults, ThumbLabels: labels,
						OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
					}).Style(s.Width(240))
				})
			})
			check := func(want []float64) {
				t.Helper()
				for i, value := range want {
					if info := sliderAccess(t, r, labels[i]); info.Now != value || info.Disabled {
						t.Fatalf("thumb %s state=%+v, expected %v", labels[i], info, value)
					}
				}
			}
			check(tc.want)
			if !slices.Equal(defaults, tc.initial) || len(commits) != 0 {
				t.Fatal("initial normalization changed the caller defaults or emitted a commit")
			}
			defaults[0] = 100
			defaults = nil
			r.Frame()
			check(tc.want)
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyLeft)
			edited := slices.Clone(tc.want)
			edited[0] -= 10
			check(edited)
			if len(commits) != 1 || !slices.Equal(commits[0].Values, edited) {
				t.Fatalf("keyboard did not commit the local values once: %v", commits)
			}
			first := sliderAccess(t, r, "First").Bounds
			group := choiceAccess(t, r, ui.RoleGroup, "Local").Bounds
			y := first.Y + first.H/2
			r.Press(ui.Point{X: first.X + first.W/2, Y: y}, 0)
			r.MoveTo(ui.Point{X: group.X + 8, Y: y})
			r.CancelPress()
			check(edited)
			defaults = slices.Clone(tc.initial)
			visible.Set(false)
			r.Frame()
			visible.Set(true)
			r.Frame()
			check(tc.want)
			if len(commits) != 1 {
				t.Fatal("cancellation or remount emitted an extra commit")
			}
		})
	}
}

func TestSliderDefaultsRespectBindingAndExpectedArity(t *testing.T) {
	control := ui.NewSignal(35.0)
	empty := testSignalValue([]float64{})
	r := tester(func() {
		Slider(control, SliderProps{Label: "Bound", DefaultValues: []float64{80}})
		Slider(nil, SliderProps{Label: "Wrong single", DefaultValues: []float64{20, 80}})
		RangeSlider(control, nil, SliderProps{Label: "Incomplete range", DefaultValues: []float64{20, 80}})
		RangeSlider(nil, nil, SliderProps{Label: "Wrong range", DefaultValues: []float64{20}})
		SliderValues(empty, SliderProps{Label: "Bound empty", DefaultValues: []float64{20, 80}})
	})
	if control.Get() != 35 || sliderAccess(t, r, "Bound").Now != 35 {
		t.Fatal("defaults overwrote a bound slider value")
	}
	for _, label := range []string{"Wrong single", "Incomplete range", "Wrong range", "Bound empty"} {
		if info := choiceAccess(t, r, ui.RoleGroup, label); !info.Disabled {
			t.Fatalf("%s should stay inert: %+v", label, info)
		}
	}
}
