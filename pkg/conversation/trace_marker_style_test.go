package conversation

import (
	"bytes"

	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestMarkerSeraUsesLocalizedUppercaseAndRetainsNativeLinkName(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	render := func(reference bool) *ui.Tester {
		r := ui.NewTesterWith(func() {
			theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				MarkerWith(MarkerProps{}, func() {
					if reference {
						ui.Text("İLETİ")
						ui.Link("BİLDİRİM", "https://example.com").Style(s.Underline(true), s.UnderlineOffset(3), s.TextColor(tokens.MutedForeground))
						return
					}
					MarkerText("ileti", MarkerTextProps{Shimmer: true})
					MarkerLink("bildirim", "https://example.com")
				})
			})
		}, 220, 80, ui.TesterOptions{ReduceMotion: true})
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
	tokens := ui.NewSignal(theme.Light())
	open, draft := ui.NewSignal(true), ui.NewSignal("draft")
	mounts, changes := 0, 0
	var editor *ui.TextInputElement
	r := ui.NewTester(func() {
		theme.ScopeFrom(tokens.Get).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Direction(ui.RightToLeft).Children(func() {
			TraceCollapsible(open, TraceCollapsibleProps{Label: "Details", KeepMounted: true, Trigger: func() { TraceTitle("Inspect") },
				OnOpenChange: func(bool) { changes++ },
				Content: func() {
					editor = ui.TextInputBase(draft)
					editor.Label("Build note").Style(s.Width(s.Fill), s.Height(35))
					mounts++
				},
			})
		})
	}, 460, 240)
	r.Advance(300 * time.Millisecond)
	if err := r.Click("Build note"); err != nil {
		t.Fatal(err)
	}
	r.Key(ui.Cmd, ui.KeyA)
	mira := theme.Light()
	mira.Style = theme.StyleMira
	tokens.Set(mira)
	r.Frame()
	start, end := editor.TextSelection()
	selection := [2]int{start, end}
	if !r.Focused("Build note") || selection != [2]int{0, len(draft.Get())} || mounts != 1 {
		t.Fatalf("restyling lost editor state: focus=%v selection=%v mounts=%d", r.Focused("Build note"), selection, mounts)
	}
	r.Type("revised")
	if err := r.Click("Details"); err != nil {
		t.Fatal(err)
	}
	r.Advance(85 * time.Millisecond)
	sera := theme.Light()
	sera.Style = theme.StyleSera
	tokens.Set(sera)
	r.Frame()
	if _, visible := r.AccessByRole(ui.RoleTextField, "Build note"); visible || open.Get() {
		t.Fatal("restyling a closing disclosure exposed its editor")
	}
	if err := r.Click("Details"); err != nil {
		t.Fatal(err)
	}
	r.Advance(250 * time.Millisecond)
	panel := traceAccess(t, r, ui.RoleRegion, "Details").Bounds
	editorBounds := bubbleNode(t, r, ui.RoleTextField, "Build note").Bounds
	if editorBounds.Y-panel.Y != 12 || panel.H != 51 || !open.Get() || mounts != 1 || changes != 2 || draft.Get() != "revised" {
		t.Fatalf("reversal used stale layout or state: panel=%v editor=%v open=%v mounts=%d changes=%d draft=%q", panel, editor, open.Get(), mounts, changes, draft.Get())
	}
}
