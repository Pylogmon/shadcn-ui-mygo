package display

import (
	"encoding/json"
	"image/color"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestAccordionStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                      string
		RootRadius, TriggerRadius         float32
		X, Y, PanelX, PanelBottom, Gap    float32
		Font, Line, Icon, Ring, RingAlpha float32
		Weight                            int
	}
	data, err := os.ReadFile("testdata/shadcn-disclosure/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(fixture) != len(styles) {
		t.Fatal("accordion style inventory differs from fixed CSS")
	}
	for _, style := range styles {
		t.Run(string(style), func(t *testing.T) {
			want, s := fixture[style], accordionStyleOf(style)
			got := metrics{SourceSHA256: want.SourceSHA256, RootRadius: s.rootRadius, TriggerRadius: s.triggerRadius,
				X: s.x, Y: s.y, PanelX: s.panelX, PanelBottom: s.panelBottom, Gap: s.gap,
				Font: s.font, Line: s.line, Icon: s.icon, Ring: s.ring, RingAlpha: s.ringAlpha, Weight: s.weight,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Errorf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style = style
			tokens.Background, tokens.Muted = ui.RGB(0, 0, 0), ui.RGB(255, 0, 0)
			open := true
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(24).Background(tokens.Background).Children(func() {
					Accordion(c, AccordionProps{Items: []AccordionItem{{Title: "Details", Open: &open, Content: func() {
						ui.Box(c).FillWidth().Height(20).Label("Panel body")
					}}}}).Width(220).Label("Accordion box")
				})
			}, 280, 170, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			trigger := disclosureAccess(t, r, "Details").Bounds
			panel, panelOK := r.AccessByRole(ui.RoleRegion, "Details")
			body, bodyOK := r.Find("Panel body")
			box, boxOK := r.Find("Accordion box")
			border, red := float32(0), uint8(0)
			if want.RootRadius > 0 {
				border, red = 1, 128
			}
			triggerHeight := max(want.Font*want.Line, want.Icon) + 2*want.Y + 2
			if math.Abs(float64(trigger.H-triggerHeight)) > .1 || !boxOK || trigger.X-box.X != border {
				t.Errorf("native trigger=%+v root=%+v, want height %g and inset %g", trigger, box, triggerHeight, border)
			}
			if !panelOK || !bodyOK || panel.Bounds.H != 20+want.PanelBottom || body.X-panel.Bounds.X != want.PanelX {
				t.Errorf("panel=%+v body=%+v, want padding %g/%g", panel, body, want.PanelX, want.PanelBottom)
			}
			pixel := r.Image().RGBAAt(int(trigger.X+trigger.W/2), int(trigger.Y+trigger.H/2))
			if pixel != (color.RGBA{R: red, A: 255}) {
				t.Errorf("open item painted %v, want red channel %d", pixel, red)
			}
		})
	}
}

func TestAccordionRestylePreservesEditorSelectionAndOpenSet(t *testing.T) {
	tokens := theme.Light()
	keys := []string{"settings"}
	draft := "existing draft"
	changes := 0
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Children(func() {
			Accordion(c, AccordionProps{OpenKeys: &keys, OnChange: func([]string) { changes++ }, Items: []AccordionItem{
				{Key: "settings", Title: "Settings", KeepMounted: true, Content: func() {
					control.Input(c, &draft, control.InputProps{Label: "Draft"})
				}},
				{Key: "files", Title: "Files"},
			}})
		})
	}, 480, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	displayClick(t, r, "Draft")
	r.Command("selectAll")
	tokens.Style = theme.StyleMira
	r.Frame()
	if !r.Focused("Draft") || !slices.Equal(keys, []string{"settings"}) || changes != 0 {
		t.Fatalf("restyling changed the editor focus or open set: %v, %d callbacks", keys, changes)
	}
	r.Type("replacement")
	if draft != "replacement" {
		t.Fatalf("restyling lost the native selection: %q", draft)
	}
	r.Key(ui.Shift, ui.KeyTab)
	r.Key(0, ui.KeySpace)
	if len(keys) != 0 || changes != 1 || !r.Focused("Settings") {
		t.Fatalf("styled trigger failed native keyboard close: keys=%v events=%d", keys, changes)
	}
}
