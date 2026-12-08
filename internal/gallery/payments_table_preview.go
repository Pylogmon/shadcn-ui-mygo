package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func (p *paymentsPreviewState) toolbar(host *desktop.Host, v paymentView) {

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		if v.has(paymentFilter) {
			control.Input(p.table.Query, control.InputProps{
				Label: v.word("Filter payment emails"), Placeholder: v.word("Filter emails…"),
				OnChange: func(string) { p.table.SetPage(0) },
			}).Style(s.Width(300), s.MaxWidth(s.Percent(100)))
		}
		if !v.has(paymentVisibility) {
			return
		}
		ui.Box().Style(s.Grow(1))
		label, caption := v.word("Payment columns"), v.word("Columns")
		group, width := "", float32(210)
		button := control.ButtonProps{Variant: control.Outline, Size: control.Small, Label: label}
		if v.reusable {
			label, caption, group, width = "View", "View", "Toggle columns", 150
			button.Label, button.Icon = label, outlined.Tune()
		}
		items := make([]overlay.MenuItem, 0, 3)
		for i, column := range []struct{ id, title string }{{"status", "Status"}, {"email", "Email"}, {"amount", "Amount"}} {
			title := v.word(column.title)
			if v.language != "" {
				// The source's visibility menu displays the raw column IDs.
				title = column.title
			}
			items = append(items, overlay.MenuItem{Key: column.id, Label: title, Group: group, Checked: signalField(&p.visible[i])})
		}
		p.menu(host, paymentMenu{
			key: v.key + "columns", caption: caption, button: button, items: items,
			placement: mygo.PlacementBottomEnd, width: width, chevron: !v.reusable, handle: &p.columnTrigger,
		}, func(chosen string) {
			for i, id := range []string{"status", "email", "amount"} {
				if chosen == id {
					p.table.SetColumnVisible(id, p.visible[i].Peek())

					break
				}
			}
		})
	})
}

func (p *paymentsPreviewState) renderTable(host *desktop.Host, v paymentView, page []paymentPreviewRow) {
	c := ui.Current()
	start, amountAlign := s.Start, s.Start
	if v.has(paymentFormat) && v.language == "" && ui.Untrack(c.Direction) == ui.LeftToRight {
		amountAlign = s.End
	}
	var columns []display.TableColumn
	var headers []display.TableCellProps
	if v.has(paymentSelection) {
		columns = append(columns, display.TableColumn{Key: "select", Width: 48})
		headers = append(headers, display.TableHead("", display.TableCellProps{
			Key: "select", Align: &start, Checkbox: true,
			Style:   func(e ui.Element) { e.Label(v.word("Payment selection")) },
			Content: func() { p.selectPage(v, page) },
		}))
	}
	if !p.table.Hidden["status"] {
		columns = append(columns, display.TableColumn{Key: "status", Width: 120})
		headers = append(headers, display.TableHead(v.word("Status"), display.TableCellProps{Key: "status", Align: &start}))
	}
	if !p.table.Hidden["email"] {
		columns = append(columns, display.TableColumn{Key: "email", Width: 240})
		header := display.TableCellProps{Key: "email", Align: &start}
		title := v.word("Email")
		text := title
		if v.has(paymentSorting) {
			header.Style = func(e ui.Element) {
				e.Label(title)
				ui.Watch(p.emailSort, func(direction, _ ui.SortDirection) { e.Sort(direction) })
			}
			header.Content = func() { p.emailHeader(host, v, title) }
			text = ""
		}
		headers = append(headers, display.TableHead(text, header))
	}
	if !p.table.Hidden["amount"] {
		columns = append(columns, display.TableColumn{Key: "amount", Width: 112, Align: amountAlign})
		headers = append(headers, display.TableHead(v.word("Amount"), display.TableCellProps{Key: "amount", Align: &amountAlign}))
	}
	if v.has(paymentActions) {
		columns = append(columns, display.TableColumn{Key: "actions", Width: 56})
		headers = append(headers, display.TableHead("", display.TableCellProps{Key: "actions", Align: &start,
			Style: func(e ui.Element) { e.Label(v.word("Payment actions")) }}))
	}
	body := make([]display.TableRowProps, 0, len(page))
	for _, row := range page {
		body = append(body, p.paymentRow(host, v, row))
	}
	if len(body) == 0 {
		center := s.Center
		body = append(body, display.TableRow(display.TableRowProps{Key: "empty-payments"}, display.TableCell(v.word("No results."),
			display.TableCellProps{Key: "empty", ColSpan: len(columns), Align: &center, Style: func(e ui.Element) { e.Style(s.Height(96)) }})))
	}
	spec := display.TableOptions{Label: v.word("Recent payments"), Scroll: scrollState(&p.scroll), Columns: columns}
	if v.legacy {
		spec.MinWidth = 600
	}
	table := display.TableWith(spec,
		display.TableHeader(display.TableRow(display.TableRowProps{Key: "header"}, headers...)), display.TableBody(body...)).Key("payments-table")
	if !v.legacy {
		t := theme.TokensOf()
		table.Style(s.BorderWidth(1), s.BorderColor(t.Border), s.Radius(t.RadiusMD()))
	}
}

func (p *paymentsPreviewState) selectPage(v paymentView, page []paymentPreviewRow) {
	read := func() ui.CheckState {
		count := 0
		for _, row := range page {
			if p.table.Selection.Has(row.ID) {
				count++
			}
		}
		switch {
		case count == 0:
			return ui.CheckOff
		case count == len(page):
			return ui.CheckOn
		default:
			return ui.CheckMixed
		}
	}
	state := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(value, _ ui.CheckState) { state.Set(value) })
	control.CheckboxState(state, v.word("Select all payments on page"), control.CheckboxProps{Disabled: len(page) == 0, Content: func() {}}).OnChange(func() {
		selected := state.Peek() == ui.CheckOn
		for _, row := range page {
			p.table.Selection.Set(row.ID, selected)
		}
	})
}

func (p *paymentsPreviewState) emailSort() ui.SortDirection {
	order := signalField(&p.table.Sort).Get()
	if order.Column != "email" {
		return ui.SortNone
	}
	if order.Descending {
		return ui.SortDescending
	}
	return ui.SortAscending
}

func (p *paymentsPreviewState) emailHeader(host *desktop.Host, v paymentView, title string) {

	c := ui.Current()
	button := control.ButtonProps{Label: v.word("Sort payment emails"), Variant: control.Ghost, Size: control.Small, Icon: outlined.SwapVert()}
	if !v.reusable {
		control.Button(title, button).OnClick(func() {
			signalField(&p.table.Sort).Set(ui.SortOrder{Column: "email", Descending: p.emailSort() == ui.SortAscending})
		})
		return
	}
	button.Label = title
	button.IconSource = func() *ui.SVG {
		switch p.emailSort() {
		case ui.SortAscending:
			return outlined.ArrowUpward()
		case ui.SortDescending:
			return outlined.ArrowDownward()
		default:
			return button.Icon
		}
	}
	p.menu(host, paymentMenu{
		key: v.key + "sort", caption: title, button: button, placement: mygo.PlacementBottomStart, width: 136,
		items: []overlay.MenuItem{
			{Key: "asc", Label: "Asc", Icon: outlined.ArrowUpward()},
			{Key: "desc", Label: "Desc", Icon: outlined.ArrowDownward()},
			{Separator: true}, {Key: "hide", Label: "Hide", Icon: outlined.VisibilityOff()},
		},
	}, func(chosen string) {
		switch chosen {
		case "asc":
			signalField(&p.table.Sort).Set(ui.SortOrder{Column: "email"})

		case "desc":
			signalField(&p.table.Sort).Set(ui.SortOrder{Column: "email", Descending: true})

		case "hide":
			p.table.SetColumnVisible("email", false)
			signalField(&p.visible[1]).Set(false)
			c.Post(func() { p.columnTrigger.Focus() })

		}
	})
}

func (p *paymentsPreviewState) paymentRow(host *desktop.Host, v paymentView, row paymentPreviewRow) display.TableRowProps {
	var cells []display.TableCellProps
	if v.has(paymentSelection) {
		cells = append(cells, display.TableCell("", display.TableCellProps{Key: "select", Checkbox: true, Content: func() {

			label := v.word("Select payment ") + row.ID
			if v.language != "" {
				label = v.word("Select row")
			}
			read := func() bool { return p.table.Selection.Has(row.ID) }
			selected := ui.NewSignal(p.table.Selection.PeekHas(row.ID))
			ui.Watch(read, func(value, _ bool) { selected.Set(value) })
			control.Checkbox(selected, label, control.CheckboxProps{Content: func() {}}).OnChange(func() {
				p.table.Selection.Set(row.ID, selected.Peek())
			})
		}}))
	}
	if !p.table.Hidden["status"] {
		cells = append(cells, display.TableCell(v.status(row), display.TableCellProps{Key: "status"}))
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
		cells = append(cells, display.TableCell("", display.TableCellProps{Key: "actions", Content: func() {
			p.rowMenu(host, v, row)
		}}))
	}
	return display.TableRow(display.TableRowProps{Key: row.ID, SelectedState: func() bool { return p.table.Selection.Has(row.ID) }}, cells...)
}

func (p *paymentsPreviewState) rowMenu(host *desktop.Host, v paymentView, row paymentPreviewRow) {
	c := ui.Current()
	label := v.word("Payment actions " + row.ID)
	width := float32(210)
	if v.language != "" {
		label, width = v.word("Open menu"), 160
	}
	copyItem := overlay.MenuItem{Key: "copy", Label: v.word("Copy payment ID"), Group: v.word("Actions")}
	if v.legacy {
		copyItem.Icon = outlined.ContentCopy()
	}
	p.menu(host, paymentMenu{
		key:       v.key + "actions-" + row.ID,
		button:    control.ButtonProps{Variant: control.Ghost, Size: control.IconExtraSmall, Label: label, Icon: outlined.MoreHoriz()},
		placement: mygo.PlacementBottomEnd, width: width,
		items: []overlay.MenuItem{copyItem, {Separator: true},
			{Key: "customer", Label: v.word("View customer")},
			{Key: "details", Label: v.word("View payment details")},
		},
	}, func(chosen string) {
		switch chosen {
		case "copy":
			p.copyID(c, row.ID)
		case "customer":
			p.detailID, p.detailKind = row.ID, "customer"
			p.updateFeedback()
		case "details":
			p.detailID, p.detailKind = row.ID, "details"
			p.updateFeedback()
		}
	})
}

func (p *paymentsPreviewState) pager(host *desktop.Host, v paymentView, selected, total func() int) {
	pages := func() int { return max(1, p.table.PageCount(total())) }
	page := func() int {
		_ = pages()
		return p.table.Page
	}
	t := ui.Untrack(theme.TokensOf)
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		if v.has(paymentSelection) {
			count := func() string { return fmt.Sprintf(v.word("%d of %d row(s) selected."), selected(), total()) }
			ui.Text(count).Style(s.MinWidth(0), s.Grow(1), s.FontSize(13), s.TextColor(t.MutedForeground))
		} else {
			ui.Box().Style(s.Grow(1))
		}
		if v.legacy {
			p.legacyPageSize(host, v, total)
			ui.Text(func() string { return fmt.Sprintf(tr("Page %d of %d"), page()+1, pages()) }).Style(s.FontSize(13))
		}
		if v.reusable {
			p.reusablePager(host, v, page, total)
			return
		}
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			for _, step := range []struct {
				caption, label string
				offset         int
			}{
				{"Previous", "Previous payments page", -1},
				{"Next", "Next payments page", 1},
			} {
				target := func() int { return page() + step.offset }
				button := control.Button(v.word(step.caption), control.ButtonProps{
					Label: v.word(step.label), Variant: control.Outline, Size: control.Small,
				}).Key(step.caption)
				button.Disabled(func() bool { return target() < 0 || target() >= pages() }).OnClick(func() {
					p.table.SetPage(target())
				})
			}
		})
	})
}

func (p *paymentsPreviewState) legacyPageSize(host *desktop.Host, v paymentView, total func() int) {
	ui.Text(tr("Rows per page")).Style(s.FontSize(13))
	p.menu(host, paymentMenu{
		key: v.key + "page-size", captionSource: p.pageSizeChoice.Get,
		button:    control.ButtonProps{Label: tr("Payments page size"), Variant: control.Outline, Size: control.Small},
		placement: mygo.PlacementBottomEnd, width: 210, chevron: true,
		items: []overlay.MenuItem{
			{Key: "2", Label: tr("2 per page (demo)")}, {Key: "5", Label: tr("5 per page")}, {Key: "10", Label: tr("10 per page")},
		},
	}, func(chosen string) {
		if size, err := strconv.Atoi(chosen); err == nil {
			p.table.SetPageSize(size, total())
			p.table.SetPage(0)
			p.pageSizeChoice.Set(chosen)
		}
	})
}

var paymentReusablePageSizes = []control.Option{
	{Value: "10", Label: "10"}, {Value: "20", Label: "20"}, {Value: "25", Label: "25"},
	{Value: "30", Label: "30"}, {Value: "40", Label: "40"}, {Value: "50", Label: "50"},
}

func (p *paymentsPreviewState) reusablePager(host *desktop.Host, v paymentView, page, total func() int) {
	c := ui.Current()
	pages := func() int { return p.table.PageCount(total()) }
	ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("Rows per page").Style(s.FontSize(13), s.FontWeight(500))
			props := control.SelectProps{Label: "Rows per page", Options: paymentReusablePageSizes, OnChange: func(value string) {
				if size, err := strconv.Atoi(value); err == nil {
					p.table.SetPageSize(size, total())
				}
			}}
			if p.native {
				control.NativeSelect(p.pageSizeChoice, props).Style(s.Width(70), s.MinWidth(0))
			} else {
				selectBox, err := previewSelect(host, v.key+"size-select", p.pageSizeChoice, props)
				selectBox.Style(s.Width(70), s.MinWidth(0))
				if err != nil {
					p.popupError = err.Error()
				}
			}
		})
		ui.Text(func() string { return fmt.Sprintf("Page %d of %d", min(page()+1, pages()), pages()) }).Style(s.FontSize(13), s.FontWeight(500))
		first, previous, next, last := outlined.KeyboardDoubleArrowLeft(), outlined.KeyboardArrowLeft(), outlined.KeyboardArrowRight(), outlined.KeyboardDoubleArrowRight()
		if c.Direction() == ui.RightToLeft {
			first, previous, next, last = last, next, previous, first
		}
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			button := func(label string, icon *ui.SVG, target func() int, disabled func() bool) {
				control.Button("", control.ButtonProps{Label: label, Variant: control.Outline, Size: control.IconSmall, Icon: icon}).
					Key(label).Disabled(disabled).OnClick(func() { p.table.SetPage(target()) })
			}
			wide := func() bool { return c.Size().Get().Width >= 1024 }
			noPrevious := func() bool { return page() == 0 }
			noNext := func() bool { return page()+1 >= pages() }
			ui.Show(wide, func() { button("Go to first page", first, func() int { return 0 }, noPrevious) })
			button("Go to previous page", previous, func() int { return page() - 1 }, noPrevious)
			button("Go to next page", next, func() int { return page() + 1 }, noNext)
			ui.Show(wide, func() { button("Go to last page", last, func() int { return pages() - 1 }, noNext) })
		})
	})
}
