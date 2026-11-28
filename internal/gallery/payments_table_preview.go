package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func (p *paymentsPreviewState) toolbar(c *ui.Context, host *desktop.Host, v paymentView) {
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		if v.has(paymentFilter) {
			input := control.Input(c, &p.table.Query, control.InputProps{
				Label: v.word(c, "Filter payment emails"), Placeholder: v.word(c, "Filter emails…"),
				OnChange: func(string) { p.table.Page = 0 },
			}).Width(300).MaxWidthPercent(100)
			if input.Changed() {
				c.Invalidate()
			}
		}
		if !v.has(paymentVisibility) {
			return
		}
		ui.Box(c).Grow(1)
		label, caption := v.word(c, "Payment columns"), v.word(c, "Columns")
		group, width := "", float32(210)
		button := control.ButtonProps{Variant: control.Outline, Size: control.Small, Label: label}
		if v.reusable {
			label, caption, group, width = "View", "View", "Toggle columns", 150
			button.Label, button.Icon = label, outlined.Tune()
		}
		items := make([]overlay.MenuItem, 0, 3)
		for i, column := range []struct{ id, title string }{{"status", "Status"}, {"email", "Email"}, {"amount", "Amount"}} {
			title := v.word(c, column.title)
			if v.language != "" {
				// The source's visibility menu displays the raw column IDs.
				title = column.title
			}
			items = append(items, overlay.MenuItem{Key: column.id, Label: title, Group: group, Checked: &p.visible[i]})
		}
		chosen := p.menu(c, host, paymentMenu{
			key: v.key + "columns", caption: caption, button: button, items: items,
			placement: mygo.PlacementBottomEnd, width: width, chevron: !v.reusable, handle: &p.columnTrigger,
		})
		for i, id := range []string{"status", "email", "amount"} {
			if chosen == id {
				p.table.SetColumnVisible(id, p.visible[i])
				c.Invalidate()
				break
			}
		}
		if p.restoreColumnFocus {
			p.restoreColumnFocus = false
			p.columnTrigger.Focus(c)
		}
	})
}

func (p *paymentsPreviewState) renderTable(c *ui.Context, host *desktop.Host, v paymentView, page []paymentPreviewRow) {
	start, amountAlign := ui.Start, ui.Start
	if v.has(paymentFormat) && v.language == "" && c.Direction() == ui.LeftToRight {
		amountAlign = ui.End
	}
	var columns []display.TableColumn
	var headers []display.TableCellProps
	if v.has(paymentSelection) {
		columns = append(columns, display.TableColumn{Key: "select", Width: 48})
		headers = append(headers, display.TableHead("", display.TableCellProps{
			Key: "select", Align: &start, Checkbox: true,
			Style:   func(e ui.Element) { e.Label(v.word(c, "Payment selection")) },
			Content: func(child *ui.Context) { p.selectPage(child, v, page) },
		}))
	}
	if !p.table.Hidden["status"] {
		columns = append(columns, display.TableColumn{Key: "status", Width: 120})
		headers = append(headers, display.TableHead(v.word(c, "Status"), display.TableCellProps{Key: "status", Align: &start}))
	}
	if !p.table.Hidden["email"] {
		columns = append(columns, display.TableColumn{Key: "email", Width: 240})
		header := display.TableCellProps{Key: "email", Align: &start}
		title := v.word(c, "Email")
		text := title
		if v.has(paymentSorting) {
			header.Style = func(e ui.Element) { e.Label(title).Sort(p.emailSort()) }
			header.Content = func(child *ui.Context) { p.emailHeader(child, host, v, title) }
			text = ""
		}
		headers = append(headers, display.TableHead(text, header))
	}
	if !p.table.Hidden["amount"] {
		columns = append(columns, display.TableColumn{Key: "amount", Width: 112, Align: amountAlign})
		headers = append(headers, display.TableHead(v.word(c, "Amount"), display.TableCellProps{Key: "amount", Align: &amountAlign}))
	}
	if v.has(paymentActions) {
		columns = append(columns, display.TableColumn{Key: "actions", Width: 56})
		headers = append(headers, display.TableHead("", display.TableCellProps{Key: "actions", Align: &start,
			Style: func(e ui.Element) { e.Label(v.word(c, "Payment actions")) }}))
	}
	body := make([]display.TableRowProps, 0, len(page))
	for _, row := range page {
		body = append(body, p.paymentRow(c, host, v, row))
	}
	if len(body) == 0 {
		center := ui.Center
		body = append(body, display.TableRow(display.TableRowProps{Key: "empty-payments"}, display.TableCell(v.word(c, "No results."),
			display.TableCellProps{Key: "empty", ColSpan: len(columns), Align: &center, Style: func(e ui.Element) { e.Height(96) }})))
	}
	spec := display.TableOptions{Label: v.word(c, "Recent payments"), Scroll: &p.scroll, Columns: columns}
	if v.legacy {
		spec.MinWidth = 600
	}
	table := display.TableWith(c.Key("payments-table"), spec,
		display.TableHeader(display.TableRow(display.TableRowProps{Key: "header"}, headers...)), display.TableBody(body...))
	if !v.legacy {
		t := theme.TokensOf(c)
		table.Border(1, t.Border).Radius(t.RadiusMD()).Clip()
	}
}

func (p *paymentsPreviewState) selectPage(c *ui.Context, v paymentView, page []paymentPreviewRow) {
	count := 0
	for _, row := range page {
		if p.table.Selection.Has(row.ID) {
			count++
		}
	}
	state := ui.CheckOff
	if count > 0 && count < len(page) {
		state = ui.CheckMixed
	} else if count > 0 {
		state = ui.CheckOn
	}
	if control.CheckboxState(c, &state, v.word(c, "Select all payments on page"), control.CheckboxProps{Disabled: len(page) == 0, Content: func(*ui.Context) {}}).Changed() {
		for _, row := range page {
			p.selectPayment(row.ID, state == ui.CheckOn)
		}
		c.Invalidate()
	}
}

func (p *paymentsPreviewState) selectPayment(id string, selected bool) {
	if selected {
		p.table.Selection.Add(id)
	} else {
		p.table.Selection.Remove(id)
	}
}

func (p *paymentsPreviewState) emailSort() ui.SortDirection {
	if p.table.Sort.Column != "email" {
		return ui.SortNone
	}
	if p.table.Sort.Descending {
		return ui.SortDescending
	}
	return ui.SortAscending
}

func (p *paymentsPreviewState) emailHeader(c *ui.Context, host *desktop.Host, v paymentView, title string) {
	button := control.ButtonProps{Label: v.word(c, "Sort payment emails"), Variant: control.Ghost, Size: control.Small, Icon: outlined.SwapVert()}
	if !v.reusable {
		if control.Button(c, title, button).Clicked() {
			p.table.Sort = ui.SortOrder{Column: "email", Descending: p.emailSort() == ui.SortAscending}
			c.Invalidate()
		}
		return
	}
	button.Label = title
	switch p.emailSort() {
	case ui.SortAscending:
		button.Icon = outlined.ArrowUpward()
	case ui.SortDescending:
		button.Icon = outlined.ArrowDownward()
	}
	switch p.menu(c, host, paymentMenu{
		key: v.key + "sort", caption: title, button: button, placement: mygo.PlacementBottomStart, width: 136,
		items: []overlay.MenuItem{
			{Key: "asc", Label: "Asc", Icon: outlined.ArrowUpward()},
			{Key: "desc", Label: "Desc", Icon: outlined.ArrowDownward()},
			{Separator: true}, {Key: "hide", Label: "Hide", Icon: outlined.VisibilityOff()},
		},
	}) {
	case "asc":
		p.table.Sort = ui.SortOrder{Column: "email"}
		c.Invalidate()
	case "desc":
		p.table.Sort = ui.SortOrder{Column: "email", Descending: true}
		c.Invalidate()
	case "hide":
		p.table.SetColumnVisible("email", false)
		p.visible[1] = false
		p.restoreColumnFocus = true
		c.Invalidate()
	}
}

func (p *paymentsPreviewState) paymentRow(c *ui.Context, host *desktop.Host, v paymentView, row paymentPreviewRow) display.TableRowProps {
	var cells []display.TableCellProps
	if v.has(paymentSelection) {
		cells = append(cells, display.TableCell("", display.TableCellProps{Key: "select", Checkbox: true, Content: func(child *ui.Context) {
			label := v.word(child, "Select payment ") + row.ID
			if v.language != "" {
				label = v.word(child, "Select row")
			}
			selected := p.table.Selection.Has(row.ID)
			if control.Checkbox(child, &selected, label, control.CheckboxProps{Content: func(*ui.Context) {}}).Changed() {
				p.selectPayment(row.ID, selected)
				child.Invalidate()
			}
		}}))
	}
	if !p.table.Hidden["status"] {
		cells = append(cells, display.TableCell(v.status(c, row), display.TableCellProps{Key: "status"}))
	}
	if !p.table.Hidden["email"] {
		email := row.Email
		if v.legacy || v.language != "" {
			email = strings.ToLower(email)
		}
		cells = append(cells, display.TableCell(email, display.TableCellProps{Key: "email"}))
	}
	if !p.table.Hidden["amount"] {
		cells = append(cells, display.TableCell(v.amount(row), display.TableCellProps{Key: "amount", Medium: v.has(paymentFormat)}))
	}
	if v.has(paymentActions) {
		cells = append(cells, display.TableCell("", display.TableCellProps{Key: "actions", Content: func(child *ui.Context) {
			p.rowMenu(child, host, v, row)
		}}))
	}
	return display.TableRow(display.TableRowProps{Key: row.ID, Selected: p.table.Selection.Has(row.ID)}, cells...)
}

func (p *paymentsPreviewState) rowMenu(c *ui.Context, host *desktop.Host, v paymentView, row paymentPreviewRow) {
	label := v.word(c, "Payment actions "+row.ID)
	width := float32(210)
	if v.language != "" {
		label, width = v.word(c, "Open menu"), 160
	}
	copyItem := overlay.MenuItem{Key: "copy", Label: v.word(c, "Copy payment ID"), Group: v.word(c, "Actions")}
	if v.legacy {
		copyItem.Icon = outlined.ContentCopy()
	}
	switch p.menu(c, host, paymentMenu{
		key:       v.key + "actions-" + row.ID,
		button:    control.ButtonProps{Variant: control.Ghost, Size: control.IconExtraSmall, Label: label, Icon: outlined.MoreHoriz()},
		placement: mygo.PlacementBottomEnd, width: width,
		items: []overlay.MenuItem{copyItem, {Separator: true},
			{Key: "customer", Label: v.word(c, "View customer")},
			{Key: "details", Label: v.word(c, "View payment details")},
		},
	}) {
	case "copy":
		p.copyID(c, row.ID)
	case "customer":
		p.detailID, p.detailKind = row.ID, "customer"
	case "details":
		p.detailID, p.detailKind = row.ID, "details"
	}
}

func (p *paymentsPreviewState) pager(c *ui.Context, host *desktop.Host, v paymentView, selected, total int) {
	pages := max(1, (total+p.table.PageSize-1)/p.table.PageSize)
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		if v.has(paymentSelection) {
			count := fmt.Sprintf(v.word(c, "%d of %d row(s) selected."), selected, total)
			ui.Text(c, count).MinWidth(0).Grow(1).FontSize(13).TextColor(theme.TokensOf(c).MutedForeground)
		} else {
			ui.Box(c).Grow(1)
		}
		if v.legacy {
			p.legacyPageSize(c, host, v)
			ui.Text(c, fmt.Sprintf(tr(c, "Page %d of %d"), p.table.Page+1, pages)).FontSize(13)
		}
		if v.reusable {
			p.reusablePager(c, host, v, pages, total)
			return
		}
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			for _, step := range []struct {
				caption, label string
				page           int
			}{
				{"Previous", "Previous payments page", p.table.Page - 1},
				{"Next", "Next payments page", p.table.Page + 1},
			} {
				button := control.Button(c.Key(step.caption), v.word(c, step.caption), control.ButtonProps{
					Label: v.word(c, step.label), Variant: control.Outline, Size: control.Small,
					Disabled: step.page < 0 || step.page >= pages,
				})
				if button.Clicked() {
					p.table.Page = step.page
					c.Invalidate()
				}
			}
		})
	})
}

func (p *paymentsPreviewState) legacyPageSize(c *ui.Context, host *desktop.Host, v paymentView) {
	ui.Text(c, tr(c, "Rows per page")).FontSize(13)
	chosen := p.menu(c, host, paymentMenu{
		key: v.key + "page-size", caption: strconv.Itoa(p.table.PageSize),
		button:    control.ButtonProps{Label: tr(c, "Payments page size"), Variant: control.Outline, Size: control.Small},
		placement: mygo.PlacementBottomEnd, width: 210, chevron: true,
		items: []overlay.MenuItem{
			{Key: "2", Label: tr(c, "2 per page (demo)")}, {Key: "5", Label: tr(c, "5 per page")}, {Key: "10", Label: tr(c, "10 per page")},
		},
	})
	if size, err := strconv.Atoi(chosen); err == nil {
		p.table.PageSize, p.table.Page = size, 0
		c.Invalidate()
	}
}

var paymentReusablePageSizes = []control.Option{
	{Value: "10", Label: "10"}, {Value: "20", Label: "20"}, {Value: "25", Label: "25"},
	{Value: "30", Label: "30"}, {Value: "40", Label: "40"}, {Value: "50", Label: "50"},
}

func (p *paymentsPreviewState) reusablePager(c *ui.Context, host *desktop.Host, v paymentView, pages, total int) {
	if total == 0 {
		pages = 0
	}
	ui.Row(c).MinWidth(0).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Rows per page").FontSize(13).FontWeight(500)
			props := control.SelectProps{Label: "Rows per page", Options: paymentReusablePageSizes}
			if p.native {
				control.NativeSelect(c, &p.pageSizeChoice, props).Width(70).MinWidth(0)
			} else {
				selectBox, err := desktop.Select(c, host, v.key+"size-select", &p.pageSizeChoice, props)
				selectBox.Width(70).MinWidth(0)
				if err != nil {
					p.popupError = err.Error()
				}
			}
		})
		if size, err := strconv.Atoi(p.pageSizeChoice); err == nil && size != p.table.PageSize {
			p.table.Page = p.table.Page * p.table.PageSize / size
			p.table.PageSize = size
			c.Invalidate()
		}
		ui.Text(c, fmt.Sprintf("Page %d of %d", p.table.Page+1, pages)).FontSize(13).FontWeight(500)
		width, _ := c.Size()
		rtl := c.Direction() == ui.RightToLeft
		first, previous, next, last := outlined.KeyboardDoubleArrowLeft(), outlined.KeyboardArrowLeft(), outlined.KeyboardArrowRight(), outlined.KeyboardDoubleArrowRight()
		if rtl {
			first, previous, next, last = last, next, previous, first
		}
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			button := func(label string, icon *ui.SVG, page int, disabled bool) {
				if control.Button(c.Key(label), "", control.ButtonProps{Label: label, Variant: control.Outline, Size: control.IconSmall, Icon: icon, Disabled: disabled}).Clicked() {
					p.table.Page = page
					c.Invalidate()
				}
			}
			if width >= 1024 {
				button("Go to first page", first, 0, p.table.Page == 0)
			}
			button("Go to previous page", previous, p.table.Page-1, p.table.Page == 0)
			button("Go to next page", next, p.table.Page+1, p.table.Page+1 >= pages)
			if width >= 1024 {
				button("Go to last page", last, pages-1, p.table.Page+1 >= pages)
			}
		})
	})
}
