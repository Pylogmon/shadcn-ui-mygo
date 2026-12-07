package overlay

import (
	"image/color"

	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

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
		r := ui.NewTesterWith(toastTestView(&state, &ToasterProps{}), 750, 300, ui.TesterOptions{ReduceMotion: true})
		r.SetDirection(dir)
		clickOutsideClose := func() {
			b := toastStyleButton(t, r, "Close toast").Bounds
			x := b.X + b.W + 5
			if dir == ui.RightToLeft {
				x = b.X - 5
			}
			r.ClickAt(ui.Point{X: x, Y: b.Y + b.H/2})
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
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { ToasterWith(ToasterProps{State: &state}) })
	}, 760, 340, ui.TesterOptions{ReduceMotion: true})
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

func toastPixelColor(c s.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
