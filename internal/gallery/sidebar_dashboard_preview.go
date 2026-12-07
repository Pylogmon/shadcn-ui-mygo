package gallery

import (
	_ "embed"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func (p *sidebarCompositionPreviewState) word(english string) string {
	if signalField(&p.recipe).Get() == "rtl" {
		if translated := sidebarTranslations[signalField(&p.language).Get()][english]; translated != "" {
			return translated
		}
	}
	return english
}

func (p *sidebarCompositionPreviewState) dashboard(host *desktop.Host, draft *sidebarCompositionDraft, props *navigation.SidebarLayoutProps) {
	props.Collapse, props.HideRail = navigation.SidebarIcon, false
	if signalField(&p.recipe).Get() == "rtl" {
		props.Variant = navigation.SidebarFloating
	}
	props.Header = func() { p.dashboardTeam(host, draft) }
	props.Footer = func() { p.dashboardAccount(host, draft) }
	plat := navigation.SidebarGroup{Key: "platform", Label: p.word("Platform")}
	for i, group := range []struct {
		label    string
		icon     *ui.SVG
		children []string
	}{
		{"Playground", outlined.Terminal(), []string{"History", "Starred", "Settings"}},
		{"Models", outlined.SmartToy(), []string{"Genesis", "Explorer", "Quantum"}},
		{"Documentation", outlined.AutoStories(), []string{"Introduction", "Get Started", "Tutorials", "Changelog"}},
		{"Settings", outlined.Settings(), []string{"General", "Team", "Billing", "Limits"}},
	} {
		key := fmt.Sprintf("platform-%d", i)
		item := navigation.SidebarItem{Key: key, Label: p.word(group.label), Icon: group.icon, DefaultOpen: i == 0}
		for j, label := range group.children {
			item.Children = append(item.Children, navigation.SidebarItem{Key: fmt.Sprintf("%s-%d", key, j), Label: p.word(label), Size: navigation.SidebarItemSmall})
		}
		plat.Items = append(plat.Items, item)
	}
	projects := navigation.SidebarGroup{Key: "projects", Label: p.word("Projects"), HideInIcon: true, Items: sidebarSourceProjects(false)[:3]}
	for i := range projects.Items {
		item := &projects.Items[i]
		item.Label = p.word(item.Label)
		if signalField(&p.recipe).Get() != "create-icon" {
			key, title := item.Key, item.Label
			item.Action = func() { p.projectMenu(host, draft, key, title, true) }
			item.ActionOnHover = true
		}
	}
	if signalField(&p.recipe).Get() != "create-icon" {
		projects.Items = append(projects.Items, navigation.SidebarItem{Key: "more", Label: p.word("More"), Icon: outlined.MoreHoriz(), Button: true})
	}
	props.Groups = []navigation.SidebarGroup{plat, projects}
}

type sidebarSourceTeam struct {
	key, name, plan string
	icon            *ui.SVG
}

func (p *sidebarCompositionPreviewState) dashboardTeam(host *desktop.Host, draft *sidebarCompositionDraft) {
	teams := []sidebarSourceTeam{
		{"acme", p.word("Acme Inc"), p.word("Enterprise"), outlined.ViewSidebar()},
		{"corp", "Acme Corp.", "Startup", outlined.GraphicEq()},
		{"evil", "Evil Corp.", "Free", outlined.Apps()},
	}
	teamKey := signalField(&draft.team)
	active := func() sidebarSourceTeam {
		selected := teamKey.Get()
		for _, team := range teams {
			if team.key == selected {
				return team
			}
		}
		return teams[0]
	}
	name := func() string { return active().name }
	plan := func() string { return active().plan }
	if signalField(&p.recipe).Get() == "rtl" {
		team := teams[0]
		button := ui.ButtonBase().Role(ui.RoleLink)
		navigation.StyleSidebarMenuButton(button, navigation.SidebarMenuButtonProps{Label: team.name, Size: navigation.SidebarItemLarge}, func() {
			sidebarIdentity(draft, func() string { return team.name }, func() string { return team.plan }, false, func() { sidebarTeamIcon(team.icon) })
		}).Style(s.Width(s.Fill), s.MinWidth(0),
			s.When(func() bool { return draft.state.Collapsed.Get() && !draft.state.IsMobile() },
				s.Width(32), s.Height(32), s.Padding(0), s.Align(s.Center), s.Justify(s.Center)))
		button.OnClick(func() {
			signalField(&draft.last).Set(team.name)
		})
		return
	}
	var items []overlay.MenuItem
	for i, team := range teams {
		items = append(items, overlay.MenuItem{Key: team.key, Label: team.name, Icon: team.icon, Group: "Teams", Shortcut: fmt.Sprintf("⌘%d", i+1)})
	}
	items = append(items, overlay.MenuItem{Separator: true}, overlay.MenuItem{Key: "add", Label: "Add team", Icon: outlined.Add()})
	p.menu(host, draft, "team", name(), sidebarMenuPlacement(draft, true, false), 224, items, func() {
		sidebarIdentity(draft, name, plan, true, func() {
			ui.DynamicOn(func() *ui.SVG { return active().icon }, sidebarTeamIcon)
		})
	}, func(selected string) {
		for _, team := range teams {
			if selected == team.key {
				teamKey.Set(team.key)
				return
			}
		}
	}).Label(name)
}

func sidebarTeamIcon(icon *ui.SVG) {
	tokens := theme.TokensOf()
	ui.Box().Style(s.Width(32), s.Height(32), s.NoShrink(true), s.Radius(tokens.RadiusMD()), s.Background(tokens.SidebarPrimary), s.TextColor(tokens.SidebarPrimaryForeground), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Icon(icon).Style(s.Width(16), s.Height(16)).AccessHidden(true)
	})
}

func sidebarIdentity(draft *sidebarCompositionDraft, title, subtitle func() string, chevron bool, icon func()) {
	icon()
	compact := func() bool { return draft.state.Collapsed.Get() && !draft.state.IsMobile() }
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Hidden(compact).AccessHidden(true).Children(func() {
		ui.Text(title).Style(s.FontSize(14), s.FontWeight(500), s.SingleLine(true))
		ui.Text(subtitle).Style(s.FontSize(12), s.SingleLine(true))
	})
	if chevron {
		ui.Icon(outlined.UnfoldMore()).Style(s.Width(16), s.Height(16), s.NoShrink(true)).Hidden(compact).AccessHidden(true)
	}
}

func (p *sidebarCompositionPreviewState) dashboardAccount(host *desktop.Host, draft *sidebarCompositionDraft) {
	items := []overlay.MenuItem{
		{Key: "upgrade", Label: p.word("Upgrade to Pro"), Icon: outlined.WorkspacePremium()}, {Separator: true},
		{Key: "account", Label: p.word("Account"), Icon: outlined.Person()},
		{Key: "billing", Label: p.word("Billing"), Icon: outlined.CreditCard()},
		{Key: "notifications", Label: p.word("Notifications"), Icon: outlined.Notifications()}, {Separator: true},
		{Key: "logout", Label: p.word("Log out"), Icon: outlined.Logout()},
	}
	p.menu(host, draft, "account", "shadcn", sidebarMenuPlacement(draft, true, true), 224, items, func() {
		sidebarIdentity(draft, func() string { return "shadcn" }, func() string { return "m@example.com" }, true, func() {
			display.Avatar(display.AvatarProps{Label: "shadcn", Image: sidebarSourceAvatar, Size: 32, Fallback: "CN", Decorative: true}).Style(s.Radius(theme.TokensOf().RadiusMD()), s.NoShrink(true))
		})
	})
}

//go:embed sidebar-assets/shadcn.jpg
var sidebarSourceAvatarBytes []byte

var sidebarSourceAvatar = cardDecodeBitmap(sidebarSourceAvatarBytes)
