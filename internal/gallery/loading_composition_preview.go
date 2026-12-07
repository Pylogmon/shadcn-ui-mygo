package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type loadingCompositionPicker struct{ sourceRecipePicker }

func (p *loadingCompositionPicker) view(h *desktop.Host, native bool, key, title, configuration, language, pause string, recipes []control.Option, static *ui.Signal[bool], draw func(func() bool)) {
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr(title)}, display.CardSlots{
		Title: tr(title),
		Content: func() {
			control.Switch(static, control.SwitchProps{Label: tr(pause), Size: control.Small})
			p.sourceRecipePicker.content(h, native, key, configuration, language, recipes, func() { draw(static.Get) })
		},
	})
}

type spinnerCompositionPreviewState struct {
	loadingCompositionPicker
	search, disabledMessage, disabledNote *ui.Signal[string]
	actions                               map[string]string
	actionChanged                         *ui.Signal[uint64]
}

var spinnerCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Processing Payment (docs)"},
	{Value: "usage", Label: "Spinner usage (docs)"},
	{Value: "custom", Label: "Custom Spinner (docs)"},
	{Value: "sizes", Label: "Sizes (docs)"},
	{Value: "button", Label: "In Buttons (docs)"},
	{Value: "badge", Label: "In Badges (docs)"},
	{Value: "input-group", Label: "In Input Group (docs)"},
	{Value: "empty", Label: "In Empty State (docs)"},
	{Value: "rtl", Label: "Translated Payment Spinner"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-button", Label: "Create: In Buttons"},
	{Value: "create-badge", Label: "Create: In Badges"},
	{Value: "create-input-group", Label: "Create: In Input Group"},
	{Value: "create-empty", Label: "Create: In Empty State"},
}

func (p *spinnerCompositionPreviewState) view(h *desktop.Host, native bool, static *ui.Signal[bool]) {
	p.loadingCompositionPicker.view(h, native, "source-spinner", "Spinner compositions", "Spinner configuration", "Spinner language", "Pause source spinner animations", spinnerCompositionRecipes, static, p.draw)
}

func (p *spinnerCompositionPreviewState) record(action string) {
	if p.actions == nil {
		p.actions = make(map[string]string)
	}
	p.actions[p.recipe.Peek()] = action
	signalField(&p.actionChanged).Update(func(revision uint64) uint64 { return revision + 1 })
}

func (p *spinnerCompositionPreviewState) draw(static func() bool) {
	switch signalField(&p.recipe).Peek() {
	case "demo", "rtl":
		p.payment(static)
	case "usage", "custom", "sizes", "create-basic":
		spinnerSizeExample(signalField(&p.recipe).Get(), static)
	case "button", "create-button":
		p.buttons(static)
	case "badge", "create-badge":
		spinnerBadges(signalField(&p.recipe).Get() == "create-badge", static)
	case "input-group", "create-input-group":
		p.inputGroup(static)
	case "empty", "create-empty":
		p.empty(static)
	}
	recipe := p.recipe.Peek()
	recipeStatus(func() string {
		signalField(&p.actionChanged).Get()
		return p.actions[recipe]
	}, ui.RoleStatus, s.FontSize(13))
}

func (p *spinnerCompositionPreviewState) payment(static func() bool) {
	title, amount := "Processing payment...", "$100.00"
	if signalField(&p.recipe).Peek() == "rtl" {
		switch signalField(&p.language).Get() {
		case "ar":
			title, amount = "جاري معالجة الدفع...", "١٠٠.٠٠ دولار"
		case "he":
			title = "מעבד תשלום..."
		}
	}
	parent := theme.TokensReader()
	theme.ScopeFrom(func() *theme.Tokens {
		palette := *parent()
		palette.Radius = 16
		return &palette
	}).Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(320), s.AlignSelf(s.Center)).Children(func() {
		display.Item(display.ItemProps{
			Title: title, Variant: display.ItemMuted,
			Media: &display.ItemMediaProps{Content: func() {
				display.Spinner(display.SpinnerProps{Label: title, StaticSource: static})
			}},
			Actions: func() { ui.Text(amount).Style(s.SingleLine(true), s.FontSize(14), s.FontFeatures("tnum")) },
		})
	})
}

func spinnerSizeExample(recipe string, static func() bool) {

	sizes := []float32{16}
	var icon *ui.SVG
	switch recipe {
	case "custom":
		icon = indicator.LoaderSpokes()
	case "sizes":
		sizes = []float32{12, 16, 24, 32}
	case "create-basic":
		sizes = []float32{16, 24}
	}
	ui.Row().Style(s.Wrap(true), s.Gap(24), s.AlignSelf(s.Center), s.Align(s.Center)).Children(func() {
		for _, size := range sizes {
			display.Spinner(display.SpinnerProps{Size: size, Icon: icon, StaticSource: static, Label: tr("Loading")}).Key(size)
		}
	})
}

func (p *spinnerCompositionPreviewState) buttons(static func() bool) {
	type example struct {
		text, label string
		props       control.ButtonProps
	}
	examples := []example{
		{text: "Loading...", props: control.ButtonProps{Size: control.Small, Disabled: true}},
		{text: "Please wait", props: control.ButtonProps{Size: control.Small, Variant: control.Outline, Disabled: true}},
		{text: "Processing", props: control.ButtonProps{Size: control.Small, Variant: control.Secondary, Disabled: true}},
	}
	layout := ui.Column().Style(s.Gap(16), s.AlignSelf(s.Center), s.Align(s.Center))
	if signalField(&p.recipe).Get() == "create-button" {
		examples = []example{
			{text: "Submit"},
			{text: "Disabled", props: control.ButtonProps{Disabled: true}},
			{text: "Outline", props: control.ButtonProps{Variant: control.Outline, Disabled: true}},
			{label: "Loading...", props: control.ButtonProps{Size: control.Icon, Variant: control.Outline, Disabled: true}},
		}
		layout.Style(s.Direction(s.Horizontal), s.Wrap(true))
	}
	layout.Children(func() {
		for _, item := range examples {
			label := item.label
			if label == "" {
				label = item.text
			}
			item.props.Label = tr(label)
			button := control.StyleButton(ui.ButtonBase().Key(label), "", item.props).Style(s.AlignSelf(s.Center)).Busy(true)
			if item.text != "" {
				padding := float32(8)
				if item.props.Size == control.Small {
					padding = 6
				}
				button.Style(s.PaddingStart(padding))
			}
			button.Children(func() {
				display.Spinner(display.SpinnerProps{StaticSource: static, Decorative: true})
				if item.text != "" {
					ui.Text(tr(item.text)).Style(s.SingleLine(true))
				}
			})
			button.OnClick(func() {
				p.record("Submit requested")
			})
		}
	})
}

func spinnerBadges(create bool, static func() bool) {

	type badgeExample struct {
		label   string
		variant display.BadgeVariant
	}
	options := []badgeExample{
		{"Syncing", display.BadgeDefault}, {"Updating", display.BadgeSecondary}, {"Processing", display.BadgeOutline},
	}
	if create {
		options = []badgeExample{
			{"Badge", display.BadgeDefault}, {"Badge", display.BadgeSecondary},
			{"Badge", display.BadgeSoft}, {"Badge", display.BadgeOutline},
		}
	}
	ui.Row().Style(s.Wrap(true), s.Gap(16), s.AlignSelf(s.Center), s.Align(s.Center)).Children(func() {
		for _, option := range options {
			props := display.BadgeProps{
				Variant: option.variant,
				Busy:    true,
				Leading: func() {
					display.Spinner(display.SpinnerProps{Size: 12, StaticSource: static, Decorative: true})
				},
			}
			if option.variant == display.BadgeSoft {
				props.Color = &theme.TokensOf().Destructive
			}
			display.BadgeWith(tr(option.label), props).Key(option.variant)
		}
	})
}

func (p *spinnerCompositionPreviewState) inputGroup(static func() bool) {

	spinner := func() { display.Spinner(display.SpinnerProps{StaticSource: static}) }
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(448), s.AlignSelf(s.Center), s.Gap(16)).Children(func() {
		if signalField(&p.recipe).Get() == "create-input-group" {
			control.Field(control.FieldProps{Label: tr("Input Group")}, func() ui.Element {
				return control.InputGroup(control.InputGroupProps{InlineStart: spinner}, func() ui.Element {
					return control.Input(signalField(&p.search), control.InputProps{})
				})
			})
			return
		}
		placeholder := tr("Send a message...")
		control.InputGroup(control.InputGroupProps{Label: tr("Loading message"), InlineEnd: spinner}, func() ui.Element {
			return control.Input(signalField(&p.disabledMessage), control.InputProps{Placeholder: placeholder, Disabled: true}).Style(s.Opacity(1))
		}).Key("message").Style(s.Opacity(.5))
		control.InputGroup(control.InputGroupProps{Label: tr("Validating message"), BlockEnd: func() {
			display.Spinner(display.SpinnerProps{StaticSource: static, Decorative: true})
			ui.Text(tr("Validating...")).Role(ui.RoleStatus).Label(tr("Validating...")).Style(s.Grow(1))
			control.InputGroupButton("", control.ButtonProps{Label: tr("Send"), Size: control.IconExtraSmall, Icon: outlined.ArrowUpward()}).OnClick(func() {
				p.record("Send requested")
			})
		}}, func() ui.Element {
			return control.Textarea(signalField(&p.disabledNote), control.TextareaProps{Placeholder: placeholder, Disabled: true}).Style(s.Opacity(1))
		}).Key("note").Style(s.Opacity(.5))
	})
}

func (p *spinnerCompositionPreviewState) empty(static func() bool) {
	media := func() {
		display.Spinner(display.SpinnerProps{StaticSource: static})
	}
	if signalField(&p.recipe).Get() == "empty" {
		display.EmptyWith(display.EmptyProps{
			Title:        tr("Processing your request"),
			Description:  tr("Please wait while we process your request. Do not refresh the page."),
			MediaVariant: display.EmptyMediaIcon,
		}, display.EmptySlots{Media: media, Content: func() {
			control.Button(tr("Cancel"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() {
				p.record("Cancel requested")
			})
		}})
		return
	}
	owner := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	router := new(func() *ui.Router {
		r := ui.NewRouter("/loading-examples")
		r.Transition = ui.PageNone
		return r
	}())
	owner.Children(func() {
		(*router).View(func(_ *ui.Route) {
			display.EmptyWith(display.EmptyProps{
				Title:        tr("No projects yet"),
				Description:  tr("You haven't created any projects yet. Get started by creating your first project."),
				MediaVariant: display.EmptyMediaIcon,
			}, display.EmptySlots{Media: media, Content: func() {
				ui.Row().Style(s.Wrap(true), s.Gap(8), s.Justify(s.Center)).Children(func() {
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					control.StyleButton(ui.Link(tr("Create project"), "#").Key("create"), "", control.ButtonProps{}).OnClick(func() {
						p.record("Create project requested")
					})
					control.Button(tr("Import project"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
						p.record("Import project requested")
					})
				})
				previewMutedLink(tr("Learn more"), "#", outlined.ArrowForward(), 0).OnClick(func() {
					p.record("Learn more requested")
				})
			}}).Style(s.MinHeight(300))
		}).Style(s.Grow(0))
	})
}
