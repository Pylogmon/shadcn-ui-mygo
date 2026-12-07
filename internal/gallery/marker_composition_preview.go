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
	router        *ui.Router
	accordion     *ui.Signal[bool]
	reveal        bool
	drawer        *ui.Signal[bool]
	drawerTrigger ui.Element
}

type markerRecipeMount struct{ draft *markerCompositionDraft }

func (m *markerRecipeMount) Close() error {
	signalField(&m.draft.drawer).Set(false)

	return nil
}

func (p *markerCompositionPreviewState) view(host *desktop.Host, native bool, queue *overlay.ToasterState) {
	p.sourceRecipePicker.view(host, native, "source-marker", "Marker compositions", "Marker configuration", "", markerRecipes, func() {
		if p.drafts == nil {
			p.drafts = make(map[string]*markerCompositionDraft)
		}
		draft := p.drafts[signalField(&p.recipe).Peek()]
		if draft == nil {
			draft = &markerCompositionDraft{}
			switch signalField(&p.recipe).Peek() {
			case "link-button", "link-usage", "accessibility", "create-markers", "create-separator":
				draft.router = newRoutePreviewRouter("/marker-" + signalField(&p.recipe).Get())
			}
			p.drafts[p.recipe.Peek()] = draft
		}
		width, gap, vertical := float32(384), float32(32), float32(48)
		switch signalField(&p.recipe).Peek() {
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
		root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(width), s.AlignSelf(s.Center))
		owner := new(markerRecipeMount{draft})
		ui.OnCleanup(func() { owner.Close() })
		root.Children(func() {
			draw := func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap), s.Padding(vertical, 0, vertical, 0)).Children(func() {
					p.draw(draft, queue)
				})
			}
			if draft.router == nil {
				draw()
				return
			}
			draft.router.View(func(route *ui.Route) {
				if route.Path() == "/files" {
					draft.fileRoute(route)
				} else {
					draw()
				}
			}).Style(s.Grow(0))
			if draft.reveal {
				draft.reveal = false
				root.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
			}
		})
	})
}

func (p *markerCompositionPreviewState) draw(draft *markerCompositionDraft, queue *overlay.ToasterState) {

	switch signalField(&p.recipe).Peek() {
	case "demo":
		conversation.Marker("Switched to a new branch", conversation.MarkerProps{Icon: outlined.AccountTree()})
		markerRecipeSpinner("Thinking...", conversation.MarkerProps{Shimmer: true})
		conversation.Marker("Conversation compacted", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
		conversation.Marker("Explored 4 files", conversation.MarkerProps{Icon: outlined.Search()})
	case "usage":
		conversation.Marker("Explored 4 files", conversation.MarkerProps{Icon: outlined.Check()})
	case "variants":
		conversation.Marker("A default marker for inline notes.", conversation.MarkerProps{})
		conversation.Marker("A separator marker", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
		conversation.Marker("A border marker for row boundaries.", conversation.MarkerProps{Variant: conversation.MarkerBorder})
	case "status":
		markerRecipeSpinner("Compacting conversation", conversation.MarkerProps{})
		markerRecipeSpinner("Running tests", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
	case "shimmer":
		conversation.Marker("Thinking...", conversation.MarkerProps{Status: true, Label: "Thinking...", Shimmer: true})
		conversation.Marker("Reading 4 files", conversation.MarkerProps{Status: true, Label: "Reading 4 files", Shimmer: true, Variant: conversation.MarkerSeparator})
	case "separator":
		for _, label := range []string{"Today", "Worked for 42s", "Conversation compacted"} {
			conversation.Marker(label, conversation.MarkerProps{Variant: conversation.MarkerSeparator}).Key(label)
		}
	case "border", "create-border":
		conversation.Marker("Switched to release-candidate", conversation.MarkerProps{Variant: conversation.MarkerBorder, Icon: outlined.AccountTree()})
		conversation.Marker("Reviewed 8 related files", conversation.MarkerProps{Variant: conversation.MarkerBorder, Icon: outlined.Search()})
		conversation.Marker("Opened implementation notes", conversation.MarkerProps{Variant: conversation.MarkerBorder, Icon: outlined.Description()})
	case "icon":
		conversation.Marker("Switched to a new branch", conversation.MarkerProps{Icon: outlined.AccountTree()})
		conversation.Marker("Explored 4 files", conversation.MarkerProps{Variant: conversation.MarkerSeparator, Icon: outlined.Search()})
		conversation.Marker("Syncing completed", conversation.MarkerProps{Icon: outlined.FactCheck()}).Style(s.Direction(s.Vertical))
	case "link-button":
		draft.link("View the pull request", "#links-and-buttons", outlined.AccountTree())
		conversation.Marker("Revert this change", conversation.MarkerProps{Icon: outlined.History(),
			Trigger: &conversation.MarkerTrigger{Kind: conversation.MarkerButton, OnActivate: func() {
				queue.Show(ui.Toast{Title: "You clicked the revert button"}, toastSourceOptions(false))
			}},
		})
	case "link-usage":
		draft.link("View the pull request", "#", nil)
	case "accessibility":
		markerRecipeSpinner("Compacting conversation", conversation.MarkerProps{})
		conversation.Marker("Today", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
		conversation.Marker("Opened implementation notes", conversation.MarkerProps{Variant: conversation.MarkerBorder, Icon: outlined.Description()})
		conversation.MarkerWith(conversation.MarkerProps{Label: "Synced"}, func() {
			conversation.MarkerIcon(outlined.Check())
		}).Role(ui.RoleGroup)
		draft.link("Explored 4 files", "/files", outlined.Description())
	case "create-markers":
		markerRecipeCreateMarkers(draft, queue)
	case "create-separator":
		markerRecipeCreateSeparator(draft)
	case "create-accordion":
		markerRecipeAccordion(draft)
	case "create-drawer":
		markerRecipeDrawer(draft)
	}
}

func markerRecipeSpinner(text string, props conversation.MarkerProps) {
	props.Status, props.Label = true, text
	conversation.MarkerWith(props, func() {
		conversation.MarkerIcon(nil, conversation.MarkerIconProps{Content: func() {
			display.Spinner(display.SpinnerProps{Decorative: true})
		}})
		conversation.MarkerContent(func() {
			conversation.MarkerText(text, conversation.MarkerTextProps{Shimmer: props.Shimmer})
		})
	})
}

func (d *markerCompositionDraft) link(title, target string, icon *ui.SVG) {
	conversation.Marker(title, conversation.MarkerProps{Icon: icon, Trigger: &conversation.MarkerTrigger{
		Kind: conversation.MarkerAnchor, URL: target,
	}}).OnChange(func() {
		d.reveal = true
	})
}

func markerRecipeCreateMarkers(draft *markerCompositionDraft, queue *overlay.ToasterState) {
	conversation.Marker("A default marker", conversation.MarkerProps{})
	conversation.Marker("Marker with icon", conversation.MarkerProps{Icon: outlined.Description()})
	markerRecipeSpinner("Marker with a spinner", conversation.MarkerProps{})
	markerRecipeSpinner("Marker with shimmer effect", conversation.MarkerProps{Shimmer: true})
	conversation.Marker("Thinking...", conversation.MarkerProps{Label: "Thinking...", Status: true, Shimmer: true})
	draft.link("Marker as a link", "#", outlined.AccountTree())
	conversation.MarkerWith(conversation.MarkerProps{Label: "Marker as a button", Trigger: &conversation.MarkerTrigger{
		Kind: conversation.MarkerButton, OnActivate: func() {
			queue.Show(ui.Toast{Title: "You clicked the button"}, toastSourceOptions(false))
		},
	}}, func() {
		conversation.MarkerIcon(outlined.Schedule())
		conversation.MarkerContent(func() { conversation.MarkerText("Marker as a button") }).Style(s.Grow(1))
		conversation.MarkerIcon(outlined.ChevronRight())
	})
	conversation.Marker("Rhea joined the chat", conversation.MarkerProps{Icon: outlined.AccountCircle()})
	conversation.MarkerWith(conversation.MarkerProps{}, func() {
		conversation.MarkerContent(func() {
			ui.RichText(func() {
				conversation.MarkerText("Olivia Rose").Style(s.FontWeight(500))
				conversation.MarkerText(" left the chat")
			})
		})
	}).Style(s.Justify(s.Center))
	conversation.Marker("Marker with icon at the top", conversation.MarkerProps{Icon: outlined.Description()}).Style(s.Direction(s.Vertical))
}

func markerRecipeCreateSeparator(draft *markerCompositionDraft) {
	separator := conversation.MarkerProps{Variant: conversation.MarkerSeparator}
	conversation.Marker("Worked for 42s", separator)
	markerRecipeSpinner("Compacting conversation", separator)
	conversation.Marker("Reading 4 files", conversation.MarkerProps{Status: true, Label: "Reading 4 files", Shimmer: true, Variant: conversation.MarkerSeparator})
	conversation.Marker("Conversation compacted", conversation.MarkerProps{Icon: outlined.Check(), Variant: conversation.MarkerSeparator})
	conversation.MarkerWith(separator, func() {
		conversation.MarkerContent(func() {
			ui.RichText(func() {
				conversation.MarkerText("With a ")
				conversation.MarkerLink("link to learn more", "#").OnClick(func() {
					draft.reveal = true
				})
			})
		})
	})
	conversation.MarkerWith(separator, func() {
		conversation.MarkerContent(func() {
			control.Button("Button", control.ButtonProps{Variant: control.Outline, Icon: outlined.AccountTree()})
		})
	})
}

func markerRecipeAccordion(draft *markerCompositionDraft) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(288), s.Justify(s.Center)).Children(func() {
		display.Accordion(display.AccordionProps{Single: true, Items: []display.AccordionItem{{
			Key: "elapsed", Title: "Worked for 42s", Open: signalField(&draft.accordion),
			Trigger: func() {
				conversation.Marker("Worked for 42s", conversation.MarkerProps{Icon: outlined.Schedule()})
			},
			Content: func() {
				ui.Text("The user asked for a list of all the files in the current directory. The assistant responded with a list of all the files in the current directory.").
					Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
			},
		}}})
	})
}

func markerRecipeDrawer(draft *markerCompositionDraft) {
	conversation.MarkerWith(conversation.MarkerProps{Variant: conversation.MarkerSeparator}, func() {
		conversation.MarkerContent(func() {
			control.Button("Explored 4 files", control.ButtonProps{Variant: control.Outline, Icon: outlined.Search()}).
				Ref(&draft.drawerTrigger).OnClick(func() {
				signalField(&draft.drawer).Set(true)
			})
		})
	})
	overlay.Drawer(signalField(&draft.drawer), overlay.DrawerProps{Title: "File Activity", Description: "Files read while preparing the response.",
		Side: overlay.Right, HideClose: true, ReturnFocus: &draft.drawerTrigger, Footer: func() {
			control.Button(tr("Close"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
				signalField(&draft.drawer).Set(false)
			})
		},
	}, func() { markerRecipeFiles() })
}

func (d *markerCompositionDraft) fileRoute(route *ui.Route) {
	route.Title("File Activity")
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12)).Children(func() {
		display.Typography("File Activity", display.H3)
		markerRecipeFiles()
		control.Button(tr("Back"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Style(s.AlignSelf(s.Start)).OnClick(func() {
			d.router.Back()
		})
	})
}

func markerRecipeFiles() {
	t := theme.TokensOf()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12)).Role(ui.RoleList).Children(func() {
		for _, file := range []string{"app/chat/page.tsx", "components/message.tsx", "lib/ai.ts"} {
			ui.Row().Key(file).Role(ui.RoleListItem).Label(file).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(8, 12), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(t.Border), s.Radius(t.RadiusMD()), s.Gap(16)).Children(func() {
				ui.Text(file).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.FontSize(14))
				ui.Text("read").Style(s.NoShrink(true), s.FontSize(14), s.TextColor(t.MutedForeground))
			})
		}
	})
}
