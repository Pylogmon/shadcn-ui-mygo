package desktop

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestPopoverAndHoverCardProfilesMatchFixedCSS(t *testing.T) {
	type surfaceMetrics struct {
		Padding, Radius, Ring, DarkRing, Font, Line float32
		Shadow                                      int
	}
	type metrics struct {
		SourceSHA256                         string
		Popover, HoverCard                   surfaceMetrics
		Gap, HeaderGap, TitleFont, TitleLine float32
		DescriptionLine, DescriptionTop      float32
		HoverWidth, TitleWeight              int
		TitleUppercase                       bool
	}
	data, err := os.ReadFile("testdata/shadcn-popups/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("popup style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			tokens := theme.Light()
			tokens.Style = preset
			popover, hover := popupstyle.Of(tokens, popupstyle.Popover), popupstyle.Of(tokens, popupstyle.HoverCard)
			measure := func(s popupstyle.Style) surfaceMetrics {
				return surfaceMetrics{s.Padding, s.Radius, s.Ring, s.DarkRing, s.Font, s.Line, s.Shadow}
			}
			want := fixture[preset]
			got := metrics{
				SourceSHA256: want.SourceSHA256, Popover: measure(popover), HoverCard: measure(hover),
				Gap: popover.Gap, HeaderGap: popover.HeaderGap, TitleFont: popover.TitleFont, TitleLine: popover.TitleLine,
				DescriptionLine: popover.DescriptionLine, DescriptionTop: popover.DescriptionTop, HoverWidth: hover.HoverWidth,
				TitleWeight: popover.TitleWeight, TitleUppercase: popover.TitleUppercase,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			open := true
			options := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
			ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Children(func() {
					body := func(child *ui.Context) {
						ui.Box(child).Size(20, 20).Role(ui.RoleImage).Label("First sample")
						ui.Box(child).Size(20, 20).Role(ui.RoleImage).Label("Second sample")
					}
					if err := Popover(c, host, "basic", ui.Button(c, "Trigger"), &open, PopoverProps{}, body); err != nil {
						t.Fatal(err)
					}
					if err := HoverCard(c, host, "hover", ui.Button(c, "Hover"), HoverCardProps{Open: &open}, body); err != nil {
						t.Fatal(err)
					}
				})
			}, 460, 300, options)
			if len(backend.surfaces) != 2 {
				t.Fatalf("expected two independent windows, got %d", len(backend.surfaces))
			}
			popup, card := backend.surfaces[0], backend.surfaces[1]
			if popup.spec.CornerRadius != 0 || card.spec.CornerRadius != 0 || card.spec.Width != want.HoverWidth {
				t.Fatalf("unexpected native chrome or width: popup=%+v hover=%+v", popup.spec, card.spec)
			}
			for _, sample := range []struct {
				surface *fakeSurface
				style   surfaceMetrics
				gap     float32
			}{{popup, want.Popover, want.Gap}, {card, want.HoverCard, 8}} {
				child := ui.NewTesterWith(sample.surface.view, sample.surface.spec.Width, 120, options)
				first := popupStyleBounds(t, child, ui.RoleImage, "First sample")
				second := popupStyleBounds(t, child, ui.RoleImage, "Second sample")
				if first.X != sample.style.Padding || first.Y != sample.style.Padding || second.Y-first.Y-first.H != sample.gap {
					t.Errorf("native padding/gap drift: first=%+v second=%+v style=%+v", first, second, sample.style)
				}
				picture := child.Image()
				corner := picture.RGBAAt(0, 0).A
				top, below := picture.RGBAAt(100, 0), picture.RGBAAt(100, 2)
				if (corner < 128) != (sample.style.Radius > 0) || top.A == 0 || top.R >= below.R {
					t.Errorf("unexpected corner or ring: corner alpha=%d top=%v below=%v", corner, top, below)
				}
			}
		})
	}
}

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
