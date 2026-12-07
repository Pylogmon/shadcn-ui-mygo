package gallery

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
	selected *ui.Signal[string]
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

func (p *breadcrumbCompositionPreviewState) view(h *desktop.Host, native bool) {
	readMode := p.nativeSource
	if readMode == nil {
		readMode = func() bool { return native }
	}
	p.sourceRecipePicker.view(h, native, breadcrumbSourceKey, "Breadcrumb compositions", "Breadcrumb configuration", "Breadcrumb language", breadcrumbCompositionRecipes,
		func() { p.draw(h, readMode) }, "-crumb-menu")
}

func newRoutePreviewRouter(path string) *ui.Router {
	router := ui.NewRouter(path)
	router.Transition = ui.PageNone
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

func (p *breadcrumbCompositionPreviewState) draw(h *desktop.Host, native func() bool) {
	if p.drafts == nil {
		p.drafts = make(map[string]*breadcrumbCompositionDraft)
	}
	d := p.drafts[signalField(&p.recipe).Get()]
	if d == nil {
		d = &breadcrumbCompositionDraft{router: newRoutePreviewRouter("/breadcrumb-examples"), selected: ui.NewSignal("")}
		p.drafts[p.recipe.Get()] = d
	}
	words := breadcrumbWords("en")
	if signalField(&p.recipe).Get() == "rtl" {
		words = breadcrumbWords(signalField(&p.language).Get())
	}
	home, components := "#", "#"
	var separator func()
	switch signalField(&p.recipe).Get() {
	case "usage", "separator", "dropdown", "rtl":
		home, components = "/", "/components"
	case "collapsed":
		home, components = "/", "/docs/components"
	case "link":
		home, components = "#link-component", "#link-component"
	}
	if signalField(&p.recipe).Get() == "separator" || signalField(&p.recipe).Get() == "dropdown" || signalField(&p.recipe).Get() == "rtl" {
		separator = breadcrumbDot
	}
	window := ui.Current()
	var trail ui.Element
	d.router.View(func(_ *ui.Route) {
		link := func(key, name, url string) {

			navigation.BreadcrumbListItem(func() {
				navigation.BreadcrumbLink(name, url).OnChange(func() {
					d.selected.Set(key)
					if url == "#link-component" {
						window.Post(func() {
							if trail.Valid() {
								trail.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
							}
						})
					}
				})
			}).Key(key)
		}
		trail = navigation.BreadcrumbNav(tr("Source breadcrumb"), func() {
			navigation.BreadcrumbList(func() {

				link("home", words.home, home)
				navigation.BreadcrumbSeparator(separator)
				switch signalField(&p.recipe).Get() {
				case "demo", "create-dropdown":
					p.menu(h, d, words, true, native)
					navigation.BreadcrumbSeparator(separator)
					link("components", words.components, components)
					navigation.BreadcrumbSeparator(separator)
				case "dropdown", "rtl":
					p.menu(h, d, words, false, native)
					navigation.BreadcrumbSeparator(separator)
				default:
					if signalField(&p.recipe).Get() == "collapsed" || signalField(&p.recipe).Get() == "create-link" {
						navigation.BreadcrumbEllipsis().Key("collapsed")
						navigation.BreadcrumbSeparator(separator)
					}
					link("components", words.components, components)
					navigation.BreadcrumbSeparator(separator)
				}
				navigation.BreadcrumbListItem(func() {
					navigation.BreadcrumbPage(words.current)
				}).Key("current")
			})
		}).Style(s.Width(s.Fill), s.Justify(s.Center))
		names := map[string]string{"home": words.home, "components": words.components, "docs": words.docs, "themes": words.themes, "github": words.github}
		prefix := tr("Selected breadcrumb: ")
		label := func() string { return prefix + names[d.selected.Get()] }
		ui.Show(func() bool { return d.selected.Get() != "" }, func() {
			ui.Text(label).Role(ui.RoleStatus).Label(label).Style(s.FontSize(13))
		})
	}).Style(s.Grow(0))
}

func breadcrumbDot() {
	ui.Box().Style(s.Width(14), s.Height(14), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Box().Style(s.Width(3), s.Height(3), s.Radius(1.5), s.Background(theme.TokensOf().MutedForeground))
	})
}

func (p *breadcrumbCompositionPreviewState) menu(h *desktop.Host, d *breadcrumbCompositionDraft, words breadcrumbSourceLabels, iconOnly bool, native func() bool) {

	label := words.components
	if iconOnly {
		label = tr("Toggle menu")
	}
	items := []overlay.MenuItem{
		{Key: "docs", Label: words.docs},
		{Key: "themes", Label: words.themes},
		{Key: "github", Label: words.github},
	}
	navigation.BreadcrumbListItem(func() {
		child := ui.Current()
		style := func(trigger ui.Element) {
			if iconOnly {
				control.StyleButton(trigger, "", control.ButtonProps{Label: label, Variant: control.Ghost, Size: control.IconSmall}).
					Children(func() { navigation.BreadcrumbEllipsis() })
				return
			}
			tokens := theme.TokensOf()
			caption := label
			if tokens.Style.Normalized() == theme.StyleSera {
				caption = cases.Upper(language.Make(child.Locale())).String(label)
			}
			trigger.Label(label).Style(s.Gap(4), s.Align(s.Center), s.Radius(tokens.RadiusSM())).Children(func() {
				ui.Text(caption).Style(s.SingleLine(true))
				indicator.ChevronDown().Style(s.Width(14), s.Height(14))
			})
		}
		choose := func(selected string) { d.selected.Set(selected) }
		ui.DynamicOn(native, func(system bool) {
			if system {
				desktop.NativeMenu(overlay.MenuProps{OnChoose: choose, Items: items}, style)
				return
			}
			open := ui.NewSignal(false)
			if h == nil && desktop.HostOf() == nil {
				overlay.InWindowDropdownMenu(open, overlay.MenuProps{OnChoose: choose, Items: items}, style)
				return
			}
			trigger := ui.ButtonBase()
			style(trigger)
			placement := mygo.PlacementBottomStart
			if child.Direction() == ui.RightToLeft {
				placement = mygo.PlacementBottomEnd
			}
			menu := &desktop.MenuState{}
			if err := desktop.Menu(h, breadcrumbSourceKey+"-crumb-menu", trigger, open, menu,
				desktop.MenuProps{OnChoose: choose, Items: items, Label: label, Placement: placement}); err != nil {
				ui.Text(err.Error()).Role(ui.RoleAlert)
			}
		})
	}).Key("crumb-menu")
}
