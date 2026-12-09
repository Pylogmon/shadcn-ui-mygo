package gallery

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/pylogmon/shadcn-ui-mygo/internal/tooltip"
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
	feedback    *ui.Signal[string]
	patternTips desktop.TooltipGroup
	tipMount    uint64
}

func (p *messageCompositionPreviewState) view(host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(host, native, messageRecipeKey, "Message compositions", "Message configuration", "", messageRecipes, func() {
		width, gap, padding := float32(384), float32(32), float32(48)
		if strings.HasPrefix(signalField(&p.recipe).Peek(), "create-") {
			width, gap, padding = 448, 40, 0
		}
		switch signalField(&p.recipe).Peek() {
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
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(width), s.AlignSelf(s.Center), s.Gap(gap), s.Padding(padding, 0, padding, 0)).
			Children(func() { p.draw(host) })
	}, messagePatternTipKeys[:]...)
}

func messageRecipeAvatar(bitmap *ui.Bitmap, label, fallback string) func() {
	return func() {
		props := display.AvatarProps{Size: 32, Label: label, Fallback: fallback}
		if bitmap != nil {
			props.Image = bitmap
		}
		display.Avatar(props)
	}
}

func messageRecipeText(text string) func() {
	return func() { conversation.MessageMetadataText(text) }
}

// The message sets the side for every nested face, including a BubbleGroup.
func messageRecipeBubble(text string, variant conversation.BubbleVariant) func() {
	return func() { bubbleRecipeText(text, variant, conversation.Start) }
}

func messageRecipeRow(text string, alignment conversation.Alignment, variant conversation.BubbleVariant, avatar, footer func()) {
	conversation.MessageWith(conversation.MessageProps{Align: alignment, Ghost: variant == conversation.Ghost}, conversation.MessageSlots{
		Avatar: avatar, Content: messageRecipeBubble(text, variant), Footer: footer,
	})
}

const (
	messageRegistryChecked  = "I checked the registry addresses."
	messageRegistryLocation = "The component and example JSON now live under the UI registry."
	messageMarkdownReply    = "Here's how to render markdown in a message:\n\n1. Render assistant text through **Markdown**.\n2. Keep user messages as plain text.\n3. Use a `ghost` bubble so the response is unframed.\n"
	messagePatternReply     = "Install Dialog, then open it from the gear button in `site-header.tsx`.\n\n```bash\nnpx shadcn@latest add dialog\n```\n\nWrap the button in a `DialogTrigger` and put the settings form in `DialogContent`. Focus moves into the dialog when it opens, and **Esc** closes it."
)

func (p *messageCompositionPreviewState) draw(host *desktop.Host) {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Peek() {
	case "demo":
		me := messageRecipeAvatar(messageAvatarMe(), "@me", "ME")
		rabbit := messageRecipeAvatar(messageAvatarRabbit(), "@rabbit", "R")
		messageRecipeRow("Deploying to prod real quick.", conversation.End, conversation.Primary, me, nil)
		messageRecipeRow("It's 4:55 PM. On a Friday.", conversation.Start, conversation.Muted, rabbit, nil)
		messageRecipeRow("It's a one-line change.", conversation.End, conversation.Primary, me, messageRecipeText("Delivered"))
		conversation.MessageWith(conversation.MessageProps{}, conversation.MessageSlots{
			Avatar: rabbit, Content: func() {
				conversation.BubbleGroup(func() {
					bubbleRecipeText("It's always a one-line change 😭.", conversation.Muted, conversation.Start)
					bubbleRecipePassive("Alright, let me take a look.", conversation.Muted, conversation.Start,
						conversation.BubbleReactionsProps{Label: "Reactions: thumbs up"}, "👍")
				})
			},
		})
		conversation.MarkerWith(conversation.MarkerProps{Status: true, Label: "Oliver is typing..."}, func() {
			conversation.MarkerContent(func() {
				child := ui.Current()
				ui.Row().Style(s.MinWidth(0)).Direction(ui.LeftToRight).Children(func() {
					font := &ui.Font{Family: ui.Untrack(child.Theme).Font, Size: 14, Weight: 500}
					conversation.MarkerText("Oliver", conversation.MarkerTextProps{Shimmer: true, MeasureFont: font}).Style(s.FontWeight(500))
					conversation.MarkerText(" is typing...", conversation.MarkerTextProps{Shimmer: true})
				})
			})
		})
	case "usage":
		messageRecipeRow("How can I help you today?", conversation.Start, conversation.Primary, messageRecipeAvatar(cardMeetingImages[0], "@shadcn", "CN"), nil)
	case "avatar":
		avatar := messageRecipeAvatar(messageAvatarBuild(), "@avatar", "R")
		messageRecipeRow("The build failed during dependency installation.", conversation.Start, conversation.Muted, avatar, nil)
		messageRecipeRow("Can you share the exact error?", conversation.End, conversation.Primary, messageRecipeAvatar(messageAvatarMe(), "@avatar", "R"), nil)
		conversation.MessageWith(conversation.MessageProps{}, conversation.MessageSlots{
			Avatar: avatar, Content: func() {
				conversation.BubbleGroup(func() {
					bubbleRecipeText("Here's the error from the logs", conversation.Muted, conversation.Start)
					bubbleRecipeText("Something went wrong with the build. The libraries are not installed correctly. Try running the build again.", conversation.Muted, conversation.Start)
				})
			},
		})
	case "group":
		messageRecipeGroup(conversation.Start, messageRecipeAvatar(messageAvatarRabbit(), "@avatar", "CN"))
	case "header-footer":
		conversation.MessageWith(conversation.MessageProps{Sender: "Olivia"}, conversation.MessageSlots{
			Content: messageRecipeBubble("I already checked the logs.", conversation.Muted),
		})
		messageRecipeRow("Send the report to the team. Ping @shadcn if you need help.", conversation.End, conversation.Primary, nil, func() {
			ui.RichText(func() {
				conversation.MessageMetadataText("Read ")
				conversation.MessageMetadataText("Yesterday").Style(s.FontWeight(400))
			})
		})
	case "actions":
		messageRecipeActions(false)
	case "attachment", "create-attachment":
		messageRecipeAttachment()
	case "action-label":
		conversation.MessageFooter(func() {
			control.Button("", control.ButtonProps{Variant: control.Ghost, Size: control.Icon, Label: "Copy", Icon: outlined.ContentCopy()})
		})
	case "status":
		messageRecipeChecking()
	case "markdown":
		messageRecipeRow("How do I render markdown in a message?", conversation.End, conversation.Primary, nil, nil)
		conversation.MessageWith(conversation.MessageProps{Ghost: true}, conversation.MessageSlots{Content: func() {
			bubbleRecipeMarkdown(messageMarkdownReply, conversation.Ghost, conversation.Start)
		}})
	case "pattern":
		p.pattern(host)
	default:
		messageRecipeCreate(signalField(&p.recipe).Get())
	}
}

func messageRecipeGroup(alignment conversation.Alignment, avatar func()) {
	var spacer func()
	if avatar != nil {
		spacer = func() {}
	}
	conversation.MessageGroup(func() {
		messageRecipeRow(messageRegistryChecked, alignment, conversation.Muted, spacer, nil)
		messageRecipeRow(messageRegistryLocation, alignment, conversation.Muted, avatar, nil)
	})
}

func messageRecipeChecking() {
	conversation.MessageWith(conversation.MessageProps{}, conversation.MessageSlots{Children: func() {
		markerRecipeSpinner("Checking the logs...", conversation.MarkerProps{})
	}})
}

func messageRecipeAction(label string, icon *ui.SVG, size control.Size, variant control.Variant) ui.Element {

	return control.Button("", control.ButtonProps{Label: label, Variant: variant, Size: size, Icon: icon}).Key(label).Tooltip(label)
}

func (p *messageCompositionPreviewState) pattern(host *desktop.Host) {
	copyReady := ui.NewSignal(false)
	conversation.MessageWith(conversation.MessageProps{Align: conversation.End, HasFooter: true}, conversation.MessageSlots{Children: func() {
		conversation.MessageContent(func() {
			bubbleRecipeText("How do I add a settings dialog? It should open from the gear icon in the header.", conversation.Muted, conversation.End)
			conversation.MessageFooter(func() {
				p.patternButton(host, messagePatternTipKeys[0], "Copy", outlined.ContentCopy())
				p.patternButton(host, messagePatternTipKeys[1], "Edit", outlined.Edit())
			})
		}).Style(s.Gap(8))
	}})
	conversation.MessageWith(conversation.MessageProps{Ghost: true, HasFooter: true}, conversation.MessageSlots{Children: func() {
		conversation.MessageContent(func() {
			markdown.View(messagePatternReply, nil)
			conversation.MessageFooter(func() {
				footer := ui.Current()
				label := func() string {
					if copyReady.Get() {
						return "Copied"
					}
					return "Copy"
				}
				copyIcon, copiedIcon := outlined.ContentCopy(), outlined.Check()
				icon := func() *ui.SVG {
					if copyReady.Get() {
						return copiedIcon
					}
					return copyIcon
				}
				var attempt uint64
				var reset func()
				alive := true
				ui.OnCleanup(func() {
					alive = false
					if reset != nil {
						reset()
					}
				})
				p.patternAction(host, messagePatternTipKeys[2], label, icon).OnClick(func() {
					attempt++
					current := attempt
					footer.WriteClipboardThen(messagePatternReply, func(err error) {
						if err != nil || !alive || current != attempt {
							return
						}
						if reset != nil {
							reset()
						}
						copyReady.Set(true)
						reset = footer.After(2*time.Second, func() { reset = nil; copyReady.Set(false) })
					})
				})
				p.patternVote(host, messagePatternTipKeys[3], "Good response", "like")
				p.patternVote(host, messagePatternTipKeys[4], "Bad response", "dislike")
				p.patternButton(host, messagePatternTipKeys[5], "Retry", outlined.Refresh())
			})
		}).Style(s.Gap(8))
	}})
}

func (p *messageCompositionPreviewState) patternButton(host *desktop.Host, suffix, label string, icon *ui.SVG) ui.Element {
	return p.patternAction(host, suffix, func() string { return label }, func() *ui.SVG { return icon })
}

func (p *messageCompositionPreviewState) patternAction(host *desktop.Host, suffix string, label func() string, icon func() *ui.SVG) ui.Element {
	button := control.Button("", control.ButtonProps{Variant: control.Ghost, Size: control.IconSmall, IconSource: icon}).Key(suffix).Label(label)
	if host == nil && desktop.HostOf() == nil {
		tooltip.InWindowSource(button, label, nil, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6}, nil)
		return button
	}
	p.tipMount++
	key := messageRecipeKey + suffix + "-" + strconv.FormatUint(p.tipMount, 10)
	props := desktop.TooltipProps{Group: &p.patternTips, DescriptionSource: label}
	draw := desktop.TooltipWith
	if p.native {
		draw = desktop.NativeTooltipWith
	}
	if err := draw(host, key, button, props, func() { ui.Text(label) }); err != nil {
		p.popupError = err.Error()
	}
	return button
}

func (p *messageCompositionPreviewState) patternVote(host *desktop.Host, suffix, label, vote string) {
	feedback := signalField(&p.feedback)
	selected := func() bool { return feedback.Get() == vote }
	unfilled, filled := outlined.ThumbUp(), outlined.ThumbUp(toggleIconFill(true))
	if vote == "dislike" {
		unfilled, filled = outlined.ThumbDown(), outlined.ThumbDown(toggleIconFill(true))
	}
	icon := func() *ui.SVG {
		if selected() {
			return filled
		}
		return unfilled
	}
	p.patternAction(host, suffix, func() string { return label }, icon).Role(ui.RoleToggleButton).Checked(selected).OnClick(func() {
		feedback.Update(func(current string) string {
			if current == vote {
				return ""
			}
			return vote
		})
	})
}
