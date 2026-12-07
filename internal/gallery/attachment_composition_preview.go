package gallery

import (
	s "github.com/egoist/mygo/style"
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
	scrolls        [2]*ui.ScrollState
	preview        *ui.Signal[bool]
	removed        *ui.Signal[bool]
	previewTrigger ui.Element
	router         *ui.Router
}

type attachmentRecipeMount struct{ draft *attachmentRecipeDraft }

func (m *attachmentRecipeMount) Close() error {
	signalField(&m.draft.preview).Set(false)

	return nil
}

func (p *attachmentCompositionPreviewState) view(host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(host, native, "source-attachment", "Attachment compositions", "Attachment configuration", "", attachmentRecipes, func() {
		if p.drafts == nil {
			p.drafts = make(map[string]*attachmentRecipeDraft)
		}
		draft := p.drafts[signalField(&p.recipe).Peek()]
		if draft == nil {
			draft = &attachmentRecipeDraft{}
			if signalField(&p.recipe).Peek() == "create-triggers" {
				draft.router = newRoutePreviewRouter("/attachment-triggers")
			}
			p.drafts[p.recipe.Peek()] = draft
		}
		width, gap := float32(384), float32(12)
		switch signalField(&p.recipe).Peek() {
		case "states":
			gap = 8
		case "create-files", "create-content", "create-states", "create-images", "create-image-states":
			width, gap = 448, 32
		case "create-sizes", "create-triggers":
			width = 448
		case "create-group":
			width, gap = 448, 16
		}
		root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(width), s.AlignSelf(s.Center), s.Gap(gap))
		owner := new(attachmentRecipeMount{draft})
		ui.OnCleanup(func() { owner.Close() })
		root.Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if draft.router != nil {
				draft.router.View(func(_ *ui.Route) {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap)).Children(func() { p.draw(draft) })
				}).Style(s.Grow(0))
				return
			}
			p.draw(draft)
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

func attachmentRecipeCard(item attachmentRecipeItem, orientation ui.Orientation, width float32, trigger func(*conversation.AttachmentParts)) ui.Element {
	props := conversation.AttachmentProps{Name: item.name, State: item.state, Size: item.size, Orientation: orientation}
	card := conversation.AttachmentWith(props, func(part *conversation.AttachmentParts) {
		switch {
		case item.photo != nil:
			part.Media(conversation.AttachmentImageMedia, func() {
				ui.Image(item.photo.bitmap()).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).Label(item.alt).IgnoreInput(true)
			})
		case item.spin:
			part.Media(conversation.AttachmentIconMedia, func() {
				display.Spinner(display.SpinnerProps{Decorative: true})
			})
		case item.icon != nil:
			part.Media(conversation.AttachmentIconMedia, func() {
				size := float32(16)
				if orientation == ui.Vertical {
					size = 24
				} else if item.size == conversation.AttachmentExtraSmall {
					size = 14
				}
				ui.Icon(item.icon).Style(s.Width(size), s.Height(size)).AccessHidden(true).IgnoreInput(true)
			})
		}
		part.Content(func() {
			part.Title(item.name)
			if item.meta != "" {
				part.Description(item.meta)
			}
		})
		if len(item.actions) > 0 {
			part.Actions(func() {
				for _, action := range item.actions {
					part.Action(action.label, action.icon).OnClick(func() {
						if !(action.click != nil) {
							return
						}

						action.click()
					})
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
		card.Root.Style(s.Width(width))
	} else if orientation != ui.Vertical {
		card.Root.Style(s.Width(s.Fill))
	}
	if item.maxWidth > 0 {
		card.Root.Style(s.MaxWidth(item.maxWidth))
	}
	return card.Root
}

func attachmentRecipeStack(items []attachmentRecipeItem) {
	for _, item := range items {
		attachmentRecipeCard(item, ui.Horizontal, 0, nil)
	}
}

func attachmentRecipeStrip(state *ui.ScrollState, label string, items []attachmentRecipeItem, orientation ui.Orientation, width float32) {
	conversation.AttachmentGroupWith(conversation.AttachmentGroupProps{State: state, Label: label}, func() {
		for _, item := range items {
			attachmentRecipeCard(item, orientation, width, nil)
		}
	}).Style(s.Width(s.Fill))
}

func (p *attachmentCompositionPreviewState) draw(draft *attachmentRecipeDraft) {
	switch signalField(&p.recipe).Peek() {
	case "demo":
		attachmentRecipeStrip(scrollState(&draft.scrolls[0]), "Demo images", attachmentRecipePhotos(3, false), ui.Vertical, 0)
		upload := attachmentRecipeItem{name: "sales-dashboard.pdf", meta: "Uploading · 64%", state: conversation.AttachmentUploading, spin: true,
			actions: []attachmentRecipeAction{{label: "Cancel upload", icon: outlined.Close()}}}
		attachmentRecipeCard(upload, ui.Horizontal, 0, nil)
		attachmentRecipeCard(attachmentRecipeFile("message-renderer.tsx", "TypeScript · 12 KB", outlined.Code()), ui.Horizontal, 0, nil)
	case "usage":
		attachmentRecipeCard(attachmentRecipeFile("sales-dashboard.pdf", "PDF · 2.4 MB", outlined.Description()), ui.Horizontal, 0, nil)
	case "image":
		attachmentRecipeStrip(scrollState(&draft.scrolls[0]), "Image attachments", attachmentRecipePhotos(3, true), ui.Vertical, 0)
	case "states":
		items := attachmentRecipeStates(false, false)
		items[1].actions = []attachmentRecipeAction{{label: "Cancel upload", icon: outlined.Close()}}
		items[3].actions[1] = attachmentRecipeRemove(items[3].name)
		attachmentRecipeStack(items)
	case "sizes", "create-sizes":
		items := []attachmentRecipeItem{
			{name: "Default attachment", meta: "PDF · 2.4 MB", icon: outlined.Description()},
			{name: "Small attachment", meta: "PDF · 2.4 MB", icon: outlined.Description(), size: conversation.AttachmentSmall},
			{name: "Extra small attachment", meta: "PDF · 2.4 MB", icon: outlined.Description(), size: conversation.AttachmentExtraSmall},
		}
		if signalField(&p.recipe).Get() == "create-sizes" {
			items[2].meta = ""
		}
		attachmentRecipeStack(items)
	case "group":
		attachmentRecipeStrip(scrollState(&draft.scrolls[0]), "Attachment group", attachmentRecipeGroup(false), ui.Horizontal, 256)
	case "trigger":
		attachmentRecipePreview(draft, "The attachment trigger fills the card and opens the dialog, while the actions stay independently clickable above it.")
	default:
		p.drawCreate(draft)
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

func attachmentRecipePreview(draft *attachmentRecipeDraft, description string) {
	const name = "research-summary.pdf"
	item := attachmentRecipeFile(name, "Open preview dialog", outlined.FindInPage())
	item.actions = []attachmentRecipeAction{{label: "Copy link", icon: outlined.ContentCopy()}, item.actions[0]}
	attachmentRecipeCard(item, ui.Horizontal, 0, func(part *conversation.AttachmentParts) {
		part.ButtonTrigger("Preview " + name).Ref(&draft.previewTrigger).OnClick(func() {
			signalField(&draft.preview).Set(true)
		})
	})
	overlay.Dialog(signalField(&draft.preview), overlay.DialogProps{Title: name, Description: description, ReturnFocus: &draft.previewTrigger}, nil)
}

func attachmentRecipeSection(title string, gap float32, draw func()) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(theme.TokensOf().MutedForeground), s.Padding(0, 4, 0, 4))
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap)).Children(draw)
	})
}
