package overlay

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestToastProviderExpiresAndDismissesBaseWithoutViewport(t *testing.T) {
	var state ToasterState
	visible := ui.NewSignal(true)
	var events []string
	base := ToastOptions{Layout: ToastLayoutBase, OnAutoClose: func(notice ui.Toast) { events = append(events, notice.ID) }}
	state.Show(ui.Toast{ID: "started", Title: "Started", Timeout: time.Second}, base)
	state.Show(ui.Toast{ID: "sonner", Title: "Sonner", Timeout: 600 * time.Millisecond}, ToastOptions{
		OnAutoClose: func(notice ui.Toast) { events = append(events, notice.ID) },
	})
	state.Show(ui.Toast{ID: "explicit", Title: "Dismiss me", Timeout: -1}, ToastOptions{
		Layout: ToastLayoutBase, OnDismiss: func(notice ui.Toast) {
			events = append(events, notice.ID)
			state.Show(ui.Toast{Title: "Follow-up", Timeout: -1}, base)
		},
	})
	r := ui.NewTesterWith(func() {
		ToastProvider(&state, ToastProviderProps{}, func() {
			ui.Show(visible, func() { ToasterWith(ToasterProps{State: &state}) })
		})
	}, 720, 450, ui.TesterOptions{ReduceMotion: true})
	if _, ok := r.AccessByRole(ui.RoleListItem, "Started"); !ok {
		t.Fatal("the viewport did not inherit its provider's queue")
	}
	r.Announcements()
	r.Advance(250 * time.Millisecond)
	visible.Set(false)
	r.Frame()
	state.Dismiss("explicit")
	state.Show(ui.Toast{ID: "added", Title: "Added off-screen", Timeout: 250 * time.Millisecond}, base)
	r.Frame()
	if !slices.Equal(events, []string{"explicit"}) {
		t.Fatalf("explicit dismissal did not execute while detached: %v", events)
	}
	r.Advance(275 * time.Millisecond)
	if !slices.Equal(events, []string{"explicit", "added"}) {
		t.Fatalf("Base added while detached did not start a timer: %v", events)
	}
	r.Advance(490 * time.Millisecond)
	if !slices.Equal(events, []string{"explicit", "added", "started"}) || len(state.entries) != 2 {
		t.Fatalf("Base should reach the original deadline without retaining an exit: events=%v active=%v", events, state.Toasts())
	}
	if announcements := r.Announcements(); len(announcements) != 0 {
		t.Fatalf("detached notifications should not announce: %v", announcements)
	}
	visible.Set(true)
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleListItem, "Follow-up"); !ok {
		t.Fatal("notification added by the close callback was lost")
	}
	announcements := strings.Join(r.Announcements(), " ")
	if !strings.Contains(announcements, "Follow-up") || strings.Contains(announcements, "Added") || strings.Contains(announcements, "Started") {
		t.Fatalf("remount announced the wrong entries: %q", announcements)
	}
	r.Advance(610 * time.Millisecond)
	if !slices.Equal(events, []string{"explicit", "added", "started", "sonner"}) {
		t.Fatalf("Sonner should start its own lifetime on remount: %v", events)
	}
}

func TestToastProviderDropsViewportPauseAndKeepsWindowPause(t *testing.T) {
	var state ToasterState
	visible := ui.NewSignal(true)
	closed := 0
	state.Show(ui.Toast{Title: "Hover first", Timeout: time.Second}, ToastOptions{
		Layout: ToastLayoutBase, OnAutoClose: func(ui.Toast) { closed++ },
	})
	r := ui.NewTesterWith(func() {
		ToastProvider(&state, ToastProviderProps{}, func() {
			ui.Show(visible, func() { ToasterWith(ToasterProps{State: &state}) })
		})
	}, 720, 450, ui.TesterOptions{ReduceMotion: true})
	r.Advance(200 * time.Millisecond)
	toast := toastTestNode(t, r, "Hover first").Bounds
	r.MoveTo(ui.Point{X: toast.X + toast.W/2, Y: toast.Y + toast.H/2})
	r.Advance(1200 * time.Millisecond)
	if closed != 0 {
		t.Fatal("hover failed to pause the provider's timer")
	}
	visible.Set(false)
	r.Frame()
	r.Advance(300 * time.Millisecond)
	r.SetWindowHidden(true)
	r.Advance(2 * time.Second)
	if closed != 0 {
		t.Fatal("hidden window did not pause the provider without a viewport")
	}
	r.SetWindowHidden(false)
	r.SetWindowActive(false)
	r.Advance(2 * time.Second)
	if closed != 0 {
		t.Fatal("inactive window did not pause the provider without a viewport")
	}
	r.SetWindowActive(true)
	r.Advance(300 * time.Millisecond)
	if closed != 0 {
		t.Fatal("remaining time was spent during a pause")
	}
	r.Advance(250 * time.Millisecond)
	if closed != 1 || len(state.Toasts()) != 0 {
		t.Fatal("removing the hovered viewport should resume the original timer")
	}
}

func TestToastProviderCapturesOffscreenCompletionTimeout(t *testing.T) {
	var state ToasterState
	timeout := time.Second
	visible := ui.NewSignal(false)
	other := 50 * time.Millisecond
	closed := 0
	loading := ui.Toast{ID: "job", Title: "Working", Type: "loading", OnClose: func() { closed++ }}
	state.Show(loading, ToastOptions{Layout: ToastLayoutBase})
	r := ui.NewTesterWith(func() {
		ToastProvider(&state, ToastProviderProps{Timeout: &timeout}, func() {
			ui.Show(visible, func() { ToasterWith(ToasterProps{State: &state, BaseTimeout: &other}) })
		})
	}, 720, 450, ui.TesterOptions{ReduceMotion: true})
	r.Advance(2 * time.Second)
	if closed != 0 {
		t.Fatal("loading notification expired while the provider was detached from a viewport")
	}
	loading.Title, loading.Type = "Done", "success"
	state.Update(loading.ID, loading)
	r.Frame()
	r.Advance(400 * time.Millisecond)
	timeout = 2 * time.Second
	visible.Set(true)
	r.Frame()
	r.Advance(400 * time.Millisecond)
	if closed != 0 || len(state.Toasts()) != 1 {
		t.Fatal("viewport or provider changes discarded the captured default")
	}
	r.Advance(220 * time.Millisecond)
	if closed != 1 || len(state.Toasts()) != 0 {
		t.Fatal("completed notification did not use the timeout from when it completed")
	}
	state.Show(ui.Toast{Title: "Next"}, ToastOptions{Layout: ToastLayoutBase})
	r.Frame()
	r.Advance(1500 * time.Millisecond)
	if len(state.Toasts()) != 1 {
		t.Fatal("new notification did not inherit the provider's updated default")
	}
	r.Advance(520 * time.Millisecond)
	if len(state.Toasts()) != 0 {
		t.Fatal("new notification did not reach the provider's deadline")
	}
}
