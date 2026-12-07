package gallery

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func attachmentSourceTester(p *attachmentCompositionPreviewState, host *desktop.Host, native *ui.Signal[bool], width, height int, dark bool) *ui.Tester {
	p.nativeSource = native.Get
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(palette.Background), style.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { p.view(host, native.Peek()) })
		})
	}, float32(width), float32(height), ui.TesterOptions{Dark: dark, ReduceMotion: true})
}

func TestCreatorAttachmentSourceDocumentsAndImageLinks(t *testing.T) {
	var p attachmentCompositionPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := attachmentSourceTester(&p, desktop.NewHostWithBackend(backend), native, 500, 950, false)
	choose := func(label string) { chooseRouteComposition(t, r, "Attachment configuration", label) }
	if len(attachmentGuideRecipes) != 7 || len(attachmentCreateRecipes) != 8 || len(attachmentRecipes) != 15 {
		t.Fatal("expected six guide examples, inline usage and eight Create examples")
	}
	for _, recipe := range attachmentRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value || p.drafts[recipe.Value] == nil || p.popupError != "" {
			t.Fatalf("could not mount %q: recipe=%q picker=%q", recipe.Label, p.recipe, p.popupError)
		}
	}
	choose("Attachment States (docs)")
	if !r.HasText("Uploading · 64%") || !r.HasText("Uploaded · 1.8 MB") ||
		!routeCompositionAccess(t, r, ui.RoleGroup, "design-system.zip").Busy ||
		!routeCompositionAccess(t, r, ui.RoleGroup, "market-research.pdf").Busy {
		t.Fatal("the real attachment cards lost their independently reported source states")
	}
	routeCompositionAccess(t, r, ui.RoleButton, "Cancel upload")
	routeCompositionAccess(t, r, ui.RoleButton, "Retry upload")
	popupCompositionSnapshot(t, r, "attachment-guide-states")
	choose("Attachment Image (docs)")
	photo := attachmentSourcePhotos[0]
	image := routeCompositionAccess(t, r, ui.RoleImage, photo.alt)
	link := routeCompositionAccess(t, r, ui.RoleLink, "Open "+photo.name)
	remove := routeCompositionAccess(t, r, ui.RoleButton, "Remove "+photo.name)
	if image.Bounds.W <= 80 || link.Bounds.H <= image.Bounds.H || remove.Bounds.Y < image.Bounds.Y {
		t.Fatalf("the original image, card link and actions did not compose: %v / %v / %v", image.Bounds, link.Bounds, remove.Bounds)
	}
	clickRouteComposition(t, r, ui.RoleButton, "Remove "+photo.name)
	if len(r.OpenedURLs()) > 0 || !r.Focused("Remove "+photo.name) {
		t.Fatal("the image link intercepted the independent remove button")
	}
	r.ClickAt(ui.Point{X: image.Bounds.X + 18, Y: image.Bounds.Y + 24})
	r.Frame()
	if urls := r.OpenedURLs(); len(urls) != 1 || urls[0] != photo.url {
		t.Fatalf("photo media did not open the exact source URL: %v", urls)
	}
	popupCompositionSnapshot(t, r, "attachment-guide-image")
	choose("Attachment Trigger (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Copy link")
	if signalField(&p.drafts["trigger"].preview).Peek() {
		t.Fatal("clicking the card's independent action also opened the dialog")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Preview research-summary.pdf")
	routeCompositionAccess(t, r, ui.RoleDialog, "research-summary.pdf")
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Preview research-summary.pdf") {
		t.Fatal("closing the preview did not restore the card trigger")
	}
	r.SetLocale(LocaleChinese)
	chooseRouteComposition(t, r, "附件配置", "图片附件状态（Create）")
	if signalField(&p.recipe).Peek() != "create-image-states" {
		t.Fatal("the Chinese picker did not select the correct source configuration")
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "附件配置")
	if len(backend.surfaces) != 1 || backend.surfaces[0].spec.SystemPopover {
		t.Fatal("the styled attachment picker did not open")
	}
	picker := backend.surfaces[0]
	picker.tester.Key(0, ui.KeyEnd)
	picker.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if signalField(&p.recipe).Peek() != "create-triggers" || !picker.didClose {
		t.Fatal("the final attachment configuration was not reachable in the styled picker")
	}
}

func TestCreatorAttachmentCreateStripsAndSeparateTriggers(t *testing.T) {
	var p attachmentCompositionPreviewState
	native := ui.NewSignal(true)
	host := desktop.NewHostWithBackend(&sourcePopupBackend{})
	r := attachmentSourceTester(&p, host, native, 345, 1000, true)
	choose := func(label string) { chooseRouteComposition(t, r, "Attachment configuration", label) }
	choose("Scrollable Attachment Group (Create)")
	draft := p.drafts["create-group"]
	for i, label := range []string{"Horizontal attachment group", "Vertical attachment group"} {
		b := routeCompositionAccess(t, r, ui.RoleScroll, label).Bounds
		r.Scroll(ui.Point{X: b.X + 30, Y: b.Y + b.H/2}, 320, 0)
		r.Advance(500 * time.Millisecond)
		if s := draft.scrolls[i]; s.X() <= 0 || s.MaxX() <= 0 {
			t.Fatalf("the source strip %q did not advance using native scroll: %g / %g", label, s.X(), s.MaxX())
		}
		if i == 0 && draft.scrolls[1].X() != 0 {
			t.Fatal("scrolling the horizontal cards moved the vertical card strip")
		}
		if i == 0 {
			card := routeCompositionAccess(t, r, ui.RoleGroup, "workspace.png").Bounds
			if math.Abs(float64(card.X-b.X-4)) > .1 {
				t.Fatalf("the second card did not keep the source inset: group=%+v card=%+v", b, card)
			}
		}
	}
	popupCompositionSnapshot(t, r, "attachment-create-strips")
	choose("Attachment Image States (Create)")
	if !r.HasText("Uploading · 72%") || !r.HasText("Upload failed") || !r.HasText("Processing image") {
		t.Fatal("Create image states did not preserve their source text")
	}
	routeCompositionAccess(t, r, ui.RoleButton, "Retry image upload")
	popupCompositionSnapshot(t, r, "attachment-create-image-states")
	choose("Content Only Attachments (Create)")
	clickRouteComposition(t, r, ui.RoleLink, "Open Compound components in React")
	if urls := r.OpenedURLs(); len(urls) != 1 || urls[0] != "https://ui.shadcn.com/docs" {
		t.Fatalf("native content card opened the wrong link: %v", urls)
	}
	choose("Attachment Triggers (Create)")
	clickRouteComposition(t, r, ui.RoleLink, "Open contract-review.pdf")
	clickRouteComposition(t, r, ui.RoleButton, "Remove attachment")
	if _, ok := r.AccessByRole(ui.RoleLink, "Open contract-review.pdf"); ok || len(r.OpenedURLs()) != 1 {
		t.Fatal("the contract removal activated the link, or failed to remove its card")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Restore attachment")
	routeCompositionAccess(t, r, ui.RoleLink, "Open contract-review.pdf")
	clickRouteComposition(t, r, ui.RoleButton, "Copy link")
	if signalField(&p.drafts["create-triggers"].preview).Peek() {
		t.Fatal("the independent action activated the preview")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Preview research-summary.pdf")
	info := routeCompositionAccess(t, r, ui.RoleDialog, "research-summary.pdf")
	if info.Description != "Attachment triggers can open dialogs while actions remain independently reachable." {
		t.Fatal("the Create preview did not keep its original description")
	}
	popupCompositionSnapshot(t, r, "attachment-create-trigger-dialog")
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Preview research-summary.pdf") {
		t.Fatal("the Create dialog lost its return focus")
	}
}
