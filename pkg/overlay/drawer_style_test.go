package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestDrawerRestyleKeepsVisibleSnapAndNativeSelection(t *testing.T) {
	tokens := ui.NewSignal(*theme.Light())
	open, index, changes, draft := ui.NewSignal(true), ui.NewSignal(0), 0, ui.NewSignal("original draft")
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens { value := tokens.Get(); return &value }).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Drawer(open, DrawerProps{
				Title: "Settings", Size: 360, HandleOnly: true, ActiveSnap: index,
				SnapPoints: []DrawerSnapPoint{{Size: 180}, {Size: 360}}, OnSnapChange: func(int) { changes++ },
			}, func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep draft in a *ui.Signal and pass it
				ui.TextInput(draft).Label("Draft")
			})
		})
	}, 600, 500, ui.TesterOptions{ReduceMotion: true, Preferences: ui.Preferences{ReduceTransparency: true}})
	if err := r.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	r.Command("selectAll")
	tokens.Update(func(value theme.Tokens) theme.Tokens { value.Style = theme.StyleMaia; return value })
	r.Frame()
	panel := dialogBounds(t, r, ui.RoleDialog, "Settings")
	if panel.Y != 320 || panel.X != 8 || !r.Focused("Draft") || changes != 0 {
		t.Fatalf("restyle changed the compact extent, focus, or snap callback: panel=%v changes=%d", panel, changes)
	}
	r.Type("replacement")
	if draft.Get() != "replacement" {
		t.Fatalf("restyle lost the editor selection: %q", draft.Get())
	}
	if err := r.Click("Resize drawer"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyEnd)
	panel = dialogBounds(t, r, ui.RoleDialog, "Settings")
	if panel.Y != 132 || panel.H != 360 || index.Get() != 1 || changes != 1 {
		t.Fatalf("keyboard did not reach the fully inset snap once: panel=%v index=%d changes=%d", panel, index.Get(), changes)
	}
}
