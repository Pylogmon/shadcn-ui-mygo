package gallery

import (
	_ "embed"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
)

//go:embed message-assets/02.png
var messageAvatar02 []byte

//go:embed message-assets/03.png
var messageAvatar03 []byte

//go:embed message-assets/10.png
var messageAvatar10 []byte

//go:embed message-assets/shadcn.png
var messageAvatarGenerated []byte

var (
	messageAvatarRabbit = sync.OnceValue(func() *ui.Bitmap { return cardDecodeBitmap(messageAvatar02) })
	messageAvatarBuild  = sync.OnceValue(func() *ui.Bitmap { return cardDecodeBitmap(messageAvatar03) })
	messageAvatarMe     = sync.OnceValue(func() *ui.Bitmap { return cardDecodeBitmap(messageAvatar10) })
	messageAvatarVercel = sync.OnceValue(func() *ui.Bitmap { return cardDecodeBitmap(messageAvatarGenerated) })
)

const messageRecipeKey = "source-message"

var messageRecipes = []control.Option{
	{Value: "demo", Label: "Message demo (docs)"},
	{Value: "usage", Label: "Message usage (docs)"},
	{Value: "avatar", Label: "Message Avatar (docs)"},
	{Value: "group", Label: "Message Group (docs)"},
	{Value: "header-footer", Label: "Message Header and Footer (docs)"},
	{Value: "actions", Label: "Message Actions (docs)"},
	{Value: "attachment", Label: "Message Attachment (docs)"},
	{Value: "action-label", Label: "Message action labels (docs)"},
	{Value: "status", Label: "Message status updates (docs)"},
	{Value: "markdown", Label: "Message Markdown"},
	{Value: "pattern", Label: "Message Pattern"},
	{Value: "create-default", Label: "Message (Create)"},
	{Value: "create-avatar", Label: "Message Avatar (Create)"},
	{Value: "create-group", Label: "Message Group (Create)"},
	{Value: "create-group-chat", Label: "Message Group Chat (Create)"},
	{Value: "create-header-footer", Label: "Message Header and Footer (Create)"},
	{Value: "create-actions", Label: "Message Actions (Create)"},
	{Value: "create-attachment", Label: "Message Attachment (Create)"},
	{Value: "create-attachment-group", Label: "Message Attachment Group (Create)"},
}

var messagePatternTipKeys = [...]string{"-user-copy", "-edit", "-copy", "-good", "-bad", "-retry"}

type messageCompositionPreviewState struct {
	sourceRecipePicker
	copyAttempt uint64
	copyReady   bool
	copiedUntil time.Time
	feedback    string
	patternTips desktop.TooltipGroup
}

func (p *messageCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, host, native, messageRecipeKey, "Message compositions", "Message configuration", "", messageRecipes, func(child *ui.Context) {
		width, gap, padding := float32(384), float32(32), float32(48)
		if strings.HasPrefix(p.recipe, "create-") {
			width, gap, padding = 448, 40, 0
		}
		switch p.recipe {
		case "demo", "avatar":
			gap = 24
		case "usage", "action-label", "status":
			padding = 0
		case "pattern":
			width, padding = 448, 24
		case "create-header-footer":
			gap = 48
		case "create-attachment", "create-attachment-group":
			width, gap = 384, 32
		}
		ui.Column(child).FillWidth().MinWidth(0).MaxWidth(width).AlignSelf(ui.Center).Gap(gap).PaddingY(padding).
			Children(func() { p.draw(child, host) })
	}, messagePatternTipKeys[:]...)
}

func messageRecipeAvatar(bitmap *ui.Bitmap, label, fallback string) func(*ui.Context) {
	return func(c *ui.Context) {
		props := display.AvatarProps{Size: 32, Label: label, Fallback: fallback}
		if bitmap != nil {
			props.Image = bitmap
		}
		display.Avatar(c, props)
	}
}

func messageRecipeText(text string) func(*ui.Context) {
	return func(c *ui.Context) { conversation.MessageMetadataText(c, text) }
}

// The message sets the side for every nested face, including a BubbleGroup.
func messageRecipeBubble(text string, variant conversation.BubbleVariant) func(*ui.Context) {
	return func(c *ui.Context) { bubbleRecipeText(c, text, variant, conversation.Start) }
}

func messageRecipeRow(c *ui.Context, text string, alignment conversation.Alignment, variant conversation.BubbleVariant, avatar, footer func(*ui.Context)) {
	conversation.MessageWith(c, conversation.MessageProps{Align: alignment, Ghost: variant == conversation.Ghost}, conversation.MessageSlots{
		Avatar: avatar, Content: messageRecipeBubble(text, variant), Footer: footer,
	})
}

const (
	messageRegistryChecked  = "I checked the registry addresses."
	messageRegistryLocation = "The component and example JSON now live under the UI registry."
	messageMarkdownReply    = "Here's how to render markdown in a message:\n\n1. Render assistant text through **Markdown**.\n2. Keep user messages as plain text.\n3. Use a `ghost` bubble so the response is unframed.\n"
	messagePatternReply     = "Install Dialog, then open it from the gear button in `site-header.tsx`.\n\n```bash\nnpx shadcn@latest add dialog\n```\n\nWrap the button in a `DialogTrigger` and put the settings form in `DialogContent`. Focus moves into the dialog when it opens, and **Esc** closes it."
)

func (p *messageCompositionPreviewState) draw(c *ui.Context, host *desktop.Host) {
	switch p.recipe {
	case "demo":
		me := messageRecipeAvatar(messageAvatarMe(), "@me", "ME")
		rabbit := messageRecipeAvatar(messageAvatarRabbit(), "@rabbit", "R")
		messageRecipeRow(c, "Deploying to prod real quick.", conversation.End, conversation.Primary, me, nil)
		messageRecipeRow(c, "It's 4:55 PM. On a Friday.", conversation.Start, conversation.Muted, rabbit, nil)
		messageRecipeRow(c, "It's a one-line change.", conversation.End, conversation.Primary, me, messageRecipeText("Delivered"))
		conversation.MessageWith(c, conversation.MessageProps{}, conversation.MessageSlots{
			Avatar: rabbit, Content: func(child *ui.Context) {
				conversation.BubbleGroup(child, func() {
					bubbleRecipeText(child, "It's always a one-line change 😭.", conversation.Muted, conversation.Start)
					bubbleRecipePassive(child, "Alright, let me take a look.", conversation.Muted, conversation.Start,
						conversation.BubbleReactionsProps{Label: "Reactions: thumbs up"}, "👍")
				})
			},
		})
		conversation.MarkerWith(c, conversation.MarkerProps{Status: true, Label: "Oliver is typing..."}, func(current *ui.Context) {
			conversation.MarkerContent(current, func(child *ui.Context) {
				ui.Row(child).MinWidth(0).Direction(ui.LeftToRight).Children(func() {
					font := &ui.Font{Family: child.Theme().Font, Size: 14, Weight: 500, LineHeight: 10.0 / 7}
					conversation.MarkerText(child, "Oliver", conversation.MarkerTextProps{Shimmer: true, MeasureFont: font}).FontWeight(500)
					conversation.MarkerText(child, " is typing...", conversation.MarkerTextProps{Shimmer: true})
				})
			})
		})
	case "usage":
		messageRecipeRow(c, "How can I help you today?", conversation.Start, conversation.Primary, messageRecipeAvatar(cardMeetingImages[0], "@shadcn", "CN"), nil)
	case "avatar":
		avatar := messageRecipeAvatar(messageAvatarBuild(), "@avatar", "R")
		messageRecipeRow(c, "The build failed during dependency installation.", conversation.Start, conversation.Muted, avatar, nil)
		messageRecipeRow(c, "Can you share the exact error?", conversation.End, conversation.Primary, messageRecipeAvatar(messageAvatarMe(), "@avatar", "R"), nil)
		conversation.MessageWith(c, conversation.MessageProps{}, conversation.MessageSlots{
			Avatar: avatar, Content: func(child *ui.Context) {
				conversation.BubbleGroup(child, func() {
					bubbleRecipeText(child, "Here's the error from the logs", conversation.Muted, conversation.Start)
					bubbleRecipeText(child, "Something went wrong with the build. The libraries are not installed correctly. Try running the build again.", conversation.Muted, conversation.Start)
				})
			},
		})
	case "group":
		messageRecipeGroup(c, conversation.Start, messageRecipeAvatar(messageAvatarRabbit(), "@avatar", "CN"))
	case "header-footer":
		conversation.MessageWith(c, conversation.MessageProps{Sender: "Olivia"}, conversation.MessageSlots{
			Content: messageRecipeBubble("I already checked the logs.", conversation.Muted),
		})
		messageRecipeRow(c, "Send the report to the team. Ping @shadcn if you need help.", conversation.End, conversation.Primary, nil, func(child *ui.Context) {
			ui.RichText(child).Children(func() {
				conversation.MessageMetadataText(child, "Read ")
				conversation.MessageMetadataText(child, "Yesterday").FontWeight(400)
			})
		})
	case "actions":
		messageRecipeActions(c, false)
	case "attachment", "create-attachment":
		messageRecipeAttachment(c)
	case "action-label":
		conversation.MessageFooter(c, func(child *ui.Context) {
			control.Button(child, "", control.ButtonProps{Variant: control.Ghost, Size: control.Icon, Label: "Copy", Icon: outlined.ContentCopy()})
		})
	case "status":
		messageRecipeChecking(c)
	case "markdown":
		messageRecipeRow(c, "How do I render markdown in a message?", conversation.End, conversation.Primary, nil, nil)
		conversation.MessageWith(c, conversation.MessageProps{Ghost: true}, conversation.MessageSlots{Content: func(child *ui.Context) {
			bubbleRecipeMarkdown(child, messageMarkdownReply, conversation.Ghost, conversation.Start)
		}})
	case "pattern":
		p.pattern(c, host)
	default:
		messageRecipeCreate(c, p.recipe)
	}
}

func messageRecipeGroup(c *ui.Context, alignment conversation.Alignment, avatar func(*ui.Context)) {
	var spacer func(*ui.Context)
	if avatar != nil {
		spacer = func(*ui.Context) {}
	}
	conversation.MessageGroup(c, func(child *ui.Context) {
		messageRecipeRow(child, messageRegistryChecked, alignment, conversation.Muted, spacer, nil)
		messageRecipeRow(child, messageRegistryLocation, alignment, conversation.Muted, avatar, nil)
	})
}

func messageRecipeChecking(c *ui.Context) {
	conversation.MessageWith(c, conversation.MessageProps{}, conversation.MessageSlots{Children: func(child *ui.Context) {
		markerRecipeSpinner(child, "Checking the logs...", conversation.MarkerProps{})
	}})
}

func messageRecipeAction(c *ui.Context, label string, icon *ui.SVG, size control.Size, variant control.Variant) ui.Element {
	return control.Button(c.Key(label), "", control.ButtonProps{Label: label, Variant: variant, Size: size, Icon: icon}).Tooltip(label)
}

func (p *messageCompositionPreviewState) pattern(c *ui.Context, host *desktop.Host) {
	if p.copyReady {
		p.copyReady = false
		p.copiedUntil = c.Now().Add(2 * time.Second)
	}
	copyLabel, copyIcon := "Copy", outlined.ContentCopy()
	if remaining := p.copiedUntil.Sub(c.Now()); remaining > 0 {
		copyLabel, copyIcon = "Copied", outlined.Check()
		c.After(remaining)
	}
	conversation.MessageWith(c, conversation.MessageProps{Align: conversation.End, HasFooter: true}, conversation.MessageSlots{Children: func(child *ui.Context) {
		conversation.MessageContent(child, func(body *ui.Context) {
			bubbleRecipeText(body, "How do I add a settings dialog? It should open from the gear icon in the header.", conversation.Muted, conversation.End)
			conversation.MessageFooter(body, func(footer *ui.Context) {
				p.patternButton(footer, host, messagePatternTipKeys[0], "Copy", outlined.ContentCopy())
				p.patternButton(footer, host, messagePatternTipKeys[1], "Edit", outlined.Edit())
			})
		}).Gap(8)
	}})
	conversation.MessageWith(c, conversation.MessageProps{Ghost: true, HasFooter: true}, conversation.MessageSlots{Children: func(child *ui.Context) {
		conversation.MessageContent(child, func(body *ui.Context) {
			markdown.View(body, messagePatternReply, nil)
			conversation.MessageFooter(body, func(footer *ui.Context) {
				if p.patternButton(footer, host, messagePatternTipKeys[2], copyLabel, copyIcon).Clicked() {
					p.copyAttempt++
					attempt := p.copyAttempt
					footer.WriteClipboardThen(messagePatternReply, func(err error) {
						if err == nil && p.copyAttempt == attempt {
							p.copyReady = true
						}
					})
				}
				p.patternVote(footer, host, messagePatternTipKeys[3], "Good response", "like")
				p.patternVote(footer, host, messagePatternTipKeys[4], "Bad response", "dislike")
				p.patternButton(footer, host, messagePatternTipKeys[5], "Retry", outlined.Refresh())
			})
		}).Gap(8)
	}})
}

func (p *messageCompositionPreviewState) patternButton(c *ui.Context, host *desktop.Host, suffix, label string, icon *ui.SVG) ui.Element {
	button := control.Button(c.Key(suffix), "", control.ButtonProps{Label: label, Variant: control.Ghost, Size: control.IconSmall, Icon: icon})
	key := messageRecipeKey + suffix
	props := desktop.TooltipProps{Group: &p.patternTips}
	var err error
	if p.native {
		err = desktop.NativeTooltip(c, host, key, button, label, props)
	} else {
		err = desktop.Tooltip(c, host, key, button, label, props)
	}
	if err != nil {
		p.popupError = err.Error()
	}
	return button
}

func (p *messageCompositionPreviewState) patternVote(c *ui.Context, host *desktop.Host, suffix, label, vote string) {
	selected := p.feedback == vote
	icon := outlined.ThumbUp(toggleIconFill(selected))
	if vote == "dislike" {
		icon = outlined.ThumbDown(toggleIconFill(selected))
	}
	button := p.patternButton(c, host, suffix, label, icon).Role(ui.RoleToggleButton).Checked(selected)
	if button.Clicked() {
		p.feedback = vote
		if selected {
			p.feedback = ""
		}
	}
}
