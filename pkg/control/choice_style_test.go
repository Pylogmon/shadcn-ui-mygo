package control

import (
	"encoding/json"
	"image/color"
	"math"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestChoiceStylesMatchFixedCSS(t *testing.T) {
	type ring struct{ Width, Alpha float32 }
	type mark struct {
		Size, Background, DarkBackground float32
		Ring                             ring
		TransparentBorder, Shadow        bool
	}
	type size struct{ Width, Height, ThumbWidth, ThumbHeight float32 }
	type track struct {
		Regular, Small                          size
		BorderWidth, Background, DarkBackground float32
		UncheckedOffset, CheckedAdjustment      float32
		CheckedBorder                           bool
		UncheckedBorderAlpha                    float32
		Corner                                  string
		Ring                                    ring
		TrackShadow, ThumbShadow                bool
	}
	type metrics struct {
		SourceSHA256                                     string
		Checkbox, Radio                                  mark
		CheckboxRadius, RadioGap, RadioDot, DarkRadioDot float32
		RadioCorner                                      string
		RadioForeground                                  bool
		SwitchTrack                                      track
	}
	data, err := os.ReadFile("testdata/shadcn-choice/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(styles) != len(fixture) {
		t.Fatal("choice style inventory differs from fixed CSS")
	}
	corner := func(c choiceCorner) string {
		return [...]string{"full", "2xl", "none"}[c]
	}
	markMetrics := func(m choiceMarkStyle) mark {
		return mark{m.size, m.background, m.darkBackground, ring{m.ring.width, m.ring.alpha}, m.transparentBorder, m.shadow}
	}
	sizeMetrics := func(s switchSizeMetrics) size { return size{s.width, s.height, s.thumbWidth, s.thumbHeight} }
	for _, profile := range styles {
		t.Run(string(profile), func(t *testing.T) {
			want, s := fixture[profile], choiceStyleOf(profile)
			sw := s.switchTrack
			got := metrics{
				SourceSHA256: want.SourceSHA256,
				Checkbox:     markMetrics(s.checkbox), Radio: markMetrics(s.radio), CheckboxRadius: s.checkboxRadius,
				RadioCorner: corner(s.radioCorner), RadioGap: s.radioGap, RadioDot: s.radioDot,
				DarkRadioDot: s.darkRadioDot, RadioForeground: s.radioForeground,
				SwitchTrack: track{
					Regular: sizeMetrics(sw.regular), Small: sizeMetrics(sw.small),
					BorderWidth: sw.borderWidth, Background: sw.background, DarkBackground: sw.darkBackground,
					UncheckedOffset: sw.uncheckedOffset, CheckedAdjustment: sw.checkedAdjustment,
					CheckedBorder: sw.checkedBorder, UncheckedBorderAlpha: sw.uncheckedBorderAlpha,
					Corner: corner(sw.corner), Ring: ring{sw.ring.width, sw.ring.alpha},
					TrackShadow: sw.trackShadow, ThumbShadow: sw.thumbShadow,
				},
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v\nfixed CSS=%+v", got, want)
			}

			tokens := theme.Light()
			tokens.Style = profile
			value := "one"
			r := ui.NewTester(func(c *ui.Context) {
				theme.Scope(c, tokens).Gap(8).Children(func() {
					Checkbox(c, nil, "", CheckboxProps{}).Label("Check")
					Radio(c, &value, "one", "", false).Label("Radio")
					Switch(c, nil, SwitchProps{}).Label("Default")
					Switch(c, nil, SwitchProps{Size: Small}).Label("Compact")
					RadioGroup(c, &value, RadioGroupProps{Options: []Option{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}}})
				})
			}, 280, 240)
			for _, sample := range []struct {
				role   ui.Role
				label  string
				width  float32
				height float32
			}{
				{ui.RoleCheckBox, "Check", want.Checkbox.Size, want.Checkbox.Size},
				{ui.RoleRadio, "Radio", want.Radio.Size, want.Radio.Size},
				{ui.RoleSwitch, "Default", want.SwitchTrack.Regular.Width, want.SwitchTrack.Regular.Height},
				{ui.RoleSwitch, "Compact", want.SwitchTrack.Small.Width, want.SwitchTrack.Small.Height},
			} {
				box := choiceAccess(t, r, sample.role, sample.label).Bounds
				if box.W != sample.width || math.Abs(float64(box.H-sample.height)) > .01 {
					t.Errorf("%s bounds=%+v, want %.1f×%.1f", sample.label, box, sample.width, sample.height)
				}
			}
			first := choiceAccess(t, r, ui.RoleRadio, "One").Bounds
			second := choiceAccess(t, r, ui.RoleRadio, "Two").Bounds
			if gap := second.Y - (first.Y + first.H); math.Abs(float64(gap-want.RadioGap)) > .01 {
				t.Errorf("radio group gap %.2f, want %.2f", gap, want.RadioGap)
			}
		})
	}
}

func TestChoiceStyleChangeKeepsSwitchFocusAndFitsThumb(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleLuma
	tokens.Background = ui.RGB(255, 255, 255)
	tokens.Primary = ui.RGB(24, 69, 134)
	on, calls := false, 0
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Background(ui.RGB(222, 224, 228)).Children(func() {
			Switch(c, &on, SwitchProps{OnCheckedChange: func(bool) { calls++ }}).Label("Power")
		})
	}, 180, 100)
	checkThumb := func(bounds ui.Rect, from, to int) {
		t.Helper()
		img := r.Image()
		for x := 1; x < int(bounds.W)-1; x++ {
			pixel := img.RGBAAt(int(bounds.X)+x, int(bounds.Y+bounds.H/2))
			white := pixel == (color.RGBA{255, 255, 255, 255})
			if x >= from+1 && x < to-1 && !white || (x < from-1 || x > to) && white {
				t.Fatalf("thumb pixels exceed expected range %d..%d at x=%d: %v", from, to, x, pixel)
			}
		}
	}
	checkThumb(choiceAccess(t, r, ui.RoleSwitch, "Power").Bounds, 2, 26)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeySpace)
	r.Advance(35 * time.Millisecond)
	if !on || calls != 1 || !r.FramePending() {
		t.Fatal("Luma did not start animating the real switch")
	}
	tokens.Style = theme.StyleSera
	r.Frame()
	if !r.Focused("Power") || !choiceAccess(t, r, ui.RoleSwitch, "Power").Checked || calls != 1 {
		t.Fatal("style change disturbed native switch focus or checked state")
	}
	checkThumb(choiceAccess(t, r, ui.RoleSwitch, "Power").Bounds, 17, 31)
	r.SetDirection(ui.RightToLeft)
	checkThumb(choiceAccess(t, r, ui.RoleSwitch, "Power").Bounds, 2, 16)
	r.Advance(time.Second)
	if r.FramePending() {
		t.Fatal("switch animation did not settle in the new geometry")
	}
}

func TestChoiceSeraSelectedRadioUsesForegroundWithoutFill(t *testing.T) {
	tokens := theme.Dark()
	tokens.Style = theme.StyleSera
	tokens.Background = ui.RGB(19, 22, 28)
	tokens.Foreground = ui.RGB(226, 225, 220)
	tokens.Primary = ui.RGB(100, 137, 222)
	selected := "one"
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(12).Background(tokens.Background).Children(func() {
			Radio(c, &selected, "one", "", false).Label("One")
		})
	}, 100, 70)
	info := choiceAccess(t, r, ui.RoleRadio, "One")
	if !info.Checked {
		t.Fatal("native radio lost its selected state")
	}
	x, y := int(info.Bounds.X), int(info.Bounds.Y+info.Bounds.H/2)
	img := r.Image()
	for offset, want := range map[int]color.RGBA{
		2: {19, 22, 28, 255},
		9: {226, 225, 220, 255},
	} {
		if got := img.RGBAAt(x+offset, y); got != want {
			t.Errorf("selected Sera radio pixel at x=%d is %v, want %v", offset, got, want)
		}
	}
}
