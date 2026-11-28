package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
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

type paymentPreviewMenu struct {
	open  bool
	state desktop.MenuState
}

// App-owned query, sort, selection, visibility and paging use public table
// values. Menu state/scroll survive frames; no Context/Element is retained.
type paymentsPreviewState struct {
	ready, native                    bool
	table                            display.DataTableState
	pageSizeChoice                   string
	visible                          [3]bool
	menus                            map[string]*paymentPreviewMenu
	scroll                           ui.ScrollState
	columnTrigger                    ui.Handle
	restoreColumnFocus               bool
	detailID, detailKind             string
	popupError, copiedID, copyTarget string
	copyPending                      bool
	copySerial                       uint64
}

func (p *paymentsPreviewState) initialize(host *desktop.Host, native bool) {
	if !p.ready {
		p.ready = true
		p.table.PageSize, p.pageSizeChoice = 10, "10"
		p.visible = [3]bool{true, true, true}
		p.menus = map[string]*paymentPreviewMenu{}
	}
	if p.native != native {
		p.native = native
		for key, state := range p.menus {
			state.open = false
			state.state.Reset()
			if host != nil {
				host.Close(key)
			}
		}
	}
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
	c.WriteClipboardThen(id, func(err error) {
		if serial != p.copySerial {
			return
		}
		p.copyPending = false
		if err == nil {
			p.copiedID = id
		}
	})
}

func (p *paymentsPreviewState) copyFeedback(c *ui.Context, v paymentView) string {
	switch {
	case p.copyTarget == "":
		return ""
	case p.copyPending:
		return v.word(c, "Copying payment ID…")
	case p.copiedID != "":
		return fmt.Sprintf(v.word(c, "Copied payment ID %s."), p.copiedID)
	default:
		return fmt.Sprintf(v.word(c, "Could not copy payment ID %s. Try again."), p.copyTarget)
	}
}

type paymentMenu struct {
	key, caption string
	button       control.ButtonProps
	items        []overlay.MenuItem
	placement    mygo.Placement
	width        float32
	chevron      bool
	handle       *ui.Handle
}

func (p *paymentsPreviewState) menu(c *ui.Context, host *desktop.Host, options paymentMenu) string {
	content := func(e ui.Element) {
		if options.handle != nil {
			e.Bind(options.handle)
		}
		if options.chevron {
			e.Children(func() { material.Icon(c, outlined.ExpandMore(), material.Props{Size: 14}) })
		}
		if e.Clicked() {
			p.popupError = ""
		}
	}
	var chosen string
	var err error
	if p.native {
		chosen, err = desktop.NativeMenu(c, overlay.MenuProps{Items: options.items}, func(e ui.Element) {
			control.StyleButton(c, e, options.caption, options.button)
			content(e)
		})
	} else {
		state := p.menus[options.key]
		if state == nil {
			state = &paymentPreviewMenu{}
			p.menus[options.key] = state
		}
		anchor := control.Button(c, options.caption, options.button)
		content(anchor)
		chosen, err = desktop.DropdownMenu(c, host, options.key, anchor, &state.open, &state.state, desktop.MenuProps{
			Label: options.button.Label, Items: options.items, Placement: options.placement, Width: options.width, Gap: 4,
		})
	}
	if err != nil {
		p.popupError = "Could not open payment menu: " + err.Error()
	}
	return chosen
}

func (p *paymentsPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	display.Card(c.Key("payments-source-preview"), func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
			paymentsHeading(c)
			p.draw(c, host, native, legacyPaymentView)
		})
	}).Role(ui.RoleGroup).Label(tr(c, "Payments example"))
}

func (p *paymentsPreviewState) draw(c *ui.Context, host *desktop.Host, native bool, v paymentView) {
	if p.ready && p.native != native && v.reusable && host != nil {
		host.Close(v.key + "size-select")
	}
	p.initialize(host, native)
	t := theme.TokensOf(c)
	if v.legacy {
		ui.Text(c, tr(c, "Filter recent payments, choose columns, and select the rows on each page.")).TextColor(t.MutedForeground)
	}
	if v.has(paymentFilter) || v.has(paymentVisibility) {
		p.toolbar(c, host, v)
	}
	props := v.dataProps()
	page, total := display.DataRows(&p.table, props)
	p.renderTable(c, host, v, page)
	if v.has(paymentPagination) {
		selected := 0
		if v.has(paymentSelection) {
			selected = p.filteredSelected(props)
		}
		p.pager(c, host, v, selected, total)
	}
	if p.detailID != "" {
		p.details(c, v)
	}
	if feedback := p.copyFeedback(c, v); feedback != "" {
		ui.Text(c, feedback).Role(ui.RoleStatus)
	}
	if p.popupError != "" {
		ui.Text(c, p.popupError).Role(ui.RoleAlert)
	}
}

func (p *paymentsPreviewState) details(c *ui.Context, v paymentView) {
	for _, row := range v.rows {
		if row.ID != p.detailID {
			continue
		}
		t := theme.TokensOf(c)
		ui.Column(c.Key("payment-details")).FillWidth().Padding(12).Gap(6).Border(1, t.Border).Radius(t.RadiusMD()).Children(func() {
			if p.detailKind == "customer" {
				ui.Text(c, v.word(c, "Customer contact")).FontWeight(600)
				ui.Text(c, row.Email)
			} else {
				ui.Text(c, v.word(c, "Payment details · ")+row.ID).FontWeight(600)
				status := v.status(c, row)
				if v.legacy {
					status = row.Status
				}
				ui.Text(c, fmt.Sprintf("%s · %s · %s", status, v.amount(row), row.Email))
			}
			if control.Button(c, v.word(c, "Close details"), control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall}).Clicked() {
				p.detailID = ""
				c.Invalidate()
			}
		})
		break
	}
}
