package gallery

import (
	"fmt"
	"strconv"
	"strings"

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
	page              int
	rows, appliedRows string
	router            *ui.Router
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

func (p *paginationCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, h, native, paginationSourceKey, "Pagination compositions", "Pagination configuration", "Pagination language", paginationCompositionRecipes,
		func(child *ui.Context) { p.draw(child, h) }, "-rows")
}

func (p *paginationCompositionPreviewState) draw(c *ui.Context, h *desktop.Host) {
	if p.drafts == nil {
		p.drafts = make(map[string]*paginationCompositionDraft)
	}
	d := p.drafts[p.recipe]
	if d == nil {
		path := "/pagination-examples"
		if p.recipe == "router" {
			path = "/articles?page=2"
		}
		d = &paginationCompositionDraft{page: 2, rows: "25", appliedRows: "25", router: newRoutePreviewRouter(path)}
		p.drafts[p.recipe] = d
	}
	d.router.View(c, func(_ *ui.Route) {
		switch p.recipe {
		case "icons", "create-select":
			p.withRows(c, h, d)
		case "simple", "create-simple":
			p.pages(c, d, 5, true, false).FillWidth()
		default:
			p.pages(c, d, 10, false, false).FillWidth()
		}
	}).Grow(0)
}

func (p *paginationCompositionPreviewState) withRows(c *ui.Context, h *desktop.Host, d *paginationCompositionDraft) {
	ui.Row(c).FillWidth().MinWidth(0).Gap(16).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
		control.FieldWith(c.Key("rows"), control.FieldProps{Orientation: control.FieldHorizontal, LabelWidth: 112}, func(f *control.FieldScope) {
			f.Label(c, control.FieldLabelProps{Text: tr(c, "Rows per page")}, nil)
			f.Control(c, func() ui.Element {
				return p.choose(c, h, paginationSourceKey+"-rows", &d.rows, "Rows per page", paginationRows).Width(80).MinWidth(0)
			})
		}).Width(204).MaxWidthPercent(100).Shrink(0)
		if d.rows != d.appliedRows {
			d.page, d.appliedRows = 1, d.rows
		}
		size, _ := strconv.Atoi(d.rows)
		if size <= 0 {
			size = 25
		}
		total := (250 + size - 1) / size
		p.pages(c, d, total, false, true).Shrink(0)
	})
}

func (p *paginationCompositionPreviewState) pages(c *ui.Context, d *paginationCompositionDraft, total int, simple, arrowsOnly bool) ui.Element {
	routerLinks := p.recipe == "router"
	if routerLinks {
		page, err := strconv.Atoi(d.router.Query("page"))
		if err == nil && page >= 1 && page <= total {
			d.page = page
		}
	}
	d.page = max(1, min(total, d.page))
	page := d.page
	previous, next, pageName := "Previous", "Next", "Page "
	formatNumber := strconv.Itoa
	if p.recipe == "rtl" {
		switch p.language {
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
	activate := func(e ui.Element, n int) {
		if e.Changed() && d.page != n {
			d.page = n
			c.Invalidate()
		}
	}
	nav := navigation.PaginationNav(c, tr(c, "Source pagination"), func(current *ui.Context) {
		navigation.PaginationContent(current, func(list *ui.Context) {
			if !simple {
				navigation.PaginationItem(list.Key("previous"), func(item *ui.Context) {
					n := max(1, page-1)
					activate(navigation.PaginationPrevious(item, previous, navigation.PaginationLinkProps{
						URL: href(n), Label: previous, Disabled: n == page,
					}), n)
				})
			}
			if !arrowsOnly {
				first, last := 1, total
				if !simple {
					first = max(1, min(total-2, page-1))
					last = min(total, first+2)
				}
				if first > 1 {
					navigation.PaginationEllipsis(list.Key("before"))
				}
				for n := first; n <= last; n++ {
					navigation.PaginationItem(list.Key(n), func(item *ui.Context) {
						text := formatNumber(n)
						activate(navigation.PaginationLink(item, text, navigation.PaginationLinkProps{
							URL: href(n), Label: pageName + text, Active: n == page,
						}), n)
					})
				}
				if last < total {
					navigation.PaginationEllipsis(list.Key("after"))
				}
			}
			if !simple {
				navigation.PaginationItem(list.Key("next"), func(item *ui.Context) {
					n := min(total, page+1)
					activate(navigation.PaginationNext(item, next, navigation.PaginationLinkProps{
						URL: href(n), Label: next, Disabled: n == page,
					}), n)
				})
			}
		})
	})
	if arrowsOnly {
		nav.Description(fmt.Sprintf(tr(c, "Page %d of %d"), page, total))
	}
	return nav
}
