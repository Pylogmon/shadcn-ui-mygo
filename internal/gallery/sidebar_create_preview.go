package gallery

import (
	"fmt"
	"net/mail"
	"strings"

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

func (p *sidebarCompositionPreviewState) createSidebar(host *desktop.Host, draft *sidebarCompositionDraft, props *navigation.SidebarLayoutProps) {
	props.HideRail = false
	switch p.recipe {
	case "create-default":
		if draft.version == "" {
			draft.version = "1.0.1"
		}
		if draft.selected == "" {
			draft.selected = "doc-1-1"
		}
		for _, item := range sidebarSourceDocs(false) {
			props.Groups = append(props.Groups, navigation.SidebarGroup{Key: item.Key, Label: item.Label, Items: item.Children})
		}
		props.Header = func(c *ui.Context) { p.versionsAndSearch(c, host, draft) }
	case "create-floating":
		props.Variant = navigation.SidebarFloating
		props.Header = func(c *ui.Context) {
			button := ui.ButtonBase(c).Role(ui.RoleLink)
			navigation.StyleSidebarMenuButton(c, button, navigation.SidebarMenuButtonProps{Label: "Documentation", Size: navigation.SidebarItemLarge}, func(child *ui.Context) {
				sidebarVersionFace(child, "v1.0.0", nil)
			}).FillWidth()
			if button.Clicked() {
				draft.last = "Documentation"
			}
		}
		props.Groups = []navigation.SidebarGroup{{Key: "documentation", Content: func(c *ui.Context) {
			for _, item := range sidebarSourceDocs(false) {
				var options []overlay.MenuItem
				for _, sub := range item.Children {
					options = append(options, overlay.MenuItem{Key: sub.Key, Label: sub.Label})
				}
				p.menu(c, host, draft, item.Key, item.Label, sidebarMenuPlacement(c, draft, true, false), 216, options, func(child *ui.Context) {
					ui.Text(child, item.Label).Grow(1).MinWidth(0).SingleLine()
					ui.Icon(child, outlined.MoreHoriz()).Size(16, 16).AccessHidden(true)
				})
			}
		}}}
		props.Footer = func(c *ui.Context) { sidebarNewsletter(c, draft) }
	case "create-inset":
		props.Variant = navigation.SidebarInset
		if draft.selected == "" {
			draft.selected = "dashboard-0"
		}
		group := navigation.SidebarGroup{Key: "dashboard", Label: "Dashboard"}
		for i, groupItem := range []struct {
			label string
			icon  *ui.SVG
			sub   []string
		}{
			{"Dashboard", outlined.Home(), []string{"Overview", "Analytics"}},
			{"Analytics", outlined.ShowChart(), []string{"Reports", "Metrics"}},
			{"Orders", outlined.ShoppingBag(), []string{"All Orders", "Pending", "Completed"}},
			{"Products", outlined.ShoppingCart(), []string{"All Products", "Categories"}},
			{"Invoices", outlined.Description(), nil},
			{"Customers", outlined.Person(), nil},
			{"Settings", outlined.Settings(), nil},
		} {
			key := fmt.Sprintf("dashboard-%d", i)
			item := navigation.SidebarItem{Key: key, Label: groupItem.label, Icon: groupItem.icon, DefaultOpen: i == 0, SeparateDisclosure: true}
			for j, label := range groupItem.sub {
				item.Children = append(item.Children, navigation.SidebarItem{Key: fmt.Sprintf("%s-%d", key, j), Label: label, Size: navigation.SidebarItemSmall})
			}
			group.Items = append(group.Items, item)
		}
		props.Groups = []navigation.SidebarGroup{group}
		props.Footer = func(c *ui.Context) {
			for _, item := range sidebarSourceProjects(false)[3:] {
				button := ui.ButtonBase(c.Key(item.Key)).Role(ui.RoleLink)
				navigation.StyleSidebarMenuButton(c, button, navigation.SidebarMenuButtonProps{Label: item.Label, Icon: item.Icon, Size: navigation.SidebarItemSmall}, nil).FillWidth()
				if button.Clicked() {
					draft.last = item.Label
				}
			}
		}
	}
}

func (p *sidebarCompositionPreviewState) versionsAndSearch(c *ui.Context, host *desktop.Host, draft *sidebarCompositionDraft) {
	var versions []overlay.MenuItem
	for _, version := range []string{"1.0.1", "1.1.0-alpha", "2.0.0-beta1"} {
		item := overlay.MenuItem{Key: version, Label: "v" + version}
		if version == draft.version {
			item.Icon = outlined.Check()
		}
		versions = append(versions, item)
	}
	if selected := p.menu(c, host, draft, "docs-version", "Documentation version", mygo.PlacementBottomStart, 224, versions, func(child *ui.Context) {
		sidebarVersionFace(child, "v"+draft.version, outlined.UnfoldMore())
	}); selected != "" {
		draft.version = selected
		c.Invalidate()
	}
	control.InputGroup(c, control.InputGroupProps{InlineStart: func() {
		ui.Icon(c, outlined.Search()).Size(16, 16).AccessHidden(true)
	}}, func() ui.Element {
		return control.Input(c, &draft.query, control.InputProps{Label: "Search", Placeholder: "Search the docs...", Size: control.Small})
	})
}

func sidebarVersionFace(c *ui.Context, version string, icon *ui.SVG) {
	ui.Column(c).Grow(1).MinWidth(0).Children(func() {
		ui.Text(c, "Documentation").FontSize(14).FontWeight(500).SingleLine()
		ui.Text(c, version).FontSize(12).SingleLine().Opacity(.75)
	})
	if icon != nil {
		ui.Icon(c, icon).Size(16, 16).AccessHidden(true)
	}
}

func sidebarNewsletter(c *ui.Context, draft *sidebarCompositionDraft) {
	register := func(raw string) {
		address := strings.TrimSpace(raw)
		parsed, err := mail.ParseAddress(address)
		if err != nil || parsed.Address != address {
			draft.mailError = "Enter an email address."
			return
		}
		draft.mailError, draft.last = "", "Subscribed: "+address
	}
	display.CardWith(c, display.CardProps{Size: display.CardSmall}, display.CardSlots{
		Title: "Subscribe to our newsletter", Description: "Opt-in to receive updates and news about the sidebar.",
		Content: func(child *ui.Context) {
			control.Field(child, control.FieldProps{Error: draft.mailError}, func() ui.Element {
				return control.Input(child, &draft.mail, control.InputProps{Label: "Email", Placeholder: "Email", Size: control.Small,
					OnSubmit: register, OnChange: func(string) { draft.mailError = "" }})
			})
			tokens := theme.TokensOf(child)
			if control.Button(child, "Subscribe", control.ButtonProps{Size: control.Small, Color: &tokens.SidebarPrimary}).FillWidth().Clicked() {
				register(draft.mail)
			}
		},
	})
}

func sidebarCreateMain(c *ui.Context, mobile bool) {
	tokens := theme.TokensOf(c)
	columns, tail := 3, float32(240)
	if mobile {
		columns, tail = 1, 380
	}
	ui.Scroll(c).Fill().Padding(16).Gap(16).Children(func() {
		ui.Grid(c).Columns(columns).FillWidth().Gap(16).AccessHidden(true).Children(func() {
			for range 3 {
				ui.Box(c).FillWidth().AspectRatio(16.0 / 9).Radius(tokens.RadiusLG()).Background(tokens.Muted.Alpha(.5))
			}
		})
		ui.Box(c).Height(tail).FillWidth().Radius(tokens.RadiusLG()).Background(tokens.Muted.Alpha(.5)).AccessHidden(true)
	})
}
