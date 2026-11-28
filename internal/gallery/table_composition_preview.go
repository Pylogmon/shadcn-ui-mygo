package gallery

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type tableCompositionPreviewState struct {
	sourceRecipePicker
	scrolls                   map[string]*ui.ScrollState
	assignees                 [3]control.SelectState
	docActions, createActions [3]creatorMenu
	quantities                [3]float64
	empty                     [3]bool
}

var tableCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Invoice Table (docs)"},
	{Value: "usage", Label: "Table usage (docs)"},
	{Value: "footer", Label: "Table Footer (docs)"},
	{Value: "actions", Label: "Table Actions (docs)"},
	{Value: "rtl", Label: "Translated Table"},
	{Value: "row-span", Label: "Table with Row Spans"},
	{Value: "create-basic", Label: "Create: Basic Table"},
	{Value: "create-footer", Label: "Create: Table with Footer"},
	{Value: "create-simple", Label: "Create: Simple Table"},
	{Value: "create-badges", Label: "Create: Table with Badges"},
	{Value: "create-actions", Label: "Create: Table with Actions"},
	{Value: "create-select", Label: "Create: Table with Select"},
	{Value: "create-input", Label: "Create: Table with Input"},
}

var tableSourceInvoices = [...]struct{ id, status, method, amount string }{
	{"INV001", "Paid", "Credit Card", "$250.00"},
	{"INV002", "Pending", "PayPal", "$150.00"},
	{"INV003", "Unpaid", "Bank Transfer", "$350.00"},
	{"INV004", "Paid", "Credit Card", "$450.00"},
	{"INV005", "Paid", "PayPal", "$550.00"},
	{"INV006", "Pending", "Bank Transfer", "$200.00"},
	{"INV007", "Unpaid", "Credit Card", "$300.00"},
}

var tableSourceTranslations = map[string]map[string]string{
	"ar": {
		"A list of your recent invoices.": "قائمة بفواتيرك الأخيرة.",
		"Invoice":                         "الفاتورة", "Status": "الحالة", "Method": "الطريقة", "Amount": "المبلغ",
		"Paid": "مدفوع", "Pending": "قيد الانتظار", "Unpaid": "غير مدفوع",
		"Credit Card": "بطاقة ائتمانية", "PayPal": "باي بال", "Bank Transfer": "تحويل بنكي", "Total": "المجموع",
	},
	"he": {
		"A list of your recent invoices.": "רשימת החשבוניות האחרונות שלך.",
		"Invoice":                         "חשבונית", "Status": "סטטוס", "Method": "שיטה", "Amount": "סכום",
		"Paid": "שולם", "Pending": "ממתין", "Unpaid": "לא שולם",
		"Credit Card": "כרטיס אשראי", "Bank Transfer": "העברה בנקאית", "Total": `סה"כ`,
	},
}

var tableSourcePeople = []control.Option{
	{Value: "sarah", Label: "Sarah Chen"},
	{Value: "marcus", Label: "Marc Rodriguez"},
	{Value: "emily", Label: "Emily Watson"},
	{Value: "david", Label: "David Kim"},
}

var tableSourceTasks = [...]struct{ name, assignee, status string }{
	{"Design homepage", "sarah", "In Progress"},
	{"Implement API", "marcus", "Pending"},
	{"Write tests", "emily", "Not Started"},
}

var tableSourceProducts = [...]struct {
	name, price string
	quantity    float64
}{
	{"Wireless Mouse", "$29.99", 1},
	{"Mechanical Keyboard", "$129.99", 2},
	{"USB-C Hub", "$49.99", 1},
}

func (p *tableCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	if p.scrolls == nil {
		p.scrolls = make(map[string]*ui.ScrollState)
		for i, task := range tableSourceTasks {
			p.assignees[i].Value = control.SelectSelection{Value: task.assignee, Valid: true}
		}
		for i, product := range tableSourceProducts {
			p.quantities[i] = product.quantity
		}
	}
	p.sourceRecipePicker.view(c, h, native, "source-table", "Table compositions", "Table configuration",
		"Table language", tableCompositionRecipes, func(child *ui.Context) { p.draw(child, h) })
}

func (p *tableCompositionPreviewState) draw(c *ui.Context, h *desktop.Host) {
	scroll := p.scrolls[p.recipe]
	if scroll == nil {
		scroll = &ui.ScrollState{}
		p.scrolls[p.recipe] = scroll
	}
	opts := display.TableOptions{Scroll: scroll}
	right := ui.End
	if c.Direction() == ui.RightToLeft {
		right = ui.Start
	}
	switch p.recipe {
	case "row-span":
		opts.Label = tr(c, "Weekly schedule")
		display.TableWith(c, opts,
			display.TableHeader(display.TableRow(display.TableRowProps{}, display.TableHead(tr(c, "Workstream")), display.TableHead(tr(c, "Day")), display.TableHead(tr(c, "Status")))),
			display.TableBody(
				display.TableRow(display.TableRowProps{Key: "monday"}, display.TableRowHead(tr(c, "Design"), display.TableCellProps{RowSpan: 2}), display.TableCell(tr(c, "Monday")), display.TableCell(tr(c, "In Progress"))),
				display.TableRow(display.TableRowProps{Key: "tuesday"}, display.TableCell(tr(c, "Tuesday")), display.TableCell(tr(c, "Pending"))),
				display.TableRow(display.TableRowProps{Key: "wednesday"}, display.TableRowHead(tr(c, "Engineering")), display.TableCell(tr(c, "Wednesday")), display.TableCell(tr(c, "Done"))),
			),
		)
	case "actions", "create-actions", "create-input":
		p.products(c, h, opts, &right)
	case "create-simple":
		opts.Label = "Team members"
		opts.Columns = []display.TableColumn{{}, {}, {Align: right}}
		display.TableWith(c, opts, tableSourceHeader(&right, "Name", "Email", "Role"), display.TableBody(
			display.TableRow(display.TableRowProps{Key: "sarah"}, tableSourceMedium("Sarah Chen"), display.TableCell("sarah.chen@acme.com"), display.TableCell("Admin")),
			display.TableRow(display.TableRowProps{Key: "marcus"}, tableSourceMedium("Marc Rodriguez"), display.TableCell("marcus.rodriguez@acme.com"), display.TableCell("User")),
			display.TableRow(display.TableRowProps{Key: "emily"}, tableSourceMedium("Emily Watson"), display.TableCell("emily.watson@acme.com"), display.TableCell("User")),
		))
	case "create-badges":
		tableSourceBadges(c, opts, &right)
	case "create-select":
		p.tasks(c, h, opts)
	default:
		p.invoices(c, opts, &right)
	}
}

func tableSourceHeader(lastAlign *ui.Align, values ...string) display.TableSection {
	cells := make([]display.TableCellProps, 0, len(values))
	for _, value := range values {
		cells = append(cells, display.TableHead(value))
	}
	cells[len(cells)-1].Align = lastAlign
	return display.TableHeader(display.TableRow(display.TableRowProps{Key: "header"}, cells...))
}

func tableSourceMedium(value string) display.TableCellProps {
	return display.TableCell(value, display.TableCellProps{Medium: true})
}

func (p *tableCompositionPreviewState) invoices(c *ui.Context, opts display.TableOptions, right *ui.Align) {
	translate := func(text string) string {
		if p.recipe == "rtl" {
			if value := tableSourceTranslations[p.language][text]; value != "" {
				return value
			}
		}
		return text
	}
	count, footer := len(tableSourceInvoices), true
	switch p.recipe {
	case "usage":
		count, footer = 1, false
	case "create-basic":
		count, footer = 3, false
	case "footer", "create-footer":
		count = 3
	}
	rows := make([]display.TableRowProps, 0, count)
	for _, invoice := range tableSourceInvoices[:count] {
		rows = append(rows, display.TableRow(display.TableRowProps{Key: invoice.id},
			tableSourceMedium(invoice.id), display.TableCell(translate(invoice.status)),
			display.TableCell(translate(invoice.method)), display.TableCell(invoice.amount),
		))
	}
	opts.Columns = []display.TableColumn{{Width: 100}, {}, {}, {Align: *right}}
	sections := []display.TableSection{
		tableSourceHeader(right, translate("Invoice"), translate("Status"), translate("Method"), translate("Amount")),
		display.TableBody(rows...),
		display.TableCaption(translate("A list of your recent invoices.")),
	}
	if footer {
		sections = append(sections, display.TableFooter(display.TableRow(display.TableRowProps{Key: "total"},
			display.TableCell(translate("Total"), display.TableCellProps{ColSpan: 3}), display.TableCell("$2,500.00"),
		)))
	}
	display.TableWith(c, opts, sections...)
}

func tableSourceBadges(c *ui.Context, opts display.TableOptions, right *ui.Align) {
	opts.Label = "Task priorities"
	opts.Columns = []display.TableColumn{{}, {}, {Align: *right}}
	badge := func(label, hue string) display.TableCellProps {
		return display.TableCell("", display.TableCellProps{Content: func(child *ui.Context) {
			shade := 700
			if theme.TokensOf(child).Dark {
				shade = 400
			}
			fg, _ := theme.Palette(hue, shade)
			bg, _ := theme.Palette(hue, 500)
			ui.Row(child).Padding(4, 8).Radius(999).Background(bg.Alpha(.1)).Children(func() {
				ui.Text(child, label).SingleLine().FontSize(12).LineHeight(4.0 / 3).FontWeight(500).TextColor(fg)
			})
		}})
	}
	display.TableWith(c, opts, tableSourceHeader(right, "Task", "Status", "Priority"), display.TableBody(
		display.TableRow(display.TableRowProps{Key: "design"}, tableSourceMedium("Design homepage"), badge("Completed", "green"), badge("High", "blue")),
		display.TableRow(display.TableRowProps{Key: "api"}, tableSourceMedium("Implement API"), badge("In Progress", "yellow"), badge("Medium", "gray")),
		display.TableRow(display.TableRowProps{Key: "tests"}, tableSourceMedium("Write tests"), badge("Pending", "gray"), badge("Low", "gray")),
	))
}

func (p *tableCompositionPreviewState) products(c *ui.Context, h *desktop.Host, opts display.TableOptions, right *ui.Align) {
	rows := make([]display.TableRowProps, 0, len(tableSourceProducts))
	actions := p.recipe != "create-input"
	menus := &p.docActions
	if p.recipe == "create-actions" {
		menus = &p.createActions
	}
	for i, product := range tableSourceProducts {
		row := display.TableRowProps{Key: product.name}
		price := display.TableCell(product.price)
		var cells []display.TableCellProps
		if actions {
			state := &menus[i]
			if !p.native {
				row.Expanded = &state.Open
			}
			menu := display.TableCell("", display.TableCellProps{Align: right, Content: func(child *ui.Context) {
				p.actionMenu(child, h, product.name, state)
			}})
			cells = []display.TableCellProps{tableSourceMedium(product.name), price, menu}
		} else {
			quantity := display.TableCell("", display.TableCellProps{Content: func(child *ui.Context) {
				zero := float64(0)
				control.NumberInput(child, &p.quantities[i], control.NumberInputProps{
					Label: "Quantity · " + product.name, Size: control.Small, Min: &zero, Empty: &p.empty[i],
				}).Width(80)
			}})
			cells = []display.TableCellProps{tableSourceMedium(product.name), quantity, price}
		}
		rows = append(rows, display.TableRow(row, cells...))
	}
	opts.Label = "Product quantities"
	header := tableSourceHeader(nil, "Product", "Quantity", "Price")
	if actions {
		opts.Label = "Product actions"
		header = tableSourceHeader(right, "Product", "Price", "Actions")
	}
	display.TableWith(c, opts, header, display.TableBody(rows...))
}

func (p *tableCompositionPreviewState) actionMenu(c *ui.Context, h *desktop.Host, product string, state *creatorMenu) {
	items := []overlay.MenuItem{
		{Key: "edit", Label: "Edit"}, {Key: "duplicate", Label: "Duplicate"}, {Separator: true}, {Key: "delete", Label: "Delete", Destructive: true},
	}
	button := control.ButtonProps{Variant: control.Ghost, Size: control.IconSmall, Icon: outlined.MoreHoriz(), Label: "Open menu"}
	var err error
	if p.native {
		_, err = desktop.NativeDropdownMenu(c, overlay.MenuProps{Items: items}, func(e ui.Element) {
			control.StyleButton(c, e, "", button).Description(product)
		})
	} else {
		anchor := control.Button(c, "", button).Description(product)
		_, err = desktop.DropdownMenu(c, h, "source-table-"+p.recipe+"-"+product, anchor, &state.Open, &state.Menu, desktop.MenuProps{
			Label: "Open menu", Items: items, Placement: mygo.PlacementBottomEnd, Gap: 4,
		})
	}
	if err != nil {
		p.popupError = err.Error()
	}
}

func (p *tableCompositionPreviewState) tasks(c *ui.Context, h *desktop.Host, opts display.TableOptions) {
	opts.Label = "Task assignees"
	rows := make([]display.TableRowProps, 0, len(tableSourceTasks))
	for i, task := range tableSourceTasks {
		state := &p.assignees[i]
		row := display.TableRowProps{Key: task.name}
		if !p.native {
			row.Expanded = &state.Open
		}
		assignee := display.TableCell("", display.TableCellProps{Content: func(child *ui.Context) {
			label := "Assignee · " + task.name
			if p.native {
				desktop.NativeSelect(child, &state.Value.Value, control.SelectProps{Label: label, Options: tableSourcePeople, Size: control.Small}).Width(160)
				return
			}
			e, err := desktop.SelectWith(child, h, "source-table-assignee-"+task.name, state,
				desktop.SelectWithProps{AlignItemWithTrigger: true}, func(*ui.Context) desktop.SelectViewProps {
					return desktop.SelectViewProps{
						Root:    control.SelectRootProps{Options: tableSourcePeople},
						Trigger: control.SelectTriggerProps{Label: label, Size: control.Small},
					}
				})
			e.Width(160)
			if err != nil {
				p.popupError = err.Error()
			}
		}})
		rows = append(rows, display.TableRow(row,
			tableSourceMedium(task.name), assignee, display.TableCell(task.status),
		))
	}
	display.TableWith(c, opts, tableSourceHeader(nil, "Task", "Assignee", "Status"), display.TableBody(rows...))
}
