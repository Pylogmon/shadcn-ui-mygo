package control

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// FieldErrorProps supplies validator messages or custom native error content.
// Empty messages are omitted and exact duplicates keep their first position.
// Content takes precedence over the default text/list. Its accessible Label
// defaults to the joined Errors; provide Label when Content has no Errors.
type FieldErrorProps struct {
	Errors  []string
	Label   string
	Content func()
}

type fieldErrorContent struct {
	messages []string
	label    string
	build    func()
}

func resolveFieldError(p FieldErrorProps) fieldErrorContent {
	content := fieldErrorContent{label: p.Label, build: p.Content}
	seen := make(map[string]bool, len(p.Errors))
	for _, message := range p.Errors {
		if message != "" && !seen[message] {
			seen[message] = true
			content.messages = append(content.messages, message)
		}
	}
	if content.label == "" {
		content.label = strings.Join(content.messages, "\n")
	}
	if content.build != nil && content.label == "" {
		panic("control.FieldError: custom content needs Label or nonempty Errors")
	}
	return content
}

func (p fieldErrorContent) present() bool { return p.build != nil || len(p.messages) != 0 }

// FieldError renders a native alert: one message as text, multiple messages as
// a semantic bulleted list. With no messages/content it returns an invalid
// Element and declares no alert. Callers can use ErrorMessage/DescribedBy to
// associate this independently composed element with their editor.
func FieldError(p FieldErrorProps) ui.Element {
	return renderFieldError(resolveFieldError(p))
}

// FieldErrorFrom renders the current validation or custom error content.
func FieldErrorFrom(p func() FieldErrorProps) ui.Element {
	if p == nil {
		return ui.Element{}
	}
	return renderFieldErrorsFrom(fieldErrorReader(p))
}

func fieldErrorReader(read func() FieldErrorProps) func() fieldErrorContent {
	if read == nil {
		return nil
	}
	return ui.NewMemoFunc(func() fieldErrorContent { return resolveFieldError(read()) }, nil).Get
}

func fieldErrorsOf(p FieldProps) (fieldErrorContent, func() fieldErrorContent) {
	base := FieldErrorProps{Errors: p.Errors, Label: p.ErrorLabel, Content: p.ErrorContent}
	if p.Error != "" {
		base.Errors = append([]string{p.Error}, base.Errors...)
	}
	if source := p.ErrorsSource; source != nil {
		return fieldErrorContent{}, fieldErrorReader(func() FieldErrorProps {
			current := source()
			if len(base.Errors) > 0 {
				current.Errors = append(append([]string(nil), base.Errors...), current.Errors...)
			}
			if current.Content == nil {
				current.Content = base.Content
			}
			if current.Label == "" {
				current.Label = base.Label
			}
			return current
		})
	}
	return resolveFieldError(base), nil
}

func renderFieldErrorsFrom(read func() fieldErrorContent) ui.Element {
	tokens := theme.TokensReader()
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.TextColor(func() s.Color { return tokens().Destructive })).
		Role(ui.RoleAlert).Label(func() string { return read().label }).Hidden(func() bool { return !read().present() }).
		Children(func() {
			ui.Dynamic(func() {
				p := read()
				if !p.present() {
					return
				}
				typography := fieldStyleOf(tokens().Style).message
				if p.build == nil && len(p.messages) == 1 {
					typography.text(p.messages[0]).Style(s.MinWidth(0)).AccessHidden(true)
					return
				}
				typography.apply(ui.Column()).Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() { buildFieldError(p) })
			})
		})
}

func fieldErrorFrom(source func() string) ui.Element {
	tokens := theme.TokensReader()
	return ui.Text(source).Role(ui.RoleAlert).Label(source).Hidden(func() bool { return source() == "" }).
		Style(s.MinWidth(0), s.TextColor(func() s.Color { return tokens().Destructive }))
}

func renderFieldError(p fieldErrorContent) ui.Element {
	if !p.present() {
		return ui.Element{}
	}
	t := theme.TokensOf()
	typography := fieldStyleOf(t.Style).message
	if p.build == nil && len(p.messages) == 1 {
		return typography.text(p.messages[0]).Style(s.MinWidth(0), s.TextColor(t.Destructive)).Role(ui.RoleAlert).Label(p.label)
	}
	return typography.apply(ui.Column()).Style(s.Width(s.Fill), s.MinWidth(0), s.TextColor(t.Destructive)).Role(ui.RoleAlert).Label(p.label).Children(func() {
		buildFieldError(p)
	})
}

func buildFieldError(p fieldErrorContent) {
	if p.build != nil {
		p.build()
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4), s.PaddingStart(16)).Role(ui.RoleList).Label("Validation errors").Children(func() {
		for index, message := range p.messages {
			ui.Row().Key(message).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Start)).Role(ui.RoleListItem).Label(message).PositionInSet(index+1, len(p.messages)).Children(func() {
				ui.Text("•").Style(s.NoShrink(true)).AccessHidden(true)
				ui.Text(message).Style(s.MinWidth(0), s.Grow(1)).AccessHidden(true)
			})
		}
	})
}
