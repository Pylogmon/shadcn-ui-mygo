package conversation

import (
	"bytes"

	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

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
