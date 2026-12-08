package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type paymentPreviewRow struct {
	ID, Status, Email string
	Amount            float64
}

// The five records in the fixed data-table-demo.tsx, in original order.
var paymentPreviewRows = []paymentPreviewRow{
	{"m5gr84i9", "success", "ken99@example.com", 316},
	{"3u1reuv4", "success", "Abe45@example.com", 242},
	{"derv1ws0", "processing", "Monserrat44@example.com", 837},
	{"5kma53ae", "success", "Silas22@example.com", 874},
	{"bhqecj4p", "failed", "carmella@example.com", 721},
}

const paymentMenuPrefix = "payment-"

var legacyPaymentView = paymentView{key: paymentMenuPrefix, rows: paymentPreviewRows, features: paymentFull, legacy: true}

// App-owned query, sort, selection, visibility and paging use public table
// values. Scroll position and drafts survive view changes.
type paymentsPreviewState struct {
	ready, native                    bool
	table                            display.DataTableState
	pageSizeChoice                   *ui.Signal[string]
	visible                          [3]*ui.Signal[bool]
	tableMount                       uint64
	feedbackRevision                 *ui.Signal[uint64]
	scroll                           *ui.ScrollState
	columnTrigger                    ui.Element
	detailID, detailKind             string
	popupError, copiedID, copyTarget string
	copyPending                      bool
	copySerial                       uint64
}

func (p *paymentsPreviewState) initialize(native bool) {
	p.native = native
	if p.ready {
		return
	}
	p.ready = true
	p.table.PageSize = 10
	p.table.Query = ui.NewSignal("")
	p.table.Sort = ui.NewSignal(ui.SortOrder{})
	p.table.Selection = ui.NewSet[any]()
	p.pageSizeChoice = ui.NewSignal("10")
	p.visible = [3]*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)}
	p.feedbackRevision = ui.NewSignal(uint64(0))
}

func (p *paymentsPreviewState) updateFeedback() {
	p.feedbackRevision.Update(func(n uint64) uint64 { return n + 1 })
}

func (v paymentView) dataProps() display.DataTableProps[paymentPreviewRow] {
	return display.DataTableProps[paymentPreviewRow]{Rows: v.rows, Key: func(row paymentPreviewRow) any { return row.ID }, Search: func(row paymentPreviewRow, query string) bool {
		return strings.Contains(strings.ToLower(row.Email), query)
	}, Columns: []display.DataColumn[paymentPreviewRow]{
		{ID: "status", Title: "Status", Value: func(row paymentPreviewRow) string { return row.Status }, Unsortable: true},
		{ID: "email", Title: "Email", Value: func(row paymentPreviewRow) string { return strings.ToLower(row.Email) }},
		{ID: "amount", Title: "Amount", Value: v.amount, Unsortable: true},
	}}
}

func (p *paymentsPreviewState) filteredSelected(props display.DataTableProps[paymentPreviewRow]) int {
	// The delivered row model owns filtering. Order is irrelevant to counts.
	all := display.DataTableState{Query: p.table.Query, Filters: p.table.Filters, PageSize: max(1, len(props.Rows))}
	rows, _ := display.DataRows(&all, props)
	selected := 0
	for _, row := range rows {
		if p.table.Selection.Has(row.ID) {
			selected++
		}
	}
	return selected
}

func (p *paymentsPreviewState) copyID(c *ui.Context, id string) {
	p.copySerial++
	serial := p.copySerial
	p.copiedID, p.copyTarget, p.copyPending = "", id, true
	p.updateFeedback()
	c.WriteClipboardThen(id, func(err error) {
		if serial != p.copySerial {
			return
		}
		p.copyPending = false
		if err == nil {
			p.copiedID = id
		}
		p.updateFeedback()
	})
}

func (p *paymentsPreviewState) copyFeedback(v paymentView) string {
	switch {
	case p.copyTarget == "":
		return ""
	case p.copyPending:
		return v.word("Copying payment ID…")
	case p.copiedID != "":
		return fmt.Sprintf(v.word("Copied payment ID %s."), p.copiedID)
	default:
		return fmt.Sprintf(v.word("Could not copy payment ID %s. Try again."), p.copyTarget)
	}
}

type paymentMenu struct {
	key, caption  string
	captionSource func() string
	button        control.ButtonProps
	items         []overlay.MenuItem
	placement     mygo.Placement
	width         float32
	chevron       bool
	handle        *ui.Element
}

func (p *paymentsPreviewState) menu(host *desktop.Host, options paymentMenu, choose func(string)) {
	content := func(e ui.Element) {
		if options.handle != nil {
			e.Ref(options.handle)
		}
		label := options.caption
		if options.captionSource != nil {
			label = ""
		}
		control.StyleButton(e, label, options.button)
		e.Children(func() {
			if options.captionSource != nil {
				ui.Text(options.captionSource).Style(s.SingleLine(true))
			}
			if options.chevron {
				material.Icon(outlined.ExpandMore(), material.Props{Size: 14})
			}
		})
	}
	props := overlay.MenuProps{OnChoose: choose, Items: options.items}
	if p.native {
		desktop.NativeMenu(props, content)
		return
	}
	open := ui.NewSignal(false)
	if host == nil {
		overlay.InWindowDropdownMenu(open, props, content)
		return
	}
	anchor := ui.ButtonBase()
	content(anchor)
	if err := desktop.DropdownMenu(host, options.key, anchor, open, &desktop.MenuState{}, desktop.MenuProps{
		OnChoose: choose, Label: options.button.Label, Items: options.items, Placement: options.placement, Width: options.width, Gap: 4,
	}); err != nil {
		p.popupError = "Could not open payment menu: " + err.Error()
	}
}

func (p *paymentsPreviewState) view(host *desktop.Host, native bool) {

	display.Card(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(16)).Children(func() {
			paymentsHeading()
			p.draw(host, native, legacyPaymentView)
		})
	}).Key("payments-source-preview").Role(ui.RoleGroup).Label(tr("Payments example"))
}

type paymentPage struct {
	rows   []paymentPreviewRow
	total  int
	hidden [3]bool
	sort   ui.SortOrder
}

func (p *paymentsPreviewState) draw(host *desktop.Host, native bool, v paymentView) {
	p.initialize(native)
	t := ui.Untrack(theme.TokensOf)
	if v.legacy {
		ui.Text(tr("Filter recent payments, choose columns, and select the rows on each page.")).Style(s.TextColor(t.MutedForeground))
	}
	if v.has(paymentFilter) || v.has(paymentVisibility) {
		p.toolbar(host, v)
	}
	props := v.dataProps()
	page := ui.NewMemoFunc(func() paymentPage {
		rows, total := display.DataRows(&p.table, props)
		hidden := [3]bool{p.table.Hidden["status"], p.table.Hidden["email"], p.table.Hidden["amount"]}
		return paymentPage{rows: rows, total: total, hidden: hidden, sort: p.table.Sort.Get()}
	}, func(a, b paymentPage) bool {
		return a.total == b.total && a.hidden == b.hidden && a.sort == b.sort && slices.Equal(a.rows, b.rows)
	})
	ui.DynamicOn(func() *paymentPage { return new(page.Get()) }, func(data *paymentPage) {
		p.tableMount++
		tableView := v
		tableView.key = fmt.Sprintf("%s%d-", v.key, p.tableMount)
		p.renderTable(host, tableView, data.rows)
	})
	if v.has(paymentPagination) {
		total := func() int { return page.Get().total }
		p.pager(host, v, func() int { return p.filteredSelected(props) }, total)
	}
	ui.DynamicOn(func() [2]string {
		p.feedbackRevision.Get()
		return [2]string{p.detailID, p.detailKind}
	}, func(detail [2]string) {
		if detail[0] != "" {
			p.details(v, detail[0], detail[1])
		}
	})
	feedback := func() string {
		p.feedbackRevision.Get()
		return p.copyFeedback(v)
	}
	ui.Show(func() bool { return feedback() != "" }, func() { ui.Text(feedback).Role(ui.RoleStatus) })
	failure := func() string {
		p.feedbackRevision.Get()
		return p.popupError
	}
	ui.Show(func() bool { return failure() != "" }, func() { ui.Text(failure).Role(ui.RoleAlert) })
}

func (p *paymentsPreviewState) details(v paymentView, id, kind string) {
	for _, row := range v.rows {
		if row.ID != id {
			continue
		}
		t := theme.TokensOf()
		ui.Column().Key("payment-details").Style(s.Width(s.Fill), s.Padding(12), s.Gap(6), s.BorderWidth(1), s.BorderColor(t.Border), s.Radius(t.RadiusMD())).Children(func() {
			if kind == "customer" {
				ui.Text(v.word("Customer contact")).Style(s.FontWeight(600))
				ui.Text(row.Email)
			} else {
				ui.Text(v.word("Payment details · ") + row.ID).Style(s.FontWeight(600))
				status := v.status(row)
				if v.legacy {
					status = row.Status
				}
				ui.Textf("%s · %s · %s", status, v.amount(row), row.Email)
			}
			control.Button(v.word("Close details"), control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall}).OnClick(func() {
				p.detailID = ""
				p.updateFeedback()
			})
		})
		break
	}
}
