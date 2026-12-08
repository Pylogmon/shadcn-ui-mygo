package gallery

import (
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

type tableCompositionPreviewState struct {
	sourceRecipePicker
	scrolls                   map[string]*ui.ScrollState
	assignees                 [3]*ui.Signal[control.SelectState]
	nativeAssignees           [3]*ui.Signal[string]
	docActions, createActions [3]creatorMenu
	quantities                [3]*ui.Signal[float64]
	empty                     [3]*ui.Signal[bool]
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

func (p *tableCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.scrolls == nil {
		p.scrolls = make(map[string]*ui.ScrollState)
		for i, task := range tableSourceTasks {
			p.assignees[i] = control.NewSelectState(control.SelectState{Value: control.SelectSelection{Value: task.assignee, Valid: true}})
			p.nativeAssignees[i] = ui.NewSignal(task.assignee)
		}
		for i, product := range tableSourceProducts {
			p.quantities[i] = ui.NewSignal(product.quantity)
		}
	}
	p.sourceRecipePicker.view(h, native, "source-table", "Table compositions", "Table configuration",
		"Table language", tableCompositionRecipes, func() { p.draw(h) })
}

func (p *tableCompositionPreviewState) draw(h *desktop.Host) {
	c := ui.Current()
	recipe := p.recipe.Peek()
	scroll := p.scrolls[recipe]
	if scroll == nil {
		scroll = ui.NewScrollState()
		p.scrolls[recipe] = scroll
	}
	opts := display.TableOptions{Scroll: scroll}
	right := s.End
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		right = s.Start
	}
	switch recipe {
	case "row-span":
		opts.Label = tr("Weekly schedule")
		display.TableWith(opts,
			display.TableHeader(display.TableRow(display.TableRowProps{}, display.TableHead(tr("Workstream")), display.TableHead(tr("Day")), display.TableHead(tr("Status")))),
			display.TableBody(
				display.TableRow(display.TableRowProps{Key: "monday"}, display.TableRowHead(tr("Design"), display.TableCellProps{RowSpan: 2}), display.TableCell(tr("Monday")), display.TableCell(tr("In Progress"))),
				display.TableRow(display.TableRowProps{Key: "tuesday"}, display.TableCell(tr("Tuesday")), display.TableCell(tr("Pending"))),
				display.TableRow(display.TableRowProps{Key: "wednesday"}, display.TableRowHead(tr("Engineering")), display.TableCell(tr("Wednesday")), display.TableCell(tr("Done"))),
			),
		)
	case "actions", "create-actions", "create-input":
		p.products(h, opts, &right)
	case "create-simple":
		opts.Label = "Team members"
		opts.Columns = []display.TableColumn{{}, {}, {Align: right}}
		display.TableWith(opts, tableSourceHeader(&right, "Name", "Email", "Role"), display.TableBody(
			display.TableRow(display.TableRowProps{Key: "sarah"}, tableSourceMedium("Sarah Chen"), display.TableCell("sarah.chen@acme.com"), display.TableCell("Admin")),
			display.TableRow(display.TableRowProps{Key: "marcus"}, tableSourceMedium("Marc Rodriguez"), display.TableCell("marcus.rodriguez@acme.com"), display.TableCell("User")),
			display.TableRow(display.TableRowProps{Key: "emily"}, tableSourceMedium("Emily Watson"), display.TableCell("emily.watson@acme.com"), display.TableCell("User")),
		))
	case "create-badges":
		tableSourceBadges(opts, &right)
	case "create-select":
		p.tasks(h, opts)
	default:
		p.invoices(opts, &right)
	}
}

func tableSourceHeader(lastAlign *s.Alignment, values ...string) display.TableSection {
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

func (p *tableCompositionPreviewState) invoices(opts display.TableOptions, right *s.Alignment) {
	recipe := p.recipe.Peek()
	var translations map[string]string
	if recipe == "rtl" {
		translations = tableSourceTranslations[p.language.Peek()]
	}
	translate := func(text string) string {
		if value := translations[text]; value != "" {
			return value
		}
		return text
	}
	count, footer := len(tableSourceInvoices), true
	switch recipe {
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
	opts.Columns = []display.TableColumn{{Width: 100}, {}, {}, {Align: tableSourceAlignment(right)}}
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
	display.TableWith(opts, sections...)
}

func tableSourceBadges(opts display.TableOptions, right *s.Alignment) {
	opts.Label = "Task priorities"
	opts.Columns = []display.TableColumn{{}, {}, {Align: tableSourceAlignment(right)}}
	badge := func(label, hue string) display.TableCellProps {
		return display.TableCell("", display.TableCellProps{Content: func() {
			shade := 700
			if theme.TokensOf().Dark {
				shade = 400
			}
			fg, _ := theme.Palette(hue, shade)
			bg, _ := theme.Palette(hue, 500)
			ui.Row().Style(s.Padding(4, 8), s.Radius(999), s.Background(bg.Alpha(.1))).Children(func() {
				ui.Text(label).Style(s.SingleLine(true), s.FontSize(12), s.LineHeight(4.0/3), s.FontWeight(500), s.TextColor(fg))
			})
		}})
	}
	display.TableWith(opts, tableSourceHeader(right, "Task", "Status", "Priority"), display.TableBody(
		display.TableRow(display.TableRowProps{Key: "design"}, tableSourceMedium("Design homepage"), badge("Completed", "green"), badge("High", "blue")),
		display.TableRow(display.TableRowProps{Key: "api"}, tableSourceMedium("Implement API"), badge("In Progress", "yellow"), badge("Medium", "gray")),
		display.TableRow(display.TableRowProps{Key: "tests"}, tableSourceMedium("Write tests"), badge("Pending", "gray"), badge("Low", "gray")),
	))
}

func (p *tableCompositionPreviewState) products(h *desktop.Host, opts display.TableOptions, right *s.Alignment) {
	rows := make([]display.TableRowProps, 0, len(tableSourceProducts))
	actions := signalField(&p.recipe).Peek() != "create-input"
	menus := &p.docActions
	if signalField(&p.recipe).Peek() == "create-actions" {
		menus = &p.createActions
	}
	for i, product := range tableSourceProducts {
		row := display.TableRowProps{Key: product.name}
		price := display.TableCell(product.price)
		var cells []display.TableCellProps
		if actions {
			state := &menus[i]
			if !p.native {
				row.ExpandedState = signalField(&state.Open).Get
			}
			menu := display.TableCell("", display.TableCellProps{Align: right, Content: func() {
				p.actionMenu(h, product.name, state)
			}})
			cells = []display.TableCellProps{tableSourceMedium(product.name), price, menu}
		} else {
			quantity := display.TableCell("", display.TableCellProps{Content: func() {
				zero := float64(0)
				control.NumberInput(signalField(&p.quantities[i]), control.NumberInputProps{
					Label: "Quantity · " + product.name, Size: control.Small, Min: &zero, Empty: signalField(&p.empty[i]),
				}).Style(s.Width(80))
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
	display.TableWith(opts, header, display.TableBody(rows...))
}

func (p *tableCompositionPreviewState) actionMenu(h *desktop.Host, product string, state *creatorMenu) {
	items := []overlay.MenuItem{
		{Key: "edit", Label: "Edit"}, {Key: "duplicate", Label: "Duplicate"}, {Separator: true}, {Key: "delete", Label: "Delete", Destructive: true},
	}
	button := control.ButtonProps{Variant: control.Ghost, Size: control.IconSmall, Icon: outlined.MoreHoriz(), Label: "Open menu"}
	var err error
	if p.native {
		desktop.NativeDropdownMenu(overlay.MenuProps{Items: items}, func(e ui.Element) {
			control.StyleButton(e, "", button).Description(product)
		})
	} else {
		anchor := control.Button("", button).Description(product)
		err = desktop.DropdownMenu(h, "source-table-"+signalField(&p.recipe).Peek()+"-"+product, anchor, signalField(&state.Open), &state.Menu, desktop.MenuProps{
			Label: "Open menu", Items: items, Placement: mygo.PlacementBottomEnd, Gap: 4,
		})
	}
	if err != nil {
		p.popupError = err.Error()
	}
}

func (p *tableCompositionPreviewState) tasks(h *desktop.Host, opts display.TableOptions) {
	opts.Label = "Task assignees"
	rows := make([]display.TableRowProps, 0, len(tableSourceTasks))
	for i, task := range tableSourceTasks {
		state := p.assignees[i]
		row := display.TableRowProps{Key: task.name}
		if !p.native {
			row.ExpandedState = func() bool { return state.Get().Open }
		}
		assignee := display.TableCell("", display.TableCellProps{Content: func() {
			label := "Assignee · " + task.name
			if p.native {
				nativeValue := p.nativeAssignees[i]
				ui.Watch(func() string { return state.Get().Value.Value }, func(value, _ string) { nativeValue.Set(value) })
				desktop.NativeSelect(nativeValue, control.SelectProps{Label: label, Options: tableSourcePeople, Size: control.Small,
					OnChange: func(value string) {
						state.Update(func(current control.SelectState) control.SelectState {
							current.Value = control.SelectSelection{Value: value, Valid: true}
							return current
						})
					},
				}).Style(s.Width(160))
				return
			}
			if h == nil && desktop.HostOf() == nil {
				control.SelectRoot(state, control.SelectRootProps{Options: tableSourcePeople}, func(selectBox *control.SelectScope) {
					selectBox.Trigger(control.SelectTriggerProps{Label: label, Size: control.Small}, nil).Style(s.Width(160))
					selectBox.Content(control.SelectContentProps{}, func() {
						selectBox.List(control.SelectListProps{}, func() { selectBox.Collection(nil) })
					})
				})
				return
			}
			e, err := desktop.SelectWith(h, "source-table-assignee-"+task.name, state,
				desktop.SelectWithProps{AlignItemWithTrigger: true}, func() desktop.SelectViewProps {
					return desktop.SelectViewProps{
						Root:    control.SelectRootProps{Options: tableSourcePeople},
						Trigger: control.SelectTriggerProps{Label: label, Size: control.Small},
					}
				})
			e.Style(s.Width(160))
			if err != nil {
				p.popupError = err.Error()
			}
		}})
		rows = append(rows, display.TableRow(row,
			tableSourceMedium(task.name), assignee, display.TableCell(task.status),
		))
	}
	display.TableWith(opts, tableSourceHeader(nil, "Task", "Assignee", "Status"), display.TableBody(rows...))
}

func tableSourceAlignment(align *s.Alignment) s.Alignment {
	if align == nil {
		return s.Start
	}
	return *align
}
