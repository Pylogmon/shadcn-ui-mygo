package navigation_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

var menuGlyph = ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="currentColor"><path d="M0 0h16v16H0z"/></svg>`))

func menuPixel(r *ui.Tester, b ui.Rect) s.Color {
	p := r.Image().RGBAAt(int(b.X+b.W/2), int(b.Y+b.H/2))
	return s.RGB(p.R, p.G, p.B)
}

func menuBounds(t *testing.T, r *ui.Tester, name string) ui.Rect {
	t.Helper()
	b, ok := r.Find(name)
	if !ok {
		t.Fatalf("missing %q", name)
	}
	return b
}

func hasTextColor(r *ui.Tester, b ui.Rect, want s.Color) bool {
	img := r.Image()
	for y := int(b.Y); y < int(b.Y+b.H); y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			p := img.RGBAAt(x, y)
			if p == (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
				return true
			}
		}
	}
	return false
}

// All official presets use the real renderer and native input; label, icon and
// inert Badge must share one state foreground rather than resolving separately.
func TestSidebarMenuButtonRenderedForegroundAndTokens(t *testing.T) {
	for _, preset := range theme.Presets() {
		for _, dark := range []bool{false, true} {
			for _, mode := range []string{"official", "official-idle", "active-color", "pro", "free"} {
				t.Run(fmt.Sprintf("%s/dark=%v/%s", preset, dark, mode), func(t *testing.T) {
					tokens := theme.Preset(preset, dark)
					p := navigation.SidebarMenuButtonProps{Label: "Menu action", Active: mode == "active-color" || mode == "official"}
					if mode == "active-color" || mode == "pro" {
						p.Color = &tokens.Primary
					}
					p.Muted = mode == "free"
					r := ui.NewTesterWith(func() {
						c := ui.Current()
						c.SetTheme(tokens.Theme())
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Sidebar)).Children(func() {
							navigation.SidebarMenuButton(p, func() {
								ui.Icon(menuGlyph).Style(s.Width(12), s.Height(12)).Role(ui.RoleImage).Label("Menu icon")
								ui.Text("Menu label").Style(s.SingleLine(true))
								display.BadgeWith("Pro", display.BadgeProps{Variant: display.BadgeOutline, InheritForeground: true, Label: "Inline badge"})
							})
						})
					}, 320, 100, ui.TesterOptions{ReduceMotion: true})
					button := menuBounds(t, r, p.Label)
					x, y := button.X+button.W/2, button.Y+button.H/2
					for _, state := range []string{"idle", "hover", "pressed", "focus"} {
						switch state {
						case "hover":
							r.MoveTo(ui.Point{X: x, Y: y})
						case "pressed":
							r.Press(ui.Point{X: x, Y: y}, 0)
						case "focus":
							r.Release(ui.Point{X: x, Y: y})
							r.MoveTo(ui.Point{X: 310, Y: 90})
							r.Key(0, ui.KeyTab)
						}
						icon := menuPixel(r, menuBounds(t, r, "Menu icon"))
						fillPixel := r.Image().RGBAAt(int(x), int(button.Y+3))
						fill := s.RGB(fillPixel.R, fillPixel.G, fillPixel.B)
						if p.Color != nil {
							if ratio := theme.Contrast(icon, fill); ratio < 4.5 {
								t.Fatalf("%s colored text contrast=%.5f fg=%v bg=%v", state, ratio, icon, fill)
							}
						} else {
							want := tokens.SidebarAccentForeground
							if mode == "official-idle" && (state == "idle" || state == "focus") {
								want = tokens.SidebarForeground
							}
							if mode == "free" {
								want = tokens.MutedForeground
								if state != "idle" {
									want = tokens.Foreground
								}
							}
							if icon != want {
								t.Fatalf("%s token foreground=%v want=%v", state, icon, want)
							}
						}
						for _, label := range []string{"Menu label", "Pro"} {
							if !hasTextColor(r, menuBounds(t, r, label), icon) {
								t.Fatalf("%s %s does not inherit icon foreground %v", state, label, icon)
							}
						}
					}
					access, ok := r.AccessByRole(ui.RoleButton, p.Label)
					if !ok || !access.Focusable || access.Current != ui.CurrentPage && p.Active {
						t.Fatalf("lost native/current semantics: %+v", access)
					}
				})
			}
		}
	}
}

func TestSidebarMenuButtonCompositionDisabledAndSizing(t *testing.T) {
	disabled := ui.NewSignal(false)
	p := navigation.SidebarMenuButtonProps{Label: "Custom layout", FontSize: 20, Active: true, DisabledSource: disabled.Get}
	calls := 0
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			navigation.SidebarMenuButton(p, func() {
				ui.Box().Style(s.Width(28), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Icon(menuGlyph).Style(s.Width(16), s.Height(16)).Label("Fixed icon") })
				ui.Text("Centered label").Style(s.Basis(0), s.Grow(1), s.TextAlign(s.Center), s.SingleLine(true))
			}).Style(s.Width(s.Fill), s.Gap(0)).OnClick(func() { calls++ })
		})
	}, 360, 120, ui.TesterOptions{ReduceMotion: true, Preferences: ui.Preferences{TextScale: 1.5}})
	b := menuBounds(t, r, p.Label)
	if b.H < 30*20/14+8 {
		t.Fatalf("scaled custom text clipped: %v", b)
	}
	icon, label := menuBounds(t, r, "Fixed icon"), menuBounds(t, r, "Centered label")
	if icon.X+icon.W > label.X || label.W <= icon.W {
		t.Fatalf("caller layout did not keep separate regions: icon=%v label=%v", icon, label)
	}
	if err := r.Click(p.Label); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEnter)
	r.Key(0, ui.KeySpace)
	if calls != 3 {
		t.Fatalf("native pointer/Enter/Space activations=%d", calls)
	}
	disabled.Set(true)
	r.Frame()
	a, _ := r.AccessByRole(ui.RoleButton, p.Label)
	if !a.Disabled || a.Focusable || a.Current != ui.CurrentPage {
		t.Fatalf("disabled semantics=%+v", a)
	}
	_ = r.Click(p.Label)
	r.Key(0, ui.KeyEnter)
	if calls != 3 {
		t.Fatal("disabled menu activated")
	}
}

func TestSidebarMenuButtonRespectsMotionPreferenceChanges(t *testing.T) {
	tokens := theme.Preset("amber", true)
	active := ui.NewSignal(false)
	view := func() {
		c := ui.Current()
		c.SetTheme(tokens.Theme())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Sidebar)).Children(func() {
			navigation.SidebarMenuButton(navigation.SidebarMenuButtonProps{Label: "Animated", IsActive: active.Get, Color: &tokens.Primary}, func() {
				// Exercise the animated fill and inherited foreground.
				ui.Icon(menuGlyph).Style(s.Width(16), s.Height(16))
			})
		})
	}
	r := ui.NewTester(view, 220, 100)
	active.Set(true)
	r.Frame()
	r.Advance(30 * time.Millisecond)
	if !r.FrameRequested() {
		t.Fatal("normal feedback did not animate")
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	ref := ui.NewTesterWith(view, 220, 100, ui.TesterOptions{ReduceMotion: true})
	equal, pending := bytes.Equal(r.Image().Pix, ref.Image().Pix), r.FrameRequested()
	if !equal || pending {
		t.Fatalf("reduced motion left running feedback: equal pixels=%t, pending frame=%t", equal, pending)
	}
	r.SetPreferences(ui.Preferences{})
	active.Set(false)
	r.Frame()
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("feedback animation did not settle")
	}
}

func TestSidebarAndTabsTypographyUpdatesWithoutRemount(t *testing.T) {
	var context *ui.Context
	var sidebar ui.Element
	var mounts int
	selected := ui.NewSignal(0)
	r := ui.NewTester(func() {
		context = ui.Current()
		mounts++
		context.SetTheme(theme.Light().Theme())
		ui.Column().Children(func() {
			sidebar = navigation.SidebarMenuButton(navigation.SidebarMenuButtonProps{Label: "Navigation"}, func() {
				ui.Text("Sidebar")
			}).Style(s.AlignSelf(s.Start))
			navigation.Tabs(selected, navigation.TabsProps{Items: []navigation.TabItem{{Key: "tab", Label: "Tab caption"}}}, nil)
		})
	}, 420, 180)
	id := sidebar.ID()
	beforeSidebar := menuBounds(t, r, "Sidebar").W
	beforeTab := menuBounds(t, r, "Tab caption").W
	larger := theme.Light()
	larger.FontSize = 22
	context.SetTheme(larger.Theme())
	r.Frame()
	if mounts != 1 || !sidebar.Valid() || sidebar.ID() != id {
		t.Fatalf("changing typography replaced a mounted sidebar item: mounts=%d, id=%d", mounts, sidebar.ID())
	}
	if after := menuBounds(t, r, "Sidebar").W; after <= beforeSidebar {
		t.Fatalf("sidebar caption did not follow its theme font: %g -> %g", beforeSidebar, after)
	}
	if after := menuBounds(t, r, "Tab caption").W; after <= beforeTab {
		t.Fatalf("tab caption did not follow its theme font: %g -> %g", beforeTab, after)
	}
}
