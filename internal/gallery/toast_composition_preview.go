package gallery

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

type toastCompositionPreviewState struct {
	sourceRecipePicker
	buttons map[string]*ui.Element
	jobs    map[string]func()
	result  *ui.Signal[string]
}

var baseToastCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Toast with Undo (docs)"},
	{Value: "usage", Label: "Toast usage (docs)"},
	{Value: "types", Label: "Toast Types (docs)"},
	{Value: "action", Label: "Toast Action (docs)"},
	{Value: "promise", Label: "Toast Promise (docs)"},
	{Value: "create-basic", Label: "Create: Basic Toast"},
	{Value: "create-action", Label: "Create: Toast with Action"},
	{Value: "create-promise", Label: "Create: Toast Promise"},
	{Value: "priority", Label: "Toast announcement priority"},
}

var sonnerCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Sonner with Undo (docs)"},
	{Value: "usage", Label: "Sonner usage (docs)"},
	{Value: "types", Label: "Sonner Types (docs)"},
	{Value: "description", Label: "Sonner Description (docs)"},
	{Value: "position", Label: "Sonner Position (docs)"},
	{Value: "create-basic", Label: "Create: Basic Sonner"},
	{Value: "create-description", Label: "Create: Sonner with Description"},
}

const (
	baseToastTitle        = "Event created"
	baseToastDescription  = "Sunday, December 3 at 9:00 AM"
	sonnerToastTitle      = "Event has been created"
	sonnerDescriptionText = "Monday, January 3rd at 6:00pm"
	toastPriorityTitle    = "Sync paused"
	toastPriorityMessage  = "Your changes are saved on this device."
)

var toastSourceTypes = [...]struct{ button, kind, baseText, sonnerText string }{
	{"Default", "", "Event has been created.", sonnerToastTitle},
	{"Success", "success", "Event has been created.", sonnerToastTitle},
	{"Info", "info", "Arrive 10 minutes before the event.", "Be at the area 10 minutes before the event time"},
	{"Warning", "warning", "The event cannot start before 8:00 AM.", "Event start time cannot be earlier than 8am"},
	{"Error", "error", "The event could not be created.", "Event has not been created"},
}

var toastSourcePositions = [...]struct {
	label string
	value overlay.ToastPosition
}{
	{"Top Left", overlay.ToastTopLeft}, {"Top Center", overlay.ToastTopCenter}, {"Top Right", overlay.ToastTopRight},
	{"Bottom Left", overlay.ToastBottomLeft}, {"Bottom Center", overlay.ToastBottomCenter}, {"Bottom Right", overlay.ToastBottomRight},
}

func (p *toastCompositionPreviewState) view(s *State, base bool) {
	if p.buttons == nil {
		p.buttons = make(map[string]*ui.Element)
	}
	key, title, configuration := "source-sonner", "Sonner compositions", "Sonner configuration"
	recipes := sonnerCompositionRecipes
	if base {
		key, title, configuration = "source-base-toast", "Toast compositions", "Toast configuration"
		recipes = baseToastCompositionRecipes
	}
	p.sourceRecipePicker.view(s.Popovers, s.Config.NativeMenus, key, title, configuration, "", recipes, func() {
		p.draw(s, base)
	})
}

func (p *toastCompositionPreviewState) trigger(s *State, label string, show func()) {

	key := signalField(&p.recipe).Get() + "/" + label
	handle := p.buttons[key]
	if handle == nil {
		handle = &ui.Element{}
		p.buttons[key] = handle
	}
	control.Button(label, control.ButtonProps{Variant: control.Outline}).Key(key).Ref(handle).OnClick(func() {
		s.toastReturnFocus = handle
		show()
	})
}

func (p *toastCompositionPreviewState) draw(s *State, base bool) {
	opts := toastSourceOptions(base)
	ui.Row().Style(style.Gap(8), style.Width(style.Fill), style.Wrap(true), style.Justify(style.Center)).Children(func() {
		switch signalField(&p.recipe).Get() {
		case "types":
			for _, entry := range toastSourceTypes {
				p.trigger(s, entry.button, func() {
					model := ui.Toast{Type: entry.kind, Title: entry.sonnerText}
					if base {
						model.Title, model.Description = "", entry.baseText
					}
					s.toastPreview.Show(model, opts)
				})
			}
			if !base {
				p.trigger(s, "Promise", func() { p.showPromise(&s.toastPreview, false) })
			}
		case "position":
			for _, position := range toastSourcePositions {
				p.trigger(s, position.label, func() {
					at := opts
					at.Position = position.value
					s.toastPreview.Show(ui.Toast{Title: sonnerToastTitle}, at)
				})
			}
		case "promise", "create-promise":
			p.trigger(s, "Create Event", func() { p.showPromise(&s.toastPreview, true) })
		case "priority":
			for _, choice := range []struct {
				label    string
				priority overlay.ToastPriority
			}{{"Show polite notification", overlay.ToastPriorityLow}, {"Show urgent alert", overlay.ToastPriorityHigh}} {
				p.trigger(s, tr(choice.label), func() {
					options := opts
					options.Priority = choice.priority
					s.toastPreview.Show(ui.Toast{Title: tr(toastPriorityTitle), Description: tr(toastPriorityMessage), Type: "warning"}, options)
				})
			}
		default:
			p.trigger(s, "Show Toast", func() { p.showMessage(&s.toastPreview, base) })
		}
	})
	result := signalField(&p.result)
	ui.Show(func() bool { return result.Get() != "" }, func() {
		ui.Text(func() string { return tr(result.Get()) }).Style(style.FontSize(13)).Role(ui.RoleStatus)
	})
}

func toastSourceOptions(base bool) overlay.ToastOptions {
	disabled := false
	opts := overlay.ToastOptions{RichColors: &disabled, Position: overlay.ToastBottomRight}
	if base {
		opts.Layout = overlay.ToastLayoutBase
	} else {
		opts.CloseButton = &disabled
	}
	return opts
}

func (p *toastCompositionPreviewState) showMessage(queue *overlay.ToasterState, base bool) {
	opts := toastSourceOptions(base)
	model := ui.Toast{Title: sonnerToastTitle}
	undo, undoNotification := signalField(&p.recipe).Get() == "demo", false
	if base {
		model.Title = baseToastTitle
		switch signalField(&p.recipe).Get() {
		case "action":
			undo = true
		case "create-action":
			undo, undoNotification = true, true
			model.Description = "You can undo this action."
		default:
			model.Description = baseToastDescription
		}
	} else {
		switch signalField(&p.recipe).Get() {
		case "demo":
			model.Description = "Sunday, December 03, 2023 at 9:00 AM"
		case "usage":
			model.Title += "."
		case "description", "create-description":
			model.Description = sonnerDescriptionText
		}
	}
	signalField(&p.result).Set("")
	if undo {
		model.Action = "Undo"
		opts.Action = func(*overlay.ToastActionEvent) {
			if undoNotification {
				queue.Show(ui.Toast{Description: "Event creation undone."}, toastSourceOptions(base))
			} else if !base {
				signalField(&p.result).Set("Undo selected")
			}
		}
	}
	queue.Show(model, opts)
}

func (p *toastCompositionPreviewState) showPromise(queue *overlay.ToasterState, base bool) {
	c := ui.Current()
	loading := ui.Toast{Title: "Loading...", Type: "loading"}
	success := ui.Toast{Title: sonnerToastTitle, Type: "success"}
	if base {
		loading.Title, loading.Description = "", "Creating event…"
		success.Title, success.Description = "", "Event created."
	}
	if p.jobs == nil {
		p.jobs = make(map[string]func())
	}
	var id string
	loading.OnClose = func() {
		if cancel := p.jobs[id]; cancel != nil {
			cancel()
			delete(p.jobs, id)
		}
	}
	id = queue.Show(loading, toastSourceOptions(base))
	p.jobs[id] = c.After(2*time.Second, func() {
		delete(p.jobs, id)
		queue.Update(id, success)
	})
}
