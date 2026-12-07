package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
)

func (s *State) sidebarPreview() {
	if signalField(&s.sidebarRoute).Get() == "" {
		signalField(&s.sidebarRoute).Set("home")
	}
	display.CardWith(display.CardProps{Label: tr("Workspace sidebar preview"), Size: display.CardSmall, ContentBleed: true}, display.CardSlots{
		Title: tr("Workspace sidebar"), Description: tr("Collapse to icons or resize the preview to use mobile navigation."),
		Content: func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(340), style.Overflow(style.Clip)).Children(func() {
				_, err := navigation.SidebarWith(s.Popovers, "preview-workspace-sidebar", signalField(&s.sidebarRoute), &s.Sidebar,
					navigation.SidebarLayoutProps{
						Label: tr("Project workspace"), ContentLabel: "Workspace content", Variant: navigation.SidebarInset, Collapse: navigation.SidebarIcon, Width: 208,
						InWindowTooltips: s.Popovers == nil,
						Header: func() {
							compact, full := tr("AC"), tr("Acme Studio")
							ui.Text(func() string {
								if s.Sidebar.Collapsed.Get() && !s.Sidebar.IsMobile() {
									return compact
								}
								return full
							}).Style(style.FontWeight(600), style.SingleLine(true))
						},
						Footer: func() {
							ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
								display.Avatar(display.AvatarProps{Label: "Sofia Davis", Fallback: "SD", Scale: display.AvatarSmall})
								ui.Show(func() bool { return !s.Sidebar.Collapsed.Get() || s.Sidebar.IsMobile() }, func() {
									ui.Text("Sofia Davis").Style(style.FontSize(12), style.SingleLine(true))
								})
							})
						},
						Items: []navigation.SidebarItem{
							{Key: "home", Label: tr("Home"), Group: tr("Workspace")},
							{Key: "inbox", Label: tr("Inbox"), Badge: "4"},
							{Key: "projects", Label: tr("Projects"), DefaultOpen: true, Children: []navigation.SidebarItem{{Key: "website", Label: tr("Website")}, {Key: "mobile", Label: tr("Mobile app")}}},
							{Key: "settings", Label: tr("Settings"), Group: tr("Account")},
						},
					}, func() {
						ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Gap(12)).Children(func() {
							display.Typography(tr("Your workspace"), display.H3)
							selected := tr("Selected: ")
							ui.Text(func() string { return selected + s.sidebarRoute.Get() }).Style(style.FontSize(14))
							control.Field(control.FieldProps{Label: tr("Workspace owner")}, func() ui.Element {
								return control.Input(signalField(&s.Name), control.InputProps{})
							})
							ui.Text(tr("Press ⌘/Ctrl+B here to toggle navigation.")).Style(style.FontSize(12))
						})
					})
				if err != nil {
					s.popupError(err)
				}
			})
		},
	})
}
