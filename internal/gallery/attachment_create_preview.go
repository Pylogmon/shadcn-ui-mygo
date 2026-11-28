package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
)

func (p *attachmentCompositionPreviewState) drawCreate(c *ui.Context, draft *attachmentRecipeDraft) {
	switch p.recipe {
	case "create-files":
		files := []attachmentRecipeItem{
			attachmentRecipeFile("sales-dashboard.pdf", "PDF · 2.4 MB", outlined.Description()),
			attachmentRecipeFile("customer-import.csv", "CSV · 18 KB", outlined.TableChart()),
			attachmentRecipeFile("message-renderer.tsx", "TypeScript · 12 KB", outlined.Code()),
			attachmentRecipeFile("source-assets.zip", "ZIP · 4.2 MB", outlined.FolderZip()),
			attachmentRecipeFile("quarterly-review.key", "Keynote · 9 MB", outlined.Slideshow()),
		}
		attachmentRecipeOrientations(c, draft, files[:3], files)
	case "create-content":
		attachmentRecipeContentOnly(c)
	case "create-states", "create-image-states":
		images := p.recipe == "create-image-states"
		attachmentRecipeOrientations(c, draft, attachmentRecipeStates(images, false), attachmentRecipeStates(images, true))
	case "create-images":
		attachmentRecipeOrientations(c, draft, attachmentRecipePhotos(3, true), attachmentRecipePhotos(5, true))
	case "create-group":
		attachmentRecipeStrip(c.Key("horizontal"), &draft.scrolls[0], "Horizontal attachment group", attachmentRecipeGroup(true), ui.Horizontal, 256)
		desk, office := attachmentRecipePhoto(1, false, false), attachmentRecipePhoto(2, false, false)
		desk.name, desk.meta = "desk.jpg", "JPG"
		office.name, office.meta = "office.jpg", "JPG"
		desk.actions = []attachmentRecipeAction{attachmentRecipeRemove(desk.name)}
		office.actions = []attachmentRecipeAction{attachmentRecipeRemove(office.name)}
		attachmentRecipeStrip(c.Key("vertical"), &draft.scrolls[1], "Vertical attachment group", []attachmentRecipeItem{
			attachmentRecipeFile("invoice.pdf", "PDF", outlined.Description()), desk,
			attachmentRecipeFile("assets.zip", "ZIP", outlined.FolderZip()), office,
			attachmentRecipeFile("notes.pdf", "PDF", outlined.Description()),
		}, ui.Vertical, 0)
	case "create-triggers":
		attachmentRecipeTriggers(c, draft)
	}
}

func attachmentRecipeOrientations(c *ui.Context, draft *attachmentRecipeDraft, horizontal, vertical []attachmentRecipeItem) {
	attachmentRecipeSection(c.Key("horizontal"), "Horizontal", 8, func() { attachmentRecipeStack(c, horizontal) })
	attachmentRecipeSection(c.Key("vertical"), "Vertical", 8, func() {
		attachmentRecipeStrip(c, &draft.scrolls[0], "Vertical attachments", vertical, ui.Vertical, 0)
	})
}

func attachmentRecipeContentOnly(c *ui.Context) {
	attachmentRecipeSection(c.Key("title"), "Title", 12, func() {
		attachmentRecipeStack(c, []attachmentRecipeItem{
			attachmentRecipeFile("React Documentation", "", nil),
			attachmentRecipeFile("Tailwind CSS", "", nil),
			{name: "shadcn/ui", url: "https://ui.shadcn.com", size: conversation.AttachmentSmall, maxWidth: 192},
		})
	})
	attachmentRecipeSection(c.Key("description"), "Title and Description", 12, func() {
		attachmentRecipeStack(c, []attachmentRecipeItem{
			attachmentRecipeFile("Building accessible components", "react.dev · 8 min read", nil),
			attachmentRecipeFile("Utility-first CSS framework", "tailwindcss.com", nil),
			{name: "Compound components in React", meta: "ui.shadcn.com/docs", url: "https://ui.shadcn.com/docs", size: conversation.AttachmentSmall, maxWidth: 320},
		})
	})
}

func attachmentRecipeStates(images, vertical bool) []attachmentRecipeItem {
	var items []attachmentRecipeItem
	if images {
		items = []attachmentRecipeItem{
			attachmentRecipePhoto(2, true, false),
			attachmentRecipePhoto(0, true, false),
			attachmentRecipePhoto(1, true, false),
			attachmentRecipePhoto(2, true, false),
			attachmentRecipePhoto(0, true, false),
		}
		items[1].meta, items[2].meta, items[3].meta, items[4].meta = "Uploading · 72%", "Processing image", "Upload failed", "Uploaded · 1.2 MB"
	} else {
		items = []attachmentRecipeItem{
			attachmentRecipeFile("selected-file.pdf", "", outlined.Schedule()),
			attachmentRecipeFile("design-system.zip", "Uploading · 64%", nil),
			attachmentRecipeFile("market-research.pdf", "Processing document", outlined.Description()),
			attachmentRecipeFile("financial-model.xlsx", "Upload failed. Try again.", outlined.Warning()),
			attachmentRecipeFile("uploaded-report.pdf", "Uploaded · 1.8 MB", outlined.Check()),
		}
		items[1].spin = true
	}
	items[0].meta = "Ready to upload"
	retry, remove := "Retry upload", "attachment"
	if images {
		retry = "Retry image upload"
	}
	if vertical {
		retry, remove = "Retry "+items[3].name, items[3].name
		for i, label := range []string{"Ready", "Uploading", "Processing", "Failed", "Done"} {
			items[i].meta = label
		}
	}
	items[3].actions = []attachmentRecipeAction{{label: retry, icon: outlined.Refresh()}, attachmentRecipeRemove(remove)}
	for i, state := range []string{conversation.AttachmentIdle, conversation.AttachmentUploading, conversation.AttachmentProcessing, conversation.AttachmentError, conversation.AttachmentDone} {
		items[i].state = state
	}
	return items
}

func attachmentRecipeTriggers(c *ui.Context, draft *attachmentRecipeDraft) {
	ui.Column(c.Key("contract")).FillWidth().MinWidth(0).Children(func() {
		if draft.removed {
			if control.Button(c, tr(c, "Restore attachment"), control.ButtonProps{Variant: control.Outline}).AlignSelf(ui.Start).Clicked() {
				draft.removed = false
				c.Invalidate()
			}
			return
		}
		item := attachmentRecipeItem{name: "contract-review.pdf", meta: "PDF · 820 KB", icon: outlined.Description(), url: "#",
			actions: []attachmentRecipeAction{
				{label: "Download attachment", icon: outlined.Download()},
				{label: "Remove attachment", icon: outlined.Close(), click: func() {
					draft.removed = true
					c.Invalidate()
				}},
			},
		}
		attachmentRecipeCard(c, item, ui.Horizontal, 0, nil)
	})
	ui.Column(c.Key("preview")).FillWidth().MinWidth(0).Children(func() {
		attachmentRecipePreview(c, draft, "Attachment triggers can open dialogs while actions remain independently reachable.")
	})
}
