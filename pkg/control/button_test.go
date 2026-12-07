package control

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestButtonSoftColorsAndInteraction(t *testing.T) {
	icon := ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="currentColor"><path d="M0 0h16v16H0z"/></svg>`))
	for _, dark := range []bool{false, true} {
		tokens := theme.Preset("blue", dark)
		for _, tc := range []struct {
			name  string
			color *s.Color
		}{
			{name: "theme"},
			{name: "green", color: new(s.RGB(20, 160, 80))},
			{name: "destructive", color: &tokens.Destructive},
			{name: "black", color: new(s.RGB(0, 0, 0))},
			{name: "transparent", color: new(s.Transparent)},
			{name: "translucent", color: new(s.RGBA(120, 40, 220, .5))},
		} {
			t.Run(fmt.Sprintf("dark=%v/%s", dark, tc.name), func(t *testing.T) {
				accent, invalid := ui.NewSignal(tc.color), ui.NewSignal(false)
				p := ButtonProps{Variant: Soft, ColorSource: accent.Get, InvalidSource: invalid.Get, Size: Icon, Icon: icon, Label: "Soft action"}
				calls := 0
				r := ui.NewTesterWith(func() {
					theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12), s.Background(tokens.Background)).Children(func() {
						Button("", p).OnClick(func() {
							calls++
						})
					})
				}, 180, 100, ui.TesterOptions{ReduceMotion: true})
				a, ok := r.AccessByRole(ui.RoleButton, p.Label)
				if !ok {
					t.Fatal("missing native Soft button")
				}
				box := a.Bounds
				x, y := box.X+box.W/2, box.Y+box.H/2
				base := color.RGBA{R: tokens.Background.R, G: tokens.Background.G, B: tokens.Background.B, A: 255}
				// Source-over on the opaque page also checks that custom alpha is retained.
				blend := func(bg color.RGBA, fg s.Color) color.RGBA {
					a := float32(fg.A) / 255
					channel := func(b, f uint8) uint8 { return uint8(float32(b)*(1-a) + float32(f)*a + .5) }
					return color.RGBA{R: channel(bg.R, fg.R), G: channel(bg.G, fg.G), B: channel(bg.B, fg.B), A: 255}
				}
				pixel := func(name string, x, y float32, want color.RGBA) {
					t.Helper()
					got := r.Image().RGBAAt(int(x), int(y))
					near := func(a, b uint8) bool { return int(a)-int(b) >= -1 && int(a)-int(b) <= 1 }
					if !near(got.R, want.R) || !near(got.G, want.G) || !near(got.B, want.B) || got.A != want.A {
						t.Fatalf("%s pixel=%v want %v", name, got, want)
					}
				}
				chosen := tokens.Primary
				if accent.Peek() != nil {
					chosen = *accent.Peek()
				}
				quietAlpha, activeAlpha, focusAlpha := float32(.1), float32(.2), float32(.2)
				if dark {
					quietAlpha, activeAlpha, focusAlpha = .2, .3, .4
				}
				quiet := blend(base, chosen.Alpha(quietAlpha))
				pixel("quiet fill", x, box.Y+4, quiet)
				iconPixel := r.Image().RGBAAt(int(x), int(y))
				if theme.Contrast(s.RGB(iconPixel.R, iconPixel.G, iconPixel.B), s.RGB(quiet.R, quiet.G, quiet.B)) < 4.5 {
					t.Fatal("unreadable inherited icon")
				}
				r.MoveTo(ui.Point{X: x, Y: y})
				pixel("hover fill", x, box.Y+4, blend(base, chosen.Alpha(activeAlpha)))
				r.Press(ui.Point{X: x, Y: y}, 0)
				pixel("pressed fill", x, box.Y+4, blend(base, chosen.Alpha(activeAlpha)))
				r.Release(ui.Point{X: x, Y: y})
				r.MoveTo(ui.Point{X: 170, Y: 90})
				r.Key(0, ui.KeyTab)
				if !r.Focused(p.Label) {
					t.Fatal("Soft action lost keyboard focus")
				}
				pixel("custom focus ring", x, box.Y-2, blend(base, chosen.Alpha(focusAlpha)))
				r.Key(0, ui.KeyEnter)
				if calls != 2 {
					t.Fatalf("pointer and keyboard activations=%d want 2", calls)
				}
				invalid.Set(true)
				r.Frame()
				invalidRing := r.Image().RGBAAt(int(x), int(box.Y-2))
				if invalidRing.R <= invalidRing.G || invalidRing.R <= invalidRing.B {
					t.Fatalf("invalid state did not retain the theme danger color: %v", invalidRing)
				}
				a, _ = r.AccessByRole(ui.RoleButton, p.Label)
				if !a.Invalid {
					t.Fatal("Soft action lost invalid semantics")
				}
				invalid.Set(false)
				accent.Set(new(s.RGB(40, 180, 210)))
				r.Frame()
				pixel("updated fill", x, box.Y+4, blend(base, accent.Peek().Alpha(quietAlpha)))
				pixel("updated focus ring", x, box.Y-2, blend(base, accent.Peek().Alpha(focusAlpha)))
			})
		}
	}
}

func TestButtonSoftDisabledAndLoading(t *testing.T) {
	for _, loading := range []bool{false, true} {
		t.Run(fmt.Sprint("loading=", loading), func(t *testing.T) {
			calls := 0
			r := tester(func() {
				Button("Unavailable", ButtonProps{Variant: Soft, Color: new(s.RGB(20, 160, 80)), Disabled: !loading, Loading: loading}).OnClick(func() {
					calls++
				})
			})
			a, _ := r.AccessByRole(ui.RoleButton, "Unavailable")
			if !a.Disabled || a.Focusable || a.Busy != loading {
				t.Fatalf("disabled/loading semantics=%+v", a)
			}
			before := r.Image().RGBAAt(int(a.Bounds.X+4), int(a.Bounds.Y+a.Bounds.H/2))
			click(t, r, "Unavailable")
			r.Key(0, ui.KeyEnter)
			after := r.Image().RGBAAt(int(a.Bounds.X+4), int(a.Bounds.Y+a.Bounds.H/2))
			if calls != 0 || before != after {
				t.Fatalf("disabled/loading action changed: calls=%d fill=%v→%v", calls, before, after)
			}
		})
	}
}

func TestButtonPreservesPaintedBidirectionalCaption(t *testing.T) {
	const mixed = "رسالة reader@example.com"
	captions := []string{"التالي", "البريد الإلكتروني", mixed, "שכחת את הסיסמה?"}
	icon := ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="currentColor"><path d="M3 3h10v10H3z"/></svg>`))
	for _, direction := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		t.Run(direction.String(), func(t *testing.T) {
			reference := ui.NewSignal(false)
			tokens := theme.Preset("blue", true)
			r := ui.NewTesterWith(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background), s.TextColor(tokens.Foreground)).Children(func() {
					ui.Column().Direction(direction).Style(s.Padding(20), s.Gap(8)).Children(func() {
						for index, caption := range captions {
							props := ButtonProps{Label: caption, Variant: Outline, Size: Small}
							if index%2 == 1 {
								props.Icon = icon
							}
							ui.Show(reference.Get, func() {
								Button("", props).Style(s.Width(260)).Children(func() {
									ui.Text(caption).Style(s.NoWrap(true))
								})
							})
							ui.Show(func() bool { return !reference.Get() }, func() {
								Button(caption, props).Style(s.Width(260))
							})
						}
					})
				})
			}, 380, 260, ui.TesterOptions{Dark: true, ReduceMotion: true})
			painted := append([]byte(nil), r.Image().Pix...)
			reference.Set(true)
			r.Frame()
			if !bytes.Equal(painted, r.Image().Pix) {
				t.Fatal("button label pixels differ from the complete native glyph run despite available space")
			}
			reference.Set(false)
			r.Frame()
			r.Key(0, ui.KeyTab)
			if !r.Focused(captions[0]) {
				t.Fatal("complete label shaping changed the native button focus")
			}
		})
	}
}
