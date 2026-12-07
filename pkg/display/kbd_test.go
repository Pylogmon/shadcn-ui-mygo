package display

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestKbdUsesVegaHeightMinimumWidthAndMutedSurface(t *testing.T) {
	var tokens *theme.Tokens
	r := ui.NewTester(func() {
		theme.Apply()
		tokens = theme.TokensOf()
		ui.Column().Style(s.Width(300), s.Padding(20), s.Background(tokens.Background)).Children(func() { Kbd("K").Label("Key cap") })
	}, 400, 150)
	box, ok := r.Find("Key cap")
	if !ok || box.W != 20 || box.H != 20 {
		t.Fatalf("source key cap should be content-sized with 20DIP minimum: %+v", box)
	}
	pixel := r.Image().RGBAAt(int(box.X+1), int(box.Y+box.H/2))
	if pixel.R != tokens.Muted.R || pixel.G != tokens.Muted.G || pixel.B != tokens.Muted.B {
		t.Fatalf("key cap should have muted fill through its side rather than a border: %v", pixel)
	}
}

var kbdSolidGlyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0h16v16H0z"/></svg>`))

func TestKbdGroupSpacingIconsAndNativeTextSemantics(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			KbdGroup(func() {
				Kbd("Ctrl").Label("Control key")
				KbdWith("K", KbdProps{Label: "Key with icon", Icon: kbdSolidGlyph}).Label("Key with icon")
				KbdWith("", KbdProps{Label: "Arrow key", Content: func() { ui.Icon(kbdSolidGlyph).Style(s.Width(12), s.Height(12)).Label("Visual glyph") }})
			})
		})
	}, 500, 200)
	control, _ := r.Find("Control key")
	key, _ := r.Find("Key with icon")
	glyph, _ := r.Find("Visual glyph")
	if math.Abs(float64(key.X-control.X-control.W)-4) > .01 || glyph.W != 12 || glyph.H != 12 {
		t.Fatalf("source group/icon layout control=%+v key=%+v glyph=%+v", control, key, glyph)
	}
	for _, name := range []string{"Control key", "Key with icon", "Arrow key"} {
		item, ok := r.AccessByRole(ui.RoleText, name)
		if !ok || item.Focusable || item.Disabled {
			t.Fatalf("keycap should be plain native text, not an extra disabled/focusable control: %+v", item)
		}
	}
	for _, node := range r.AccessAll() {
		if node.Name == "Visual glyph" {
			t.Fatal("inert keycap visuals duplicated accessibility")
		}
	}
}

func TestKbdInButtonPreservesRealPointerAndKeyboardActivation(t *testing.T) {
	activated, visualClicks := 0, 0
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			button := ui.ButtonBase().Style(s.Height(36)).Label("Run action").Children(func() {
				KbdWith("K", KbdProps{Content: func() {
					visual := ui.ButtonBase().Style(s.Width(18), s.Height(16)).Label("Inert visual").Children(func() { ui.Text("K") })
					visual.OnClick(func() {
						visualClicks++
					})
				}}).Style(s.AlignSelf(s.Center)).Label("Key inside button")
			})
			button.OnClick(func() {
				activated++
			})
			ui.Button("Continue")
		})
	}, 400, 200)
	cap, _ := r.Find("Key inside button")
	r.ClickAt(ui.Point{X: cap.X + cap.W/2, Y: cap.Y + cap.H/2})
	r.Key(0, ui.KeySpace)
	if activated != 2 || visualClicks != 0 {
		t.Fatalf("inert cap blocked parent or activated its visual: parent=%d visual=%d", activated, visualClicks)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Continue") {
		t.Fatal("custom keycap created an extra Tab target")
	}
	for _, node := range r.AccessAll() {
		if node.Name == "Inert visual" {
			t.Fatal("hidden keycap child appeared to accessibility")
		}
	}
}

func TestKbdTooltipColorsAreCompositedFromCurrentScopedTokens(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			var tokens *theme.Tokens
			r := ui.NewTester(func() {
				controller := theme.Controller{Mode: theme.LightMode}
				if dark {
					controller.Mode = theme.DarkMode
				}
				controller.Apply()
				tokens = theme.TokensOf()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Foreground)).Children(func() { KbdWith("S", KbdProps{InTooltip: true}).Label("Tooltip key") })
			}, 200, 100)
			bounds, _ := r.Find("Tooltip key")
			alpha := float32(.2)
			if dark {
				alpha = .1
			}
			foreground := tokens.Background.Alpha(alpha)
			blend := func(b, f uint8) uint8 {
				return uint8((int(f)*int(foreground.A) + int(b)*(255-int(foreground.A)) + 127) / 255)
			}
			pixel := r.Image().RGBAAt(int(bounds.X+1), int(bounds.Y+bounds.H/2))
			if pixel.R != blend(tokens.Foreground.R, foreground.R) || pixel.G != blend(tokens.Foreground.G, foreground.G) || pixel.B != blend(tokens.Foreground.B, foreground.B) {
				t.Fatalf("source tooltip key tint=%v", pixel)
			}
			r.Advance(time.Second)
			if r.FrameRequested() {
				t.Fatal("static keycap requested idle frames")
			}
		})
	}
}

func TestKbdNativeModifierNamesAndShortcutGroups(t *testing.T) {
	all := ui.Ctrl | ui.Alt | ui.Shift | ui.Super
	for _, test := range []struct {
		platform string
		want     []string
	}{{"darwin", []string{"⌃", "⌥", "⇧", "⌘"}}, {"windows", []string{"Ctrl", "Alt", "Shift", "Win"}}, {"linux", []string{"Ctrl", "Alt", "Shift", "Super"}}} {
		if got := kbdModifiers(all, test.platform); !slices.Equal(got, test.want) {
			t.Fatalf("%s physical modifier names=%v", test.platform, got)
		}
	}
	r := ui.NewTester(func() { theme.Apply(); KbdShortcut(ui.Cmd|ui.Shift, "P") }, 350, 100)
	for _, key := range append(kbdModifiers(ui.Cmd|ui.Shift, runtime.GOOS), "P") {
		if !r.HasText(key) {
			t.Fatalf("platform shortcut omitted %q", key)
		}
	}
}

func TestKbdEmptyCustomContentKeepsFollowingEditorIdentity(t *testing.T) {
	draft := ui.NewSignal("draft")
	show := false
	created := 0
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8)).Children(func() {
			KbdGroup(func() {
				KbdWith("", KbdProps{Content: func() {
					if show {
						ui.Text("Shift")
					}
				}})
			})
			ui.TextInput(draft).Label("After keycaps")
			func() bool { created++; return true }()
		})
	}, 300, 160)
	if err := r.Click("After keycaps"); err != nil {
		t.Fatal(err)
	}
	show = true
	r.Frame()
	if !r.Focused("After keycaps") || created != 1 {
		t.Fatal("empty keycap callback leaked identity")
	}
}

func TestKbdDirectionUsesLogicalGroupOrder(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Direction(ui.RightToLeft).Style(s.Padding(20)).Children(func() { KbdGroup(func() { Kbd("Ctrl"); Kbd("K") }) })
	}, 300, 120)
	first, _ := r.Find("Ctrl")
	last, _ := r.Find("K")
	if first.X <= last.X || first.X-last.X-last.W != 4 {
		t.Fatalf("RTL key group order/gap: first=%+v last=%+v", first, last)
	}
}
