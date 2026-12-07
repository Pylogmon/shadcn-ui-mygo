package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

// Application values and public scroll state persist. Each native control and
// Field scope is constructed by the current view and never retained here.
type checkboxCompositionPreviewState struct {
	sourceRecipePicker
	action  *ui.Signal[string]
	drafts  map[string]*checkboxCompositionDraft
	changes map[string]int
}

type checkboxCompositionDraft struct {
	values [4]*ui.Signal[bool]
	rows   [4]*ui.Signal[bool]
	scroll *ui.ScrollState
}

var checkboxCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Demo"},
	{Value: "basic", Label: "Basic"},
	{Value: "description", Label: "With Description"},
	{Value: "disabled", Label: "Disabled"},
	{Value: "group", Label: "Desktop Preferences (docs)"},
	{Value: "invalid", Label: "Invalid"},
	{Value: "table", Label: "In Table (docs)"},
	{Value: "rtl", Label: "Translated Checkboxes"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-description", Label: "Create: With Description"},
	{Value: "create-invalid", Label: "Create: Invalid"},
	{Value: "create-disabled", Label: "Create: Disabled"},
	{Value: "create-title", Label: "Create: With Title"},
	{Value: "create-table", Label: "Create: In Table"},
	{Value: "create-group", Label: "Create: Desktop Preferences"},
}

func (p *checkboxCompositionPreviewState) draft() *checkboxCompositionDraft {
	if m := p.drafts[signalField(&p.recipe).Get()]; m != nil {
		return m
	}
	m := &checkboxCompositionDraft{}
	switch signalField(&p.recipe).Get() {
	case "demo", "rtl":
		signalField(&m.values[1]).Set(true)
	case "description", "create-description", "create-title":
		signalField(&m.values[0]).Set(true)
	case "group":
		{
			next0, next1 := true, true
			signalField(&m.values[0]).Set(next0)
			signalField(&m.values[1]).Set(next1)
		}
	}
	if signalField(&p.recipe).Get() == "table" || signalField(&p.recipe).Get() == "create-table" {
		for i := range m.rows {
			m.rows[i] = ui.NewSignal(i == 0)
		}
	}
	p.drafts[p.recipe.Get()] = m
	return m
}

func (p *checkboxCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.drafts == nil {
		p.drafts = make(map[string]*checkboxCompositionDraft)
		p.changes = make(map[string]int)
		p.action = ui.NewSignal("")
	}
	p.sourceRecipePicker.view(h, native, "source-checkbox", "Checkbox compositions", "Checkbox configuration",
		"Checkbox language", checkboxCompositionRecipes, func() {
			p.draw()
			c := ui.Current()
			ui.Show(func() bool { return p.action.Get() != "" }, func() {
				caption := func() string { return messages.Format(c.Locale(), p.action.Get(), nil) }
				ui.Text(caption).Style(style.FontSize(13)).Role(ui.RoleStatus).Label(caption)
			})
		})
}

func (p *checkboxCompositionPreviewState) changed(label string) {
	p.changes[p.recipe.Peek()]++
	p.action.Set("Local checkbox change: " + label)
}

type checkboxSourceField struct {
	label, description                     string
	index                                  int
	disabled, fieldDisabled, invalid, card bool
	plain, normalWeight                    bool
}

func checkboxSourceWords(language string) [4]string {
	switch language {
	case "ar":
		return [4]string{"قبول الشروط والأحكام", "بالنقر على هذا المربع، فإنك توافق على الشروط.", "تفعيل الإشعارات", "يمكنك تفعيل أو إلغاء تفعيل الإشعارات في أي وقت."}
	case "he":
		return [4]string{"קבל תנאים והגבלות", "על ידי לחיצה על תיבת הסימון הזו, אתה מסכים לתנאים.", "הפעל התראות", "אתה יכול להפעיל או להשבית התראות בכל עת."}
	default:
		return [4]string{"Accept terms and conditions", "By clicking this checkbox, you agree to the terms.", "Enable notifications", "You can enable or disable notifications at any time."}
	}
}

func (p *checkboxCompositionPreviewState) field(m *checkboxCompositionDraft, s checkboxSourceField) {

	control.FieldWith(control.FieldProps{Disabled: s.fieldDisabled, Invalid: s.invalid, Orientation: control.FieldHorizontal}, func(f *control.FieldScope) {
		checkbox := func() {
			f.Control(func() ui.Element {
				e := control.Checkbox(signalField(&m.values[s.index]), "", control.CheckboxProps{Disabled: s.disabled, Invalid: s.invalid, OnCheckedChange: func(bool) { p.changed(s.label) }})
				if s.description != "" {
					e.Style(style.Margin(1, 0, 0, 0))
				}
				return e
			})
		}
		if s.card {
			card := f.Label(control.FieldLabelProps{Label: tr(s.label), Choice: true, SelectedSource: signalField(&m.values[s.index]).Get, Disabled: s.fieldDisabled}, func() {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Align(style.Start)).Children(func() {
					checkbox()
					f.Content(func() {
						title := control.FieldTitle(tr(s.label))
						if s.fieldDisabled {
							title.Style(style.Opacity(.5))
						}
						f.Description(tr(s.description))
					})
				})
			})
			// The source's data-disabled styles dim the title and native check,
			// while its description and card boundary remain at normal opacity.
			if s.fieldDisabled {
				card.Style(style.Opacity(1))
			}
			return
		}
		checkbox()
		caption := func() {
			label := f.Label(control.FieldLabelProps{Text: tr(s.label)}, nil)
			if s.plain {
				label.Style(style.LineHeight(1))
			}
			if s.normalWeight {
				label.Style(style.FontWeight(400))
			}
			if s.description != "" {
				f.Description(tr(s.description))
			}
		}
		if s.description != "" {
			f.Content(caption)
		} else {
			caption()
		}
	}).Key(s.index)
}

func (p *checkboxCompositionPreviewState) draw() {
	m := p.draft()
	if signalField(&p.recipe).Get() == "table" || signalField(&p.recipe).Get() == "create-table" {
		p.table(m)
		return
	}
	width := float32(384)
	switch signalField(&p.recipe).Get() {
	case "basic", "disabled", "invalid":
		width = 224
	case "description":
		width = 288
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(width), style.AlignSelf(style.Center), style.Gap(28)).Children(func() {
		words := checkboxSourceWords("en")
		if signalField(&p.recipe).Get() == "rtl" {
			words = checkboxSourceWords(signalField(&p.language).Get())
		}
		switch signalField(&p.recipe).Get() {
		case "demo", "rtl":
			p.field(m, checkboxSourceField{label: words[0], index: 0, plain: true})
			p.field(m, checkboxSourceField{label: words[0], description: words[1], index: 1})
			p.field(m, checkboxSourceField{label: words[2], index: 2, disabled: true, fieldDisabled: true})
			p.field(m, checkboxSourceField{label: words[2], description: words[3], index: 3, card: true})
		case "basic", "create-basic":
			p.field(m, checkboxSourceField{label: words[0]})
		case "description", "create-description":
			p.field(m, checkboxSourceField{label: words[0], description: "By clicking this checkbox, you agree to the terms and conditions."})
		case "disabled", "create-disabled":
			p.field(m, checkboxSourceField{label: words[2], disabled: true, fieldDisabled: signalField(&p.recipe).Get() == "disabled"})
		case "invalid", "create-invalid":
			p.field(m, checkboxSourceField{label: words[0], invalid: true})
		case "create-title":
			p.field(m, checkboxSourceField{label: words[2], description: words[3], card: true})
			p.field(m, checkboxSourceField{label: words[2], description: words[3], index: 1, card: true, disabled: true, fieldDisabled: true})
		case "group", "create-group":
			fields := func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
					for i, label := range []string{"Hard disks", "External disks", "CDs, DVDs, and iPods", "Connected servers"} {
						p.field(m, checkboxSourceField{label: label, index: i, normalWeight: true})
					}
				})
			}
			if signalField(&p.recipe).Get() == "group" {
				control.FieldSetWith(control.FieldSetProps{Legend: "Show these items on the desktop:", Description: tr("Select the items you want to show on the desktop.")}, control.FieldSetSlots{
					Legend: func() ui.Element {
						return control.FieldLegend(tr("Show these items on the desktop:"), control.FieldLegendLabel)
					}, Content: fields,
				})
			} else {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Role(ui.RoleGroup).Label(tr("Show these items on the desktop:")).Children(func() {
					control.FieldLabel(control.FieldLabelProps{Text: tr("Show these items on the desktop:")}, nil)
					fields()
				})
			}
		}
	})
}

var checkboxSourcePeople = [4]struct{ name, email, role string }{
	{"Sarah Chen", "sarah.chen@example.com", "Admin"},
	{"Marcus Rodriguez", "marcus.rodriguez@example.com", "User"},
	{"Priya Patel", "priya.patel@example.com", "User"},
	{"David Kim", "david.kim@example.com", "Editor"},
}

func (p *checkboxCompositionPreviewState) table(m *checkboxCompositionDraft) {
	all := ui.NewSignal(false)
	ui.Watch(func() bool {
		for _, selected := range m.rows {
			if !selected.Get() {
				return false
			}
		}
		return true
	}, func(checked, _ bool) { all.Set(checked) })
	header := display.TableRow(display.TableRowProps{Key: "header"},
		display.TableHead("", display.TableCellProps{Checkbox: true, Content: func() {
			// The pinned source uses boolean all-selected, not indeterminate.
			// Keep a partial selection visually unchecked, while deriving this
			// controlled header from the actual independent row values.
			control.Checkbox(all, "", control.CheckboxProps{OnCheckedChange: func(checked bool) {
				for i := range m.rows {
					signalField(&m.rows[i]).Set(checked)
				}
				p.changed("Select all rows")
			}}).Label(tr("Select all rows"))
		}}),
		display.TableHead("Name"), display.TableHead("Email"), display.TableHead("Role"),
	)
	rows := make([]display.TableRowProps, 0, len(checkboxSourcePeople))
	for i, person := range checkboxSourcePeople {
		rows = append(rows, display.TableRow(display.TableRowProps{Key: person.email, SelectedState: m.rows[i].Get},
			display.TableCell("", display.TableCellProps{Checkbox: true, Content: func() {
				control.Checkbox(signalField(&m.rows[i]), "", control.CheckboxProps{OnCheckedChange: func(bool) { p.changed(person.name) }}).Label(tr("Select ") + person.name)
			}}),
			display.TableCell(person.name, display.TableCellProps{Medium: true}), display.TableCell(person.email), display.TableCell(person.role),
		))
	}
	display.TableWith(display.TableOptions{Label: tr("Source checkbox table"), MinWidth: 600, Scroll: scrollState(&m.scroll), Columns: []display.TableColumn{{Key: "selected", Width: 32}, {Key: "name"}, {Key: "email"}, {Key: "role"}}}, display.TableHeader(header), display.TableBody(rows...))
}

func checkboxRecipeLabel(key string) string {
	for _, recipe := range checkboxCompositionRecipes {
		if recipe.Value == key {
			return recipe.Label
		}
	}
	return strings.TrimPrefix(key, "create-")
}
