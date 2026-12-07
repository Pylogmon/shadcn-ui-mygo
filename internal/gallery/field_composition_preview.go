package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// These are application drafts and saved local examples. Builders and native
// elements belong only to the current frame.
type fieldCompositionPreviewState struct {
	sourceRecipePicker
	status       *ui.Signal[string]
	variants     map[string]*ui.Signal[string]
	texts        map[string]*ui.Signal[string]
	checks       map[string]*ui.Signal[bool]
	numbers      map[string]*ui.Signal[[]float64]
	profileError *ui.Signal[string]
	profileSaved string
	profileName  ui.Element
	paymentSaved map[string]fieldPaymentSnapshot
}
type fieldPaymentSnapshot struct {
	Name, Number, Month, Year, CVV, Comments string
	Shipping                                 bool
}

var fieldCompositionRecipes = []control.Option{
	{Value: "responsive", Label: "Responsive profile"}, {Value: "payment", Label: "Payment fields"},
	{Value: "input", Label: "Username and password"}, {Value: "textarea", Label: "Feedback field"},
	{Value: "select", Label: "Department field"}, {Value: "slider", Label: "Budget range"},
	{Value: "fieldset", Label: "Address fieldset"}, {Value: "checkbox", Label: "Desktop checkboxes"},
	{Value: "radio", Label: "Subscription plan"}, {Value: "switch", Label: "Authentication switch"},
	{Value: "choice", Label: "Compute environment"}, {Value: "group", Label: "Notification groups"},
	{Value: "rtl", Label: "Translated payment"},
	{Value: "create-input", Label: "Create: Input fields"}, {Value: "create-textarea", Label: "Create: Textarea fields"},
	{Value: "create-select", Label: "Create: Select fields"}, {Value: "create-checkbox", Label: "Create: Checkbox fields"},
	{Value: "create-radio", Label: "Create: Radio fields"}, {Value: "create-switch", Label: "Create: Switch fields"},
	{Value: "create-slider", Label: "Create: Slider fields"}, {Value: "create-native", Label: "Create: Native select fields"},
	{Value: "create-otp", Label: "Create: OTP fields"}, {Value: "create-horizontal", Label: "Create: Horizontal fields"},
}

type fieldRecipe struct {
	rows                                                      int
	minHeight                                                 float32
	id, label, kind, description, placeholder                 string
	before, disabled, invalid, required, badge, right, choice bool
	options                                                   []control.Option
	values                                                    []float64
	min, max, step                                            float64
	length                                                    int
	groups                                                    []int
}

func (p *fieldCompositionPreviewState) initialize() {
	if p.variants != nil {
		return
	}
	if p.recipe == nil {
		p.recipe = ui.NewSignal("responsive")
	}
	p.variants = map[string]*ui.Signal[string]{}
	p.texts = map[string]*ui.Signal[string]{}
	p.checks = map[string]*ui.Signal[bool]{}
	p.numbers = map[string]*ui.Signal[[]float64]{}
	p.paymentSaved = map[string]fieldPaymentSnapshot{}
}
func (p *fieldCompositionPreviewState) text(key, initial string) *ui.Signal[string] {
	if v := p.texts[key]; v != nil {
		return v
	}
	v := initial
	signal := ui.NewSignal(v)
	p.texts[key] = signal
	return signal
}
func (p *fieldCompositionPreviewState) checked(key string, initial bool) *ui.Signal[bool] {
	if v := p.checks[key]; v != nil {
		return v
	}
	v := initial
	signal := ui.NewSignal(v)
	p.checks[key] = signal
	return signal
}
func (p *fieldCompositionPreviewState) values(key string, initial ...float64) *ui.Signal[[]float64] {
	if v := p.numbers[key]; v != nil {
		return v
	}
	v := append([]float64(nil), initial...)
	signal := newSignalValue(v)
	p.numbers[key] = signal
	return signal
}
func (p *fieldCompositionPreviewState) choose(h *desktop.Host, native bool, key string, value *ui.Signal[string], props control.SelectProps) ui.Element {
	if native {
		return control.NativeSelect(value, props)
	}
	p.pickerMount++
	e, err := previewSelect(h, key+"-"+strconv.FormatUint(p.pickerMount, 10), value, props)
	if err != nil {
		p.popupError = err.Error()
	}
	return e
}
func (p *fieldCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.initialize()
	display.CardWith(display.CardProps{Label: tr("Field compositions")}, display.CardSlots{
		Title: tr("Field compositions"), Description: tr("Independent labels, descriptions, controls and grouped form layouts."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "field", "Field configuration", "Field language", fieldCompositionRecipes, func() {
				show := func(mode bool) {
					recipe := p.recipe.Peek()
					ui.Column().Key("field-preview").Style(style.Width(style.Fill), style.MaxWidth(p.previewWidth()), style.MinWidth(0), style.Gap(28)).Children(func() {
						if !strings.HasPrefix(recipe, "create-") {
							p.draw(h, mode)
							return
						}
						recipes := fieldCreateRecipes(recipe)
						if len(recipes) == 0 {
							return
						}
						choose := p.variants[recipe]
						if choose == nil {
							choose = ui.NewSignal(recipes[0].id)
							p.variants[recipe] = choose
						}
						options := make([]control.Option, 0, len(recipes))
						for _, item := range recipes {
							options = append(options, control.Option{Value: item.id, Label: item.label})
						}
						p.choose(h, mode, "field-variant:"+recipe, choose, control.SelectProps{Label: tr("Field variant"), Options: localizedOptions(options)})
						ui.DynamicOn(choose.Get, func(selected string) {
							for _, item := range recipes {
								if item.id == selected {
									p.drawCreate(h, mode, item)
									break
								}
							}
						})
					})
				}
				if p.nativeSource != nil {
					ui.DynamicOn(p.nativeSource, show)
				} else {
					show(native)
				}
			})
			recipeStatus(signalField(&p.status).Get, ui.RoleStatus, style.FontSize(13), style.TextColor(theme.TokensOf().MutedForeground))
		},
	})
}

func (p *fieldCompositionPreviewState) previewWidth() float32 {
	if strings.HasPrefix(signalField(&p.recipe).Get(), "create-") || signalField(&p.recipe).Get() == "responsive" {
		return 512
	}
	if signalField(&p.recipe).Get() == "payment" || signalField(&p.recipe).Get() == "rtl" {
		return 448
	}
	if signalField(&p.recipe).Get() == "fieldset" {
		return 384
	}
	return 320
}

func fieldCompositionGroup(build func()) ui.Element {
	return control.FieldGroup(build)
}

func fieldSet(title, description string, label bool, content func()) ui.Element {
	variant := control.FieldLegendDefault
	if label {
		variant = control.FieldLegendLabel
	}
	return control.FieldSetWith(control.FieldSetProps{Legend: title, Description: tr(description)}, control.FieldSetSlots{
		Legend: func() ui.Element { return control.FieldLegend(tr(title), variant) },
		Description: func() ui.Element {
			if description == "" {
				return ui.Element{}
			}
			return control.FieldDescription(tr(description))
		}, Content: content,
	})
}
func (p *fieldCompositionPreviewState) basic(h *desktop.Host, native bool, d fieldRecipe) ui.Element {

	key := signalField(&p.recipe).Get() + ":" + d.id
	fieldDisabled := d.disabled && d.id != "disabled-input"
	props := control.FieldProps{Required: d.required, Disabled: fieldDisabled, Invalid: d.invalid}
	if signalField(&p.recipe).Get() == "create-horizontal" {
		props.Orientation = control.FieldHorizontal
	}
	result := control.FieldWith(props, func(f *control.FieldScope) {
		label := func() {
			if d.kind == "slider" {
				control.FieldTitle(tr(d.label))
				return
			}
			f.Label(control.FieldLabelProps{Text: tr(d.label), Label: tr(d.label), Disabled: fieldDisabled}, func() {
				control.FieldTitle(tr(d.label))
				if d.required {
					ui.Text("*").Style(style.TextColor(theme.TokensOf().Destructive))
				}
				if d.badge {
					ui.Box().Style(style.Grow(1))
					display.Badge(tr("Recommended"), display.BadgeSecondary)
				}
			})
		}
		desc := func() {
			if d.description != "" {
				var description ui.Element
				if d.kind == "slider" {
					p.values(key, d.values...)
					description = f.DescriptionFrom(func() string { return p.fieldDescription(key, d) })
				} else {
					description = f.Description(d.description)
				}
				if d.before && props.Orientation != control.FieldHorizontal {
					description.Style(style.Margin(-4, 0, 0, 0))
				}
			}
		}
		if props.Orientation == control.FieldHorizontal {
			f.Content(func() { label(); desc() }).Style(style.MinWidth(192))
		} else {
			label()
			if d.before {
				desc()
			}
		}
		f.Control(func() ui.Element {
			e := p.editor(h, native, key, d)
			if props.Orientation == control.FieldHorizontal && d.kind != "switch" {
				e.Style(style.Basis(0), style.Grow(1), style.MinWidth(0))
			}
			return e
		})
		if props.Orientation != control.FieldHorizontal && !d.before {
			desc()
		}
	}).Key(d.id)
	if d.invalid {
		result.Style(style.TextColor(theme.TokensOf().Destructive))
	}
	return result
}
func (p *fieldCompositionPreviewState) fieldDescription(key string, d fieldRecipe) string {
	if d.kind != "slider" {
		return d.description
	}
	v := p.values(key, d.values...).Get()
	switch d.id {
	case "brightness":
		return fmt.Sprintf("Current brightness: %.0f%%", v[0])
	case "temperature":
		return fmt.Sprintf("Range: %.1f - %.1f", v[0], v[1])
	case "price":
		return fmt.Sprintf("$%.0f - $%.0f", v[0], v[1])
	case "balance":
		return fmt.Sprintf("Red: %.0f%%, Green: %.0f%%, Blue: %.0f%%", v[0], v[1], v[2])
	}
	return d.description
}
func (p *fieldCompositionPreviewState) editor(h *desktop.Host, native bool, key string, d fieldRecipe) ui.Element {
	switch d.kind {
	case "textarea":
		e := control.Textarea(p.text(key, ""), control.TextareaProps{Label: tr(d.label), Placeholder: tr(d.placeholder), Disabled: d.disabled, Invalid: d.invalid, Rows: d.rows})
		if d.minHeight > 0 {
			e.Style(style.MinHeight(d.minHeight))
		}
		return e
	case "select", "native":
		return p.choose(h, native || d.kind == "native", "field-option:"+key, p.text(key, ""), control.SelectProps{Label: tr(d.label), Placeholder: tr(d.placeholder), Options: localizedOptions(d.options), Disabled: d.disabled, Invalid: d.invalid})
	case "slider":
		values := p.values(key, d.values...)
		return control.SliderValues(values, control.SliderProps{Label: tr(d.label), Min: d.min, Max: d.max, Step: d.step, Disabled: d.disabled, Invalid: d.invalid})
	case "otp":
		return control.InputOTP(p.text(key, ""), control.InputOTPProps{Label: tr(d.label), Length: d.length, Groups: d.groups, DigitsOnly: d.length == 4, Disabled: d.disabled, Invalid: d.invalid}).Element
	case "switch":
		return control.Switch(p.checked(key, d.id == "profile"), control.SwitchProps{Label: tr(d.label), Disabled: d.disabled, Invalid: d.invalid})
	default:
		return control.Input(p.text(key, ""), control.InputProps{Label: tr(d.label), Placeholder: tr(d.placeholder), Password: d.kind == "password", Disabled: d.disabled, Invalid: d.invalid})
	}
}
func (p *fieldCompositionPreviewState) choice(key, label, description, kind, value string, checked, disabled, invalid, right, card bool) {

	stateKey := signalField(&p.recipe).Get() + ":" + key
	control.FieldWith(control.FieldProps{Disabled: disabled, Invalid: invalid, Orientation: control.FieldHorizontal}, func(f *control.FieldScope) {
		controlBuild := func() {
			f.Control(func() ui.Element {
				switch kind {
				case "radio":
					return control.RadioWith(p.text(stateKey, ""), value, "", control.RadioProps{Disabled: disabled, Invalid: invalid})
				case "switch":
					return control.Switch(p.checked(stateKey, checked), control.SwitchProps{Disabled: disabled, Invalid: invalid})
				default:
					return control.Checkbox(p.checked(stateKey, checked), "", control.CheckboxProps{Disabled: disabled, Invalid: invalid})
				}
			})
		}
		caption := func() {
			f.Content(func() {
				control.FieldTitle(tr(label))
				if description != "" {
					f.Description(tr(description))
				}
			})
		}
		if card {
			selected := p.checked(stateKey, checked).Get()
			if kind == "radio" {
				selected = p.text(stateKey, "").Get() == value
			}
			f.Label(control.FieldLabelProps{Label: tr(label), Choice: true, Selected: selected, Disabled: disabled}, func() {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Align(style.Start)).Children(func() {
					if right {
						caption()
						controlBuild()
					} else {
						controlBuild()
						caption()
					}
				})
			})
		} else {
			caption = func() {
				if description != "" {
					f.Content(func() {
						f.Label(control.FieldLabelProps{Text: tr(label)}, nil)
						f.Description(tr(description))
					})
				} else {
					f.Label(control.FieldLabelProps{Text: tr(label)}, nil).Style(style.Grow(1))
				}
			}
			if right {
				caption()
				controlBuild()
			} else {
				controlBuild()
				caption()
			}
		}
	}).Key(key)
}

func (p *fieldCompositionPreviewState) draw(h *desktop.Host, native bool) {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Get() {
	case "responsive":
		p.profile()
	case "payment", "rtl":
		p.payment(h, native)
	case "input":
		fieldCompositionGroup(func() {
			p.basic(h, native, fieldRecipe{id: "username", label: "Username", placeholder: "Max Leiter", description: "Choose a unique username for your account."})
			p.basic(h, native, fieldRecipe{id: "password", label: "Password", kind: "password", placeholder: "••••••••", description: "Must be at least 8 characters long.", before: true})
		})
	case "textarea":
		p.basic(h, native, fieldRecipe{id: "feedback", label: "Feedback", kind: "textarea", rows: 4, placeholder: "Your feedback helps us improve...", description: "Share your thoughts about our service."})
	case "select":
		p.basic(h, native, fieldRecipe{id: "department", label: "Department", kind: "select", placeholder: "Choose department", description: "Select your department or area of work.", options: fieldDepartments})
	case "slider":
		key := "slider:budget"
		values := p.values(key, 200, 800)
		control.FieldWith(control.FieldProps{Label: tr("Price Range")}, func(f *control.FieldScope) {
			control.FieldTitle(tr("Price Range"))
			f.Description(fmt.Sprintf(tr("Set your budget range ($%.0f - $%.0f)."), (values.Get())[0], (values.Get())[1]))
			f.Control(func() ui.Element {
				return control.SliderValues(values, control.SliderProps{Label: tr("Price Range"), Max: 1000, Step: 10})
			})
		})
	case "fieldset":
		fieldSet("Address Information", "We need your address to deliver your order.", false, func() {
			fieldCompositionGroup(func() {
				p.basic(h, native, fieldRecipe{id: "street", label: "Street Address", placeholder: "123 Main St"})
				ui.Row().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
					ui.Column().Style(style.Basis(0), style.Grow(1), style.MinWidth(0)).Children(func() { p.basic(h, native, fieldRecipe{id: "city", label: "City", placeholder: "New York"}) })
					ui.Column().Style(style.Basis(0), style.Grow(1), style.MinWidth(0)).Children(func() { p.basic(h, native, fieldRecipe{id: "zip", label: "Postal Code", placeholder: "90502"}) })
				})
			})
		})
	case "checkbox":
		p.desktopChoices()
	case "radio":
		p.radioGroup("plan", "Subscription Plan", "Yearly and lifetime plans offer significant savings.", []control.Option{{Value: "monthly", Label: tr("Monthly ($9.99/month)")}, {Value: "yearly", Label: tr("Yearly ($99.99/year)")}, {Value: "lifetime", Label: tr("Lifetime ($299.99)")}}, "monthly", false, false)
	case "switch":
		p.choice("mfa", "Multi-factor authentication", "", "switch", "", false, false, false, true, false)
	case "choice":
		p.compute()
	case "group":
		p.notificationGroups()

	}
}
func (p *fieldCompositionPreviewState) profile() {
	window := ui.Current()
	errorText := func() string { return messages.Format(window.Locale(), signalField(&p.profileError).Get(), nil) }
	fieldSet("Profile", "Fill in your profile information.", false, func() {

		fieldCompositionGroup(func() {
			control.FieldWith(control.FieldProps{Orientation: control.FieldResponsive, Required: true, ErrorSource: errorText}, func(f *control.FieldScope) {
				f.Content(func() {
					f.Label(control.FieldLabelProps{Text: tr("Name"), Label: tr("Name *")}, nil)
					f.Description(tr("Provide your full name for identification"))
				})
				f.Control(func() ui.Element {
					return control.Input(p.text("profile:name", ""), control.InputProps{Placeholder: "Evil Rabbit", Handle: &p.profileName, OnSubmit: func(string) { p.saveProfile() }}).Style(style.Grow(1), style.MinWidth(0))
				})
			}).Key("profile-name")
			control.FieldWith(control.FieldProps{Orientation: control.FieldResponsive}, func(_ *control.FieldScope) {
				control.Button(tr("Submit"), control.ButtonProps{Label: tr("Submit profile")}).OnClick(func() {
					p.saveProfile()
				})
				control.Button(tr("Cancel"), control.ButtonProps{Label: tr("Cancel profile"), Variant: control.Outline}).OnClick(func() {
					p.text("profile:name", "").Set(p.profileSaved)
					signalField(&p.profileError).Set("")
					signalField(&p.status).Set("Profile draft restored")
				})
			})
		})
	})
}
func (p *fieldCompositionPreviewState) saveProfile() {
	value := strings.TrimSpace(p.text("profile:name", "").Get())
	if value == "" {
		signalField(&p.profileError).Set("Enter your name")
		p.profileName.Focus()
		return
	}
	signalField(&p.profileError).Set("")
	p.profileSaved = value
	signalField(&p.status).Set("Saved local profile: " + value)
}
func (p *fieldCompositionPreviewState) compute() {
	fieldSet("Compute Environment", "Select the compute environment for your cluster.", true, func() {

		selected := p.text("compute:environment", "kubernetes")
		ui.RadioGroup(func() {
			for _, option := range []struct{ value, label, description string }{{"kubernetes", "Kubernetes", "Run GPU workloads on a K8s cluster."}, {"vm", "Virtual Machine", "Access a cluster to run GPU workloads."}} {
				control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal}, func(f *control.FieldScope) {
					f.Label(control.FieldLabelProps{Label: tr(option.label), Choice: true, Selected: selected.Get() == option.value}, func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
							f.Content(func() {
								control.FieldTitle(tr(option.label))
								f.Description(tr(option.description))
							})
							f.Control(func() ui.Element { return control.Radio(selected, option.value, "", false) })
						})
					})
				}).Key(option.value)
			}
		})
	})
}
func (p *fieldCompositionPreviewState) desktopChoices() {
	fieldSet("Show these items on the desktop", "Select the items you want to show on the desktop.", true, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			for _, label := range []string{"Hard disks", "External disks", "CDs, DVDs, and iPods", "Connected servers"} {
				p.choice(label, label, "", "checkbox", "", false, false, false, false, false)
			}
		})
	})
	control.FieldSeparator("")
	p.choice("sync", "Sync Desktop & Documents folders", "Your Desktop & Documents folders are being synced with iCloud Drive. You can access them from other devices.", "checkbox", "", true, false, false, false, false)
}
func (p *fieldCompositionPreviewState) notificationGroups() {
	fieldSet("Responses", "Get notified when ChatGPT responds to requests that take time, like research or image generation.", true, func() {
		p.choice("responses", "Push notifications", "", "checkbox", "", true, true, false, false, false)
	})
	control.FieldSeparator("")
	fieldSet("Tasks", "Get notified when tasks you've created have updates.", true, func() {
		control.Button(tr("Manage tasks"), control.ButtonProps{Variant: control.Link, Size: control.Small}).OnClick(func() {
			signalField(&p.status).Set("Opened local task preferences")
		})
		ui.Column().Style(style.Gap(12)).Children(func() {
			p.choice("task-push", "Push notifications", "", "checkbox", "", false, false, false, false, false)
			p.choice("task-email", "Email notifications", "", "checkbox", "", false, false, false, false, false)
		})
	})
}
func (p *fieldCompositionPreviewState) radioGroup(key, title, description string, options []control.Option, initial string, disabled, invalid bool) {
	selected := p.text(signalField(&p.recipe).Get()+":"+key, initial)
	fieldSet(title, description, true, func() {

		ui.RadioGroup(func() {
			for _, option := range options {
				control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal, Disabled: disabled, Invalid: invalid}, func(f *control.FieldScope) {
					f.Control(func() ui.Element {
						return control.RadioWith(selected, option.Value, "", control.RadioProps{Disabled: disabled, Invalid: invalid})
					})
					f.Label(control.FieldLabelProps{Text: tr(option.Label), Disabled: disabled}, nil)
				}).Key(option.Value)
			}
		}).Style(style.Gap(12))
	})
}

var fieldDepartments = []control.Option{{Value: "engineering", Label: "Engineering"}, {Value: "design", Label: "Design"}, {Value: "marketing", Label: "Marketing"}, {Value: "sales", Label: "Sales"}, {Value: "support", Label: "Customer Support"}, {Value: "hr", Label: "Human Resources"}, {Value: "finance", Label: "Finance"}, {Value: "operations", Label: "Operations"}}
var fieldCountries = []control.Option{{Value: "us", Label: "United States"}, {Value: "uk", Label: "United Kingdom"}, {Value: "ca", Label: "Canada"}}
var fieldBasicOptions = []control.Option{{Value: "option1", Label: "Option 1"}, {Value: "option2", Label: "Option 2"}, {Value: "option3", Label: "Option 3"}}

func fieldCreateRecipes(recipe string) []fieldRecipe {
	switch recipe {
	case "create-input":
		return []fieldRecipe{
			{id: "basic", label: "Basic Input", placeholder: "Enter text"}, {id: "description", label: "Input with Description", placeholder: "Enter your username", description: "Choose a unique username for your account."},
			{id: "email", label: "Email Address", placeholder: "email@example.com", description: "We'll never share your email with anyone.", before: true}, {id: "required", label: "Required Field", placeholder: "This field is required", description: "This field must be filled out.", required: true},
			{id: "disabled-input", label: "Disabled Input", placeholder: "Cannot edit", description: "This field is currently disabled.", disabled: true}, {id: "badge", label: "Input with Badge", placeholder: "Enter value", badge: true},
			{id: "invalid", label: "Invalid Input", placeholder: "This field has an error", description: "This field contains validation errors.", invalid: true}, {id: "disabled-field", label: "Disabled Field", placeholder: "Cannot edit", description: "This field is currently disabled.", disabled: true},
		}
	case "create-textarea":
		return []fieldRecipe{{id: "basic", label: "Basic Textarea", kind: "textarea", placeholder: "Enter your message"}, {id: "comments", label: "Comments", kind: "textarea", minHeight: 100, placeholder: "Share your thoughts...", description: "Maximum 500 characters allowed."}, {id: "bio", label: "Bio", kind: "textarea", minHeight: 120, placeholder: "I am a...", description: "Tell us about yourself in a few sentences.", before: true}, {id: "message", label: "Message", kind: "textarea", placeholder: "Enter your message", description: "Enter your message so it is long enough to test the layout."}, {id: "invalid", label: "Invalid Textarea", kind: "textarea", placeholder: "This field has an error", description: "This field contains validation errors.", invalid: true}, {id: "disabled", label: "Disabled Field", kind: "textarea", placeholder: "Cannot edit", description: "This field is currently disabled.", disabled: true}}
	case "create-select", "create-native":
		kind := "select"
		if recipe == "create-native" {
			kind = "native"
		}
		basic := "Basic Select"
		invalid := "Invalid Select"
		if kind == "native" {
			basic = "Basic Native Select"
			invalid = "Invalid Native Select"
		}
		out := []fieldRecipe{{id: "basic", label: basic, kind: kind, placeholder: "Choose an option", options: fieldBasicOptions}, {id: "country", label: "Country", kind: kind, placeholder: "Select your country", options: fieldCountries, description: "Select the country where you currently reside."}, {id: "timezone", label: "Timezone", kind: kind, placeholder: "Select timezone", options: []control.Option{{Value: "utc", Label: "UTC"}, {Value: "est", Label: "Eastern Time"}, {Value: "pst", Label: "Pacific Time"}}, description: "Choose your local timezone for accurate scheduling.", before: true}}
		if kind == "native" {
			out = append(out, fieldRecipe{id: "grouped", label: "Grouped Options", kind: kind, placeholder: "Select a region", description: "Native select with grouped options using optgroup.", options: []control.Option{{Value: "us", Label: "United States", Group: "North America"}, {Value: "ca", Label: "Canada", Group: "North America"}, {Value: "mx", Label: "Mexico", Group: "North America"}, {Value: "uk", Label: "United Kingdom", Group: "Europe"}, {Value: "fr", Label: "France", Group: "Europe"}, {Value: "de", Label: "Germany", Group: "Europe"}}})
		}
		return append(out, fieldRecipe{id: "invalid", label: invalid, kind: kind, placeholder: "This field has an error", description: "This field contains validation errors.", options: fieldBasicOptions, invalid: true}, fieldRecipe{id: "disabled", label: "Disabled Field", kind: kind, placeholder: "Cannot select", description: "This field is currently disabled.", options: fieldBasicOptions, disabled: true})
	case "create-checkbox":
		return []fieldRecipe{{id: "basic", label: "I agree to the terms and conditions", kind: "checkbox"}, {id: "right", label: "Accept terms and conditions", kind: "checkbox", right: true}, {id: "description", label: "Subscribe to newsletter", kind: "checkbox", description: "Receive weekly updates about new features and promotions."}, {id: "card", label: "Enable Touch ID", kind: "checkbox", description: "Enable Touch ID to quickly unlock your device.", choice: true}, {id: "preferences", label: "Preferences", kind: "preferences"}, {id: "invalid", label: "Invalid checkbox", kind: "checkbox", invalid: true}, {id: "disabled", label: "Disabled checkbox", kind: "checkbox", disabled: true}}
	case "create-radio":
		return []fieldRecipe{{id: "subscription", label: "Subscription Plan"}, {id: "battery", label: "Battery Level"}, {id: "description", label: "Enable Touch ID", description: "Enable Touch ID to quickly unlock your device."}, {id: "card", label: "Touch ID choice card", description: "Enable Touch ID to quickly unlock your device.", choice: true}, {id: "invalid", label: "Invalid Radio Group", invalid: true}, {id: "disabled", label: "Disabled Radio Group", disabled: true}}
	case "create-switch":
		return []fieldRecipe{{id: "airplane", label: "Airplane Mode", kind: "switch", description: "Turn on airplane mode to disable all connections.", right: true}, {id: "dark", label: "Dark Mode", kind: "switch", right: true}, {id: "marketing", label: "Marketing Emails", kind: "switch", description: "Receive emails about new products, features, and more."}, {id: "privacy", label: "Privacy Settings", kind: "privacy"}, {id: "invalid", label: "Invalid Switch", kind: "switch", description: "This switch has validation errors.", right: true, invalid: true}, {id: "disabled", label: "Disabled Switch", kind: "switch", description: "This switch is currently disabled.", right: true, disabled: true}}
	case "create-slider":
		return []fieldRecipe{{id: "volume", label: "Volume", kind: "slider", values: []float64{50}, max: 100, step: 1}, {id: "brightness", label: "Screen Brightness", kind: "slider", values: []float64{75}, max: 100, step: 5, description: "Current brightness"}, {id: "quality", label: "Video Quality", kind: "slider", values: []float64{720}, min: 360, max: 1080, step: 360, description: "Higher quality uses more bandwidth.", before: true}, {id: "temperature", label: "Temperature Range", kind: "slider", values: []float64{.3, .7}, max: 1, step: .1, description: "Range"}, {id: "price", label: "Price Range", kind: "slider", values: []float64{25, 75}, max: 100, step: 5, description: "Range"}, {id: "balance", label: "Color Balance", kind: "slider", values: []float64{10, 20, 70}, max: 100, step: 10, description: "Balance"}, {id: "invalid", label: "Invalid Slider", kind: "slider", values: []float64{30}, max: 100, step: 1, description: "This slider has validation errors.", invalid: true}, {id: "disabled", label: "Disabled Slider", kind: "slider", values: []float64{50}, max: 100, step: 1, description: "This slider is currently disabled.", disabled: true}}
	case "create-otp":
		return []fieldRecipe{{id: "basic", label: "Verification Code", kind: "otp", length: 6}, {id: "description", label: "Enter OTP", kind: "otp", length: 6, description: "Enter the 6-digit code sent to your email."}, {id: "separator", label: "Two-Factor Authentication", kind: "otp", length: 6, groups: []int{3, 3}, description: "Enter the code from your authenticator app."}, {id: "pin", label: "PIN Code", kind: "otp", length: 4, description: "Enter your 4-digit PIN (numbers only)."}, {id: "invalid", label: "Invalid OTP", kind: "otp", length: 6, description: "This OTP field contains validation errors.", invalid: true}, {id: "disabled", label: "Disabled OTP", kind: "otp", length: 6, description: "This OTP field is currently disabled.", disabled: true}}
	case "create-horizontal":
		return []fieldRecipe{{id: "username", label: "Username", placeholder: "johndoe", description: "Enter your preferred username."}, {id: "bio", label: "Bio", kind: "textarea", placeholder: "Tell us about yourself...", description: "Write a short description about yourself."}, {id: "notifications", label: "Email Notifications", kind: "switch", description: "Receive email updates about your account."}, {id: "fruit", label: "Favorite Fruit", kind: "select", placeholder: "Select a fruit", description: "Choose your favorite fruit.", options: []control.Option{{Value: "apple", Label: "Apple"}, {Value: "banana", Label: "Banana"}, {Value: "orange", Label: "Orange"}}}, {id: "country", label: "Country", kind: "native", placeholder: "Select a country", description: "Select your country.", options: fieldCountries}, {id: "volume", label: "Volume", kind: "slider", description: "Adjust the volume level.", values: []float64{50}, max: 100, step: 1}}
	}
	return nil
}
func (p *fieldCompositionPreviewState) drawCreate(h *desktop.Host, native bool, d fieldRecipe) {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Get() {
	case "create-checkbox":
		if d.kind == "preferences" {
			fieldSet("Preferences", "Select all that apply to customize your experience.", true, func() {
				control.FieldGroup(func() {
					for _, label := range []string{"Dark mode", "Compact view", "Enable notifications"} {
						p.choice(label, label, "", "checkbox", "", false, false, false, false, false)
					}
				}).Style(style.Gap(12))
			})
		} else {
			p.choice(d.id, d.label, d.description, "checkbox", "", d.id == "basic", d.disabled, d.invalid, d.right, d.choice)
		}
	case "create-radio":
		switch d.id {
		case "subscription":
			p.radioGroup(d.id, d.label, "", []control.Option{{Value: "free", Label: tr("Free Plan")}, {Value: "pro", Label: tr("Pro Plan")}, {Value: "enterprise", Label: tr("Enterprise")}}, "free", false, false)
		case "battery":
			p.radioGroup(d.id, d.label, "Choose your preferred battery level.", []control.Option{{Value: "high", Label: tr("High")}, {Value: "medium", Label: tr("Medium")}, {Value: "low", Label: tr("Low")}}, "", false, false)
		case "invalid", "disabled":
			p.radioGroup(d.id, d.label, "", []control.Option{{Value: "one", Label: strings.Fields(d.label)[0] + " Option 1"}, {Value: "two", Label: strings.Fields(d.label)[0] + " Option 2"}}, "", d.disabled, d.invalid)
		default:
			ui.RadioGroup(func() {
				p.choice(d.id, "Enable Touch ID", d.description, "radio", "option1", false, false, false, false, d.choice)
			})
		}
	case "create-switch":
		if d.kind == "privacy" {
			control.FieldWith(control.FieldProps{}, func(f *control.FieldScope) {
				f.Label(control.FieldLabelProps{Text: tr(d.label)}, nil)
				f.Description(tr("Manage your privacy preferences."))
				p.choice("profile", "Make profile visible to others", "", "switch", "", true, false, false, false, false)
				p.choice("email", "Show email on profile", "", "switch", "", false, false, false, false, false)
			})
		} else {
			p.choice(d.id, d.label, d.description, "switch", "", false, d.disabled, d.invalid, d.right, false)
		}
	default:
		p.basic(h, native, d)
	}
}

type fieldPaymentLabels struct{ payment, secure, name, number, numberHelp, month, year, cvv, billing, billingHelp, shipping, comments, commentsPlaceholder, submit, cancel string }

func (p *fieldCompositionPreviewState) paymentLabels() fieldPaymentLabels {
	if signalField(&p.recipe).Get() == "rtl" {
		switch signalField(&p.language).Get() {
		case "ar":
			return fieldPaymentLabels{"طريقة الدفع", "جميع المعاملات آمنة ومشفرة", "الاسم على البطاقة", "رقم البطاقة", "أدخل رقم البطاقة المكون من 16 رقمًا", "الشهر", "السنة", "CVV", "عنوان الفوترة", "عنوان الفوترة المرتبط بطريقة الدفع الخاصة بك", "نفس عنوان الشحن", "تعليقات", "أضف أي تعليقات إضافية", "إرسال", "إلغاء"}
		case "he":
			return fieldPaymentLabels{"אמצעי תשלום", "כל העסקאות מאובטחות ומוצפנות", "שם על הכרטיס", "מספר כרטיס", "הזן את מספר הכרטיס בן 16 הספרות שלך", "חודש", "שנה", "CVV", "כתובת חיוב", "כתובת החיוב המשויכת לאמצעי התשלום שלך", "זהה לכתובת המשלוח", "הערות", "הוסף הערות נוספות", "שלח", "בטל"}
		}
	}
	return fieldPaymentLabels{"Payment Method", "All transactions are secure and encrypted", "Name on Card", "Card Number", "Enter your 16-digit card number", "Month", "Year", "CVV", "Billing Address", "The billing address associated with your payment method", "Same as shipping address", "Comments", "Add any additional comments", "Submit", "Cancel"}
}
func (p *fieldCompositionPreviewState) payment(h *desktop.Host, native bool) {
	labels := p.paymentLabels()
	fieldSet(labels.payment, labels.secure, false, func() {
		fieldCompositionGroup(func() {
			p.basic(h, native, fieldRecipe{id: "card-name", label: labels.name, placeholder: "Evil Rabbit", required: true})
			p.basic(h, native, fieldRecipe{id: "card-number", label: labels.number, placeholder: "1234 5678 9012 3456", description: labels.numberHelp, required: true})
			months := make([]control.Option, 12)
			years := make([]control.Option, 6)
			for i := range months {
				v := fmt.Sprintf("%02d", i+1)
				label := v
				if signalField(&p.recipe).Get() == "rtl" && signalField(&p.language).Get() == "ar" {
					label = strings.NewReplacer("0", "٠", "1", "١", "2", "٢", "3", "٣", "4", "٤", "5", "٥", "6", "٦", "7", "٧", "8", "٨", "9", "٩").Replace(v)
				}
				months[i] = control.Option{Value: v, Label: tr(label)}
			}
			for i := range years {
				v := fmt.Sprint(2024 + i)
				years[i] = control.Option{Value: v, Label: tr(v)}
			}
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for _, d := range []fieldRecipe{{id: "month", label: labels.month, kind: "select", placeholder: "MM", options: months}, {id: "year", label: labels.year, kind: "select", placeholder: "YYYY", options: years}, {id: "cvv", label: labels.cvv, placeholder: "123", required: true}} {
					ui.Column().Key(d.id).Style(style.Basis(0), style.Grow(1), style.MinWidth(0)).Children(func() { p.basic(h, native, d) })
				}
			})
		})
	})
	control.FieldSeparator("")
	fieldSet(labels.billing, labels.billingHelp, false, func() {
		p.choice("shipping", labels.shipping, "", "checkbox", "", true, false, false, false, false)
	})
	p.basic(h, native, fieldRecipe{id: "comments", label: labels.comments, kind: "textarea", placeholder: labels.commentsPlaceholder})
	control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal}, func(_ *control.FieldScope) {
		submitLabel, cancelLabel := labels.submit, labels.cancel
		if signalField(&p.recipe).Get() != "rtl" {
			submitLabel = "Submit payment fields"
			cancelLabel = "Cancel payment fields"
		}
		control.Button(labels.submit, control.ButtonProps{Label: tr(submitLabel)}).OnClick(func() {
			read := func(key string) string { return p.text(signalField(&p.recipe).Get()+":"+key, "").Get() }
			if strings.TrimSpace(read("card-name")) == "" || strings.TrimSpace(read("card-number")) == "" || strings.TrimSpace(read("cvv")) == "" {
				signalField(&p.status).Set("Complete the required local payment fields")
			} else {
				p.paymentSaved[p.recipe.Get()] = fieldPaymentSnapshot{Name: read("card-name"), Number: read("card-number"), Month: read("month"), Year: read("year"), CVV: read("cvv"), Comments: read("comments"), Shipping: p.checked(signalField(&p.recipe).Get()+":shipping", true).Get()}
				signalField(&p.status).Set("Saved local payment example; no transaction was sent")
			}
		})
		control.Button(labels.cancel, control.ButtonProps{Label: tr(cancelLabel), Variant: control.Outline}).OnClick(func() {
			s, saved := p.paymentSaved[signalField(&p.recipe).Get()]
			if !saved {
				s.Shipping = true
			}
			for key, value := range map[string]string{"card-name": s.Name, "card-number": s.Number, "month": s.Month, "year": s.Year, "cvv": s.CVV, "comments": s.Comments} {
				p.text(p.recipe.Get()+":"+key, "").Set(value)
			}
			p.checked(p.recipe.Get()+":shipping", true).Set(s.Shipping)
			signalField(&p.status).Set("Payment draft restored locally")
		})
	})
}
