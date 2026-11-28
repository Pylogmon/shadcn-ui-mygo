package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func messageRecipeCreate(c *ui.Context, recipe string) {
	switch recipe {
	case "create-default":
		messageRecipeRow(c, "Deploying to prod real quick.", conversation.End, conversation.Primary, nil, nil)
		messageRecipeRow(c, "It's 4:55 PM. On a Friday.", conversation.Start, conversation.Muted, nil, nil)
		messageRecipeRow(c, "It's a one-line change.", conversation.End, conversation.Primary, nil, nil)
		conversation.MessageWith(c, conversation.MessageProps{}, conversation.MessageSlots{Content: func(child *ui.Context) {
			conversation.BubbleGroup(child, func() {
				bubbleRecipeText(child, "It's always a one-line change 😭. Make sure to run the tests this time.", conversation.Muted, conversation.Start)
				bubbleRecipeText(child, "Alright, go for it.", conversation.Muted, conversation.Start)
			})
		}})
	case "create-avatar":
		messageRecipeCreateAvatars(c)
	case "create-group":
		messageRecipeGroup(c, conversation.Start, nil)
		messageRecipeGroup(c, conversation.End, nil)
		avatar := messageRecipeAvatar(messageAvatarVercel(), "@shadcn", "CN")
		messageRecipeGroup(c, conversation.End, avatar)
		messageRecipeGroup(c, conversation.Start, avatar)
	case "create-group-chat":
		messageRecipeCreateChat(c)
	case "create-header-footer":
		messageRecipeCreateMetadata(c)
	case "create-actions":
		messageRecipeActions(c, true)
	case "create-attachment-group":
		messageRecipeAttachments(c)
	}
}

func messageRecipeCreateAvatars(c *ui.Context) {
	const problem = "Something went wrong. Any idea?"
	const result = "I checked the latest deployment and found the build failed during dependency installation."
	rabbit := messageRecipeAvatar(cardMeetingImages[2], "@evilrabbit", "ER")
	messageRecipeRow(c, problem, conversation.Start, conversation.Muted, messageRecipeAvatar(statusGrayAvatars[0], "@shadcn", "CN"), nil)
	messageRecipeRow(c, result, conversation.Start, conversation.Muted, rabbit, nil)
	messageRecipeRow(c, problem, conversation.End, conversation.Muted, rabbit, nil)
	conversation.MessageWith(c, conversation.MessageProps{}, conversation.MessageSlots{
		Avatar: messageRecipeAvatar(messageAvatarVercel(), "@shadcn", "CN"),
		Content: func(child *ui.Context) {
			conversation.Bubble(child, conversation.BubbleProps{Variant: conversation.Muted}, func() {
				ui.Column(child).MinWidth(0).Gap(8).Children(func() {
					ui.Text(child, result)
					ui.Text(child, "Can you share the exact error message from the logs?")
				})
			})
		},
	})
	messageRecipeRow(c, problem, conversation.Start, conversation.Destructive, messageRecipeAvatar(nil, "", "CN"), nil)
}

func messageRecipeCreateChat(c *ui.Context) {
	messageRecipeRow(c, "Why is the dashboard showing zero users", conversation.End, conversation.Tinted, nil, nil)
	conversation.MessageGroup(c, func(child *ui.Context) {
		messageRecipeRow(child, "Define \"zero.\"", conversation.Start, conversation.Muted, func(*ui.Context) {}, nil)
		messageRecipeRow(child, "What do you mean?", conversation.Start, conversation.Muted, messageRecipeAvatar(cardMeetingImages[2], "@evilrabbit", "ER"), nil)
	})
	conversation.MessageWith(c, conversation.MessageProps{Align: conversation.End}, conversation.MessageSlots{Content: func(child *ui.Context) {
		conversation.Bubble(child, conversation.BubbleProps{Variant: conversation.Tinted}, func() {
			ui.RichText(child).Children(func() {
				ui.Text(child, "@eve").FontWeight(500)
				ui.Text(child, " can you check?")
			})
		})
	}})
	messageRecipeChecking(c)
	const logs = "I found the following error in the logs:\n\n- Error: No users found\n- Stack trace:\n  - at src/users/services/user-service.ts:123\n  - at src/users/services/get-user.ts:230\n\nCan you check if the users are being created?"
	conversation.MessageWith(c, conversation.MessageProps{Sender: "Eve", Ghost: true}, conversation.MessageSlots{
		Content: messageRecipeBubble(logs, conversation.Ghost),
	})
}

type messageMetadataAction struct {
	text    string
	variant control.Variant
}

func messageRecipeMetadataFooter(text string, actions ...messageMetadataAction) func(*ui.Context) {
	return func(c *ui.Context) {
		ui.Row(c).MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, text)
			for _, action := range actions {
				props := control.ButtonProps{Size: control.ExtraSmall, Variant: action.variant}
				if action.variant == control.Soft {
					danger := theme.TokensOf(c).Destructive
					props.Color = &danger
				}
				control.Button(c.Key(action.text), action.text, props)
			}
		})
	}
}

func messageRecipeCreateMetadata(c *ui.Context) {
	conversation.MessageWith(c, conversation.MessageProps{Align: conversation.End, Sender: "You"}, conversation.MessageSlots{
		Content: messageRecipeBubble("Can we keep this style quiet and send the update today?", conversation.Primary),
		Footer:  messageRecipeMetadataFooter("Delivered", messageMetadataAction{"Undo", control.Ghost}),
	})
	conversation.MessageWith(c, conversation.MessageProps{Sender: "Olivia"}, conversation.MessageSlots{
		Header: func(child *ui.Context) {
			ui.Row(child).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(child, "Olivia")
				ui.Text(child, "1m ago").FontWeight(400)
			})
		},
		Content: func(child *ui.Context) {
			bubbleRecipeReactionControls(child, "I checked the logs. The retry finished and the missing invoices are included now.", conversation.Muted, conversation.Start,
				conversation.BubbleReactionsProps{}, func(reactions *ui.Context) {
					control.Button(reactions, "Thanks", control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall})
				})
		},
		Footer: messageRecipeMetadataFooter("From Support queue", messageMetadataAction{"Copy", control.Ghost}),
	})
	conversation.MessageWith(c, conversation.MessageProps{Align: conversation.End, Sender: "Marina"}, conversation.MessageSlots{
		Content: messageRecipeBubble("I drafted the reply with the exact filter path and a link to the export history.", conversation.Outline),
		Footer:  messageRecipeMetadataFooter("Draft ready", messageMetadataAction{"Review", control.Outline}, messageMetadataAction{"Send", control.Default}),
	})
	conversation.MessageWith(c, conversation.MessageProps{Ghost: true, Sender: "Assistant note"}, conversation.MessageSlots{
		Content: messageRecipeBubble("Ghost messages keep long-form assistant notes aligned with the surrounding text instead of adding a frame.", conversation.Ghost),
		Footer:  messageRecipeMetadataFooter("Internal only", messageMetadataAction{"Pin", control.Ghost}),
	})
	conversation.MessageWith(c, conversation.MessageProps{Align: conversation.End, Sender: "Automation warning"}, conversation.MessageSlots{
		Content: messageRecipeBubble("The old export link expires in 10 minutes. Regenerate before sending this transcript externally.", conversation.Destructive),
		Footer:  messageRecipeMetadataFooter("Needs action", messageMetadataAction{"Regenerate", control.Soft}),
	})
}

func messageRecipeActions(c *ui.Context, create bool) {
	response := "The install failure is coming from the workspace package."
	retry := "Okay drop me a link. Taking a look..."
	like, dislike := "Like", "Dislike"
	var avatar func(*ui.Context)
	if create {
		messageRecipeRow(c, "What is the status of the deployment?", conversation.End, conversation.Primary, nil, func(child *ui.Context) {
			messageRecipeAction(child, "Copy", outlined.ContentCopy(), control.Icon, control.Ghost)
			messageRecipeAction(child, "Retry", outlined.Refresh(), control.Icon, control.Ghost)
		})
		response = "The install failure is coming from the workspace package. I can open the exact log line or retry the deployment."
		retry = "Okay drop me a link. I'll check it out."
		like, dislike = "Like: thumbs up", "Like: thumbs down"
		avatar = messageRecipeAvatar(cardMeetingImages[2], "@evilrabbit", "ER")
	}
	messageRecipeRow(c, response, conversation.Start, conversation.Muted, avatar, func(child *ui.Context) {
		messageRecipeAction(child, "Copy", outlined.ContentCopy(), control.Icon, control.Ghost)
		messageRecipeAction(child, like, outlined.ThumbUp(), control.Icon, control.Ghost)
		messageRecipeAction(child, dislike, outlined.ThumbDown(), control.Icon, control.Ghost)
	})
	messageRecipeRow(c, retry, conversation.End, conversation.Primary, nil, func(child *ui.Context) {
		ui.Row(child).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(child, "Failed to send").FontWeight(400).TextColor(theme.TokensOf(child).Destructive)
			if create {
				control.Button(child, "Retry", control.ButtonProps{Variant: control.Secondary, Size: control.ExtraSmall})
			} else {
				messageRecipeAction(child, "Retry", outlined.Refresh(), control.IconExtraSmall, control.Ghost)
			}
		})
	})
}

func messageRecipePhoto(c *ui.Context, photo attachmentSourcePhoto) ui.Element {
	return conversation.AttachmentWith(c, conversation.AttachmentProps{ID: photo.name, Orientation: ui.Vertical}, func(part *conversation.AttachmentParts) {
		part.Media(conversation.AttachmentImageMedia, func(child *ui.Context) {
			ui.Image(child, photo.bitmap()).Fill().Fit(ui.Cover).Label(photo.alt).IgnoreInput(true)
		})
	}).Root
}

func messageRecipeFile(c *ui.Context, name, description, label string, icon *ui.SVG) ui.Element {
	return conversation.AttachmentWith(c, conversation.AttachmentProps{ID: name, Name: name}, func(part *conversation.AttachmentParts) {
		part.Media(conversation.AttachmentIconMedia, func(child *ui.Context) {
			ui.Icon(child, icon).Size(16, 16).AccessHidden(true).IgnoreInput(true)
		})
		part.Content(func(*ui.Context) {
			part.Title(name)
			part.Description(description)
		})
		part.Actions(func(child *ui.Context) {
			control.Button(child, "", control.ButtonProps{Label: label, Variant: control.Secondary, Size: control.IconSmall, Icon: outlined.Download()}).Tooltip("Download")
		})
	}).Root
}

func messageRecipeAttachment(c *ui.Context) {
	conversation.MessageWith(c, conversation.MessageProps{Align: conversation.End}, conversation.MessageSlots{Content: func(child *ui.Context) {
		conversation.MessageSlot(child, messageRecipePhoto(child, attachmentSourcePhotos[0]))
		bubbleRecipeText(child, "Here's the image. Can you add it to the PDF? Use it for the cover page.", conversation.Primary, conversation.Start)
	}})
	conversation.MessageWith(c, conversation.MessageProps{}, conversation.MessageSlots{Content: func(child *ui.Context) {
		bubbleRecipeText(child, "Done. Here's the PDF with the image added as the cover page.", conversation.Muted, conversation.Start)
		messageRecipeFile(child, "sales-dashboard.pdf", "PDF · 2.4 MB", "Download", outlined.Description())
	}})
	messageRecipeRow(c, "Thanks. Looks good.", conversation.End, conversation.Primary, nil, nil)
}

func messageRecipeAttachments(c *ui.Context) {
	conversation.MessageWith(c, conversation.MessageProps{Align: conversation.End}, conversation.MessageSlots{Content: func(child *ui.Context) {
		strip := conversation.AttachmentGroupWith(child, conversation.AttachmentGroupProps{Label: "Brand photos"}, func(group *ui.Context) {
			for _, photo := range attachmentSourcePhotos[:3] {
				messageRecipePhoto(group, photo)
			}
		}).WidthPercent(80)
		conversation.MessageSlot(child, strip)
		bubbleRecipeText(child, "Here are the brand photos. Can you add them to the deck?", conversation.Primary, conversation.Start)
	}})
	conversation.MessageWith(c, conversation.MessageProps{}, conversation.MessageSlots{Content: func(child *ui.Context) {
		bubbleRecipeText(child, "Done. Here's the draft deck and the exported assets.", conversation.Muted, conversation.Start)
		conversation.AttachmentGroupWith(child, conversation.AttachmentGroupProps{Label: "Draft deck and exported assets"}, func(group *ui.Context) {
			messageRecipeFile(group, "brand-deck.pdf", "PDF · 3.1 MB", "Download brand-deck.pdf", outlined.Description()).Width(256)
			messageRecipeFile(group, "brand-deck.key", "Keynote · 9 MB", "Download brand-deck.key", outlined.Slideshow()).Width(256)
			messageRecipeFile(group, "brand-assets.zip", "ZIP · 4.2 MB", "Download brand-assets.zip", outlined.FolderZip()).Width(256)
		}).FillWidth()
	}})
}
