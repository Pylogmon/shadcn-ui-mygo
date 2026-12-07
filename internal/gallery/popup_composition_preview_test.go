package gallery

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type sourcePopupBackend struct {
	surfaces []*sourcePopupSurface
	parent   *ui.Context
}
type sourcePopupSurface struct {
	spec     desktop.Spec
	tester   *ui.Tester
	context  *ui.Context
	closed   func()
	didClose bool
	font     string
}

func (b *sourcePopupBackend) Open(spec desktop.Spec, view func(), closed func()) (desktop.Surface, error) {
	s := &sourcePopupSurface{spec: spec, closed: closed}
	b.surfaces = append(b.surfaces, s)
	platform := *ui.DarkTheme()
	platform.Font, platform.FontSize = "monospace", 17
	s.tester = ui.NewTesterWith(func() {
		c := ui.Current()
		s.context = c
		c.SetTheme(&platform)
		view()
		s.font = c.Theme().Font
	}, float32(max(1, spec.Width)), float32(max(1, spec.Height)), ui.TesterOptions{ReduceMotion: true, Dark: true})
	return s, nil
}
func (b *sourcePopupBackend) InvalidateParent()   {}
func (s *sourcePopupSurface) SetAnchor(r ui.Rect) { s.spec.Anchor = r }
func (s *sourcePopupSurface) Invalidate()         { s.tester.Frame() }
func (s *sourcePopupSurface) SetSize(width, height int) {
	s.spec.Width, s.spec.Height = width, height
	if s.tester != nil {
		s.tester.Resize(float32(width), float32(height))
	}
}
func (s *sourcePopupSurface) IsFocused() bool { return false }
func (s *sourcePopupSurface) Close() {
	if !s.didClose {
		s.didClose = true
		s.closed()
	}
}

func popupCompositionSnapshot(t *testing.T, r *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("GALLERY_POPUP_COMPOSITION_SNAPSHOT_DIR")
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
		t.Fatalf("popup image %v/%v", err, closeErr)
	}
}

// One source workflow uses independent native Contexts. An injected public
// Backend and real ui.Tester input do not claim an operating-system matrix.
func TestPopupCompositionsIndependentSourceWorkflow(t *testing.T) {
	p := &popupCompositionPreviewState{}
	b := &sourcePopupBackend{}
	h := desktop.NewHostWithBackend(b)
	native, dark, visible := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
	r := ui.NewTesterWith(func() {
		tokens := theme.Preset("blue", dark.Peek())
		theme.ScopeFrom(func() *theme.Tokens { return theme.Preset("blue", dark.Get()) }).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(16), style.Background(tokens.Background), style.TextColor(tokens.Foreground)).Children(func() {

			ui.Row().Style(style.Gap(8)).Children(func() {
				// TODO(mygo 1.0): this handler changes visible, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				ui.Button("Leave popup examples").OnClick(func() {
					visible.Set(false)
				})
				ui.Button("Show popup examples").OnClick(func() {
					visible.Set(true)
				})
			})
			ui.Show(visible, func() {
				ui.DynamicOn(native.Get, func(native bool) { p.view(h, native) })
			})
			ui.Show(func() bool { return !visible.Get() }, func() { ui.Text("Another application page") })
		})
	}, 620, 900, ui.TesterOptions{ReduceMotion: true})
	access := func(role ui.AccessRole, label string) ui.AccessInfo {
		t.Helper()
		a, ok := r.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %q role %v", label, role)
		}
		return a
	}
	click := func(label string) {
		t.Helper()
		if err := r.Click(label); err != nil {
			t.Fatal(err)
		}
		r.Frame()
	}
	choose := func(selector, label string) {
		t.Helper()
		click(selector)
		if err := r.ChooseMenuItem(label); err != nil {
			t.Fatal(err)
		}
		r.Frame()
	}
	latest := func() *sourcePopupSurface {
		t.Helper()
		if len(b.surfaces) == 0 {
			t.Fatal("no independent native surface")
		}
		return b.surfaces[len(b.surfaces)-1]
	}
	closeChild := func(s *sourcePopupSurface) { t.Helper(); s.Close(); r.Frame() }
	if signalField(&p.popupError).Peek() != "" || signalField(&p.popoverRecipe).Peek() != "dimensions" {
		t.Fatalf("initial quiet state: %q", signalField(&p.popupError).Peek())
	}
	click("Open dimensions popover")
	s := latest()
	if r.HasText("Max. width") || !s.tester.HasText("Max. width") || !s.spec.SystemPopover || s.spec.Placement != mygo.PlacementBottom {
		t.Fatal("source dimensions did not use an independent centered native window")
	}
	if s.font != "monospace" {
		t.Fatalf("Native lost its own platform font: %q", s.font)
	}
	if err := s.tester.Click("Width"); err != nil {
		t.Fatal(err)
	}
	s.tester.Key(ui.Cmd, ui.KeyA)
	s.tester.Type("75%")
	if signalField(&p.dimensions[0]).Peek() != "75%" {
		t.Fatal("child editor did not update application draft")
	}
	dialog, ok := s.tester.AccessByRole(ui.RoleDialog, "Dimensions")
	if !ok || dialog.Name != "Dimensions" || len(dialog.DescribedBy) != 1 || dialog.DescribedBy[0] != "Set the dimensions for the layer." {
		t.Fatalf("actual child dialog relationships: %+v", dialog)
	}
	closeChild(s)
	if !r.Focused("Open dimensions popover") {
		t.Fatal("accepted native close did not return to actual trigger")
	}
	click("Open dimensions popover")
	s = latest()
	if a, ok := s.tester.AccessByRole(ui.RoleTextField, "Width"); !ok || a.Value != "75%" {
		t.Fatal("reopen lost native draft")
	}
	closeChild(s)
	choose("Popover configuration", "Basic header")
	click("Open basic popover")
	s = latest()
	if s.spec.Width != 288 || s.spec.Placement != mygo.PlacementBottomStart || !s.tester.HasText("Dimensions") {
		t.Fatal("basic source width/align/header missing")
	}
	closeChild(s)
	choose("Popover configuration", "Dimensions form")
	click("Open dimensions form")
	s = latest()
	if err := s.tester.Click("Height"); err != nil {
		t.Fatal(err)
	}
	s.tester.Key(ui.Cmd, ui.KeyA)
	s.tester.Type("40px")
	if signalField(&p.form[1]).Peek() != "40px" || signalField(&p.dimensions[2]).Peek() != "25px" || s.spec.Width != 256 {
		t.Fatal("two-field draft leaked into four-field source")
	}
	popupCompositionSnapshot(t, s.tester, "popup-native-form-dark")
	closeChild(s)
	choose("Popover configuration", "Custom focus")
	click("Edit preview dimensions")
	s = latest()
	if !s.tester.Focused("Height") {
		t.Fatal("custom focus did not enter the requested height editor")
	}
	s.tester.Key(ui.Cmd, ui.KeyA)
	s.tester.Type("60px")
	if signalField(&p.focusDimensions[1]).Peek() != "60px" || signalField(&p.form[1]).Peek() != "40px" {
		t.Fatal("typing into the initially focused editor changed the wrong draft")
	}
	if _, ok := r.AccessByRole(ui.RoleStatus, "Applied dimensions 100% × 25px"); !ok {
		t.Fatal("editing should keep the prior applied dimensions until the popup closes")
	}
	closeChild(s)
	if _, ok := r.AccessByRole(ui.RoleStatus, "Applied dimensions 100% × 60px"); !ok {
		t.Fatal("the completed dismissal did not publish the new dimensions")
	}
	if !r.Focused("Reset preview dimensions") {
		t.Fatal("custom focus did not return to the requested parent action")
	}
	r.Key(0, ui.KeyEnter)
	if signalField(&p.focusDimensions[1]).Peek() != "25px" {
		t.Fatal("the parent action did not accept keyboard input after return")
	}
	click("Edit preview dimensions")
	s = latest()
	choose("Popover configuration", "Three alignments")
	if !s.didClose {
		t.Fatal("changing recipes did not remove the custom-focus popup")
	}
	choose("Popover configuration", "Custom focus")
	if r.Focused("Reset preview dimensions") {
		t.Fatal("returning to the recipe replayed focus from an unmounted popup")
	}
	choose("Popover configuration", "Three alignments")
	for _, pair := range []struct {
		label     string
		placement mygo.Placement
	}{{"Start", mygo.PlacementBottomStart}, {"Center", mygo.PlacementBottom}, {"End", mygo.PlacementBottomEnd}} {
		click(pair.label)
		s = latest()
		if s.spec.Placement != pair.placement || s.spec.Width != 160 || !s.tester.HasText("Aligned to "+stringLower(pair.label)) {
			t.Fatalf("alignment %s: %+v", pair.label, s.spec)
		}
		closeChild(s)
	}
	choose("Popover alignment direction", "Right to left")
	slider := access(ui.RoleSlider, "Alignment offset").Bounds
	r.ClickAt(ui.Point{X: slider.X + slider.W/2, Y: slider.Y + slider.H/2})
	r.Key(0, ui.KeyEnd)
	if signalField(&p.alignmentOffset).Peek() != 24 {
		t.Fatalf("alignment offset slider got %v, want 24", p.alignmentOffset)
	}
	for _, pair := range []struct {
		label     string
		placement mygo.Placement
		shift     float32
	}{{"Start", mygo.PlacementBottomEnd, -24}, {"Center", mygo.PlacementBottom, -24}, {"End", mygo.PlacementBottomStart, 24}} {
		anchor := access(ui.RoleButton, pair.label).Bounds
		click(pair.label)
		s = latest()
		if s.spec.Placement != pair.placement || s.spec.Anchor.X != anchor.X+pair.shift || s.spec.Anchor.Y != anchor.Y || !s.tester.HasText("Aligned to "+stringLower(pair.label)) {
			t.Fatalf("RTL alignment %s: %+v", pair.label, s.spec)
		}
		closeChild(s)
	}
	independentCount := len(b.surfaces)
	click("In-window popovers")
	click("Start")
	popup := access(ui.RolePopup, "Placement preview").Bounds
	anchor := access(ui.RoleButton, "Start").Bounds
	if !signalField(&p.inWindowPlacement).Peek() || len(b.surfaces) != independentCount || !r.HasText("Aligned to start") ||
		popup.X+popup.W != anchor.X+anchor.W-24 || popup.Y != anchor.Y+anchor.H+4 {
		t.Fatalf("in-window RTL placement: panel=%+v anchor=%+v surfaces=%d", popup, anchor, len(b.surfaces))
	}
	r.Key(0, ui.KeyEscape)
	if p.open("source-popover:start").Peek() {
		t.Fatal("Escape did not dismiss the in-window popup")
	}
	click("In-window popovers")
	choose("Popover configuration", "Six sides")
	for _, side := range popupSides {
		click(popupSideLabel(side, "en"))
		s = latest()
		if s.spec.Placement != popupPlacement(side, ui.LeftToRight) || s.spec.Gap != 4 {
			t.Fatalf("side %s: %+v", side, s.spec)
		}
		closeChild(s)
	}
	choose("Popover configuration", "Translated dimensions")
	choose("Popup language", "עברית")
	r.SetDirection(ui.RightToLeft)
	click(popupSideLabel("inline-start", "he"))
	s = latest()
	if s.spec.Placement != mygo.PlacementRight || !s.tester.HasText("מימדים") {
		t.Fatal("logical RTL popover or current translated title missing")
	}
	popupCompositionSnapshot(t, s.tester, "popup-hebrew-header-dark")
	closeChild(s)
	r.SetDirection(ui.LeftToRight)
	choose("Popover configuration", "Popover in Dialog")
	click("Open popover dialog")
	if !signalField(&p.popoverDialog).Peek() {
		t.Fatal("source parent Dialog did not open")
	}
	click("Open popover in dialog")
	s = latest()
	if !s.tester.HasText("Popover in Dialog") || !signalField(&p.popoverDialog).Peek() {
		t.Fatal("nested popup replaced its actual parent Dialog")
	}
	closeChild(s)
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if signalField(&p.popoverDialog).Peek() {
		t.Fatal("Dialog did not close after child dismissal")
	}
	// Pointer timing is source-specific; keyboard focus deliberately remains the
	// existing native immediate accessibility route.
	profile := access(ui.RoleButton, "Hover Here")
	r.MoveTo(ui.Point{X: profile.Bounds.X + profile.Bounds.W/2, Y: profile.Bounds.Y + profile.Bounds.H/2})
	// MoveTo also advances one 16 ms test frame.

	s = latest()
	if !h.IsOpen(p.nativeKey("source-hover:profile")) || !s.tester.HasText("@nextjs") || s.spec.SystemPopover || !s.spec.ShowInactive {
		t.Fatal("source profile/native inactive Flyout missing")
	}
	popupCompositionSnapshot(t, s.tester, "popup-nextjs-profile-dark")
	r.MoveTo(ui.Point{X: 0, Y: 0})
	r.Advance(65 * time.Millisecond)
	if !h.IsOpen(p.nativeKey("source-hover:profile")) {
		t.Fatal("profile closed before source100ms")
	}
	r.Advance(20 * time.Millisecond)
	r.Frame()
	if h.IsOpen(p.nativeKey("source-hover:profile")) {
		t.Fatal("profile did not close after source100ms")
	}
	choose("Hover card configuration", "Four physical sides")
	for _, side := range []string{"left", "top", "bottom", "right"} {
		a := access(ui.RoleButton, popupSideLabel(side, "en"))
		r.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.Advance(65 * time.Millisecond)
		if h.IsOpen(p.nativeKey("source-hover:" + side)) {
			t.Fatal("physical side ignored100ms")
		}
		r.Advance(20 * time.Millisecond)
		s = latest()
		if s.spec.Placement != popupPlacement(side, ui.LeftToRight) || !s.tester.HasText("Hover Card") {
			t.Fatalf("hover side %s missing", side)
		}
		r.MoveTo(ui.Point{X: 0, Y: 0})
		r.Advance(101 * time.Millisecond)
		r.Frame()
	}
	choose("Hover card configuration", "Six physical and logical sides")
	for _, side := range popupSides {
		a := access(ui.RoleButton, popupSideLabel(side, "en"))
		r.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.Advance(101 * time.Millisecond)
		s = latest()
		if s.spec.Placement != popupPlacement(side, ui.LeftToRight) {
			t.Fatal("Create logical side missing")
		}
		r.MoveTo(ui.Point{X: 0, Y: 0})
		r.Advance(101 * time.Millisecond)
		r.Frame()
	}
	choose("Hover card configuration", "Hover card in Dialog")
	click("Open hover card dialog")
	if !signalField(&p.hoverDialog).Peek() {
		t.Fatal("hover parent Dialog absent")
	}
	a := access(ui.RoleButton, "Hover me")
	r.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.Advance(101 * time.Millisecond)
	s = latest()
	if !s.tester.HasText("This hover card appears inside a dialog. Hover over the button to see it.") || !signalField(&p.hoverDialog).Peek() {
		t.Fatal("nested hover content or parent Dialog lost")
	}
	r.Key(0, ui.KeyEscape)
	r.Frame()
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if signalField(&p.hoverDialog).Peek() {
		t.Fatal("nested hover parent did not close")
	}
	choose("Hover card configuration", "Application-controlled preview")
	click("Show preview")
	r.Advance(350 * time.Millisecond)
	s = latest()
	if !h.IsOpen(p.nativeKey("source-hover:controlled")) || !r.Focused("Hide preview") || !s.tester.HasText("Open this preview from the application or by hovering.") {
		t.Fatal("application button did not open a persistent, independently rendered preview")
	}
	click("Hide preview")
	if h.IsPresent(p.nativeKey("source-hover:controlled")) || !s.didClose {
		t.Fatal("application button did not close the preview")
	}
	click("Show preview")
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if p.open("source-hover:controlled").Peek() || h.IsPresent(p.nativeKey("source-hover:controlled")) {
		t.Fatal("Escape did not synchronize the application's preview switch")
	}
	access(ui.RoleButton, "Show preview")
	choose("Hover card configuration", "Translated product")
	choose("Popup language", "עברית")
	r.SetDirection(ui.RightToLeft)
	dark.Set(true)
	native.Set(false)
	r.Frame()
	a = access(ui.RoleButton, popupSideLabel("inline-end", "he"))
	r.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.Advance(11 * time.Millisecond)
	s = latest()
	if s.spec.Placement != mygo.PlacementLeft || s.spec.SystemPopover || s.font == "monospace" || !s.tester.HasText("אוזניות אלחוטיות") || !s.tester.HasText("99.99 $") {
		t.Fatal("styled RTL translated product did not use current direction/theme")
	}
	popupCompositionSnapshot(t, s.tester, "popup-product-hebrew-dark")
	click("Leave popup examples")
	if h.IsPresent(p.nativeKey("source-hover:inline-end")) {
		t.Fatal("hidden application page retained an independent child")
	}
	click("Show popup examples")
	if signalField(&p.dimensions[0]).Peek() != "75%" || signalField(&p.form[1]).Peek() != "40px" || signalField(&p.popupError).Peek() != "" {
		t.Fatal("page return lost independent draft or reported an error")
	}
}

func stringLower(text string) string {
	if text == "Start" {
		return "start"
	}
	if text == "Center" {
		return "center"
	}
	return "end"
}
