package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

var bubbleCreateRecipes = []control.Option{
	{Value: "create-sizes", Label: "Bubble Sizes (Create)"},
	{Value: "create-variants", Label: "Bubble Variants (Create)"},
	{Value: "create-alignment", Label: "Bubble Alignment (Create)"},
	{Value: "create-group", Label: "Grouped Bubbles (Create)"},
	{Value: "create-collapsible", Label: "Bubble Show More (Create)"},
	{Value: "create-buttons", Label: "Bubble Buttons and Links (Create)"},
	{Value: "create-placement", Label: "Bubble Reaction Placement (Create)"},
	{Value: "create-reaction-buttons", Label: "Bubble Reaction Buttons (Create)"},
}

func (p *bubbleCompositionPreviewState) drawCreate(c *ui.Context, draft *bubbleRecipeDraft, queue *overlay.ToasterState) {
	switch p.recipe {
	case "create-sizes":
		bubbleRecipeText(c, "This is a one line bubble.", conversation.Primary, conversation.Start)
		bubbleRecipeText(c, "This bubble has multiple lines. It should wrap to the next line and you should see a different radius on the corners.", conversation.Primary, conversation.Start)
		conversation.Bubble(c, conversation.BubbleProps{}, func() {
			ui.Text(c, "This bubble has multiple lines.")
			ui.Text(c, "It should wrap to the next line and you should see a different radius on the corners.")
			ui.Text(c, "Here is some more text to see how it wraps.")
		})
	case "create-variants":
		bubbleRecipeText(c, "Default bubbles use the primary color for the active user side of a chat.", conversation.Primary, conversation.Start)
		bubbleRecipeText(c, "Secondary bubbles are the standard neutral surface for assistant and conversation content.", conversation.Secondary, conversation.Start)
		bubbleRecipeText(c, "Muted bubbles lower the emphasis for quiet system notes or for displaying supporting content.", conversation.Muted, conversation.Start)
		bubbleRecipeText(c, "Tinted bubbles use a softer primary tint when primary fill is too strong.", conversation.Tinted, conversation.End)
		bubbleRecipeText(c, "Outline bubbles can be used to frame message content and give it a border.", conversation.Outline, conversation.Start)
		bubbleRecipeText(c, "Destructive bubbles flag errors or failed actions in a conversation.", conversation.Destructive, conversation.Start)
		bubbleRecipeText(c, bubbleCreateGhost, conversation.Ghost, conversation.Start)
	case "create-alignment":
		bubbleRecipeText(c, "This bubble is aligned to the start.", conversation.Muted, conversation.Start)
		bubbleRecipeText(c, "This bubble is aligned to the end.", conversation.Primary, conversation.End)
		bubbleRecipeText(c, "This multiline bubble is aligned to the start. The corners should adjust when the text wraps to show the grouped side of the conversation.", conversation.Muted, conversation.Start)
		bubbleRecipeText(c, "This multiline bubble is aligned to the end. It should sit on the opposite side with the matching corner radius for wrapped text.", conversation.Primary, conversation.End)
	case "create-group":
		conversation.BubbleGroup(c, func() {
			bubbleRecipeText(c, "I finished the audit pass.", conversation.Secondary, conversation.Start)
			bubbleRecipeText(c, "The registry output looks clean, but I found one stale route.", conversation.Secondary, conversation.Start)
			bubbleRecipeText(c, "Want me to remove it now?", conversation.Secondary, conversation.Start)
		})
		conversation.BubbleGroup(c, func() {
			bubbleRecipeText(c, "Yes, clean that up.", conversation.Tinted, conversation.End)
			bubbleRecipeText(c, "Then rerun the registry build.", conversation.Tinted, conversation.End)
		})
	case "create-collapsible":
		bubbleRecipeDisclosure(c, draft)
		bubbleRecipeText(c, bubbleCreateCollapseGhost, conversation.Ghost, conversation.Start)
	case "create-buttons":
		bubbleRecipeCreateButtons(c, queue)
	case "create-placement":
		bubbleRecipeCreatePlacement(c)
	case "create-reaction-buttons":
		bubbleRecipeCreateReactionButtons(c, queue)
	}
}

func bubbleRecipeCreateButtons(c *ui.Context, queue *overlay.ToasterState) {
	const linkText = "This bubble is a link."
	conversation.Bubble(c, conversation.BubbleProps{Trigger: &conversation.BubbleTrigger{
		Kind: conversation.BubbleLink, Label: linkText, URL: "#",
	}}, func() { ui.Text(c, linkText) })
	bubbleRecipeButton(c, "This one is a button you can click.", conversation.Secondary, conversation.Start, nil)
	bubbleRecipeButton(c, "You can also do tinted buttons. Even ones that are multilines.", conversation.Muted, conversation.Start, nil)
	conversation.Marker(c, "Chat Suggestions", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
	bubbleRecipeText(c, "How can I help you today?", conversation.Primary, conversation.Start)
	conversation.BubbleGroup(c, func() {
		for _, reply := range []struct{ title, message string }{
			{"I need help with my account.", "I need help with my account."},
			{"I forgot my password.", "I forgot my password."},
			{"I have another question. I'd like to talk to a human. Can you help me?", "I have another question."},
		} {
			ctx := c.Key(reply.title)
			props := conversation.BubbleProps{Variant: conversation.Outline, Align: conversation.End,
				Trigger: &conversation.BubbleTrigger{Kind: conversation.BubbleButton, Label: reply.title, OnActivate: bubbleRecipeToast(queue, reply.message, "")}}
			conversation.BubbleWith(ctx, props, conversation.BubbleSlots{Content: func(child *ui.Context, face conversation.BubbleContentProps) {
				element := conversation.BubbleContent(child, face, func() { ui.Text(child, reply.title) }).BorderStyle(ui.BorderDashed)
				if !element.FocusVisible() {
					element.BorderColor(theme.TokensOf(child).Primary)
				}
			}})
		}
	})
}

func bubbleRecipeCreatePlacement(c *ui.Context) {
	const short = "This is a one line message."
	const long = "A longer message that wraps across lines so the reaction offset is easier to inspect."
	type placementExample struct {
		text, label string
		variant     conversation.BubbleVariant
		align       conversation.Alignment
		side        conversation.BubbleReactionSide
		edge        conversation.BubbleReactionAlign
		glyphs      []string
	}
	for _, section := range []struct {
		title string
		rows  []placementExample
	}{
		{"side=bottom align=end", []placementExample{
			{short, "Reaction: thumbs up", conversation.Primary, conversation.Start, conversation.BubbleReactionBottom, conversation.BubbleReactionEnd, []string{"👍"}},
			{long, "Reactions: thumbs up, surprised", conversation.Secondary, conversation.End, conversation.BubbleReactionBottom, conversation.BubbleReactionStart, []string{"👍", "😮"}},
			{long, "Reactions: thumbs up, surprised, fire, eyes, and 8 more", conversation.Tinted, conversation.Start, conversation.BubbleReactionBottom, conversation.BubbleReactionEnd, []string{"👍", "😮", "🔥", "👀", "+8"}},
		}},
		{"side=bottom align=start", []placementExample{
			{short, "Reaction: fire", conversation.Secondary, conversation.Start, conversation.BubbleReactionBottom, conversation.BubbleReactionStart, []string{"🔥"}},
			{long, "Reactions: thumbs up, surprised, fire, eyes", conversation.Secondary, conversation.Start, conversation.BubbleReactionBottom, conversation.BubbleReactionStart, []string{"👍", "😮", "🔥", "👀"}},
		}},
		{"side=top align=start", []placementExample{
			{short, "Reaction: fire", conversation.Secondary, conversation.Start, conversation.BubbleReactionTop, conversation.BubbleReactionStart, []string{"🔥"}},
			{long, "Reactions: thumbs up, surprised, fire, eyes", conversation.Secondary, conversation.Start, conversation.BubbleReactionTop, conversation.BubbleReactionStart, []string{"👍", "😮", "🔥", "👀"}},
		}},
		{"side=top align=end", []placementExample{
			{short, "Reaction: thumbs up", conversation.Muted, conversation.Start, conversation.BubbleReactionTop, conversation.BubbleReactionEnd, []string{"👍"}},
			{"A longer message that wraps across lines so the reaction offset.", "Reactions: thumbs up, surprised, fire, eyes", conversation.Muted, conversation.Start, conversation.BubbleReactionTop, conversation.BubbleReactionEnd, []string{"👍", "😮", "🔥", "👀"}},
		}},
	} {
		conversation.Marker(c, section.title, conversation.MarkerProps{Variant: conversation.MarkerSeparator})
		for _, row := range section.rows {
			bubbleRecipePassive(c, row.text, row.variant, row.align, conversation.BubbleReactionsProps{Label: row.label, Side: row.side, Align: row.edge}, row.glyphs...)
		}
	}
}

func bubbleRecipeCreateReactionButtons(c *ui.Context, queue *overlay.ToasterState) {
	const message = "This is a one line message."
	bubbleRecipeReactionControls(c, message, conversation.Primary, conversation.Start, conversation.BubbleReactionsProps{}, func(child *ui.Context) {
		if control.Button(child, "Button", control.ButtonProps{Size: control.ExtraSmall, Variant: control.Outline}).Clicked() {
			bubbleRecipeToast(queue, "You clicked the button in the bubble reaction", "")()
		}
	})
	bubbleRecipeReactionControls(c, message, conversation.Primary, conversation.End,
		conversation.BubbleReactionsProps{Align: conversation.BubbleReactionStart}, func(child *ui.Context) {
			button := control.Button(child, "", control.ButtonProps{Label: "Confetti", Variant: control.Ghost, Size: control.IconExtraSmall})
			button.Children(func() { ui.Text(child, "🎉").AccessHidden(true) })
			if button.Clicked() {
				bubbleRecipeToast(queue, "Confetti!", "")()
			}
		})
	bubbleRecipeReactionControls(c, "We are going to the movies first then dinner. Are you in?", conversation.Tinted, conversation.Start,
		conversation.BubbleReactionsProps{}, func(child *ui.Context) {
			for _, item := range []struct {
				label, message string
				icon           *ui.SVG
			}{
				{"Thumbs up", "You agree!", outlined.ThumbUp()},
				{"Thumbs down", "You disagree!", outlined.ThumbDown()},
			} {
				if control.Button(child.Key(item.label), "", control.ButtonProps{Label: item.label, Icon: item.icon, Variant: control.Secondary, Size: control.IconExtraSmall}).Clicked() {
					bubbleRecipeToast(queue, item.message, "")()
				}
			}
		}).Background(theme.TokensOf(c).Background)
}
