package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
	drafts     map[string]*sidebarCompositionDraft
	popupMount uint64
}

type sidebarCompositionDraft struct {
	state         navigation.SidebarState
	selected      *ui.Signal[string]
	last          *ui.Signal[string]
	query, mail   *ui.Signal[string]
	team, version *ui.Signal[string]
	mailError     *ui.Signal[string]
	loadUntil     time.Time
	desktopOpen   *ui.Signal[bool]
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

func (p *sidebarCompositionPreviewState) view(host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(host, native, sidebarCompositionKey, "Sidebar compositions", "Sidebar configuration", "Sidebar language", sidebarCompositionRecipes, func() {
		if p.drafts == nil {
			p.drafts = make(map[string]*sidebarCompositionDraft)
		}
		recipe := p.recipe.Peek()
		draft := p.drafts[recipe]
		if draft == nil {
			draft = &sidebarCompositionDraft{desktopOpen: ui.NewSignal(true)}
			switch recipe {
			case "create-default":
				draft.version = ui.NewSignal("1.0.1")
				draft.selected = ui.NewSignal("doc-1-1")
			case "create-inset":
				draft.selected = ui.NewSignal("dashboard-0")
			}
			p.drafts[recipe] = draft
		}
		p.draw(host, draft)
	})
}

func (p *sidebarCompositionPreviewState) draw(host *desktop.Host, draft *sidebarCompositionDraft) {
	recipe := p.recipe.Peek()
	tokens := ui.Untrack(theme.TokensOf)
	preview := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(460), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(tokens.Border), s.Radius(tokens.RadiusLG()))
	preview.Children(func() {
		props := navigation.SidebarLayoutProps{
			Label: tr("Source sidebar"), ContentLabel: tr("Sidebar main content"), HideRail: true, HideTrigger: true, HideMobileClose: true,
			InWindowTooltips: host == nil,
		}
		p.configure(host, draft, &props)
		if recipe == "controlled" {
			props.DesktopOpen = signalField(&draft.desktopOpen)
			props.OnDesktopOpenChange = func(open bool) { signalField(&draft.desktopOpen).Set(open) }
		}
		_, err := navigation.SidebarWith(host, sidebarCompositionKey+"-"+recipe, signalField(&draft.selected), &draft.state, props, func() {
			bar := ui.Row().Style(s.Height(48), s.Padding(0, 16, 0, 16), s.Align(s.Center))
			if recipe == "create-inset" || recipe == "create-floating" || recipe == "create-icon" {
				bar.Style(s.BorderColor(theme.TokensOf().Border), s.BorderWidth(0, 0, 1, 0))
			}
			bar.Children(func() { p.trigger(&draft.state) })
			if recipe == "mobile-swipe" {
				ui.Text(tr("Swipe in from the sidebar edge to open. Swipe the panel back toward the same edge to close.")).Style(s.Padding(0, 16, 0, 16))
			}
			last := signalField(&draft.last)
			ui.Text(last).Hidden(func() bool { return last.Get() == "" }).Role(ui.RoleStatus).Style(s.FontSize(14), s.Padding(0, 16, 0, 16))
			if strings.HasPrefix(recipe, "create-") {
				sidebarCreateMain(draft.state.IsMobile)
			}
		})
		if err != nil {
			p.popupError = err.Error()
		}
	})
}

func (p *sidebarCompositionPreviewState) trigger(state *navigation.SidebarState) {
	c := ui.Current()
	label, closeIcon, openIcon := tr("Toggle sidebar"), outlined.LeftPanelClose(), outlined.LeftPanelOpen()
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		closeIcon, openIcon = outlined.RightPanelClose(), outlined.RightPanelOpen()
	}
	control := p.recipe.Peek() == "controlled"
	closed := func() bool {
		if state.IsMobile() {
			return !signalField(&state.MobileOpen).Get()
		}
		return signalField(&state.Collapsed).Get()
	}
	closeLabel, openLabel := tr("Close Sidebar"), tr("Open Sidebar")
	readLabel := func() string {
		if !control {
			return label
		}
		if closed() {
			return openLabel
		}
		return closeLabel
	}
	button := navigation.SidebarTriggerWith(state, label, func() {
		ui.DynamicOn(func() bool { return control && closed() }, func(open bool) {
			icon := closeIcon
			if open {
				icon = openIcon
			}
			ui.Icon(icon).Style(s.Width(16), s.Height(16)).AccessHidden(true)
		})
		if control {
			ui.Text(readLabel).Style(s.FontSize(14), s.SingleLine(true)).AccessHidden(true)
		}
	}).Label(readLabel)
	if control {
		button.Style(s.Width(134), s.Gap(8))
	}
}

func (p *sidebarCompositionPreviewState) configure(host *desktop.Host, draft *sidebarCompositionDraft, props *navigation.SidebarLayoutProps) {
	c := ui.Current()
	helps := []navigation.SidebarItem{{Key: "support", Label: "Support", Icon: outlined.Support(), Button: true}, {Key: "feedback", Label: "Feedback", Icon: outlined.Send(), Button: true}}
	projects := func() navigation.SidebarGroup {
		return navigation.SidebarGroup{Key: "projects", Label: "Projects", Items: sidebarSourceProjects(false)}
	}
	switch p.recipe.Peek() {
	case "demo", "rtl", "create-icon":
		p.dashboard(host, draft, props)
	case "create-default", "create-floating", "create-inset":
		p.createSidebar(host, draft, props)
	case "usage":
		props.Groups = []navigation.SidebarGroup{{Key: "first"}, {Key: "second"}}
	case "header", "footer":
		footer := p.recipe.Peek() == "footer"
		if footer {
			props.Footer = func() { p.sampleMenu(host, draft, true) }
		} else {
			props.Header = func() { p.sampleMenu(host, draft, false) }
		}
	case "group", "group-collapsible":
		props.Groups = []navigation.SidebarGroup{{Key: "help", Label: "Help", Items: helps, Collapsible: p.recipe.Peek() == "group-collapsible", DefaultOpen: true}}
	case "group-action":
		section := projects()
		section.Items = section.Items[:3]
		section.Action = func() {
			control.Button("", control.ButtonProps{Variant: control.Ghost, Size: control.IconExtraSmall, Icon: outlined.Add(), Label: "Add Project"}).OnClick(func() {
				overlay.Toast(ui.Toast{Title: "You clicked the group action!"})
			})
		}
		props.Groups = []navigation.SidebarGroup{section}
	case "menu", "controlled":
		props.Groups = []navigation.SidebarGroup{projects()}
	case "mobile-swipe":
		mobile := ui.NewSignal(true)
		props.Mobile, props.MobileSwipe = mobile, true
		props.HideMobileClose = false
		props.Groups = []navigation.SidebarGroup{projects()}
	case "menu-action":
		section := projects()
		for i := range section.Items {
			item := &section.Items[i]
			key, label := item.Key, item.Label
			item.Action = func() { p.projectMenu(host, draft, key, label, false) }
		}
		props.Groups = []navigation.SidebarGroup{section}
	case "menu-badge":
		props.Groups = []navigation.SidebarGroup{{Key: "projects", Label: "Projects", Items: sidebarSourceProjects(true)}}
	case "menu-sub", "menu-collapsible":
		props.Items = sidebarSourceDocs(p.recipe.Peek() == "menu-sub")
	case "rsc":
		section := projects()
		if draft.loadUntil.IsZero() {
			draft.loadUntil = c.Now().Add(3 * time.Second)
		}
		if remaining := draft.loadUntil.Sub(c.Now()); remaining > 0 {
			ready := ui.NewSignal(false)
			ui.OnCleanup(c.After(remaining, func() { ready.Set(true) }))
			section.ItemsVisible = ready.Get
			section.Content = func() {
				ui.Show(func() bool { return !ready.Get() }, sidebarLoadingRows)
			}
		}
		props.Groups = []navigation.SidebarGroup{section}
	}
}

func sidebarLoadingRows() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Role(ui.RoleGroup).Label("Loading projects").Busy(true).Children(func() {
		for i, width := range []float32{62, 77, 54, 83, 69} {
			ui.Row().Key(i).Style(s.Width(s.Fill), s.Height(32), s.Align(s.Center), s.Gap(8), s.Padding(0, 8, 0, 8)).Children(func() {
				display.Skeleton(display.SkeletonProps{Width: 16, Height: 16})
				display.Skeleton(display.SkeletonProps{Height: 12}).Style(s.Width(s.Percent(width)))
			})
		}
	})
}

func (p *sidebarCompositionPreviewState) sampleMenu(host *desktop.Host, draft *sidebarCompositionDraft, footer bool) {
	key, label, placement, icon := "workspace", "Select Workspace", mygo.PlacementBottomStart, outlined.ExpandMore()
	items := []overlay.MenuItem{{Key: "acme", Label: "Acme Inc"}, {Key: "corp", Label: "Acme Corp."}}
	if footer {
		key, label, placement, icon = "username", "Username", mygo.PlacementTopStart, outlined.ExpandLess()
		items = []overlay.MenuItem{{Key: "account", Label: "Account"}, {Key: "billing", Label: "Billing"}, {Key: "logout", Label: "Sign out"}}
	}
	p.menu(host, draft, key, label, func() mygo.Placement { return placement }, 240, items, func() {
		ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		ui.Icon(icon).Style(s.Width(16), s.Height(16)).AccessHidden(true)
	})
}

func (p *sidebarCompositionPreviewState) projectMenu(host *desktop.Host, draft *sidebarCompositionDraft, key, title string, dashboard bool) {
	label := trf("More options for %s", title)
	items := []overlay.MenuItem{{Key: "edit", Label: "Edit Project"}, {Key: "delete", Label: "Delete Project"}}
	if dashboard {
		items = []overlay.MenuItem{
			{Key: "view", Label: p.word("View Project"), Icon: outlined.Folder()},
			{Key: "share", Label: p.word("Share Project"), Icon: outlined.Share()}, {Separator: true},
			{Key: "delete", Label: p.word("Delete Project"), Icon: outlined.Delete()},
		}
	}
	p.menu(host, draft, key+"-actions", label, sidebarMenuPlacement(draft, dashboard, false), 192, items, nil)
}

func sidebarMenuPlacement(draft *sidebarCompositionDraft, responsive, end bool) func() mygo.Placement {
	c := ui.Current()
	return func() mygo.Placement {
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
}

// A nil face is the independent overflow trigger beside a route.
func (p *sidebarCompositionPreviewState) menu(host *desktop.Host, draft *sidebarCompositionDraft, key, label string, placement func() mygo.Placement, width float32, items []overlay.MenuItem, face func(), onChoice ...func(string)) ui.Element {
	return p.menuFrom(host, draft, key, label, placement, width, func() []overlay.MenuItem { return items }, face, onChoice...)
}

func (p *sidebarCompositionPreviewState) menuFrom(host *desktop.Host, draft *sidebarCompositionDraft, key, label string, placement func() mygo.Placement, width float32, items func() []overlay.MenuItem, face func(), onChoice ...func(string)) ui.Element {
	style := func(button ui.Element) {
		if face == nil {
			navigation.StyleSidebarMenuAction(button, label, outlined.MoreHoriz())
			return
		}
		size := navigation.SidebarItemDefault
		if key == "team" || key == "account" || key == "docs-version" {
			size = navigation.SidebarItemLarge
		}
		navigation.StyleSidebarMenuButton(button, navigation.SidebarMenuButtonProps{Label: label, Size: size}, face).Style(s.Width(s.Fill), s.MinWidth(0))
		button.Style(s.When(func() bool { return draft.state.Collapsed.Get() && !draft.state.IsMobile() },
			s.Width(32), s.Height(32), s.Padding(0), s.Align(s.Center), s.Justify(s.Center)))
	}
	choose := func(selected string) {
		for _, item := range items() {
			if item.Key == selected {
				signalField(&draft.last).Set(item.Label)
			}
		}
		if len(onChoice) > 0 {
			onChoice[0](selected)
		}
	}
	var err error
	if p.native {
		return desktop.NativeMenu(overlay.MenuProps{ItemsSource: items, OnChoose: choose}, style).Key(key)
	}
	open := ui.NewSignal(false)
	if host == nil && desktop.HostOf() == nil {
		return overlay.InWindowDropdownMenu(open, overlay.MenuProps{OnChoose: choose, ItemsSource: items, Width: width}, style).Key(key)
	}
	button := ui.ButtonBase().Key(key)
	style(button)
	p.popupMount++
	popupKey := fmt.Sprintf("%s-%d-%s", sidebarCompositionKey, p.popupMount, key)
	err = desktop.Menu(host, popupKey, button, open, &desktop.MenuState{},
		desktop.MenuProps{OnChoose: choose, ItemsSource: items, Label: label, PlacementSource: placement, Width: width})
	if err != nil {
		p.popupError = err.Error()
	}
	return button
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
