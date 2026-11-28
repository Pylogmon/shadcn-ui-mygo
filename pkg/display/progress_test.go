package display

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestProgressCustomRangeKeepsNativeUnitsAndScalesFill(t *testing.T) {
	value, unknown := -4.0, false
	limits := ProgressRange{Min: -20, Max: 60}
	r := ui.NewTesterWith(func(c *ui.Context) {
		tokens := theme.Light()
		tokens.Primary = ui.RGB(25, 100, 220)
		theme.Scope(c, tokens).Children(func() {
			Progress(c, value, ProgressProps{Range: &limits, Indeterminate: unknown, Label: "Simple"}).Width(200)
			ProgressWith(c, value, ProgressProps{Range: &limits, Indeterminate: unknown, Label: "Compound"}, ProgressSlots{
				Value: ProgressValue,
			}).Root.Width(200)
		})
	}, 250, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	check := func(minimum, maximum, current float64, caption string, width int) {
		t.Helper()
		wantUnknown := math.IsNaN(current)
		if !r.HasText(caption) {
			t.Fatalf("missing caption %q", caption)
		}
		for _, label := range []string{"Simple", "Compound"} {
			info, ok := r.AccessByRole(ui.RoleProgress, label)
			if !ok || info.Min != minimum || info.Max != maximum || info.Value != caption ||
				!wantUnknown && info.Now != current || wantUnknown && !(info.Now < minimum) {
				t.Fatalf("%s did not expose its native range: %+v", label, info)
			}
			if wantUnknown {
				continue
			}
			bounds, pixels := info.Bounds, r.Image()
			fill := color.RGBA{R: 25, G: 100, B: 220, A: 255}
			count := 0
			for x := int(bounds.X); x < int(bounds.X+bounds.W); x++ {
				if pixels.RGBAAt(x, int(bounds.Y+bounds.H/2)) == fill {
					count++
				}
			}
			if count < width-2 || count > width {
				t.Fatalf("%s painted %d DIP, expected %d", label, count, width)
			}
		}
	}
	check(-20, 60, -4, "20%", 40)
	value = -100
	r.Frame()
	check(-20, 60, -20, "0%", 0)
	value = 100
	r.Frame()
	check(-20, 60, 60, "100%", 200)
	unknown = true
	r.Frame()
	check(-20, 60, math.NaN(), "Loading", 0)
	unknown = false
	value = math.Inf(1)
	r.Frame()
	check(-20, 60, math.NaN(), "Loading", 0)
	limits = ProgressRange{Min: -math.MaxFloat64, Max: math.MaxFloat64}
	value = 0
	r.Frame()
	check(-math.MaxFloat64, math.MaxFloat64, 0, "50%", 100)
	limits = ProgressRange{Min: 1, Max: 1}
	value = .3
	r.Frame()
	check(0, 1, .3, "30%", 60)
}

func TestProgressWithTransitionsPaintAndKeepsCurrentNativeRange(t *testing.T) {
	value := .25
	reverse := false
	fill := color.RGBA{R: 25, G: 100, B: 220, A: 255}
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(12).Children(func() {
			parts := ProgressWith(c, value, ProgressProps{Label: "File transfer", Reverse: reverse}, ProgressSlots{
				Label: ProgressLabel, Value: ProgressValue,
			})
			parts.Root.Width(200)
			parts.Indicator.Background(ui.RGB(fill.R, fill.G, fill.B))
		})
	}, 280, 150)
	bar := func(want float64) ui.Rect {
		t.Helper()
		info, ok := r.AccessByRole(ui.RoleProgress, "File transfer")
		if !ok || info.Now != want || info.Focusable || info.Min != 0 || info.Max != 1 || info.Bounds.H != 6 {
			t.Fatalf("native progress data %+v, target value %v", info, want)
		}
		return info.Bounds
	}
	count := func(b ui.Rect) int {
		img := r.Image()
		total := 0
		y := int(b.Y + b.H/2)
		for x := int(b.X); x < int(b.X+b.W); x++ {
			if img.RGBAAt(x, y) == fill {
				total++
			}
		}
		return total
	}
	first := count(bar(.25))
	if first < 48 || first > 50 || !r.HasText("25%") {
		t.Fatalf("initial compound track paint width=%d, labels=%v", first, r.Texts())
	}
	value = .75
	r.Frame()
	b := bar(.75)
	if !r.HasText("75%") || count(b) != first {
		t.Fatal("the numeric caption and native metadata should update ahead of the painted fill")
	}
	r.Advance(65 * time.Millisecond)
	middle := count(b)
	if middle <= first || middle >= 148 {
		t.Fatalf("150ms transition has no intermediate fill: %d", middle)
	}
	r.Advance(100 * time.Millisecond)
	if final := count(b); final < 148 || final > 150 {
		t.Fatalf("the transition did not settle to 75%%: %d", final)
	}
	r.SetDirection(ui.RightToLeft)
	b = bar(.75)
	y := int(b.Y + b.H/2)
	if r.Image().RGBAAt(int(b.X+10), y) == fill || r.Image().RGBAAt(int(b.X+b.W-10), y) != fill {
		t.Fatal("RTL fill did not start at the right")
	}
	reverse = true
	r.Frame()
	if r.Image().RGBAAt(int(b.X+10), y) != fill || r.Image().RGBAAt(int(b.X+b.W-10), y) == fill {
		t.Fatal("reversed RTL fill did not start at the left")
	}

	value = math.NaN()
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	b = bar(-1)
	if got := count(b); got < 58 || got > 60 || !r.HasText("Loading") {
		t.Fatalf("reduced unknown progress has an invalid or missing static segment: %d", got)
	}
	r.Advance(time.Second)
	if r.FramePending() {
		t.Fatal("a reduced-motion progress retained its animation")
	}

	value = .4
	r.Frame()
	b = bar(.4)
	if got := count(b); got < 78 || got > 80 {
		t.Fatalf("reduced-motion determinate progress did not jump to the new value: %d", got)
	}
}
