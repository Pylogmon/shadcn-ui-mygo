package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func messageRecipeCreate(recipe string) {
	switch recipe {
	case "create-default":
		messageRecipeRow("Deploying to prod real quick.", conversation.End, conversation.Primary, nil, nil)
		messageRecipeRow("It's 4:55 PM. On a Friday.", conversation.Start, conversation.Muted, nil, nil)
		messageRecipeRow("It's a one-line change.", conversation.End, conversation.Primary, nil, nil)
		conversation.MessageWith(conversation.MessageProps{}, conversation.MessageSlots{Content: func() {
			conversation.BubbleGroup(func() {
				bubbleRecipeText("It's always a one-line change 😭. Make sure to run the tests this time.", conversation.Muted, conversation.Start)
				bubbleRecipeText("Alright, go for it.", conversation.Muted, conversation.Start)
			})
		}})
	case "create-avatar":
		messageRecipeCreateAvatars()
	case "create-group":
		messageRecipeGroup(conversation.Start, nil)
		messageRecipeGroup(conversation.End, nil)
		avatar := messageRecipeAvatar(messageAvatarVercel(), "@shadcn", "CN")
		messageRecipeGroup(conversation.End, avatar)
		messageRecipeGroup(conversation.Start, avatar)
	case "create-group-chat":
		messageRecipeCreateChat()
	case "create-header-footer":
		messageRecipeCreateMetadata()
	case "create-actions":
		messageRecipeActions(true)
	case "create-attachment-group":
		messageRecipeAttachments()
	}
}

func messageRecipeCreateAvatars() {
	const problem = "Something went wrong. Any idea?"
	const result = "I checked the latest deployment and found the build failed during dependency installation."
	rabbit := messageRecipeAvatar(cardMeetingImages[2], "@evilrabbit", "ER")
	messageRecipeRow(problem, conversation.Start, conversation.Muted, messageRecipeAvatar(statusGrayAvatars[0], "@shadcn", "CN"), nil)
	messageRecipeRow(result, conversation.Start, conversation.Muted, rabbit, nil)
	messageRecipeRow(problem, conversation.End, conversation.Muted, rabbit, nil)
	conversation.MessageWith(conversation.MessageProps{}, conversation.MessageSlots{
		Avatar: messageRecipeAvatar(messageAvatarVercel(), "@shadcn", "CN"),
		Content: func() {
			conversation.Bubble(conversation.BubbleProps{Variant: conversation.Muted}, func() {
				ui.Column().Style(s.MinWidth(0), s.Gap(8)).Children(func() {
					ui.Text(result)
					ui.Text("Can you share the exact error message from the logs?")
				})
			})
		},
	})
	messageRecipeRow(problem, conversation.Start, conversation.Destructive, messageRecipeAvatar(nil, "", "CN"), nil)
}

func messageRecipeCreateChat() {
	messageRecipeRow("Why is the dashboard showing zero users", conversation.End, conversation.Tinted, nil, nil)
	conversation.MessageGroup(func() {
		messageRecipeRow("Define \"zero.\"", conversation.Start, conversation.Muted, func() {}, nil)
		messageRecipeRow("What do you mean?", conversation.Start, conversation.Muted, messageRecipeAvatar(cardMeetingImages[2], "@evilrabbit", "ER"), nil)
	})
	conversation.MessageWith(conversation.MessageProps{Align: conversation.End}, conversation.MessageSlots{Content: func() {
		conversation.Bubble(conversation.BubbleProps{Variant: conversation.Tinted}, func() {
			ui.RichText(func() {
				ui.Text("@eve").Style(s.FontWeight(500))
				ui.Text(" can you check?")
			})
		})
	}})
	messageRecipeChecking()
	const logs = "I found the following error in the logs:\n\n- Error: No users found\n- Stack trace:\n  - at src/users/services/user-service.ts:123\n  - at src/users/services/get-user.ts:230\n\nCan you check if the users are being created?"
	conversation.MessageWith(conversation.MessageProps{Sender: "Eve", Ghost: true}, conversation.MessageSlots{
		Content: messageRecipeBubble(logs, conversation.Ghost),
	})
}

type messageMetadataAction struct {
	text    string
	variant control.Variant
}

func messageRecipeMetadataFooter(text string, actions ...messageMetadataAction) func() {
	return func() {

		ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(text)
			for _, action := range actions {
				props := control.ButtonProps{Size: control.ExtraSmall, Variant: action.variant}
				if action.variant == control.Soft {
					danger := theme.TokensOf().Destructive
					props.Color = &danger
				}
				control.Button(action.text, props).Key(action.text)
			}
		})
	}
}

func messageRecipeCreateMetadata() {
	conversation.MessageWith(conversation.MessageProps{Align: conversation.End, Sender: "You"}, conversation.MessageSlots{
		Content: messageRecipeBubble("Can we keep this style quiet and send the update today?", conversation.Primary),
		Footer:  messageRecipeMetadataFooter("Delivered", messageMetadataAction{"Undo", control.Ghost}),
	})
	conversation.MessageWith(conversation.MessageProps{Sender: "Olivia"}, conversation.MessageSlots{
		Header: func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("Olivia")
				ui.Text("1m ago").Style(s.FontWeight(400))
			})
		},
		Content: func() {
			bubbleRecipeReactionControls("I checked the logs. The retry finished and the missing invoices are included now.", conversation.Muted, conversation.Start,
				conversation.BubbleReactionsProps{}, func() {
					control.Button("Thanks", control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall})
				})
		},
		Footer: messageRecipeMetadataFooter("From Support queue", messageMetadataAction{"Copy", control.Ghost}),
	})
	conversation.MessageWith(conversation.MessageProps{Align: conversation.End, Sender: "Marina"}, conversation.MessageSlots{
		Content: messageRecipeBubble("I drafted the reply with the exact filter path and a link to the export history.", conversation.Outline),
		Footer:  messageRecipeMetadataFooter("Draft ready", messageMetadataAction{"Review", control.Outline}, messageMetadataAction{"Send", control.Default}),
	})
	conversation.MessageWith(conversation.MessageProps{Ghost: true, Sender: "Assistant note"}, conversation.MessageSlots{
		Content: messageRecipeBubble("Ghost messages keep long-form assistant notes aligned with the surrounding text instead of adding a frame.", conversation.Ghost),
		Footer:  messageRecipeMetadataFooter("Internal only", messageMetadataAction{"Pin", control.Ghost}),
	})
	conversation.MessageWith(conversation.MessageProps{Align: conversation.End, Sender: "Automation warning"}, conversation.MessageSlots{
		Content: messageRecipeBubble("The old export link expires in 10 minutes. Regenerate before sending this transcript externally.", conversation.Destructive),
		Footer:  messageRecipeMetadataFooter("Needs action", messageMetadataAction{"Regenerate", control.Soft}),
	})
}

func messageRecipeActions(create bool) {
	response := "The install failure is coming from the workspace package."
	retry := "Okay drop me a link. Taking a look..."
	like, dislike := "Like", "Dislike"
	var avatar func()
	if create {
		messageRecipeRow("What is the status of the deployment?", conversation.End, conversation.Primary, nil, func() {
			messageRecipeAction("Copy", outlined.ContentCopy(), control.Icon, control.Ghost)
			messageRecipeAction("Retry", outlined.Refresh(), control.Icon, control.Ghost)
		})
		response = "The install failure is coming from the workspace package. I can open the exact log line or retry the deployment."
		retry = "Okay drop me a link. I'll check it out."
		like, dislike = "Like: thumbs up", "Like: thumbs down"
		avatar = messageRecipeAvatar(cardMeetingImages[2], "@evilrabbit", "ER")
	}
	messageRecipeRow(response, conversation.Start, conversation.Muted, avatar, func() {
		messageRecipeAction("Copy", outlined.ContentCopy(), control.Icon, control.Ghost)
		messageRecipeAction(like, outlined.ThumbUp(), control.Icon, control.Ghost)
		messageRecipeAction(dislike, outlined.ThumbDown(), control.Icon, control.Ghost)
	})
	messageRecipeRow(retry, conversation.End, conversation.Primary, nil, func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("Failed to send").Style(s.FontWeight(400), s.TextColor(theme.TokensOf().Destructive))
			if create {
				control.Button("Retry", control.ButtonProps{Variant: control.Secondary, Size: control.ExtraSmall})
			} else {
				messageRecipeAction("Retry", outlined.Refresh(), control.IconExtraSmall, control.Ghost)
			}
		})
	})
}

func messageRecipePhoto(photo attachmentSourcePhoto) ui.Element {
	return conversation.AttachmentWith(conversation.AttachmentProps{ID: photo.name, Orientation: ui.Vertical}, func(part *conversation.AttachmentParts) {
		part.Media(conversation.AttachmentImageMedia, func() {
			ui.Image(photo.bitmap()).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).Label(photo.alt).IgnoreInput(true)
		})
	}).Root
}

func messageRecipeFile(name, description, label string, icon *ui.SVG) ui.Element {
	return conversation.AttachmentWith(conversation.AttachmentProps{ID: name, Name: name}, func(part *conversation.AttachmentParts) {
		part.Media(conversation.AttachmentIconMedia, func() {
			ui.Icon(icon).Style(s.Width(16), s.Height(16)).AccessHidden(true).IgnoreInput(true)
		})
		part.Content(func() {
			part.Title(name)
			part.Description(description)
		})
		part.Actions(func() {
			control.Button("", control.ButtonProps{Label: label, Variant: control.Secondary, Size: control.IconSmall, Icon: outlined.Download()}).Tooltip("Download")
		})
	}).Root
}

func messageRecipeAttachment() {
	conversation.MessageWith(conversation.MessageProps{Align: conversation.End}, conversation.MessageSlots{Content: func() {
		conversation.MessageSlot(messageRecipePhoto(attachmentSourcePhotos[0]))
		bubbleRecipeText("Here's the image. Can you add it to the PDF? Use it for the cover page.", conversation.Primary, conversation.Start)
	}})
	conversation.MessageWith(conversation.MessageProps{}, conversation.MessageSlots{Content: func() {
		bubbleRecipeText("Done. Here's the PDF with the image added as the cover page.", conversation.Muted, conversation.Start)
		messageRecipeFile("sales-dashboard.pdf", "PDF · 2.4 MB", "Download", outlined.Description())
	}})
	messageRecipeRow("Thanks. Looks good.", conversation.End, conversation.Primary, nil, nil)
}

func messageRecipeAttachments() {
	conversation.MessageWith(conversation.MessageProps{Align: conversation.End}, conversation.MessageSlots{Content: func() {
		strip := conversation.AttachmentGroupWith(conversation.AttachmentGroupProps{Label: "Brand photos"}, func() {
			for _, photo := range attachmentSourcePhotos[:3] {
				messageRecipePhoto(photo)
			}
		}).Style(s.Width(s.Percent(80)))
		conversation.MessageSlot(strip)
		bubbleRecipeText("Here are the brand photos. Can you add them to the deck?", conversation.Primary, conversation.Start)
	}})
	conversation.MessageWith(conversation.MessageProps{}, conversation.MessageSlots{Content: func() {
		bubbleRecipeText("Done. Here's the draft deck and the exported assets.", conversation.Muted, conversation.Start)
		conversation.AttachmentGroupWith(conversation.AttachmentGroupProps{Label: "Draft deck and exported assets"}, func() {
			messageRecipeFile("brand-deck.pdf", "PDF · 3.1 MB", "Download brand-deck.pdf", outlined.Description()).Style(s.Width(256))
			messageRecipeFile("brand-deck.key", "Keynote · 9 MB", "Download brand-deck.key", outlined.Slideshow()).Style(s.Width(256))
			messageRecipeFile("brand-assets.zip", "ZIP · 4.2 MB", "Download brand-assets.zip", outlined.FolderZip()).Style(s.Width(256))
		}).Style(s.Width(s.Fill))
	}})
}
