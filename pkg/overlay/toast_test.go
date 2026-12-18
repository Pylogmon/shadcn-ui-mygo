package overlay

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestToasterDefaultDoesNotAddCloseButton(t *testing.T) {
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Current().Post(func() { Toast(ui.Toast{ID: "sample", Title: "Saved", Timeout: -1}) })
		Toaster()
	}, 500, 220, ui.TesterOptions{ReduceMotion: true})
	if !r.HasText("Saved") {
		t.Fatal("native toast missing")
	}
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleButton && (node.Name == "Dismiss notification" || node.Name == "Close toast") {
			t.Fatal("source default unexpectedly included a close button")
		}
	}
}

func TestToasterOrdinaryErrorUsesPopoverSurfaceAndNormalText(t *testing.T) {
	tokens := theme.Light()
	tokens.Popover = style.RGB(245, 235, 215)
	tokens.PopoverForeground = style.RGB(25, 70, 120)
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Current().Post(func() { Toast(ui.Toast{ID: "error", Title: "Failed", Type: "error", Timeout: -1}) })
			Toaster()
		})
	}, 500, 220, ui.TesterOptions{ReduceMotion: true})
	toast, ok := r.AccessByRole(ui.RoleStatus, "Failed")
	if !ok {
		t.Fatal("native status missing")
	}
	pixel := r.Image().RGBAAt(int(toast.Bounds.X+8), int(toast.Bounds.Y+toast.Bounds.H/2))
	want := color.RGBA{R: tokens.Popover.R, G: tokens.Popover.G, B: tokens.Popover.B, A: 255}
	if pixel != want {
		t.Fatalf("ordinary source error did not use Popover: got=%v want=%v", pixel, want)
	}
}

func toastTestView(state *ToasterState, props *ToasterProps) func() {
	return func() { theme.Apply(); p := *props; p.State = state; ToasterWith(p) }
}
func toastTestNode(t *testing.T, r *ui.Tester, title string) ui.AccessInfo {
	t.Helper()
	n, ok := r.AccessByRole(ui.RoleListItem, title)
	if !ok {
		t.Fatalf("missing toast %q: %+v", title, r.AccessAll())
	}
	return n
}
func TestToasterAppQueueVisibleLimitAndExpandedActualHeights(t *testing.T) {
	var state ToasterState
	limit := 5
	gap := float32(19)
	p := ToasterProps{VisibleToasts: &limit, Gap: &gap, Expand: true}
	for i := 0; i < 5; i++ {
		state.Show(ui.Toast{Title: fmt.Sprintf("Notice %d", i), Description: strings.Repeat("Long description ", i+1), Timeout: -1})
	}
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 1000, ui.TesterOptions{ReduceMotion: true})
	r.Advance(50 * time.Millisecond)
	var last ui.AccessInfo
	for i := 4; i >= 0; i-- {
		n := toastTestNode(t, r, fmt.Sprintf("Notice %d", i))
		if i < 4 && math.Abs(float64(last.Bounds.Y-n.Bounds.Y-n.Bounds.H-gap)) > 1 {
			t.Fatalf("actual heights/gap overlap: newer=%+v older=%+v", last.Bounds, n.Bounds)
		}
		last = n
	}
	if len(state.Toasts()) != 5 {
		t.Fatal("app queue inherited native fixed cap")
	}
}
func TestToasterAppPositionsOffsetsAndMobile(t *testing.T) {
	for _, pos := range []ToastPosition{ToastTopLeft, ToastTopCenter, ToastTopRight, ToastBottomLeft, ToastBottomCenter, ToastBottomRight} {
		t.Run(string(pos), func(t *testing.T) {
			var state ToasterState
			state.Show(ui.Toast{Title: "Position", Timeout: -1})
			offset := ToastInsets{31, 37, 41, 43}
			p := ToasterProps{Position: pos, Offset: &offset}
			r := ui.NewTesterWith(toastTestView(&state, &p), 900, 600, ui.TesterOptions{ReduceMotion: true})
			r.Advance(30 * time.Millisecond)
			b := toastTestNode(t, r, "Position").Bounds
			if strings.HasPrefix(string(pos), "top") {
				if b.Y != 31 {
					t.Fatal(b)
				}
			} else if b.Y+b.H != 559 {
				t.Fatal(b)
			}
			if strings.HasSuffix(string(pos), "left") {
				if b.X != 43 {
					t.Fatal(b)
				}
			} else if strings.HasSuffix(string(pos), "right") {
				if b.X+b.W != 863 {
					t.Fatal(b)
				}
			} else if math.Abs(float64(b.X+b.W/2-450)) > .1 {
				t.Fatal(b)
			}
			r.Resize(500, 600)
			r.Advance(30 * time.Millisecond)
			b = toastTestNode(t, r, "Position").Bounds
			if b.X != 16 || b.W != 468 {
				t.Fatalf("mobile width/offset %+v", b)
			}
		})
	}
}
func TestToasterTimersPauseHiddenWithoutInactiveConflation(t *testing.T) {
	var state ToasterState
	p := ToasterProps{}
	auto, dismiss, close := 0, 0, 0
	state.Show(ui.Toast{Title: "Timed", Timeout: time.Second, OnClose: func() { close++ }}, ToastOptions{OnAutoClose: func(ui.Toast) { auto++ }, OnDismiss: func(ui.Toast) { dismiss++ }})
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	r.Advance(300 * time.Millisecond)
	r.SetWindowHidden(true)
	r.Advance(10 * time.Second)
	if len(state.Toasts()) != 1 {
		t.Fatal("hidden lifetime aged")
	}
	r.SetWindowHidden(false)
	r.Advance(500 * time.Millisecond)
	if len(state.Toasts()) != 1 {
		t.Fatal("remaining visible lifetime lost")
	}
	r.Advance(500 * time.Millisecond)
	if len(state.Toasts()) != 0 || auto != 1 || dismiss != 0 || close != 1 {
		t.Fatalf("auto=%d dismiss=%d close=%d queue=%d", auto, dismiss, close, len(state.Toasts()))
	}
	state.Show(ui.Toast{Title: "Inactive", Timeout: time.Second})
	r.Advance(30 * time.Millisecond)
	r.SetWindowActive(false)
	r.Advance(1500 * time.Millisecond)
	if len(state.Toasts()) != 0 {
		t.Fatal("inactive window incorrectly treated as hidden")
	}
}

func TestToasterOnlyBasePausesWhileWindowInactive(t *testing.T) {
	var s ToasterState
	var closed []string
	opts := ToastOptions{Layout: ToastLayoutBase}
	show := func(id string, options ...ToastOptions) {
		s.Show(ui.Toast{ID: id, Title: id, Timeout: time.Second, OnClose: func() { closed = append(closed, id) }}, options...)
	}
	show("Sonner")
	show("Original Base", opts)
	p := ToasterProps{}
	r := ui.NewTesterWith(toastTestView(&s, &p), 700, 400, ui.TesterOptions{ReduceMotion: true})
	r.Advance(300 * time.Millisecond)
	r.SetWindowActive(false)
	r.Advance(2 * time.Second)
	if !slices.Equal(closed, []string{"Sonner"}) {
		t.Fatalf("inactive window did not pause Base independently: %v", closed)
	}
	show("Late Base", opts)
	loading := ui.Toast{ID: "Finished while inactive", Title: "Working", Type: "loading", Timeout: time.Second,
		OnClose: func() { closed = append(closed, "Finished while inactive") }}
	s.Show(loading, opts)
	r.Frame()
	r.Advance(500 * time.Millisecond)
	loading.Title, loading.Type = "Finished", "success"
	s.Update(loading.ID, loading)
	r.Frame()
	r.Advance(1500 * time.Millisecond)
	if len(s.Toasts()) != 3 {
		t.Fatalf("new or completed Base toast used its timer while inactive: %v", closed)
	}
	r.SetWindowActive(true)
	r.Advance(620 * time.Millisecond)
	if len(s.Toasts()) != 3 {
		t.Fatal("Base expired before its remaining time elapsed")
	}
	r.Advance(150 * time.Millisecond)
	if !slices.Equal(closed, []string{"Sonner", "Original Base"}) {
		t.Fatalf("resuming did not use the old toast's remaining time: %v", closed)
	}
	r.Advance(300 * time.Millisecond)
	if !slices.Equal(closed, []string{"Sonner", "Original Base", "Late Base", "Finished while inactive"}) {
		t.Fatalf("new and completed toasts did not use their entire timers on resume: %v", closed)
	}
}

func TestToasterBaseTimerTracksKeyboardFocusAndPointerLeave(t *testing.T) {
	for _, keyboard := range []bool{true, false} {
		t.Run(fmt.Sprintf("keyboard=%v", keyboard), func(t *testing.T) {
			var s ToasterState
			s.Show(ui.Toast{Title: "Base timer", Action: "Inspect", Timeout: time.Second}, ToastOptions{
				Layout: ToastLayoutBase,
				Action: func(e *ToastActionEvent) { e.PreventDefault() },
			})
			r := ui.NewTesterWith(func() {
				theme.Apply()
				ui.Button("Editor")
				ToasterWith(ToasterProps{State: &s})
			}, 700, 400, ui.TesterOptions{ReduceMotion: true})
			click := func(label string) {
				t.Helper()
				if err := r.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			if keyboard {
				click("Editor")
				r.Key(0, ui.KeyTab)
				if !r.Focused("Base timer") {
					t.Fatal("Tab did not enter the Base toast")
				}
			} else {
				click("Inspect")
			}
			r.MoveTo(ui.Point{X: 20, Y: 200})
			r.Advance(1500 * time.Millisecond)
			if alive := len(s.Toasts()) == 1; alive != keyboard {
				t.Fatalf("timer used the wrong focus transition (keyboard %t): %v", keyboard, s.Toasts())
			}
			if keyboard {
				click("Editor")
				r.Advance(1100 * time.Millisecond)
				if len(s.Toasts()) != 0 {
					t.Fatal("Base timer did not resume when focus left the viewport")
				}
			}
		})
	}
}

func TestToasterBaseLayoutKeepsInlineControlsAndDescriptionName(t *testing.T) {
	var state ToasterState
	props := ToasterProps{}
	state.Show(ui.Toast{Description: "Description only", Action: "Undo", Timeout: -1}, ToastOptions{Layout: ToastLayoutBase})
	r := ui.NewTesterWith(toastTestView(&state, &props), 800, 400, ui.TesterOptions{ReduceMotion: true})
	notice := toastTestNode(t, r, "Description only").Bounds
	find := func(label string) ui.Rect {
		t.Helper()
		button, ok := r.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing toast button %q", label)
		}
		return button.Bounds
	}
	action, close := find("Undo"), find("Close toast")
	if notice.W != 384 || notice.X+notice.W != 784 || notice.Y+notice.H != 384 ||
		action.H != 32 || close.H != 32 || action.X >= close.X || close.X+close.W > notice.X+notice.W {
		t.Fatalf("Base toast did not use its source width and inline controls: toast=%v action=%v close=%v", notice, action, close)
	}
	sonnerID := state.Show(ui.Toast{Title: "Shared lane", Timeout: -1})
	r.Frame()
	if toastTestNode(t, r, "Shared lane").Bounds.W != 356 {
		t.Fatal("a mixed lane stopped using the existing Sonner viewport dimensions")
	}
	state.Dismiss(sonnerID)
	r.Advance(250 * time.Millisecond)
	r.SetDirection(ui.RightToLeft)
	r.Resize(600, 400)
	notice = toastTestNode(t, r, "Description only").Bounds
	action, close = find("Undo"), find("Close toast")
	if notice.X != 108 || close.X < notice.X || close.X+close.W > action.X {
		t.Fatalf("Base toast did not center or move the inline close to RTL end: toast=%v action=%v close=%v", notice, action, close)
	}
	if err := r.Click("Close toast"); err != nil {
		t.Fatal(err)
	}
	if len(state.Toasts()) != 0 {
		t.Fatal("inline close did not dismiss the actual application notification")
	}
}
func TestToasterLoadingUpdateKeepsNativeActionIdentity(t *testing.T) {
	var state ToasterState
	p := ToasterProps{CloseButton: true}
	state.Show(ui.Toast{ID: "job", Title: "Loading", Type: "loading", Action: "Inspect", Timeout: time.Second})
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	r.Advance(10 * time.Second)
	if len(state.Toasts()) != 1 {
		t.Fatal("loading expired")
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Close toast"); ok {
		t.Fatal("loading exposed close")
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyTab)
	focusedBefore := r.Focused("Inspect")
	if !state.Update("job", ui.Toast{Title: "Complete", Type: "success", Action: "Inspect", Timeout: time.Second}) {
		t.Fatal("missing loading")
	}
	r.Advance(30 * time.Millisecond)
	if focusedBefore && !r.Focused("Inspect") {
		t.Fatal("same-ID update lost native action focus")
	}
	r.MoveTo(ui.Point{X: 0, Y: 0})
	r.ClickAt(ui.Point{X: 0, Y: 0})
	r.Advance(1500 * time.Millisecond)
	if len(state.Toasts()) != 0 {
		t.Fatal("completed toast did not acquire finite lifetime")
	}
}
func TestToasterActionPreventionCancelAndDismissCallbacks(t *testing.T) {
	var state ToasterState
	p := ToasterProps{CloseButton: true}
	actions, cancels, dismiss, auto, closed := 0, 0, 0, 0, 0
	state.Show(ui.Toast{Title: "Choose", Action: "Do", Timeout: -1, OnClose: func() { closed++ }}, ToastOptions{Cancel: "Later", OnCancel: func() { cancels++ }, Action: func(e *ToastActionEvent) { actions++; e.PreventDefault() }, OnDismiss: func(ui.Toast) { dismiss++ }, OnAutoClose: func(ui.Toast) { auto++ }})
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Do"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || len(state.Toasts()) != 1 {
		t.Fatal("preventDefault ignored")
	}
	if err := r.Click("Later"); err != nil {
		t.Fatal(err)
	}
	r.Advance(30 * time.Millisecond)
	if cancels != 1 || dismiss != 0 || auto != 0 || closed != 1 || len(state.Toasts()) != 0 {
		t.Fatalf("cancel callbacks %d %d %d %d queue=%d", cancels, dismiss, auto, closed, len(state.Toasts()))
	}
	r.Advance(300 * time.Millisecond)
	state.Show(ui.Toast{Title: "Closable", Timeout: -1}, ToastOptions{OnDismiss: func(ui.Toast) { dismiss++ }})
	r.Advance(30 * time.Millisecond)
	if err := r.Click("Close toast"); err != nil {
		t.Fatal(err)
	}
	r.Advance(30 * time.Millisecond)
	if dismiss != 1 || len(state.Toasts()) != 0 {
		t.Fatal("explicit close callback missing")
	}
}
func TestToasterDismissibleFalseRetainsAction(t *testing.T) {
	var state ToasterState
	no := false
	p := ToasterProps{CloseButton: true}
	n := 0
	state.Show(ui.Toast{Title: "Locked", Action: "Continue", Timeout: -1}, ToastOptions{Dismissible: &no, Cancel: "Cancel", OnCancel: func() { t.Fatal("disabled cancel invoked") }, Action: func(*ToastActionEvent) { n++ }})
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	for _, name := range []string{"Cancel", "Close toast"} {
		node, _ := r.AccessByRole(ui.RoleButton, name)
		if !node.Disabled {
			t.Fatalf("%s enabled", name)
		}
	}
	if err := r.Click("Continue"); err != nil {
		t.Fatal(err)
	}
	r.Advance(30 * time.Millisecond)
	if n != 1 || len(state.Toasts()) != 0 {
		t.Fatal("dismissible false incorrectly disabled action")
	}
}
func TestToasterDefaultExpandDoesNotPauseLifetime(t *testing.T) {
	var state ToasterState
	p := ToasterProps{Expand: true}
	state.Show(ui.Toast{Title: "Expanded", Timeout: time.Second})
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	r.Advance(1500 * time.Millisecond)
	if len(state.Toasts()) != 0 {
		t.Fatal("expand-by-default permanently paused timer")
	}
}
func TestToasterHotkeyEscapeCollapsesAndRestoresExplicitFocus(t *testing.T) {
	var state ToasterState
	var trigger ui.Element
	p := ToasterProps{ReturnFocus: &trigger}
	state.Show(ui.Toast{Title: "Keyboard", Action: "Review", Timeout: -1})
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Button("Trigger").Ref(&trigger)
		p.State = &state
		ToasterWith(p)
	}, 800, 400, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Trigger"); err != nil {
		t.Fatal(err)
	}
	r.Key(ui.Alt, ui.KeyT)
	r.Advance(30 * time.Millisecond)
	if !state.viewport.Peek().expanded.Peek() {
		t.Fatal("hotkey did not expand")
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEscape)
	r.Advance(30 * time.Millisecond)
	if len(state.Toasts()) != 1 {
		t.Fatal("Escape dismissed notification")
	}
	if state.viewport.Peek().expanded.Peek() {
		t.Fatal("Escape did not collapse")
	}
	if !r.Focused("Trigger") {
		t.Fatal("explicit return handle not restored")
	}
}

func TestToasterBaseF6NavigatesAndRestoresOriginalEditor(t *testing.T) {
	var state ToasterState
	var fallback ui.Element
	draft := ui.NewSignal("Draft")
	opts := ToastOptions{Layout: ToastLayoutBase}
	state.Show(ui.Toast{Title: "Earlier update", Timeout: -1}, opts)
	state.Show(ui.Toast{Title: "Latest update", Action: "Review", Timeout: time.Second}, opts)
	state.Show(ui.Toast{Title: "Sonner update", Timeout: -1}, ToastOptions{Position: ToastTopLeft})
	r := ui.NewTesterWith(func() {
		theme.Apply()
		// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep draft in a *ui.Signal and pass it
		ui.TextInput(draft).Label("Draft editor").Style(style.Width(140))
		ui.Button("Fallback trigger").Ref(&fallback)
		ToasterWith(ToasterProps{State: &state, ReturnFocus: &fallback})
	}, 800, 400, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Draft editor"); err != nil {
		t.Fatal(err)
	}
	region, ok := r.AccessByRole(ui.RoleRegion, "Notifications")
	if !ok || !strings.Contains(region.KeyShortcuts, "F6") || !strings.Contains(region.KeyShortcuts, "T") {
		t.Fatalf("mixed viewport did not advertise both shortcuts: %+v", region)
	}
	r.Key(0, ui.KeyF6)
	region, _ = r.AccessByRole(ui.RoleRegion, "Notifications")
	if !region.Focused || !state.viewport.Peek().expanded.Peek() {
		t.Fatalf("F6 did not enter and expand the notification region: %+v", region)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Latest update") {
		t.Fatal("Tab from the region did not focus the newest Base toast")
	}
	row := toastTestNode(t, r, "Latest update").Bounds
	r.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	r.MoveTo(ui.Point{X: 20, Y: 200})
	r.Advance(2 * time.Second)
	if len(state.Toasts()) != 3 {
		t.Fatal("a toast expired while the keyboard was in the region")
	}
	r.Key(0, ui.KeyF6)
	if !r.Focused("Draft editor") || state.viewport.Peek().expanded.Peek() {
		t.Fatal("second F6 did not restore the actual previously focused editor")
	}
	r.Type("!")
	if !strings.Contains(draft.Get(), "!") {
		t.Fatalf("the restored input did not receive text: %q", draft.Get())
	}
	r.Key(0, ui.KeyF6)
	r.Key(ui.Shift, ui.KeyTab)
	if !r.Focused("Draft editor") {
		t.Fatal("Shift+Tab from the viewport did not return to the editor")
	}
	r.Key(0, ui.KeyF6)
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Draft editor") || len(state.Toasts()) != 3 {
		t.Fatal("Escape did not return to the editor while retaining the notifications")
	}
}

func TestBaseToastEscapeClosesFocusedCardAndMovesFocus(t *testing.T) {
	var state ToasterState
	var dismissed []string
	base := ToastOptions{Layout: ToastLayoutBase, OnDismiss: func(notice ui.Toast) { dismissed = append(dismissed, notice.ID) }}
	state.Show(ui.Toast{ID: "outside", Title: "Unfocused lane", Timeout: -1}, ToastOptions{Layout: ToastLayoutBase, Position: ToastTopRight})
	state.Show(ui.Toast{ID: "old", Title: "Older", Timeout: -1}, base)
	state.Show(ui.Toast{ID: "middle", Title: "Middle", Action: "Details", Timeout: -1}, base)
	state.Show(ui.Toast{ID: "new", Title: "Newest", Timeout: -1}, base)
	state.Show(ui.Toast{Title: "Sonner", Timeout: -1}, ToastOptions{Position: ToastTopLeft})
	r := ui.NewTesterWith(func() {
		theme.Apply()
		// Keep the click target clear of the notifications in both top corners.
		ui.Button("Work").Style(style.Margin(100, 0, 0, 0))
		ToasterWith(ToasterProps{State: &state})
	}, 800, 450, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Work"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyF6)
	for _, title := range []string{"Newest", "Close toast", "Middle", "Details"} {
		r.Key(0, ui.KeyTab)
		if !r.Focused(title) {
			t.Fatalf("expected keyboard focus on %q", title)
		}
	}
	state.Dismiss("outside")
	r.Frame()
	if !r.Focused("Details") {
		t.Fatal("closing an unfocused Base toast moved the current focus")
	}
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Older") || !slices.Equal(dismissed, []string{"middle"}) {
		t.Fatalf("Escape from the action should dismiss its card and focus the next older one: %v", dismissed)
	}
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Newest") || !slices.Equal(dismissed, []string{"middle", "old"}) {
		t.Fatalf("dismissing the oldest card should focus the next newer one: %v", dismissed)
	}
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Work") || !slices.Equal(dismissed, []string{"middle", "old", "new"}) || len(state.Toasts()) != 1 {
		t.Fatalf("dismissing the last Base card should return to work and leave Sonner: %v", dismissed)
	}
}

func TestBaseToastKeyboardClosePromotesFirstLimitedCard(t *testing.T) {
	var state ToasterState
	opts := ToastOptions{Layout: ToastLayoutBase}
	state.Show(ui.Toast{ID: "older", Title: "Waiting", Timeout: -1}, opts)
	state.Show(ui.Toast{ID: "front", Title: "Front", Timeout: -1}, opts)
	state.Show(ui.Toast{ID: "other", Title: "Other lane", Timeout: -1}, ToastOptions{Layout: ToastLayoutBase, Position: ToastTopLeft})
	limit := 1
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Button("Work")
		ToasterWith(ToasterProps{State: &state, VisibleToasts: &limit})
	}, 800, 450)
	r.Advance(520 * time.Millisecond)
	if err := r.Click("Work"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyF6)
	for _, title := range []string{"Other lane", "Close toast", "Front", "Close toast"} {
		r.Key(0, ui.KeyTab)
		if !r.Focused(title) {
			t.Fatalf("expected keyboard focus on %q", title)
		}
	}
	r.Key(0, ui.KeyEnter)
	if !r.Focused("Waiting") {
		t.Fatal("close button left focus behind instead of promoting the next card")
	}
	state.Dismiss("older")
	r.Frame()
	if !r.Focused("Other lane") {
		t.Fatal("programmatic dismissal should choose a newer visible card in another position")
	}
	state.Dismiss("other")
	r.Frame()
	if !r.Focused("Work") || len(state.Toasts()) != 0 {
		t.Fatal("programmatic dismissal of the focused last card did not restore its opener")
	}
}

func TestBaseToastEscapePreservesDismissPolicyAndChildShortcut(t *testing.T) {
	var state ToasterState
	locked := false
	childKeys := 0
	state.Show(ui.Toast{Title: "Protected", Timeout: -1}, ToastOptions{
		Layout: ToastLayoutBase, Dismissible: &locked,
		Content: func() {
			// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			ui.Button("Local action").OnShortcut(0, ui.KeyEscape, func() { childKeys++ })
		},
	})
	r := ui.NewTesterWith(toastTestView(&state, &ToasterProps{}), 800, 450, ui.TesterOptions{ReduceMotion: true})
	r.Key(0, ui.KeyF6)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Protected") || len(state.Toasts()) != 1 {
		t.Fatal("Escape bypassed the card's dismissal policy")
	}
	locked = true
	r.Frame()
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Local action") || childKeys != 1 || len(state.Toasts()) != 1 {
		t.Fatalf("Escape did not respect the focused child's shortcut: child calls=%d cards=%v", childKeys, state.Toasts())
	}
}

func TestToasterBaseF6TabThroughStackAndReturn(t *testing.T) {
	var state ToasterState
	opts := ToastOptions{Layout: ToastLayoutBase}
	state.Show(ui.Toast{Title: "Older notice", Timeout: -1}, opts)
	state.Show(ui.Toast{Title: "Latest notice", Action: "Review", Timeout: -1}, opts)
	r := ui.NewTester(func() {
		c := ui.Current()
		theme.Apply()
		c.DisableAnimations()
		ui.Button("Unrelated button")
		ui.Button("Previous control")
		ToasterWith(ToasterProps{State: &state})
	}, 700, 360)
	if err := r.Click("Previous control"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyF6)
	for _, label := range []string{"Latest notice", "Review", "Close toast", "Older notice", "Close toast", "Previous control"} {
		r.Key(0, ui.KeyTab)
		if !r.Focused(label) {
			t.Fatalf("Tab did not focus %q: %v", label, r.AccessAll())
		}
	}
	r.Key(0, ui.KeyF6)
	r.Key(0, ui.KeyTab)
	r.Key(ui.Shift, ui.KeyTab)
	if !r.Focused("Previous control") {
		t.Fatal("backward Tab past the first toast did not return to the previous control")
	}
}

func TestToasterBaseF6RestoresFocusInPopoverBeforeFallback(t *testing.T) {
	var state ToasterState
	var fallback ui.Element
	state.Show(ui.Toast{Title: "Update", Timeout: -1}, ToastOptions{Layout: ToastLayoutBase})
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Button("Fallback").Ref(&fallback)
		InWindowPopover(ui.Button("Open"), ui.NewSignal(true), PopoverProps{}, func() {
			ui.Button("Popup control")
		})
		ToasterWith(ToasterProps{State: &state, ReturnFocus: &fallback})
	}, 700, 360, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Popup control"); err != nil {
		t.Fatal(err)
	}
	if !r.Focused("Popup control") {
		t.Fatal("the popover control did not receive focus")
	}
	r.Key(0, ui.KeyF6)
	if region, ok := r.AccessByRole(ui.RoleRegion, "Notifications"); !ok || !region.Focused {
		t.Fatal("F6 did not focus the notification area")
	}
	r.Key(0, ui.KeyF6)
	if !r.Focused("Popup control") {
		t.Fatalf("F6 did not return focus to the popover, fallback focused = %t", r.Focused("Fallback"))
	}
}

func TestToasterBaseF6KeepsOutsideFocusAndUsesFallbackForRemovedOrigin(t *testing.T) {
	var state ToasterState
	var fallback ui.Element
	mounted, showViewport := ui.NewSignal(true), ui.NewSignal(true)
	state.Show(ui.Toast{Title: "Update", Timeout: -1}, ToastOptions{Layout: ToastLayoutBase})
	r := ui.NewTester(func() {
		c := ui.Current()
		theme.Apply()
		c.DisableAnimations()
		ui.Show(mounted, func() { ui.Button("Original control").Key("origin") })
		ui.Button("Other control").Key("next")
		ui.Button("Fallback").Key("fallback").Ref(&fallback)
		ui.Show(showViewport, func() { ToasterWith(ToasterProps{State: &state, ReturnFocus: &fallback}) })
	}, 700, 360)
	click := func(label string) {
		t.Helper()
		if err := r.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Original control")
	r.Key(0, ui.KeyF6)
	click("Other control")
	if !r.Focused("Other control") {
		t.Fatal("leaving the notification area by click redirected focus")
	}
	click("Original control")
	r.Key(0, ui.KeyF6)
	showViewport.Set(false)
	r.Frame()
	if !r.Focused("Original control") {
		t.Fatal("removing the F6 viewport did not return to the original control")
	}
	showViewport.Set(true)
	r.Frame()
	r.Key(0, ui.KeyF6)
	mounted.Set(false)
	r.Frame()
	r.Key(0, ui.KeyF6)
	if !r.Focused("Fallback") {
		t.Fatal("return did not choose the configured fallback for a removed origin")
	}
}

func TestToasterBaseF6ReturnsWhenLastToastCloses(t *testing.T) {
	var state ToasterState
	state.Show(ui.Toast{ID: "notice", Title: "One update", Timeout: -1}, ToastOptions{Layout: ToastLayoutBase})
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Button("Continue work")
		ToasterWith(ToasterProps{State: &state})
	}, 700, 360, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Continue work"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyF6)
	r.Key(0, ui.KeyTab)
	if !r.Focused("One update") {
		t.Fatal("F6 and Tab did not reach the notification")
	}
	state.Dismiss("notice")
	r.Frame()
	if !r.Focused("Continue work") {
		t.Fatal("closing the last toast stranded focus")
	}
	region, _ := r.AccessByRole(ui.RoleRegion, "Notifications")
	if region.KeyShortcuts != "" {
		t.Fatalf("empty viewport advertised an unusable shortcut: %q", region.KeyShortcuts)
	}
	r.Key(0, ui.KeyF6)
	if !r.Focused("Continue work") {
		t.Fatal("empty viewport took F6 away from the current control")
	}
}

func TestToasterCustomHotkeyAdvertisesAndFocusesActualNativeRegion(t *testing.T) {
	var state ToasterState
	state.Show(ui.Toast{Title: "Custom shortcut", Timeout: -1})
	p := ToasterProps{Hotkey: &ToastHotkey{Modifiers: ui.Cmd | ui.Shift, Key: ui.KeyK}}
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	region, ok := r.AccessByRole(ui.RoleRegion, "Notifications")
	if !ok || !strings.Contains(region.KeyShortcuts, "K") || strings.Contains(region.KeyShortcuts, "T") {
		t.Fatalf("native region advertised the wrong shortcut: %+v", region)
	}
	r.Key(ui.Alt, ui.KeyT)
	if state.viewport.Peek().expanded.Peek() {
		t.Fatal("replaced default shortcut still activated the region")
	}
	r.Key(ui.Cmd|ui.Shift, ui.KeyK)
	r.Key(0, ui.KeyTab)
	if !r.Focused("Custom shortcut") {
		t.Fatal("advertised custom shortcut did not enter the actual native notification")
	}
}

func TestToasterOrdinaryAndRichStatusPixels(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rich := range []bool{false, true} {
			t.Run(fmt.Sprintf("dark=%v/rich=%v", dark, rich), func(t *testing.T) {
				tokens := theme.Light()
				if dark {
					tokens = theme.Dark()
				}
				tokens.Popover = style.RGB(245, 235, 215)
				tokens.PopoverForeground = style.RGB(25, 70, 120)
				var state ToasterState
				state.Show(ui.Toast{Title: "Error", Type: "error", Timeout: -1})
				p := ToasterProps{State: &state, RichColors: rich}
				r := ui.NewTesterWith(func() {
					theme.Scope(tokens).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { ToasterWith(p) })
				}, 800, 400, ui.TesterOptions{ReduceMotion: true})
				r.Advance(30 * time.Millisecond)
				b := toastTestNode(t, r, "Error").Bounds
				got := r.Image().RGBAAt(int(b.X+8), int(b.Y+b.H/2))
				want := color.RGBA{245, 235, 215, 255}
				if rich {
					want = color.RGBA{255, 240, 240, 255}
					if dark {
						want = color.RGBA{45, 6, 7, 255}
					}
				}
				if got != want {
					t.Fatalf("surface %v want %v", got, want)
				}
			})
		}
	}
}
func TestToasterNormalRemovalHasVisibleExitAndNoGhost(t *testing.T) {
	var state ToasterState
	state.Show(ui.Toast{Title: "Leaving", Timeout: -1})
	p := ToasterProps{}
	r := ui.NewTester(toastTestView(&state, &p), 800, 400)
	r.Advance(time.Second)
	b := toastTestNode(t, r, "Leaving").Bounds
	state.Dismiss("")
	r.Frame()
	atStart := r.Image()
	r.Advance(100 * time.Millisecond)
	middle := r.Image()
	// The translated, partially transparent surface still paints below its old
	// bottom at 100ms; source removal at 200ms leaves no native transition copy.
	x, y := int(b.X+60), int(b.Y+b.H+5)
	start := atStart.RGBAAt(x, y)
	during := middle.RGBAAt(x, y)
	if during == start {
		t.Fatalf("removal jumped invisible instead of painting an exit: start=%v mid=%v", start, during)
	}
	r.Advance(100 * time.Millisecond)
	r.Frame() // Native timer wakes have millisecond granularity at this boundary.
	after := r.Image().RGBAAt(x, y)
	if after != (color.RGBA{255, 255, 255, 255}) {
		t.Fatalf("native ghost remained beyond source 200ms lifecycle: start=%v after=%v", start, after)
	}
	if len(state.entries) != 0 {
		t.Fatal("entry survived removal lifecycle")
	}
}
func TestToasterHiddenRowsAreNotKeyboardStopsAndKeepAging(t *testing.T) {
	var state ToasterState
	limit := 1
	p := ToasterProps{VisibleToasts: &limit}
	state.Show(ui.Toast{Title: "Old", Action: "Old action", Timeout: time.Second})
	state.Show(ui.Toast{Title: "Front", Action: "Front action", Timeout: -1})
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	if _, ok := r.AccessByRole(ui.RoleButton, "Old action"); ok {
		t.Fatal("invisible old row remained accessible")
	}
	for i := 0; i < 6; i++ {
		r.Key(0, ui.KeyTab)
		if r.Focused("Old action") {
			t.Fatal("invisible row caught native keyboard focus")
		}
	}
	// Release focused/hover pause before advancing the hidden old model.
	r.ClickAt(ui.Point{X: 0, Y: 0})
	r.MoveTo(ui.Point{X: 0, Y: 0})
	r.Advance(1500 * time.Millisecond)
	if models := state.Toasts(); len(models) != 1 || models[0].Title != "Front" {
		t.Fatalf("invisible row waited rather than aged: %v", models)
	}
}
func TestToasterCallbackUsesSnapshotAndPreventDefaultSurvivesSameIDUpdate(t *testing.T) {
	var state ToasterState
	p := ToasterProps{}
	old, newCalls := 0, 0
	state.Show(ui.Toast{ID: "same", Title: "Before", Action: "Apply", Timeout: -1, OnAction: func() {
		state.Update("same", ui.Toast{Title: "After", Action: "Apply", Timeout: -1}, ToastOptions{Action: func(*ToastActionEvent) { newCalls++ }})
	}}, ToastOptions{Action: func(e *ToastActionEvent) { old++; e.PreventDefault() }})
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	r.Advance(30 * time.Millisecond)
	if old != 1 || newCalls != 0 || len(state.Toasts()) != 1 || !r.HasText("After") {
		t.Fatalf("callback snapshot/default prevention lost: old=%d new=%d models=%v", old, newCalls, state.Toasts())
	}
}

func TestToasterChangingDurationResetsDefaultLifetime(t *testing.T) {
	var state ToasterState
	lifetime := ui.NewSignal(time.Second)
	p := ToasterProps{DurationSource: lifetime.Get}
	state.Show(ui.Toast{Title: "Default timer"})
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	r.Advance(500 * time.Millisecond)
	lifetime.Set(2 * time.Second)
	r.Frame()
	r.Advance(time.Second)
	if len(state.Toasts()) != 1 {
		t.Fatal("changed toaster duration did not reset inherited lifetime")
	}
	r.Advance(1100 * time.Millisecond)
	if len(state.Toasts()) != 0 {
		t.Fatal("changed lifetime did not expire")
	}
}

func TestToasterFontSansOverridesMonospaceAncestorPixels(t *testing.T) {
	render := func(ancestor string) *ui.Tester {
		var state ToasterState
		state.Show(ui.Toast{Title: "Minimum width: iii WWW", Description: "Readable notifications", Timeout: -1})
		return ui.NewTesterWith(func() {
			c := ui.Current()
			theme.Apply()
			native := *c.Theme()
			native.Font = ""
			// TODO(mygo 1.0): ui.Themed takes a signal in 1.0, not a pointer: keep native in a *ui.Signal and pass it
			ui.Themed(&native).Children(func() {
				ui.Column().Style(style.Font(ancestor), style.Width(style.Fill), style.Height(style.Fill)).Children(func() { ToasterWith(ToasterProps{State: &state}) })
			})
		}, 800, 400, ui.TesterOptions{ReduceMotion: true})
	}
	a, b := render("monospace"), render("system-ui")
	a.Advance(30 * time.Millisecond)
	b.Advance(30 * time.Millisecond)
	if !bytes.Equal(a.Image().Pix, b.Image().Pix) {
		t.Fatal("toast font-sans inherited monospace instead of native body fallback")
	}
}

func TestToasterUnstyledContentOwnsEntireBodyAndPreservesNativeEditor(t *testing.T) {
	var state ToasterState
	value := ui.NewSignal("")
	p := ToasterProps{CloseButton: true}
	closed := 0
	state.Show(ui.Toast{ID: "custom", Title: "Custom notice", Action: "Default action", Type: "error", Timeout: -1, OnClose: func() { closed++ }}, ToastOptions{Unstyled: true, Content: func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(8), style.Gap(4), style.Background(style.RGB(20, 80, 140))).Children(func() {
			control.Input(value, control.InputProps{Label: "Custom editor"})
			ui.Button("Custom dismiss").OnClick(func() {
				state.Dismiss("custom")
			})
		})
	}})
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	r.Advance(30 * time.Millisecond)
	if _, ok := r.AccessByRole(ui.RoleButton, "Close toast"); ok {
		t.Fatal("unstyled content acquired default close chrome")
	}
	if r.HasText("Default action") {
		t.Fatal("unstyled content acquired default action")
	}
	b := toastTestNode(t, r, "Custom notice").Bounds
	pixel := r.Image().RGBAAt(int(b.X+4), int(b.Y+4))
	if pixel != (color.RGBA{20, 80, 140, 255}) {
		t.Fatalf("unstyled body retained default padding/surface: %v", pixel)
	}
	if err := r.Click("Custom editor"); err != nil {
		t.Fatal(err)
	}
	r.Type("native")
	state.Update("custom", ui.Toast{Title: "Updated custom", Timeout: -1, OnClose: func() { closed++ }})
	r.Frame()
	if !r.Focused("Custom editor") {
		t.Fatal("custom editor lost native identity during same-ID update")
	}
	r.Type(" editor")
	if value.Get() != "native editor" {
		t.Fatalf("custom native input lost value/selection: %q", value.Get())
	}
	if err := r.Click("Custom dismiss"); err != nil {
		t.Fatal(err)
	}
	r.Advance(250 * time.Millisecond)
	if len(state.Toasts()) != 0 || closed != 1 {
		t.Fatalf("custom dismissal failed: models=%v closed=%d", state.Toasts(), closed)
	}
}

func TestToasterPointerLeaveResumesTimerDespiteFocusedAction(t *testing.T) {
	var state ToasterState
	p := ToasterProps{}
	state.Show(ui.Toast{Title: "Focused action", Action: "Keep", Timeout: time.Second}, ToastOptions{Action: func(e *ToastActionEvent) { e.PreventDefault() }})
	r := ui.NewTesterWith(toastTestView(&state, &p), 800, 400, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Keep"); err != nil {
		t.Fatal(err)
	}
	if !r.Focused("Keep") {
		t.Fatal("native button did not retain focus")
	}
	r.Advance(2 * time.Second)
	if len(state.Toasts()) != 1 {
		t.Fatal("hover failed to pause")
	}
	r.MoveTo(ui.Point{X: 0, Y: 0})
	r.Advance(1500 * time.Millisecond)
	if len(state.Toasts()) != 0 {
		t.Fatal("pointer leave incorrectly retained focus-based timer pause")
	}
}
