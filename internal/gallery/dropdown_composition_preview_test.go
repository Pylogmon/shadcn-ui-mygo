package gallery

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func dropdownSnapshot(t *testing.T, r *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("GALLERY_DROPDOWN_COMPOSITION_SNAPSHOT_DIR")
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

// A public MyGo Tester/Backend flow exercises both source routes. The OS adapter
// is verified through native menu tracking; screenshots represent styled child
// content rendered by MyGo's software tester, not real OS windows.
func TestDropdownSourceCompositionWorkflow(t *testing.T) {
	p := &dropdownCompositionPreviewState{}
	b := &creatorPopupBackend{}
	h := desktop.NewHostWithBackend(b)
	native, dark := ui.NewSignal(true), ui.NewSignal(false)
	parent := ui.NewTesterWith(func() {
		tokens := func() *theme.Tokens { return theme.Preset("neutral", dark.Get()) }
		theme.ScopeFrom(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(func() s.Color { return tokens().Background }), s.TextColor(func() s.Color { return tokens().Foreground })).Children(func() {
			ui.DynamicOn(native.Get, func(native bool) { p.view(h, native) })
		})
	}, 620, 900, ui.TesterOptions{ReduceMotion: true})
	choose := func(key string) {
		t.Helper()
		r := dropdownRecipe(key)
		if err := parent.Click("Dropdown Menu configuration"); err != nil {
			t.Fatal(err)
		}
		if native.Get() {
			if err := parent.ChooseMenuItem(r.Title); err != nil {
				t.Fatal(err)
			}
		} else {
			child := b.surfaces[len(b.surfaces)-1].tester
			child.Key(0, ui.KeyHome)
			for _, candidate := range dropdownSourceRecipes {
				if candidate.Key == key {
					break
				}
				child.Key(0, ui.KeyDown)
			}
			child.Key(0, ui.KeyEnter)
		}
		parent.Frame()
		if signalField(&p.recipe).Peek() != key || p.popupError != "" {
			t.Fatalf("recipe %s built %s err=%s", key, p.recipe, p.popupError)
		}
	}
	fitPanels := func(surface *creatorPopupSurface, labels ...string) int {
		t.Helper()
		// Give submenus room before measuring their visible bounds. The fake
		// backend omits the native FitContent fitter.
		surface.tester.Resize(1024, float32(surface.spec.Height))
		surface.tester.Advance(time.Second)
		width := 4 * (len(labels) - 1)
		for _, label := range labels {
			panel, ok := surface.tester.AccessByRole(ui.RoleMenu, label)
			if !ok || panel.Bounds.W <= 0 {
				t.Fatalf("missing measured panel %q: %+v", label, panel)
			}
			width += int(panel.Bounds.W)
		}
		surface.tester.Resize(float32(width), float32(surface.spec.Height))
		surface.tester.Advance(time.Second)
		return width
	}
	if signalField(&p.recipe).Peek() != "demo" || len(dropdownSourceRecipes) != 27 {
		t.Fatal("source default or complete collection missing")
	}
	for _, r := range dropdownSourceRecipes {
		choose(r.Key)
	}
	// Real platform-image handles preserve the source icons on the OS route.
	iconItems := p.items(dropdownRecipe("complex"))
	p.withNativeIcons(iconItems)
	first := iconItems[0].NativeIcon
	if first == nil || iconItems[2].Children[0].NativeIcon == nil {
		t.Fatal("native source icons or nested icons missing")
	}
	again := p.items(dropdownRecipe("complex"))
	p.withNativeIcons(again)
	if first != again[0].NativeIcon {
		t.Fatal("platform menu image handle was not reused")
	}
	choose("checkboxes")
	if err := parent.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if err := parent.ChooseMenuItem("Activity Bar"); err == nil {
		t.Fatal("disabled source checkbox accepted")
	}
	if err := parent.ChooseMenuItem("Status Bar"); err != nil {
		t.Fatal(err)
	}
	if p.model(dropdownRecipe("checkboxes")).checks["showStatusBar"].Peek() {
		t.Fatal("source checkbox did not toggle")
	}
	choose("complex")
	model := p.model(dropdownRecipe("complex"))
	if !model.checks["notifications.email"].Peek() || model.radios["theme"] != "light" {
		t.Fatal("docs complex defaults changed")
	}
	if err := parent.Click("Complex Menu"); err != nil {
		t.Fatal(err)
	}
	if err := parent.ChooseMenuItem("Settings", "Notifications", "Email Notifications"); err != nil {
		t.Fatal(err)
	}
	if model.checks["notifications.email"].Peek() {
		t.Fatal("third-level source action did not share its real check model")
	}
	if len(b.surfaces) != 0 {
		t.Fatal("system native menus opened themed popup windows")
	}
	native.Set(false)
	parent.Frame()
	choose("create-with-inset")
	if err := parent.Click("Open"); err != nil {
		t.Fatal(err)
	}
	inset := b.surfaces[len(b.surfaces)-1]
	inset.tester.Advance(time.Second)
	if inset.spec.SystemPopover || inset.spec.Width != 176 || parent.HasText("Bookmarks") || !inset.tester.HasText("Bookmarks") {
		t.Fatal("styled source menu was not an independent Flyout")
	}
	bookmarks, ok := inset.tester.AccessByRole(ui.RoleMenuItemCheckBox, "Bookmarks")
	if !ok || !bookmarks.Checked {
		t.Fatal("inset source default lost")
	}
	inset.tester.ClickAt(ui.Point{X: bookmarks.Bounds.X + bookmarks.Bounds.W/2, Y: bookmarks.Bounds.Y + bookmarks.Bounds.H/2})
	parent.Frame()
	if p.model(dropdownRecipe("create-with-inset")).checks["showBookmarks"].Peek() || !h.IsOpen(p.menuMount.current("dropdown-source:create-with-inset:main")) {
		t.Fatal("inset checkbox failed to update while remaining open")
	}
	inset.tester.Key(0, ui.KeyEnd)
	inset.tester.Key(0, ui.KeyRight)
	if !inset.tester.HasText("Save Page...") {
		t.Fatal("inset submenu omitted source actions")
	}
	insetWidth := fitPanels(inset, "Create: With Inset menu", "More Options")
	if a, ok := inset.tester.AccessByRole(ui.RoleMenuItem, "Save Page..."); !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(insetWidth) {
		t.Fatal("inset submenu outside expanded software viewport")
	}
	dropdownSnapshot(t, inset.tester, "dropdown-inset-light")
	inset.tester.Key(0, ui.KeyEnter)
	parent.Frame()
	if p.action != "Local dropdown action: Save Page..." {
		t.Fatal("source submenu action was inert")
	}
	dark.Set(true)
	parent.Frame()
	choose("checkboxes-icons")
	if err := parent.Click("Notifications"); err != nil {
		t.Fatal(err)
	}
	icons := b.surfaces[len(b.surfaces)-1]
	if icons.spec.Width != 192 {
		t.Fatalf("docs Notifications lost its explicit width: %d", icons.spec.Width)
	}
	icons.tester.Advance(time.Second)
	dropdownSnapshot(t, icons.tester, "dropdown-checkbox-icons-dark")
	icons.tester.Key(0, ui.KeyEscape)
	parent.Frame()
	choose("radio-group")
	if err := parent.Click("Open"); err != nil {
		t.Fatal(err)
	}
	radio := b.surfaces[len(b.surfaces)-1]
	radio.tester.Key(0, ui.KeyHome)
	radio.tester.Key(0, ui.KeyEnter)
	radio.tester.Key(0, ui.KeyDown)
	radio.tester.Key(0, ui.KeyEnter)
	// No parent Frame: mutual exclusion must be true in this live child now.
	top, topOK := radio.tester.AccessByRole(ui.RoleMenuItemRadio, "Top")
	bottom, bottomOK := radio.tester.AccessByRole(ui.RoleMenuItemRadio, "Bottom")
	if !topOK || !bottomOK || top.Checked || !bottom.Checked {
		t.Fatal("source radios were not mutually exclusive in the current child frame")
	}
	radio.tester.Key(0, ui.KeyEscape)
	parent.Frame()
	choose("complex")
	if err := parent.Click("Complex Menu"); err != nil {
		t.Fatal(err)
	}
	complex := b.surfaces[len(b.surfaces)-1]
	complex.tester.Advance(time.Second)
	complex.tester.Key(0, ui.KeyHome)
	complex.tester.Key(0, ui.KeyDown)
	complex.tester.Key(0, ui.KeyDown)
	complex.tester.Key(0, ui.KeyRight)
	complex.tester.Key(0, ui.KeyDown)
	complex.tester.Key(0, ui.KeyDown)
	complex.tester.Key(0, ui.KeyRight)
	if !complex.tester.HasText("Project Gamma") {
		t.Fatal("docs complex omitted its third panel")
	}
	complexWidth := fitPanels(complex, "Complex menu", "Open Recent", "More Projects")
	if a, ok := complex.tester.AccessByRole(ui.RoleMenuItem, "Project Gamma"); !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(complexWidth) {
		t.Fatal("third panel outside expanded software viewport")
	}
	dropdownSnapshot(t, complex.tester, "dropdown-complex-dark")
	complex.tester.Key(0, ui.KeyEscape)
	complex.tester.Key(0, ui.KeyEscape)
	complex.tester.Key(0, ui.KeyEscape)
	parent.Frame()
	choose("rtl")
	if err := parent.Click("افتح القائمة"); err != nil {
		t.Fatal(err)
	}
	rtl := b.surfaces[len(b.surfaces)-1]
	if rtl.spec.Placement != mygo.PlacementBottomEnd {
		t.Fatalf("Arabic dropdown placement = %q, want the trigger's right edge", rtl.spec.Placement)
	}
	rtl.tester.Advance(time.Second)
	rtl.tester.Key(0, ui.KeyHome)
	rtl.tester.Key(0, ui.KeyLeft)
	if !rtl.tester.HasText("الملف الشخصي") {
		t.Fatal("source RTL submenu did not use logical keyboard direction")
	}
	rtlWidth := fitPanels(rtl, "Rtl menu", "الحساب")
	if a, ok := rtl.tester.AccessByRole(ui.RoleMenuItem, "الملف الشخصي"); !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(rtlWidth) {
		t.Fatal("RTL panel outside expanded software viewport")
	}
	dropdownSnapshot(t, rtl.tester, "dropdown-rtl-dark")
	rtl.tester.Key(0, ui.KeyEscape)
	rtl.tester.Key(0, ui.KeyEscape)
	parent.Frame()
	choose("create-sides")
	for _, side := range []string{"inline-start", "left", "top", "bottom", "right", "inline-end"} {
		label := side
		if side == "inline-start" {
			label = "inline start"
		}
		if side == "inline-end" {
			label = "inline end"
		}
		if err := parent.Click(label); err != nil {
			t.Fatal(err)
		}
		surface := b.surfaces[len(b.surfaces)-1]
		if surface.spec.Placement != popupPlacement(side, ui.LeftToRight) {
			t.Fatalf("source side %s is %v", side, surface.spec.Placement)
		}
		surface.tester.Key(0, ui.KeyEscape)
		parent.Frame()
	}
	choose("avatar")
	if err := parent.Click("Open shadcn avatar menu"); err != nil {
		t.Fatal(err)
	}
	docsAvatar := b.surfaces[len(b.surfaces)-1]
	if docsAvatar.spec.Placement != mygo.PlacementBottomEnd {
		t.Fatal("docs avatar source end alignment lost")
	}
	docsAvatar.tester.Key(0, ui.KeyEscape)
	parent.Frame()
	choose("create-with-avatar")
	if err := parent.Click("Open shadcn account menu"); err != nil {
		t.Fatal(err)
	}
	account := b.surfaces[len(b.surfaces)-1]
	if account.spec.Width != 224 {
		t.Fatalf("account dropdown did not apply the source 224-DIP minimum: %d", account.spec.Width)
	}
	account.tester.Key(0, ui.KeyEscape)
	parent.Frame()
	if err := parent.Click("Open shadcn avatar menu above"); err != nil {
		t.Fatal(err)
	}
	avatar := b.surfaces[len(b.surfaces)-1]
	if avatar.spec.Placement != mygo.PlacementTopEnd || avatar.spec.Width != 128 {
		t.Fatalf("top avatar lost its default width or placement: %+v", avatar.spec)
	}
	avatar.tester.Advance(time.Second)
	dropdownSnapshot(t, avatar.tester, "dropdown-avatar-auto-width-dark")
	avatar.tester.Key(0, ui.KeyEscape)
	parent.Frame()
	choose("create-in-dialog")
	if err := parent.Click("Open dropdown dialog"); err != nil {
		t.Fatal(err)
	}
	if !parent.HasText("Dropdown Menu Example") {
		t.Fatal("source dialog missing")
	}
	if err := parent.Click("Open Menu"); err != nil {
		t.Fatal(err)
	}
	dialog := b.surfaces[len(b.surfaces)-1]
	if !dialog.tester.HasText("Developer Tools") {
		dialog.tester.Key(0, ui.KeyHome)
		for range 3 {
			dialog.tester.Key(0, ui.KeyDown)
		}
		dialog.tester.Key(0, ui.KeyRight)
	}
	if !dialog.tester.HasText("Developer Tools") {
		t.Fatal("dialog source submenu incomplete")
	}
	dialog.tester.Key(0, ui.KeyEnd)
	dialog.tester.Key(0, ui.KeyEnter)
	parent.Frame()
	if p.action != "Local dropdown action: Developer Tools" || !signalField(&p.dialog).Peek() {
		t.Fatal("dialog menu action disturbed surrounding modal")
	}
	if len(parent.OpenedURLs()) != 0 || p.popupError != "" {
		t.Fatal("placeholder action left local application")
	}
}
