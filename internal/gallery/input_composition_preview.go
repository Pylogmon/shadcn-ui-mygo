package gallery

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Only application values and public handles survive a view. The picker gets
// native dialog values, never a frame Context. Native editors own their buffers.
type inputCompositionPreviewState struct {
	sourceRecipePicker
	action *ui.Signal[string]
	drafts map[string]*inputCompositionDraft
	picker control.FilePicker
}

type inputCompositionDraft struct {
	texts                map[string]*ui.Signal[string]
	targets              map[string]*ui.Element
	choice               *ui.Signal[string]
	number               *ui.Signal[float64]
	numberEmpty          *ui.Signal[bool]
	date, clock          *ui.Signal[time.Time]
	dateEmpty, timeEmpty *ui.Signal[bool]
	files                *ui.Signal[[]string]
	saved                *ui.Signal[map[string]string]
	submitted, changes   int
	error                *ui.Signal[string]
}

var inputCompositionRecipes = []control.Option{
	{Value: "demo", Label: "API Key"}, {Value: "basic", Label: "Basic"},
	{Value: "field", Label: "Username Field"}, {Value: "fieldgroup", Label: "Name and Email Field Group"},
	{Value: "disabled", Label: "Disabled Field"}, {Value: "invalid", Label: "Invalid Field"},
	{Value: "file", Label: "Picture File"}, {Value: "inline", Label: "Inline Search"},
	{Value: "grid", Label: "First and Last Name Grid"}, {Value: "required", Label: "Required Field"},
	{Value: "badge", Label: "Webhook Beta Badge"}, {Value: "input-group", Label: "Website Input Group"},
	{Value: "button-group", Label: "Search Button Group"}, {Value: "form", Label: "Contact Form (docs)"},
	{Value: "rtl", Label: "Translated API Key"},
	{Value: "create-basic", Label: "Create: Basic Email"}, {Value: "create-invalid", Label: "Create: Invalid"},
	{Value: "create-label", Label: "Create: With Label"}, {Value: "create-description", Label: "Create: With Description"},
	{Value: "create-disabled", Label: "Create: Disabled"}, {Value: "create-types", Label: "Create: Input Types"},
	{Value: "create-select", Label: "Create: With Select"}, {Value: "create-button", Label: "Create: With Button"},
	{Value: "create-native-select", Label: "Create: With Native Select"}, {Value: "create-form", Label: "Create: Contact Form"},
}

func (p *inputCompositionPreviewState) draft() *inputCompositionDraft {
	if d := p.drafts[signalField(&p.recipe).Get()]; d != nil {
		return d
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	d := &inputCompositionDraft{texts: map[string]*ui.Signal[string]{}, targets: map[string]*ui.Element{}, choice: ui.NewSignal("us"), numberEmpty: ui.NewSignal(true), date: ui.NewSignal(today), clock: ui.NewSignal(today), dateEmpty: ui.NewSignal(true), timeEmpty: ui.NewSignal(true)}
	if signalField(&p.recipe).Get() == "create-select" {
		signalField(&d.choice).Set("usd")
	}
	if signalField(&p.recipe).Get() == "create-native-select" {
		signalField(&d.choice).Set("+1")
	}
	p.drafts[p.recipe.Get()] = d
	return d
}
func (d *inputCompositionDraft) text(key string) *ui.Signal[string] {
	if v := d.texts[key]; v != nil {
		return v
	}
	v := ""
	signal := ui.NewSignal(v)
	d.texts[key] = signal
	return signal
}

func (d *inputCompositionDraft) target(key string) *ui.Element {
	if h := d.targets[key]; h != nil {
		return h
	}
	h := &ui.Element{}
	d.targets[key] = h
	return h
}
func (p *inputCompositionPreviewState) choose(h *desktop.Host, native bool, key string, value *ui.Signal[string], props control.SelectProps) ui.Element {
	if native {
		return control.NativeSelect(value, props).Style(style.MinWidth(0))
	}
	p.pickerMount++
	e, err := previewSelect(h, key+"-"+strconv.FormatUint(p.pickerMount, 10), value, props)
	if err != nil {
		p.popupError = err.Error()
	}
	return e.Style(style.MinWidth(0))
}
func (p *inputCompositionPreviewState) view(window *mygo.Window, h *desktop.Host, native bool) {
	if p.drafts == nil {
		p.drafts = make(map[string]*inputCompositionDraft)
	}
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Input compositions")}, display.CardSlots{
		Title: tr("Input compositions"), Description: tr("Source fields, native editors, typed values and local form drafts."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "source-input", "Input configuration", "Input language", inputCompositionRecipes, func() {
				show := func(mode bool) {
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).
						Children(func() { p.draw(window, h, mode) })
				}
				if p.nativeSource != nil {
					ui.DynamicOn(p.nativeSource, show)
				} else {
					show(native)
				}
			})
			recipeStatus(signalField(&p.action).Get, ui.RoleStatus, style.FontSize(13))
		},
	})
}

type inputSourceField struct {
	key, label, placeholder, description, kind                        string
	disabled, fieldDisabled, invalid, required, requiredMarker, badge bool
}

func inputSourceTraits(kind string) control.TextInputTraits {
	switch kind {
	case "email":
		return control.TextInputTraits{Keyboard: ui.KeyboardEmail, Autofill: ui.AutofillEmail, Capitalize: ui.CapitalizeNone}
	case "tel":
		return control.TextInputTraits{Keyboard: ui.KeyboardPhone, Autofill: ui.AutofillPhone}
	case "url":
		return control.TextInputTraits{Keyboard: ui.KeyboardURL, Capitalize: ui.CapitalizeNone}
	default:
		return control.TextInputTraits{}
	}
}

func (p *inputCompositionPreviewState) editor(window *mygo.Window, d *inputCompositionDraft, s inputSourceField) ui.Element {
	changed := func() { d.changes++; signalField(&p.action).Set("Local input edit: " + s.label) }
	optional := func(empty *ui.Signal[bool], placeholder string) control.DateTimeOptionalProps {
		return control.DateTimeOptionalProps{Empty: empty, Placeholder: tr(placeholder), ApplyLabel: tr("Apply"), CancelLabel: tr("Cancel"), ClearLabel: tr("Clear"), OnEmptyChange: func(empty bool) {
			if empty {
				changed()
			}
		}}
	}
	switch s.kind {
	case "number":
		return control.NumberInput(signalField(&d.number), control.NumberInputProps{Label: tr(s.label), Placeholder: tr(s.placeholder), Empty: signalField(&d.numberEmpty), Traits: control.TextInputTraits{Keyboard: ui.KeyboardDecimal}, OnEmptyChange: func(empty bool) {
			if empty {
				changed()
			}
		}, OnChange: func(float64) { changed() }})
	case "date":
		return control.DateInput(signalField(&d.date), control.DateInputProps{Label: tr(s.label), Optional: optional(signalField(&d.dateEmpty), "Select date"), OnChange: func(time.Time) { changed() }})
	case "time":
		return control.TimeInput(signalField(&d.clock), control.TimeInputProps{Label: tr(s.label), Optional: optional(signalField(&d.timeEmpty), "Select time"), OnChange: func(time.Time) { changed() }})
	case "file":
		return control.FileInput(signalField(&d.files), control.FileInputProps{Label: tr(s.label), Parent: window, Picker: p.picker, OnChange: func([]string) { changed() }, OnError: func(err error) { signalField(&p.action).Set("File selection error: " + err.Error()) }})
	}
	return control.Input(d.text(s.key), control.InputProps{Label: tr(s.label), Placeholder: tr(s.placeholder), Disabled: s.disabled, Invalid: s.invalid, Password: s.kind == "password", Search: s.kind == "search", Traits: inputSourceTraits(s.kind), Handle: d.target(s.key), OnChange: func(string) { changed() }})
}
func (p *inputCompositionPreviewState) field(window *mygo.Window, d *inputCompositionDraft, s inputSourceField) {

	control.FieldWith(control.FieldProps{Required: s.required, Disabled: s.fieldDisabled, Invalid: s.invalid}, func(f *control.FieldScope) {
		if s.badge || s.required {
			f.Label(control.FieldLabelProps{Label: tr(s.label)}, func() {
				ui.Text(tr(s.label)).Style(style.FontSize(14), style.FontWeight(500))
				if s.requiredMarker {
					ui.Text("*").Style(style.FontSize(14), style.TextColor(theme.TokensOf().Destructive))
				}
				if s.badge {
					ui.Box().Style(style.Grow(1))
					display.Badge(tr("Beta"), display.BadgeSecondary)
				}
			})
		} else {
			f.Label(control.FieldLabelProps{Text: tr(s.label)}, nil)
		}
		f.Control(func() ui.Element { return p.editor(window, d, s) })
		if s.description != "" {
			f.Description(tr(s.description))
		}
	}).Key(s.key)
}
func (p *inputCompositionPreviewState) apiWords() (string, string) {
	switch signalField(&p.language).Get() {
	case "ar":
		return "مفتاح API", "مفتاح API الخاص بك مشفر ومخزن بأمان."
	case "he":
		return "מפתח API", "מפתח ה-API שלך מוצפן ונשמר בצורה מאובטחת."
	}
	return "API Key", "Your API key is encrypted and stored securely."
}
func (p *inputCompositionPreviewState) search(d *inputCompositionDraft, key string) {
	d.submitted++
	signalField(&d.saved).Set(map[string]string{"query": d.text(key).Get()})
	signalField(&p.action).Set("Local input action: Search")
}
func (p *inputCompositionPreviewState) draw(window *mygo.Window, h *desktop.Host, native bool) {
	d := p.draft()
	width := float32(320)
	if strings.HasPrefix(signalField(&p.recipe).Get(), "create-") || signalField(&p.recipe).Get() == "form" || signalField(&p.recipe).Get() == "grid" {
		width = 384
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(width), style.Gap(28)).Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch signalField(&p.recipe).Get() {
		case "demo", "rtl":
			label, description := "API Key", "Your API key is encrypted and stored securely."
			if signalField(&p.recipe).Get() == "rtl" {
				label, description = p.apiWords()
			}
			p.field(window, d, inputSourceField{key: "api", label: label, placeholder: "sk-...", description: description, kind: "password"})
		case "basic":
			p.editor(window, d, inputSourceField{key: "text", label: "Enter text", placeholder: "Enter text"})
		case "create-basic":
			p.editor(window, d, inputSourceField{key: "email", label: "Email", placeholder: "Email", kind: "email"})
		case "field", "create-description":
			p.field(window, d, inputSourceField{key: "username", label: "Username", placeholder: "Enter your username", description: "Choose a unique username for your account."})
		case "create-label":
			p.field(window, d, inputSourceField{key: "email", label: "Email", placeholder: "name@example.com", kind: "email"})
		case "disabled":
			p.field(window, d, inputSourceField{key: "email", label: "Email", placeholder: "Email", description: "This field is currently disabled.", kind: "email", disabled: true, fieldDisabled: true})
		case "create-disabled":
			p.field(window, d, inputSourceField{key: "email", label: "Email", placeholder: "Email", kind: "email", disabled: true})
		case "invalid":
			p.field(window, d, inputSourceField{key: "invalid", label: "Invalid Input", placeholder: "Error", description: "This field contains validation errors.", invalid: true})
		case "create-invalid":
			p.editor(window, d, inputSourceField{key: "invalid", label: "Error", placeholder: "Error", invalid: true})
		case "required":
			p.field(window, d, inputSourceField{key: "required", label: "Required Field", placeholder: "This field is required", description: "This field must be filled out.", required: true, requiredMarker: true})
		case "badge":
			p.field(window, d, inputSourceField{key: "webhook", label: "Webhook URL", placeholder: "https://api.example.com/webhook", kind: "url", badge: true})
		case "file":
			p.field(window, d, inputSourceField{key: "picture", label: "Picture", description: "Select a picture to upload.", kind: "file"})
		case "grid":
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Columns(style.Repeat(2, style.Fr(1))), style.Gap(28)).Children(func() {
				p.field(window, d, inputSourceField{key: "first", label: "First Name", placeholder: "Jordan"})
				p.field(window, d, inputSourceField{key: "last", label: "Last Name", placeholder: "Lee"})
			})
		case "input-group":
			control.FieldWith(control.FieldProps{Label: tr("Website URL")}, func(f *control.FieldScope) {
				f.Label(control.FieldLabelProps{Text: tr("Website URL")}, nil)
				f.Control(func() ui.Element {
					return control.InputGroup(control.InputGroupProps{Prefix: "https://", InlineEnd: func() { ui.Icon(outlined.Info()).Style(style.Width(16), style.Height(16)).AccessHidden(true) }}, func() ui.Element {
						return p.editor(window, d, inputSourceField{key: "website", label: "Website URL", placeholder: "example.com"})
					})
				})
			})
		case "button-group":
			control.FieldWith(control.FieldProps{Label: tr("Search")}, func(f *control.FieldScope) {
				f.Label(control.FieldLabelProps{Text: tr("Search")}, nil)
				control.ButtonGroup(func() {
					f.Control(func() ui.Element {
						return p.editor(window, d, inputSourceField{key: "search", label: "Search", placeholder: "Type to search..."}).Style(style.Grow(1), style.MinWidth(0))
					})
					control.Button(tr("Search"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
						p.search(d, "search")
					})
				}).Style(style.Width(style.Fill))
			})
		case "inline", "create-button":
			gap := float32(8)
			if signalField(&p.recipe).Get() == "inline" {
				gap = 12
			}
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(gap)).Children(func() {
				p.editor(window, d, inputSourceField{key: "search", label: "Search query", placeholder: "Search...", kind: "search"}).Style(style.Grow(1), style.MinWidth(0))
				control.Button(tr("Search"), control.ButtonProps{}).OnClick(func() {
					p.search(d, "search")
				})
			})
		case "create-select":
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
				p.editor(window, d, inputSourceField{key: "amount", label: "Amount", placeholder: "Enter amount"}).Style(style.Grow(1), style.MinWidth(0))
				p.choose(h, native, "source-input-currency", signalField(&d.choice), control.SelectProps{Label: tr("Currency"), Options: localizedOptions([]control.Option{{Value: "usd", Label: "USD"}, {Value: "eur", Label: "EUR"}, {Value: "gbp", Label: "GBP"}})}).Style(style.Width(128), style.NoShrink(true))
			})
		case "create-native-select":
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
				p.editor(window, d, inputSourceField{key: "phone", label: "Phone", placeholder: "(555) 123-4567", kind: "tel"}).Style(style.Grow(1), style.MinWidth(0))
				control.NativeSelect(signalField(&d.choice), control.SelectProps{Label: tr("Phone country code"), Options: localizedOptions([]control.Option{{Value: "+1", Label: "+1"}, {Value: "+44", Label: "+44"}, {Value: "+46", Label: "+46"}})}).Style(style.NoShrink(true))
			})
		case "fieldgroup":
			p.simpleForm(window, d)
		case "form", "create-form":
			p.form(window, h, native, d)
		case "create-types":
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(24)).Children(func() {
				for _, s := range []inputSourceField{{key: "password", label: "Password", placeholder: "Password", kind: "password"}, {key: "phone", label: "Phone", placeholder: "+1 (555) 123-4567", kind: "tel"}, {key: "url", label: "URL", placeholder: "https://example.com", kind: "url"}, {key: "search", label: "Search", placeholder: "Search", kind: "search"}, {key: "number", label: "Number", placeholder: "123", kind: "number"}, {key: "date", label: "Date", kind: "date"}, {key: "time", label: "Time", kind: "time"}, {key: "file", label: "File", kind: "file"}} {
					p.field(window, d, s)
				}
			})
		}
		recipeStatus(signalField(&d.error).Get, ui.RoleAlert, style.FontSize(13), style.TextColor(theme.TokensOf().Destructive))
		values, label := signalField(&d.saved), tr("Saved input values: ")
		ui.Show(func() bool { return values.Get() != nil }, func() {
			ui.Text(func() string { return label + inputSavedSummary(values.Get()) }).Style(style.FontSize(12)).Role(ui.RoleStatus)
		})
	})
}
func inputSavedSummary(values map[string]string) string {
	var parts []string
	for _, key := range []string{"name", "email", "phone", "country", "address", "query"} {
		if v, ok := values[key]; ok {
			parts = append(parts, key+"="+v)
		}
	}
	return strings.Join(parts, " · ")
}

// ASCII email shape from the WHATWG email-state definition. Browser IDNA and
// constraint bubbles are not supplied by this native example.
var inputEmailPattern = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")

func inputEmailValid(s string) bool { return s == "" || inputEmailPattern.MatchString(s) }
func (p *inputCompositionPreviewState) save(d *inputCompositionDraft, required bool) {
	message := ""
	if required && d.text("name").Get() == "" {
		message = "Name is required."
		d.target("name").Focus()
	} else if !inputEmailValid(strings.Trim(d.text("email").Get(), " \t\r\n\f")) {
		message = "Enter a valid email address."
		d.target("email").Focus()
	}
	signalField(&d.error).Set(message)
	if message != "" {
		signalField(&p.action).Set("Local input validation: " + message)
		return
	}
	saved := make(map[string]string)
	for _, key := range []string{"name", "email", "phone", "address"} {
		saved[key] = d.text(key).Peek()
	}
	saved["country"] = signalField(&d.choice).Peek()
	saved["email"] = strings.Trim(saved["email"], " \t\n\r\f")
	signalField(&d.saved).Set(saved)
	d.submitted++
	signalField(&p.action).Set("Local input action: Submit")
}
func (p *inputCompositionPreviewState) simpleForm(window *mygo.Window, d *inputCompositionDraft) {
	p.field(window, d, inputSourceField{key: "name", label: "Name", placeholder: "Jordan Lee"})
	p.field(window, d, inputSourceField{key: "email", label: "Email", placeholder: "name@example.com", description: "We'll send updates to this address.", kind: "email"})
	ui.Row().Style(style.Gap(12)).Children(func() {
		control.Button(tr("Reset"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
			for _, v := range d.texts {
				v.Set("")
			}
			signalField(&d.saved).Set(nil)
			signalField(&d.error).Set("")
			signalField(&p.action).Set("Local input action: Reset")
		})
		control.Button(tr("Submit"), control.ButtonProps{}).OnClick(func() {
			p.save(d, false)
		})
	})
}
func (p *inputCompositionPreviewState) form(window *mygo.Window, h *desktop.Host, native bool, d *inputCompositionDraft) {
	namePlaceholder := "Evil Rabbit"
	if signalField(&p.recipe).Get() == "create-form" {
		namePlaceholder = "John Doe"
	}
	p.field(window, d, inputSourceField{key: "name", label: "Name", placeholder: namePlaceholder, required: signalField(&p.recipe).Get() == "form"})
	p.field(window, d, inputSourceField{key: "email", label: "Email", placeholder: "john@example.com", description: "We'll never share your email with anyone.", kind: "email"})
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Columns(style.Repeat(2, style.Fr(1))), style.Gap(16)).Children(func() {
		p.field(window, d, inputSourceField{key: "phone", label: "Phone", placeholder: "+1 (555) 123-4567", kind: "tel"})
		control.FieldWith(control.FieldProps{Label: tr("Country")}, func(f *control.FieldScope) {
			f.Label(control.FieldLabelProps{Text: tr("Country")}, nil)
			f.Control(func() ui.Element {
				return p.choose(h, native, "source-input-country", signalField(&d.choice), control.SelectProps{Label: tr("Country"), Options: localizedOptions([]control.Option{{Value: "us", Label: "United States"}, {Value: "uk", Label: "United Kingdom"}, {Value: "ca", Label: "Canada"}})})
			})
		})
	})
	p.field(window, d, inputSourceField{key: "address", label: "Address", placeholder: "123 Main St"})
	ui.Row().Style(style.Gap(12)).Children(func() {
		control.Button(tr("Cancel"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
			signalField(&p.action).Set("Local input action: Cancel")
		})
		control.Button(tr("Submit"), control.ButtonProps{}).OnClick(func() {
			p.save(d, signalField(&p.recipe).Get() == "form")
		})
	})
}
