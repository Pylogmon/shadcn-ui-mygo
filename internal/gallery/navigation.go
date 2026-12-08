package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func projectExportMenuItem() overlay.MenuItem {
	return overlay.MenuItem{Key: "export", Label: "Export", Children: []overlay.MenuItem{
		{Key: "go-source", Label: "Go source"},
		{Key: "preset-json", Label: "Preset JSON"},
	}}
}

func projectMenuItems() []overlay.MenuItem {
	return []overlay.MenuItem{
		{Key: "copy", Label: "Copy link"},
		{Key: "share", Label: "Share project"},
		projectExportMenuItem(),
		{Separator: true},
		{Key: "archive", Label: "Archive project", Destructive: true},
	}
}

func (s *State) projectContextMenu(target ui.Element, items []overlay.MenuItem) {
	items = localizedMenuItems(items)
	if s.Config.NativeMenus {
		desktop.NativeContextMenu(target, overlay.MenuProps{Items: items, OnChoose: s.showMenuAction})
		return
	}
	const key = "navigation-project-context"
	if s.menuStates == nil {
		s.menuStates = make(map[string]*creatorMenu)
	}
	state := s.menuStates[key]
	if state == nil {
		state = &creatorMenu{}
		s.menuStates[key] = state
	}
	err := desktop.ContextMenu(s.Popovers, key, target, signalField(&state.Open), &state.Menu, desktop.MenuProps{
		Label: tr("Project workspace actions"), Items: items,
		OnChoose: s.showMenuAction,
	})
	if err != nil {
		s.popupError(err)
	}
}

func menuActionLabel(key string) string {
	labels := map[string]string{
		"copy": "Copy link", "share": "Share project", "archive": "Archive project",
		"export": "Export", "go-source": "Go source", "preset-json": "Preset JSON",
		"new": "New project", "open": "Open project", "close": "Close project",
		"undo": "Undo", "redo": "Redo",
	}
	if label, ok := labels[key]; ok {
		return label
	}
	return key
}

func (s *State) projectMenuActionPreview() {
	t := ui.Untrack(theme.TokensOf)
	action := signalField(&s.navigationMenuAction)
	ui.Show(func() bool { return action.Get() != "" }, func() {
		ui.Text(func() string { return tr("Last action: ") + tr(action.Get()) }).Style(style.FontSize(12), style.TextColor(t.MutedForeground))
	})
}

func (s *State) cardHeader(title, description string) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	return ui.Column().Style(style.Gap(6)).Children(func() {
		theme.StyleHeading(ui.Text(tr(title)).Style(style.FontSize(18), style.FontWeight(600)))
		if description != "" {
			ui.Text(tr(description)).Style(style.FontSize(14), style.TextColor(t.MutedForeground))
		}
	})
}
func (s *State) navigationPreview() {
	s.heading("Find your way.", "Tabs, routes and menus with native keyboard and focus behavior.")
	s.breadcrumbPreview()
	s.componentPreview("breadcrumb", func() {
		s.breadcrumbCompositions.nativeSource = s.nativeMenus
		s.breadcrumbCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	columns(func() {
		display.Card(func() {
			s.cardHeader("Tabs", "Arrow keys select a tab. The header action shares the selected view.")
			s.composedProjectTabs()
			display.Separator(false)
			s.cardHeader("Manual activation", "Move focus with arrows; press Enter to select.")
			navigation.Tabs(signalField(&s.manualTab), navigation.TabsProps{Label: tr("Manual tabs"), Manual: true, Items: []navigation.TabItem{{Label: tr("Account")}, {Label: tr("Security")}, {Label: tr("Unavailable"), Disabled: true}}}, func(i int) {
				ui.Text(tr([]string{"Update your account information.", "Review your sign-in preferences.", ""}[i])).Style(style.Padding(12))
			})
		})
	}, func() {
		display.Card(func() {
			s.cardHeader("Menu presentation", "Native menus follow the desktop; choose Shadcn Flyout to compare themed menus.")
			s.menubarPreview()
			menu := overlay.MenuProps{Items: projectMenuItems()}
			s.previewMenu("navigation-project-actions", "Project actions", menu)
			tokens := ui.Untrack(theme.TokensOf)
			target := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(92), style.Padding(16), style.Gap(6), style.BorderWidth(1), style.BorderColor(tokens.Border), style.Radius(tokens.RadiusMD()), style.Background(tokens.Muted.Alpha(.3))).
				Focusable().Role(ui.RoleGroup).Label(tr("Project workspace")).
				Description(tr("Right-click or press Shift+F10 for project actions.")).Children(func() {
				ui.Text(tr("Project workspace")).Style(style.FontSize(14), style.FontWeight(500))
				ui.Text(tr("Right-click or press Shift+F10 for project actions.")).Style(style.FontSize(12), style.TextColor(tokens.MutedForeground))
			})
			s.projectContextMenu(target, menu.Items)
			s.projectMenuActionPreview()
		}).Label(tr("Project menu preview"))
	})
	s.routePanelsPreview()
	s.componentPreview("navigation-menu", func() { s.navigationMenuCompositions.view(s.Popovers, s.Config.NativeMenus, s.nativeMenus) })
	s.componentPreview("tabs", func() { s.tabsCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("context-menu", func() { s.contextMenuCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("menubar", func() { s.menubarCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.sidebarPreview()
	s.componentPreview("sidebar", func() { s.sidebarCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.paginationPreview()
	s.componentPreview("pagination", func() { s.paginationCompositions.view(s.Popovers, s.Config.NativeMenus) })
}
