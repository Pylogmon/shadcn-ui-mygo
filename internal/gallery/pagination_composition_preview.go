package gallery

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
)

type paginationCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*paginationCompositionDraft
}

type paginationCompositionDraft struct {
	page        *ui.Signal[int]
	rows        *ui.Signal[string]
	appliedRows string
	router      *ui.Router
}

var paginationCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Pagination demo (docs)"},
	{Value: "usage", Label: "Pagination usage (docs)"},
	{Value: "simple", Label: "Simple Pagination (docs)"},
	{Value: "icons", Label: "Icons Only (docs)"},
	{Value: "router", Label: "Router Links (docs)"},
	{Value: "rtl", Label: "Translated Pagination"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-simple", Label: "Create: Simple Pagination"},
	{Value: "create-select", Label: "Create: Pagination with Select"},
}

var paginationRows = []control.Option{
	{Value: "10", Label: "10"}, {Value: "25", Label: "25"},
	{Value: "50", Label: "50"}, {Value: "100", Label: "100"},
}

const paginationSourceKey = "source-pagination"

func (p *paginationCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(h, native, paginationSourceKey, "Pagination compositions", "Pagination configuration", "Pagination language", paginationCompositionRecipes,
		func() { p.draw(h) }, "-rows")
}

func (p *paginationCompositionPreviewState) draw(h *desktop.Host) {
	if p.drafts == nil {
		p.drafts = make(map[string]*paginationCompositionDraft)
	}
	d := p.drafts[signalField(&p.recipe).Get()]
	if d == nil {
		path := "/pagination-examples"
		if signalField(&p.recipe).Get() == "router" {
			path = "/articles?page=2"
		}
		d = &paginationCompositionDraft{page: ui.NewSignal(2), rows: ui.NewSignal("25"), appliedRows: "25", router: newRoutePreviewRouter(path)}
		p.drafts[p.recipe.Get()] = d
	}
	d.router.View(func(_ *ui.Route) {
		switch signalField(&p.recipe).Get() {
		case "icons", "create-select":
			p.withRows(h, d)
		case "simple", "create-simple":
			p.pages(d, func() int { return 5 }, true, false).Style(s.Width(s.Fill))
		default:
			p.pages(d, func() int { return 10 }, false, false).Style(s.Width(s.Fill))
		}
	}).Style(s.Grow(0))
}

func (p *paginationCompositionPreviewState) withRows(h *desktop.Host, d *paginationCompositionDraft) {

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(16), s.Wrap(true), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
		control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal, LabelWidth: 112}, func(f *control.FieldScope) {
			f.Label(control.FieldLabelProps{Text: tr("Rows per page")}, nil)
			f.Control(func() ui.Element {
				return p.choose(h, paginationSourceKey+"-rows", signalField(&d.rows), "Rows per page", paginationRows).Style(s.Width(80), s.MinWidth(0))
			})
		}).Key("rows").Style(s.Width(204), s.MaxWidth(s.Percent(100)), s.NoShrink(true))
		ui.Watch(d.rows.Get, func(rows, _ string) {
			if rows != d.appliedRows {
				d.appliedRows = rows
				d.page.Set(1)
			}
		})
		total := func() int {
			size, _ := strconv.Atoi(d.rows.Get())
			if size <= 0 {
				size = 25
			}
			return (250 + size - 1) / size
		}
		p.pages(d, total, false, true).Style(s.NoShrink(true))
	})
}

func (p *paginationCompositionPreviewState) pages(d *paginationCompositionDraft, total func() int, simple, arrowsOnly bool) ui.Element {
	routerLinks := signalField(&p.recipe).Get() == "router"
	if routerLinks {
		ui.Watch(func() string { return d.router.Query("page") }, func(query, _ string) {
			if page, err := strconv.Atoi(query); err == nil && page >= 1 && page <= total() {
				d.page.Set(page)
			}
		})
	}
	current := func() int { return max(1, min(total(), d.page.Get())) }
	previous, next, pageName := "Previous", "Next", "Page "
	formatNumber := strconv.Itoa
	if signalField(&p.recipe).Get() == "rtl" {
		switch signalField(&p.language).Get() {
		case "ar":
			previous, next, pageName = "السابق", "التالي", "الصفحة "
			formatNumber = func(n int) string {
				return strings.Map(func(r rune) rune { return '٠' + r - '0' }, strconv.Itoa(n))
			}
		case "he":
			previous, next, pageName = "הקודם", "הבא", "עמוד "
		}
	}
	href := func(n int) string {
		if routerLinks {
			return "?page=" + strconv.Itoa(n)
		}
		return "#"
	}
	choose := func(next int) {
		if !routerLinks {
			d.page.Set(next)
		}
	}
	nav := navigation.PaginationNav(tr("Source pagination"), func() {
		navigation.PaginationContent(func() {
			if !simple {
				navigation.PaginationItem(func() {
					n := func() int { return max(1, current()-1) }
					props := navigation.PaginationLinkProps{URL: "#", Label: previous,
						DisabledSource: func() bool { return current() == 1 }, OnActivate: func() { choose(n()) }}
					if routerLinks {
						props.URLSource = func() string { return href(n()) }
					}
					navigation.PaginationPrevious(previous, props)
				}).Key("previous")
			}
			if !arrowsOnly {
				ui.For(func() []int {
					first, last := 1, total()
					if !simple {
						first = max(1, min(total()-2, current()-1))
						last = min(total(), first+2)
					}
					pages := make([]int, 0, last-first+3)
					if first > 1 {
						pages = append(pages, 0)
					}
					for n := first; n <= last; n++ {
						pages = append(pages, n)
					}
					if last < total() {
						pages = append(pages, -1)
					}
					return pages
				}, func(page int) int { return page }, func(page int) {
					if page <= 0 {
						navigation.PaginationEllipsis()
						return
					}
					navigation.PaginationItem(func() {
						text := formatNumber(page)
						navigation.PaginationLink(text, navigation.PaginationLinkProps{
							URL: href(page), Label: pageName + text, ActiveSource: func() bool { return page == current() },
							OnActivate: func() { choose(page) },
						})
					})
				})
			}
			if !simple {
				navigation.PaginationItem(func() {
					n := func() int { return min(total(), current()+1) }
					props := navigation.PaginationLinkProps{URL: "#", Label: next,
						DisabledSource: func() bool { return current() == total() }, OnActivate: func() { choose(n()) }}
					if routerLinks {
						props.URLSource = func() string { return href(n()) }
					}
					navigation.PaginationNext(next, props)
				}).Key("next")
			}
		})
	})
	if arrowsOnly {
		message := tr("Page %d of %d")
		nav.Description(func() string { return fmt.Sprintf(message, current(), total()) })
	}
	return nav
}
