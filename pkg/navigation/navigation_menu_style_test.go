package navigation

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestNavigationMenuProfilesMatchPinnedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                  string
		Font, Line, TriggerX, TriggerY, TriggerRadius float32
		Ring, RingAlpha                               float32
		LinkPad, LinkRadius, Icon, Gap                float32
		ContentPad, ContentEnd                        float32
		IndicatorRadius                               float32
		PanelRadius, PanelRing, DarkPanelRing         float32
		PanelShadow                                   int
	}
	data, err := os.ReadFile("testdata/navigation-menu-style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("navigation style inventory differs from the fixed CSS")
	}
	opts := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want := fixture[preset]
			tokens := theme.Light()
			tokens.Style = preset
			style := navigationMenuStyleOf(preset)
			panel := popupstyle.Of(tokens, popupstyle.NavigationMenu)
			got := metrics{
				SourceSHA256: want.SourceSHA256, Font: style.font, Line: style.line,
				TriggerX: style.triggerX, TriggerY: style.triggerY, TriggerRadius: style.triggerRadius,
				Ring: style.ring, RingAlpha: style.ringAlpha,
				LinkPad: style.linkPad, LinkRadius: style.linkRadius, Icon: style.icon, Gap: style.gap,
				ContentPad: style.contentPad, ContentEnd: style.contentEnd, IndicatorRadius: style.indicatorRadius,
				PanelRadius: panel.Radius, PanelRing: panel.Ring, DarkPanelRing: panel.DarkRing, PanelShadow: panel.Shadow,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			backend := &panelBackend{}
			host := desktop.NewHostWithBackend(backend)
			route := "first"
			parent := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
					host.BeginFrame()
					defer host.EndFrame()
					_, err := NavigationMenuWith(c, host, "styles", &route, NavigationMenuProps{
						DefaultOpenKey: "docs", Items: []NavigationMenuItem{{Key: "docs", Label: "Learn", Width: 220, Height: 120,
							Links: []NavItem{{Key: "first", Label: "Get started"}}}},
					})
					if err != nil {
						t.Fatal(err)
					}
				})
			}, 400, 250, opts)
			trigger, ok := parent.AccessByRole(ui.RoleButton, "Learn")
			if height := want.Font*want.Line + 2*want.TriggerY; !ok || math.Abs(float64(trigger.Bounds.H-height)) > .1 {
				t.Fatalf("trigger=%+v want height %v", trigger.Bounds, height)
			}
			if len(backend.surfaces) != 1 {
				t.Fatalf("opened %d Flyouts, want 1", len(backend.surfaces))
			}
			surface := backend.surfaces[0]
			child := ui.NewTesterWith(surface.view, surface.spec.Width, surface.spec.Height, opts)
			link, ok := child.AccessByRole(ui.RoleLink, "Get started")
			if !ok || link.Current != ui.CurrentPage || link.Bounds.X != want.ContentPad || link.Bounds.Y != want.ContentPad ||
				link.Bounds.W != float32(surface.spec.Width)-want.ContentPad-want.ContentEnd {
				t.Fatalf("link=%+v want insets %v/%v", link, want.ContentPad, want.ContentEnd)
			}
			picture := child.Image()
			corner, edge, inside := picture.RGBAAt(0, 0), picture.RGBAAt(110, 0), picture.RGBAAt(110, 2)
			if (corner.A < 128) != (want.PanelRadius > 0) || edge.A == 0 || edge.R >= inside.R {
				t.Fatalf("profile did not paint the viewport corner and ring: corner=%v edge=%v inside=%v", corner, edge, inside)
			}
		})
	}
}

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
