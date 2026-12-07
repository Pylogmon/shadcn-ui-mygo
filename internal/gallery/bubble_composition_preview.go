package gallery

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const (
	bubbleRecipeKey   = "source-bubble"
	bubbleRecipeTip   = bubbleRecipeKey + "-read"
	bubbleRecipePopup = bubbleRecipeKey + "-error"
	bubbleReadText    = "Read on Jan 5, 2026 at 4:32 PM"
	bubbleErrorTitle  = "Command failed with exit code 1"
	bubbleErrorDetail = "ENOENT: no such file or directory, open pnpm-lock.yaml"
)

var bubbleGuideRecipes = []control.Option{
	{Value: "demo", Label: "Bubble demo (docs)"},
	{Value: "usage", Label: "Bubble usage (docs)"},
	{Value: "variants", Label: "Bubble Variants (docs)"},
	{Value: "alignment", Label: "Bubble Alignment (docs)"},
	{Value: "group", Label: "Bubble Group (docs)"},
	{Value: "link-button", Label: "Bubble Links and Buttons (docs)"},
	{Value: "button-usage", Label: "Bubble button usage (docs)"},
	{Value: "reactions", Label: "Bubble Reactions (docs)"},
	{Value: "collapsible", Label: "Bubble Show More (docs)"},
	{Value: "tooltip", Label: "Bubble Tooltip (docs)"},
	{Value: "popover", Label: "Bubble Popover (docs)"},
	{Value: "markdown", Label: "Bubble Markdown"},
	{Value: "accessibility", Label: "Bubble Accessibility (docs)"},
}

var bubbleRecipes = append(bubbleGuideRecipes, bubbleCreateRecipes...)

type bubbleCompositionPreviewState struct {
	sourceRecipePicker
	drafts     map[string]*bubbleRecipeDraft
	popupMount uint64
}

type bubbleRecipeDraft struct {
	popover  *ui.Signal[bool]
	expanded *ui.Signal[bool]
	router   *ui.Router
}

func (p *bubbleCompositionPreviewState) view(host *desktop.Host, native bool, queue *overlay.ToasterState) {
	if p.native != native && p.drafts["popover"] != nil {
		signalField(&p.drafts["popover"].popover).Set(false)
	}
	p.sourceRecipePicker.view(host, native, bubbleRecipeKey, "Bubble compositions", "Bubble configuration", "", bubbleRecipes, func() {
		if p.drafts == nil {
			p.drafts = make(map[string]*bubbleRecipeDraft)
		}
		draft := p.drafts[signalField(&p.recipe).Peek()]
		if draft == nil {
			p.popupError = ""
			draft = &bubbleRecipeDraft{}
			if signalField(&p.recipe).Peek() == "create-buttons" {
				draft.router = newRoutePreviewRouter("/bubble-buttons")
			}
			p.drafts[p.recipe.Peek()] = draft
		}
		width, gap, padding := float32(384), float32(32), float32(48)
		if strings.HasPrefix(signalField(&p.recipe).Peek(), "create-") {
			width, padding = 448, 0
		}
		switch signalField(&p.recipe).Peek() {
		case "variants", "reactions", "create-placement":
			gap = 48
		case "tooltip", "popover":
			gap = 16
		case "usage", "button-usage", "accessibility":
			padding = 0
		}
		root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(width), s.AlignSelf(s.Center), s.Gap(gap), s.Padding(padding, 0, padding, 0))
		if signalField(&p.recipe).Peek() == "usage" || signalField(&p.recipe).Peek() == "accessibility" || signalField(&p.recipe).Peek() == "create-reaction-buttons" || signalField(&p.recipe).Peek() == "create-placement" {
			root.Style(s.Padding(0, 0, 16))
		}

		root.Children(func() {
			if draft.router != nil {
				draft.router.View(func(_ *ui.Route) {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap)).Children(func() { p.drawCreate(draft, queue) })
				}).Style(s.Grow(0))
			} else {
				p.draw(host, draft, queue)
			}
		})
	}, "-read", "-error")
}

func bubbleRecipeText(text string, variant conversation.BubbleVariant, align conversation.Alignment) {
	conversation.Bubble(conversation.BubbleProps{Variant: variant, Align: align}, func() { ui.Text(text) })
}

func bubbleRecipeMarkdown(text string, variant conversation.BubbleVariant, align conversation.Alignment) {
	conversation.Bubble(conversation.BubbleProps{Variant: variant, Align: align}, func() { markdown.View(text, nil) })
}

func bubbleRecipePassive(text string, variant conversation.BubbleVariant, align conversation.Alignment, reaction conversation.BubbleReactionsProps, glyphs ...string) {
	conversation.BubbleWith(conversation.BubbleProps{Variant: variant, Align: align}, conversation.BubbleSlots{
		Content: func(face conversation.BubbleContentProps) {
			conversation.BubbleContent(face, func() { ui.Text(text) })
		},
		Reactions: func() {
			conversation.BubbleReactions(reaction, func() {
				for _, glyph := range glyphs {
					ui.Text(glyph).AccessHidden(true)
				}
			})
		},
	})
}

func bubbleRecipeButton(text string, variant conversation.BubbleVariant, align conversation.Alignment, activate func()) {
	conversation.Bubble(conversation.BubbleProps{Variant: variant, Align: align,
		Trigger: &conversation.BubbleTrigger{Kind: conversation.BubbleButton, Label: text, OnActivate: activate}}, func() { ui.Text(text) })
}

func bubbleRecipeToast(queue *overlay.ToasterState, text, kind string) func() {
	return func() { queue.Show(ui.Toast{Title: text, Type: kind}, toastSourceOptions(false)) }
}

func bubbleRecipeReactionControls(text string, variant conversation.BubbleVariant, align conversation.Alignment,
	reaction conversation.BubbleReactionsProps, controls func()) ui.Element {
	reaction.Interactive = true
	var pill ui.Element
	conversation.BubbleWith(conversation.BubbleProps{Variant: variant, Align: align}, conversation.BubbleSlots{
		Content: func(face conversation.BubbleContentProps) {
			conversation.BubbleContent(face, func() { ui.Text(text) })
		},
		Reactions: func() {
			pill = conversation.BubbleReactions(reaction, func() { controls() })
		},
	})
	return pill
}

func (p *bubbleCompositionPreviewState) draw(host *desktop.Host, draft *bubbleRecipeDraft, queue *overlay.ToasterState) {
	switch signalField(&p.recipe).Peek() {
	case "demo":
		bubbleRecipeText("Hey there! what's up?", conversation.Primary, conversation.End)
		conversation.BubbleGroup(func() {
			bubbleRecipeText("Hey! Want to see chat bubbles?", conversation.Muted, conversation.Start)
			bubbleRecipePassive("I can group messages, switch sides, and keep the whole thread easy to scan.", conversation.Muted, conversation.Start,
				conversation.BubbleReactionsProps{Label: "Reaction: thumbs up"}, "👍")
		})
		bubbleRecipeText("Sure. Hit me with your best demo.", conversation.Primary, conversation.End)
		bubbleRecipePassive("Yes. You are reading a demo that is demoing itself. Very meta. Very on-brand.", conversation.Muted, conversation.Start,
			conversation.BubbleReactionsProps{Label: "Reactions: thumbs up, fire, eyes, and 2 more"}, "👍", "🔥", "👀", "+2")
	case "usage":
		bubbleRecipePassive("I checked the registry output and removed the stale route.", conversation.Primary, conversation.Start,
			conversation.BubbleReactionsProps{Label: "Reaction: thumbs up"}, "👍")
	case "variants":
		bubbleRecipeText("This is the default primary bubble.", conversation.Primary, conversation.Start)
		bubbleRecipeText("This is the secondary variant.", conversation.Secondary, conversation.End)
		bubbleRecipePassive("This one is muted. It uses a lower emphasis color for the chat bubble.", conversation.Muted, conversation.Start,
			conversation.BubbleReactionsProps{Label: "Reaction: thumbs up"}, "👍")
		bubbleRecipeText("This one is tinted. The tint is a softer color derived from the primary color.", conversation.Tinted, conversation.End)
		bubbleRecipeText("We can also use an outlined variant.", conversation.Outline, conversation.Start)
		bubbleRecipePassive("Or a destructive variant with a reaction.", conversation.Destructive, conversation.End,
			conversation.BubbleReactionsProps{Label: "Reaction: fire"}, "🔥")
		bubbleRecipeMarkdown(bubbleMarkdownGhost, conversation.Ghost, conversation.Start)
	case "alignment":
		bubbleRecipeText("This bubble is aligned to the start. This is the default alignment.", conversation.Muted, conversation.Start)
		bubbleRecipeText("This bubble is aligned to the end. Use this for user messages.", conversation.Primary, conversation.End)
	case "group":
		bubbleRecipeText("Can you tell me what's the issue?", conversation.Muted, conversation.Start)
		conversation.BubbleGroup(func() {
			bubbleRecipeText("You tell me!", conversation.Primary, conversation.End)
			bubbleRecipeText("It worked yesterday. You broke it!", conversation.Primary, conversation.End)
			bubbleRecipePassive("Find the bug and fix it.", conversation.Primary, conversation.End,
				conversation.BubbleReactionsProps{Label: "Reactions: eyes", Align: conversation.BubbleReactionStart}, "👀")
		})
		bubbleRecipeText("Want me to diff yesterday's you against today's you? It's a bit embarrassing.", conversation.Muted, conversation.Start)
	case "link-button":
		bubbleRecipeText("How can I help you today?", conversation.Muted, conversation.Start)
		conversation.BubbleGroup(func() {
			bubbleRecipeButton("I forgot my password", conversation.Tinted, conversation.End, bubbleRecipeToast(queue, "You clicked forgot password", ""))
			bubbleRecipeButton("I need help with my subscription", conversation.Tinted, conversation.End, bubbleRecipeToast(queue, "You clicked help with subscription", ""))
			bubbleRecipeButton("Something else. Talk to a human.", conversation.Tinted, conversation.End, bubbleRecipeToast(queue, "You clicked something else. Talk to a human.", ""))
		})
	case "button-usage":
		bubbleRecipeButton("Click here", conversation.Muted, conversation.Start, nil)
	case "reactions":
		bubbleRecipeGuideReactions(queue)
	case "collapsible":
		bubbleRecipeText("How can I help you today?", conversation.Muted, conversation.Start)
		bubbleRecipeDisclosure(draft)
	case "tooltip":
		p.tooltip(host)
	case "popover":
		p.popover(host, draft)
	case "markdown":
		bubbleRecipeMarkdown("Hello! Are you actually **thinking**?", conversation.Muted, conversation.End)
		bubbleRecipeMarkdown(bubbleMarkdownGhost, conversation.Ghost, conversation.Start)
	case "accessibility":
		bubbleRecipePassive("I checked the registry output and removed the stale route.", conversation.Primary, conversation.Start,
			conversation.BubbleReactionsProps{Label: "Reactions: thumbs up, fire, and 8 more"}, "👍", "🔥", "+8")
		bubbleRecipeReactionControls("Want me to remove it now?", conversation.Muted, conversation.Start, conversation.BubbleReactionsProps{}, func() {
			control.Button("", control.ButtonProps{Label: "Thumbs up", Icon: outlined.ThumbUp(), Variant: control.Secondary, Size: control.IconExtraSmall})
		})
		bubbleRecipeButton("I forgot my password", conversation.Muted, conversation.End, nil)
	default:
		p.drawCreate(draft, queue)
	}
}

func bubbleRecipeGuideReactions(queue *overlay.ToasterState) {
	bubbleRecipePassive("I don't need tests, I know my code works.", conversation.Muted, conversation.End,
		conversation.BubbleReactionsProps{Label: "Reactions: thumbs up, surprised", Align: conversation.BubbleReactionStart}, "👍", "😮")
	bubbleRecipePassive("Bold. Fine I'll add some tests. I'll let you know when they're done.", conversation.Muted, conversation.Start,
		conversation.BubbleReactionsProps{Label: "Reactions: eyes, rocket, and 2 more"}, "👀", "🚀", "+2")
	bubbleRecipePassive("Tests passed on the first try. All 142 of them. Looking good!", conversation.Primary, conversation.End,
		conversation.BubbleReactionsProps{Label: "Reactions: party popper, clapping hands", Align: conversation.BubbleReactionStart, Side: conversation.BubbleReactionTop}, "🎉", "👏")
	bubbleRecipeReactionControls("Are you sure I can run this command?", conversation.Destructive, conversation.Start, conversation.BubbleReactionsProps{}, func() {
		control.Button("Yes, run it", control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall}).OnClick(func() {
			bubbleRecipeToast(queue, "You clicked yes, running command...", "success")()
		})
	})
}

func bubbleRecipeDisclosure(draft *bubbleRecipeDraft) {
	window := ui.Current()
	expanded := signalField(&draft.expanded)
	conversation.Bubble(conversation.BubbleProps{Variant: conversation.Muted, Align: conversation.End}, func() {
		excerpt := func() string {
			if expanded.Get() {
				return bubbleCollapseText
			}
			return bubbleCollapseText[:180] + "..."
		}
		label := func() string {
			title := "Show more"
			if expanded.Get() {
				title = "Show less"
			}
			return messages.Format(window.Locale(), title, nil)
		}
		body := ui.Text(excerpt).Key("excerpt").Style(s.MinWidth(0))
		button := control.Button("", control.ButtonProps{Variant: control.Link, Size: control.Small}).Key("disclosure").Label(label).
			Style(s.AlignSelf(s.Start), s.Padding(0), s.Gap(4), s.TextColor(theme.TokensOf().MutedForeground)).Expanded(expanded).Controls(body)
		button.Children(func() {
			button.Group()
			ui.Text(label).Style(s.GroupHover(s.Underline(true)))
			ui.Icon(outlined.ExpandMore()).Style(s.Width(16), s.Height(16), s.Rotate(func() float32 {
				if expanded.Get() {
					return 180
				}
				return 0
			})).AccessHidden(true)
		})
		button.OnClick(func() { expanded.Update(func(open bool) bool { return !open }) })
	})
}

func (p *bubbleCompositionPreviewState) popupKey(prefix string) string {
	p.popupMount++
	return prefix + "-" + strconv.FormatUint(p.popupMount, 10)
}

func (p *bubbleCompositionPreviewState) tooltip(host *desktop.Host) {
	bubbleRecipeText("Did you remove the stale route?", conversation.Secondary, conversation.Start)
	bubbleRecipeReactionControls("Yes, removed it from the registry.", conversation.Primary, conversation.End, conversation.BubbleReactionsProps{}, func() {
		anchor := control.Button("", control.ButtonProps{Label: "Read receipt", Icon: outlined.Check(), Variant: control.Ghost, Size: control.IconExtraSmall})
		if host == nil && desktop.HostOf() == nil {
			overlay.InWindowTooltip(anchor, bubbleReadText, overlay.TooltipProps{})
			return
		}
		draw := desktop.Tooltip
		if p.native {
			draw = desktop.NativeTooltip
		}
		if err := draw(host, p.popupKey(bubbleRecipeTip), anchor, bubbleReadText, desktop.TooltipProps{Side: desktop.TooltipTop}); err != nil {
			p.popupError = err.Error()
		}
	})
}

func (p *bubbleCompositionPreviewState) popover(host *desktop.Host, draft *bubbleRecipeDraft) {
	bubbleRecipeText("Run the build script.", conversation.Primary, conversation.End)
	bubbleRecipeReactionControls("Failed to run the command.", conversation.Destructive, conversation.Start, conversation.BubbleReactionsProps{}, func() {
		anchor := control.Button("", control.ButtonProps{Label: "Show error details", Icon: outlined.Info(), Variant: control.Ghost, Size: control.IconExtraSmall})
		open := signalField(&draft.popover)
		native := p.native
		content := func() { popupHeader(native, bubbleErrorTitle, bubbleErrorDetail, ui.RoleGroup, false, nil) }
		if host == nil && desktop.HostOf() == nil {
			overlay.InWindowPopover(anchor, open, overlay.PopoverProps{Width: 288}, content)
			return
		}
		draw := desktop.Popover
		if p.native {
			draw = desktop.NativePopover
		}
		props := desktop.PopoverProps{Label: bubbleErrorTitle, Width: 288, Height: 108, FitContent: true, MaxHeight: 320, Placement: mygo.PlacementBottom, Gap: 4}
		if err := draw(host, p.popupKey(bubbleRecipePopup), anchor, open, props, content); err != nil {
			p.popupError = err.Error()
		}
		anchor.Expanded(open).Style(s.When(open, s.TextColor(theme.TokensOf().Destructive)))
	})
}
