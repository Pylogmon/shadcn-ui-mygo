package overlay

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestToasterAnnouncementPriority(t *testing.T) {
	var s ToasterState
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		limit := 1
		ToasterWith(c, ToasterProps{State: &s, VisibleToasts: &limit})
	}, 640, 300)
	r.UseScreenReader()
	s.Show(ui.Toast{Title: "Sync failed", Description: "Reconnect to continue", Action: "Retry", Timeout: -1}, ToastOptions{
		Layout: ToastLayoutBase, Priority: ToastPriorityHigh,
		Content: func(c *ui.Context) { ui.Text(c, "Custom error content") },
	})
	s.Show(ui.Toast{Description: "The connection has expired", Timeout: -1}, ToastOptions{Priority: ToastPriorityHigh})
	s.Show(ui.Toast{Title: "Draft saved", Description: "No action needed", Timeout: -1})
	r.Frame()
	if got := r.Alerts(); !slices.Equal(got, []string{"Sync failed Reconnect to continue", "The connection has expired"}) {
		t.Fatalf("assertive alerts = %q", got)
	}
	if got := r.Announcements(); !slices.Equal(got, []string{"Draft saved No action needed"}) {
		t.Fatalf("polite announcements = %q", got)
	}
	r.Advance(time.Second)
	if got := r.Alerts(); len(got) != 0 {
		t.Fatalf("idle or animated frames replayed alerts: %q", got)
	}
}

func TestToasterUrgentUpdatesAndRepeatedText(t *testing.T) {
	var s ToasterState
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		c.DisableAnimations()
		ToasterWith(c, ToasterProps{State: &s})
	}, 640, 300)
	r.UseScreenReader()
	opts := ToastOptions{Layout: ToastLayoutBase, Priority: ToastPriorityHigh}
	check := func(message string, want ...string) {
		t.Helper()
		r.Frame()
		if got := r.Alerts(); !slices.Equal(got, want) {
			t.Fatalf("%s: alerts = %q, want %q", message, got, want)
		}
		if got := r.Announcements(); len(got) != 0 {
			t.Fatalf("%s: urgent messages also announced politely: %q", message, got)
		}
	}
	model := ui.Toast{ID: "connection", Title: "Offline", Type: "error", Timeout: -1}
	s.Show(model, opts)
	s.Show(ui.Toast{ID: "separate", Title: "Offline", Timeout: -1}, opts)
	check("two distinct toasts with the same title", "Offline", "Offline")
	model.Action = "Reconnect"
	s.Update(model.ID, model)
	check("action-only update")
	model.Description = "Check the network"
	s.Update(model.ID, model)
	check("description update", "Offline Check the network")
	s.Dismiss(model.ID)
	r.Frame()
	s.Show(model, opts)
	check("same ID revived", "Offline Check the network")
}

func TestToasterUrgentDefersWhileWindowHiddenOrViewportFocused(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		name := "focused viewport"
		if hidden {
			name = "hidden window"
		}
		t.Run(name, func(t *testing.T) {
			var s ToasterState
			mounted := true
			r := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				c.DisableAnimations()
				ui.Button(c, "Return to editor")
				if mounted {
					ToasterWith(c, ToasterProps{State: &s})
				}
			}, 640, 300)
			r.UseScreenReader()
			s.Show(ui.Toast{Title: "Previous status", Timeout: -1})
			r.Frame()
			r.Announcements()
			if hidden {
				r.SetWindowHidden(true)
			} else {
				r.Key(ui.Alt, ui.KeyT)
				if !s.focusInside {
					t.Fatal("keyboard shortcut did not focus the toast viewport")
				}
			}
			opts := ToastOptions{Priority: ToastPriorityHigh}
			s.Show(ui.Toast{ID: "removed", Title: "Superseded warning", Timeout: -1}, opts)
			s.Show(ui.Toast{Title: "Action required", Timeout: -1}, opts)
			r.Frame()
			if got := r.Alerts(); len(got) != 0 {
				t.Fatalf("alerts interrupted the %s: %q", name, got)
			}
			s.Dismiss("removed")
			if hidden {
				r.SetWindowHidden(false)
			} else if err := r.Click("Return to editor"); err != nil {
				t.Fatal(err)
			}
			r.Frame()
			if got := r.Alerts(); !slices.Equal(got, []string{"Action required"}) {
				t.Fatalf("resuming announced %q, want only the live warning", got)
			}
			mounted = false
			r.Frame()
			mounted = true
			r.Frame()
			if got := r.Alerts(); len(got) != 0 {
				t.Fatalf("mounting the same queue replayed a delivered alert: %q", got)
			}
		})
	}
}

func TestToasterStateGeneratedIDSkipsExplicitIDs(t *testing.T) {
	var s ToasterState
	explicit := s.Show(ui.Toast{ID: "sonner-2", Title: "Explicit"})
	automatic := s.Show(ui.Toast{Title: "Automatic"})
	if automatic == explicit {
		t.Fatalf("automatic ID %q collided with an existing explicit ID", automatic)
	}
	s.Dismiss(automatic)
	models := s.Toasts()
	if len(models) != 1 || models[0].ID != explicit {
		t.Fatalf("dismissing generated notification affected explicit notification: %v", models)
	}
}

func TestToasterBaseAndSonnerDefaultTimeouts(t *testing.T) {
	var s ToasterState
	closed := []string{}
	s.Show(ui.Toast{ID: "sonner", Title: "Sonner", OnClose: func() { closed = append(closed, "sonner") }})
	s.Show(ui.Toast{ID: "base", Title: "Base", OnClose: func() { closed = append(closed, "base") }}, ToastOptions{Layout: ToastLayoutBase})
	p := ToasterProps{}
	r := ui.NewTesterWith(toastTestView(&s, &p), 700, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Advance(4200 * time.Millisecond)
	if !slices.Equal(closed, []string{"sonner"}) || len(s.Toasts()) != 1 || s.Toasts()[0].ID != "base" {
		t.Fatalf("mixed queue did not preserve separate four- and five-second lifetimes: closed %v, queue %v", closed, s.Toasts())
	}
	r.Advance(time.Second)
	if !slices.Equal(closed, []string{"sonner", "base"}) || len(s.Toasts()) != 0 {
		t.Fatalf("Base did not expire at its own deadline: closed %v, queue %v", closed, s.Toasts())
	}
}

func TestToasterBaseTimeoutOverridesAndDefaultChanges(t *testing.T) {
	var s ToasterState
	var zero time.Duration
	override := zero
	initial, changed := time.Second, 2*time.Second
	p := ToasterProps{BaseTimeout: &initial}
	opts := ToastOptions{Layout: ToastLayoutBase}
	s.Show(ui.Toast{ID: "old", Title: "Old default"}, opts)
	s.Show(ui.Toast{ID: "persistent", Title: "Explicit zero", Timeout: time.Millisecond}, ToastOptions{Layout: ToastLayoutBase, Timeout: &override})
	override = time.Millisecond
	r := ui.NewTesterWith(toastTestView(&s, &p), 700, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Advance(750 * time.Millisecond)
	p.BaseTimeout = &changed
	s.Show(ui.Toast{ID: "new", Title: "New default"}, opts)
	r.Frame()
	r.Advance(400 * time.Millisecond)
	ids := func() []string {
		var result []string
		for _, toast := range s.Toasts() {
			result = append(result, toast.ID)
		}
		return result
	}
	if got := ids(); !slices.Equal(got, []string{"persistent", "new"}) {
		t.Fatalf("new provider timeout changed the existing deadline or explicit zero: %v", got)
	}
	r.Advance(1800 * time.Millisecond)
	if got := ids(); !slices.Equal(got, []string{"persistent"}) {
		t.Fatalf("new toast did not use the changed default: %v", got)
	}
	p.BaseTimeout = &zero
	s.Show(ui.Toast{ID: "untimed", Title: "Provider zero"}, opts)
	s.Show(ui.Toast{ID: "timed", Title: "Explicit model", Timeout: 300 * time.Millisecond}, opts)
	r.Frame()
	r.Advance(7 * time.Second)
	if got := ids(); !slices.Equal(got, []string{"persistent", "untimed"}) {
		t.Fatalf("provider zero or explicit model override failed: %v", got)
	}
}

func TestToasterBaseUpdateKeepsDeadlineAndShowRestartsIt(t *testing.T) {
	for _, action := range []string{"update", "show", "explicit timeout", "loading completion"} {
		t.Run(action, func(t *testing.T) {
			var s ToasterState
			lifetime := time.Second
			p := ToasterProps{BaseTimeout: &lifetime}
			opts := ToastOptions{Layout: ToastLayoutBase}
			model := ui.Toast{ID: "task", Title: "Before"}
			if action == "loading completion" {
				model.Type = "loading"
			}
			s.Show(model, opts)
			r := ui.NewTesterWith(toastTestView(&s, &p), 700, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r.Advance(750 * time.Millisecond)
			identity := s.entries[0]
			model.Title = "After"
			switch action {
			case "show":
				s.Show(model, opts)
			case "explicit timeout":
				opts.Timeout = &lifetime
				s.Update(model.ID, model, opts)
			case "loading completion":
				model.Type = "success"
				s.Update(model.ID, model)
			default:
				s.Update(model.ID, model)
			}
			r.Frame()
			if len(s.entries) != 1 || s.entries[0] != identity || s.entries[0].model.Title != "After" {
				t.Fatal("update replaced the live card or failed to update its title")
			}
			r.Advance(350 * time.Millisecond)
			if alive := len(s.Toasts()) > 0; alive != (action != "update") {
				t.Fatalf("%s produced the wrong deadline: queue %v", action, s.Toasts())
			}
			r.Advance(750 * time.Millisecond)
			if len(s.Toasts()) != 0 {
				t.Fatal("refreshed timer did not expire")
			}
		})
	}
}

func TestToasterBaseDoesNotReviveOnLateUpdate(t *testing.T) {
	for _, afterClose := range []bool{false, true} {
		var s ToasterState
		closed := 0
		opts := ToastOptions{Layout: ToastLayoutBase}
		p := ToasterProps{}
		s.Show(ui.Toast{ID: "task", Title: "Loading", Type: "loading", OnClose: func() { closed++ }}, opts)
		r := ui.NewTesterWith(toastTestView(&s, &p), 700, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		s.Dismiss("task")
		if afterClose {
			r.Frame()
		}
		if s.Update("task", ui.Toast{Title: "Finished", Type: "success"}) {
			t.Fatalf("late update revived a dismissed Base toast (after frame: %v)", afterClose)
		}
		r.Frame()
		if closed != 1 || len(s.Toasts()) != 0 {
			t.Fatalf("dismissal was not delivered exactly once: closed %d, queue %v", closed, s.Toasts())
		}
		s.Show(ui.Toast{ID: "task", Title: "New task", Timeout: -1}, opts)
		r.Frame()
		if len(s.Toasts()) != 1 || s.Toasts()[0].Title != "New task" || closed != 1 {
			t.Fatalf("explicit Show did not start a fresh notification: closed %d, queue %v", closed, s.Toasts())
		}
	}
}

func TestToasterStateReopensSameIDBeforeAndDuringRemoval(t *testing.T) {
	for _, duringRemoval := range []bool{false, true} {
		t.Run(map[bool]string{false: "pending", true: "closing"}[duringRemoval], func(t *testing.T) {
			var s ToasterState
			closed := 0
			s.Show(ui.Toast{ID: "same", Title: "Old", Timeout: -1, OnClose: func() { closed++ }})
			r := ui.NewTester(func(c *ui.Context) { s.advance(c, ToasterProps{}, false, false, true) }, 300, 100)
			identity := s.entries[0]
			key := identity.key
			s.Dismiss("same")
			if duringRemoval {
				r.Frame()
			}
			s.Show(ui.Toast{ID: "same", Title: "New", Timeout: -1})
			r.Frame()
			r.Advance(time.Second)
			if len(s.entries) != 1 || s.entries[0] != identity || s.entries[0].key != key {
				t.Fatalf("same-ID reopen lost its entry identity or created a duplicate: %v", s.entries)
			}
			models := s.Toasts()
			if len(models) != 1 || models[0].Title != "New" {
				t.Fatalf("reopened model disappeared: %v", models)
			}
			wantClosed := 0
			if duringRemoval {
				wantClosed = 1
			}
			if closed != wantClosed {
				t.Fatalf("old close callback ran %d times, want %d", closed, wantClosed)
			}
		})
	}
}

func TestToasterStateUpdateAnnouncesChangedText(t *testing.T) {
	var s ToasterState
	s.Show(ui.Toast{ID: "upload", Title: "Uploading", Type: "loading"})
	r := ui.NewTester(func(c *ui.Context) { s.advance(c, ToasterProps{}, false, false, true) }, 300, 100)
	r.Announcements()
	if !s.Update("upload", ui.Toast{Title: "Upload complete", Description: "3 files saved", Type: "success"}) {
		t.Fatal("existing notification was not updated")
	}
	r.Frame()
	got := strings.Join(r.Announcements(), " ")
	if !strings.Contains(got, "Upload complete") || !strings.Contains(got, "3 files saved") {
		t.Fatalf("updated text was not announced: %q", got)
	}
}

func TestToasterStateRemovalReleasesEntryReferences(t *testing.T) {
	var s ToasterState
	s.Show(ui.Toast{ID: "old", Title: "Old", Timeout: -1, OnClose: func() {}})
	r := ui.NewTester(func(c *ui.Context) { s.advance(c, ToasterProps{}, false, false, true) }, 300, 100)
	backing := s.entries[:cap(s.entries)]
	s.Dismiss("old")
	r.Frame()
	r.Advance(250 * time.Millisecond)
	if len(s.entries) != 0 {
		t.Fatal("closed notification was not removed")
	}
	if backing[0] != nil {
		t.Fatal("removed notification still retained its callbacks in the slice backing array")
	}
}

func TestToasterStateCloseCallbackCanReopenSameID(t *testing.T) {
	var s ToasterState
	closed := 0
	s.Show(ui.Toast{ID: "same", Title: "Old", Timeout: time.Second, OnClose: func() {
		closed++
		s.Show(ui.Toast{ID: "same", Title: "New", Timeout: -1})
	}})
	r := ui.NewTester(func(c *ui.Context) { s.advance(c, ToasterProps{}, false, false, true) }, 300, 100)
	r.Advance(time.Second)
	r.Advance(250 * time.Millisecond)
	r.Advance(time.Second)
	models := s.Toasts()
	if closed != 1 || len(models) != 1 || models[0].Title != "New" {
		t.Fatalf("close callback reentry replayed or lost the new notification: closed=%d models=%v", closed, models)
	}
}

func TestToasterStatePauseKeepsRemainingDuration(t *testing.T) {
	var s ToasterState
	pause := false
	s.Show(ui.Toast{ID: "saved", Title: "Saved", Timeout: time.Second})
	r := ui.NewTester(func(c *ui.Context) { s.advance(c, ToasterProps{}, pause, pause, true) }, 300, 100)
	r.Advance(500 * time.Millisecond)
	pause = true
	r.Frame()
	r.Advance(10 * time.Second)
	if len(s.Toasts()) != 1 {
		t.Fatal("paused notification expired")
	}
	pause = false
	r.Frame()
	r.Advance(450 * time.Millisecond)
	if len(s.Toasts()) != 1 {
		t.Fatal("remaining duration was discarded")
	}
	r.Advance(60 * time.Millisecond)
	if len(s.Toasts()) != 0 {
		t.Fatal("notification did not expire after its remaining duration")
	}
}

func TestToasterStateViewportRemountStartsFreshLifetime(t *testing.T) {
	var s ToasterState
	mounted := true
	s.Show(ui.Toast{ID: "saved", Title: "Saved", Timeout: time.Second})
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		if mounted {
			ToasterWith(c, ToasterProps{State: &s})
		}
	}, 640, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Advance(750 * time.Millisecond)
	mounted = false
	r.Frame()
	r.Advance(5 * time.Second)
	mounted = true
	r.Frame()
	if len(s.Toasts()) != 1 {
		t.Fatal("unmounted wall-clock time expired the caller-owned notification on remount")
	}
	r.Advance(900 * time.Millisecond)
	if len(s.Toasts()) != 1 {
		t.Fatal("remounted notification did not receive a fresh lifetime")
	}
	r.Advance(110 * time.Millisecond)
	if len(s.Toasts()) != 0 {
		t.Fatal("remounted notification did not expire after its fresh lifetime")
	}
}

func TestBaseToastViewportRemountKeepsDeadlineAndAnnouncement(t *testing.T) {
	var state ToasterState
	show := true
	closed := 0
	state.Show(ui.Toast{ID: "base", Title: "Base toast", Timeout: time.Second}, ToastOptions{
		Layout: ToastLayoutBase, OnAutoClose: func(ui.Toast) { closed++ },
	})
	r := ui.NewTesterWith(func(c *ui.Context) {
		if show {
			ToasterWith(c, ToasterProps{State: &state})
		}
	}, 640, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if len(r.Announcements()) != 1 {
		t.Fatal("initial Base toast was not announced")
	}
	r.Advance(600 * time.Millisecond)
	show = false
	r.Frame()
	r.Advance(250 * time.Millisecond)
	show = true
	r.Frame()
	if closed != 0 || len(state.Toasts()) != 1 || len(r.Announcements()) != 0 {
		t.Fatalf("remount should preserve the deadline and avoid replay: closed=%d active=%v", closed, state.Toasts())
	}
	r.Advance(100 * time.Millisecond)
	if closed != 0 {
		t.Fatal("remounted Base toast expired before the original deadline")
	}
	r.Advance(65 * time.Millisecond)
	if closed != 1 || len(state.Toasts()) != 0 {
		t.Fatalf("remount restarted the Base timer: closed=%d active=%v", closed, state.Toasts())
	}
}

func TestToasterStatePendingDismissSurvivesViewportRemount(t *testing.T) {
	var s ToasterState
	mounted := true
	closed, dismissed := 0, 0
	s.Show(ui.Toast{ID: "old", Title: "Old", Timeout: -1, OnClose: func() { closed++ }}, ToastOptions{
		OnDismiss: func(ui.Toast) { dismissed++ },
	})
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		if mounted {
			ToasterWith(c, ToasterProps{State: &s})
		}
	}, 640, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Announcements()
	mounted = false
	r.Frame()
	s.Dismiss("old")
	r.Advance(time.Second)
	if closed != 0 || dismissed != 0 {
		t.Fatal("unmounted viewport executed callbacks without a live build")
	}
	mounted = true
	r.Frame()
	r.Advance(time.Second)
	if closed != 1 || dismissed != 1 || len(s.Toasts()) != 0 {
		t.Fatalf("pending dismissal replayed or was lost on remount: close=%d dismiss=%d models=%v", closed, dismissed, s.Toasts())
	}
	if got := r.Announcements(); len(got) != 0 {
		t.Fatalf("already dismissed notification was announced on remount: %q", got)
	}
}

func TestToasterStateNativeLoadingUpdateAnnouncesCompletionOnce(t *testing.T) {
	var s ToasterState
	s.Show(ui.Toast{ID: "upload", Title: "Uploading", Type: "loading"})
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		ToasterWith(c, ToasterProps{State: &s})
	}, 640, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Announcements()
	s.Update("upload", ui.Toast{Title: "Upload complete", Description: "3 files saved", Type: "success"})
	r.Frame()
	got := strings.Join(r.Announcements(), " ")
	if strings.Count(got, "Upload complete") != 1 || strings.Count(got, "3 files saved") != 1 {
		t.Fatalf("native update did not announce the completion exactly once: %q", got)
	}
	r.Frame()
	if got := r.Announcements(); len(got) != 0 {
		t.Fatalf("idle build replayed the completion announcement: %q", got)
	}
}

func TestToasterStateUpdateKeepsOrderOptionsAndIndependentSnapshot(t *testing.T) {
	var s ToasterState
	closeButton, dismissible := false, false
	s.Show(ui.Toast{ID: "first", Title: "First", Timeout: -1}, ToastOptions{
		Position: ToastTopLeft, CloseButton: &closeButton, Dismissible: &dismissible, Cancel: "Keep editing",
	})
	s.Show(ui.Toast{ID: "second", Title: "Second", Timeout: -1})
	first := s.entries[0]
	if !s.Update("first", ui.Toast{ID: "ignored", Title: "Updated", Timeout: -1}) {
		t.Fatal("existing ID was not updated")
	}
	models := s.Toasts()
	if len(models) != 2 || models[0].ID != "first" || models[0].Title != "Updated" || models[1].ID != "second" || s.entries[0] != first {
		t.Fatalf("update changed the ID, queue position, or identity: %v", models)
	}
	options := first.options
	if options.Position != ToastTopLeft || options.Cancel != "Keep editing" || toastBool(options.CloseButton, true) || toastBool(options.Dismissible, true) {
		t.Fatalf("omitted options did not retain explicit false overrides: %+v", options)
	}
	models[0].Title = "Changed snapshot"
	if got := s.Toasts()[0].Title; got != "Updated" {
		t.Fatalf("changing the returned snapshot changed live state: %q", got)
	}
	if s.Update("missing", ui.Toast{Title: "Unexpected"}) {
		t.Fatal("updating a missing ID created a notification")
	}
	s.Update("first", ui.Toast{Title: "Cleared options", Timeout: -1}, ToastOptions{})
	if first.options.Cancel != "" || first.options.Position != "" {
		t.Fatal("explicit empty options did not clear prior overrides")
	}
}

func TestToasterStateDismissAllReentrantShowPreservesFreshNotification(t *testing.T) {
	var s ToasterState
	closed, dismissed, automatic := 0, 0, 0
	s.Show(ui.Toast{ID: "first", Title: "First", Timeout: -1, OnClose: func() {
		closed++
		s.Show(ui.Toast{ID: "fresh", Title: "Fresh", Timeout: -1})
	}}, ToastOptions{OnDismiss: func(ui.Toast) { dismissed++ }, OnAutoClose: func(ui.Toast) { automatic++ }})
	s.Show(ui.Toast{ID: "second", Title: "Second", Timeout: -1, OnClose: func() { closed++ }}, ToastOptions{
		OnDismiss: func(ui.Toast) { dismissed++ }, OnAutoClose: func(ui.Toast) { automatic++ },
	})
	r := ui.NewTester(func(c *ui.Context) { s.advance(c, ToasterProps{}, false, false, true) }, 300, 100)
	s.Dismiss("")
	r.Frame()
	r.Advance(time.Second)
	models := s.Toasts()
	if closed != 2 || dismissed != 2 || automatic != 0 || len(models) != 1 || models[0].ID != "fresh" {
		t.Fatalf("dismiss-all captured future notifications or replayed callbacks: close=%d dismiss=%d auto=%d models=%v", closed, dismissed, automatic, models)
	}
}

func TestToasterStateSameIDUpdateKeepsNativeActionFocus(t *testing.T) {
	var s ToasterState
	s.Show(ui.Toast{ID: "saved", Title: "Saved", Timeout: -1, Action: "Undo"}, ToastOptions{
		Action: func(event *ToastActionEvent) { event.PreventDefault() },
	})
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		ToasterWith(c, ToasterProps{State: &s})
	}, 640, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := r.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if !r.Focused("Undo") {
		t.Fatal("actual native action did not receive focus")
	}
	s.Show(ui.Toast{ID: "saved", Title: "Updated", Timeout: -1, Action: "Undo"})
	r.Frame()
	if !r.Focused("Undo") {
		t.Fatal("same-ID update replaced the focused native action")
	}
	if len(s.Toasts()) != 1 || s.Toasts()[0].Title != "Updated" {
		t.Fatal("same-ID update did not replace the actual model")
	}
}
