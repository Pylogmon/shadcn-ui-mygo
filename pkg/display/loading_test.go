package display

import (
	"bytes"
	"math"
	"os"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestSpinnerInheritsCurrentColor(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(s.RGB(255, 255, 255)), s.TextColor(s.RGB(220, 20, 40))).Children(func() { Spinner().Label("Working") })
	}, 100, 100)
	box, ok := r.Find("Working")
	if !ok {
		t.Fatal("missing spinner")
	}
	colored := 0
	im := r.Image()
	for y := int(box.Y); y < int(box.Y+box.H); y++ {
		for x := int(box.X); x < int(box.X+box.W); x++ {
			p := im.RGBAAt(x, y)
			if int(p.R) > int(p.G)+40 && int(p.R) > int(p.B)+40 {
				colored++
			}
		}
	}
	if colored < 10 {
		t.Fatal("spinner did not use its parent's current text color")
	}
}

func TestSpinnerReducedMotionPixelsStayStillOnUnrelatedFrames(t *testing.T) {
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(theme.TokensOf().Background)).Children(func() { Spinner() })
	}, 100, 100, ui.TesterOptions{ReduceMotion: true})
	before := append([]byte(nil), r.Image().Pix...)
	r.Advance(325 * time.Millisecond)
	if !bytes.Equal(before, r.Image().Pix) || r.FrameRequested() {
		t.Fatal("reduced-motion spinner changed pixels or requested another frame")
	}
}

func TestSkeletonUsesVegaRadiusAndPulseCurve(t *testing.T) {
	tokens := theme.Light()
	tokens.Radius = 16
	tokens.Background, tokens.Muted = s.RGB(255, 255, 255), s.RGB(10, 10, 220)
	view := func(reference bool, opacity float32) func() {
		return func() {
			theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					if reference {
						ui.Box().Style(s.Width(80), s.Height(40), s.Radius(12.8), s.Background(tokens.Muted), s.Opacity(opacity))
					} else {
						Skeleton(SkeletonProps{Width: 80, Height: 40})
					}
				})
			})
		}
	}
	r := ui.NewTester(view(false, 0), 130, 100)
	reference := ui.NewTester(view(true, 1), 130, 100)
	if !bytes.Equal(r.Image().Pix, reference.Image().Pix) {
		t.Fatal("skeleton radius did not use pinned CSS calc(radius * .8)")
	}
	r.Advance(234 * time.Millisecond)
	// CSS pulse has opacity .5 at 50%, using cubic-bezier(.4,0,.6,1).
	// At 250ms/2s the first half is .25, whose eased progress is .135307.
	reference = ui.NewTester(view(true, .9323464), 130, 100)
	actual, want := r.Image().RGBAAt(60, 40), reference.Image().RGBAAt(60, 40)
	if actual != want {
		t.Fatalf("pulse did not follow the source easing: pixel=%v reference=%v", actual, want)
	}
}

func TestSkeletonInstantFramesRemainStatic(t *testing.T) {
	r := ui.NewTester(func() {
		c := ui.Current()
		theme.Apply()
		c.DisableAnimations()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.TokensOf().Background)).Children(func() { Skeleton(SkeletonProps{Width: 80, Height: 40}) })
	}, 130, 100)
	before := append([]byte(nil), r.Image().Pix...)
	r.Advance(750 * time.Millisecond)
	if !bytes.Equal(before, r.Image().Pix) || r.FrameRequested() {
		t.Fatal("instant skeleton changed pixels or kept an animation alive")
	}
}

func TestSpinnerMatchesPinnedSVGAndOneSecondLinearRotation(t *testing.T) {
	t.Run("default Loader2", func(t *testing.T) {
		checkSpinnerPinnedSVG(t, "loader-circle.svg", 250*time.Millisecond, false)
	})
	t.Run("custom Loader", func(t *testing.T) {
		checkSpinnerPinnedSVG(t, "loader.svg", 100*time.Millisecond, true)
	})
}

func checkSpinnerPinnedSVG(t *testing.T, sourceName string, elapsed time.Duration, custom bool) {
	t.Helper()
	source, err := os.ReadFile("../../internal/indicator/" + sourceName)
	if err != nil {
		t.Fatal(err)
	}
	icon := ui.MustParseSVG(source)
	var spinnerIcon *ui.SVG
	if custom {
		spinnerIcon = icon
	}
	view := func(reference bool, degrees float32) func() {
		return func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.TextColor(s.RGB(40, 80, 220)), s.Background(s.RGB(255, 255, 255))).Children(func() {
				if reference {
					ui.Icon(icon).Style(s.Width(24), s.Height(24), s.AlignSelf(s.Start), s.Rotate(degrees))
				} else {
					Spinner(SpinnerProps{Size: 24, Icon: spinnerIcon, Label: "Processing", Description: "Loading your workspace"})
				}
			})
		}
	}
	r := ui.NewTester(view(false, 0), 100, 100)
	initial := append([]byte(nil), r.Image().Pix...)
	angleAfterElapsed := float32(elapsed) / float32(time.Second) * 360
	for _, angle := range []float32{0, angleAfterElapsed} {
		if angle != 0 {
			r.Advance(elapsed - 16*time.Millisecond)
		}
		reference := ui.NewTester(view(true, angle), 100, 100)
		if !bytes.Equal(r.Image().Pix, reference.Image().Pix) {
			t.Fatalf("loading glyph/rotation differs from pinned SVG at %g degrees", angle)
		}
	}
	if bytes.Equal(initial, r.Image().Pix) {
		t.Fatal("intermediate rotation did not change the glyph pixels")
	}
	progress, ok := r.AccessByRole(ui.RoleProgress, "Processing")
	if !ok || progress.Now >= progress.Min || progress.Bounds.W != 24 || progress.Bounds.H != 24 || progress.Description != "Loading your workspace" {
		t.Fatalf("native unknown-progress semantics/size=%+v", progress)
	}
	r.Advance(time.Second - elapsed - 16*time.Millisecond)
	if !bytes.Equal(initial, r.Image().Pix) || !r.FrameRequested() {
		t.Fatal("spinner did not complete one linear turn in one second")
	}
}

func TestLoadingChangesPreferencesStaticAndUnmountWithoutIdle(t *testing.T) {
	show, static := ui.NewSignal(true), ui.NewSignal(false)
	reduced := false
	view := func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(theme.TokensOf().Background), s.Gap(16)).Children(func() {
			ui.Show(show.Get, func() {
				Spinner(SpinnerProps{StaticSource: static.Get})
				Skeleton(SkeletonProps{StaticSource: static.Get, Width: 80, Height: 40})
			})
		})
	}
	r := ui.NewTester(view, 150, 150)
	r.Advance(300 * time.Millisecond)
	if !r.FrameRequested() {
		t.Fatal("visible loading primitives did not animate")
	}
	for _, mode := range []string{"reduced", "static"} {
		if mode == "reduced" {
			reduced = true
			r.SetPreferences(ui.Preferences{ReduceMotion: reduced})
		} else {
			static.Set(true)
			r.SetPreferences(ui.Preferences{})
		}
		reference := ui.NewTesterWith(view, 150, 150, ui.TesterOptions{ReduceMotion: reduced})
		if !bytes.Equal(r.Image().Pix, reference.Image().Pix) || r.FrameRequested() {
			t.Fatalf("%s did not cancel the running primitives to their static rendering", mode)
		}
		frozen := append([]byte(nil), r.Image().Pix...)
		r.Advance(800 * time.Millisecond)
		if !bytes.Equal(frozen, r.Image().Pix) || r.FrameRequested() {
			t.Fatalf("%s changed pixels on unrelated frames", mode)
		}
		reduced = false
	}
	static.Set(false)
	r.Frame()
	if !r.FrameRequested() {
		t.Fatal("normal loading motion did not resume")
	}
	show.Set(false)
	r.Frame()
	r.Advance(3 * time.Second)
	if r.FrameRequested() {
		t.Fatal("removed loading primitives kept an animation alive")
	}
}

func TestLoadingFluentStylesDecorativeAndFiniteDimensions(t *testing.T) {
	for _, size := range []float32{-1, float32(math.NaN()), float32(math.Inf(1))} {
		r := ui.NewTesterWith(func() {
			theme.Apply()
			ui.Column().Style(s.Width(200), s.Gap(12)).Children(func() {
				Spinner(SpinnerProps{Size: size, Label: "Indicator"})
				Skeleton(SkeletonProps{Width: size, Height: size}).Label("Placeholder")
			})
		}, 250, 150, ui.TesterOptions{ReduceMotion: true})
		spinner, ok := r.AccessByRole(ui.RoleProgress, "Indicator")
		placeholder, exists := r.Find("Placeholder")
		if !ok || !exists || !spinner.Invalid || spinner.Bounds.W != 16 || spinner.Bounds.H != 16 || placeholder.W != 200 || placeholder.H != 16 {
			t.Fatalf("invalid dimensions escaped to layout: spinner=%+v skeleton=%+v", spinner, placeholder)
		}
	}
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(200), s.Gap(12)).Children(func() {
			Spinner(SpinnerProps{Decorative: true}).Style(s.Width(32), s.Height(32), s.TextColor(s.RGB(20, 80, 220))).Label("Decorative visual")
			Skeleton(SkeletonProps{}).Style(s.Width(s.Percent(75))).Label("Three quarters")
			Skeleton(SkeletonProps{Circle: true, Height: 40}).Label("Avatar placeholder")
			ui.Button("Continue")
		})
	}, 250, 200, ui.TesterOptions{ReduceMotion: true})
	if _, exposed := r.AccessByRole(ui.RoleProgress, "Decorative visual"); exposed {
		t.Fatal("decorative spinner exposed a duplicate progress announcement")
	}
	visual, ok := r.Find("Decorative visual")
	threeQuarters, _ := r.Find("Three quarters")
	circle, _ := r.Find("Avatar placeholder")
	if !ok || visual.W != 32 || visual.H != 32 || threeQuarters.W != 150 || circle.W != 40 || circle.H != 40 {
		t.Fatalf("fluent/circle dimensions: spinner=%+v width=%+v circle=%+v", visual, threeQuarters, circle)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Continue") {
		t.Fatal("loading visuals inserted keyboard stops")
	}
}
