package gallery

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func toastSourceTester(base bool) (*State, *ui.Tester) {
	s := New()
	s.Page, s.Config.NativeMenus = "overlays", true
	r := ui.NewTesterWith(func() {
		c := ui.Current()
		s.Theme.Apply()
		theme.ScopeFrom(func() *theme.Tokens {
			signalField(&s.appearanceChanged).Get()
			return s.Config.Tokens(c.Theme().Dark)
		}).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			if s.Page == "overlays" {
				if base {
					s.baseToastCompositions.view(s, true)
				} else {
					s.sonnerCompositions.view(s, false)
				}
			}
			s.notificationViewport()
		})
	}, 900, 540, ui.TesterOptions{ReduceMotion: true})
	return s, r
}

func clearToastSource(s *State, r *ui.Tester) {
	s.toastPreview.Dismiss("")
	r.MoveTo(ui.Point{X: 15, Y: 210})
	r.Frame()
	r.Advance(250 * time.Millisecond)
}

func TestCreatorBaseToastSourceConfigurations(t *testing.T) {
	s, r := toastSourceTester(true)
	choose := func(option string) {
		t.Helper()
		chooseRouteComposition(t, r, "Toast configuration", option)
	}
	for _, sample := range []struct {
		option, description string
		undo                bool
	}{
		{"Toast with Undo (docs)", baseToastDescription, true},
		{"Toast usage (docs)", baseToastDescription, false},
		{"Toast Action (docs)", "", true},
		{"Create: Basic Toast", baseToastDescription, false},
		{"Create: Toast with Action", "You can undo this action.", true},
	} {
		choose(sample.option)
		clickRouteComposition(t, r, ui.RoleButton, "Show Toast")
		queue := s.toastPreview.Toasts()
		if len(queue) != 1 || queue[0].Title != baseToastTitle || queue[0].Description != sample.description {
			t.Fatalf("%s changed source content: %v", sample.option, queue)
		}
		root := routeCompositionAccess(t, r, ui.RoleListItem, baseToastTitle).Bounds
		close := routeCompositionAccess(t, r, ui.RoleButton, "Close toast").Bounds
		if close.X < root.X || close.X+close.W > root.X+root.W || root.X+root.W != 884 {
			t.Fatalf("%s: expected a Base toast with its close control inside: root=%v close=%v", sample.option, root, close)
		}
		_, hasUndo := r.AccessByRole(ui.RoleButton, "Undo")
		if hasUndo != sample.undo {
			t.Fatalf("%s: expected an Undo action=%t", sample.option, sample.undo)
		}
		if hasUndo {
			clickRouteComposition(t, r, ui.RoleButton, "Undo")
			if sample.option == "Create: Toast with Action" {
				routeCompositionAccess(t, r, ui.RoleListItem, "Event creation undone.")
			} else if len(s.toastPreview.Toasts()) != 0 {
				t.Fatal("Undo did not dismiss its source notification")
			}
		}
		clearToastSource(s, r)
	}
	choose("Toast Types (docs)")
	for _, entry := range toastSourceTypes {
		clickRouteComposition(t, r, ui.RoleButton, entry.button)
		queue := s.toastPreview.Toasts()
		if len(queue) != 1 || queue[0].Title != "" || queue[0].Description != entry.baseText || queue[0].Type != entry.kind {
			t.Fatalf("%s did not show its description-only source toast: %v", entry.button, queue)
		}
		routeCompositionAccess(t, r, ui.RoleListItem, entry.baseText)
		clearToastSource(s, r)
	}
	for _, option := range []string{"Toast Promise (docs)", "Create: Toast Promise"} {
		choose(option)
		clickRouteComposition(t, r, ui.RoleButton, "Create Event")
		before := routeCompositionAccess(t, r, ui.RoleListItem, "Creating event…").Bounds
		id := s.toastPreview.Toasts()[0].ID
		r.MoveTo(ui.Point{X: 15, Y: 210})
		r.Advance(1900 * time.Millisecond)
		if queue := s.toastPreview.Toasts(); len(queue) != 1 || queue[0].Type != "loading" {
			t.Fatalf("%s completed prematurely: %v", option, queue)
		}
		r.Advance(120 * time.Millisecond)
		after := routeCompositionAccess(t, r, ui.RoleListItem, "Event created.").Bounds
		if queue := s.toastPreview.Toasts(); len(queue) != 1 || queue[0].ID != id || queue[0].Type != "success" || before.X != after.X {
			t.Fatalf("%s replaced the loading identity rather than updating it: %v", option, queue)
		}
		clearToastSource(s, r)
	}
	clickRouteComposition(t, r, ui.RoleButton, "Create Event")
	clickRouteComposition(t, r, ui.RoleButton, "Close toast")
	r.Advance(3 * time.Second)
	if len(s.baseToastCompositions.jobs) != 0 || len(s.toastPreview.Toasts()) != 0 {
		t.Fatal("a completed task revived a previously dismissed loading toast")
	}
}

func TestCreatorToastAnnouncementPriority(t *testing.T) {
	for _, locale := range []string{LocaleEnglish, LocaleChinese} {
		t.Run(locale, func(t *testing.T) {
			_, r := toastSourceTester(true)
			r.SetLocale(locale)
			r.UseScreenReader()
			translate := func(source string) string { return messages.Format(locale, source, nil) }
			chooseRouteComposition(t, r, translate("Toast configuration"), translate("Toast announcement priority"))
			r.Announcements()
			r.Alerts()
			message := translate(toastPriorityTitle) + " " + translate(toastPriorityMessage)
			clickRouteComposition(t, r, ui.RoleButton, translate("Show polite notification"))
			if got := strings.Join(r.Announcements(), " "); strings.Count(got, message) != 1 || len(r.Alerts()) != 0 {
				t.Fatalf("polite example did not deliver one status: %q", got)
			}
			clickRouteComposition(t, r, ui.RoleButton, translate("Show urgent alert"))
			if got := r.Alerts(); len(got) != 1 || got[0] != message {
				t.Fatalf("urgent example did not deliver one alert: %q", got)
			}
			if got := strings.Join(r.Announcements(), " "); strings.Contains(got, message) {
				t.Fatalf("urgent example replayed in the polite lane: %q", got)
			}
		})
	}
}

func TestCreatorBaseToastUndoByKeyboard(t *testing.T) {
	s, r := toastSourceTester(true)
	clickRouteComposition(t, r, ui.RoleButton, "Show Toast")
	r.Key(0, ui.KeyF6)
	if region := routeCompositionAccess(t, r, ui.RoleRegion, "Notifications"); !region.Focused || !strings.Contains(region.KeyShortcuts, "F6") {
		t.Fatalf("F6 did not focus the advertised Base region: %+v", region)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused(baseToastTitle) {
		t.Fatal("Tab did not enter the visible Base toast")
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Undo") {
		t.Fatal("Tab did not reach the Base toast action")
	}
	preset := s.Config
	preset.Style = theme.StyleSera
	if err := s.ApplyPreset(preset); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if action := routeCompositionAccess(t, r, ui.RoleButton, "Undo"); !action.Focused || math.Abs(float64(action.Bounds.H-36)) > .01 || !r.HasText("UNDO") {
		t.Fatalf("theme switch did not retain and restyle the focused toast action: %+v", action)
	}
	r.Key(0, ui.KeyEnter)
	if len(s.toastPreview.Toasts()) != 0 || !r.Focused("Show Toast") {
		t.Fatal("keyboard Undo did not close the notification and return to its trigger")
	}
}

func TestCreatorBaseToastDefaultLifetime(t *testing.T) {
	s, r := toastSourceTester(true)
	chooseRouteComposition(t, r, "Toast configuration", "Toast usage (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Show Toast")
	r.MoveTo(ui.Point{X: 15, Y: 210})
	r.Advance(4200 * time.Millisecond)
	if len(s.toastPreview.Toasts()) != 1 || !r.HasText(baseToastTitle) {
		t.Fatal("the Base example did not use the five-second lifetime")
	}
	r.Advance(time.Second)
	if len(s.toastPreview.Toasts()) != 0 {
		t.Fatal("the Base example did not expire at its own deadline")
	}
}

func TestCreatorSonnerSourceConfigurations(t *testing.T) {
	s, r := toastSourceTester(false)
	choose := func(option string) {
		t.Helper()
		chooseRouteComposition(t, r, "Sonner configuration", option)
	}
	for _, sample := range []struct {
		option, title, desc string
	}{
		{"Sonner with Undo (docs)", sonnerToastTitle, "Sunday, December 03, 2023 at 9:00 AM"},
		{"Sonner usage (docs)", sonnerToastTitle + ".", ""},
		{"Sonner Description (docs)", sonnerToastTitle, sonnerDescriptionText},
		{"Create: Basic Sonner", sonnerToastTitle, ""},
		{"Create: Sonner with Description", sonnerToastTitle, sonnerDescriptionText},
	} {
		choose(sample.option)
		clickRouteComposition(t, r, ui.RoleButton, "Show Toast")
		queue := s.toastPreview.Toasts()
		if len(queue) != 1 || queue[0].Title != sample.title || queue[0].Description != sample.desc {
			t.Fatalf("%s changed source title or description: %v", sample.option, queue)
		}
		if _, close := r.AccessByRole(ui.RoleButton, "Close toast"); close {
			t.Fatal("Sonner gained the Base default close button")
		}
		if sample.option == "Sonner with Undo (docs)" {
			clickRouteComposition(t, r, ui.RoleButton, "Undo")
			if !r.HasText("Undo selected") || len(s.toastPreview.Toasts()) != 0 {
				t.Fatal("Sonner Undo did not report its local action and dismiss")
			}
		}
		clearToastSource(s, r)
	}
	choose("Sonner Types (docs)")
	for _, entry := range toastSourceTypes {
		clickRouteComposition(t, r, ui.RoleButton, entry.button)
		if queue := s.toastPreview.Toasts(); len(queue) != 1 || queue[0].Title != entry.sonnerText || queue[0].Type != entry.kind {
			t.Fatalf("%s did not create the matching source status: %v", entry.button, queue)
		}
		clearToastSource(s, r)
	}
	clickRouteComposition(t, r, ui.RoleButton, "Promise")
	id := s.toastPreview.Toasts()[0].ID
	routeCompositionAccess(t, r, ui.RoleListItem, "Loading...")
	s.Page = "text-layout"
	r.Frame()
	r.Advance(2050 * time.Millisecond)
	if queue := s.toastPreview.Toasts(); len(queue) != 1 || queue[0].Title != sonnerToastTitle || queue[0].Type != "success" || queue[0].ID != id {
		t.Fatalf("visiting a different page interrupted the app-owned promise: %v", queue)
	}
	s.Page = "overlays"
	r.Frame()
	clearToastSource(s, r)
	choose("Sonner Position (docs)")
	for _, position := range toastSourcePositions {
		clickRouteComposition(t, r, ui.RoleButton, position.label)
		bounds := routeCompositionAccess(t, r, ui.RoleListItem, sonnerToastTitle).Bounds
		switch {
		case strings.HasSuffix(string(position.value), "left"):
			if bounds.X != 24 {
				t.Fatalf("%s: incorrect left offset %v", position.label, bounds)
			}
		case strings.HasSuffix(string(position.value), "center"):
			if bounds.X+bounds.W/2 != 450 {
				t.Fatalf("%s: incorrect center %v", position.label, bounds)
			}
		default:
			if bounds.X+bounds.W != 876 {
				t.Fatalf("%s: incorrect right offset %v", position.label, bounds)
			}
		}
		top := strings.HasPrefix(string(position.value), "top")
		if top && bounds.Y != 24 || !top && bounds.Y+bounds.H != 516 {
			t.Fatalf("%s: incorrect vertical offset %v", position.label, bounds)
		}
		clearToastSource(s, r)
	}
}
