package navigation

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestNavigationPanelStyleChangeKeepsRTLWindowAndEditor(t *testing.T) {
	backend := &panelBackend{}
	host := desktop.NewHostWithBackend(backend)
	tokens := theme.Light()
	tokens.Style = theme.StyleLyra
	draft, route, openKey := "Navigation", "", "guide"
	var selection [2]int
	props := NavigationMenuProps{OpenKey: &openKey, Items: []NavigationMenuItem{{
		Key: "guide", Label: "Guide", Width: 220,
		Content: func(c *ui.Context, _ func(string)) {
			editor := ui.TextInputBase(c, &draft).Label("Route draft").FillWidth().Height(28)
			selection[0], selection[1] = editor.TextSelection()
		},
	}}, OnOpenChange: func(next string, _ *NavigationMenuOpenChange) { openKey = next }}
	opts := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
	parent := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(16).Direction(ui.RightToLeft).Children(func() {
			host.BeginFrame()
			defer host.EndFrame()
			if _, err := NavigationMenuWith(c, host, "restyle", &route, props); err != nil {
				t.Fatal(err)
			}
		})
	}, 440, 240, opts)
	if len(backend.surfaces) != 1 {
		t.Fatalf("opened %d Flyouts, want 1", len(backend.surfaces))
	}
	surface := backend.surfaces[0]
	child := ui.NewTesterWith(surface.view, surface.spec.Width, surface.spec.Height, opts)
	surface.tester = child
	parent.Frame()
	surface.Focus()
	if err := child.Click("Route draft"); err != nil {
		t.Fatal(err)
	}
	child.Key(ui.Cmd, ui.KeyA)
	child.Frame()
	if !child.Focused("Route draft") || selection != [2]int{0, len(draft)} {
		t.Fatalf("editor focus before restyling: selection=%v focused=%v", selection, child.Focused("Route draft"))
	}
	tokens.Style = theme.StyleLuma
	parent.Frame()
	child.Frame()
	parent.Frame()
	editor, ok := child.AccessByRole(ui.RoleTextField, "Route draft")
	if !ok || surface.closes != 0 || len(backend.surfaces) != 1 || surface.spec.Height != 48 ||
		surface.spec.Placement != mygo.PlacementBottomEnd || editor.Bounds.X != 12 || editor.Bounds.Y != 10 ||
		!child.Focused("Route draft") || selection != [2]int{0, len(draft)} {
		t.Fatalf("restyling lost RTL geometry or editor state: spec=%+v editor=%+v selection=%v", surface.spec, editor, selection)
	}
	child.Type("Ready")
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if draft != "Ready" || host.IsOpen("restyle") || !parent.Focused("Guide") {
		t.Fatalf("editing or focus restoration failed: draft=%q open=%v focused=%v", draft, host.IsOpen("restyle"), parent.Focused("Guide"))
	}
}
