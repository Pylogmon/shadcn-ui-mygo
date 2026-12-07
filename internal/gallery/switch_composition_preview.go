package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

// Only application values survive a build. Field scopes, targets and callbacks
// are constructed with the current view, including inside a Flyout selector.
type switchCompositionPreviewState struct {
	sourceRecipePicker
	action  *ui.Signal[string]
	lastKey string
	values  map[string]*ui.Signal[bool]
	changes int
}

var switchCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Airplane Mode (docs)"},
	{Value: "description", Label: "Description (docs)"},
	{Value: "choice-card", Label: "Choice Cards"},
	{Value: "disabled", Label: "Disabled (docs)"},
	{Value: "invalid", Label: "Invalid Terms"},
	{Value: "sizes", Label: "Sizes (docs)"},
	{Value: "rtl", Label: "Translated Switch"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-description", Label: "Create: Description Choice Card"},
	{Value: "create-label", Label: "Create: Bluetooth Label"},
	{Value: "create-disabled", Label: "Create: Disabled States"},
	{Value: "create-sizes", Label: "Create: Sizes"},
}

func (p *switchCompositionPreviewState) value(key string, initial bool) *ui.Signal[bool] {
	if value := p.values[key]; value != nil {
		return value
	}
	signal := ui.NewSignal(initial)
	p.values[key] = signal
	return signal
}

func (p *switchCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.values == nil {
		p.values = map[string]*ui.Signal[bool]{}
		p.action = ui.NewSignal("")
	}
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Switch compositions")}, display.CardSlots{
		Title: tr("Switch compositions"), Description: tr("Source labels, descriptions, choice cards and native switch state."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "source-switch", "Switch configuration", "Switch language", switchCompositionRecipes, p.draw)
			ui.Show(func() bool { return p.action.Get() != "" }, func() {
				ui.Text(p.action).Style(s.FontSize(13)).Role(ui.RoleStatus).Label(p.action)
			})
		},
	})
}

type switchSourceRow struct {
	key, label, description           string
	initial, disabled, invalid, small bool
	field, card, controlLast          bool
}

const switchSourceDescription = "Focus is shared across devices, and turns off when you leave the app."

func (p *switchCompositionPreviewState) rows() []switchSourceRow {
	switch signalField(&p.recipe).Get() {
	case "description", "rtl":
		label, description := "Share across devices", switchSourceDescription
		if signalField(&p.recipe).Get() == "rtl" {
			switch signalField(&p.language).Get() {
			case "ar":
				label, description = "المشاركة عبر الأجهزة", "يتم مشاركة التركيز عبر الأجهزة، ويتم إيقاف تشغيله عند مغادرة التطبيق."
			case "he":
				label, description = "שיתוף בין מכשירים", "המיקוד משותף בין מכשירים, וכבה כשאתה עוזב את האפליקציה."
			}
		}
		return []switchSourceRow{{key: "share", label: label, description: description, field: true, controlLast: true}}
	case "choice-card":
		return []switchSourceRow{
			{key: "share", label: "Share across devices", description: switchSourceDescription, field: true, card: true, controlLast: true},
			{key: "notifications", label: "Enable notifications", description: "Receive notifications when focus mode is enabled or disabled.", initial: true, field: true, card: true, controlLast: true},
		}
	case "disabled":
		return []switchSourceRow{{key: "disabled", label: "Disabled", disabled: true, field: true}}
	case "invalid":
		return []switchSourceRow{{key: "terms", label: "Accept terms and conditions", description: "You must accept the terms and conditions to continue.", invalid: true, field: true, controlLast: true}}
	case "sizes":
		return []switchSourceRow{{key: "small", label: "Small", small: true, field: true}, {key: "default", label: "Default", field: true}}
	case "create-basic":
		return []switchSourceRow{{key: "airplane", label: "Airplane Mode", field: true}}
	case "create-description":
		return []switchSourceRow{{key: "share", label: "Share across devices", description: switchSourceDescription, field: true, card: true, controlLast: true}}
	case "create-label":
		return []switchSourceRow{{key: "bluetooth", label: "Bluetooth", initial: true}}
	case "create-disabled":
		return []switchSourceRow{{key: "unchecked", label: "Disabled (Unchecked)", disabled: true}, {key: "checked", label: "Disabled (Checked)", initial: true, disabled: true}}
	case "create-sizes":
		return []switchSourceRow{{key: "small", label: "Small", small: true}, {key: "default", label: "Default"}}
	default:
		return []switchSourceRow{{key: "airplane", label: "Airplane Mode"}}
	}
}

func (p *switchCompositionPreviewState) draw() {
	rows := p.rows()
	group := ui.Column().Style(s.MinWidth(0), s.AlignSelf(s.Center), s.Gap(28))
	switch signalField(&p.recipe).Get() {
	case "description", "choice-card", "invalid", "rtl", "create-description":
		group.Style(s.Width(s.Fill), s.MaxWidth(384))
	case "sizes":
		group.Style(s.Width(s.Fill), s.MaxWidth(160))
	case "create-disabled", "create-sizes":
		group.Style(s.Gap(48))
	}
	group.Children(func() {
		for _, row := range rows {
			p.row(row)
		}
	})
}

func (p *switchCompositionPreviewState) row(row switchSourceRow) {
	key := signalField(&p.recipe).Get() + ":" + row.key
	value := p.value(key, row.initial)
	props := control.SwitchProps{Disabled: row.disabled, Invalid: row.invalid, OnCheckedChange: func(bool) {
		p.lastKey = key
		p.action.Set(tr("Local switch action: " + row.label))
		p.changes++
	}}
	if row.small {
		props.Size = control.Small
	}
	if !row.field {
		props.Label = row.label
		control.Switch(value, props).Style(s.LineHeight(1), s.FontWeight(500))
		return
	}
	control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal, Disabled: row.disabled, Invalid: row.invalid}, func(f *control.FieldScope) {
		buildControl := func() { f.Control(func() ui.Element { return control.Switch(value, props) }) }
		buildCaption := func() {
			if row.description == "" {
				f.Label(control.FieldLabelProps{Text: tr(row.label)}, nil)
				return
			}
			f.Content(func() {
				f.Label(control.FieldLabelProps{Text: tr(row.label)}, nil)
				f.Description(tr(row.description))
			})
		}
		if row.card {
			f.Label(control.FieldLabelProps{Label: tr(row.label), Choice: true, SelectedSource: value.Get}, func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12), s.Align(s.Start)).Children(func() {
					f.Content(func() { control.FieldTitle(tr(row.label)); f.Description(tr(row.description)) })
					buildControl()
				})
			})
		} else if row.controlLast {
			buildCaption()
			buildControl()
		} else {
			buildControl()
			buildCaption()
		}
	}).Label(tr(row.label))
}
