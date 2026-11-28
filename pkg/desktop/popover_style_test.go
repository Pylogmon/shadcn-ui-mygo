package desktop

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestPopoverAndHoverCardRestyleWithoutReplacingChild(t *testing.T) {
	for _, hover := range []bool{false, true} {
		name := "Popover"
		if hover {
			name = "HoverCard"
		}
		t.Run(name, func(t *testing.T) {
			tokens := theme.Light()
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			open, draft := true, "original draft"
			options := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
			parent := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Children(func() {
					anchor := ui.Button(c, "Open details")
					draw := func(child *ui.Context) {
						PopoverHeader(child).Children(func() {
							PopoverTitle(child, "ilerleme")
							PopoverDescription(child, "Editable preview")
						})
						ui.TextInput(child, &draft).Label("Draft").FillWidth()
					}
					var err error
					if hover {
						err = HoverCard(c, host, "details", anchor, HoverCardProps{Open: &open}, draw)
					} else {
						err = Popover(c, host, "details", anchor, &open, PopoverProps{}, draw)
					}
					if err != nil {
						t.Fatal(err)
					}
				})
			}, 480, 320, options)
			if len(backend.surfaces) != 1 {
				t.Fatalf("expected a single native surface, got %d", len(backend.surfaces))
			}
			window := backend.surfaces[0]
			child := ui.NewTesterWith(window.view, 340, 160, options)
			child.SetLocale("tr-TR")
			initial := popupStyleBounds(t, child, ui.RoleTextField, "Draft")
			if err := child.Click("Draft"); err != nil {
				t.Fatal(err)
			}
			child.Command("selectAll")
			tokens.Style = theme.StyleSera
			parent.Frame()
			child.Frame()
			if len(backend.surfaces) != 1 || window.closes != 0 || window.invalidates == 0 || !open || !child.Focused("Draft") {
				t.Fatal("changing style did not refresh the same focused native child")
			}
			popupStyleBounds(t, child, ui.RoleHeading, "ilerleme")
			if !hover {
				panel, found := child.AccessByRole(ui.RoleDialog, "ilerleme")
				if !found || panel.Description != "Editable preview" {
					t.Fatalf("missing native title or description relationship: %+v", panel)
				}
			}
			if after := popupStyleBounds(t, child, ui.RoleTextField, "Draft"); hover && after.W-initial.W != 32 {
				t.Fatalf("fitted HoverCard width did not grow from 256 to 288: before=%+v after=%+v", initial, after)
			}
			child.Type("replacement")
			if draft != "replacement" {
				t.Fatalf("restyle lost native editor selection: %q", draft)
			}
		})
	}
}

func TestNativeHoverCardUsesItsOwnSurfaceAndKeepsEditorAcrossParentRestyle(t *testing.T) {
	tokens := theme.Light()
	tokens.Radius = 24
	tokens.Popover = ui.RGB(12, 22, 42)
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	open, draft := true, "original draft"
	var renderedSurface, platformSurface ui.Color
	options := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
	parent := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			anchor := ui.Button(c, "Open details")
			err := NativeHoverCard(c, host, "details", anchor, HoverCardProps{Open: &open}, func(child *ui.Context) {
				renderedSurface, platformSurface = theme.SurfaceOf(child), child.Theme().Surface
				ui.TextInput(child, &draft).Label("Draft").FillWidth()
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}, 480, 320, options)
	if len(backend.surfaces) != 1 {
		t.Fatalf("expected one native window, got %d", len(backend.surfaces))
	}
	window := backend.surfaces[0]
	child := ui.NewTesterWith(window.view, 320, 120, options)
	if err := child.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	child.Command("selectAll")
	tokens.Radius = 3
	tokens.Popover = ui.RGB(230, 120, 100)
	parent.Frame()
	child.Frame()
	if len(backend.surfaces) != 1 || window.closes != 0 || !open || !child.Focused("Draft") {
		t.Fatalf("parent restyle replaced the native card: windows=%d closes=%d open=%t", len(backend.surfaces), window.closes, open)
	}
	if window.spec.CornerRadius != 0 || renderedSurface != platformSurface {
		t.Fatalf("native card used parent style: native clip=%d surface=%v platform=%v", window.spec.CornerRadius, renderedSurface, platformSurface)
	}
	child.Type("replacement")
	if draft != "replacement" {
		t.Fatalf("restyle lost native editor selection: %q", draft)
	}
}

func popupStyleBounds(t *testing.T, tester *ui.Tester, role ui.Role, label string) ui.Rect {
	t.Helper()
	node, found := tester.AccessByRole(role, label)
	if !found {
		t.Fatalf("missing %v %q", role, label)
	}
	return node.Bounds
}
