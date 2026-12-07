package display

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestBadgeLegacyUsesVegaHeightAndSoftPrimaryFill(t *testing.T) {
	var reference ui.Rect
	r := ui.NewTester(func() {
		theme.Apply()
		tokens := theme.TokensOf()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12), s.Background(tokens.Background)).Children(func() {
			Badge("Soft", BadgeSoft).Label("Soft badge")
			ui.Box().Style(s.Width(60), s.Height(20), s.Background(tokens.Primary.Alpha(.1))).Draw(func(_ *ui.Painter, bounds ui.Rect) { reference = bounds })
		})
	}, 240, 120)
	box, ok := r.Find("Soft badge")
	if !ok || box.H != 20 {
		t.Fatalf("Vega badge should be exactly 20 DIPs high: %+v", box)
	}
	image := r.Image()
	got := image.RGBAAt(int(box.X+box.W/2), int(box.Y+3))
	want := image.RGBAAt(int(reference.X+reference.W/2), int(reference.Y+3))
	if got != want {
		t.Fatalf("soft fill should use the theme primary tone: got=%v want=%v", got, want)
	}
}

func TestBadgeAllVariantsFitTextAndUseThemedTones(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			var tokens *theme.Tokens
			r := ui.NewTester(func() {
				appearance := theme.Controller{Mode: theme.LightMode}
				if dark {
					appearance.Mode = theme.DarkMode
				}
				appearance.Apply()
				tokens = theme.TokensOf()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12), s.Background(tokens.Background)).Children(func() {
					for _, variant := range []BadgeVariant{BadgeDefault, BadgeSecondary, BadgeOutline, BadgeSoft, BadgeGhost, BadgeLink} {
						BadgeWith("Ready", BadgeProps{Variant: variant}).Label(fmt.Sprint("badge-", variant))
					}
				})
			}, 300, 250)
			want := []s.Color{tokens.Primary, tokens.Secondary, tokens.Background, tokens.Primary.Alpha(.1), tokens.Background, tokens.Background}
			if dark {
				want[3] = tokens.Primary.Alpha(.2)
			}
			for variant, tone := range want {
				box, ok := r.Find(fmt.Sprint("badge-", variant))
				if !ok || box.H != 20 || box.W <= 20 || box.W >= 150 {
					t.Fatalf("badge should fit content rather than stretch: variant=%v box=%+v", variant, box)
				}
				actual := r.Image().RGBAAt(int(box.X+box.W/2), int(box.Y+3))
				alpha := float32(tone.A) / 255
				expected := color.RGBA{
					R: uint8(math.Round(float64(float32(tone.R)*alpha + float32(tokens.Background.R)*(1-alpha)))),
					G: uint8(math.Round(float64(float32(tone.G)*alpha + float32(tokens.Background.G)*(1-alpha)))),
					B: uint8(math.Round(float64(float32(tone.B)*alpha + float32(tokens.Background.B)*(1-alpha)))), A: 255,
				}
				if actual != expected {
					t.Fatalf("variant=%v color=%v want=%v", variant, actual, expected)
				}
			}
		})
	}
}

func TestBadgeSoftResolvesPaletteBeforeComputingContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			native := theme.Preset("blue", dark).Theme()
			native.Success = s.RGB(22, 163, 74)
			native.Surface = s.RGB(240, 245, 248)
			if dark {
				native.Success = s.RGB(38, 208, 105)
				native.Surface = s.RGB(25, 29, 33)
			}
			r := ui.NewTesterWith(func() {
				ui.Themed(native).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Surface)).Children(func() {
					ui.Row().Style(s.Padding(20), s.Gap(20)).Children(func() {
						BadgeWith("Ready", BadgeProps{Label: "Themed", Variant: BadgeSoft, Color: &s.Palette.Success, Surface: &s.Palette.Surface}).Style(s.Width(100))
						BadgeWith("Ready", BadgeProps{Label: "Concrete", Variant: BadgeSoft, Color: &native.Success, Surface: &native.Surface}).Style(s.Width(100))
					})
				})
			}, 300, 100, ui.TesterOptions{ReduceMotion: true})
			themed, ok := r.Find("Themed")
			concrete, found := r.Find("Concrete")
			if !ok || !found || themed.W <= 0 || themed.H <= 0 || themed.W != concrete.W || themed.H != concrete.H {
				t.Fatalf("badge bounds differ: themed=%+v concrete=%+v", themed, concrete)
			}
			for _, point := range []ui.Point{{}, themed.Center(), concrete.Center()} {
				r.MoveTo(point)
				pixels := r.Image()
				for y := range int(themed.H) {
					for x := range int(themed.W) {
						got := pixels.RGBAAt(int(themed.X)+x, int(themed.Y)+y)
						want := pixels.RGBAAt(int(concrete.X)+x, int(concrete.Y)+y)
						if got != want {
							t.Fatalf("themed badge differs from the same concrete colors at %d,%d with pointer at %v: got %v want %v", x, y, point, got, want)
						}
					}
				}
			}
		})
	}
}

func TestBadgeSoftColorsAndInteraction(t *testing.T) {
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
			for _, mode := range []string{"static", "button", "url"} {
				t.Run(fmt.Sprintf("dark=%v/%s/%s", dark, tc.name, mode), func(t *testing.T) {
					calls := 0
					accent, invalid := ui.NewSignal(tc.color), ui.NewSignal(false)
					p := BadgeProps{Variant: BadgeSoft, ColorSource: accent.Get, InvalidSource: invalid.Get, Icon: badgeTestIcon, Label: "Soft badge", Button: mode == "button"}
					if mode != "static" {
						p.OnActivate = func() { calls++ }
					}
					if mode == "url" {
						p.URL = "https://example.com/soft"
					}
					r := ui.NewTesterWith(func() {
						theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Background)).Children(func() {
							BadgeWith("", p)
						})
					}, 180, 100, ui.TesterOptions{ReduceMotion: true})
					box, ok := r.Find(p.Label)
					if !ok {
						t.Fatal("missing Soft badge")
					}
					x, y := box.X+box.W/2, box.Y+box.H/2
					base := color.RGBA{R: tokens.Background.R, G: tokens.Background.G, B: tokens.Background.B, A: 255}
					over := func(bg color.RGBA, fg s.Color) color.RGBA {
						a := float32(fg.A) / 255
						channel := func(b, f uint8) uint8 { return uint8(float32(b)*(1-a) + float32(f)*a + .5) }
						return color.RGBA{R: channel(bg.R, fg.R), G: channel(bg.G, fg.G), B: channel(bg.B, fg.B), A: 255}
					}
					pixel := func(name string, y float32, want color.RGBA) {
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
					quiet := over(base, chosen.Alpha(quietAlpha))
					pixel("quiet fill", box.Y+3, quiet)
					iconPixel := r.Image().RGBAAt(int(x), int(y))
					if theme.Contrast(s.RGB(iconPixel.R, iconPixel.G, iconPixel.B), s.RGB(quiet.R, quiet.G, quiet.B)) < 4.5 {
						t.Fatal("unreadable inherited icon")
					}
					r.MoveTo(ui.Point{X: x, Y: y})
					if mode == "static" {
						pixel("static hover fill", box.Y+3, quiet)
					} else {
						pixel("hover fill", box.Y+3, over(base, chosen.Alpha(activeAlpha)))
						r.Press(ui.Point{X: x, Y: y}, 0)
						pixel("pressed fill", box.Y+3, over(base, chosen.Alpha(activeAlpha)))
						r.Release(ui.Point{X: x, Y: y})
						r.MoveTo(ui.Point{X: 170, Y: 90})
						r.Key(0, ui.KeyTab)
						if !r.Focused(p.Label) {
							t.Fatal("Soft badge lost keyboard focus")
						}
						pixel("custom focus ring", box.Y-2, over(base, chosen.Alpha(focusAlpha)))
						r.Key(0, ui.KeyEnter)
						if calls != 2 {
							t.Fatalf("pointer and keyboard activations=%d want 2", calls)
						}
						invalid.Set(true)
						r.Frame()
						pixel("invalid focus ring", box.Y-2, over(base, tokens.Destructive.Alpha(focusAlpha)))
						invalid.Set(false)
					}
					accent.Set(new(s.RGB(40, 180, 210)))
					r.Frame()
					pixel("updated fill", box.Y+3, over(base, accent.Peek().Alpha(quietAlpha)))
					if mode != "static" {
						pixel("updated focus ring", box.Y-2, over(base, accent.Peek().Alpha(focusAlpha)))
					}
				})
			}
		}
	}
}

func TestBadgeLogicalIconSlotsAndSingleAccessibleName(t *testing.T) {
	r := displayTester(func() {
		BadgeWith("Verified", BadgeProps{Label: "Verified account", Description: "Identity confirmed", Button: true,
			Leading: func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 0, 0))).Label("Start slot")
			},
			Trailing: func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 255))).Label("End slot")
			},
		})
	})
	button, ok := r.AccessByRole(ui.RoleButton, "Verified account")
	if !ok || button.Description != "Identity confirmed" {
		t.Fatalf("native badge button metadata=%+v", button)
	}
	start, _ := r.Find("Start slot")
	end, _ := r.Find("End slot")
	if start.W != 12 || start.H != 12 || start.X-button.Bounds.X != 7 || button.Bounds.X+button.Bounds.W-end.X-end.W != 7 || start.X >= end.X {
		t.Fatalf("logical icon metrics button=%+v start=%+v end=%+v", button.Bounds, start, end)
	}
	for _, node := range r.AccessAll() {
		if node.Name == "Start slot" || node.Name == "End slot" || node.Name == "Verified" {
			t.Fatalf("badge exposed decorative child accessibility: %+v", node)
		}
	}
	r.SetDirection(ui.RightToLeft)
	start, _ = r.Find("Start slot")
	end, _ = r.Find("End slot")
	button, _ = r.AccessByRole(ui.RoleButton, "Verified account")
	if start.X <= end.X || button.Bounds.X+button.Bounds.W-start.X-start.W != 7 || end.X-button.Bounds.X != 7 {
		t.Fatalf("logical slots did not flip in RTL: button=%+v start=%+v end=%+v", button.Bounds, start, end)
	}
}

func TestBadgeButtonNativeKeyboardDisabledBusyAndChanged(t *testing.T) {
	count, changes := 0, 0
	disabled, busy := ui.NewSignal(false), ui.NewSignal(false)
	var p = BadgeProps{Label: "Status action", Variant: BadgeSoft, DisabledSource: disabled.Get, BusySource: busy.Get, Color: new(s.RGB(20, 160, 80)), Button: true, OnActivate: func() { count++ }}
	r := displayTester(func() {
		BadgeWith("Review", p).OnChange(func() {
			changes++
		})
		ui.Button("After badge")
	})
	r.Key(0, ui.KeyTab)
	if !r.Focused("Status action") {
		t.Fatal("button badge was skipped by native Tab")
	}
	r.Key(0, ui.KeySpace)
	r.Key(0, ui.KeyEnter)
	if count != 2 || changes != 2 {
		t.Fatalf("native activation notifications=%d changes=%d", count, changes)
	}
	disabled.Set(true)
	r.Frame()
	displayClick(t, r, "Status action")
	if count != 2 {
		t.Fatal("disabled badge activated")
	}
	disabled.Set(false)
	busy.Set(true)
	r.Frame()
	info, _ := r.AccessByRole(ui.RoleButton, "Status action")
	if !info.Busy || !info.Disabled {
		t.Fatalf("busy badge did not suppress activation: %+v", info)
	}
	busy.Set(false)
	r.Frame()
	displayClick(t, r, "Status action")
	if count != 3 || changes != 3 {
		t.Fatalf("ready badge did not recover: count=%d changes=%d", count, changes)
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("settled badge kept requesting frames")
	}
}

func TestBadgeUsesActualNativeLinkWithURLAndEnterOnly(t *testing.T) {
	activated, changes := 0, 0
	var handle ui.Element
	r := displayTester(func() {
		BadgeWith("Docs", BadgeProps{URL: "https://example.com/docs", Variant: BadgeSecondary, Label: "Open documentation", Handle: &handle,
			OnActivate: func() { activated++ }, EndIcon: badgeTestIcon,
		}).OnChange(func() {
			changes++
		})
	})
	link, ok := r.AccessByRole(ui.RoleLink, "Open documentation")
	if !ok || link.Bounds.H != 18 {
		t.Fatalf("native link present=%v size=%vx%v", ok, link.Bounds.W, link.Bounds.H)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Open documentation") {
		t.Fatal("URL badge did not provide a native focus target")
	}
	r.Key(0, ui.KeySpace)
	if len(r.OpenedURLs()) != 0 || activated != 0 {
		t.Fatal("link took Space instead of preserving native page-scroll semantics")
	}
	r.Key(0, ui.KeyEnter)
	if len(r.OpenedURLs()) != 1 || r.OpenedURLs()[0] != "https://example.com/docs" || activated != 1 || changes != 1 {
		t.Fatalf("native URL dispatch changed=%d activated=%d urls=%v", changes, activated, r.OpenedURLs())
	}
	displayClick(t, r, "Open documentation")
	if len(r.OpenedURLs()) != 2 || activated != 2 || changes != 2 {
		t.Fatalf("pointer URL dispatch changed=%d activated=%d urls=%v", changes, activated, r.OpenedURLs())
	}
}

var badgeTestIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12" fill="currentColor"><path d="M0 0h12v12H0z"/></svg>`))

func TestBadgeLongTextClipsWithoutWrappingAndEmptySlotsKeepSiblingIdentity(t *testing.T) {
	show, draft := false, ui.NewSignal("Draft")
	r := displayTester(func() {
		BadgeWith(strings.Repeat("Long badge ", 8), BadgeProps{Label: "Long badge", Variant: BadgeOutline}).Style(s.Width(100))
		BadgeWith("", BadgeProps{Content: func() {
			if show {
				ui.Text("Late content")
			}
		}, Leading: func() {}, Trailing: func() {}})
		ui.TextInput(draft).Label("Following editor")
	})
	box, _ := r.Find("Long badge")
	if box.W != 100 || box.H != 20 {
		t.Fatalf("bounded badge wrapped or changed fixed height: %+v", box)
	}
	displayClick(t, r, "Following editor")
	show = true
	r.Frame()
	if !r.Focused("Following editor") {
		t.Fatal("empty callback leaked a key into the next sibling")
	}
}

func TestBadgeNativeLinkResolvesRelativeRouterTargets(t *testing.T) {
	router := ui.NewRouter("/notes/42")
	r := ui.NewTester(func() {
		theme.Apply()
		router.View(func(route *ui.Route) {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				BadgeWith("Edit note", BadgeProps{URL: "edit", Icon: badgeTestIcon})
				ui.Text(route.Path())
			})
		})
	}, 400, 200)
	displayClick(t, r, "Edit note")
	if router.Path() != "/notes/edit" || len(r.OpenedURLs()) != 0 {
		t.Fatalf("relative badge target bypassed native Router: path=%q URLs=%v", router.Path(), r.OpenedURLs())
	}
}

func TestBadgeDisabledAncestorSuppressesNativeLinkAndCallbacks(t *testing.T) {
	disabled, calls := ui.NewSignal(true), 0
	r := displayTester(func() {
		ui.Row().Disabled(disabled.Get).Children(func() {
			BadgeWith("Open account", BadgeProps{URL: "https://example.com/account", OnActivate: func() { calls++ }})
		})
	})
	displayClick(t, r, "Open account")
	if calls != 0 || len(r.OpenedURLs()) != 0 {
		t.Fatal("native link or callback ignored a disabled ancestor")
	}
	disabled.Set(false)
	r.Frame()
	displayClick(t, r, "Open account")
	if calls != 1 || len(r.OpenedURLs()) != 1 {
		t.Fatalf("enabled ancestor did not restore URL action: calls=%d URLs=%v", calls, r.OpenedURLs())
	}
}

func TestBadgeHoverFocusInvalidAndReducedMotionPixels(t *testing.T) {
	for _, url := range []bool{false, true} {
		t.Run(fmt.Sprint("link=", url), func(t *testing.T) {
			invalid := ui.NewSignal(false)
			p := BadgeProps{Label: "Review badge", Variant: BadgeGhost, Button: true, InvalidSource: invalid.Get}
			if url {
				p.URL = "https://example.com/review"
			}
			tokens := theme.Preset("neutral", false)
			tokens.Ring, tokens.Destructive = s.RGB(210, 0, 210), s.RGB(220, 0, 0)
			r := ui.NewTesterWith(func() {
				theme.Apply()
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(16), s.Background(tokens.Background)).Children(func() {
						BadgeWith("Review", p)
						ui.Button("After review")
					})
				})
			}, 240, 100, ui.TesterOptions{ReduceMotion: true})
			box, _ := r.Find("Review badge")
			before := r.Image().RGBAAt(int(box.X+box.W/2), int(box.Y+3))
			r.MoveTo(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2})
			hovered := r.Image().RGBAAt(int(box.X+box.W/2), int(box.Y+3))
			if before == hovered || hovered.R != tokens.Muted.R || hovered.G != tokens.Muted.G || hovered.B != tokens.Muted.B {
				t.Fatalf("ghost hover did not paint themed muted fill: before=%v hover=%v", before, hovered)
			}
			r.MoveTo(ui.Point{X: 230, Y: 90})
			r.Key(0, ui.KeyTab)
			if !r.Focused("Review badge") {
				t.Fatal("keyboard focus never reached badge target")
			}
			ring := r.Image().RGBAAt(int(box.X+box.W/2), int(box.Y+box.H+1))
			if ring.R <= ring.G || ring.B <= ring.G {
				t.Fatalf("keyboard focus ring was not painted: %v", ring)
			}
			invalid.Set(true)
			r.Frame()
			invalidRing := r.Image().RGBAAt(int(box.X+box.W/2), int(box.Y+box.H+1))
			if invalidRing.R <= invalidRing.B || invalidRing.R <= invalidRing.G {
				t.Fatalf("invalid state did not use destructive ring: %v", invalidRing)
			}
			role := ui.RoleButton
			if url {
				role = ui.RoleLink
			}
			info, _ := r.AccessByRole(role, "Review badge")
			if !info.Invalid {
				t.Fatal("invalid state missing from actual native target")
			}
			r.Key(0, ui.KeyTab)
			unfocused := r.Image().RGBAAt(int(box.X+box.W/2), int(box.Y+box.H+1))
			if unfocused != (color.RGBA{R: tokens.Background.R, G: tokens.Background.G, B: tokens.Background.B, A: 255}) {
				t.Fatalf("unfocused invalid badge painted a focus-only ring: %v", unfocused)
			}
			if r.FrameRequested() {
				t.Fatal("reduced-motion badge scheduled idle transition frames")
			}
		})
	}
}

func TestBadgeIconsInheritVariantAndReturnedElementColors(t *testing.T) {
	var fg s.Color
	r := displayTester(func() {
		fg = theme.TokensOf().PrimaryForeground
		BadgeWith("", BadgeProps{Label: "Default mark", Icon: badgeTestIcon})
		BadgeWith("", BadgeProps{Label: "Custom mark", Icon: badgeTestIcon}).Style(s.Background(s.RGB(10, 50, 90)), s.TextColor(s.RGB(70, 220, 100)))
	})
	standard, _ := r.Find("Default mark")
	custom, _ := r.Find("Custom mark")
	paint := r.Image()
	got := paint.RGBAAt(int(standard.X+13), int(standard.Y+10))
	if got != (color.RGBA{R: fg.R, G: fg.G, B: fg.B, A: fg.A}) {
		t.Fatalf("default icon did not inherit variant foreground: %v", got)
	}
	got = paint.RGBAAt(int(custom.X+13), int(custom.Y+10))
	if got != (color.RGBA{R: 70, G: 220, B: 100, A: 255}) {
		t.Fatalf("returned Element color did not propagate into icon: %v", got)
	}
}

func TestBadgeLinkHoverActuallyPaintsUnderlineForDefaultAndCustomText(t *testing.T) {
	for _, mode := range []string{"static", "button", "url"} {
		for _, custom := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/custom=%v", mode, custom), func(t *testing.T) {
				p := BadgeProps{Label: "Docs badge", Variant: BadgeLink, Button: mode == "button"}
				if mode == "url" {
					p.URL = "https://example.com/docs"
				}
				text := "Docs"
				if custom {
					text = ""
					p.Content = func() { ui.Text("Docs") }
				}
				r := ui.NewTesterWith(func() {
					theme.Apply()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(theme.TokensOf().Background)).Children(func() { BadgeWith(text, p) })
				}, 240, 100, ui.TesterOptions{ReduceMotion: true})
				box, _ := r.Find("Docs badge")
				before := image.NewRGBA(r.Image().Bounds())
				copy(before.Pix, r.Image().Pix)
				r.MoveTo(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2})
				changed := []image.Point{}
				for y := int(box.Y); y < int(box.Y+box.H); y++ {
					for x := int(box.X); x < int(box.X+box.W); x++ {
						if before.RGBAAt(x, y) != r.Image().RGBAAt(x, y) {
							changed = append(changed, image.Pt(x, y))
						}
					}
				}
				if len(changed) < 4 {
					t.Fatalf("hovered Link badge did not paint a visible underline: %d pixels changed", len(changed))
				}
				for _, point := range changed {
					if point.Y < int(box.Y+box.H/2) {
						t.Fatalf("hover changed glyph layout instead of adding an underline: %+v", point)
					}
				}
				r.MoveTo(ui.Point{X: 230, Y: 90})
				for _, point := range changed {
					if before.RGBAAt(point.X, point.Y) != r.Image().RGBAAt(point.X, point.Y) {
						t.Fatal("hover underline remained after pointer leave")
					}
				}
				if r.FrameRequested() {
					t.Fatal("reduced-motion hover decoration scheduled idle frames")
				}
			})
		}
	}
}
