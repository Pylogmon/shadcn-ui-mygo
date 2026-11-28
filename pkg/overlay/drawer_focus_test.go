package overlay

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDrawerTrapFocusKeepsKeyboardAndAllowsBackgroundPointer(t *testing.T) {
	open, clicks, shortcuts := false, 0, 0
	var scroll ui.ScrollState
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		if c.Shortcut(ui.Ctrl, ui.KeyK) {
			shortcuts++
		}
		ui.Scroll(c).Absolute().Left(0).Top(0).Size(360, 140).TrackScroll(&scroll).Children(func() {
			if ui.Button(c, "Open trap").Size(140, 30).Clicked() {
				open = true
			}
			if ui.Button(c, "Background action").Size(140, 30).Clicked() {
				clicks++
			}
			ui.Box(c).Height(600)
		})
		Drawer(c, &open, DrawerProps{Title: "Focus only", Size: 200, TrapFocus: true, NonModal: true, HideClose: true,
			PreventOutsideDismiss: true, Footer: func() { ui.Button(c, "Last drawer action") }}, func() {
			ui.Button(c, "First drawer action")
		})
	}), 740, 510, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	background, ok := r.Find("Background action")
	if !ok {
		t.Fatal("missing background action before opening")
	}
	if err := r.Click("Open trap"); err != nil {
		t.Fatal(err)
	}
	if !r.Focused("First drawer action") {
		t.Fatalf("opening the focus trap did not enter its first control: %v", focusedModalControls(r))
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Background action"); ok {
		t.Fatal("assistive technology could navigate behind the focus trap")
	}
	for _, step := range []struct {
		mods ui.Modifiers
		want string
	}{
		{0, "Last drawer action"}, {0, "First drawer action"},
		{ui.Shift, "Last drawer action"}, {ui.Shift, "First drawer action"},
	} {
		r.Key(step.mods, ui.KeyTab)
		if !r.Focused(step.want) {
			t.Fatalf("Tab escaped the drawer: wanted %q, got %v", step.want, focusedModalControls(r))
		}
	}
	r.Key(ui.Ctrl, ui.KeyK)
	if shortcuts != 0 {
		t.Fatal("keyboard shortcut leaked to the background")
	}
	r.ClickAt(background.X+background.W/2, background.Y+background.H/2)
	if clicks != 1 || !open || !r.Focused("First drawer action") {
		t.Fatalf("outside click did not reach the background while retaining keyboard focus: clicks=%d open=%v focus=%v", clicks, open, focusedModalControls(r))
	}
	r.Scroll(210, 100, 0, 90)
	if scroll.Y <= 0 {
		t.Fatal("focus trap blocked native scrolling behind it")
	}
	r.Key(0, ui.KeyEscape)
	if open || !r.Focused("Open trap") {
		t.Fatalf("Escape did not restore the original opener: open=%v focus=%v", open, focusedModalControls(r))
	}
}

func TestDrawerTrapFocusOutsidePressRetainsClickedFocusDuringExit(t *testing.T) {
	open, backgroundClicks, requests := false, 0, 0
	allow, attempts := false, 0
	var opener ui.Handle
	r := ui.NewTester(view(func(c *ui.Context) {
		if ui.Button(c, "Open drawer").Bind(&opener).Clicked() {
			open = true
		}
		if ui.Button(c, "Outside target").Clicked() {
			backgroundClicks++
		}
		Drawer(c, &open, DrawerProps{Title: "Click through", Size: 180, HideClose: true, TrapFocus: true, ReturnFocus: &opener,
			OnBeforeDismiss: func(reason ModalDismissReason) bool {
				if reason != ModalDismissOutsidePress {
					t.Fatalf("unexpected dismissal reason %v", reason)
				}
				attempts++
				return allow
			},
			OnOpenChange: func(bool) { requests++ }}, func() { ui.Button(c, "Inside target") })
	}), 740, 510)
	outside, ok := r.Find("Outside target")
	if !ok {
		t.Fatal("missing outside target before mounting")
	}
	if err := r.Click("Open drawer"); err != nil {
		t.Fatal(err)
	}
	r.Advance(530 * time.Millisecond)
	r.ClickAt(outside.X+outside.W/2, outside.Y+outside.H/2)
	r.Key(0, ui.KeyTab)
	if !open || requests != 0 || attempts != 1 || backgroundClicks != 1 || !r.Focused("Inside target") {
		t.Fatalf("denied outside press lost the trap or blocked background input: open=%v requests=%d attempts=%d clicks=%d focus=%v", open, requests, attempts, backgroundClicks, focusedModalControls(r))
	}
	allow = true
	r.ClickAt(outside.X+outside.W/2, outside.Y+outside.H/2)
	if open || requests != 1 || attempts != 2 || backgroundClicks != 2 || !r.Focused("Outside target") {
		t.Fatalf("dismissal did not preserve the clicked target: open=%v requests=%d clicks=%d focus=%v", open, requests, backgroundClicks, focusedModalControls(r))
	}
	if _, ok := r.AccessByRole(ui.RoleDialog, "Click through"); ok {
		t.Fatal("exiting drawer stayed accessible")
	}
	r.Advance(520 * time.Millisecond)
	if !r.Focused("Outside target") || r.FramePending() {
		t.Fatalf("exit restored stale explicit focus or kept rendering: %v", focusedModalControls(r))
	}
}

func TestDrawerTrapFocusNestedOutsidePressOnlyClosesTopDrawer(t *testing.T) {
	outer, inner, clicks := false, false, 0
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		if ui.Button(c, "Open outer trap").Clicked() {
			outer = true
		}
		if ui.Button(c, "Outside both").Clicked() {
			clicks++
		}
		Drawer(c, &outer, DrawerProps{Title: "Outer scope", Size: 210, HideClose: true, TrapFocus: true}, func() {
			if ui.Button(c, "Open static inner").Clicked() {
				inner = true
			}
			Drawer(c, &inner, DrawerProps{Title: "Inner scope", Size: 145, HideClose: true, TrapFocus: true, PreventEscapeDismiss: true,
				Side: Right}, nil)
		})
	}), 740, 510, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	background, ok := r.Find("Outside both")
	if !ok {
		t.Fatal("missing underlying target")
	}
	for _, label := range []string{"Open outer trap", "Open static inner"} {
		if err := r.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := r.AccessByRole(ui.RoleDialog, "Outer scope"); ok {
		t.Fatal("outer drawer remained accessible while static child owned the scope")
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEscape)
	if !outer || !inner || r.Focused("Outside both") {
		t.Fatal("static child did not retain keyboard scope or its Escape policy")
	}
	x, y := background.X+background.W/2, background.Y+background.H/2
	r.ClickAt(x, y)
	if inner || !outer || clicks != 1 || !r.Focused("Open static inner") {
		t.Fatalf("one outside press should close only the inner trap and deliver the click: outer=%v inner=%v clicks=%d focus=%v", outer, inner, clicks, focusedModalControls(r))
	}
	r.ClickAt(x, y)
	if outer || clicks != 2 || !r.Focused("Outside both") {
		t.Fatalf("second outside press should close the outer trap: outer=%v clicks=%d focus=%v", outer, clicks, focusedModalControls(r))
	}
}
