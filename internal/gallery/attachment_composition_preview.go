package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

var attachmentGuideRecipes = []control.Option{
	{Value: "demo", Label: "Attachment demo (docs)"},
	{Value: "usage", Label: "Attachment usage (docs)"},
	{Value: "image", Label: "Attachment Image (docs)"},
	{Value: "states", Label: "Attachment States (docs)"},
	{Value: "sizes", Label: "Attachment Sizes (docs)"},
	{Value: "group", Label: "Attachment Group (docs)"},
	{Value: "trigger", Label: "Attachment Trigger (docs)"},
}

var attachmentCreateRecipes = []control.Option{
	{Value: "create-files", Label: "Attachment Files (Create)"},
	{Value: "create-content", Label: "Content Only Attachments (Create)"},
	{Value: "create-states", Label: "Attachment States (Create)"},
	{Value: "create-images", Label: "Attachment Images (Create)"},
	{Value: "create-image-states", Label: "Attachment Image States (Create)"},
	{Value: "create-sizes", Label: "Attachment Sizes (Create)"},
	{Value: "create-group", Label: "Scrollable Attachment Group (Create)"},
	{Value: "create-triggers", Label: "Attachment Triggers (Create)"},
}

var attachmentRecipes = append(attachmentGuideRecipes, attachmentCreateRecipes...)

type attachmentCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*attachmentRecipeDraft
}

type attachmentRecipeDraft struct {
	scrolls          [2]ui.ScrollState
	preview, removed bool
	previewTrigger   ui.Handle
	router           *ui.Router
}

type attachmentRecipeMount struct{ draft *attachmentRecipeDraft }

func (m *attachmentRecipeMount) Close() error {
	m.draft.preview = false
	m.draft.previewTrigger.CancelFocus()
	return nil
}

func (p *attachmentCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, host, native, "source-attachment", "Attachment compositions", "Attachment configuration", "", attachmentRecipes, func(child *ui.Context) {
		if p.drafts == nil {
			p.drafts = make(map[string]*attachmentRecipeDraft)
		}
		draft := p.drafts[p.recipe]
		if draft == nil {
			draft = &attachmentRecipeDraft{}
			if p.recipe == "create-triggers" {
				draft.router = newRoutePreviewRouter("/attachment-triggers")
			}
			p.drafts[p.recipe] = draft
		}
		width, gap := float32(384), float32(12)
		switch p.recipe {
		case "states":
			gap = 8
		case "create-files", "create-content", "create-states", "create-images", "create-image-states":
			width, gap = 448, 32
		case "create-sizes", "create-triggers":
			width = 448
		case "create-group":
			width, gap = 448, 16
		}
		root := ui.Column(child).FillWidth().MinWidth(0).MaxWidth(width).AlignSelf(ui.Center).Gap(gap)
		ui.Local(root, attachmentRecipeMount{}, func() attachmentRecipeMount { return attachmentRecipeMount{draft} })
		root.Children(func() {
			if draft.router != nil {
				draft.router.View(child, func(_ *ui.Route) {
					ui.Column(child).FillWidth().MinWidth(0).Gap(gap).Children(func() { p.draw(child, draft) })
				}).Grow(0)
				return
			}
			p.draw(child, draft)
		})
	})
}

type attachmentRecipeAction struct {
	label string
	icon  *ui.SVG
	click func()
}

type attachmentRecipeItem struct {
	name, meta, state, url string
	icon                   *ui.SVG
	photo                  *attachmentSourcePhoto
	alt                    string
	spin                   bool
	size                   conversation.AttachmentSize
	maxWidth               float32
	actions                []attachmentRecipeAction
}

func attachmentRecipeRemove(label string) attachmentRecipeAction {
	return attachmentRecipeAction{label: "Remove " + label, icon: outlined.Close()}
}

func attachmentRecipeFile(name, meta string, icon *ui.SVG) attachmentRecipeItem {
	return attachmentRecipeItem{name: name, meta: meta, icon: icon, actions: []attachmentRecipeAction{attachmentRecipeRemove(name)}}
}

func attachmentRecipePhoto(index int, actions, link bool) attachmentRecipeItem {
	photo := &attachmentSourcePhotos[index]
	item := attachmentRecipeItem{name: photo.name, meta: photo.meta, alt: photo.alt, photo: photo}
	if actions {
		item.actions = []attachmentRecipeAction{attachmentRecipeRemove(photo.name)}
	}
	if link {
		item.url = photo.url
	}
	return item
}

func attachmentRecipeCard(c *ui.Context, item attachmentRecipeItem, orientation ui.Orientation, width float32, trigger func(*conversation.AttachmentParts)) ui.Element {
	props := conversation.AttachmentProps{Name: item.name, State: item.state, Size: item.size, Orientation: orientation}
	card := conversation.AttachmentWith(c, props, func(part *conversation.AttachmentParts) {
		switch {
		case item.photo != nil:
			part.Media(conversation.AttachmentImageMedia, func(child *ui.Context) {
				ui.Image(child, item.photo.bitmap()).Fill().Fit(ui.Cover).Label(item.alt).IgnoreInput(true)
			})
		case item.spin:
			part.Media(conversation.AttachmentIconMedia, func(child *ui.Context) {
				display.Spinner(child, display.SpinnerProps{Decorative: true})
			})
		case item.icon != nil:
			part.Media(conversation.AttachmentIconMedia, func(child *ui.Context) {
				size := float32(16)
				if orientation == ui.Vertical {
					size = 24
				} else if item.size == conversation.AttachmentExtraSmall {
					size = 14
				}
				ui.Icon(child, item.icon).Size(size, size).AccessHidden(true).IgnoreInput(true)
			})
		}
		part.Content(func(_ *ui.Context) {
			part.Title(item.name)
			if item.meta != "" {
				part.Description(item.meta)
			}
		})
		if len(item.actions) > 0 {
			part.Actions(func(_ *ui.Context) {
				for _, action := range item.actions {
					if part.Action(action.label, action.icon).Clicked() && action.click != nil {
						action.click()
					}
				}
			})
		}
		if item.url != "" {
			part.LinkTrigger("Open "+item.name, item.url)
		}
		if trigger != nil {
			trigger(part)
		}
	})
	if width > 0 {
		card.Root.Width(width)
	} else if orientation != ui.Vertical {
		card.Root.FillWidth()
	}
	if item.maxWidth > 0 {
		card.Root.MaxWidth(item.maxWidth)
	}
	return card.Root
}

func attachmentRecipeStack(c *ui.Context, items []attachmentRecipeItem) {
	for i, item := range items {
		attachmentRecipeCard(c.Key(i), item, ui.Horizontal, 0, nil)
	}
}

func attachmentRecipeStrip(c *ui.Context, state *ui.ScrollState, label string, items []attachmentRecipeItem, orientation ui.Orientation, width float32) {
	conversation.AttachmentGroupWith(c, conversation.AttachmentGroupProps{State: state, Label: label}, func(child *ui.Context) {
		for i, item := range items {
			attachmentRecipeCard(child.Key(i), item, orientation, width, nil)
		}
	}).FillWidth()
}

func (p *attachmentCompositionPreviewState) draw(c *ui.Context, draft *attachmentRecipeDraft) {
	switch p.recipe {
	case "demo":
		attachmentRecipeStrip(c.Key("images"), &draft.scrolls[0], "Demo images", attachmentRecipePhotos(3, false), ui.Vertical, 0)
		upload := attachmentRecipeItem{name: "sales-dashboard.pdf", meta: "Uploading · 64%", state: conversation.AttachmentUploading, spin: true,
			actions: []attachmentRecipeAction{{label: "Cancel upload", icon: outlined.Close()}}}
		attachmentRecipeCard(c.Key("upload"), upload, ui.Horizontal, 0, nil)
		attachmentRecipeCard(c.Key("code"), attachmentRecipeFile("message-renderer.tsx", "TypeScript · 12 KB", outlined.Code()), ui.Horizontal, 0, nil)
	case "usage":
		attachmentRecipeCard(c, attachmentRecipeFile("sales-dashboard.pdf", "PDF · 2.4 MB", outlined.Description()), ui.Horizontal, 0, nil)
	case "image":
		attachmentRecipeStrip(c, &draft.scrolls[0], "Image attachments", attachmentRecipePhotos(3, true), ui.Vertical, 0)
	case "states":
		items := attachmentRecipeStates(false, false)
		items[1].actions = []attachmentRecipeAction{{label: "Cancel upload", icon: outlined.Close()}}
		items[3].actions[1] = attachmentRecipeRemove(items[3].name)
		attachmentRecipeStack(c, items)
	case "sizes", "create-sizes":
		items := []attachmentRecipeItem{
			{name: "Default attachment", meta: "PDF · 2.4 MB", icon: outlined.Description()},
			{name: "Small attachment", meta: "PDF · 2.4 MB", icon: outlined.Description(), size: conversation.AttachmentSmall},
			{name: "Extra small attachment", meta: "PDF · 2.4 MB", icon: outlined.Description(), size: conversation.AttachmentExtraSmall},
		}
		if p.recipe == "create-sizes" {
			items[2].meta = ""
		}
		attachmentRecipeStack(c, items)
	case "group":
		attachmentRecipeStrip(c, &draft.scrolls[0], "Attachment group", attachmentRecipeGroup(false), ui.Horizontal, 256)
	case "trigger":
		attachmentRecipePreview(c, draft, "The attachment trigger fills the card and opens the dialog, while the actions stay independently clickable above it.")
	default:
		p.drawCreate(c, draft)
	}
}

func attachmentRecipePhotos(count int, interactive bool) []attachmentRecipeItem {
	items := make([]attachmentRecipeItem, count)
	for i := range items {
		items[i] = attachmentRecipePhoto(i, interactive, interactive)
	}
	return items
}

func attachmentRecipeGroup(create bool) []attachmentRecipeItem {
	workspace := attachmentRecipePhoto(0, true, false)
	if !create {
		workspace.alt = workspace.name
	}
	return []attachmentRecipeItem{
		attachmentRecipeFile("briefing-notes.pdf", "PDF · 1.4 MB", outlined.Description()),
		workspace,
		attachmentRecipeFile("customers.csv", "CSV · 18 KB", outlined.TableChart()),
		attachmentRecipeFile("renderer.tsx", "TSX · 12 KB", outlined.Code()),
	}
}

func attachmentRecipePreview(c *ui.Context, draft *attachmentRecipeDraft, description string) {
	const name = "research-summary.pdf"
	item := attachmentRecipeFile(name, "Open preview dialog", outlined.FindInPage())
	item.actions = []attachmentRecipeAction{{label: "Copy link", icon: outlined.ContentCopy()}, item.actions[0]}
	attachmentRecipeCard(c, item, ui.Horizontal, 0, func(part *conversation.AttachmentParts) {
		if part.ButtonTrigger("Preview " + name).Bind(&draft.previewTrigger).Clicked() {
			draft.preview = true
		}
	})
	overlay.Dialog(c, &draft.preview, overlay.DialogProps{Title: name, Description: description, ReturnFocus: &draft.previewTrigger}, nil)
}

func attachmentRecipeSection(c *ui.Context, title string, gap float32, draw func()) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
		ui.Text(c, title).FontSize(12).FontWeight(500).TextColor(theme.TokensOf(c).MutedForeground).PaddingX(4)
		ui.Column(c).FillWidth().MinWidth(0).Gap(gap).Children(draw)
	})
}
