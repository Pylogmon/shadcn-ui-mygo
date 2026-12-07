package navigation

import (
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestNavigationPanelStyleChangeKeepsRTLWindowAndEditor(t *testing.T) {
	backend := &panelBackend{}
	host := desktop.NewHostWithBackend(backend)
	tokens := theme.Light()
	preset := ui.NewSignal(theme.StyleLyra)
	draft, route, openKey := ui.NewSignal("Navigation"), ui.NewSignal(""), ui.NewSignal("guide")
	var nativeEditor *ui.TextInputElement
	props := NavigationMenuProps{OpenKey: openKey, Items: []NavigationMenuItem{{
		Key: "guide", Label: "Guide", Width: 220,
		Content: func(_ *ui.Context, _ func(string)) {
			nativeEditor = ui.TextInputBase(draft)
			nativeEditor.Label("Route draft").Style(s.Width(s.Fill), s.Height(28))
		},
	}}, OnOpenChange: func(next string, _ *NavigationMenuOpenChange) { openKey.Set(next) }}
	opts := ui.TesterOptions{ReduceMotion: true}
	parent := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			next := *tokens
			next.Style = preset.Get()
			return &next
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Direction(ui.RightToLeft).Children(func() {

			if _, err := NavigationMenuWith(host, "restyle", route, props); err != nil {
				t.Fatal(err)
			}
		})
	}, 440, 240, opts)
	if len(backend.surfaces) != 1 {
		t.Fatalf("opened %d Flyouts, want 1", len(backend.surfaces))
	}
	surface := backend.surfaces[0]
	child := ui.NewTesterWith(surface.view, float32(surface.spec.Width), float32(surface.spec.Height), opts)
	surface.tester = child
	parent.Frame()
	surface.Focus()
	if err := child.Click("Route draft"); err != nil {
		t.Fatal(err)
	}
	child.Key(ui.Cmd, ui.KeyA)
	child.Frame()
	if a, z := nativeEditor.TextSelection(); !child.Focused("Route draft") || a != 0 || z != len(draft.Get()) {
		t.Fatalf("editor focus before restyling: selection=%d..%d focused=%v", a, z, child.Focused("Route draft"))
	}
	preset.Set(theme.StyleLuma)
	parent.Frame()
	child.Frame()
	parent.Frame()
	editor, ok := child.AccessByRole(ui.RoleTextField, "Route draft")
	a, z := nativeEditor.TextSelection()
	if !ok || surface.closes != 0 || len(backend.surfaces) != 1 || surface.spec.Height != 48 ||
		surface.spec.Placement != mygo.PlacementBottomEnd || editor.Bounds.X != 12 || editor.Bounds.Y != 10 ||
		!child.Focused("Route draft") || a != 0 || z != len(draft.Get()) {
		t.Fatalf("restyling lost RTL geometry or editor state: spec=%+v editor=%+v selection=%d..%d", surface.spec, editor, a, z)
	}
	child.Type("Ready")
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if draft.Get() != "Ready" || host.IsOpen("restyle") || !parent.Focused("Guide") {
		t.Fatalf("editing or focus restoration failed: draft=%q open=%v focused=%v", draft.Get(), host.IsOpen("restyle"), parent.Focused("Guide"))
	}
}
