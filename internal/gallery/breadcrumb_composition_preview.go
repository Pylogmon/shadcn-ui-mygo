package gallery

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type breadcrumbCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*breadcrumbCompositionDraft
}

type breadcrumbCompositionDraft struct {
	router   *ui.Router
	selected string
	open     bool
	menu     desktop.MenuState
}

var breadcrumbCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Breadcrumb demo (docs)"},
	{Value: "usage", Label: "Breadcrumb usage (docs)"},
	{Value: "basic", Label: "Basic (docs)"},
	{Value: "separator", Label: "Custom Separator (docs)"},
	{Value: "dropdown", Label: "Breadcrumb Dropdown (docs)"},
	{Value: "collapsed", Label: "Collapsed Breadcrumb (docs)"},
	{Value: "link", Label: "Link Component (docs)"},
	{Value: "rtl", Label: "Translated Breadcrumb"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-dropdown", Label: "Create: Breadcrumb Dropdown"},
	{Value: "create-link", Label: "Create: Breadcrumb Link"},
}

const breadcrumbSourceKey = "source-breadcrumb"

func (p *breadcrumbCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	if p.native != native {
		for _, draft := range p.drafts {
			draft.open = false
		}
	}
	p.sourceRecipePicker.view(c, h, native, breadcrumbSourceKey, "Breadcrumb compositions", "Breadcrumb configuration", "Breadcrumb language", breadcrumbCompositionRecipes,
		func(child *ui.Context) { p.draw(child, h) }, "-crumb-menu")
}

func newRoutePreviewRouter(path string) *ui.Router {
	router := ui.NewRouter(path)
	router.Transition = ui.TransitionNone
	return router
}

type breadcrumbSourceLabels struct{ home, components, current, docs, themes, github string }

func breadcrumbWords(language string) breadcrumbSourceLabels {
	switch language {
	case "ar":
		return breadcrumbSourceLabels{"الرئيسية", "المكونات", "مسار التنقل", "التوثيق", "السمات", "جيت هاب"}
	case "he":
		return breadcrumbSourceLabels{"בית", "רכיבים", "פירורי לחם", "תיעוד", "ערכות נושא", "גיטהאב"}
	default:
		return breadcrumbSourceLabels{"Home", "Components", "Breadcrumb", "Documentation", "Themes", "GitHub"}
	}
}

func (p *breadcrumbCompositionPreviewState) draw(c *ui.Context, h *desktop.Host) {
	if p.drafts == nil {
		p.drafts = make(map[string]*breadcrumbCompositionDraft)
	}
	d := p.drafts[p.recipe]
	if d == nil {
		d = &breadcrumbCompositionDraft{router: newRoutePreviewRouter("/breadcrumb-examples")}
		p.drafts[p.recipe] = d
	}
	words := breadcrumbWords("en")
	if p.recipe == "rtl" {
		words = breadcrumbWords(p.language)
	}
	home, components := "#", "#"
	var separator func(*ui.Context)
	switch p.recipe {
	case "usage", "separator", "dropdown", "rtl":
		home, components = "/", "/components"
	case "collapsed":
		home, components = "/", "/docs/components"
	case "link":
		home, components = "#link-component", "#link-component"
	}
	if p.recipe == "separator" || p.recipe == "dropdown" || p.recipe == "rtl" {
		separator = breadcrumbDot
	}
	d.router.View(c, func(_ *ui.Route) {
		reveal := false
		link := func(ctx *ui.Context, key, name, url string) {
			navigation.BreadcrumbListItem(ctx.Key(key), func(item *ui.Context) {
				if navigation.BreadcrumbLink(item, name, url).Changed() {
					d.selected = key
					if url == "#link-component" {
						reveal = true
					}
				}
			})
		}
		trail := navigation.BreadcrumbNav(c, tr(c, "Source breadcrumb"), func(child *ui.Context) {
			navigation.BreadcrumbList(child, func(list *ui.Context) {
				link(list, "home", words.home, home)
				navigation.BreadcrumbSeparator(list, separator)
				switch p.recipe {
				case "demo", "create-dropdown":
					p.menu(list, h, d, words, true)
					navigation.BreadcrumbSeparator(list, separator)
					link(list, "components", words.components, components)
					navigation.BreadcrumbSeparator(list, separator)
				case "dropdown", "rtl":
					p.menu(list, h, d, words, false)
					navigation.BreadcrumbSeparator(list, separator)
				default:
					if p.recipe == "collapsed" || p.recipe == "create-link" {
						navigation.BreadcrumbEllipsis(list.Key("collapsed"))
						navigation.BreadcrumbSeparator(list, separator)
					}
					link(list, "components", words.components, components)
					navigation.BreadcrumbSeparator(list, separator)
				}
				navigation.BreadcrumbListItem(list.Key("current"), func(item *ui.Context) {
					navigation.BreadcrumbPage(item, words.current)
				})
			})
		}).FillWidth().Justify(ui.Center)
		if reveal {
			trail.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
		}
		if d.selected != "" {
			names := map[string]string{"home": words.home, "components": words.components, "docs": words.docs, "themes": words.themes, "github": words.github}
			label := tr(c, "Selected breadcrumb: ") + names[d.selected]
			ui.Text(c, label).Role(ui.RoleStatus).Label(label).FontSize(13)
		}
	}).Grow(0)
}

func breadcrumbDot(c *ui.Context) {
	ui.Box(c).Size(14, 14).Center().Children(func() {
		ui.Box(c).Size(3, 3).Radius(1.5).Background(theme.TokensOf(c).MutedForeground)
	})
}

func (p *breadcrumbCompositionPreviewState) menu(c *ui.Context, h *desktop.Host, d *breadcrumbCompositionDraft, words breadcrumbSourceLabels, iconOnly bool) {
	label := words.components
	if iconOnly {
		label = tr(c, "Toggle menu")
	}
	items := []overlay.MenuItem{
		{Key: "docs", Label: words.docs},
		{Key: "themes", Label: words.themes},
		{Key: "github", Label: words.github},
	}
	navigation.BreadcrumbListItem(c.Key("crumb-menu"), func(child *ui.Context) {
		style := func(trigger ui.Element) {
			if iconOnly {
				control.StyleButton(child, trigger, "", control.ButtonProps{Label: label, Variant: control.Ghost, Size: control.IconSmall}).
					Children(func() { navigation.BreadcrumbEllipsis(child) })
				return
			}
			tokens := theme.TokensOf(child)
			caption := label
			if tokens.Style.Normalized() == theme.StyleSera {
				caption = cases.Upper(language.Make(child.Locale())).String(label)
			}
			trigger.Label(label).Gap(4).AlignItems(ui.Center).Radius(tokens.RadiusSM()).Children(func() {
				ui.Text(child, caption).SingleLine()
				indicator.ChevronDown(child).Size(14, 14)
			})
		}
		var selected string
		var err error
		if p.native {
			selected, err = desktop.NativeMenu(child, overlay.MenuProps{Items: items}, style)
		} else {
			trigger := ui.ButtonBase(child)
			style(trigger)
			placement := mygo.PlacementBottomStart
			if child.Direction() == ui.RightToLeft {
				placement = mygo.PlacementBottomEnd
			}
			selected, err = desktop.Menu(child, h, breadcrumbSourceKey+"-crumb-menu", trigger, &d.open, &d.menu,
				desktop.MenuProps{Items: items, Label: label, Placement: placement})
		}
		if err != nil {
			ui.Text(child, err.Error()).Role(ui.RoleAlert)
		}
		if selected != "" {
			d.selected = selected
		}
	})
}
