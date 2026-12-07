package overlay

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDrawerTrapFocusKeepsKeyboardScope(t *testing.T) {
	open := ui.NewSignal(false)
	shortcuts := 0
	r := ui.NewTesterWith(view(func() {
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() { shortcuts++ })
		ui.Button("Open trap").OnClick(func() { open.Set(true) })
		ui.Button("Background action")
		Drawer(open, DrawerProps{Title: "Focus trap", Size: 200, TrapFocus: true, NonModal: true, HideClose: true,
			Footer: func() { ui.Button("Last drawer action") }}, func() {
			ui.Button("First drawer action")
		})
	}), 740, 510, ui.TesterOptions{ReduceMotion: true})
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
	r.Key(0, ui.KeyEscape)
	if open.Get() || !r.Focused("Open trap") {
		t.Fatalf("Escape did not restore the original opener: open=%v focus=%v", open.Get(), focusedModalControls(r))
	}
}

func TestDrawerNestedTrapFocusHonorsEscapePolicy(t *testing.T) {
	outer, inner := ui.NewSignal(false), ui.NewSignal(false)
	r := ui.NewTesterWith(view(func() {
		ui.Button("Open outer trap").OnClick(func() { outer.Set(true) })
		ui.Button("Background action")
		Drawer(outer, DrawerProps{Title: "Outer scope", Size: 210, HideClose: true, TrapFocus: true}, func() {
			ui.Button("Open static inner").OnClick(func() { inner.Set(true) })
			Drawer(inner, DrawerProps{Title: "Inner scope", Size: 145, HideClose: true, TrapFocus: true, PreventEscapeDismiss: true,
				Side: Right}, nil)
		})
	}), 740, 510, ui.TesterOptions{ReduceMotion: true})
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
	if !outer.Get() || !inner.Get() || r.Focused("Background action") {
		t.Fatal("static child did not retain keyboard scope or its Escape policy")
	}
}
