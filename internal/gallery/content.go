package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

var contentFile = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6M8 13h8M8 17h5"/></svg>`))
var contentInbox = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m4 4-3 12v4a1 1 0 0 0 1 1h20a1 1 0 0 0 1-1v-4L20 4zM1 16h6l2 3h6l2-3h6"/></svg>`))
var contentWarning = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 3 2 21h20zM12 9v5M12 18h.01"/></svg>`))
var contentClose = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="m6 6 12 12M18 6 6 18"/></svg>`))
var contentExternal = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 3h6v6M21 3l-9 9M10 3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-5"/></svg>`))

func (s *State) contentHeader(title, description string) func() {
	return func() {
		display.CardTitle(tr(title), display.CardSmall)
		display.CardDescription(tr(description))
	}
}

func (s *State) contents() {
	action := signalField(&s.contentAction)
	pinned := signalField(&s.contentPinned)
	s.heading("Content, with context.", "Useful status, clear actions and room for your next idea.")
	columns(func() {
		display.CardWith(display.CardProps{Size: display.CardSmall}, display.CardSlots{
			Header: s.contentHeader("Badges", "Small details for status and navigation."),
			Content: func() {

				ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
					for i, label := range []string{"Default", "Secondary", "Outline", "Soft", "Ghost", "Link"} {
						display.Badge(tr(label), display.BadgeVariant(i)).Key(i)
					}
				})
				ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
					display.BadgeWith(tr("Remove filter"), display.BadgeProps{Variant: display.BadgeOutline, Button: true, EndIcon: contentClose, OnActivate: func() { action.Set("Filter removed") }})
					display.BadgeWith(tr("Badge documentation"), display.BadgeProps{Variant: display.BadgeLink, URL: "https://ui.shadcn.com/docs/components/badge", EndIcon: contentExternal})
				})
			},
		})
		display.CardWith(display.CardProps{Size: display.CardSmall}, display.CardSlots{
			Header: s.contentHeader("Notices", "Context, recovery and a way to continue."),
			Content: func() {
				display.AlertWith(display.AlertProps{Title: tr("Your changes are saved"), Description: tr("Your workspace is ready for the next idea."), Icon: avatarCheck}, display.AlertSlots{
					Action: func() {
						control.Button(tr("Undo"), control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall}).OnClick(func() {
							action.Set("Changes restored")
						})
					},
				})
				display.AlertWith(display.AlertProps{Title: tr("Unable to upload file"), Description: tr("Check the connection and try again."), Destructive: true, Icon: contentWarning}, display.AlertSlots{
					Action: func() {
						control.Button(tr("Retry"), control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall}).OnClick(func() {
							action.Set("Upload queued")
						})
					},
				})
				ui.Show(func() bool { return !signalField(&s.contentDismissed).Get() }, func() {
					display.AlertWith(display.AlertProps{Title: tr("A new update is available"), Description: tr("You can install it when you are ready.")}, display.AlertSlots{
						Action: func() {
							control.Button("", control.ButtonProps{Label: tr("Dismiss update"), Variant: control.Ghost, Size: control.IconExtraSmall, Icon: contentClose}).OnClick(func() {
								signalField(&s.contentDismissed).Set(true)
							})
						},
					})
				}, func() {
					control.Button(tr("Restore notice"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() { signalField(&s.contentDismissed).Set(false) })
				})
			},
		})
	}, func() {
		display.CardWith(display.CardProps{Size: display.CardSmall}, display.CardSlots{
			Header: s.contentHeader("Project files", "Open a file or choose its own action."),
			Content: func() {
				display.ItemGroup(display.ItemGroupProps{Label: tr("Workspace files"), Items: []display.ItemProps{
					{Key: "report", Title: tr("Quarterly report"), Description: tr("PDF · updated today"), Variant: display.ItemOutline, Size: display.ItemSmall,
						Media:   &display.ItemMediaProps{Variant: display.ItemMediaIcon, Icon: contentFile},
						Primary: &display.ItemPrimary{Label: tr("Open quarterly report"), OnActivate: func() { action.Set("Opened quarterly report") }},
						Actions: func() {
							label := func() string {
								if pinned.Get() {
									return tr("Unpin report")
								}
								return tr("Pin report")
							}
							control.Button("", control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall}).Label(label).OnClick(func() {
								pinned.Update(func(on bool) bool { return !on })
							}).Children(func() {
								ui.Text(label).Style(style.SingleLine(true))
							})
						},
					},
					{Key: "resources", Title: tr("Design resources"), Description: tr("Shared with your team"), Variant: display.ItemMuted, Size: display.ItemExtraSmall,
						Media:   &display.ItemMediaProps{Variant: display.ItemMediaImage, Image: avatarPortrait, Label: tr("Resource artwork")},
						Primary: &display.ItemPrimary{Kind: display.ItemPrimaryLink, Label: tr("Open component documentation"), URL: "https://ui.shadcn.com/docs/components/item"},
						Actions: func() { display.Badge(tr("Shared"), display.BadgeSecondary) },
					},
					{Key: "archive", Title: tr("Archived workspace"), Description: tr("This workspace is currently unavailable."), Size: display.ItemExtraSmall, Disabled: true,
						Primary: &display.ItemPrimary{Label: tr("Open archived workspace")}},
				}})
			},
		})
		display.CardWith(display.CardProps{Size: display.CardSmall}, display.CardSlots{
			Header: s.contentHeader("Empty states", "A helpful starting point for something new."),
			Content: func() {
				padding := float32(20)
				display.EmptyWith(display.EmptyProps{Title: tr("No projects yet"), Description: tr("Create a project to get started."), Icon: contentInbox, MediaVariant: display.EmptyMediaIcon, Bordered: true, Padding: &padding}, display.EmptySlots{
					Content: func() {
						control.Input(signalField(&s.contentProject), control.InputProps{Label: tr("New project name"), Placeholder: tr("Project name")}).Style(style.Width(style.Percent(75)), style.TextAlign(style.Start))
						control.Button(tr("Create project"), control.ButtonProps{Size: control.Small}).OnClick(func() {
							if signalField(&s.contentProject).Get() == "" {
								action.Set("Enter a project name to continue")
							} else {
								action.Set("Created project: " + signalField(&s.contentProject).Get())
							}
						})
					},
				})
			},
		})
	})
	alert, empty := s.statusCompositions.view(s.Popovers, s.Config.NativeMenus)
	s.revealComponent("alert", alert)
	s.revealComponent("empty", empty)
	s.componentPreview("item", func() {
		s.itemCompositions.nativeSource = s.nativeMenus
		s.itemCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("badge", func() { s.badgeCompositions.view(s.Popovers, s.Config.NativeMenus) })
	ui.Show(func() bool { return action.Get() != "" }, func() {
		ui.Text(action).Style(style.FontSize(14)).Role(ui.RoleStatus)
	})
}
