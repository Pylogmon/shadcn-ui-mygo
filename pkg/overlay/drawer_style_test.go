package overlay

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestDrawerRestyleKeepsVisibleSnapAndNativeSelection(t *testing.T) {
	tokens := theme.Light()
	open, index, changes, draft := true, 0, 0, "original draft"
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			Drawer(c, &open, DrawerProps{
				Title: "Settings", Size: 360, HandleOnly: true, ActiveSnap: &index,
				SnapPoints: []DrawerSnapPoint{{Size: 180}, {Size: 360}}, OnSnapChange: func(int) { changes++ },
			}, func() {
				ui.TextInput(c, &draft).Label("Draft")
			})
		})
	}, 600, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, ReduceTransparency: true}})
	if err := r.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	r.Command("selectAll")
	tokens.Style = theme.StyleMaia
	r.Frame()
	panel := dialogBounds(t, r, ui.RoleDialog, "Settings")
	if panel.Y != 320 || panel.X != 8 || !r.Focused("Draft") || changes != 0 {
		t.Fatalf("restyle changed the compact extent, focus, or snap callback: panel=%v changes=%d", panel, changes)
	}
	r.Type("replacement")
	if draft != "replacement" {
		t.Fatalf("restyle lost the editor selection: %q", draft)
	}
	if err := r.Click("Resize drawer"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyEnd)
	panel = dialogBounds(t, r, ui.RoleDialog, "Settings")
	if panel.Y != 132 || panel.H != 360 || index != 1 || changes != 1 {
		t.Fatalf("keyboard did not reach the fully inset snap once: panel=%v index=%d changes=%d", panel, index, changes)
	}
}
