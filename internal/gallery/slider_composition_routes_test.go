package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorSliderCompositionSearchChangeAndPageReturn(t *testing.T) {
	s := New()
	s.Config.NativeMenus, s.Config.ReduceMotion = true, true
	r := ui.NewTester(s.View, 500, 900)
	r.SetDirection(ui.RightToLeft)
	navigate := func(query, page string) {
		t.Helper()
		r.Key(ui.Cmd, ui.KeyK)
		r.Frame()
		r.Key(ui.Cmd, ui.KeyA)
		r.Type(query)
		r.Key(0, ui.KeyEnter)
		r.Frame()
		if s.Page != page || signalField(&s.Command).Peek() {
			t.Fatalf("search %q reached %q", query, s.Page)
		}
	}
	thumb := func() ui.AccessInfo {
		t.Helper()
		a, ok := r.AccessByRole(ui.RoleSlider, "Slider")
		v, _ := r.AccessByRole(ui.RoleRegion, "Forms & controls")
		if !ok || a.Bounds.Y < v.Bounds.Y || a.Bounds.Y+a.Bounds.H > v.Bounds.Y+v.Bounds.H {
			t.Fatal("source Slider search did not reveal its real native thumb")
		}
		return a
	}
	oldSlider := s.Slider
	navigate("Slider", "controls")
	a := thumb()
	if signalField(&s.sliderCompositions.drafts["demo"].values).Peek()[0] != 75 {
		t.Fatal("the source Slider default was lost")
	}
	r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.Frame()
	before, count := signalField(&s.sliderCompositions.drafts["demo"].values).Peek()[0], s.sliderCompositions.drafts["demo"].changes
	r.Key(0, ui.KeyRight)
	r.Frame()
	value := signalField(&s.sliderCompositions.drafts["demo"].values).Peek()[0]
	if value != before-1 || s.sliderCompositions.drafts["demo"].changes != count+1 {
		t.Fatal("the real source Slider failed one RTL keyboard step")
	}
	preset := s.Config
	preset.Style = theme.StyleLuma
	if err := s.ApplyPreset(preset); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if a := thumb(); a.Bounds.W != 24 || a.Bounds.H != 16 || !a.Focused || a.Now != value {
		t.Fatalf("switching to Luma changed the active slider's focus or value: %+v", a)
	}
	navigate("Badge", "content")
	navigate("Slider", "controls")
	if a := thumb(); a.Bounds.W != 24 || signalField(&s.sliderCompositions.recipe).Peek() != "demo" || signalField(&s.sliderCompositions.drafts["demo"].values).Peek()[0] != value || s.sliderCompositions.drafts["demo"].changes != count+1 || signalField(&s.Slider).Peek() != oldSlider.Peek() {
		t.Fatal("Slider page return lost the style or value, or changed the original Volume")
	}
}
