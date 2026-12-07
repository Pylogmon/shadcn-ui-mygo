package motion

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestReducedMotionPresets(t *testing.T) {
	visible := ui.NewSignal(false)
	var thumb ui.Animation
	r := ui.NewTesterWith(func() {
		thumb = Thumb()
		ui.Show(visible, func() {
			ui.Box().Style(s.Width(20), s.Height(20), Popup())
			ui.Box().Style(s.Width(20), s.Height(20), Modal())
			ui.Box().Style(s.Width(20), s.Height(20), Backdrop())
			ui.Box().Style(s.Width(20), s.Height(20), Collapse())
			ui.Box().Style(s.Width(20), s.Height(20), Drawer(Right))
			ui.Box().Style(s.Width(20), s.Height(20), Toast())
		})
	}, 100, 150, ui.TesterOptions{ReduceMotion: true})
	if thumb.Duration >= 0 {
		t.Fatal("thumb animates under reduced motion")
	}
	visible.Set(true)
	r.Frame()
	if r.FrameRequested() {
		t.Fatal("mounted elements animated under reduced motion")
	}
	visible.Set(false)
	r.Frame()
	if r.FrameRequested() {
		t.Fatal("unmounted elements animated under reduced motion")
	}
}

func TestApplyTransitionCancelsRunningColorsWhenReducedMotionChanges(t *testing.T) {
	background := ui.NewSignal(s.RGB(220, 20, 40))
	border := ui.NewSignal(s.RGB(40, 200, 40))
	r := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ApplyTransition(ui.Box().Style(s.Width(60), s.Height(60), s.BorderWidth(4), s.BorderColor(border), s.Background(background)))
		})
	}, 80, 80)
	background.Set(s.RGB(20, 40, 220))
	border.Set(s.RGB(230, 180, 10))
	r.Frame()
	r.Advance(30 * time.Millisecond)
	want := color.RGBA{R: background.Peek().R, G: background.Peek().G, B: background.Peek().B, A: 255}
	if pixel := r.Image().RGBAAt(30, 30); pixel == want || !r.FrameRequested() {
		t.Fatalf("normal color transition did not animate: pixel=%v target=%v pending=%v", pixel, want, r.FrameRequested())
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if pixel := r.Image().RGBAAt(30, 30); pixel != want {
		t.Fatalf("switching reduced motion retained an old background: pixel=%v target=%v", pixel, want)
	}
	if pixel := r.Image().RGBAAt(1, 30); pixel != (color.RGBA{R: border.Peek().R, G: border.Peek().G, B: border.Peek().B, A: 255}) {
		t.Fatalf("switching reduced motion retained an old border: %v", pixel)
	}
	if r.FrameRequested() {
		t.Fatal("reduced motion retained an animation frame")
	}
	background.Set(s.RGB(10, 120, 50))
	r.Frame()
	if pixel := r.Image().RGBAAt(30, 30); pixel != (color.RGBA{R: background.Peek().R, G: background.Peek().G, B: background.Peek().B, A: 255}) || r.FrameRequested() {
		t.Fatalf("reduced motion started another transition: pixel=%v pending=%v", pixel, r.FrameRequested())
	}
	r.SetPreferences(ui.Preferences{})
	background.Set(s.RGB(180, 10, 190))
	r.Frame()
	if pixel := r.Image().RGBAAt(30, 30); pixel == (color.RGBA{R: background.Peek().R, G: background.Peek().G, B: background.Peek().B, A: 255}) || !r.FrameRequested() {
		t.Fatalf("normal animation did not resume: pixel=%v pending=%v", pixel, r.FrameRequested())
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("normal transition did not settle")
	}
}

func TestPresenceActuallyEntersAndExits(t *testing.T) {
	shown := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(shown, func() {
				ui.Box().Key("panel").Style(s.Width(80), s.Height(50), s.Background(s.RGB(10, 10, 10)), Popup())
			})
		})
	}, 100, 100)
	shown.Set(true)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("enter did not schedule animation")
	}
	tt.Advance(200 * time.Millisecond)
	shown.Set(false)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("exit did not schedule animation")
	}
	tt.Advance(200 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("exit never settled")
	}
}
