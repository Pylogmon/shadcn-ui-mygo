package gallery

import (
	"strings"

	"github.com/egoist/mygo"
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
	drafts map[string]*bubbleRecipeDraft
}

type bubbleRecipeDraft struct {
	expanded, popover bool
	router            *ui.Router
}

type bubbleRecipeMount struct {
	host  *desktop.Host
	key   string
	draft *bubbleRecipeDraft
}

func (m *bubbleRecipeMount) Close() error {
	m.draft.popover = false
	if m.host != nil {
		m.host.Close(m.key)
	}
	return nil
}

func (p *bubbleCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool, queue *overlay.ToasterState) {
	if p.native != native && p.drafts["popover"] != nil {
		p.drafts["popover"].popover = false
	}
	p.sourceRecipePicker.view(c, host, native, bubbleRecipeKey, "Bubble compositions", "Bubble configuration", "", bubbleRecipes, func(child *ui.Context) {
		if p.drafts == nil {
			p.drafts = make(map[string]*bubbleRecipeDraft)
		}
		draft := p.drafts[p.recipe]
		if draft == nil {
			p.popupError = ""
			draft = &bubbleRecipeDraft{}
			if p.recipe == "create-buttons" {
				draft.router = newRoutePreviewRouter("/bubble-buttons")
			}
			p.drafts[p.recipe] = draft
		}
		width, gap, padding := float32(384), float32(32), float32(48)
		if strings.HasPrefix(p.recipe, "create-") {
			width, padding = 448, 0
		}
		switch p.recipe {
		case "variants", "reactions", "create-placement":
			gap = 48
		case "tooltip", "popover":
			gap = 16
		case "usage", "button-usage", "accessibility":
			padding = 0
		}
		root := ui.Column(child).FillWidth().MinWidth(0).MaxWidth(width).AlignSelf(ui.Center).Gap(gap).PaddingY(padding)
		if p.recipe == "usage" || p.recipe == "accessibility" || p.recipe == "create-reaction-buttons" || p.recipe == "create-placement" {
			root.Padding(0, 0, 16)
		}
		if p.recipe == "popover" || p.recipe == "tooltip" {
			key := bubbleRecipePopup
			if p.recipe == "tooltip" {
				key = bubbleRecipeTip
			}
			ui.Local(root, bubbleRecipeMount{}, func() bubbleRecipeMount { return bubbleRecipeMount{host, key, draft} })
		}
		root.Children(func() {
			if draft.router != nil {
				draft.router.View(child, func(_ *ui.Route) {
					ui.Column(child).FillWidth().MinWidth(0).Gap(gap).Children(func() { p.drawCreate(child, draft, queue) })
				}).Grow(0)
			} else {
				p.draw(child, host, draft, queue)
			}
		})
	}, "-read", "-error")
}

func bubbleRecipeText(c *ui.Context, text string, variant conversation.BubbleVariant, align conversation.Alignment) {
	conversation.Bubble(c, conversation.BubbleProps{Variant: variant, Align: align}, func() { ui.Text(c, text) })
}

func bubbleRecipeMarkdown(c *ui.Context, text string, variant conversation.BubbleVariant, align conversation.Alignment) {
	conversation.Bubble(c, conversation.BubbleProps{Variant: variant, Align: align}, func() { markdown.View(c, text, nil) })
}

func bubbleRecipePassive(c *ui.Context, text string, variant conversation.BubbleVariant, align conversation.Alignment, reaction conversation.BubbleReactionsProps, glyphs ...string) {
	conversation.BubbleWith(c, conversation.BubbleProps{Variant: variant, Align: align}, conversation.BubbleSlots{
		Content: func(child *ui.Context, face conversation.BubbleContentProps) {
			conversation.BubbleContent(child, face, func() { ui.Text(child, text) })
		},
		Reactions: func(child *ui.Context) {
			conversation.BubbleReactions(child, reaction, func() {
				for _, glyph := range glyphs {
					ui.Text(child, glyph).AccessHidden(true)
				}
			})
		},
	})
}

func bubbleRecipeButton(c *ui.Context, text string, variant conversation.BubbleVariant, align conversation.Alignment, activate func()) {
	conversation.Bubble(c, conversation.BubbleProps{Variant: variant, Align: align,
		Trigger: &conversation.BubbleTrigger{Kind: conversation.BubbleButton, Label: text, OnActivate: activate}}, func() { ui.Text(c, text) })
}

func bubbleRecipeToast(queue *overlay.ToasterState, text, kind string) func() {
	return func() { queue.Show(ui.Toast{Title: text, Type: kind}, toastSourceOptions(false)) }
}

func bubbleRecipeReactionControls(c *ui.Context, text string, variant conversation.BubbleVariant, align conversation.Alignment,
	reaction conversation.BubbleReactionsProps, controls func(*ui.Context)) ui.Element {
	reaction.Interactive = true
	var pill ui.Element
	conversation.BubbleWith(c, conversation.BubbleProps{Variant: variant, Align: align}, conversation.BubbleSlots{
		Content: func(child *ui.Context, face conversation.BubbleContentProps) {
			conversation.BubbleContent(child, face, func() { ui.Text(child, text) })
		},
		Reactions: func(child *ui.Context) {
			pill = conversation.BubbleReactions(child, reaction, func() { controls(child) })
		},
	})
	return pill
}

func (p *bubbleCompositionPreviewState) draw(c *ui.Context, host *desktop.Host, draft *bubbleRecipeDraft, queue *overlay.ToasterState) {
	switch p.recipe {
	case "demo":
		bubbleRecipeText(c, "Hey there! what's up?", conversation.Primary, conversation.End)
		conversation.BubbleGroup(c, func() {
			bubbleRecipeText(c, "Hey! Want to see chat bubbles?", conversation.Muted, conversation.Start)
			bubbleRecipePassive(c, "I can group messages, switch sides, and keep the whole thread easy to scan.", conversation.Muted, conversation.Start,
				conversation.BubbleReactionsProps{Label: "Reaction: thumbs up"}, "👍")
		})
		bubbleRecipeText(c, "Sure. Hit me with your best demo.", conversation.Primary, conversation.End)
		bubbleRecipePassive(c, "Yes. You are reading a demo that is demoing itself. Very meta. Very on-brand.", conversation.Muted, conversation.Start,
			conversation.BubbleReactionsProps{Label: "Reactions: thumbs up, fire, eyes, and 2 more"}, "👍", "🔥", "👀", "+2")
	case "usage":
		bubbleRecipePassive(c, "I checked the registry output and removed the stale route.", conversation.Primary, conversation.Start,
			conversation.BubbleReactionsProps{Label: "Reaction: thumbs up"}, "👍")
	case "variants":
		bubbleRecipeText(c, "This is the default primary bubble.", conversation.Primary, conversation.Start)
		bubbleRecipeText(c, "This is the secondary variant.", conversation.Secondary, conversation.End)
		bubbleRecipePassive(c, "This one is muted. It uses a lower emphasis color for the chat bubble.", conversation.Muted, conversation.Start,
			conversation.BubbleReactionsProps{Label: "Reaction: thumbs up"}, "👍")
		bubbleRecipeText(c, "This one is tinted. The tint is a softer color derived from the primary color.", conversation.Tinted, conversation.End)
		bubbleRecipeText(c, "We can also use an outlined variant.", conversation.Outline, conversation.Start)
		bubbleRecipePassive(c, "Or a destructive variant with a reaction.", conversation.Destructive, conversation.End,
			conversation.BubbleReactionsProps{Label: "Reaction: fire"}, "🔥")
		bubbleRecipeMarkdown(c, bubbleMarkdownGhost, conversation.Ghost, conversation.Start)
	case "alignment":
		bubbleRecipeText(c, "This bubble is aligned to the start. This is the default alignment.", conversation.Muted, conversation.Start)
		bubbleRecipeText(c, "This bubble is aligned to the end. Use this for user messages.", conversation.Primary, conversation.End)
	case "group":
		bubbleRecipeText(c, "Can you tell me what's the issue?", conversation.Muted, conversation.Start)
		conversation.BubbleGroup(c, func() {
			bubbleRecipeText(c, "You tell me!", conversation.Primary, conversation.End)
			bubbleRecipeText(c, "It worked yesterday. You broke it!", conversation.Primary, conversation.End)
			bubbleRecipePassive(c, "Find the bug and fix it.", conversation.Primary, conversation.End,
				conversation.BubbleReactionsProps{Label: "Reactions: eyes", Align: conversation.BubbleReactionStart}, "👀")
		})
		bubbleRecipeText(c, "Want me to diff yesterday's you against today's you? It's a bit embarrassing.", conversation.Muted, conversation.Start)
	case "link-button":
		bubbleRecipeText(c, "How can I help you today?", conversation.Muted, conversation.Start)
		conversation.BubbleGroup(c, func() {
			bubbleRecipeButton(c, "I forgot my password", conversation.Tinted, conversation.End, bubbleRecipeToast(queue, "You clicked forgot password", ""))
			bubbleRecipeButton(c, "I need help with my subscription", conversation.Tinted, conversation.End, bubbleRecipeToast(queue, "You clicked help with subscription", ""))
			bubbleRecipeButton(c, "Something else. Talk to a human.", conversation.Tinted, conversation.End, bubbleRecipeToast(queue, "You clicked something else. Talk to a human.", ""))
		})
	case "button-usage":
		bubbleRecipeButton(c, "Click here", conversation.Muted, conversation.Start, nil)
	case "reactions":
		bubbleRecipeGuideReactions(c, queue)
	case "collapsible":
		bubbleRecipeText(c, "How can I help you today?", conversation.Muted, conversation.Start)
		bubbleRecipeDisclosure(c, draft)
	case "tooltip":
		p.tooltip(c, host)
	case "popover":
		p.popover(c, host, draft)
	case "markdown":
		bubbleRecipeMarkdown(c, "Hello! Are you actually **thinking**?", conversation.Muted, conversation.End)
		bubbleRecipeMarkdown(c, bubbleMarkdownGhost, conversation.Ghost, conversation.Start)
	case "accessibility":
		bubbleRecipePassive(c, "I checked the registry output and removed the stale route.", conversation.Primary, conversation.Start,
			conversation.BubbleReactionsProps{Label: "Reactions: thumbs up, fire, and 8 more"}, "👍", "🔥", "+8")
		bubbleRecipeReactionControls(c, "Want me to remove it now?", conversation.Muted, conversation.Start, conversation.BubbleReactionsProps{}, func(child *ui.Context) {
			control.Button(child, "", control.ButtonProps{Label: "Thumbs up", Icon: outlined.ThumbUp(), Variant: control.Secondary, Size: control.IconExtraSmall})
		})
		bubbleRecipeButton(c, "I forgot my password", conversation.Muted, conversation.End, nil)
	default:
		p.drawCreate(c, draft, queue)
	}
}

func bubbleRecipeGuideReactions(c *ui.Context, queue *overlay.ToasterState) {
	bubbleRecipePassive(c, "I don't need tests, I know my code works.", conversation.Muted, conversation.End,
		conversation.BubbleReactionsProps{Label: "Reactions: thumbs up, surprised", Align: conversation.BubbleReactionStart}, "👍", "😮")
	bubbleRecipePassive(c, "Bold. Fine I'll add some tests. I'll let you know when they're done.", conversation.Muted, conversation.Start,
		conversation.BubbleReactionsProps{Label: "Reactions: eyes, rocket, and 2 more"}, "👀", "🚀", "+2")
	bubbleRecipePassive(c, "Tests passed on the first try. All 142 of them. Looking good!", conversation.Primary, conversation.End,
		conversation.BubbleReactionsProps{Label: "Reactions: party popper, clapping hands", Align: conversation.BubbleReactionStart, Side: conversation.BubbleReactionTop}, "🎉", "👏")
	bubbleRecipeReactionControls(c, "Are you sure I can run this command?", conversation.Destructive, conversation.Start, conversation.BubbleReactionsProps{}, func(child *ui.Context) {
		if control.Button(child, "Yes, run it", control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall}).Clicked() {
			bubbleRecipeToast(queue, "You clicked yes, running command...", "success")()
		}
	})
}

func bubbleRecipeDisclosure(c *ui.Context, draft *bubbleRecipeDraft) {
	conversation.Bubble(c, conversation.BubbleProps{Variant: conversation.Muted, Align: conversation.End}, func() {
		text, label, angle := bubbleCollapseText[:180]+"...", "Show more", float32(0)
		if draft.expanded {
			text, label, angle = bubbleCollapseText, "Show less", 180
		}
		body := ui.Text(c.Key("excerpt"), text).MinWidth(0)
		button := control.Button(c.Key("disclosure"), "", control.ButtonProps{Label: tr(c, label), Variant: control.Link, Size: control.Small}).
			AlignSelf(ui.Start).Padding(0).Gap(4).Expanded(draft.expanded).Controls(body).TextColor(theme.TokensOf(c).MutedForeground)
		button.Children(func() {
			title := ui.Text(c, tr(c, label))
			if button.Hovered() {
				title.Underline()
			}
			ui.Icon(c, outlined.ExpandMore()).Size(16, 16).Rotate(angle).AccessHidden(true)
		})
		if button.Clicked() {
			draft.expanded = !draft.expanded
			c.Invalidate()
		}
	})
}

func (p *bubbleCompositionPreviewState) tooltip(c *ui.Context, host *desktop.Host) {
	bubbleRecipeText(c, "Did you remove the stale route?", conversation.Secondary, conversation.Start)
	bubbleRecipeReactionControls(c, "Yes, removed it from the registry.", conversation.Primary, conversation.End, conversation.BubbleReactionsProps{}, func(child *ui.Context) {
		anchor := control.Button(child, "", control.ButtonProps{Label: "Read receipt", Icon: outlined.Check(), Variant: control.Ghost, Size: control.IconExtraSmall})
		if host == nil {
			anchor.Description(bubbleReadText)
			return
		}
		draw := desktop.Tooltip
		if p.native {
			draw = desktop.NativeTooltip
		}
		if err := draw(child, host, bubbleRecipeTip, anchor, bubbleReadText, desktop.TooltipProps{Side: desktop.TooltipTop}); err != nil {
			p.popupError = err.Error()
		}
	})
}

func (p *bubbleCompositionPreviewState) popover(c *ui.Context, host *desktop.Host, draft *bubbleRecipeDraft) {
	bubbleRecipeText(c, "Run the build script.", conversation.Primary, conversation.End)
	bubbleRecipeReactionControls(c, "Failed to run the command.", conversation.Destructive, conversation.Start, conversation.BubbleReactionsProps{}, func(child *ui.Context) {
		anchor := control.Button(child, "", control.ButtonProps{Label: "Show error details", Icon: outlined.Info(), Variant: control.Ghost, Size: control.IconExtraSmall})
		if host == nil {
			return
		}
		draw := desktop.Popover
		if p.native {
			draw = desktop.NativePopover
		}
		props := desktop.PopoverProps{Label: bubbleErrorTitle, Width: 288, Height: 108, FitContent: true, MaxHeight: 320, Placement: mygo.PlacementBottom, Gap: 4}
		if err := draw(child, host, bubbleRecipePopup, anchor, &draft.popover, props, func(panel *ui.Context) {
			popupHeader(panel, p.native, bubbleErrorTitle, bubbleErrorDetail, ui.RoleGroup, false, nil)
		}); err != nil {
			p.popupError = err.Error()
		}
		anchor.Expanded(draft.popover)
		if draft.popover {
			anchor.TextColor(theme.TokensOf(child).Destructive)
		}
	})
}
