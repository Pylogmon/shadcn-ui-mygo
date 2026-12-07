package desktop

import (
	"testing"

	s "github.com/egoist/mygo/style"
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
			styleTokens := ui.NewSignal(*tokens)
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			open, draft := ui.NewSignal(true), ui.NewSignal("original draft")
			options := ui.TesterOptions{ReduceMotion: true}
			parent := ui.NewTesterWith(func() {
				theme.ScopeFrom(func() *theme.Tokens { value := styleTokens.Get(); return &value }).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					anchor := ui.Button("Open details")
					draw := func() {
						PopoverHeader().Children(func() {
							PopoverTitle("ilerleme")
							PopoverDescription("Editable preview")
						})
						ui.TextInput(draft).Label("Draft").Style(s.Width(s.Fill))
					}
					var err error
					if hover {
						err = HoverCard(host, "details", anchor, HoverCardProps{Open: open}, draw)
					} else {
						err = Popover(host, "details", anchor, open, PopoverProps{}, draw)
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
			styleTokens.Set(*tokens)
			parent.Frame()
			child.Frame()
			if len(backend.surfaces) != 1 || window.closes != 0 || window.invalidates == 0 || !open.Get() || !child.Focused("Draft") {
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
			if draft.Get() != "replacement" {
				t.Fatalf("restyle lost native editor selection: %q", draft.Get())
			}
			if reads, writes := child.Untracked(), child.OwnedWrites(); len(reads) != 0 || len(writes) != 0 {
				t.Errorf("reactive diagnostics opening and restyling the child: reads=%v writes=%v", reads, writes)
			}
		})
	}
}

func TestNativeHoverCardUsesItsOwnSurfaceAndKeepsEditorAcrossParentRestyle(t *testing.T) {
	tokens := theme.Light()
	styleTokens := ui.NewSignal(*tokens)
	tokens.Radius = 24
	tokens.Popover = s.RGB(12, 22, 42)
	styleTokens.Set(*tokens)
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	open, draft := ui.NewSignal(true), ui.NewSignal("original draft")
	var renderedSurface, platformSurface s.Color
	options := ui.TesterOptions{ReduceMotion: true}
	parent := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens { value := styleTokens.Get(); return &value }).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			anchor := ui.Button("Open details")
			err := NativeHoverCard(host, "details", anchor, HoverCardProps{Open: open}, func() {
				renderedSurface, platformSurface = theme.SurfaceOf(), ui.Current().Theme().Surface
				ui.TextInput(draft).Label("Draft").Style(s.Width(s.Fill))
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
	tokens.Popover = s.RGB(230, 120, 100)
	styleTokens.Set(*tokens)
	parent.Frame()
	child.Frame()
	if len(backend.surfaces) != 1 || window.closes != 0 || !open.Get() || !child.Focused("Draft") {
		t.Fatalf("parent restyle replaced the native card: windows=%d closes=%d open=%t", len(backend.surfaces), window.closes, open.Get())
	}
	if window.spec.CornerRadius != 0 || renderedSurface != platformSurface {
		t.Fatalf("native card used parent style: native clip=%d surface=%v platform=%v", window.spec.CornerRadius, renderedSurface, platformSurface)
	}
	child.Type("replacement")
	if draft.Get() != "replacement" {
		t.Fatalf("restyle lost native editor selection: %q", draft.Get())
	}
}

func popupStyleBounds(t *testing.T, tester *ui.Tester, role ui.AccessRole, label string) ui.Rect {
	t.Helper()
	node, found := tester.AccessByRole(role, label)
	if !found {
		t.Fatalf("missing %v %q; texts=%v", role, label, tester.Texts())
	}
	return node.Bounds
}
