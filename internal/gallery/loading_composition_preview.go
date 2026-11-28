package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type loadingCompositionPicker struct {
	recipe, language string
	native           bool
}

func (p *loadingCompositionPicker) view(c *ui.Context, h *desktop.Host, native bool, key, title, configuration, language, pause string, recipes []control.Option, static *bool, draw func(*ui.Context, bool)) {
	if p.recipe == "" {
		p.recipe, p.language = "demo", "ar"
	}
	if p.native != native && h != nil {
		h.Close(key + "-configuration")
		h.Close(key + "-language")
	}
	p.native = native
	display.CardWith(c, display.CardProps{Size: display.CardSmall, Label: tr(c, title)}, display.CardSlots{
		Title: tr(c, title),
		Content: func(child *ui.Context) {
			p.choose(child, h, key+"-configuration", &p.recipe, configuration, recipes)
			direction := child.Direction()
			if p.recipe == "rtl" {
				p.choose(child, h, key+"-language", &p.language, language, statusLanguages())
				direction = childDirection(p.language)
			}
			control.Switch(child, static, control.SwitchProps{Label: tr(child, pause), Size: control.Small})
			ui.Column(child.Key(p.recipe)).FillWidth().MinWidth(0).Direction(direction).Children(func() {
				draw(child, *static)
			})
		},
	})
}

func (p *loadingCompositionPicker) choose(c *ui.Context, h *desktop.Host, key string, value *string, label string, options []control.Option) {
	props := control.SelectProps{Label: tr(c, label), Options: localizedOptions(c, options)}
	if p.native {
		control.NativeSelect(c, value, props)
	} else if _, err := desktop.Select(c, h, key, value, props); err != nil {
		ui.Text(c, err.Error()).Role(ui.RoleAlert)
	}
}

type spinnerCompositionPreviewState struct {
	loadingCompositionPicker
	search, disabledMessage, disabledNote string
	actions                               map[string]string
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

func (p *spinnerCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool, static *bool) {
	p.loadingCompositionPicker.view(c, h, native, "source-spinner", "Spinner compositions", "Spinner configuration", "Spinner language", "Pause source spinner animations", spinnerCompositionRecipes, static, p.draw)
}

func (p *spinnerCompositionPreviewState) record(action string) {
	if p.actions == nil {
		p.actions = make(map[string]string)
	}
	p.actions[p.recipe] = action
}

func (p *spinnerCompositionPreviewState) draw(c *ui.Context, static bool) {
	switch p.recipe {
	case "demo", "rtl":
		p.payment(c, static)
	case "usage", "custom", "sizes", "create-basic":
		spinnerSizeExample(c, p.recipe, static)
	case "button", "create-button":
		p.buttons(c, static)
	case "badge", "create-badge":
		spinnerBadges(c, p.recipe == "create-badge", static)
	case "input-group", "create-input-group":
		p.inputGroup(c, static)
	case "empty", "create-empty":
		p.empty(c, static)
	}
	if action := p.actions[p.recipe]; action != "" {
		ui.Text(c, tr(c, action)).Role(ui.RoleStatus).Label(tr(c, action)).FontSize(13)
	}
}

func (p *spinnerCompositionPreviewState) payment(c *ui.Context, static bool) {
	title, amount := "Processing payment...", "$100.00"
	if p.recipe == "rtl" {
		switch p.language {
		case "ar":
			title, amount = "جاري معالجة الدفع...", "١٠٠.٠٠ دولار"
		case "he":
			title = "מעבד תשלום..."
		}
	}
	palette := *theme.TokensOf(c)
	palette.Radius = 16
	theme.Scope(c, &palette).FillWidth().MinWidth(0).MaxWidth(320).AlignSelf(ui.Center).Children(func() {
		display.Item(c, display.ItemProps{
			Title: title, Variant: display.ItemMuted,
			Media: &display.ItemMediaProps{Content: func(child *ui.Context) {
				display.Spinner(child, display.SpinnerProps{Label: title, Static: static})
			}},
			Actions: func(child *ui.Context) { ui.Text(child, amount).SingleLine().FontSize(14).FontFeatures("tnum") },
		})
	})
}

func spinnerSizeExample(c *ui.Context, recipe string, static bool) {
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
	ui.Row(c).Wrap().Gap(24).AlignSelf(ui.Center).AlignItems(ui.Center).Children(func() {
		for _, size := range sizes {
			display.Spinner(c.Key(size), display.SpinnerProps{Size: size, Icon: icon, Static: static, Label: tr(c, "Loading")})
		}
	})
}

func (p *spinnerCompositionPreviewState) buttons(c *ui.Context, static bool) {
	type example struct {
		text, label string
		props       control.ButtonProps
	}
	examples := []example{
		{text: "Loading...", props: control.ButtonProps{Size: control.Small, Disabled: true}},
		{text: "Please wait", props: control.ButtonProps{Size: control.Small, Variant: control.Outline, Disabled: true}},
		{text: "Processing", props: control.ButtonProps{Size: control.Small, Variant: control.Secondary, Disabled: true}},
	}
	layout := ui.Column(c).Gap(16).AlignSelf(ui.Center).AlignItems(ui.Center)
	if p.recipe == "create-button" {
		examples = []example{
			{text: "Submit"},
			{text: "Disabled", props: control.ButtonProps{Disabled: true}},
			{text: "Outline", props: control.ButtonProps{Variant: control.Outline, Disabled: true}},
			{label: "Loading...", props: control.ButtonProps{Size: control.Icon, Variant: control.Outline, Disabled: true}},
		}
		layout.Row().Wrap()
	}
	layout.Children(func() {
		for _, item := range examples {
			label := item.label
			if label == "" {
				label = item.text
			}
			item.props.Label = tr(c, label)
			button := control.StyleButton(c, ui.ButtonBase(c.Key(label)), "", item.props).AlignSelf(ui.Center).Busy(true)
			if item.text != "" {
				padding := float32(8)
				if item.props.Size == control.Small {
					padding = 6
				}
				button.PaddingStart(padding)
			}
			button.Children(func() {
				display.Spinner(c, display.SpinnerProps{Static: static, Decorative: true})
				if item.text != "" {
					ui.Text(c, tr(c, item.text)).SingleLine()
				}
			})
			if button.Clicked() && !button.IsDisabled() {
				p.record("Submit requested")
			}
		}
	})
}

func spinnerBadges(c *ui.Context, create, static bool) {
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
	ui.Row(c).Wrap().Gap(16).AlignSelf(ui.Center).AlignItems(ui.Center).Children(func() {
		for _, option := range options {
			props := display.BadgeProps{
				Variant: option.variant,
				Busy:    true,
				Leading: func(child *ui.Context) {
					display.Spinner(child, display.SpinnerProps{Size: 12, Static: static, Decorative: true})
				},
			}
			if option.variant == display.BadgeSoft {
				props.Color = &theme.TokensOf(c).Destructive
			}
			display.BadgeWith(c.Key(option.variant), tr(c, option.label), props)
		}
	})
}

func (p *spinnerCompositionPreviewState) inputGroup(c *ui.Context, static bool) {
	spinner := func() { display.Spinner(c, display.SpinnerProps{Static: static}) }
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(448).AlignSelf(ui.Center).Gap(16).Children(func() {
		if p.recipe == "create-input-group" {
			control.Field(c, control.FieldProps{Label: tr(c, "Input Group")}, func() ui.Element {
				return control.InputGroup(c, control.InputGroupProps{InlineStart: spinner}, func() ui.Element {
					return control.Input(c, &p.search, control.InputProps{})
				})
			})
			return
		}
		placeholder := tr(c, "Send a message...")
		control.InputGroup(c.Key("message"), control.InputGroupProps{Label: tr(c, "Loading message"), InlineEnd: spinner}, func() ui.Element {
			return control.Input(c, &p.disabledMessage, control.InputProps{Placeholder: placeholder, Disabled: true}).Opacity(1)
		}).Opacity(.5)
		control.InputGroup(c.Key("note"), control.InputGroupProps{Label: tr(c, "Validating message"), BlockEnd: func() {
			display.Spinner(c, display.SpinnerProps{Static: static, Decorative: true})
			ui.Text(c, tr(c, "Validating...")).Role(ui.RoleStatus).Label(tr(c, "Validating...")).Grow(1)
			if control.InputGroupButton(c, "", control.ButtonProps{Label: tr(c, "Send"), Size: control.IconExtraSmall, Icon: outlined.ArrowUpward()}).Clicked() {
				p.record("Send requested")
			}
		}}, func() ui.Element {
			return control.Textarea(c, &p.disabledNote, control.TextareaProps{Placeholder: placeholder, Disabled: true}).Opacity(1)
		}).Opacity(.5)
	})
}

func (p *spinnerCompositionPreviewState) empty(c *ui.Context, static bool) {
	media := func(child *ui.Context) {
		display.Spinner(child, display.SpinnerProps{Static: static})
	}
	if p.recipe == "empty" {
		display.EmptyWith(c, display.EmptyProps{
			Title:        tr(c, "Processing your request"),
			Description:  tr(c, "Please wait while we process your request. Do not refresh the page."),
			MediaVariant: display.EmptyMediaIcon,
		}, display.EmptySlots{Media: media, Content: func(child *ui.Context) {
			if control.Button(child, tr(child, "Cancel"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Clicked() {
				p.record("Cancel requested")
			}
		}})
		return
	}
	owner := ui.Column(c).FillWidth().MinWidth(0)
	router := ui.Local(owner, "project-empty-router", func() *ui.Router {
		r := ui.NewRouter("/loading-examples")
		r.Transition = ui.TransitionNone
		return r
	})
	owner.Children(func() {
		(*router).View(c, func(_ *ui.Route) {
			display.EmptyWith(c, display.EmptyProps{
				Title:        tr(c, "No projects yet"),
				Description:  tr(c, "You haven't created any projects yet. Get started by creating your first project."),
				MediaVariant: display.EmptyMediaIcon,
			}, display.EmptySlots{Media: media, Content: func(child *ui.Context) {
				ui.Row(child).Wrap().Gap(8).Justify(ui.Center).Children(func() {
					if control.StyleButton(child, ui.Link(child.Key("create"), "", "#"), tr(child, "Create project"), control.ButtonProps{}).Clicked() {
						p.record("Create project requested")
					}
					if control.Button(child, tr(child, "Import project"), control.ButtonProps{Variant: control.Outline}).Clicked() {
						p.record("Import project requested")
					}
				})
				if previewMutedLink(child, tr(child, "Learn more"), "#", outlined.ArrowForward(), 0).Clicked() {
					p.record("Learn more requested")
				}
			}}).MinHeight(300)
		}).Grow(0)
	})
}
