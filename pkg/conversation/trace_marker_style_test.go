package conversation

import (
	"bytes"
	"encoding/json"
	"image/color"
	"math"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTraceMarkerProfilesMatchPinnedCSS(t *testing.T) {
	type markerMetrics struct{ Font, Line, Icon, Tracking float32 }
	type traceMetrics struct {
		Font, Line, Icon, Gap                        float32
		Radius, FocusRing, FocusAlpha                float32
		PanelTop, PanelLeft, PanelPadding, PanelLine float32
	}
	raw, err := os.ReadFile("testdata/trace-marker-style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]struct {
		SourceSHA256 string
		Marker       markerMetrics
		Trace        traceMetrics
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("Trace and Marker style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want := fixture[preset]
			m, s := markerStyleOf(preset), traceStyleOf(preset)
			gotMarker := markerMetrics{m.font, m.line, m.icon, m.tracking}
			gotTrace := traceMetrics{s.font, s.line, s.icon, s.gap, s.radius, s.focusRing, s.focusAlpha, s.panelTop, s.panelLeft, s.panelPadding, s.panelLine}
			if len(want.SourceSHA256) != 64 || gotMarker != want.Marker || gotTrace != want.Trace {
				t.Fatalf("Marker %+v want %+v\nTrace %+v want %+v", gotMarker, want.Marker, gotTrace, want.Trace)
			}
			tokens := theme.Light()
			tokens.Style, tokens.Radius, tokens.Ring = preset, 10, ui.RGB(0, 0, 0)
			open := true
			var traceIcon, markerIcon ui.Rect
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(22).Background(ui.RGB(255, 255, 255)).Children(func() {
					TraceGroup(c, func(c *ui.Context) {
						TraceAction(c, TraceLineProps{Label: "Run"}, func(c *ui.Context) {
							TraceIcon(c, traceChevronIcon).Draw(func(_ *ui.Painter, r ui.Rect) { traceIcon = r })
							TraceTitle(c, "Run")
						})
						TraceCollapsible(c, &open, TraceCollapsibleProps{Label: "Details",
							Trigger: func(c *ui.Context) { TraceTitle(c, "Details") },
							Content: func(c *ui.Context) { ui.Box(c).Height(30).Role(ui.RoleImage).Label("Payload") },
						})
					})
					MarkerWith(c, MarkerProps{Status: true}, func(c *ui.Context) {
						MarkerIcon(c, traceChevronIcon).Draw(func(_ *ui.Painter, r ui.Rect) { markerIcon = r })
						MarkerText(c, "Activity")
					})
				})
			}, 360, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			action := traceAccess(t, r, ui.RoleButton, "Run").Bounds
			trigger := traceAccess(t, r, ui.RoleButton, "Details").Bounds
			panel := traceAccess(t, r, ui.RoleRegion, "Details").Bounds
			payload := traceAccess(t, r, ui.RoleImage, "Payload").Bounds
			marker := bubbleNode(t, r, ui.RoleText, "Activity").Bounds
			near := func(a, b float32) bool { return math.Abs(float64(a-b)) < .1 }
			if !near(action.H, want.Trace.Font*want.Trace.Line) || !near(trigger.Y-action.Y-action.H, want.Trace.Gap) ||
				!near(payload.Y-panel.Y, want.Trace.PanelTop) || !near(payload.X-panel.X, want.Trace.PanelLeft+want.Trace.PanelPadding+1) ||
				!near(marker.H, want.Marker.Font*want.Marker.Line) || traceIcon.W != want.Trace.Icon || markerIcon.W != want.Marker.Icon {
				t.Fatalf("unexpected geometry: action=%+v trigger=%+v payload=%+v panel=%+v marker=%+v icons=%+v/%+v", action, trigger, payload, panel, marker, traceIcon, markerIcon)
			}
			r.Key(0, ui.KeyTab)
			img := r.Image()
			x, y := int(action.X), int(action.Y+action.H/2)
			ring, outside := img.RGBAAt(x-1, y), img.RGBAAt(x-int(want.Trace.FocusRing)-1, y)
			if !r.Focused("Run") || math.Abs(float64(ring.R)-255*(1-float64(want.Trace.FocusAlpha))) > 12 ||
				outside != (color.RGBA{255, 255, 255, 255}) {
				t.Fatalf("unexpected Trace focus ring: center=%v outside=%v width=%v", ring, outside, want.Trace.FocusRing)
			}
		})
	}
}

func TestMarkerSeraUsesLocalizedUppercaseAndRetainsNativeLinkName(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	render := func(reference bool) *ui.Tester {
		r := ui.NewTesterWith(func(c *ui.Context) {
			theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
				MarkerWith(c, MarkerProps{}, func(c *ui.Context) {
					if reference {
						ui.Text(c, "İLETİ")
						ui.Link(c, "BİLDİRİM", "https://example.com").Underline().UnderlineOffset(3).TextColor(tokens.MutedForeground)
						return
					}
					MarkerText(c, "ileti", MarkerTextProps{Shimmer: true})
					MarkerLink(c, "bildirim", "https://example.com")
				})
			})
		}, 220, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		r.SetLocale("tr-TR")
		return r
	}
	actual, reference := render(false), render(true)
	bubbleNode(t, actual, ui.RoleText, "ileti")
	bubbleNode(t, actual, ui.RoleLink, "bildirim")
	if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
		t.Fatal("Sera did not paint localized Marker text and link")
	}
	actual.Key(0, ui.KeyTab)
	actual.Key(0, ui.KeyEnter)
	if urls := actual.OpenedURLs(); len(urls) != 1 || urls[0] != "https://example.com" {
		t.Fatalf("restyled link did not use native keyboard activation: %v", urls)
	}
}

func TestTraceRestyleKeepsEditorAndUsesCurrentDisclosureMargins(t *testing.T) {
	tokens := theme.Light()
	open, draft := true, "draft"
	mounts, changes := 0, 0
	var selection [2]int
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Direction(ui.RightToLeft).Padding(16).Children(func() {
			TraceCollapsible(c, &open, TraceCollapsibleProps{Label: "Details", KeepMounted: true, Trigger: func(c *ui.Context) { TraceTitle(c, "Inspect") },
				OnOpenChange: func(bool) { changes++ },
				Content: func(c *ui.Context) {
					editor := ui.TextInputBase(c, &draft).Label("Build note").FillWidth().Height(35)
					ui.Local(editor, "trace-editor-mount", func() bool { mounts++; return true })
					selection[0], selection[1] = editor.TextSelection()
				},
			})
		})
	}, 460, 240)
	r.Advance(300 * time.Millisecond)
	if err := r.Click("Build note"); err != nil {
		t.Fatal(err)
	}
	r.Key(ui.Cmd, ui.KeyA)
	tokens.Style = theme.StyleMira
	r.Frame()
	if !r.Focused("Build note") || selection != [2]int{0, len(draft)} || mounts != 1 {
		t.Fatalf("restyling lost editor state: focus=%v selection=%v mounts=%d", r.Focused("Build note"), selection, mounts)
	}
	r.Type("revised")
	if err := r.Click("Details"); err != nil {
		t.Fatal(err)
	}
	r.Advance(85 * time.Millisecond)
	tokens.Style = theme.StyleSera
	r.Frame()
	if _, visible := r.AccessByRole(ui.RoleTextField, "Build note"); visible || open {
		t.Fatal("restyling a closing disclosure exposed its editor")
	}
	if err := r.Click("Details"); err != nil {
		t.Fatal(err)
	}
	r.Advance(250 * time.Millisecond)
	panel := traceAccess(t, r, ui.RoleRegion, "Details").Bounds
	editor := bubbleNode(t, r, ui.RoleTextField, "Build note").Bounds
	if editor.Y-panel.Y != 12 || panel.H != 51 || !open || mounts != 1 || changes != 2 || draft != "revised" {
		t.Fatalf("reversal used stale layout or state: panel=%v editor=%v open=%v mounts=%d changes=%d draft=%q", panel, editor, open, mounts, changes, draft)
	}
}
