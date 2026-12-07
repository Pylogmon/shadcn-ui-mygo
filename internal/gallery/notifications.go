package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

func (s *State) notificationViewport() {
	overlay.ToasterWith(overlay.ToasterProps{
		State: &s.toastPreview,
		Presentation: func() overlay.ToastPresentation {
			return overlay.ToastPresentation{
				Position: overlay.ToastPosition(signalField(&s.toastPosition).Get()), RichColors: signalField(&s.toastRich).Get(),
				CloseButton: signalField(&s.toastClose).Get(), Expand: signalField(&s.toastExpand).Get(),
			}
		},
		ReturnFocusTarget: func() ui.Element {
			if s.Page == "overlays" && s.toastReturnFocus != nil && s.toastReturnFocus.Valid() {
				return *s.toastReturnFocus
			}
			return s.toastPageReturn
		},
	})
}

func (s *State) notificationsPreview() {
	c := ui.Current()
	uploadID, result := signalField(&s.toastUploadID), signalField(&s.toastResult)
	display.Card(func() {
		s.cardHeader("Notifications", "Stack a few updates, choose a position and try an action.")
		control.RadioGroup(signalField(&s.toastKind), control.RadioGroupProps{Label: tr("Notification type"), Horizontal: true,
			Options: localizedOptions([]control.Option{{Value: "normal", Label: "Normal"}, {Value: "success", Label: "Success"}, {Value: "info", Label: "Info"}, {Value: "warning", Label: "Warning"}, {Value: "error", Label: "Error"}, {Value: "loading", Label: "Loading"}}),
		}).Style(style.Wrap(true))
		control.RadioGroup(signalField(&s.toastPosition), control.RadioGroupProps{Label: tr("Notification position"), Horizontal: true,
			Options: localizedOptions([]control.Option{{Value: string(overlay.ToastTopLeft), Label: "Top left"}, {Value: string(overlay.ToastTopCenter), Label: "Top center"}, {Value: string(overlay.ToastTopRight), Label: "Top right"}, {Value: string(overlay.ToastBottomLeft), Label: "Bottom left"}, {Value: string(overlay.ToastBottomCenter), Label: "Bottom center"}, {Value: string(overlay.ToastBottomRight), Label: "Bottom right"}}),
		}).Style(style.Wrap(true))
		ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
			control.Switch(signalField(&s.toastRich), control.SwitchProps{Label: tr("Rich notification colors"), Size: control.Small})
			control.Switch(signalField(&s.toastClose), control.SwitchProps{Label: tr("Show notification close button"), Size: control.Small})
			control.Switch(signalField(&s.toastExpand), control.SwitchProps{Label: tr("Expand notifications"), Size: control.Small})
		})
		control.Checkbox(signalField(&s.toastKeepOpen), tr("Keep open after action"), control.CheckboxProps{})
		ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
			control.Button(tr("Show notification"), control.ButtonProps{Size: control.Small}).Ref(&s.toastShow).OnClick(func() {
				s.toastReturnFocus = &s.toastShow
				s.toastPreview.Show(ui.Toast{Title: tr(notificationTitle(signalField(&s.toastKind).Get())), Description: tr("Your workspace has a new update."), Type: signalField(&s.toastKind).Get(), Action: "Review"}, overlay.ToastOptions{
					Cancel: "Later", OnCancel: func() { result.Set("Notification postponed") },
					Action: func(event *overlay.ToastActionEvent) {
						result.Set("Notification action selected")
						if signalField(&s.toastKeepOpen).Get() {
							event.PreventDefault()
						}
					},
				})
			})
			control.Button(tr("Stack three updates"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Ref(&s.toastStack).OnClick(func() {
				s.toastReturnFocus = &s.toastStack
				for i := 1; i <= 3; i++ {
					s.toastPreview.Show(ui.Toast{Title: fmt.Sprintf(tr("Workspace update %d"), i), Description: tr("A little progress, one step at a time."), Type: "success"})
				}
			})
			control.Button(tr("Start upload"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Ref(&s.toastStart).OnClick(func() {
				s.toastReturnFocus = &s.toastStart
				uploadID.Set(s.toastPreview.Show(ui.Toast{ID: "gallery-upload", Title: tr("Uploading your file"), Description: tr("You can keep working while this finishes."), Type: "loading"}))
			})
			control.Button(tr("Complete upload"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Disabled(func() bool { return uploadID.Get() == "" }).Ref(&s.toastComplete).OnClick(func() {
				s.toastReturnFocus = &s.toastStart
				if s.toastPreview.Update(uploadID.Peek(), ui.Toast{Title: tr("Upload complete"), Description: tr("Your file is ready to share."), Type: "success"}) {
					result.Set("Upload notification updated")
				}
				uploadID.Set("")
				if s.toastComplete.Focused() {
					s.toastStart.Focus()
				}
			})
			control.Button(tr("Clear preview notifications"), control.ButtonProps{Variant: control.Ghost, Size: control.Small}).OnClick(func() {
				s.toastPreview.Dismiss("")
				c.CloseToast("")
				uploadID.Set("")
			})
		})
		ui.Show(func() bool { return result.Get() != "" }, func() {
			ui.Text(result).Role(ui.RoleStatus).Style(style.FontSize(14))
		})
	})
}

func notificationTitle(kind string) string {
	switch kind {
	case "success":
		return "Workspace saved"
	case "info":
		return "A new update is available"
	case "warning":
		return "Storage is almost full"
	case "error":
		return "Could not save your workspace"
	case "loading":
		return "Syncing your workspace"
	default:
		return "Event created"
	}
}
