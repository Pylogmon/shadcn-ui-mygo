package control

import (
	"encoding/json"
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestButtonStylesMatchFixedCSS(t *testing.T) {
	data, err := os.ReadFile("testdata/shadcn-button-styles/metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[theme.ButtonStyle]struct {
		SourceSHA256         string
		RingWidth, RingAlpha float32
		Sizes                map[string]struct{ Height, Padding, Leading, Gap, Icon, RadiusAt20 float32 }
	}
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	styles := theme.ButtonStyles()
	if len(want) != len(styles) || len(buttonStyleProfiles) != len(styles) {
		t.Fatal("public profiles and fixed CSS inventory differ")
	}
	sizeNames := [...]string{"default", "sm", "lg", "icon", "xs", "icon-xs", "icon-sm", "icon-lg"}
	for _, style := range styles {
		t.Run(string(style), func(t *testing.T) {
			fixture := want[style]
			profile := buttonStyleProfiles[style]
			if len(fixture.SourceSHA256) != 64 || len(fixture.Sizes) != len(sizeNames) || profile.ringWidth != fixture.RingWidth || profile.ringAlpha != fixture.RingAlpha {
				t.Fatalf("style profile or source record differs: %+v", fixture)
			}
			tokens := theme.Light()
			tokens.ButtonStyle = style
			r := ui.NewTester(func(c *ui.Context) {
				theme.Scope(c, tokens).Column().Children(func() {
					for i, name := range sizeNames {
						Button(c.Key(name), "", ButtonProps{Size: Size(i), Label: name})
					}
				})
			}, 320, 400)
			for i, name := range sizeNames {
				want := fixture.Sizes[name]
				metric := profile.size(Size(i))
				radius := metric.radiusScale * 20
				if metric.radiusMax > 0 {
					radius = min(radius, metric.radiusMax)
				}
				if metric.height != want.Height || metric.icon != want.Icon || math.Abs(float64(radius-want.RadiusAt20)) > .001 {
					t.Errorf("%s height, icon or radius differ: %+v != %+v", name, metric, want)
				}
				if want.Padding > 0 && (metric.padding != want.Padding || metric.leading != want.Leading || metric.gap != want.Gap) {
					t.Errorf("%s padding, leading icon inset or gap differs: %+v != %+v", name, metric, want)
				}
				if a, ok := r.AccessByRole(ui.RoleButton, name); !ok || math.Abs(float64(a.Bounds.H-want.Height)) > .01 {
					t.Errorf("%s native button height=%v want=%v", name, a.Bounds.H, want.Height)
				}
			}
		})
	}
}

func TestButtonStylesPaintScopedCornersAndKeepNativeLabels(t *testing.T) {
	background := ui.RGB(255, 255, 255)
	primary := ui.RGB(30, 90, 180)
	r := ui.NewTester(func(c *ui.Context) {
		c.Root().Background(background)
		ui.Row(c).Padding(20).Gap(10).Children(func() {
			for _, style := range []theme.ButtonStyle{theme.ButtonMaia, theme.ButtonLyra, theme.ButtonSera} {
				tokens := theme.Light()
				tokens.ButtonStyle, tokens.Primary = style, primary
				theme.Scope(c.Key(style), tokens).Children(func() {
					Button(c, string(style), ButtonProps{Size: Icon})
				})
			}
		})
	}, 340, 100)
	for _, tc := range []struct {
		label string
		color ui.Color
	}{{"maia", background}, {"lyra", primary}, {"sera", primary}} {
		b, ok := r.AccessByRole(ui.RoleButton, tc.label)
		if !ok {
			t.Fatalf("missing native label %q", tc.label)
		}
		want := color.RGBA{R: tc.color.R, G: tc.color.G, B: tc.color.B, A: 255}
		if got := r.Image().RGBAAt(int(b.Bounds.X)+2, int(b.Bounds.Y)+2); got != want {
			t.Errorf("%s corner=%v want=%v", tc.label, got, want)
		}
	}
	if !r.HasText("SERA") {
		t.Fatal("Sera did not paint the uppercase caption")
	}
}

func TestButtonStylesPaintDarkOutlineHover(t *testing.T) {
	for _, tc := range []struct {
		style        theme.ButtonStyle
		quiet, hover float32
	}{
		{theme.ButtonVega, .3, .5}, {theme.ButtonNova, .3, .5},
		{theme.ButtonMaia, .3, .5}, {theme.ButtonLyra, .3, .5},
		{theme.ButtonMira, .3, .5}, {theme.ButtonLuma, 0, .3},
		{theme.ButtonRhea, 0, .3}, {theme.ButtonSera, 0, .3},
	} {
		t.Run(string(tc.style), func(t *testing.T) {
			tokens := theme.Dark()
			tokens.Input = ui.RGB(120, 140, 180)
			tokens.ButtonStyle = tc.style
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(20).Background(tokens.Background).Children(func() {
					Button(c, "", ButtonProps{Size: Icon, Variant: Outline, Label: "Outline"})
				})
			}, 200, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			a, ok := r.AccessByRole(ui.RoleButton, "Outline")
			if !ok {
				t.Fatal("missing native Outline button")
			}
			x, y := a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2
			check := func(alpha float32) {
				t.Helper()
				want := theme.Composite(tokens.Input.Alpha(alpha), tokens.Background)
				got := r.Image().RGBAAt(int(x), int(y))
				if math.Abs(float64(int(got.R)-int(want.R))) > 1 || math.Abs(float64(int(got.G)-int(want.G))) > 1 || math.Abs(float64(int(got.B)-int(want.B))) > 1 {
					t.Fatalf("outline alpha %f: pixel=%v want=%v", alpha, got, want)
				}
			}
			check(tc.quiet)
			r.Move(x, y)
			check(tc.hover)
		})
	}
}
