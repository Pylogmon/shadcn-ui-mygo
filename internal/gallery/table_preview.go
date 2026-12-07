package gallery

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

type tablePreviewRecord struct {
	selected     *ui.Signal[bool]
	status, note *ui.Signal[string]
}

type tablePreviewState struct {
	records map[string]*tablePreviewRecord
	order   *ui.Signal[[]string]
	mount   uint64
	empty   *ui.Signal[bool]
	scroll  *ui.ScrollState
}

func (p *tablePreviewState) reverse() {
	p.order.Update(func(order []string) []string {
		next := slices.Clone(order)
		slices.Reverse(next)
		return next
	})
}

func (s *State) tableCompositionPreview() {
	p := &s.tablePreview
	if p.records == nil {
		p.records = map[string]*tablePreviewRecord{}
		order := make([]string, 0, len(invoices))
		for _, invoice := range invoices {
			order = append(order, invoice.ID)
			p.records[invoice.ID] = &tablePreviewRecord{status: ui.NewSignal(invoice.Status), selected: ui.NewSignal(false)}
		}
		p.order = newSignalValue(order)
		p.empty = ui.NewSignal(false)
	}
	display.Card(func() {
		s.cardHeader("Table composition", "Select a row, change its status, edit a note or open its actions.")
		ui.Row().Style(style.Gap(12), style.Wrap(true), style.Align(style.Center)).Children(func() {
			control.Switch(signalField(&p.empty), control.SwitchProps{Label: tr("Show empty table")})
			control.Button(tr("Reverse invoice rows"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(p.reverse)
		})
		p.mount++
		popupPrefix := fmt.Sprintf("table-%d-", p.mount)
		opts := display.TableOptions{Label: tr("Editable invoices"), Scroll: scrollState(&p.scroll), Columns: []display.TableColumn{
			{Key: "selected", Width: 64}, {Key: "invoice", Width: 100}, {Key: "status", Width: 168},
			{Key: "amount", Width: 110, Align: style.End}, {Key: "note", Width: 196}, {Key: "actions", Width: 160},
		}}
		opts.SectionsSource = func() []display.TableSection {
			empty := p.empty.Get()
			var order []string
			if !empty {
				order = p.order.Get()
			}
			rows := make([]display.TableRowProps, 0, len(order))
			total := float64(0)
			for _, id := range order {
				record := p.records[id]
				amount := float64(0)
				for _, invoice := range invoices {
					if invoice.ID == id {
						amount = invoice.Amount
						break
					}
				}
				total += amount
				rows = append(rows, display.TableRow(display.TableRowProps{Key: id, SelectedState: record.selected.Get},
					display.TableCell("", display.TableCellProps{Key: "selected", Checkbox: true, Content: func() {
						control.Checkbox(record.selected, tr("Select ")+id, control.CheckboxProps{Content: func() {}})
					}}),
					display.TableRowHead(id, display.TableCellProps{Key: "invoice"}),
					display.TableCell("", display.TableCellProps{Key: "status", Content: func() {
						props := control.SelectProps{Label: tr("Status ") + id, Size: control.Small,
							Options: localizedOptions([]control.Option{{Value: "Paid", Label: "Paid"}, {Value: "Pending", Label: "Pending"}, {Value: "Processing", Label: "Processing"}}),
							TriggerContent: func(option control.Option) {
								display.Badge(tr(option.Label), display.BadgeSecondary)
							},
						}
						if s.Config.NativeMenus {
							desktop.NativeSelect(signalField(&record.status), props)
						} else {
							if _, err := previewSelect(s.Popovers, popupPrefix+"status-"+id, signalField(&record.status), props); err != nil {
								s.popupError(err)
							}
						}
					}}),
					display.TableCell(fmt.Sprintf("$%.2f", amount), display.TableCellProps{Key: "amount"}),
					display.TableCell("", display.TableCellProps{Key: "note", Content: func() {
						control.Input(signalField(&record.note), control.InputProps{Label: tr("Note ") + id, Placeholder: tr("Add a note"), Size: control.Small}).Style(style.Width(180))
					}}),
					display.TableCell("", display.TableCellProps{Key: "actions", Content: func() {
						s.previewMenu(popupPrefix+"actions-"+id, "Actions "+id, overlay.MenuProps{Items: []overlay.MenuItem{
							{Key: "View invoice " + id, Label: tr("View invoice")}, {Key: "Download invoice " + id, Label: tr("Download receipt")},
						}})
					}}),
				))
			}
			if empty {
				rows = append(rows, display.TableRow(display.TableRowProps{Key: "empty"}, display.TableCell("No invoices to display.", display.TableCellProps{ColSpan: 6})))
			}
			return []display.TableSection{display.TableHeader(display.TableRow(display.TableRowProps{Key: "header"},
				display.TableHead("Select"), display.TableHead("Invoice"), display.TableHead("Status"),
				display.TableHead("Amount"), display.TableHead("Note"), display.TableHead("Actions"),
			)), display.TableBody(rows...), display.TableFooter(display.TableRow(display.TableRowProps{Key: "total"},
				display.TableCell("Total", display.TableCellProps{ColSpan: 3}), display.TableCell(fmt.Sprintf("$%.2f", total)),
				display.TableCell("", display.TableCellProps{ColSpan: 2}),
			)), display.TableCaption("A list of recent invoices.")}
		}
		display.TableWith(opts)
	})
}
