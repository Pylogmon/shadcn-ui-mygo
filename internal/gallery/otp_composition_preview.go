package gallery

import (
	"regexp"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type otpCompositionPreviewState struct {
	sourceRecipePicker
	action    *ui.Signal[string]
	drafts    map[string]*ui.Signal[string]
	changes   map[string]int
	submitted map[string]string
	actions   map[string]int
}

var otpCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Six populated slots"},
	{Value: "pattern", Label: "Digits Only"},
	{Value: "separator", Label: "Three pairs"},
	{Value: "disabled", Label: "Disabled populated code"},
	{Value: "controlled", Label: "Controlled value"},
	{Value: "invalid", Label: "Invalid three pairs"},
	{Value: "four", Label: "Four digits"},
	{Value: "alphanumeric", Label: "Alphanumeric code"},
	{Value: "form", Label: "Verify your login (docs)"},
	{Value: "rtl", Label: "Translated verification code"},
	{Value: "create-form", Label: "Create: Verify your login"},
	{Value: "create-simple", Label: "Create: Simple"},
	{Value: "create-pattern", Label: "Create: Digits Only"},
	{Value: "create-separator", Label: "Create: With Separator"},
	{Value: "create-alphanumeric", Label: "Create: Alphanumeric"},
	{Value: "create-disabled", Label: "Create: Disabled"},
	{Value: "create-four", Label: "Create: 4 Digits"},
	{Value: "create-invalid", Label: "Create: Invalid State"},
}

// These are the anchored ASCII patterns exported by input-otp; the native
// legacy Alphanumeric preset also accepts Unicode letters and is not used.
var otpSourceDigits = regexp.MustCompile(`^[0-9]+$`)
var otpSourceAlphanumeric = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

func (p *otpCompositionPreviewState) draft() *ui.Signal[string] {
	recipe := p.recipe.Peek()
	if value := p.drafts[recipe]; value != nil {
		return value
	}
	value := ""
	switch recipe {
	case "demo", "disabled", "rtl", "create-separator", "create-disabled":
		value = "123456"
	case "invalid", "create-invalid":
		value = "000000"
	}
	signal := ui.NewSignal(value)
	p.drafts[recipe] = signal
	return signal
}

func (p *otpCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.action == nil {
		p.action = ui.NewSignal("")
		p.drafts = make(map[string]*ui.Signal[string])
		p.changes = make(map[string]int)
		p.submitted = make(map[string]string)
		p.actions = make(map[string]int)
	}
	const title = "Input OTP compositions"
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr(title)}, display.CardSlots{
		Title: tr(title), Description: tr("Source code slots, native selection, controlled values and local verification drafts."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "source-otp", "Input OTP configuration", "Input OTP language", otpCompositionRecipes, p.draw)
			recipeStatus(p.action.Get, ui.RoleStatus, s.FontSize(13))
		},
	})
}

func otpSourceLabel(language string) string {
	switch language {
	case "ar":
		return "رمز التحقق"
	case "he":
		return "קוד אימות"
	default:
		return "Verification code"
	}
}

func (p *otpCompositionPreviewState) editor(label string, props control.InputOTPProps) ui.Element {
	recipe := p.recipe.Peek()
	props.Label = label
	props.OnChange = func(string) { p.changes[recipe]++ }
	return control.InputOTP(p.draft(), props).Element
}

func (p *otpCompositionPreviewState) draw() {
	recipe := p.recipe.Peek()
	if recipe == "form" || recipe == "create-form" {
		p.form()
		return
	}
	props := control.InputOTPProps{Length: 6}
	label, description, field := "One-time code", "", false
	switch recipe {
	case "pattern", "create-pattern":
		label, field, props.Pattern = "Digits Only", true, otpSourceDigits
	case "separator", "invalid", "create-separator", "create-invalid":
		props.Groups = []int{2, 2, 2}
		if recipe == "invalid" || recipe == "create-invalid" {
			props.Invalid = true
		}
		if recipe == "create-separator" {
			label, field = "With Separator", true
		} else if recipe == "create-invalid" {
			label, description, field = "Invalid State", "Example showing the invalid error state.", true
		}
	case "alphanumeric", "create-alphanumeric":
		props.Groups, props.Pattern = []int{3, 3}, otpSourceAlphanumeric
		props.Traits = &control.TextInputTraits{Autofill: ui.AutofillOneTimeCode, Capitalize: ui.CapitalizeNone}
		if recipe == "create-alphanumeric" {
			label, description, field = "Alphanumeric", "Accepts both letters and numbers.", true
		}
	case "disabled", "create-disabled":
		props.Groups, props.Disabled = []int{3, 3}, true
		if recipe == "create-disabled" {
			label, field = "Disabled", true
		}
	case "four", "create-four":
		props.Length, props.Pattern = 4, otpSourceDigits
		if recipe == "create-four" {
			label, description, field = "4 Digits", "Common pattern for PIN codes.", true
		}
	case "rtl":
		label, field = otpSourceLabel(p.language.Peek()), true
	case "create-simple":
		label, field, props.Groups = "Simple", true, []int{3, 3}
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(320), s.Gap(8), s.Align(s.Center)).Children(func() {
		if field {
			fieldProps := control.FieldProps{}
			if recipe == "create-invalid" {
				fieldProps.Error = "Invalid code. Please try again."
			}
			fieldRoot := control.FieldWith(fieldProps, func(f *control.FieldScope) {
				// Source invalid state belongs to slots/error, not the Field label.
				f.Label(control.FieldLabelProps{Text: tr(label)}, nil).Style(s.TextColor(theme.TokensOf().Foreground))
				if description != "" {
					f.Description(tr(description))
				}
				f.Control(func() ui.Element { return p.editor(label, props) })
			})
			if recipe == "pattern" {
				fieldRoot.Style(s.MaxWidth(216))
			}
		} else {
			p.editor(label, props)
		}
		if recipe == "controlled" {
			draft, window := p.draft(), ui.Current()
			ui.Text(func() string {
				if value := draft.Get(); value != "" {
					return messages.Format(window.Locale(), "You entered: "+value, nil)
				}
				return messages.Format(window.Locale(), "Enter your one-time password.", nil)
			}).Style(s.FontSize(14), s.TextAlign(s.Center))
		}
	})
}

func (p *otpCompositionPreviewState) intent(action string) {
	p.actions[action]++
	p.action.Set("Local OTP action: " + action)
}

func otpSourceLink(text string) ui.Element {
	link := ui.Link(tr(text), "").OnKey(otpSourceLinkKey).Style(s.Underline(true), s.UnderlineOffset(4), s.TextColor(theme.TokensOf().MutedForeground))
	link.Style(s.Hover(s.TextColor(theme.TokensOf().Primary)))
	return link
}

func otpSourceLinkKey(key ui.KeyEvent) bool {
	// The source uses HTML links, which activate on Enter and leave Space
	// to the page. Rich text sends its key events to the paragraph.
	return key.Key == ui.KeySpace && key.Mods == 0
}

func (p *otpCompositionPreviewState) form() {
	recipe, draft := p.recipe.Peek(), p.draft()
	owner := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(448))
	router := ui.NewRouter("/otp-examples")
	owner.Children(func() {
		router.View(func(_ *ui.Route) {
			display.CardWith(display.CardProps{}, display.CardSlots{
				Title: tr("Verify your login"),
				Header: func() {
					display.CardTitle(tr("Verify your login"))
					ui.RichText(func() {
						ui.Text(tr("Enter the verification code we sent to your email address: "))
						ui.Text("m@example.com").Style(s.FontWeight(500))
						ui.Text(".")
					}).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
				},
				Content: func() {
					control.FieldWith(control.FieldProps{Required: true}, func(f *control.FieldScope) {
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
							f.Label(control.FieldLabelProps{Label: tr("Verification code")}, func() { ui.Text(tr("Verification code")) }).Style(s.Grow(1), s.MinWidth(0))
							control.Button(tr("Resend Code"), control.ButtonProps{Variant: control.Outline, Size: control.ExtraSmall, Icon: outlined.Refresh()}).Style(s.NoShrink(true)).OnClick(func() {
								p.intent("Resend Code")
							})
						})
						f.Control(func() ui.Element {
							var input ui.Element
							ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleRegion).Label(tr("Verification code slots")).Children(func() {
								gap := float32(8)
								props := control.InputOTPProps{Length: 6, Groups: []int{3, 3}, SlotWidth: 48, SlotHeight: 64, Gap: &gap, SlotContent: func(slot control.InputOTPSlotProps) {
									control.InputOTPSlot(slot).Style(s.FontSize(20))
								}}
								if recipe == "form" {
									props.SlotWidth, props.SlotHeight, gap = 44, 48, 16
								}
								input = p.editor("Verification code", props)
							})
							return input
						})
						f.DescriptionWith("I no longer have access to this email address.", func() {
							otpSourceLink("I no longer have access to this email address.").OnClick(func() {
								p.intent("I no longer have access to this email address.")
							})
						})
					})
				},
				Footer: func() {
					gap := float32(8)
					if recipe == "form" {
						gap = 12
					}
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap)).Children(func() {
						control.Button(tr("Verify"), control.ButtonProps{}).Style(s.Width(s.Fill)).OnClick(func() {
							p.submitted[recipe] = draft.Peek()
							p.intent("Verify")
						})
						ui.RichText(func() {
							ui.Text(tr("Having trouble signing in? "))
							otpSourceLink("Contact support").OnClick(func() {
								p.intent("Contact support")
							})
						}).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground)).OnKey(otpSourceLinkKey)
					})
				},
			})
		}).Style(s.Width(s.Fill), s.MinWidth(0))
	})
}
