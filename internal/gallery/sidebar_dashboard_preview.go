package gallery

import (
	_ "embed"
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func (p *sidebarCompositionPreviewState) word(english string) string {
	if p.recipe == "rtl" {
		if translated := sidebarTranslations[p.language][english]; translated != "" {
			return translated
		}
	}
	return english
}

func (p *sidebarCompositionPreviewState) dashboard(host *desktop.Host, draft *sidebarCompositionDraft, props *navigation.SidebarLayoutProps) {
	props.Collapse, props.HideRail = navigation.SidebarIcon, false
	if p.recipe == "rtl" {
		props.Variant = navigation.SidebarFloating
	}
	props.Header = func(ctx *ui.Context) { p.dashboardTeam(ctx, host, draft) }
	props.Footer = func(ctx *ui.Context) { p.dashboardAccount(ctx, host, draft) }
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
		if p.recipe != "create-icon" {
			key, title := item.Key, item.Label
			item.Action = func(ctx *ui.Context) { p.projectMenu(ctx, host, draft, key, title, true) }
			menu := draft.menus[key+"-actions"]
			item.ActionOnHover = menu == nil || !menu.open
		}
	}
	if p.recipe != "create-icon" {
		projects.Items = append(projects.Items, navigation.SidebarItem{Key: "more", Label: p.word("More"), Icon: outlined.MoreHoriz(), Button: true})
	}
	props.Groups = []navigation.SidebarGroup{plat, projects}
}

type sidebarSourceTeam struct {
	key, name, plan string
	icon            *ui.SVG
}

func (p *sidebarCompositionPreviewState) dashboardTeam(c *ui.Context, host *desktop.Host, draft *sidebarCompositionDraft) {
	teams := []sidebarSourceTeam{
		{"acme", p.word("Acme Inc"), p.word("Enterprise"), outlined.ViewSidebar()},
		{"corp", "Acme Corp.", "Startup", outlined.GraphicEq()},
		{"evil", "Evil Corp.", "Free", outlined.Apps()},
	}
	active := teams[0]
	for _, team := range teams {
		if team.key == draft.team && p.recipe != "rtl" {
			active = team
		}
	}
	if p.recipe == "rtl" {
		button := ui.ButtonBase(c).Role(ui.RoleLink)
		navigation.StyleSidebarMenuButton(c, button, navigation.SidebarMenuButtonProps{Label: active.name, Size: navigation.SidebarItemLarge}, func(ctx *ui.Context) {
			sidebarIdentity(ctx, draft, active.name, active.plan, false, func(iconCtx *ui.Context) { sidebarTeamIcon(iconCtx, active.icon) })
		}).FillWidth().MinWidth(0)
		if draft.state.Collapsed && !draft.state.IsMobile() {
			button.Size(32, 32).Padding(0).Center()
		}
		if button.Clicked() {
			draft.last = active.name
		}
		return
	}
	var items []overlay.MenuItem
	for i, team := range teams {
		items = append(items, overlay.MenuItem{Key: team.key, Label: team.name, Icon: team.icon, Group: "Teams", Shortcut: fmt.Sprintf("⌘%d", i+1)})
	}
	items = append(items, overlay.MenuItem{Separator: true}, overlay.MenuItem{Key: "add", Label: "Add team", Icon: outlined.Add()})
	selected := p.menu(c, host, draft, "team", active.name, sidebarMenuPlacement(c, draft, true, false), 224, items, func(ctx *ui.Context) {
		sidebarIdentity(ctx, draft, active.name, active.plan, true, func(iconCtx *ui.Context) { sidebarTeamIcon(iconCtx, active.icon) })
	})
	for _, team := range teams {
		if selected == team.key {
			draft.team = team.key
			c.Invalidate()
		}
	}
}

func sidebarTeamIcon(c *ui.Context, icon *ui.SVG) {
	tokens := theme.TokensOf(c)
	ui.Box(c).Size(32, 32).Shrink(0).Radius(tokens.RadiusMD()).Background(tokens.SidebarPrimary).TextColor(tokens.SidebarPrimaryForeground).Center().Children(func() {
		ui.Icon(c, icon).Size(16, 16).AccessHidden(true)
	})
}

func sidebarIdentity(c *ui.Context, draft *sidebarCompositionDraft, title, subtitle string, chevron bool, icon func(*ui.Context)) {
	icon(c)
	if draft.state.Collapsed && !draft.state.IsMobile() {
		return
	}
	ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
		ui.Text(c, title).FontSize(14).FontWeight(500).SingleLine()
		ui.Text(c, subtitle).FontSize(12).SingleLine()
	})
	if chevron {
		ui.Icon(c, outlined.UnfoldMore()).Size(16, 16).Shrink(0).AccessHidden(true)
	}
}

func (p *sidebarCompositionPreviewState) dashboardAccount(c *ui.Context, host *desktop.Host, draft *sidebarCompositionDraft) {
	items := []overlay.MenuItem{
		{Key: "upgrade", Label: p.word("Upgrade to Pro"), Icon: outlined.WorkspacePremium()}, {Separator: true},
		{Key: "account", Label: p.word("Account"), Icon: outlined.Person()},
		{Key: "billing", Label: p.word("Billing"), Icon: outlined.CreditCard()},
		{Key: "notifications", Label: p.word("Notifications"), Icon: outlined.Notifications()}, {Separator: true},
		{Key: "logout", Label: p.word("Log out"), Icon: outlined.Logout()},
	}
	p.menu(c, host, draft, "account", "shadcn", sidebarMenuPlacement(c, draft, true, true), 224, items, func(ctx *ui.Context) {
		sidebarIdentity(ctx, draft, "shadcn", "m@example.com", true, func(iconCtx *ui.Context) {
			display.Avatar(iconCtx, display.AvatarProps{Label: "shadcn", Image: sidebarSourceAvatar, Size: 32, Fallback: "CN", Decorative: true}).Radius(theme.TokensOf(iconCtx).RadiusMD()).Shrink(0)
		})
	})
}

//go:embed sidebar-assets/shadcn.jpg
var sidebarSourceAvatarBytes []byte

var sidebarSourceAvatar = cardDecodeBitmap(sidebarSourceAvatarBytes)
