package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type sidebarCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*sidebarCompositionDraft
}

type sidebarCompositionDraft struct {
	state                      navigation.SidebarState
	selected, last             string
	team, version, query, mail string
	mailError                  string
	loadUntil                  time.Time
	desktopOpen                bool
	menus                      map[string]*sidebarCompositionMenu
}

type sidebarCompositionMenu struct {
	open  bool
	state desktop.MenuState
}

const sidebarCompositionKey = "source-sidebar"

var sidebarCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Sidebar demo (docs)"},
	{Value: "usage", Label: "Sidebar usage (docs)"},
	{Value: "header", Label: "Sidebar Header (docs)"},
	{Value: "footer", Label: "Sidebar Footer (docs)"},
	{Value: "group", Label: "Sidebar Group (docs)"},
	{Value: "group-action", Label: "Sidebar Group Action (docs)"},
	{Value: "group-collapsible", Label: "Collapsible Sidebar Group (docs)"},
	{Value: "menu", Label: "Sidebar Menu (docs)"},
	{Value: "menu-action", Label: "Sidebar Menu Action (docs)"},
	{Value: "menu-badge", Label: "Sidebar Menu Badge (docs)"},
	{Value: "menu-sub", Label: "Sidebar Submenu (docs)"},
	{Value: "menu-collapsible", Label: "Collapsible Sidebar Menu (docs)"},
	{Value: "rsc", Label: "Sidebar Loading (docs)"},
	{Value: "controlled", Label: "Controlled Sidebar (docs)"},
	{Value: "rtl", Label: "Translated Sidebar"},
	{Value: "mobile-swipe", Label: "Mobile Sidebar Swipe"},
	{Value: "create-default", Label: "Create: Standard Sidebar"},
	{Value: "create-inset", Label: "Create: Inset Sidebar"},
	{Value: "create-floating", Label: "Create: Floating Sidebar"},
	{Value: "create-icon", Label: "Create: Icon Sidebar"},
}

func (p *sidebarCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	if p.native != native && host != nil {
		for recipe, draft := range p.drafts {
			for key := range draft.menus {
				host.Close(sidebarCompositionKey + "-" + recipe + "-" + key)
			}
		}
	}
	p.sourceRecipePicker.view(c, host, native, sidebarCompositionKey, "Sidebar compositions", "Sidebar configuration", "Sidebar language", sidebarCompositionRecipes, func(child *ui.Context) {
		if p.drafts == nil {
			p.drafts = make(map[string]*sidebarCompositionDraft)
		}
		draft := p.drafts[p.recipe]
		if draft == nil {
			draft = &sidebarCompositionDraft{desktopOpen: true, menus: make(map[string]*sidebarCompositionMenu)}
			p.drafts[p.recipe] = draft
		}
		p.draw(child, host, draft)
	})
}

func (p *sidebarCompositionPreviewState) draw(c *ui.Context, host *desktop.Host, draft *sidebarCompositionDraft) {
	tokens := theme.TokensOf(c)
	preview := ui.Box(c).FillWidth().MinWidth(0).Height(460).Clip().Border(1, tokens.Border).Radius(tokens.RadiusLG())
	preview.Children(func() {
		props := navigation.SidebarLayoutProps{
			Label: tr(c, "Source sidebar"), ContentLabel: tr(c, "Sidebar main content"), HideRail: true, HideTrigger: true, HideMobileClose: true,
		}
		p.configure(c, host, draft, &props)
		if p.recipe == "controlled" {
			props.DesktopOpen = &draft.desktopOpen
			props.OnDesktopOpenChange = func(open bool) { draft.desktopOpen = open }
		}
		_, err := navigation.SidebarWith(c, host, sidebarCompositionKey+"-"+p.recipe, &draft.selected, &draft.state, props, func(ctx *ui.Context) {
			bar := ui.Row(ctx).Height(48).PaddingX(16).AlignItems(ui.Center)
			if p.recipe == "create-inset" || p.recipe == "create-floating" || p.recipe == "create-icon" {
				bar.BorderWidth(0, 0, 1, 0).BorderColor(theme.TokensOf(ctx).Border)
			}
			bar.Children(func() { p.trigger(ctx, &draft.state) })
			if p.recipe == "mobile-swipe" {
				ui.Text(ctx, tr(ctx, "Swipe in from the sidebar edge to open. Swipe the panel back toward the same edge to close.")).PaddingX(16)
			}
			if draft.last != "" {
				ui.Text(ctx, draft.last).Role(ui.RoleStatus).FontSize(14).PaddingX(16)
			}
			if strings.HasPrefix(p.recipe, "create-") {
				sidebarCreateMain(ctx, draft.state.IsMobile())
			}
		})
		if err != nil {
			p.popupError = err.Error()
		}
	})
}

func (p *sidebarCompositionPreviewState) trigger(c *ui.Context, state *navigation.SidebarState) {
	label, glyph := tr(c, "Toggle sidebar"), outlined.LeftPanelClose()
	if c.Direction() == ui.RightToLeft {
		glyph = outlined.RightPanelClose()
	}
	control := p.recipe == "controlled"
	if control {
		label = tr(c, "Close Sidebar")
		if state.Collapsed && !state.IsMobile() || state.IsMobile() && !state.MobileOpen {
			label = tr(c, "Open Sidebar")
			glyph = outlined.LeftPanelOpen()
			if c.Direction() == ui.RightToLeft {
				glyph = outlined.RightPanelOpen()
			}
		}
	}
	button := navigation.SidebarTriggerWith(c, state, label, func(child *ui.Context) {
		ui.Icon(child, glyph).Size(16, 16).AccessHidden(true)
		if control {
			ui.Text(child, label).FontSize(14).SingleLine()
		}
	})
	if control {
		button.Width(134).Gap(8)
	}
}

func (p *sidebarCompositionPreviewState) configure(c *ui.Context, host *desktop.Host, draft *sidebarCompositionDraft, props *navigation.SidebarLayoutProps) {
	helps := []navigation.SidebarItem{{Key: "support", Label: "Support", Icon: outlined.Support(), Button: true}, {Key: "feedback", Label: "Feedback", Icon: outlined.Send(), Button: true}}
	projects := func() navigation.SidebarGroup {
		return navigation.SidebarGroup{Key: "projects", Label: "Projects", Items: sidebarSourceProjects(false)}
	}
	switch p.recipe {
	case "demo", "rtl", "create-icon":
		p.dashboard(host, draft, props)
	case "create-default", "create-floating", "create-inset":
		p.createSidebar(host, draft, props)
	case "usage":
		props.Groups = []navigation.SidebarGroup{{Key: "first"}, {Key: "second"}}
	case "header", "footer":
		footer := p.recipe == "footer"
		if footer {
			props.Footer = func(ctx *ui.Context) { p.sampleMenu(ctx, host, draft, true) }
		} else {
			props.Header = func(ctx *ui.Context) { p.sampleMenu(ctx, host, draft, false) }
		}
	case "group", "group-collapsible":
		props.Groups = []navigation.SidebarGroup{{Key: "help", Label: "Help", Items: helps, Collapsible: p.recipe == "group-collapsible", DefaultOpen: true}}
	case "group-action":
		section := projects()
		section.Items = section.Items[:3]
		section.Action = func(ctx *ui.Context) {
			if control.Button(ctx, "", control.ButtonProps{Variant: control.Ghost, Size: control.IconExtraSmall, Icon: outlined.Add(), Label: "Add Project"}).Clicked() {
				overlay.Toast(ctx, ui.Toast{Title: "You clicked the group action!"})
			}
		}
		props.Groups = []navigation.SidebarGroup{section}
	case "menu", "controlled":
		props.Groups = []navigation.SidebarGroup{projects()}
	case "mobile-swipe":
		mobile := true
		props.Mobile, props.MobileSwipe = &mobile, true
		props.HideMobileClose = false
		props.Groups = []navigation.SidebarGroup{projects()}
	case "menu-action":
		section := projects()
		for i := range section.Items {
			item := &section.Items[i]
			key, label := item.Key, item.Label
			item.Action = func(ctx *ui.Context) { p.projectMenu(ctx, host, draft, key, label, false) }
		}
		props.Groups = []navigation.SidebarGroup{section}
	case "menu-badge":
		props.Groups = []navigation.SidebarGroup{{Key: "projects", Label: "Projects", Items: sidebarSourceProjects(true)}}
	case "menu-sub", "menu-collapsible":
		props.Items = sidebarSourceDocs(p.recipe == "menu-sub")
	case "rsc":
		section := projects()
		if draft.loadUntil.IsZero() {
			draft.loadUntil = c.Now().Add(3 * time.Second)
		}
		if remaining := draft.loadUntil.Sub(c.Now()); remaining > 0 {
			c.After(remaining)
			section.Items, section.Content = nil, sidebarLoadingRows
		}
		props.Groups = []navigation.SidebarGroup{section}
	}
}

func sidebarLoadingRows(c *ui.Context) {
	ui.Column(c).FillWidth().Gap(4).Role(ui.RoleGroup).Label("Loading projects").Busy(true).Children(func() {
		for i, width := range []float32{62, 77, 54, 83, 69} {
			ui.Row(c.Key(i)).FillWidth().Height(32).AlignItems(ui.Center).Gap(8).PaddingX(8).Children(func() {
				display.Skeleton(c, display.SkeletonProps{Width: 16, Height: 16})
				display.Skeleton(c, display.SkeletonProps{Height: 12}).WidthPercent(width)
			})
		}
	})
}

func (p *sidebarCompositionPreviewState) sampleMenu(c *ui.Context, host *desktop.Host, draft *sidebarCompositionDraft, footer bool) {
	key, label, placement, icon := "workspace", "Select Workspace", mygo.PlacementBottomStart, outlined.ExpandMore()
	items := []overlay.MenuItem{{Key: "acme", Label: "Acme Inc"}, {Key: "corp", Label: "Acme Corp."}}
	if footer {
		key, label, placement, icon = "username", "Username", mygo.PlacementTopStart, outlined.ExpandLess()
		items = []overlay.MenuItem{{Key: "account", Label: "Account"}, {Key: "billing", Label: "Billing"}, {Key: "logout", Label: "Sign out"}}
	}
	p.menu(c, host, draft, key, label, placement, 240, items, func(ctx *ui.Context) {
		ui.Text(ctx, label).Grow(1).MinWidth(0).SingleLine()
		ui.Icon(ctx, icon).Size(16, 16).AccessHidden(true)
	})
}

func (p *sidebarCompositionPreviewState) projectMenu(c *ui.Context, host *desktop.Host, draft *sidebarCompositionDraft, key, title string, dashboard bool) {
	label := trf(c, "More options for %s", title)
	items := []overlay.MenuItem{{Key: "edit", Label: "Edit Project"}, {Key: "delete", Label: "Delete Project"}}
	if dashboard {
		items = []overlay.MenuItem{
			{Key: "view", Label: p.word("View Project"), Icon: outlined.Folder()},
			{Key: "share", Label: p.word("Share Project"), Icon: outlined.Share()}, {Separator: true},
			{Key: "delete", Label: p.word("Delete Project"), Icon: outlined.Delete()},
		}
	}
	p.menu(c, host, draft, key+"-actions", label, sidebarMenuPlacement(c, draft, dashboard, false), 192, items, nil)
}

func sidebarMenuPlacement(c *ui.Context, draft *sidebarCompositionDraft, responsive, end bool) mygo.Placement {
	rtl := c.Direction() == ui.RightToLeft
	if responsive && draft.state.IsMobile() {
		if end != rtl {
			return mygo.PlacementBottomEnd
		}
		return mygo.PlacementBottomStart
	}
	if rtl {
		if end {
			return mygo.PlacementLeftEnd
		}
		return mygo.PlacementLeftStart
	}
	if end {
		return mygo.PlacementRightEnd
	}
	return mygo.PlacementRightStart
}

// A nil face is the independent overflow trigger beside a route.
func (p *sidebarCompositionPreviewState) menu(c *ui.Context, host *desktop.Host, draft *sidebarCompositionDraft, key, label string, placement mygo.Placement, width float32, items []overlay.MenuItem, face func(*ui.Context)) string {
	c = c.Key(key)
	mount := draft.menus[key]
	if mount == nil {
		mount = &sidebarCompositionMenu{}
		draft.menus[key] = mount
	}
	style := func(button ui.Element) {
		if face == nil {
			navigation.StyleSidebarMenuAction(c, button, label, outlined.MoreHoriz())
			return
		}
		size := navigation.SidebarItemDefault
		if key == "team" || key == "account" || key == "docs-version" {
			size = navigation.SidebarItemLarge
		}
		navigation.StyleSidebarMenuButton(c, button, navigation.SidebarMenuButtonProps{Label: label, Size: size}, face).FillWidth().MinWidth(0)
		if draft.state.Collapsed && !draft.state.IsMobile() {
			button.Size(32, 32).Padding(0).Center()
		}
	}
	var selected string
	var err error
	if p.native {
		selected, err = desktop.NativeMenu(c, overlay.MenuProps{Items: items}, style)
	} else {
		button := ui.ButtonBase(c)
		style(button)
		selected, err = desktop.Menu(c, host, sidebarCompositionKey+"-"+p.recipe+"-"+key, button, &mount.open, &mount.state,
			desktop.MenuProps{Items: items, Label: label, Placement: placement, Width: width})
	}
	if err != nil {
		p.popupError = err.Error()
	}
	for _, item := range items {
		if item.Key == selected && selected != "" {
			draft.last = item.Label
		}
	}
	return selected
}

func sidebarSourceProjects(badges bool) []navigation.SidebarItem {
	items := []navigation.SidebarItem{
		{Key: "design", Label: "Design Engineering", Icon: outlined.CropFree()},
		{Key: "sales", Label: "Sales & Marketing", Icon: outlined.PieChart()},
		{Key: "travel", Label: "Travel", Icon: outlined.Map()},
		{Key: "support", Label: "Support", Icon: outlined.Support()},
		{Key: "feedback", Label: "Feedback", Icon: outlined.Send()},
	}
	if badges {
		for i, label := range []string{"24", "12", "3", "21", "8"} {
			items[i].Badge = label
		}
	}
	return items
}

func sidebarSourceDocs(persistent bool) []navigation.SidebarItem {
	var groups = []struct {
		label string
		items []string
	}{
		{"Getting Started", []string{"Installation", "Project Structure"}},
		{"Build Your Application", []string{"Routing", "Data Fetching", "Rendering", "Caching", "Styling", "Optimizing", "Configuring", "Testing", "Authentication", "Deploying", "Upgrading", "Examples"}},
		{"API Reference", []string{"Components", "File Conventions", "Functions", "next.config.js Options", "CLI", "Edge Runtime"}},
		{"Architecture", []string{"Accessibility", "Fast Refresh", "Next.js Compiler", "Supported Browsers", "Turbopack"}},
	}
	items := make([]navigation.SidebarItem, len(groups))
	for i, group := range groups {
		key := fmt.Sprintf("doc-%d", i)
		items[i] = navigation.SidebarItem{Key: key, Label: group.label, AlwaysShowChildren: persistent, DefaultOpen: i == 0}
		for j, label := range group.items {
			items[i].Children = append(items[i].Children, navigation.SidebarItem{Key: fmt.Sprintf("%s-%d", key, j), Label: label, Size: navigation.SidebarItemSmall})
		}
	}
	return items
}
