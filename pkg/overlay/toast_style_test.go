package overlay

import (
	"encoding/json"
	"image/color"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestToasterStylesMatchFixedCSS(t *testing.T) {
	data, err := os.ReadFile("testdata/shadcn-toast/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixed map[theme.Style]struct {
		SourceSHA256                                    string
		RadiusScale, ActionHeight, CloseSize, CloseIcon float32
	}
	if err := json.Unmarshal(data, &fixed); err != nil {
		t.Fatal(err)
	}
	if len(fixed) != len(theme.Styles()) {
		t.Fatal("toast style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want := fixed[preset]
			tokens := theme.Light()
			tokens.Style, tokens.Radius = preset, 12
			tokens.Popover, tokens.Border = ui.RGB(251, 224, 194), ui.RGB(125, 60, 15)
			tokens.Ring, tokens.MutedForeground = ui.RGB(48, 136, 79), ui.RGB(52, 55, 92)
			if len(want.SourceSHA256) != 64 || toastCornerRadius(tokens) != want.RadiusScale*tokens.Radius {
				t.Fatalf("toast corner radius differs from fixed CSS: got %g want %g", toastCornerRadius(tokens), want.RadiusScale*tokens.Radius)
			}
			var state ToasterState
			state.Show(ui.Toast{Title: "Base card", Action: "Undo", Timeout: -1}, ToastOptions{Layout: ToastLayoutBase, Position: ToastTopLeft})
			state.Show(ui.Toast{Title: "Sonner card", Action: "Retry", Timeout: -1}, ToastOptions{Position: ToastBottomRight})
			closeIcon := ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="currentColor"><path d="M0 0h16v16H0z"/></svg>`))
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Children(func() {
					ToasterWith(c, ToasterProps{State: &state, Icons: ToastIcons{Close: closeIcon}})
				})
			}, 820, 340, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			base := toastTestNode(t, r, "Base card").Bounds
			sonner := toastTestNode(t, r, "Sonner card").Bounds
			for _, b := range []ui.Rect{base, sonner} {
				got := r.Image().RGBAAt(int(b.X+2), int(b.Y+2))
				if (got == toastPixelColor(tokens.Popover)) != (want.RadiusScale == 0) {
					t.Fatalf("toast corner paint differs from fixed CSS: radius scale=%g corner pixel=%v", want.RadiusScale, got)
				}
			}
			action := toastStyleButton(t, r, "Undo").Bounds
			close := toastStyleButton(t, r, "Close toast").Bounds
			sonnerAction := toastStyleButton(t, r, "Retry").Bounds
			if action.H != want.ActionHeight || close.W != want.CloseSize || close.H != want.CloseSize || sonnerAction.H != 24 {
				t.Fatalf("button sizes: Base action=%+v close=%+v Sonner=%+v metrics=%+v", action, close, sonnerAction, want)
			}
			x, y := close.X+(close.W-want.CloseIcon)/2, close.Y+close.H/2
			if icon, outside := r.Image().RGBAAt(int(x), int(y)), r.Image().RGBAAt(int(x-1), int(y)); icon != toastPixelColor(tokens.MutedForeground) || outside != toastPixelColor(tokens.Popover) {
				t.Fatalf("close glyph does not start at its %g-DIP outline: glyph=%v outside=%v", want.CloseIcon, icon, outside)
			}
			edgeX, top := int(base.X+base.W/2), int(base.Y)
			idle := r.Image()
			r.Key(0, ui.KeyF6)
			r.Key(0, ui.KeyTab)
			if !r.Focused("Base card") {
				t.Fatal("focus did not reach the styled Base card")
			}
			focused := r.Image()
			if got := focused.RGBAAt(edgeX, top); got != toastPixelColor(tokens.Ring) {
				t.Fatalf("Base keyboard focus did not resolve the theme ring color: %v", got)
			}
			if focused.RGBAAt(edgeX, top-2) == idle.RGBAAt(edgeX, top-2) || focused.RGBAAt(edgeX, top-4) != idle.RGBAAt(edgeX, top-4) {
				t.Fatal("the Base focus ring did not paint its 3-DIP outer edge")
			}
		})
	}
}

func TestBaseToastExtendedCloseTargetKeepsActionAndDismissPolicy(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		var state ToasterState
		dismissible, actions, dismissals := false, 0, 0
		show := func() {
			state.Show(ui.Toast{ID: "notice", Title: "Saved", Action: "Undo", Timeout: -1}, ToastOptions{
				Layout: ToastLayoutBase, Dismissible: &dismissible,
				OnDismiss: func(ui.Toast) { dismissals++ },
				Action: func(ev *ToastActionEvent) {
					actions++
					ev.PreventDefault()
				},
			})
		}
		show()
		r := ui.NewTesterWith(toastTestView(&state, &ToasterProps{}), 750, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		r.SetDirection(dir)
		clickOutsideClose := func() {
			b := toastStyleButton(t, r, "Close toast").Bounds
			x := b.X + b.W + 5
			if dir == ui.RightToLeft {
				x = b.X - 5
			}
			r.ClickAt(x, b.Y+b.H/2)
		}
		clickOutsideClose()
		if dismissals != 0 || len(state.Toasts()) != 1 {
			t.Fatalf("disabled expanded close target dismissed a protected toast in direction %d", dir)
		}
		dismissible = true
		show()
		r.Frame()
		if err := r.Click("Undo"); err != nil || actions != 1 || len(state.Toasts()) != 1 {
			t.Fatalf("expanded close target interfered with the separate action: action count=%d error=%v", actions, err)
		}
		clickOutsideClose()
		if dismissals != 1 || len(state.Toasts()) != 0 {
			t.Fatalf("extended close target did not dismiss once in direction %d: dismissals=%d", dir, dismissals)
		}
	}
}

func TestToasterThemeChangeKeepsTheExistingDeadline(t *testing.T) {
	var state ToasterState
	state.Show(ui.Toast{Title: "Live Base", Timeout: 4 * time.Second}, ToastOptions{Layout: ToastLayoutBase})
	state.Show(ui.Toast{Title: "Live Sonner", Timeout: 4 * time.Second}, ToastOptions{Position: ToastTopLeft})
	tokens := theme.Light()
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() { ToasterWith(c, ToasterProps{State: &state}) })
	}, 760, 340, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Advance(2 * time.Second)
	tokens.Style = theme.StyleSera
	r.Frame()
	r.Advance(1900 * time.Millisecond)
	if len(state.Toasts()) != 2 {
		t.Fatal("switching the visible theme removed the existing notifications early")
	}
	r.Advance(150 * time.Millisecond)
	if len(state.Toasts()) != 0 {
		t.Fatal("switching the visible theme restarted the existing deadlines")
	}
}

func toastStyleButton(t *testing.T, r *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	b, ok := r.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing native toast button %q", label)
	}
	return b
}

func toastPixelColor(c ui.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
