package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

func (s *State) otpPreview() {
	status := signalField(&s.formStatus)
	complete := tr("Verification code complete")
	control.Field(control.FieldProps{Label: tr("Verification code"), Description: tr("Enter the six-digit code from your authenticator.")}, func() ui.Element {
		return control.InputOTP(signalField(&s.OTP), control.InputOTPProps{Length: 6, Groups: []int{3, 3}, DigitsOnly: true,
			OnChange: func(string) { status.Set("") }, OnComplete: func(string) { status.Set(complete) }}).Element
	})
	ui.Show(func() bool { return status.Get() != "" }, func() {
		ui.Text(status).Role(ui.RoleStatus).Style(style.FontSize(14))
	})
}

func (s *State) choiceVariantsPreview() {
	columns(func() {
		display.Card(func() {
			s.cardHeader("Workspace access", "Select all, or choose individual permissions.")
			read, write := signalField(&s.readAccess), signalField(&s.writeAccess)
			selection := func() ui.CheckState {
				reading, writing := read.Get(), write.Get()
				if reading != writing {
					return ui.CheckMixed
				}
				if reading {
					return ui.CheckOn
				}
				return ui.CheckOff
			}
			state := ui.NewSignal(ui.CheckOff)
			ui.Watch(selection, func(current, _ ui.CheckState) { state.Set(current) })
			control.CheckboxState(state, tr("All permissions"), control.CheckboxProps{Description: tr("Manage reading and editing together."), OnStateChange: func(value ui.CheckState) {
				read.Set(value == ui.CheckOn)
				write.Set(value == ui.CheckOn)
			}})
			ui.Column().Style(style.PaddingStart(24), style.Gap(12)).Children(func() {
				control.Checkbox(signalField(&s.readAccess), tr("Read projects"), control.CheckboxProps{})
				control.Checkbox(signalField(&s.writeAccess), tr("Edit projects"), control.CheckboxProps{})
			})
			display.Separator(false)
			control.Switch(signalField(&s.quietNotifications), control.SwitchProps{Size: control.Small, Label: tr("Quiet notifications"), Description: tr("Send a daily summary instead of individual updates.")})
		})
	}, func() {
		display.Card(func() {
			s.cardHeader("Compose your message", "Choose several formatting options with the keyboard.")
			joined := float32(0)
			control.ToggleGroup(signalField(&s.formatting), control.ToggleGroupProps{Label: tr("Text formatting"), Multiple: true, Outline: true, Spacing: &joined,
				Items: localizedOptions([]control.Option{{Value: "bold", Label: "Bold"}, {Value: "italic", Label: "Italic"}, {Value: "underline", Label: "Underline"}}),
				ItemContent: func(option control.Option, _ func() bool) {
					text := ui.Text(tr(option.Label)).Style(style.FontSize(14))
					if option.Value == "bold" {
						text.Style(style.FontWeight(700))
					} else if option.Value == "italic" {
						text.Style(style.Italic(true))
					} else {
						text.Style(style.Underline(true))
					}
				}})
			control.MultiSelect(signalField(&s.formatting), control.SelectProps{
				Label: tr("Selected formatting"), Placeholder: tr("Choose formatting"),
				Options: localizedOptions([]control.Option{{Value: "bold", Label: "Bold"}, {Value: "italic", Label: "Italic"}, {Value: "underline", Label: "Underline"}}),
				ValuesContent: func(view control.SelectValueView) {
					label := fmt.Sprintf("%d styles selected", len(view.Values))
					if len(view.Values) == 1 {
						label = "1 style selected"
					}
					ui.Text(tr(label)).Style(style.SingleLine(true))
				},
			}).Style(style.MaxWidth(260))
			control.Field(control.FieldProps{Label: tr("Invite code"), Description: tr("Letters, numbers and symbols are welcome. Pasted codes are capitalized.")}, func() ui.Element {
				return control.InputOTP(signalField(&s.inviteCode), control.InputOTPProps{Length: 6, Groups: []int{2, 4}, PasteTransform: strings.ToUpper}).Element
			})
		})
	})
}
