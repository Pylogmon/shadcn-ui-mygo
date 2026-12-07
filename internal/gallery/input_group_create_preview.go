package gallery

import (
	"fmt"
	"strconv"
	"time"
	"unicode/utf16"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const sourceInputGroupDescription = "This is a description of the input group."

func (p *inputGroupCompositionPreviewState) createBasic() {
	inputGroupSourceField("Default (No Input Group)", "", func() ui.Element {
		return control.Input(p.value("plain", ""), control.InputProps{Placeholder: tr("Placeholder")})
	})
	for _, field := range []struct {
		id, label, placeholder string
		disabled, invalid      bool
	}{
		{"group", "Input Group", "Placeholder", false, false},
		{"disabled", "Disabled", "This field is disabled", true, false},
		{"invalid", "Invalid", "This field is invalid", false, true},
	} {
		inputGroupSourceField(field.label, "", func() ui.Element {
			return p.input(field.id, control.InputProps{Placeholder: field.placeholder, Disabled: field.disabled, Invalid: field.invalid}, control.InputGroupProps{})
		})
	}
}

func inputGroupRecording() {
	red, _ := theme.Palette("red", 500)
	icon := ui.Icon(outlined.RadioButtonChecked()).Style(s.Width(16), s.Height(16), s.TextColor(red)).AccessHidden(true).IgnoreInput(true)
	phase := indicator.Phase(2*time.Second, ui.Bounce(ui.CubicBezier(.4, 0, .6, 1)), motion.ReducedSource())
	icon.Style(s.Opacity(func() float32 { return 1 - .5*phase.Get() }))
}

func (p *inputGroupCompositionPreviewState) createAddons() {
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for _, field := range []struct {
		id, label, description string
		group                  control.InputGroupProps
	}{
		{"start", "Addon (inline-start)", "", control.InputGroupProps{InlineStart: inputGroupIcons(outlined.Search())}},
		{"end", "Addon (inline-end)", "", control.InputGroupProps{InlineEnd: inputGroupIcons(outlined.VisibilityOff())}},
		{"both", "Addon (inline-start and inline-end)", "", control.InputGroupProps{InlineStart: inputGroupIcons(outlined.Mic()), InlineEnd: func() { inputGroupRecording() }}},
		{"header", "Addon (block-start)", "", control.InputGroupProps{BlockStart: func() { ui.Text(tr("First Name")) }}},
		{"footer", "Addon (block-end)", "", control.InputGroupProps{BlockEnd: func() { ui.Text(tr("20/240 characters")) }}},
		{"multiple", "Multiple Icons", "", control.InputGroupProps{InlineStart: func() { inputGroupRecording() }, InlineEnd: func() {
			inputGroupIcons(outlined.Star())()
			p.copyButton("multiple", p.value("multiple", "").Get)
		}}},
		{"description", "Description", sourceInputGroupDescription, control.InputGroupProps{InlineEnd: inputGroupIcons(outlined.Info())}},
		{"label", "Label", "", control.InputGroupProps{InlineStart: func() { control.Label(tr("Label")) }}},
	} {
		inputGroupSourceField(field.label, field.description, func() ui.Element {
			return p.input(field.id, control.InputProps{Label: field.label}, field.group)
		})
	}
	p.input("optional", control.InputProps{Label: "Optional"}, control.InputGroupProps{Suffix: tr("(optional)")})
}

func (p *inputGroupCompositionPreviewState) createButtons() {
	control.Label(tr("Button"))
	for i, example := range []struct {
		label   string
		variant control.Variant
		icon    *ui.SVG
	}{
		{"Default", control.Ghost, nil}, {"Outline", control.Outline, nil}, {"Secondary", control.Secondary, nil},
		{"Button", control.Secondary, nil}, {"Copy", control.Ghost, outlined.ContentCopy()}, {"Delete", control.Secondary, outlined.Delete()},
	} {
		id := "button-" + strconv.Itoa(i)
		addon := func() {
			props := control.ButtonProps{Variant: example.variant, Label: tr(example.label), Icon: example.icon}
			label := tr(example.label)
			if example.icon != nil {
				props.Size, label = control.IconExtraSmall, ""
			}
			control.InputGroupButton(label, props).OnClick(func() {
				p.feedback(p.recipe.Peek(), example.label)
				if example.label == "Copy" {
					p.copy(id, p.value(id, "").Get())
				} else if example.label == "Delete" {
					p.value(id, "").Set("")
				}
			})
		}
		group := control.InputGroupProps{InlineStart: addon}
		if i >= 3 {
			group.InlineStart, group.InlineEnd = nil, addon
		}
		p.input(id, control.InputProps{Label: example.label}, group)
	}
}

func (p *inputGroupCompositionPreviewState) createPopups(h *desktop.Host) {
	inputGroupSourceField("Tooltip", sourceInputGroupDescription, func() ui.Element {
		return p.input("tooltip", control.InputProps{Label: "Tooltip"}, control.InputGroupProps{InlineEnd: func() {
			anchor := inputGroupAddonButton("Info", outlined.Info()).Style(s.Radius(999))
			build := desktop.Tooltip
			if p.native {
				build = desktop.NativeTooltip
			}
			if err := build(h, "source-input-group-tip", anchor, tr("This is content in a tooltip."), desktop.TooltipProps{Group: &p.tips}); err != nil {
				p.popupError = err.Error()
			}
		}})
	})
	inputGroupSourceField("Dropdown", sourceInputGroupDescription, func() ui.Element {
		return p.input("phone", control.InputProps{Label: "Dropdown"}, control.InputGroupProps{InlineStart: func() {
			p.drop(h, &p.areaMenu, "country", "Country code", p.country.Get, outlined.ExpandMore(), p.country.Set, "+1", "+44", "+46")
		}})
	})
	inputGroupSourceField("Popover", sourceInputGroupDescription, func() ui.Element { return p.siteInput(h, "create-secure") })
	inputGroupSourceField("Button Group", sourceInputGroupDescription, func() ui.Element {
		var editor ui.Element
		control.ButtonGroup(func() {
			control.ButtonGroupText("https://")
			editor = p.input("url", control.InputProps{Label: "Button Group"}, control.InputGroupProps{InlineEnd: inputGroupIcons(outlined.Info())}).Style(s.Grow(1))
			control.ButtonGroupText(".com")
		}).Style(s.Width(s.Fill))
		return editor
	})
}

func (p *inputGroupCompositionPreviewState) createKbd(static func() bool) {
	control.Label(tr("Input Group with Kbd"))
	leading := func() { display.Kbd("⌘K") }
	p.input("leading", control.InputProps{Label: "Leading shortcut"}, control.InputGroupProps{InlineStart: leading})
	p.input("trailing", control.InputProps{Label: "Trailing shortcut"}, control.InputGroupProps{InlineEnd: leading})
	p.input("apps", control.InputProps{Placeholder: "Search for Apps..."}, control.InputGroupProps{Suffix: tr("Ask AI"), InlineEnd: func() { display.Kbd("Tab") }})
	p.input("search", control.InputProps{Placeholder: "Type to search..."}, control.InputGroupProps{InlineStart: inputGroupIcons(outlined.AutoAwesome()), InlineEnd: func() {
		display.KbdGroup(func() { display.Kbd("Ctrl"); display.Kbd("C") })
	}})
	inputGroupSourceField("Username", "This username is available.", func() ui.Element {
		p.value("username", "shadcn")
		return p.input("username", control.InputProps{Label: "Username"}, control.InputGroupProps{InlineEnd: func() {
			shade := 500
			if theme.TokensOf().Dark {
				shade = 800
			}
			green, _ := theme.Palette("green", shade)
			ui.Box().Style(s.Width(16), s.Height(16), s.Radius(8), s.Background(green), s.TextColor(s.RGB(255, 255, 255)), s.Align(s.Center), s.Justify(s.Center)).IgnoreInput(true).AccessHidden(true).Children(func() {
				ui.Icon(outlined.Check()).Style(s.Width(12), s.Height(12))
			})
		}})
	})
	for _, disabled := range []bool{false, true} {
		id, suffix := "docs", "12 results"
		if disabled {
			id, suffix = "disabled", "Disabled"
		}
		p.input(id, control.InputProps{Placeholder: "Search documentation..."}, control.InputGroupProps{Disabled: disabled, InlineStart: inputGroupIcons(outlined.Search()), Suffix: tr(suffix)})
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		for _, field := range []struct{ id, label string }{{"first", "First Name"}, {"last", "Last Name"}} {
			ui.Column().Key(field.id).Style(s.Basis(0), s.Grow(1), s.MinWidth(0)).Children(func() {
				inputGroupSourceField(field.label, "", func() ui.Element {
					return p.input(field.id, control.InputProps{Placeholder: field.label}, control.InputGroupProps{InlineEnd: inputGroupIcons(outlined.Info())})
				})
			})
		}
	})
	inputGroupSourceField("Loading (data-disabled)", sourceInputGroupDescription, func() ui.Element {
		p.value("loading", "shadcn")
		return p.input("loading", control.InputProps{Disabled: true}, control.InputGroupProps{InlineEnd: p.spinner("", static)})
	})
}

func (p *inputGroupCompositionPreviewState) createCard() {
	display.CardWith(display.CardProps{}, display.CardSlots{Title: tr("Card with Input Group"), Description: tr("This is a card with an input group."),
		Content: func() {
			inputGroupSourceField("Email Address", "", func() ui.Element {
				return p.input("email", control.InputProps{Placeholder: "you@example.com"}, control.InputGroupProps{InlineEnd: inputGroupIcons(outlined.Mail())})
			})
			inputGroupSourceField("Website URL", "", func() ui.Element {
				return p.input("site", control.InputProps{Placeholder: "example.com"}, control.InputGroupProps{Prefix: "https://", InlineEnd: inputGroupIcons(outlined.OpenInNew())})
			})
			inputGroupSourceField("Feedback & Comments", "", func() ui.Element {
				return p.textarea("feedback", control.TextareaProps{Placeholder: "Share your thoughts...", MaxLength: 500}, control.InputGroupProps{BlockEnd: func() {
					value, format := p.value("feedback", ""), tr("%d/500 characters")
					ui.Text(func() string { return fmt.Sprintf(format, len(utf16.Encode([]rune(value.Get())))) })
				}}, func(editor ui.Element) { editor.Style(s.MinHeight(100)) })
			})
		}, Footer: func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Wrap(true), s.Gap(8)).Children(func() {
				control.Button(tr("Cancel"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
					for _, id := range []string{"email", "site", "feedback"} {
						p.value(id, "").Set("")
					}
					p.result(p.recipe.Peek()).Set(inputGroupResult{feedback: "Draft cleared"})
				})
				control.Button(tr("Submit"), control.ButtonProps{}).OnClick(func() {
					p.submitted("Draft submitted in preview", fmt.Sprintf("%s\n%s\n%s", p.value("email", "").Get(), p.value("site", "").Get(), p.value("feedback", "").Get()))
				})
			})
		},
	})
}

func (p *inputGroupCompositionPreviewState) createTextareas() {
	const placeholder = "Enter your text here..."
	inputGroupSourceField("Default Textarea (No Input Group)", "", func() ui.Element {
		return control.Textarea(p.value("plain", ""), control.TextareaProps{Placeholder: tr(placeholder)})
	})
	for _, field := range []struct {
		id, label         string
		invalid, disabled bool
	}{{"group", "Input Group", false, false}, {"invalid", "Invalid", true, false}, {"disabled", "Disabled", false, true}} {
		inputGroupSourceField(field.label, sourceInputGroupDescription, func() ui.Element {
			return p.textarea(field.id, control.TextareaProps{Placeholder: placeholder, Invalid: field.invalid, Disabled: field.disabled}, control.InputGroupProps{}, nil)
		})
	}
	inputGroupSourceField("Addon (block-start)", sourceInputGroupDescription, func() ui.Element {
		return p.textarea("prompt", control.TextareaProps{}, control.InputGroupProps{BlockStart: func() {
			ui.Text(tr("Ask, Search or Chat...")).Style(s.Grow(1), s.MinWidth(0))
			inputGroupIcons(outlined.Info())()
		}}, nil)
	})
	inputGroupSourceField("Addon (block-end)", "", func() ui.Element {
		return p.textarea("send", control.TextareaProps{Placeholder: placeholder, MaxLength: 280}, control.InputGroupProps{BlockEnd: func() {
			value, format := p.value("send", ""), tr("%d/280 characters")
			ui.Text(func() string { return fmt.Sprintf(format, len(utf16.Encode([]rune(value.Get())))) }).Style(s.Grow(1), s.MinWidth(0))
			control.InputGroupButton("", control.ButtonProps{Icon: outlined.ArrowUpward(), Label: tr("Send"), Size: control.IconExtraSmall}).Style(s.Radius(999)).OnClick(func() {
				p.submitted("Draft submitted in preview", value.Get())
			})
		}}, nil)
	})
	inputGroupSourceField("Addon (Buttons)", "", func() ui.Element {
		return p.textarea("comment", control.TextareaProps{Placeholder: "Share your thoughts..."}, control.InputGroupProps{BlockEnd: func() {
			ui.Box().Style(s.Grow(1))
			control.InputGroupButton(tr("Cancel"), control.ButtonProps{Variant: control.Ghost, Size: control.Small}).OnClick(func() {
				p.value("comment", "").Set("")
			})
			p.submit("comment", "Post Comment", "Comment posted in preview", nil)
		}}, func(editor ui.Element) { editor.Style(s.MinHeight(120)) })
	})
	inputGroupSourceField("Code Editor", "", func() ui.Element { return p.codeEditor("code", 300, false) })
}
