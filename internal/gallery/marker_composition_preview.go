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

var markerGuideRecipes = []control.Option{
	{Value: "demo", Label: "Marker demo (docs)"},
	{Value: "usage", Label: "Marker usage (docs)"},
	{Value: "variants", Label: "Marker Variants (docs)"},
	{Value: "status", Label: "Marker Status (docs)"},
	{Value: "shimmer", Label: "Marker Shimmer (docs)"},
	{Value: "separator", Label: "Marker Separator (docs)"},
	{Value: "border", Label: "Marker Border (docs)"},
	{Value: "icon", Label: "Marker with Icon (docs)"},
	{Value: "link-button", Label: "Marker Links and Buttons (docs)"},
	{Value: "link-usage", Label: "Marker link usage (docs)"},
	{Value: "accessibility", Label: "Marker Accessibility (docs)"},
}

var markerCreateRecipes = []control.Option{
	{Value: "create-markers", Label: "Markers (Create)"},
	{Value: "create-border", Label: "Marker Border (Create)"},
	{Value: "create-separator", Label: "Marker Separator (Create)"},
	{Value: "create-accordion", Label: "Marker in Accordion (Create)"},
	{Value: "create-drawer", Label: "Marker in Drawer (Create)"},
}

var markerRecipes = append(markerGuideRecipes, markerCreateRecipes...)

type markerCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*markerCompositionDraft
}

type markerCompositionDraft struct {
	router            *ui.Router
	reveal, accordion bool
	drawer            bool
	drawerTrigger     ui.Handle
}

type markerRecipeMount struct{ draft *markerCompositionDraft }

func (m *markerRecipeMount) Close() error {
	m.draft.drawer = false
	m.draft.drawerTrigger.CancelFocus()
	return nil
}

func (p *markerCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool, queue *overlay.ToasterState) {
	p.sourceRecipePicker.view(c, host, native, "source-marker", "Marker compositions", "Marker configuration", "", markerRecipes, func(child *ui.Context) {
		if p.drafts == nil {
			p.drafts = make(map[string]*markerCompositionDraft)
		}
		draft := p.drafts[p.recipe]
		if draft == nil {
			draft = &markerCompositionDraft{}
			switch p.recipe {
			case "link-button", "link-usage", "accessibility", "create-markers", "create-separator":
				draft.router = newRoutePreviewRouter("/marker-" + p.recipe)
			}
			p.drafts[p.recipe] = draft
		}
		width, gap, vertical := float32(384), float32(32), float32(48)
		switch p.recipe {
		case "usage", "link-usage":
			vertical = 0
		case "border":
			gap = 12
		case "icon":
			gap = 48
		case "create-border":
			width, gap, vertical = 448, 12, 0
		case "create-markers", "create-separator", "create-accordion", "create-drawer":
			width, vertical = 448, 0
		}
		root := ui.Column(child).FillWidth().MinWidth(0).MaxWidth(width).AlignSelf(ui.Center)
		ui.Local(root, markerRecipeMount{}, func() markerRecipeMount { return markerRecipeMount{draft} })
		root.Children(func() {
			draw := func() {
				ui.Column(child).FillWidth().MinWidth(0).Gap(gap).PaddingY(vertical).Children(func() {
					p.draw(child, draft, queue)
				})
			}
			if draft.router == nil {
				draw()
				return
			}
			draft.router.View(child, func(route *ui.Route) {
				if route.Path() == "/files" {
					draft.fileRoute(child, route)
				} else {
					draw()
				}
			}).Grow(0)
			if draft.reveal {
				draft.reveal = false
				root.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
			}
		})
	})
}

func (p *markerCompositionPreviewState) draw(c *ui.Context, draft *markerCompositionDraft, queue *overlay.ToasterState) {
	switch p.recipe {
	case "demo":
		conversation.Marker(c, "Switched to a new branch", conversation.MarkerProps{Icon: outlined.AccountTree()})
		markerRecipeSpinner(c, "Thinking...", conversation.MarkerProps{Shimmer: true})
		conversation.Marker(c, "Conversation compacted", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
		conversation.Marker(c, "Explored 4 files", conversation.MarkerProps{Icon: outlined.Search()})
	case "usage":
		conversation.Marker(c, "Explored 4 files", conversation.MarkerProps{Icon: outlined.Check()})
	case "variants":
		conversation.Marker(c, "A default marker for inline notes.", conversation.MarkerProps{})
		conversation.Marker(c, "A separator marker", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
		conversation.Marker(c, "A border marker for row boundaries.", conversation.MarkerProps{Variant: conversation.MarkerBorder})
	case "status":
		markerRecipeSpinner(c, "Compacting conversation", conversation.MarkerProps{})
		markerRecipeSpinner(c, "Running tests", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
	case "shimmer":
		conversation.Marker(c, "Thinking...", conversation.MarkerProps{Status: true, Label: "Thinking...", Shimmer: true})
		conversation.Marker(c, "Reading 4 files", conversation.MarkerProps{Status: true, Label: "Reading 4 files", Shimmer: true, Variant: conversation.MarkerSeparator})
	case "separator":
		for _, label := range []string{"Today", "Worked for 42s", "Conversation compacted"} {
			conversation.Marker(c.Key(label), label, conversation.MarkerProps{Variant: conversation.MarkerSeparator})
		}
	case "border", "create-border":
		conversation.Marker(c, "Switched to release-candidate", conversation.MarkerProps{Variant: conversation.MarkerBorder, Icon: outlined.AccountTree()})
		conversation.Marker(c, "Reviewed 8 related files", conversation.MarkerProps{Variant: conversation.MarkerBorder, Icon: outlined.Search()})
		conversation.Marker(c, "Opened implementation notes", conversation.MarkerProps{Variant: conversation.MarkerBorder, Icon: outlined.Description()})
	case "icon":
		conversation.Marker(c, "Switched to a new branch", conversation.MarkerProps{Icon: outlined.AccountTree()})
		conversation.Marker(c, "Explored 4 files", conversation.MarkerProps{Variant: conversation.MarkerSeparator, Icon: outlined.Search()})
		conversation.Marker(c, "Syncing completed", conversation.MarkerProps{Icon: outlined.FactCheck()}).Column()
	case "link-button":
		draft.link(c, "View the pull request", "#links-and-buttons", outlined.AccountTree())
		conversation.Marker(c, "Revert this change", conversation.MarkerProps{Icon: outlined.History(),
			Trigger: &conversation.MarkerTrigger{Kind: conversation.MarkerButton, OnActivate: func() {
				queue.Show(ui.Toast{Title: "You clicked the revert button"}, toastSourceOptions(false))
			}},
		})
	case "link-usage":
		draft.link(c, "View the pull request", "#", nil)
	case "accessibility":
		markerRecipeSpinner(c, "Compacting conversation", conversation.MarkerProps{})
		conversation.Marker(c, "Today", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
		conversation.Marker(c, "Opened implementation notes", conversation.MarkerProps{Variant: conversation.MarkerBorder, Icon: outlined.Description()})
		conversation.MarkerWith(c, conversation.MarkerProps{Label: "Synced"}, func(child *ui.Context) {
			conversation.MarkerIcon(child, outlined.Check())
		}).Role(ui.RoleGroup)
		draft.link(c, "Explored 4 files", "/files", outlined.Description())
	case "create-markers":
		markerRecipeCreateMarkers(c, draft, queue)
	case "create-separator":
		markerRecipeCreateSeparator(c, draft)
	case "create-accordion":
		markerRecipeAccordion(c, draft)
	case "create-drawer":
		markerRecipeDrawer(c, draft)
	}
}

func markerRecipeSpinner(c *ui.Context, text string, props conversation.MarkerProps) {
	props.Status, props.Label = true, text
	conversation.MarkerWith(c, props, func(child *ui.Context) {
		conversation.MarkerIcon(child, nil, conversation.MarkerIconProps{Content: func(icon *ui.Context) {
			display.Spinner(icon, display.SpinnerProps{Decorative: true})
		}})
		conversation.MarkerContent(child, func(content *ui.Context) {
			conversation.MarkerText(content, text, conversation.MarkerTextProps{Shimmer: props.Shimmer})
		})
	})
}

func (d *markerCompositionDraft) link(c *ui.Context, title, target string, icon *ui.SVG) {
	if conversation.Marker(c, title, conversation.MarkerProps{Icon: icon, Trigger: &conversation.MarkerTrigger{
		Kind: conversation.MarkerAnchor, URL: target,
	}}).Changed() {
		d.reveal = true
	}
}

func markerRecipeCreateMarkers(c *ui.Context, draft *markerCompositionDraft, queue *overlay.ToasterState) {
	conversation.Marker(c, "A default marker", conversation.MarkerProps{})
	conversation.Marker(c, "Marker with icon", conversation.MarkerProps{Icon: outlined.Description()})
	markerRecipeSpinner(c, "Marker with a spinner", conversation.MarkerProps{})
	markerRecipeSpinner(c, "Marker with shimmer effect", conversation.MarkerProps{Shimmer: true})
	conversation.Marker(c, "Thinking...", conversation.MarkerProps{Label: "Thinking...", Status: true, Shimmer: true})
	draft.link(c, "Marker as a link", "#", outlined.AccountTree())
	conversation.MarkerWith(c, conversation.MarkerProps{Label: "Marker as a button", Trigger: &conversation.MarkerTrigger{
		Kind: conversation.MarkerButton, OnActivate: func() {
			queue.Show(ui.Toast{Title: "You clicked the button"}, toastSourceOptions(false))
		},
	}}, func(child *ui.Context) {
		conversation.MarkerIcon(child, outlined.Schedule())
		conversation.MarkerContent(child, func(content *ui.Context) { conversation.MarkerText(content, "Marker as a button") }).Grow(1)
		conversation.MarkerIcon(child, outlined.ChevronRight())
	})
	conversation.Marker(c, "Rhea joined the chat", conversation.MarkerProps{Icon: outlined.AccountCircle()})
	conversation.MarkerWith(c, conversation.MarkerProps{}, func(child *ui.Context) {
		conversation.MarkerContent(child, func(content *ui.Context) {
			ui.RichText(content).Children(func() {
				conversation.MarkerText(content, "Olivia Rose").FontWeight(500)
				conversation.MarkerText(content, " left the chat")
			})
		})
	}).Justify(ui.Center)
	conversation.Marker(c, "Marker with icon at the top", conversation.MarkerProps{Icon: outlined.Description()}).Column()
}

func markerRecipeCreateSeparator(c *ui.Context, draft *markerCompositionDraft) {
	separator := conversation.MarkerProps{Variant: conversation.MarkerSeparator}
	conversation.Marker(c, "Worked for 42s", separator)
	markerRecipeSpinner(c, "Compacting conversation", separator)
	conversation.Marker(c, "Reading 4 files", conversation.MarkerProps{Status: true, Label: "Reading 4 files", Shimmer: true, Variant: conversation.MarkerSeparator})
	conversation.Marker(c, "Conversation compacted", conversation.MarkerProps{Icon: outlined.Check(), Variant: conversation.MarkerSeparator})
	conversation.MarkerWith(c, separator, func(child *ui.Context) {
		conversation.MarkerContent(child, func(content *ui.Context) {
			ui.RichText(content).Children(func() {
				conversation.MarkerText(content, "With a ")
				if conversation.MarkerLink(content, "link to learn more", "#").Clicked() {
					draft.reveal = true
				}
			})
		})
	})
	conversation.MarkerWith(c, separator, func(child *ui.Context) {
		conversation.MarkerContent(child, func(content *ui.Context) {
			control.Button(content, "Button", control.ButtonProps{Variant: control.Outline, Icon: outlined.AccountTree()})
		})
	})
}

func markerRecipeAccordion(c *ui.Context, draft *markerCompositionDraft) {
	ui.Column(c).FillWidth().MinWidth(0).MinHeight(288).Justify(ui.Center).Children(func() {
		display.Accordion(c, display.AccordionProps{Single: true, Items: []display.AccordionItem{{
			Key: "elapsed", Title: "Worked for 42s", Open: &draft.accordion,
			Trigger: func(child *ui.Context) {
				conversation.Marker(child, "Worked for 42s", conversation.MarkerProps{Icon: outlined.Schedule()})
			},
			Content: func() {
				ui.Text(c, "The user asked for a list of all the files in the current directory. The assistant responded with a list of all the files in the current directory.").
					FontSize(14).TextColor(theme.TokensOf(c).MutedForeground)
			},
		}}})
	})
}

func markerRecipeDrawer(c *ui.Context, draft *markerCompositionDraft) {
	conversation.MarkerWith(c, conversation.MarkerProps{Variant: conversation.MarkerSeparator}, func(child *ui.Context) {
		conversation.MarkerContent(child, func(content *ui.Context) {
			if control.Button(content, "Explored 4 files", control.ButtonProps{Variant: control.Outline, Icon: outlined.Search()}).
				Bind(&draft.drawerTrigger).Clicked() {
				draft.drawer = true
			}
		})
	})
	overlay.Drawer(c, &draft.drawer, overlay.DrawerProps{Title: "File Activity", Description: "Files read while preparing the response.",
		Side: overlay.Right, HideClose: true, ReturnFocus: &draft.drawerTrigger, Footer: func() {
			if control.Button(c, tr(c, "Close"), control.ButtonProps{Variant: control.Outline}).Clicked() {
				draft.drawer = false
			}
		},
	}, func() { markerRecipeFiles(c) })
}

func (d *markerCompositionDraft) fileRoute(c *ui.Context, route *ui.Route) {
	route.Title("File Activity")
	ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
		display.Typography(c, "File Activity", display.H3)
		markerRecipeFiles(c)
		if control.Button(c, tr(c, "Back"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).AlignSelf(ui.Start).Clicked() {
			d.router.Back()
		}
	})
}

func markerRecipeFiles(c *ui.Context) {
	t := theme.TokensOf(c)
	ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleList).Gap(12).Children(func() {
		for _, file := range []string{"app/chat/page.tsx", "components/message.tsx", "lib/ai.ts"} {
			ui.Row(c.Key(file)).Role(ui.RoleListItem).Label(file).FillWidth().MinWidth(0).Padding(8, 12).
				AlignItems(ui.Center).Border(1, t.Border).Radius(t.RadiusMD()).Gap(16).Children(func() {
				ui.Text(c, file).SingleLine().Grow(1).MinWidth(0).FontSize(14)
				ui.Text(c, "read").Shrink(0).FontSize(14).TextColor(t.MutedForeground)
			})
		}
	})
}
