package control

import (
	"math"

	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestSliderRestylingPreservesCapturedDragAndFocus(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleLuma
	value := 25.
	var commits []SliderChange
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Children(func() {
			Slider(c, &value, SliderProps{Label: "Level", Step: 1,
				OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
			}).Width(240)
		})
	}, 280, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	thumb := sliderAccess(t, r, "Level").Bounds
	x, y := thumb.X+thumb.W/2+10, thumb.Y+thumb.H/2
	r.Press(x, y)
	r.Move(x+21.6, y)
	if value != 35 || len(commits) != 0 {
		t.Fatalf("Luma thumb did not preserve its grip: value=%v commits=%v", value, commits)
	}
	tokens.Style = theme.StyleSera
	r.Frame()
	if value != 35 || !r.Focused("Level") || sliderAccess(t, r, "Level").Bounds.W != 12 {
		t.Fatalf("the style change modified the live value or focus: value=%v", value)
	}
	r.Move(x+21.6+22.8, y)
	r.Release(x+21.6+22.8, y)
	if value != 45 || len(commits) != 1 || commits[0].Values[0] != 45 {
		t.Fatalf("drag did not continue using the new thumb size: value=%v commits=%v", value, commits)
	}
	r.Key(0, ui.KeyEnd)
	last := sliderAccess(t, r, "Level").Bounds
	if value != 100 || math.Abs(float64(last.X+last.W-260)) > .1 {
		t.Fatalf("End did not reach the Sera endpoint: value=%v bounds=%+v", value, last)
	}
}

func TestSliderSmallThumbGrabAreaAndSeraImmediateRing(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleMira
	tokens.Background, tokens.Ring = ui.RGB(0, 0, 0), ui.RGB(255, 0, 255)
	value := 50.
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Background(tokens.Background).Padding(20).Children(func() {
			Slider(c, &value, SliderProps{Label: "Level", Step: 1}).Width(240)
		})
	}, 280, 90)
	thumb := sliderAccess(t, r, "Level").Bounds
	x, y := thumb.X+thumb.W/2, thumb.Y+thumb.H/2
	r.ClickAt(x+11, y+11)
	if value != 50 || !r.Focused("Level") {
		t.Fatalf("Mira's enlarged grab area did not focus the thumb without moving it: %v", value)
	}
	tokens.Style = theme.StyleSera
	r.Frame()
	thumb = sliderAccess(t, r, "Level").Bounds
	x, y = thumb.X+thumb.W/2, thumb.Y+thumb.H/2
	r.Move(x, y)
	ring := func() uint8 { return r.Image().RGBAAt(int(x), int(thumb.Y)-1).R }
	if ring() < 70 {
		t.Fatalf("Sera hover ring did not reach full opacity immediately: %d", ring())
	}
	r.Move(1, 1)
	r.Advance(time.Millisecond)
	if ring() != 0 || r.FramePending() {
		t.Fatal("Sera scheduled an exit animation for its color-only transition")
	}
}
