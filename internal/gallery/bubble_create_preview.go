package gallery

import (
	s "github.com/egoist/mygo/style"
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

func (p *bubbleCompositionPreviewState) drawCreate(draft *bubbleRecipeDraft, queue *overlay.ToasterState) {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Get() {
	case "create-sizes":
		bubbleRecipeText("This is a one line bubble.", conversation.Primary, conversation.Start)
		bubbleRecipeText("This bubble has multiple lines. It should wrap to the next line and you should see a different radius on the corners.", conversation.Primary, conversation.Start)
		conversation.Bubble(conversation.BubbleProps{}, func() {
			ui.Text("This bubble has multiple lines.")
			ui.Text("It should wrap to the next line and you should see a different radius on the corners.")
			ui.Text("Here is some more text to see how it wraps.")
		})
	case "create-variants":
		bubbleRecipeText("Default bubbles use the primary color for the active user side of a chat.", conversation.Primary, conversation.Start)
		bubbleRecipeText("Secondary bubbles are the standard neutral surface for assistant and conversation content.", conversation.Secondary, conversation.Start)
		bubbleRecipeText("Muted bubbles lower the emphasis for quiet system notes or for displaying supporting content.", conversation.Muted, conversation.Start)
		bubbleRecipeText("Tinted bubbles use a softer primary tint when primary fill is too strong.", conversation.Tinted, conversation.End)
		bubbleRecipeText("Outline bubbles can be used to frame message content and give it a border.", conversation.Outline, conversation.Start)
		bubbleRecipeText("Destructive bubbles flag errors or failed actions in a conversation.", conversation.Destructive, conversation.Start)
		bubbleRecipeText(bubbleCreateGhost, conversation.Ghost, conversation.Start)
	case "create-alignment":
		bubbleRecipeText("This bubble is aligned to the start.", conversation.Muted, conversation.Start)
		bubbleRecipeText("This bubble is aligned to the end.", conversation.Primary, conversation.End)
		bubbleRecipeText("This multiline bubble is aligned to the start. The corners should adjust when the text wraps to show the grouped side of the conversation.", conversation.Muted, conversation.Start)
		bubbleRecipeText("This multiline bubble is aligned to the end. It should sit on the opposite side with the matching corner radius for wrapped text.", conversation.Primary, conversation.End)
	case "create-group":
		conversation.BubbleGroup(func() {
			bubbleRecipeText("I finished the audit pass.", conversation.Secondary, conversation.Start)
			bubbleRecipeText("The registry output looks clean, but I found one stale route.", conversation.Secondary, conversation.Start)
			bubbleRecipeText("Want me to remove it now?", conversation.Secondary, conversation.Start)
		})
		conversation.BubbleGroup(func() {
			bubbleRecipeText("Yes, clean that up.", conversation.Tinted, conversation.End)
			bubbleRecipeText("Then rerun the registry build.", conversation.Tinted, conversation.End)
		})
	case "create-collapsible":
		bubbleRecipeDisclosure(draft)
		bubbleRecipeText(bubbleCreateCollapseGhost, conversation.Ghost, conversation.Start)
	case "create-buttons":
		bubbleRecipeCreateButtons(queue)
	case "create-placement":
		bubbleRecipeCreatePlacement()
	case "create-reaction-buttons":
		bubbleRecipeCreateReactionButtons(queue)
	}
}

func bubbleRecipeCreateButtons(queue *overlay.ToasterState) {
	const linkText = "This bubble is a link."
	conversation.Bubble(conversation.BubbleProps{Trigger: &conversation.BubbleTrigger{
		Kind: conversation.BubbleLink, Label: linkText, URL: "#",
	}}, func() { ui.Text(linkText) })
	bubbleRecipeButton("This one is a button you can click.", conversation.Secondary, conversation.Start, nil)
	bubbleRecipeButton("You can also do tinted buttons. Even ones that are multilines.", conversation.Muted, conversation.Start, nil)
	conversation.Marker("Chat Suggestions", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
	bubbleRecipeText("How can I help you today?", conversation.Primary, conversation.Start)
	conversation.BubbleGroup(func() {
		for _, reply := range []struct{ title, message string }{
			{"I need help with my account.", "I need help with my account."},
			{"I forgot my password.", "I forgot my password."},
			{"I have another question. I'd like to talk to a human. Can you help me?", "I have another question."},
		} {
			props := conversation.BubbleProps{Variant: conversation.Outline, Align: conversation.End,
				Trigger: &conversation.BubbleTrigger{Kind: conversation.BubbleButton, Label: reply.title, OnActivate: bubbleRecipeToast(queue, reply.message, "")}}
			conversation.BubbleWith(props, conversation.BubbleSlots{Content: func(face conversation.BubbleContentProps) {
				element := conversation.BubbleContent(face, func() { ui.Text(reply.title) }).Style(s.BorderStyle(s.Dashed))
				if !element.FocusVisible() {
					element.Style(s.BorderColor(theme.TokensOf().Primary))
				}
			}}).Key(reply.title)
		}
	})
}

func bubbleRecipeCreatePlacement() {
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
		conversation.Marker(section.title, conversation.MarkerProps{Variant: conversation.MarkerSeparator})
		for _, row := range section.rows {
			bubbleRecipePassive(row.text, row.variant, row.align, conversation.BubbleReactionsProps{Label: row.label, Side: row.side, Align: row.edge}, row.glyphs...)
		}
	}
}

func bubbleRecipeCreateReactionButtons(queue *overlay.ToasterState) {
	const message = "This is a one line message."
	bubbleRecipeReactionControls(message, conversation.Primary, conversation.Start, conversation.BubbleReactionsProps{}, func() {
		control.Button("Button", control.ButtonProps{Size: control.ExtraSmall, Variant: control.Outline}).OnClick(func() {
			bubbleRecipeToast(queue, "You clicked the button in the bubble reaction", "")()
		})
	})
	bubbleRecipeReactionControls(message, conversation.Primary, conversation.End,
		conversation.BubbleReactionsProps{Align: conversation.BubbleReactionStart}, func() {
			button := control.Button("", control.ButtonProps{Label: "Confetti", Variant: control.Ghost, Size: control.IconExtraSmall})
			button.Children(func() { ui.Text("🎉").AccessHidden(true) })
			button.OnClick(func() {
				bubbleRecipeToast(queue, "Confetti!", "")()
			})
		})
	bubbleRecipeReactionControls("We are going to the movies first then dinner. Are you in?", conversation.Tinted, conversation.Start,
		conversation.BubbleReactionsProps{}, func() {

			for _, item := range []struct {
				label, message string
				icon           *ui.SVG
			}{
				{"Thumbs up", "You agree!", outlined.ThumbUp()},
				{"Thumbs down", "You disagree!", outlined.ThumbDown()},
			} {
				control.Button("", control.ButtonProps{Label: item.label, Icon: item.icon, Variant: control.Secondary, Size: control.IconExtraSmall}).Key(item.label).OnClick(func() {
					bubbleRecipeToast(queue, item.message, "")()
				})
			}
		}).Style(s.Background(theme.TokensOf().Background))
}
