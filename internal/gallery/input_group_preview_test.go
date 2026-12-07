package gallery

import (
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func inputGroupAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := r.AccessByRole(role, name)
	if !ok || a.Offscreen {
		t.Fatalf("missing native control %v %q", role, name)
	}
	return a
}
func inputGroupClick(t *testing.T, r *ui.Tester, name string) {
	t.Helper()
	a, ok := r.AccessNamed(name)
	if !ok || a.Offscreen {
		t.Fatalf("missing action %q", name)
	}
	r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.Frame()
}
func inputGroupType(t *testing.T, r *ui.Tester, name, text string) {
	t.Helper()
	a := inputGroupAccess(t, r, ui.RoleTextField, name)
	r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.Key(ui.Cmd, ui.KeyA)
	r.Type(text)
	r.Frame()
}
func inputGroupSnapshot(t *testing.T, r *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("GALLERY_INPUT_GROUP_SNAPSHOT_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, r.Image())
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("snapshot %v/%v", err, closeErr)
	}
}
func inputGroupChoose(t *testing.T, r *ui.Tester, b *creatorPopupBackend, trigger, choice string) {
	t.Helper()
	before := len(b.surfaces)
	inputGroupClick(t, r, trigger)
	if len(b.surfaces) != before+1 {
		t.Fatalf("%s did not open an independent Flyout", trigger)
	}
	child := b.surfaces[len(b.surfaces)-1]
	child.tester.Advance(time.Second)
	if _, ok := child.tester.AccessByRole(ui.RoleMenuItem, choice); !ok {
		t.Fatal("missing child menu item", choice)
	}
	if err := child.tester.Click(choice); err != nil {
		t.Fatal(err)
	}
	r.Frame()
}

func TestInputGroupPreviewNativeWorkflow(t *testing.T) {
	p := &inputGroupPreviewState{}
	b := &creatorPopupBackend{}
	h := desktop.NewHostWithBackend(b)
	dark, native, show := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.DynamicOn(dark.Get, func(isDark bool) {
			tokens := theme.Preset("blue", isDark)
			theme.Scope(tokens).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(tokens.Background), s.TextColor(tokens.Foreground)).Children(func() {
				ui.DynamicOn(show.Get, func(visible bool) {
					if visible {
						ui.DynamicOn(native.Get, func(useNative bool) { p.view(h, useNative) })
					} else {
						ui.Text("Another Gallery page")
					}
				})
			})
		})
	}, 1040, 960, ui.TesterOptions{ReduceMotion: true})
	selection := func() [2]int {
		start, end := p.draftHandle.TextSelection()
		return [2]int{start, end}
	}
	// The real asynchronous clipboard acknowledgment, including refusal, drives
	// status. No completion callback is called directly by this test.
	r.SetClipboard("kept clipboard")
	r.FailClipboard(errors.New("clipboard temporarily locked"))
	inputGroupClick(t, r, "Copy link")
	if r.Clipboard() != "kept clipboard" || !strings.Contains(p.feedback.Get(), "Could not copy link") || p.copyState.Get().kind != "" {
		t.Fatal("failed clipboard write claimed success")
	}
	r.FailClipboard(nil)
	inputGroupClick(t, r, "Copy link")
	if r.Clipboard() != signalField(&p.link).Peek() || p.feedback.Get() != "Copied link." || p.copyState.Get().kind != "link" {
		t.Fatal("clipboard acknowledgment did not update copy state")
	}
	inputGroupClick(t, r, "Favorite site toggle")
	if !p.favorite.Get() {
		t.Fatal("favorite button did not change app state")
	}
	inputGroupType(t, r, "Search query", "native")
	inputGroupChoose(t, r, b, "Search target", "Blog Posts")
	captionCount := 0
	for _, text := range r.Texts() {
		if text == "Blog Posts" {
			captionCount++
		}
	}
	if captionCount != 1 {
		t.Fatalf("search trigger repeated its visible caption %d times", captionCount)
	}
	inputGroupClick(t, r, "Search")
	if p.target.Get() != "Blog Posts" || !slices.Equal(p.results.Get(), []string{"Building native forms"}) {
		t.Fatalf("target/search action not meaningful: %q %v", p.target.Get(), p.results.Get())
	}
	inputGroupType(t, r, "Draft file name", "drafts/example.js")
	inputGroupChoose(t, r, b, "Draft file actions", "Settings")
	inputGroupClick(t, r, "Monospace preview")
	if !p.settingsOpen.Get() || signalField(&p.monospace).Peek() {
		t.Fatal("file settings did not control preview")
	}
	inputGroupChoose(t, r, b, "Draft file actions", "Copy file name")
	if r.Clipboard() != "drafts/example.js" || p.feedback.Get() != "Copied file name." {
		t.Fatal("file action did not copy current filename")
	}
	inputGroupChoose(t, r, b, "Draft file actions", "Show file details")
	if !p.detailsOpen.Get() {
		t.Fatal("file detail action is inert")
	}
	inputGroupType(t, r, "Draft text", "alpha\nbeta 😀")
	if !r.HasText("Line 2, Column 7") {
		t.Fatal("typing did not update the draft caret position")
	}
	r.Key(ui.Shift, ui.KeyLeft)
	r.Frame()
	if !r.HasText("Line 2, Column 6") {
		t.Fatal("moving the draft caret left did not update its position")
	}
	before := selection()
	if before[0] == before[1] {
		t.Fatal("native textarea selection guard was empty")
	}
	inputGroupClick(t, r, "Preview draft")
	if !p.previewed.Get() || p.preview.Get() != signalField(&p.draft).Peek() || selection() != before || !r.HasText("Draft preview") || !r.HasText("alpha\nbeta 😀") {
		t.Fatalf("preview replaced editor or lost real selection: %v→%v", before, selection())
	}
	inputGroupClick(t, r, "Copy draft")
	if r.Clipboard() != signalField(&p.draft).Peek() || p.feedback.Get() != "Copied draft." || selection() != before {
		t.Fatal("block addon copy lost editor text/selection or clipboard feedback")
	}
	inputGroupSnapshot(t, r, "input-groups-light")
	inputGroupClick(t, r, "Reset draft")
	if signalField(&p.draft).Peek() != inputGroupInitialDraft || p.previewed.Get() || inputGroupAccess(t, r, ui.RoleTextField, "Draft text").Value != inputGroupInitialDraft {
		t.Fatal("reset did not update actual native textarea")
	}
	inputGroupClick(t, r, "Site information")
	info := b.surfaces[len(b.surfaces)-1]
	info.tester.Advance(time.Second)
	if !info.tester.HasText("Example address") || !info.tester.HasText("https://example.com") {
		t.Fatal("site info did not use separate current child content")
	}
	// A single switch to the OS route also verifies mode change closes the old
	// child, without rerunning the complete workflow for each implementation.
	native.Set(true)
	r.Frame()
	if !info.didClose || signalField(&p.infoOpen).Peek() {
		t.Fatal("native route switch leaked old Flyout")
	}
	count := len(b.surfaces)
	inputGroupClick(t, r, "Search target")
	if len(b.surfaces) != count || !slices.Contains(r.Menu(), "Changelog") {
		t.Fatal("Native route did not register OS menu")
	}
	if err := r.ChooseMenuItem("Changelog"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if p.target.Get() != "Changelog" {
		t.Fatal("OS menu choice did not reach model")
	}
	inputGroupClick(t, r, "Preview draft")
	dark.Set(true)
	r.Frame()
	inputGroupSnapshot(t, r, "input-groups-dark")
	show.Set(false)
	r.Frame()
	show.Set(true)
	r.Frame()
	if signalField(&p.draft).Peek() != inputGroupInitialDraft || signalField(&p.fileName).Peek() != "drafts/example.js" || !p.favorite.Get() || p.target.Get() != "Changelog" {
		t.Fatal("page change discarded app-owned values")
	}
}

func TestInputGroupPreviewMissingHostReportsPopupError(t *testing.T) {
	p := &inputGroupPreviewState{}
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() { p.view(nil, false) })
	}, 1040, 960, ui.TesterOptions{ReduceMotion: true})
	if p.popupError.Get() != "" || signalField(&p.infoOpen).Peek() {
		t.Fatal("missing Host reported an initial popup error before activation")
	}
	for _, a := range r.AccessAll() {
		if a.Role == ui.RoleAlert {
			t.Fatal("initial inactive popup exposed an alert")
		}
	}
	inputGroupClick(t, r, "Site information")
	if signalField(&p.infoOpen).Peek() || !strings.Contains(p.popupError.Get(), "site information") {
		t.Fatal("missing Host info activation was silent or left popup open")
	}
	inputGroupClick(t, r, "Search target")
	if signalField(&p.targetOpen).Peek() || p.popupError.Get() == "" {
		t.Fatal("missing Host silently opened a parent-bounded fallback")
	}
	if a, ok := r.AccessByRole(ui.RoleAlert, p.popupError.Get()); !ok || a.Name == "" {
		t.Fatal("missing Host error not exposed")
	}
}
