package control

import (
	"math"

	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestSliderRestylingPreservesCapturedDragAndFocus(t *testing.T) {
	style := ui.NewSignal(theme.StyleLuma)
	value := ui.NewSignal(25.)
	var commits []SliderChange
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			tokens := theme.Light()
			tokens.Style = style.Get()
			return tokens
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			Slider(value, SliderProps{Label: "Level", Step: 1,
				OnValueCommitted: func(change SliderChange) { commits = append(commits, change) },
			}).Style(s.Width(240))
		})
	}, 280, 100, ui.TesterOptions{ReduceMotion: true})
	thumb := sliderAccess(t, r, "Level").Bounds
	x, y := thumb.X+thumb.W/2+10, thumb.Y+thumb.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 21.6, Y: y})
	if value.Get() != 35 || len(commits) != 0 {
		t.Fatalf("Luma thumb did not preserve its grip: value=%v commits=%v", value.Get(), commits)
	}
	style.Set(theme.StyleSera)
	r.Frame()
	if value.Get() != 35 || !r.Focused("Level") || sliderAccess(t, r, "Level").Bounds.W != 12 {
		t.Fatalf("the style change modified the live value or focus: value=%v", value.Get())
	}
	r.MoveTo(ui.Point{X: x + 21.6 + 22.8, Y: y})
	r.Release(ui.Point{X: x + 21.6 + 22.8, Y: y})
	if value.Get() != 45 || len(commits) != 1 || commits[0].Values[0] != 45 {
		t.Fatalf("drag did not continue using the new thumb size: value=%v commits=%v", value.Get(), commits)
	}
	r.Key(0, ui.KeyEnd)
	last := sliderAccess(t, r, "Level").Bounds
	if value.Get() != 100 || math.Abs(float64(last.X+last.W-260)) > .1 {
		t.Fatalf("End did not reach the Sera endpoint: value=%v bounds=%+v", value.Get(), last)
	}
}

func TestSliderSmallThumbGrabAreaAndSeraImmediateRing(t *testing.T) {
	style := ui.NewSignal(theme.StyleMira)
	value := ui.NewSignal(50.)
	r := ui.NewTester(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			tokens := theme.Light()
			tokens.Style = style.Get()
			tokens.Background, tokens.Ring = s.RGB(0, 0, 0), s.RGB(255, 0, 255)
			return tokens
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			Slider(value, SliderProps{Label: "Level", Step: 1}).Style(s.Width(240))
		})
	}, 280, 90)
	thumb := sliderAccess(t, r, "Level").Bounds
	x, y := thumb.X+thumb.W/2, thumb.Y+thumb.H/2
	r.ClickAt(ui.Point{X: x + 11, Y: y + 11})
	if value.Get() != 50 || !r.Focused("Level") {
		t.Fatalf("Mira's enlarged grab area did not focus the thumb without moving it: %v", value.Get())
	}
	style.Set(theme.StyleSera)
	r.Frame()
	thumb = sliderAccess(t, r, "Level").Bounds
	x, y = thumb.X+thumb.W/2, thumb.Y+thumb.H/2
	r.MoveTo(ui.Point{X: x, Y: y})
	ring := func() uint8 { return r.Image().RGBAAt(int(x), int(thumb.Y)-1).R }
	if ring() < 70 {
		t.Fatalf("Sera hover ring did not reach full opacity immediately: %d", ring())
	}
	r.MoveTo(ui.Point{X: 1, Y: 1})
	if ring() != 0 {
		t.Fatalf("Sera painted an exit animation: ring=%d", ring())
	}
	r.Advance(20 * time.Millisecond)
	if r.FrameRequested() {
		t.Fatal("Sera kept requesting frames after the pointer left")
	}
}
