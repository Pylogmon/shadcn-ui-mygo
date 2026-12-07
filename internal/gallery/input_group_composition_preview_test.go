package gallery

import (
	"errors"
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func inputGroupSourceTester(p *inputGroupCompositionPreviewState, backend *sourcePopupBackend, native *ui.Signal[bool], width, height int, dark bool) *ui.Tester {
	host := desktop.NewHostWithBackend(backend)
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.DynamicOn(native.Get, func(useNative bool) { p.view(host, useNative, func() bool { return true }) })
			})
		})
	}, float32(width), float32(height), ui.TesterOptions{ReduceMotion: true})
}

func TestCreatorInputGroupSourceConfigurations(t *testing.T) {
	var p inputGroupCompositionPreviewState
	native := ui.NewSignal(true)
	r := inputGroupSourceTester(&p, &sourcePopupBackend{}, native, 580, 1750, false)
	wantedEditors := map[string]int{
		"demo": 1, "usage": 1, "inline-start": 1, "inline-end": 1, "block-start": 2, "block-end": 2,
		"icon": 4, "text": 4, "button": 3, "kbd": 1, "dropdown": 2, "spinner": 4, "textarea": 1, "custom": 1, "rtl": 4,
		"create-basic": 4, "create-addons": 9, "create-buttons": 6, "create-popups": 4, "create-kbd": 10, "create-card": 3, "create-textarea": 8,
	}
	if len(inputGroupCompositionRecipes) != len(wantedEditors) {
		t.Fatal("unexpected number of document/Create configurations")
	}
	for _, example := range inputGroupCompositionRecipes {
		chooseRouteComposition(t, r, "Input Group configuration", example.Label)
		editors := 0
		for _, part := range r.AccessAll() {
			if part.Role == ui.RoleTextField {
				editors++
			}
		}
		if signalField(&p.recipe).Peek() != example.Value || editors != wantedEditors[example.Value] {
			t.Fatalf("%q opened %q with %d text fields, want %d", example.Label, p.recipe, editors, wantedEditors[example.Value])
		}
	}
	chooseRouteComposition(t, r, "Input Group configuration", "Create: Basic Input Group")
	if d := routeCompositionAccess(t, r, ui.RoleTextField, "Disabled"); !d.Disabled || d.Focusable {
		t.Fatalf("group enabled a disabled editor: %+v", d)
	}
	if e := routeCompositionAccess(t, r, ui.RoleTextField, "Invalid"); !e.Invalid || !e.Focusable {
		t.Fatalf("invalid editor lost state or focusability: %+v", e)
	}
	chooseRouteComposition(t, r, "Input Group configuration", "Inline End Addon (docs)")
	if field := routeCompositionAccess(t, r, ui.RoleTextField, "Input"); !field.Password {
		t.Fatalf("trailing icon lost actual password masking: %+v", field)
	}
	chooseRouteComposition(t, r, "Input Group configuration", "Input Group with Text (docs)")
	inputGroupType(t, r, "Enter your message", "a😀")
	if !r.HasText("117 characters left") {
		t.Fatal("remaining characters did not follow the UTF-16 textarea limit")
	}
}

func TestCreatorInputGroupAddonFocusCodeClipboardAndResize(t *testing.T) {
	var p inputGroupCompositionPreviewState
	native := ui.NewSignal(true)
	r := inputGroupSourceTester(&p, &sourcePopupBackend{}, native, 500, 580, false)
	suffix, ok := r.Find("12 results")
	if !ok {
		t.Fatal("demo omitted the inline result count")
	}
	r.ClickAt(ui.Point{X: suffix.X + suffix.W/2, Y: suffix.Y + suffix.H/2})
	r.Type("native")
	if input := routeCompositionAccess(t, r, ui.RoleTextField, "Search..."); input.Value != "native" || !input.Focused {
		t.Fatalf("passive addon did not focus the actual editor: %+v", input)
	}
	chooseRouteComposition(t, r, "Input Group configuration", "Input Group usage (docs)")
	if input := routeCompositionAccess(t, r, ui.RoleTextField, "Search..."); input.Value != "" {
		t.Fatal("generic usage shared the demo's draft")
	}
	chooseRouteComposition(t, r, "Input Group configuration", "Input Group demo (docs)")
	if input := routeCompositionAccess(t, r, ui.RoleTextField, "Search..."); input.Value != "native" {
		t.Fatal("returning to the demo lost its draft")
	}

	chooseRouteComposition(t, r, "Input Group configuration", "Input Group with Textarea (docs)")
	code := routeCompositionAccess(t, r, ui.RoleTextField, "Code editor")
	if code.Bounds.H < 200 || !code.Multiline {
		t.Fatalf("source code editor has wrong size or role: %+v", code)
	}
	clickRouteComposition(t, r, ui.RoleTextField, "Code editor")
	r.Type("const n = 1")
	r.Key(0, ui.KeyEnter)
	r.Type("🙂x")
	if !r.HasText("Line 2, Column 3") {
		t.Fatalf("code footer did not use the native caret with a surrogate pair: value=%q texts=%v", p.value("code", "").Peek(), r.Texts())
	}
	r.Key(ui.Shift, ui.KeyLeft)
	if !r.HasText("Line 2, Column 2") {
		t.Fatal("code footer did not follow the caret of a backwards selection")
	}
	r.SetClipboard("kept")
	r.FailClipboard(errors.New("busy"))
	clickRouteComposition(t, r, ui.RoleButton, "Copy")
	if r.Clipboard() != "kept" || !r.HasText("Copy failed") {
		t.Fatal("copy failure did not preserve the clipboard and report the result")
	}
	r.FailClipboard(nil)
	clickRouteComposition(t, r, ui.RoleButton, "Copy")
	if r.Clipboard() != "const n = 1\n🙂x" || !r.HasText("Copied to clipboard") {
		t.Fatal("copy did not publish the current multi-line draft")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Run")
	if p.result("textarea").Get().output != r.Clipboard() || !r.HasText("Code preview updated") {
		t.Fatal("Run did not show the local draft preview")
	}
	popupCompositionSnapshot(t, r, "input-group-code-editor")
	chooseRouteComposition(t, r, "Input Group configuration", "Autoresizing Custom Input (docs)")
	before := routeCompositionAccess(t, r, ui.RoleTextField, "Autoresize textarea...").Bounds
	clickRouteComposition(t, r, ui.RoleTextField, "Autoresize textarea...")
	for range 5 {
		r.Type("new line")
		r.Key(0, ui.KeyEnter)
	}
	if after := routeCompositionAccess(t, r, ui.RoleTextField, "Autoresize textarea...").Bounds; after.H <= before.H+24 {
		t.Fatalf("custom editor failed to grow with native content: before=%v after=%v", before, after)
	}
}

func TestCreatorInputGroupPopupsAndNarrowRTL(t *testing.T) {
	var p inputGroupCompositionPreviewState
	backend := &sourcePopupBackend{}
	native := ui.NewSignal(true)
	r := inputGroupSourceTester(&p, backend, native, 480, 675, true)
	chooseRouteComposition(t, r, "Input Group configuration", "Create: Input Group with Tooltip, Dropdown and Popover")
	phone := routeCompositionAccess(t, r, ui.RoleTextField, "Dropdown")
	clickRouteComposition(t, r, ui.RoleTextField, "Dropdown")
	r.Type("123 4567")
	chooseRouteComposition(t, r, "Country code", "+44")
	updated := routeCompositionAccess(t, r, ui.RoleTextField, "Dropdown")
	if p.country.Get() != "+44" || !r.HasText("+44") || updated.Value != "123 4567" || phone.Bounds.H != 34 || updated.Bounds.H != phone.Bounds.H {
		t.Fatal("selecting a country code changed the independent number or editor height")
	}
	popupCompositionSnapshot(t, r, "input-group-create-popups-dark")
	info := routeCompositionAccess(t, r, ui.RoleButton, "Info")
	r.MoveTo(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	if len(backend.surfaces) == 0 || !backend.surfaces[len(backend.surfaces)-1].tester.HasText("This is content in a tooltip.") {
		t.Fatal("addon did not host the independent tooltip")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Site information")
	if !backend.surfaces[len(backend.surfaces)-1].tester.HasText("Your connection is not secure.") {
		t.Fatal("addon did not open populated site information")
	}
	chooseRouteComposition(t, r, "Input Group configuration", "Input Group with Dropdown (docs)")
	chooseRouteComposition(t, r, "Search target", "Blog Posts")
	if p.searchTarget.Get() != "Blog Posts" || p.country.Get() != "+44" {
		t.Fatal("document dropdown and Create country selection interfered")
	}
	chooseRouteComposition(t, r, "Input Group configuration", "Translated Input Group")
	r.Resize(252, 630)
	comment := routeCompositionAccess(t, r, ui.RoleTextField, "منطقة النص").Bounds
	post := routeCompositionAccess(t, r, ui.RoleButton, "نشر").Bounds
	count, found := r.Find("٠/٢٨٠")
	if !found || post.X >= count.X || post.Y < comment.Y+comment.H || comment.X+comment.W > 252 {
		t.Fatalf("narrow Arabic footer: editor=%v counter=%v button=%v", comment, count, post)
	}
	clickRouteComposition(t, r, ui.RoleTextField, "منطقة النص")
	r.Type("مرحبا")
	if !r.HasText("٥/٢٨٠") {
		t.Fatal("Arabic count did not update from typed text")
	}
	popupCompositionSnapshot(t, r, "input-group-rtl-arabic-dark")
	chooseRouteComposition(t, r, "Input Group language", "עברית")
	if editor := routeCompositionAccess(t, r, ui.RoleTextField, "אזור טקסט"); editor.Value != "مرحبا" || !r.HasText("5/280") {
		t.Fatalf("changing language lost real draft or counter: %+v", editor)
	}
	r.Resize(500, 675)
	chooseRouteComposition(t, r, "Input Group configuration", "Create: Input Group with Tooltip, Dropdown and Popover")
	native.Set(false)
	r.Frame()
	before := len(backend.surfaces)
	clickRouteComposition(t, r, ui.RoleButton, "Country code")
	if len(backend.surfaces) != before+1 {
		t.Fatal("country addon did not open the styled menu")
	}
	flyout := backend.surfaces[before]
	if flyout.spec.Width != 72 || flyout.spec.Placement != mygo.PlacementBottomStart {
		t.Fatalf("country selector lost its narrow start-aligned layout: %+v", flyout.spec)
	}
	flyout.tester.Key(0, ui.KeyEnd)
	flyout.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if !flyout.didClose || p.country.Get() != "+46" || !r.Focused("Country code") || routeCompositionAccess(t, r, ui.RoleTextField, "Dropdown").Value != "123 4567" {
		t.Fatal("styled country selection did not close, return focus and retain the phone draft")
	}
}
