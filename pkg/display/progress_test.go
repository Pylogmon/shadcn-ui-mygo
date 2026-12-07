package display

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestProgressExposesStatusAndIndependentValueRenderers(t *testing.T) {
	value := ui.NewSignal(35.5)
	var current func() ProgressReading
	var captionReading ProgressReading
	var described []ProgressReading
	props := ui.NewSignalFunc(ProgressProps{
		Label: "Backup", Range: &ProgressRange{Min: 10, Max: 110},
		Locale: "de-DE", Format: &i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2},
		DescribeValue: func(reading ProgressReading) string {
			described = append(described, reading)
			switch reading.Status {
			case ProgressComplete:
				return "Backup finished"
			case ProgressIndeterminate:
				return "Backup waiting"
			default:
				return fmt.Sprintf("Copied %s units", reading.Caption)
			}
		},
	}, nil)
	r := displayTester(func() {
		ProgressWithFrom(value, props.Get, ProgressSlots{})
		parts := ProgressWithFrom(value, props.Get, ProgressSlots{
			Label: ProgressLabel,
			Value: func(_ string) ui.Element { return ProgressValue("Fallback visual") },
			ValueContent: func(reading ProgressReading) ui.Element {
				captionReading = reading
				return ProgressValue("Status " + reading.Caption)
			},
		})
		current = parts.Reading
	})
	check := func(want ProgressReading, spoken string) {
		t.Helper()
		if current() != want || captionReading != want || !r.HasText("Status "+want.Caption) || r.HasText("Fallback visual") {
			t.Fatalf("reading=%+v value slot=%+v labels=%v, want=%+v", current(), captionReading, r.Texts(), want)
		}
		count := 0
		for _, info := range r.AccessAll() {
			if info.Name == "Status "+want.Caption {
				t.Fatal("visual value was also exposed as a separate accessible label")
			}
			if info.Role == ui.RoleProgress && info.Name == "Backup" {
				count++
				if info.Value != spoken || info.Min != want.Min || info.Max != want.Max ||
					want.Status == ProgressIndeterminate && !(info.Now < info.Min) ||
					want.Status != ProgressIndeterminate && info.Now != want.Value {
					t.Fatalf("native progress data %+v, want %+v spoken as %q", info, want, spoken)
				}
			}
		}
		if count != 2 {
			t.Fatalf("expected two native progress bars, found %d", count)
		}
	}
	check(ProgressReading{Status: ProgressRunning, Min: 10, Max: 110, Value: 35.5, Caption: "35,50"}, "Copied 35,50 units")
	if len(described) < 2 || described[len(described)-1] != current() {
		t.Fatalf("description callback did not receive the accepted reading: %v", described)
	}
	value.Set(180)
	r.Frame()
	complete := ProgressReading{Status: ProgressComplete, Min: 10, Max: 110, Value: 110, Caption: "110,00"}
	check(complete, "Backup finished")
	describedBefore := len(described)
	props.Update(func(p ProgressProps) ProgressProps { p.ValueText = "Ready to open"; return p })
	r.Frame()
	check(complete, "Ready to open")
	if len(described) != describedBefore {
		t.Fatal("explicit spoken text still evaluated the description")
	}
	props.Update(func(p ProgressProps) ProgressProps { p.ValueText = ""; return p })
	value.Set(math.NaN())
	r.Frame()
	check(ProgressReading{Status: ProgressIndeterminate, Min: 10, Max: 110, Value: 10, Caption: "Loading"}, "Backup waiting")
	value.Set(-100)
	props.Update(func(p ProgressProps) ProgressProps {
		p.DescribeValue = func(ProgressReading) string { return "" }
		return p
	})
	r.Frame()
	check(ProgressReading{Status: ProgressRunning, Min: 10, Max: 110, Value: 10, Caption: "10,00"}, "10,00")
}

func TestProgressFormatsTheVisibleValueSeparatelyFromSpokenText(t *testing.T) {
	value := 1250.5
	props := ui.NewSignalFunc(ProgressProps{
		Label: "Backup", ValueText: "Copying files",
		Range:  &ProgressRange{Max: 5002},
		Format: &i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2},
	}, nil)
	r := displayTester(func() {
		ProgressWithFrom(value, props.Get, ProgressSlots{})
		ProgressWithFrom(value, props.Get, ProgressSlots{Value: ProgressValue})
	})
	check := func(caption, spoken string) {
		t.Helper()
		if !r.HasText(caption) {
			t.Fatalf("missing visible caption %q in %q", caption, r.Texts())
		}
		count := 0
		for _, info := range r.AccessAll() {
			if info.Role == ui.RoleProgress && info.Name == "Backup" {
				count++
				if info.Value != spoken {
					t.Fatalf("accessibility value %q, expected %q", info.Value, spoken)
				}
			}
		}
		if count != 2 {
			t.Fatalf("expected two native progress bars, found %d", count)
		}
	}
	r.SetRegion(i18n.Region{Locale: "de-DE"})
	check("1.250,50", "Copying files")
	props.Update(func(p ProgressProps) ProgressProps { p.Locale, p.ValueText = "en-US", ""; return p })
	r.Frame()
	check("1,250.50", "1,250.50")
	props.Update(func(p ProgressProps) ProgressProps { p.Locale, p.Format = "tr-TR", nil; return p })
	r.Frame()
	check("%25", "%25")
	props.Update(func(p ProgressProps) ProgressProps { p.ValueText, p.Indeterminate = "Preparing backup", true; return p })
	r.Frame()
	check("Preparing backup", "Preparing backup")
}

func TestProgressCustomRangeKeepsNativeUnitsAndScalesFill(t *testing.T) {
	value, unknown := ui.NewSignal(-4.0), ui.NewSignal(false)
	limits := ui.NewSignal(ProgressRange{Min: -20, Max: 60})
	props := func(label string) func() ProgressProps {
		return func() ProgressProps {
			rangeValue := limits.Get()
			return ProgressProps{Range: &rangeValue, Indeterminate: unknown.Get(), Label: label}
		}
	}
	r := ui.NewTesterWith(func() {
		tokens := theme.Light()
		tokens.Primary = s.RGB(25, 100, 220)
		theme.Scope(tokens).Children(func() {
			ProgressWithFrom(value, props("Simple"), ProgressSlots{}).Track.Style(s.Width(200))
			ProgressWithFrom(value, props("Compound"), ProgressSlots{
				Value: ProgressValue,
			}).Root.Style(s.Width(200))
		})
	}, 250, 100, ui.TesterOptions{ReduceMotion: true})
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
	value.Set(-100)
	r.Frame()
	check(-20, 60, -20, "0%", 0)
	value.Set(100)
	r.Frame()
	check(-20, 60, 60, "100%", 200)
	unknown.Set(true)
	r.Frame()
	check(-20, 60, math.NaN(), "Loading", 0)
	unknown.Set(false)
	value.Set(math.Inf(1))
	r.Frame()
	check(-20, 60, math.NaN(), "Loading", 0)
	limits.Set(ProgressRange{Min: -math.MaxFloat64, Max: math.MaxFloat64})
	value.Set(0)
	r.Frame()
	check(-math.MaxFloat64, math.MaxFloat64, 0, "50%", 100)
	limits.Set(ProgressRange{Min: 1, Max: 1})
	value.Set(.3)
	r.Frame()
	check(0, 1, .3, "30%", 60)
}

func TestProgressWithTransitionsPaintAndKeepsCurrentNativeRange(t *testing.T) {
	value, reverse := ui.NewSignal(.25), ui.NewSignal(false)
	fill := color.RGBA{R: 25, G: 100, B: 220, A: 255}
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			parts := ProgressWithFrom(value, func() ProgressProps { return ProgressProps{Label: "File transfer", Reverse: reverse.Get()} }, ProgressSlots{
				Label: ProgressLabel, Value: ProgressValue,
			})
			parts.Root.Style(s.Width(200))
			parts.Indicator.Style(s.Background(s.RGB(fill.R, fill.G, fill.B)))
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
	value.Set(.75)
	r.Frame()
	b := bar(.75)
	early := count(b)
	if !r.HasText("75%") || early < first || early > first+12 {
		t.Fatalf("first transition frame shows %d vs %d px before the value changed, captions=%v", early, first, r.Texts())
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
	reverse.Set(true)
	r.Frame()
	if r.Image().RGBAAt(int(b.X+10), y) != fill || r.Image().RGBAAt(int(b.X+b.W-10), y) == fill {
		t.Fatal("reversed RTL fill did not start at the left")
	}

	value.Set(math.NaN())
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	b = bar(-1)
	if got := count(b); got < 58 || got > 60 || !r.HasText("Loading") {
		t.Fatalf("reduced unknown progress has an invalid or missing static segment: %d", got)
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("a reduced-motion progress retained its animation")
	}

	value.Set(.4)
	r.Frame()
	b = bar(.4)
	if got := count(b); got < 78 || got > 80 {
		t.Fatalf("reduced-motion determinate progress did not jump to the new value: %d", got)
	}
}
