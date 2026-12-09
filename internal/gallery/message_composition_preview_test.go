package gallery

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func messageSourceTester(state *messageCompositionPreviewState, host *desktop.Host, native *ui.Signal[bool], width int, dark bool) *ui.Tester {
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.DynamicOn(native.Get, func(on bool) { state.view(host, on) })
			})
		})
	}, float32(width), 760, ui.TesterOptions{Dark: dark, ReduceMotion: true})
}

func TestCreatorMessageSourceCompositions(t *testing.T) {
	var state messageCompositionPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := messageSourceTester(&state, desktop.NewHostWithBackend(backend), native, 520, false)
	prompts := []string{
		"Deploying to prod real quick.", "How can I help you today?", "Here's the error from the logs",
		messageRegistryLocation, "I already checked the logs.", "Failed to send", "sales-dashboard.pdf",
		"", "Checking the logs...", "Keep user messages as plain text.", "npx shadcn@latest add dialog",
		"Alright, go for it.", "Can you share the exact error message from the logs?", messageRegistryChecked,
		"Can you check if the users are being created?", "Regenerate", "What is the status of the deployment?",
		"sales-dashboard.pdf", "brand-deck.pdf",
	}
	if len(messageRecipes) != len(prompts) {
		t.Fatalf("got %d configurations, want six guide previews, three inline uses, two standalone previews and eight Create configurations", len(messageRecipes))
	}
	for i, recipe := range messageRecipes {
		chooseRouteComposition(t, r, "Message configuration", recipe.Label)
		if signalField(&state.recipe).Peek() != recipe.Value || state.popupError != "" || prompts[i] != "" && !r.HasText(prompts[i]) {
			t.Fatalf("could not show %q with its source content %q: recipe=%q error=%q", recipe.Label, prompts[i], state.recipe, state.popupError)
		}
	}
	chooseRouteComposition(t, r, "Message configuration", "Message demo (docs)")
	me := routeCompositionAccess(t, r, ui.RoleImage, "@me")
	rabbit := routeCompositionAccess(t, r, ui.RoleImage, "@rabbit")
	typing := routeCompositionAccess(t, r, ui.RoleStatus, "Oliver is typing...")
	receipt, found := r.Find("Delivered")
	if me.Bounds.X <= rabbit.Bounds.X || !found || typing.Bounds.Y <= receipt.Y {
		t.Fatalf("message avatars or status lost their sides or order: %v %v %v %v", me.Bounds, rabbit.Bounds, receipt, typing.Bounds)
	}
	routeCompositionAccess(t, r, ui.RoleImage, "Reactions: thumbs up")
	popupCompositionSnapshot(t, r, "message-guide-demo")
	r.Resize(336, 760)
	r.SetDirection(ui.RightToLeft)
	if me, rabbit = routeCompositionAccess(t, r, ui.RoleImage, "@me"), routeCompositionAccess(t, r, ui.RoleImage, "@rabbit"); me.Bounds.X >= rabbit.Bounds.X {
		t.Fatalf("narrow RTL did not mirror the avatar sides: %v / %v", me.Bounds, rabbit.Bounds)
	}
	name, nameFound := r.Find("Oliver")
	typingText, textFound := r.Find(" is typing...")
	if !nameFound || !textFound || name.X >= typingText.X {
		t.Fatalf("RTL visually reversed the source's English status: %v / %v", name, typingText)
	}
	popupCompositionSnapshot(t, r, "message-guide-rtl")
	r.SetDirection(ui.LeftToRight)
	chooseRouteComposition(t, r, "Message configuration", "Message action labels (docs)")
	routeCompositionAccess(t, r, ui.RoleButton, "Copy")
	chooseRouteComposition(t, r, "Message configuration", "Message status updates (docs)")
	routeCompositionAccess(t, r, ui.RoleStatus, "Checking the logs...")
	r.SetLocale(LocaleChinese)
	chooseRouteComposition(t, r, "消息配置", "消息附件组（Create）")
	if signalField(&state.recipe).Peek() != "create-attachment-group" {
		t.Fatal("the Chinese menu did not select the attachment group")
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "消息配置")
	if len(backend.surfaces) != 1 || backend.surfaces[0].spec.SystemPopover {
		t.Fatal("the styled configuration menu did not open")
	}
	picker := backend.surfaces[0]
	picker.tester.Key(0, ui.KeyHome)
	picker.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if signalField(&state.recipe).Peek() != "demo" || !picker.didClose {
		t.Fatal("the styled picker did not return to the first example")
	}
}

func TestCreatorMessageSourcePatternClipboardAndFeedback(t *testing.T) {
	var state messageCompositionPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	r := messageSourceTester(&state, host, native, 350, true)
	chooseRouteComposition(t, r, "Message configuration", "Message Pattern")
	if r.HasText("**Esc**") || !r.HasText("npx shadcn@latest add dialog") {
		t.Fatal("the pattern did not render the source Markdown")
	}
	var copies []ui.AccessInfo
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == "Copy" {
			copies = append(copies, node)
		}
	}
	if len(copies) != 2 || copies[0].Bounds.Y >= copies[1].Bounds.Y {
		t.Fatalf("expected separate user and reply Copy controls, got %+v", copies)
	}
	copy := copies[1].Bounds
	r.ClickAt(ui.Point{X: copy.X + copy.W/2, Y: copy.Y + copy.H/2})
	r.Frame()
	if r.Clipboard() != messagePatternReply || !r.Focused("Copied") {
		t.Fatal("copying the reply lost the full Markdown, confirmation or focus")
	}
	r.Advance(2100 * time.Millisecond)
	if !r.Focused("Copy") {
		t.Fatal("the copy feedback did not end on the same focusable button")
	}
	clickRouteComposition(t, r, ui.RoleToggleButton, "Good response")
	if !routeCompositionAccess(t, r, ui.RoleToggleButton, "Good response").Checked {
		t.Fatal("voting up did not expose its native pressed state")
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeySpace)
	if routeCompositionAccess(t, r, ui.RoleToggleButton, "Good response").Checked ||
		!routeCompositionAccess(t, r, ui.RoleToggleButton, "Bad response").Checked {
		t.Fatal("voting down via keyboard did not clear the previous vote")
	}
	r.Key(0, ui.KeySpace)
	if routeCompositionAccess(t, r, ui.RoleToggleButton, "Bad response").Checked {
		t.Fatal("a second vote did not clear the selected feedback")
	}
	popupCompositionSnapshot(t, r, "message-pattern-dark")
	hoverEdit := func() *sourcePopupSurface {
		t.Helper()
		edit := routeCompositionAccess(t, r, ui.RoleButton, "Edit")
		if edit.Description != "Edit" {
			t.Fatalf("the icon-only action has the wrong tooltip description: %q", edit.Description)
		}
		before := len(backend.surfaces)
		r.MoveTo(ui.Point{X: edit.Bounds.X + edit.Bounds.W/2, Y: edit.Bounds.Y + edit.Bounds.H/2})
		if len(backend.surfaces) != before+1 {
			t.Fatal("hovering the pattern action did not open a tooltip")
		}
		surface := backend.surfaces[before]
		if surface.spec.Focusable || !surface.spec.IgnoreMouseEvents {
			t.Fatalf("the tooltip intercepted input: %+v", surface.spec)
		}
		routeCompositionAccess(t, surface.tester, ui.RoleTooltip, "Edit")
		return surface
	}
	tip := hoverEdit()
	if tip.font != "monospace" {
		t.Fatal("the pattern did not use platform styling with native menus")
	}
	native.Set(false)
	r.Frame()
	if !tip.didClose {
		t.Fatal("switching popup styles left the pattern tooltip open")
	}
	r.MoveTo(ui.Point{X: 348, Y: 750})
	styled := hoverEdit()
	if styled.font == "monospace" {
		t.Fatal("the pattern did not use a styled Flyout")
	}
	signalField(&state.recipe).Set("demo")
	r.Frame()
	if !styled.didClose {
		t.Fatal("switching the example left its tooltip open")
	}
}

func TestCreatorMessagePatternInWindowTooltipTracksLabel(t *testing.T) {
	var state messageCompositionPreviewState
	label := ui.NewSignal("Copy")
	r := ui.NewTesterWith(func() {
		theme.Apply()
		state.patternAction(nil, "-copy", label.Get, func() *ui.SVG { return nil })
	}, 240, 120, ui.TesterOptions{ReduceMotion: true})
	button := routeCompositionAccess(t, r, ui.RoleButton, "Copy")
	if button.Description != "Copy" {
		t.Fatalf("Copy description = %q, want Copy", button.Description)
	}
	r.MoveTo(ui.Point{X: button.Bounds.X + button.Bounds.W/2, Y: button.Bounds.Y + button.Bounds.H/2})
	r.Advance(time.Second)
	if !r.HasText("Copy") {
		t.Fatal("hovering Copy did not show a tooltip")
	}
	label.Set("Copied")
	r.Frame()
	button = routeCompositionAccess(t, r, ui.RoleButton, "Copied")
	if button.Description != "Copied" || !r.HasText("Copied") {
		t.Fatalf("tooltip did not follow the button label, description = %q", button.Description)
	}
}

func TestCreatorMessageSourceAttachmentGroupsScrollIndependently(t *testing.T) {
	var state messageCompositionPreviewState
	native := ui.NewSignal(true)
	r := messageSourceTester(&state, desktop.NewHostWithBackend(&sourcePopupBackend{}), native, 335, false)
	chooseRouteComposition(t, r, "Message configuration", "Message Attachment Group (Create)")
	photos := routeCompositionAccess(t, r, ui.RoleScroll, "Brand photos").Bounds
	files := routeCompositionAccess(t, r, ui.RoleScroll, "Draft deck and exported assets").Bounds
	workspace := routeCompositionAccess(t, r, ui.RoleImage, "Workspace").Bounds
	pdf := routeCompositionAccess(t, r, ui.RoleButton, "Download brand-deck.pdf").Bounds
	if photos.W >= files.W || photos.X <= files.X || workspace.W < 60 || pdf.W != 32 {
		t.Fatalf("attachments lost their source widths, end alignment, image or native action: %v %v %v %v", photos, files, workspace, pdf)
	}
	popupCompositionSnapshot(t, r, "message-create-attachments")
	r.Scroll(ui.Point{X: photos.X + 30, Y: photos.Y + photos.H/2}, 260, 0)
	r.Advance(500 * time.Millisecond)
	office := routeCompositionAccess(t, r, ui.RoleImage, "Office").Bounds
	if office.X < photos.X || office.X+office.W > photos.X+photos.W+1 {
		t.Fatalf("scrolling the photos did not reveal Office: %v in %v", office, photos)
	}
	if current := routeCompositionAccess(t, r, ui.RoleButton, "Download brand-deck.pdf").Bounds; current != pdf {
		t.Fatalf("scrolling the photos also moved the file strip: %v / %v", pdf, current)
	}
	r.Scroll(ui.Point{X: files.X + 30, Y: files.Y + files.H/2}, 570, 0)
	r.Advance(500 * time.Millisecond)
	zip := routeCompositionAccess(t, r, ui.RoleButton, "Download brand-assets.zip").Bounds
	if zip.X < files.X || zip.X+zip.W > files.X+files.W+1 {
		t.Fatalf("scrolling the files did not reveal the archive action: %v in %v", zip, files)
	}
}
