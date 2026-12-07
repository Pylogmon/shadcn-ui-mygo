package gallery

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func bubbleSourceTester(p *bubbleCompositionPreviewState, queue *overlay.ToasterState, backend *sourcePopupBackend, native, visible *ui.Signal[bool], width, height int, dark bool) *ui.Tester {
	host := desktop.NewHostWithBackend(backend)
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.Show(func() bool { return visible == nil || visible.Get() }, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.DynamicOn(native.Get, func(on bool) { p.view(host, on, queue) })
				})
			})
			overlay.ToasterWith(overlay.ToasterProps{State: queue})
		})
	}, float32(width), float32(height), ui.TesterOptions{Dark: dark, ReduceMotion: true})
}

func TestCreatorBubbleSourceVariantsMarkdownAndDisclosure(t *testing.T) {
	var p bubbleCompositionPreviewState
	var queue overlay.ToasterState
	native := ui.NewSignal(true)
	r := bubbleSourceTester(&p, &queue, &sourcePopupBackend{}, native, nil, 490, 1900, false)
	choose := func(label string) { chooseRouteComposition(t, r, "Bubble configuration", label) }
	if len(bubbleGuideRecipes) != 13 || len(bubbleCreateRecipes) != 8 || len(bubbleRecipes) != 21 {
		t.Fatal("expected nine guide previews, one Markdown example, three inline uses and eight Create examples")
	}
	for _, recipe := range bubbleRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value || p.drafts[recipe.Value] == nil || p.popupError != "" {
			t.Fatalf("could not mount %q: recipe=%q picker=%q", recipe.Label, p.recipe, p.popupError)
		}
	}
	choose("Bubble demo (docs)")
	routeCompositionAccess(t, r, ui.RoleImage, "Reaction: thumbs up")
	routeCompositionAccess(t, r, ui.RoleImage, "Reactions: thumbs up, fire, eyes, and 2 more")
	popupCompositionSnapshot(t, r, "bubble-guide-demo")
	choose("Bubble Markdown")
	if !r.HasText("Hello! Are you actually thinking?") || !r.HasText("You can also render code in it.") || r.HasText("**thinking**") || r.HasText("`code`") {
		t.Fatal("Markdown delimiters reached the native bubble text instead of being rendered")
	}
	popupCompositionSnapshot(t, r, "bubble-guide-markdown")
	for i, option := range []string{"Bubble Show More (docs)", "Bubble Show More (Create)"} {
		choose(option)
		if !r.HasText(bubbleCollapseText[:180]+"...") || r.HasText("instead of the primitive") {
			t.Fatalf("%q did not begin with the original excerpt", option)
		}
		clickRouteComposition(t, r, ui.RoleButton, "Show more")
		info := routeCompositionAccess(t, r, ui.RoleButton, "Show less")
		if !info.Expanded || len(info.Controls) != 1 || !r.HasText(bubbleCollapseText) || !r.Focused("Show less") {
			t.Fatalf("%q lost the full text, focus or control association: %+v", option, info)
		}
		if i == 1 {
			r.Key(0, ui.KeySpace)
			if routeCompositionAccess(t, r, ui.RoleButton, "Show more").Expanded || !r.Focused("Show more") {
				t.Fatal("keyboard collapse lost the original trigger")
			}
		}
	}
	choose("Bubble Show More (docs)")
	if !routeCompositionAccess(t, r, ui.RoleButton, "Show less").Expanded {
		t.Fatal("the guide's disclosure state was affected by the Create example")
	}
	choose("Bubble Sizes (Create)")
	if !r.HasText("Here is some more text to see how it wraps.") {
		t.Fatal("the three-paragraph size example was incomplete")
	}
	choose("Bubble Alignment (Create)")
	r.Resize(325, 700)
	r.SetDirection(ui.RightToLeft)
	start, startOK := r.Find("This bubble is aligned to the start.")
	end, endOK := r.Find("This bubble is aligned to the end.")
	if !startOK || !endOK || start.X <= end.X {
		t.Fatalf("narrow RTL did not put logical start on the right: %v / %v", start, end)
	}
	popupCompositionSnapshot(t, r, "bubble-create-alignment-rtl")
}

func TestCreatorBubbleSourceReactionButtonsAndLocalLinks(t *testing.T) {
	var p bubbleCompositionPreviewState
	var queue overlay.ToasterState
	native := ui.NewSignal(true)
	r := bubbleSourceTester(&p, &queue, &sourcePopupBackend{}, native, nil, 334, 1840, true)
	choose := func(label string) { chooseRouteComposition(t, r, "Bubble configuration", label) }
	checkToast := func(button, title string) {
		t.Helper()
		queue.Dismiss("")
		r.Frame()
		clickRouteComposition(t, r, ui.RoleButton, button)
		if toasts := queue.Toasts(); len(toasts) != 1 || toasts[0].Title != title {
			t.Fatalf("the %q action did not show its original message: %+v", button, toasts)
		}
	}
	choose("Bubble Links and Buttons (docs)")
	checkToast("I forgot my password", "You clicked forgot password")
	choose("Bubble Reactions (docs)")
	routeCompositionAccess(t, r, ui.RoleImage, "Reactions: party popper, clapping hands")
	checkToast("Yes, run it", "You clicked yes, running command...")
	choose("Bubble Buttons and Links (Create)")
	clickRouteComposition(t, r, ui.RoleLink, "This bubble is a link.")
	if len(r.OpenedURLs()) != 0 || !r.HasText("Chat Suggestions") {
		t.Fatal("the source href fragment navigated outside the example")
	}
	checkToast("I have another question. I'd like to talk to a human. Can you help me?", "I have another question.")
	choose("Bubble Reaction Placement (Create)")
	if !r.HasText("side=top align=end") {
		t.Fatal("the heading for the top-end reactions did not match their actual placement")
	}
	passive := 0
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleImage {
			passive++
		}
	}
	if passive != 9 {
		t.Fatalf("expected all nine labeled reaction pills, got %d", passive)
	}
	queue.Dismiss("")
	r.Frame()
	popupCompositionSnapshot(t, r, "bubble-create-placement")
	choose("Bubble Reaction Buttons (Create)")
	checkToast("Button", "You clicked the button in the bubble reaction")
	checkToast("Confetti", "Confetti!")
	checkToast("Thumbs up", "You agree!")
	checkToast("Thumbs down", "You disagree!")
	popupCompositionSnapshot(t, r, "bubble-create-reaction-buttons")
}

func TestCreatorBubbleReadReceiptAndErrorUseIndependentWindows(t *testing.T) {
	var p bubbleCompositionPreviewState
	var queue overlay.ToasterState
	native, visible := ui.NewSignal(true), ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := bubbleSourceTester(&p, &queue, backend, native, visible, 326, 710, true)
	choose := func(label string) { chooseRouteComposition(t, r, "Bubble configuration", label) }
	choose("Bubble Tooltip (docs)")
	tip := hoverSourceTooltip(t, r, backend, ui.RoleButton, "Read receipt", bubbleReadText)
	popupCompositionSnapshot(t, tip.tester, "bubble-read-tooltip")
	r.MoveTo(ui.Point{X: 323, Y: 709})
	r.Advance(time.Second)
	if !tip.didClose {
		t.Fatal("the read receipt stayed open after hover ended")
	}
	choose("Bubble Popover (docs)")
	before := len(backend.surfaces)
	clickRouteComposition(t, r, ui.RoleButton, "Show error details")
	if len(backend.surfaces) != before+1 || !routeCompositionAccess(t, r, ui.RoleButton, "Show error details").Expanded {
		t.Fatal("the reaction button did not open its independent details window")
	}
	pop := backend.surfaces[before]
	if !pop.spec.SystemPopover || !pop.tester.HasText(bubbleErrorTitle) || !pop.tester.HasText(bubbleErrorDetail) || r.HasText(bubbleErrorDetail) {
		t.Fatal("the platform-styled child did not render the original error details")
	}
	pop.Close()
	r.Frame()
	if routeCompositionAccess(t, r, ui.RoleButton, "Show error details").Expanded || !r.Focused("Show error details") {
		t.Fatal("native dismissal lost the expanded state or button focus")
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleButton, "Show error details")
	styled := backend.surfaces[len(backend.surfaces)-1]
	if styled == pop || styled.spec.SystemPopover || !styled.tester.HasText(bubbleErrorDetail) {
		t.Fatal("the styled setting did not open a separate shadcn Flyout")
	}
	popupCompositionSnapshot(t, styled.tester, "bubble-error-flyout")
	visible.Set(false)
	r.Frame()
	visible.Set(true)
	r.Frame()
	if !styled.didClose || signalField(&p.drafts["popover"].popover).Peek() || routeCompositionAccess(t, r, ui.RoleButton, "Show error details").Expanded {
		t.Fatal("returning to the page reopened a stale error popup")
	}
}
