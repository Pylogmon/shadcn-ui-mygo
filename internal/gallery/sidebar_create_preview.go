package gallery

import (
	"fmt"
	"net/mail"
	"strings"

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

func (p *sidebarCompositionPreviewState) createSidebar(host *desktop.Host, draft *sidebarCompositionDraft, props *navigation.SidebarLayoutProps) {
	props.HideRail = false
	switch signalField(&p.recipe).Get() {
	case "create-default":
		if signalField(&draft.version).Get() == "" {
			draft.version.Set("1.0.1")
		}
		if signalField(&draft.selected).Get() == "" {
			signalField(&draft.selected).Set("doc-1-1")
		}
		for _, item := range sidebarSourceDocs(false) {
			props.Groups = append(props.Groups, navigation.SidebarGroup{Key: item.Key, Label: item.Label, Items: item.Children})
		}
		props.Header = func() { p.versionsAndSearch(host, draft) }
	case "create-floating":
		props.Variant = navigation.SidebarFloating
		props.Header = func() {
			button := ui.ButtonBase().Role(ui.RoleLink)
			navigation.StyleSidebarMenuButton(button, navigation.SidebarMenuButtonProps{Label: "Documentation", Size: navigation.SidebarItemLarge}, func() {
				sidebarVersionFace(func() string { return "v1.0.0" }, nil)
			}).Style(s.Width(s.Fill))
			button.OnClick(func() {
				signalField(&draft.last).Set("Documentation")
			})
		}
		props.Groups = []navigation.SidebarGroup{{Key: "documentation", Content: func() {
			for _, item := range sidebarSourceDocs(false) {
				var options []overlay.MenuItem
				for _, sub := range item.Children {
					options = append(options, overlay.MenuItem{Key: sub.Key, Label: sub.Label})
				}
				p.menu(host, draft, item.Key, item.Label, sidebarMenuPlacement(draft, true, false), 216, options, func() {
					ui.Text(item.Label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					ui.Icon(outlined.MoreHoriz()).Style(s.Width(16), s.Height(16)).AccessHidden(true)
				})
			}
		}}}
		props.Footer = func() { sidebarNewsletter(draft) }
	case "create-inset":
		props.Variant = navigation.SidebarInset
		if signalField(&draft.selected).Get() == "" {
			signalField(&draft.selected).Set("dashboard-0")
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
		props.Footer = func() {
			for _, item := range sidebarSourceProjects(false)[3:] {
				button := ui.ButtonBase().Key(item.Key).Role(ui.RoleLink)
				navigation.StyleSidebarMenuButton(button, navigation.SidebarMenuButtonProps{Label: item.Label, Icon: item.Icon, Size: navigation.SidebarItemSmall}, nil).Style(s.Width(s.Fill))
				button.OnClick(func() {
					signalField(&draft.last).Set(item.Label)
				})
			}
		}
	}
}

func (p *sidebarCompositionPreviewState) versionsAndSearch(host *desktop.Host, draft *sidebarCompositionDraft) {
	version := signalField(&draft.version)
	versions := func() []overlay.MenuItem {
		current := version.Get()
		var versions []overlay.MenuItem
		for _, release := range []string{"1.0.1", "1.1.0-alpha", "2.0.0-beta1"} {
			item := overlay.MenuItem{Key: release, Label: "v" + release}
			if release == current {
				item.Icon = outlined.Check()
			}
			versions = append(versions, item)
		}
		return versions
	}
	p.menuFrom(host, draft, "docs-version", "Documentation version", mygo.PlacementBottomStart, 224, versions, func() {
		sidebarVersionFace(func() string { return "v" + version.Get() }, outlined.UnfoldMore())
	}, version.Set)
	control.InputGroup(control.InputGroupProps{InlineStart: func() {
		ui.Icon(outlined.Search()).Style(s.Width(16), s.Height(16)).AccessHidden(true)
	}}, func() ui.Element {
		return control.Input(signalField(&draft.query), control.InputProps{Label: "Search", Placeholder: "Search the docs...", Size: control.Small})
	})
}

func sidebarVersionFace(version func() string, icon *ui.SVG) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Text("Documentation").Style(s.FontSize(14), s.FontWeight(500), s.SingleLine(true))
		ui.Text(version).Style(s.FontSize(12), s.SingleLine(true), s.Opacity(.75))
	})
	if icon != nil {
		ui.Icon(icon).Style(s.Width(16), s.Height(16)).AccessHidden(true)
	}
}

func sidebarNewsletter(draft *sidebarCompositionDraft) {
	message := signalField(&draft.mailError)
	register := func(raw string) {
		address := strings.TrimSpace(raw)
		parsed, err := mail.ParseAddress(address)
		if err != nil || parsed.Address != address {
			message.Set("Enter an email address.")
			return
		}
		message.Set("")
		signalField(&draft.last).Set("Subscribed: " + address)
	}
	display.CardWith(display.CardProps{Size: display.CardSmall}, display.CardSlots{
		Title: "Subscribe to our newsletter", Description: "Opt-in to receive updates and news about the sidebar.",
		Content: func() {
			control.Field(control.FieldProps{ErrorSource: message.Get}, func() ui.Element {
				return control.Input(signalField(&draft.mail), control.InputProps{Label: "Email", Placeholder: "Email", Size: control.Small,
					OnSubmit: register, OnChange: func(string) { message.Set("") }})
			})
			tokens := theme.TokensOf()
			control.Button("Subscribe", control.ButtonProps{Size: control.Small, Color: &tokens.SidebarPrimary}).Style(s.Width(s.Fill)).OnClick(func() {
				register(signalField(&draft.mail).Get())
			})
		},
	})
}

func sidebarCreateMain(mobile func() bool) {
	tokens := theme.TokensOf()
	tail := func() float32 {
		if mobile() {
			return 380
		}
		return 240
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.When(mobile, s.Columns(s.Repeat(1, s.Fr(1)))), s.Width(s.Fill), s.Gap(16)).AccessHidden(true).Children(func() {
			for range 3 {
				ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Radius(tokens.RadiusLG()), s.Background(tokens.Muted.Alpha(.5)))
			}
		})
		ui.Box().Style(s.Height(tail), s.Width(s.Fill), s.Radius(tokens.RadiusLG()), s.Background(tokens.Muted.Alpha(.5))).AccessHidden(true)
	})
}
