package control

import (
	"image/color"
	"math"

	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestButtonStylesPaintScopedCornersAndKeepNativeLabels(t *testing.T) {
	background := s.RGB(255, 255, 255)
	primary := s.RGB(30, 90, 180)
	r := ui.NewTester(func() {
		c := ui.Current()
		c.Root().Style(s.Background(background))
		ui.Row().Style(s.Padding(20), s.Gap(10)).Children(func() {
			for _, style := range []theme.ButtonStyle{theme.ButtonMaia, theme.ButtonLyra, theme.ButtonSera} {
				tokens := theme.Light()
				tokens.ButtonStyle, tokens.Primary = style, primary
				theme.Scope(tokens).Key(style).Children(func() {
					Button(string(style), ButtonProps{Size: Icon})
				})
			}
		})
	}, 340, 100)
	for _, tc := range []struct {
		label string
		color s.Color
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
			tokens.Input = s.RGB(120, 140, 180)
			tokens.ButtonStyle = tc.style
			r := ui.NewTesterWith(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Background)).Children(func() {
					Button("", ButtonProps{Size: Icon, Variant: Outline, Label: "Outline"})
				})
			}, 200, 100, ui.TesterOptions{ReduceMotion: true})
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
			r.MoveTo(ui.Point{X: x, Y: y})
			check(tc.hover)
		})
	}
}
