package display

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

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
