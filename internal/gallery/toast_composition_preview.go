package gallery

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

type toastCompositionPreviewState struct {
	sourceRecipePicker
	buttons map[string]*ui.Handle
	jobs    []toastSourceJob
	result  string
}

type toastSourceJob struct {
	id       string
	deadline time.Time
	success  ui.Toast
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

func (p *toastCompositionPreviewState) view(c *ui.Context, s *State, base bool) {
	if p.buttons == nil {
		p.buttons = make(map[string]*ui.Handle)
	}
	key, title, configuration := "source-sonner", "Sonner compositions", "Sonner configuration"
	recipes := sonnerCompositionRecipes
	if base {
		key, title, configuration = "source-base-toast", "Toast compositions", "Toast configuration"
		recipes = baseToastCompositionRecipes
	}
	p.sourceRecipePicker.view(c, s.Popovers, s.Config.NativeMenus, key, title, configuration, "", recipes, func(child *ui.Context) {
		p.draw(child, s, base)
	})
}

func (p *toastCompositionPreviewState) trigger(c *ui.Context, s *State, label string, show func()) {
	key := p.recipe + "/" + label
	handle := p.buttons[key]
	if handle == nil {
		handle = &ui.Handle{}
		p.buttons[key] = handle
	}
	if control.Button(c.Key(key), label, control.ButtonProps{Variant: control.Outline}).Bind(handle).Clicked() {
		s.toastReturnFocus = handle
		show()
	}
}

func (p *toastCompositionPreviewState) draw(c *ui.Context, s *State, base bool) {
	opts := toastSourceOptions(base)
	ui.Row(c).Gap(8).FillWidth().Wrap().Justify(ui.Center).Children(func() {
		switch p.recipe {
		case "types":
			for _, entry := range toastSourceTypes {
				p.trigger(c, s, entry.button, func() {
					model := ui.Toast{Type: entry.kind, Title: entry.sonnerText}
					if base {
						model.Title, model.Description = "", entry.baseText
					}
					s.toastPreview.Show(model, opts)
				})
			}
			if !base {
				p.trigger(c, s, "Promise", func() { p.showPromise(c, &s.toastPreview, false) })
			}
		case "position":
			for _, position := range toastSourcePositions {
				p.trigger(c, s, position.label, func() {
					at := opts
					at.Position = position.value
					s.toastPreview.Show(ui.Toast{Title: sonnerToastTitle}, at)
				})
			}
		case "promise", "create-promise":
			p.trigger(c, s, "Create Event", func() { p.showPromise(c, &s.toastPreview, true) })
		case "priority":
			for _, choice := range []struct {
				label    string
				priority overlay.ToastPriority
			}{{"Show polite notification", overlay.ToastPriorityLow}, {"Show urgent alert", overlay.ToastPriorityHigh}} {
				p.trigger(c, s, tr(c, choice.label), func() {
					options := opts
					options.Priority = choice.priority
					s.toastPreview.Show(ui.Toast{Title: tr(c, toastPriorityTitle), Description: tr(c, toastPriorityMessage), Type: "warning"}, options)
				})
			}
		default:
			p.trigger(c, s, "Show Toast", func() { p.showMessage(&s.toastPreview, base) })
		}
	})
	if p.result != "" {
		ui.Text(c, tr(c, p.result)).FontSize(13).Role(ui.RoleStatus)
	}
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
	undo, undoNotification := p.recipe == "demo", false
	if base {
		model.Title = baseToastTitle
		switch p.recipe {
		case "action":
			undo = true
		case "create-action":
			undo, undoNotification = true, true
			model.Description = "You can undo this action."
		default:
			model.Description = baseToastDescription
		}
	} else {
		switch p.recipe {
		case "demo":
			model.Description = "Sunday, December 03, 2023 at 9:00 AM"
		case "usage":
			model.Title += "."
		case "description", "create-description":
			model.Description = sonnerDescriptionText
		}
	}
	p.result = ""
	if undo {
		model.Action = "Undo"
		opts.Action = func(*overlay.ToastActionEvent) {
			if undoNotification {
				queue.Show(ui.Toast{Description: "Event creation undone."}, toastSourceOptions(base))
			} else if !base {
				p.result = "Undo selected"
			}
		}
	}
	queue.Show(model, opts)
}

func (p *toastCompositionPreviewState) showPromise(c *ui.Context, queue *overlay.ToasterState, base bool) {
	loading := ui.Toast{Title: "Loading...", Type: "loading"}
	success := ui.Toast{Title: sonnerToastTitle, Type: "success"}
	if base {
		loading.Title, loading.Description = "", "Creating event…"
		success.Title, success.Description = "", "Event created."
	}
	id := queue.Show(loading, toastSourceOptions(base))
	p.jobs = append(p.jobs, toastSourceJob{id: id, deadline: c.Now().Add(2 * time.Second), success: success})
}

func (p *toastCompositionPreviewState) advance(c *ui.Context, queue *overlay.ToasterState) {
	if len(p.jobs) == 0 {
		return
	}
	live := queue.Toasts()
	pending := p.jobs[:0]
	for _, job := range p.jobs {
		if !slices.ContainsFunc(live, func(toast ui.Toast) bool { return toast.ID == job.id }) {
			continue
		}
		if remaining := job.deadline.Sub(c.Now()); remaining > 0 {
			pending = append(pending, job)
			c.After(remaining)
		} else {
			queue.Update(job.id, job.success)
		}
	}
	clear(p.jobs[len(pending):])
	p.jobs = pending
}
