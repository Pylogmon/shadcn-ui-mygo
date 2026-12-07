package gallery

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorAlertDialogSourceConfigurations(t *testing.T) {
	var p alertDialogCompositionPreviewState
	r := ui.NewTesterWith(func() {
		theme.Apply()
		p.view(nil, true)
	}, 760, 520, ui.TesterOptions{ReduceMotion: true})
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Alert Dialog configuration", label)
	}
	open := func(label string) {
		t.Helper()
		clickRouteComposition(t, r, ui.RoleButton, label)
	}
	for _, sample := range []struct {
		option, trigger, title, cancel, action string
		small                                  bool
	}{
		{"Alert Dialog demo (docs)", "Show Dialog", "Are you absolutely sure?", "Cancel", "Continue", false},
		{"Alert Dialog usage (docs)", "Show Dialog", "Are you absolutely sure?", "Cancel", "Continue", false},
		{"Basic Alert Dialog (docs)", "Show Dialog", "Are you absolutely sure?", "Cancel", "Continue", false},
		{"Small Alert Dialog (docs)", "Show Dialog", "Allow accessory to connect?", "Don't allow", "Allow", true},
		{"Alert Dialog with Media (docs)", "Share Project", "Share this project?", "Cancel", "Share", false},
		{"Small Alert Dialog with Media (docs)", "Show Dialog", "Allow accessory to connect?", "Don't allow", "Allow", true},
		{"Destructive Alert Dialog (docs)", "Delete Chat", "Delete chat?", "Cancel", "Delete", true},
		{"Create: Basic Alert Dialog", "Default", "Are you absolutely sure?", "Cancel", "Continue", false},
		{"Create: Small Alert Dialog", "Small", "Allow accessory to connect?", "Don't allow", "Allow", true},
		{"Create: Alert Dialog with Media", "Default (Media)", "Are you absolutely sure?", "Cancel", "Continue", false},
		{"Create: Small Alert Dialog with Media", "Small (Media)", "Allow accessory to connect?", "Don't allow", "Allow", true},
		{"Create: Destructive Alert Dialog", "Delete Chat", "Delete chat?", "Cancel", "Delete", true},
	} {
		choose(sample.option)
		open(sample.trigger)
		dialog := routeCompositionAccess(t, r, ui.RoleAlertDialog, sample.title)
		wantWidth := float32(512)
		if sample.small {
			wantWidth = 320
		}
		routeCompositionAccess(t, r, ui.RoleButton, sample.action)
		if dialog.Bounds.W != wantWidth || dialog.Description == "" || !r.Focused(sample.cancel) {
			t.Fatalf("%s: width=%v description=%q cancel focused=%t", sample.option, dialog.Bounds.W, dialog.Description, r.Focused(sample.cancel))
		}
		if sample.action == "Delete" {
			clickRouteComposition(t, r, ui.RoleLink, "Settings")
			if p.action.Peek().name != "Settings" || len(r.OpenedURLs()) != 0 {
				t.Fatal("the inline Settings link did not use its local action")
			}
			clickRouteComposition(t, r, ui.RoleButton, "Delete")
			routeCompositionAccess(t, r, ui.RoleAlertDialog, sample.title)
			if p.action.Peek().name != "Delete" {
				t.Fatal("confirmation did not reach the app")
			}
		}
		r.ClickAt(ui.Point{X: 4, Y: 4})
		routeCompositionAccess(t, r, ui.RoleAlertDialog, sample.title)
		clickRouteComposition(t, r, ui.RoleButton, sample.cancel)
		if _, ok := r.AccessByRole(ui.RoleAlertDialog, sample.title); ok || !r.Focused(sample.trigger) {
			t.Fatalf("%s: cancel did not close or return focus", sample.option)
		}
	}

	choose("Create: Alert Dialog in Dialog")
	open("Open Dialog")
	routeCompositionAccess(t, r, ui.RoleDialog, "Alert Dialog Example")
	open("Open Alert Dialog")
	routeCompositionAccess(t, r, ui.RoleAlertDialog, "Are you absolutely sure?")
	clickRouteComposition(t, r, ui.RoleButton, "Continue")
	routeCompositionAccess(t, r, ui.RoleAlertDialog, "Are you absolutely sure?")
	r.Key(0, ui.KeyEscape)
	r.Frame()
	routeCompositionAccess(t, r, ui.RoleDialog, "Alert Dialog Example")
	if !r.Focused("Open Alert Dialog") || p.action.Peek().name != "Continue" {
		t.Fatal("nested confirmation or return to its exact opener failed")
	}
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if !r.Focused("Open Dialog") {
		t.Fatal("closing the parent did not restore the original opener")
	}

	choose("Translated Alert Dialog")
	open("إظهار الحوار")
	routeCompositionAccess(t, r, ui.RoleAlertDialog, "هل أنت متأكد تمامًا؟")
	cancel := routeCompositionAccess(t, r, ui.RoleButton, "إلغاء").Bounds
	action := routeCompositionAccess(t, r, ui.RoleButton, "متابعة").Bounds
	if cancel.X <= action.X {
		t.Fatalf("Arabic default footer did not reverse logical order: cancel=%v action=%v", cancel, action)
	}
	r.Key(0, ui.KeyEscape)
	chooseRouteComposition(t, r, "Alert Dialog language", "עברית")
	r.Resize(370, 520)
	open("הצג דיאלוג (קטן)")
	hebrew := routeCompositionAccess(t, r, ui.RoleAlertDialog, "לאפשר להתקן להתחבר?")
	cancel = routeCompositionAccess(t, r, ui.RoleButton, "אל תאפשר").Bounds
	action = routeCompositionAccess(t, r, ui.RoleButton, "אפשר").Bounds
	if cancel.X <= action.X || cancel.Y != action.Y || hebrew.Bounds.W > 370 {
		t.Fatalf("narrow Hebrew footer did not fit on two mirrored columns: cancel=%v action=%v", cancel, action)
	}
	r.Key(0, ui.KeyEscape)
	chooseRouteComposition(t, r, "Alert Dialog language", "English")
	open("Show Dialog (sm)")
	cancel = routeCompositionAccess(t, r, ui.RoleButton, "Don't allow").Bounds
	action = routeCompositionAccess(t, r, ui.RoleButton, "Allow").Bounds
	if cancel.X >= action.X {
		t.Fatalf("English did not restore logical footer order: cancel=%v action=%v", cancel, action)
	}
}

func TestCreatorSheetSourceConfigurations(t *testing.T) {
	var p sheetCompositionPreviewState
	r := ui.NewTesterWith(func() {
		theme.Apply()
		p.view(nil, true)
	}, 760, 520, ui.TesterOptions{ReduceMotion: true})
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Sheet configuration", label)
	}
	button := func(label string) {
		t.Helper()
		clickRouteComposition(t, r, ui.RoleButton, label)
	}
	typeText := func(label, value string) {
		t.Helper()
		clickRouteComposition(t, r, ui.RoleTextField, label)
		r.Key(ui.Cmd, ui.KeyA)
		r.Type(value)
	}
	near := func(got, want float32) bool { return math.Abs(float64(got-want)) < 1 }

	for _, option := range []string{"Profile Sheet (docs)", "Create: Sheet with Form"} {
		choose(option)
		button("Open")
		panel := routeCompositionAccess(t, r, ui.RoleDialog, "Edit profile").Bounds
		name := routeCompositionAccess(t, r, ui.RoleTextField, "Name")
		username := routeCompositionAccess(t, r, ui.RoleTextField, "Username")
		if !near(panel.X, 376) || !near(panel.W, 384) || name.Value != "Pedro Duarte" || username.Value != "@peduarte" {
			t.Fatalf("%s: original form or right side did not render: panel=%v name=%v username=%v", option, panel, name.Value, username.Value)
		}
		typeText("Name", option)
		button("Save changes")
		if !p.drafts[signalField(&p.recipe).Peek()].saved || p.drafts[signalField(&p.recipe).Peek()].savedName != option {
			t.Fatalf("%s: save did not capture the current inputs", option)
		}
		routeCompositionAccess(t, r, ui.RoleDialog, "Edit profile")
		button("Close")
		if !r.Focused("Open") {
			t.Fatal("sheet footer close did not restore the opener")
		}
	}
	choose("Profile Sheet (docs)")
	button("Open")
	if name := routeCompositionAccess(t, r, ui.RoleTextField, "Name").Value; name != "Profile Sheet (docs)" {
		t.Fatalf("another example changed the docs form draft: %q", name)
	}
	button("Close sheet")

	choose("Sheet usage (docs)")
	button("Open")
	routeCompositionAccess(t, r, ui.RoleDialog, "Are you absolutely sure?")
	r.Key(0, ui.KeyEscape)
	for _, sample := range []struct{ option, trigger string }{
		{"Sheet No Close Button (docs)", "Open Sheet"},
		{"Create: Sheet No Close Button", "No Close Button"},
	} {
		choose(sample.option)
		button(sample.trigger)
		routeCompositionAccess(t, r, ui.RoleDialog, "No Close Button")
		if _, ok := r.AccessByRole(ui.RoleButton, "Close sheet"); ok {
			t.Fatalf("%s: the source's hidden icon is still visible", sample.option)
		}
		r.ClickAt(ui.Point{X: 8, Y: 280})
		r.Frame()
		if _, ok := r.AccessByRole(ui.RoleDialog, "No Close Button"); ok || !r.Focused(sample.trigger) {
			t.Fatalf("%s: clicking outside did not dismiss the sheet", sample.option)
		}
	}

	for _, option := range []string{"Sheet Sides (docs)", "Create: Sheet Sides"} {
		choose(option)
		for _, sample := range []struct {
			side string
			rect ui.Rect
		}{
			{"Top", ui.Rect{W: 760, H: 260}}, {"Right", ui.Rect{X: 376, W: 384, H: 520}},
			{"Bottom", ui.Rect{Y: 260, W: 760, H: 260}}, {"Left", ui.Rect{W: 384, H: 520}},
		} {
			button(sample.side)
			panel := routeCompositionAccess(t, r, ui.RoleDialog, "Edit profile").Bounds
			if !near(panel.X, sample.rect.X) || !near(panel.Y, sample.rect.Y) || !near(panel.W, sample.rect.W) || !near(panel.H, sample.rect.H) {
				t.Fatalf("%s %s: actual panel=%v want=%v", option, sample.side, panel, sample.rect)
			}
			scroll := routeCompositionAccess(t, r, ui.RoleScroll, "").Bounds
			save := routeCompositionAccess(t, r, ui.RoleButton, "Save changes").Bounds
			cancel := routeCompositionAccess(t, r, ui.RoleButton, "Cancel").Bounds
			body, _ := r.Find(dialogSourceLorem)
			r.Scroll(ui.Point{X: scroll.X + scroll.W/2, Y: scroll.Y + scroll.H/2}, 0, 70)
			moved, _ := r.Find(dialogSourceLorem)
			current := routeCompositionAccess(t, r, ui.RoleButton, "Save changes").Bounds
			if moved == body || save != current || cancel.Y <= save.Y || save.Y < scroll.Y+scroll.H {
				t.Fatalf("%s %s: body did not scroll behind a fixed vertical footer: viewport=%v before=%v after=%v", option, sample.side, scroll, body, moved)
			}
			button("Cancel")
			if !r.Focused(sample.side) {
				t.Fatalf("%s %s: wrong trigger regained focus", option, sample.side)
			}
		}
	}

	choose("Translated Sheet")
	r.Resize(360, 520)
	button("فتح")
	panel := routeCompositionAccess(t, r, ui.RoleDialog, "تعديل الملف الشخصي").Bounds
	if panel.X != 0 || !near(panel.W, 270) {
		t.Fatalf("Arabic sheet should open from the logical end on the physical left: %v", panel)
	}
	closeIcon := routeCompositionAccess(t, r, ui.RoleButton, "Close sheet").Bounds
	if closeIcon.X+closeIcon.W > panel.X+panel.W/2 {
		t.Fatalf("the RTL close button overlapped the header start: button=%v panel=%v", closeIcon, panel)
	}
	typeText("اسم المستخدم", "@arabic-draft")
	button("Close sheet")
	if !r.Focused("فتح") {
		t.Fatal("the mirrored close button did not restore focus")
	}
	chooseRouteComposition(t, r, "Sheet language", "עברית")
	button("פתח")
	routeCompositionAccess(t, r, ui.RoleDialog, "עריכת פרופיל")
	if value := routeCompositionAccess(t, r, ui.RoleTextField, "שם משתמש").Value; value != "@arabic-draft" {
		t.Fatalf("changing languages lost the draft: %q", value)
	}
	button("סגור")
	chooseRouteComposition(t, r, "Sheet language", "English")
	button("Open")
	panel = routeCompositionAccess(t, r, ui.RoleDialog, "Edit profile").Bounds
	if !near(panel.X, 90) || !near(panel.W, 270) {
		t.Fatalf("English should move the sheet to the physical right: %v", panel)
	}
	closeIcon = routeCompositionAccess(t, r, ui.RoleButton, "Close sheet").Bounds
	if closeIcon.X < panel.X+panel.W/2 {
		t.Fatalf("English did not restore the close button to the right: button=%v panel=%v", closeIcon, panel)
	}
}
