package gallery

import (
	"fmt"
	"strconv"
	"time"
	"unicode/utf16"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const sourceInputGroupDescription = "This is a description of the input group."

func (p *inputGroupCompositionPreviewState) createBasic(c *ui.Context) {
	inputGroupSourceField(c, "Default (No Input Group)", "", func() ui.Element {
		return control.Input(c, p.value("plain", ""), control.InputProps{Placeholder: tr(c, "Placeholder")})
	})
	for _, field := range []struct {
		id, label, placeholder string
		disabled, invalid      bool
	}{
		{"group", "Input Group", "Placeholder", false, false},
		{"disabled", "Disabled", "This field is disabled", true, false},
		{"invalid", "Invalid", "This field is invalid", false, true},
	} {
		inputGroupSourceField(c, field.label, "", func() ui.Element {
			return p.input(c, field.id, control.InputProps{Placeholder: field.placeholder, Disabled: field.disabled, Invalid: field.invalid}, control.InputGroupProps{})
		})
	}
}

func inputGroupRecording(c *ui.Context) {
	red, _ := theme.Palette("red", 500)
	icon := ui.Icon(c, outlined.RadioButtonChecked()).Size(16, 16).TextColor(red).AccessHidden(true).IgnoreInput(true)
	if !motion.Reduced(c) {
		icon.Opacity(1 - .5*icon.Loop("input-group-recording", 2*time.Second, ui.Bounce(ui.CubicBezier(.4, 0, .6, 1))))
	}
}

func (p *inputGroupCompositionPreviewState) createAddons(c *ui.Context) {
	for _, field := range []struct {
		id, label, description string
		group                  control.InputGroupProps
	}{
		{"start", "Addon (inline-start)", "", control.InputGroupProps{InlineStart: inputGroupIcons(c, outlined.Search())}},
		{"end", "Addon (inline-end)", "", control.InputGroupProps{InlineEnd: inputGroupIcons(c, outlined.VisibilityOff())}},
		{"both", "Addon (inline-start and inline-end)", "", control.InputGroupProps{InlineStart: inputGroupIcons(c, outlined.Mic()), InlineEnd: func() { inputGroupRecording(c) }}},
		{"header", "Addon (block-start)", "", control.InputGroupProps{BlockStart: func() { ui.Text(c, tr(c, "First Name")) }}},
		{"footer", "Addon (block-end)", "", control.InputGroupProps{BlockEnd: func() { ui.Text(c, tr(c, "20/240 characters")) }}},
		{"multiple", "Multiple Icons", "", control.InputGroupProps{InlineStart: func() { inputGroupRecording(c) }, InlineEnd: func() {
			inputGroupIcons(c, outlined.Star())()
			p.copyButton(c, "multiple", *p.value("multiple", ""))
		}}},
		{"description", "Description", sourceInputGroupDescription, control.InputGroupProps{InlineEnd: inputGroupIcons(c, outlined.Info())}},
		{"label", "Label", "", control.InputGroupProps{InlineStart: func() { control.Label(c, tr(c, "Label")) }}},
	} {
		inputGroupSourceField(c, field.label, field.description, func() ui.Element {
			return p.input(c, field.id, control.InputProps{Label: field.label}, field.group)
		})
	}
	p.input(c, "optional", control.InputProps{Label: "Optional"}, control.InputGroupProps{Suffix: tr(c, "(optional)")})
}

func (p *inputGroupCompositionPreviewState) createButtons(c *ui.Context) {
	control.Label(c, tr(c, "Button"))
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
			props := control.ButtonProps{Variant: example.variant, Label: tr(c, example.label), Icon: example.icon}
			label := tr(c, example.label)
			if example.icon != nil {
				props.Size, label = control.IconExtraSmall, ""
			}
			if control.InputGroupButton(c, label, props).Clicked() {
				p.feedback[p.recipe] = example.label
				if example.label == "Copy" {
					p.copy(c, id, *p.value(id, ""))
				} else if example.label == "Delete" {
					*p.value(id, "") = ""
				}
			}
		}
		group := control.InputGroupProps{InlineStart: addon}
		if i >= 3 {
			group.InlineStart, group.InlineEnd = nil, addon
		}
		p.input(c, id, control.InputProps{Label: example.label}, group)
	}
}

func (p *inputGroupCompositionPreviewState) createPopups(c *ui.Context, h *desktop.Host) {
	inputGroupSourceField(c, "Tooltip", sourceInputGroupDescription, func() ui.Element {
		return p.input(c, "tooltip", control.InputProps{Label: "Tooltip"}, control.InputGroupProps{InlineEnd: func() {
			anchor := inputGroupAddonButton(c, "Info", outlined.Info()).Radius(999)
			build := desktop.Tooltip
			if p.native {
				build = desktop.NativeTooltip
			}
			if err := build(c, h, "source-input-group-tip", anchor, tr(c, "This is content in a tooltip."), desktop.TooltipProps{Group: &p.tips}); err != nil {
				p.popupError = err.Error()
			}
		}})
	})
	inputGroupSourceField(c, "Dropdown", sourceInputGroupDescription, func() ui.Element {
		return p.input(c, "phone", control.InputProps{Label: "Dropdown"}, control.InputGroupProps{InlineStart: func() {
			if selected := p.drop(c, h, &p.areaMenu, "country", "Country code", p.country, outlined.ExpandMore(), "+1", "+44", "+46"); selected != "" {
				p.country = selected
			}
		}})
	})
	inputGroupSourceField(c, "Popover", sourceInputGroupDescription, func() ui.Element { return p.siteInput(c, h, "create-secure") })
	inputGroupSourceField(c, "Button Group", sourceInputGroupDescription, func() ui.Element {
		var editor ui.Element
		control.ButtonGroup(c, func() {
			control.ButtonGroupText(c, "https://")
			editor = p.input(c, "url", control.InputProps{Label: "Button Group"}, control.InputGroupProps{InlineEnd: inputGroupIcons(c, outlined.Info())}).Grow(1)
			control.ButtonGroupText(c, ".com")
		}).FillWidth()
		return editor
	})
}

func (p *inputGroupCompositionPreviewState) createKbd(c *ui.Context, static bool) {
	control.Label(c, tr(c, "Input Group with Kbd"))
	leading := func() { display.Kbd(c, "⌘K") }
	p.input(c, "leading", control.InputProps{Label: "Leading shortcut"}, control.InputGroupProps{InlineStart: leading})
	p.input(c, "trailing", control.InputProps{Label: "Trailing shortcut"}, control.InputGroupProps{InlineEnd: leading})
	p.input(c, "apps", control.InputProps{Placeholder: "Search for Apps..."}, control.InputGroupProps{Suffix: tr(c, "Ask AI"), InlineEnd: func() { display.Kbd(c, "Tab") }})
	p.input(c, "search", control.InputProps{Placeholder: "Type to search..."}, control.InputGroupProps{InlineStart: inputGroupIcons(c, outlined.AutoAwesome()), InlineEnd: func() {
		display.KbdGroup(c, func(child *ui.Context) { display.Kbd(child, "Ctrl"); display.Kbd(child, "C") })
	}})
	inputGroupSourceField(c, "Username", "This username is available.", func() ui.Element {
		p.value("username", "shadcn")
		return p.input(c, "username", control.InputProps{Label: "Username"}, control.InputGroupProps{InlineEnd: func() {
			shade := 500
			if theme.TokensOf(c).Dark {
				shade = 800
			}
			green, _ := theme.Palette("green", shade)
			ui.Box(c).Size(16, 16).Radius(8).Background(green).TextColor(ui.RGB(255, 255, 255)).Center().IgnoreInput(true).AccessHidden(true).Children(func() {
				ui.Icon(c, outlined.Check()).Size(12, 12)
			})
		}})
	})
	for _, disabled := range []bool{false, true} {
		id, suffix := "docs", "12 results"
		if disabled {
			id, suffix = "disabled", "Disabled"
		}
		p.input(c, id, control.InputProps{Placeholder: "Search documentation..."}, control.InputGroupProps{Disabled: disabled, InlineStart: inputGroupIcons(c, outlined.Search()), Suffix: tr(c, suffix)})
	}
	ui.Row(c).FillWidth().Gap(16).Children(func() {
		for _, field := range []struct{ id, label string }{{"first", "First Name"}, {"last", "Last Name"}} {
			ui.Column(c.Key(field.id)).Basis(0).Grow(1).MinWidth(0).Children(func() {
				inputGroupSourceField(c, field.label, "", func() ui.Element {
					return p.input(c, field.id, control.InputProps{Placeholder: field.label}, control.InputGroupProps{InlineEnd: inputGroupIcons(c, outlined.Info())})
				})
			})
		}
	})
	inputGroupSourceField(c, "Loading (data-disabled)", sourceInputGroupDescription, func() ui.Element {
		p.value("loading", "shadcn")
		return p.input(c, "loading", control.InputProps{Disabled: true}, control.InputGroupProps{InlineEnd: p.spinner(c, "", static)})
	})
}

func (p *inputGroupCompositionPreviewState) createCard(c *ui.Context) {
	display.CardWith(c, display.CardProps{}, display.CardSlots{Title: tr(c, "Card with Input Group"), Description: tr(c, "This is a card with an input group."),
		Content: func(child *ui.Context) {
			inputGroupSourceField(child, "Email Address", "", func() ui.Element {
				return p.input(child, "email", control.InputProps{Placeholder: "you@example.com"}, control.InputGroupProps{InlineEnd: inputGroupIcons(child, outlined.Mail())})
			})
			inputGroupSourceField(child, "Website URL", "", func() ui.Element {
				return p.input(child, "site", control.InputProps{Placeholder: "example.com"}, control.InputGroupProps{Prefix: "https://", InlineEnd: inputGroupIcons(child, outlined.OpenInNew())})
			})
			inputGroupSourceField(child, "Feedback & Comments", "", func() ui.Element {
				return p.textarea(child, "feedback", control.TextareaProps{Placeholder: "Share your thoughts...", MaxLength: 500}, control.InputGroupProps{BlockEnd: func() {
					ui.Text(child, trf(child, "%d/500 characters", len(utf16.Encode([]rune(*p.value("feedback", ""))))))
				}}, func(editor ui.Element) { editor.MinHeight(100) })
			})
		}, Footer: func(child *ui.Context) {
			ui.Row(child).FillWidth().Justify(ui.End).Wrap().Gap(8).Children(func() {
				if control.Button(child, tr(child, "Cancel"), control.ButtonProps{Variant: control.Outline}).Clicked() {
					for _, id := range []string{"email", "site", "feedback"} {
						*p.value(id, "") = ""
					}
					delete(p.output, p.recipe)
					p.feedback[p.recipe] = "Draft cleared"
				}
				if control.Button(child, tr(child, "Submit"), control.ButtonProps{}).Clicked() {
					p.feedback[p.recipe] = "Draft submitted in preview"
					p.output[p.recipe] = fmt.Sprintf("%s\n%s\n%s", *p.value("email", ""), *p.value("site", ""), *p.value("feedback", ""))
				}
			})
		},
	})
}

func (p *inputGroupCompositionPreviewState) createTextareas(c *ui.Context) {
	const placeholder = "Enter your text here..."
	inputGroupSourceField(c, "Default Textarea (No Input Group)", "", func() ui.Element {
		return control.Textarea(c, p.value("plain", ""), control.TextareaProps{Placeholder: tr(c, placeholder)})
	})
	for _, field := range []struct {
		id, label         string
		invalid, disabled bool
	}{{"group", "Input Group", false, false}, {"invalid", "Invalid", true, false}, {"disabled", "Disabled", false, true}} {
		inputGroupSourceField(c, field.label, sourceInputGroupDescription, func() ui.Element {
			return p.textarea(c, field.id, control.TextareaProps{Placeholder: placeholder, Invalid: field.invalid, Disabled: field.disabled}, control.InputGroupProps{}, nil)
		})
	}
	inputGroupSourceField(c, "Addon (block-start)", sourceInputGroupDescription, func() ui.Element {
		return p.textarea(c, "prompt", control.TextareaProps{}, control.InputGroupProps{BlockStart: func() {
			ui.Text(c, tr(c, "Ask, Search or Chat...")).Grow(1).MinWidth(0)
			inputGroupIcons(c, outlined.Info())()
		}}, nil)
	})
	inputGroupSourceField(c, "Addon (block-end)", "", func() ui.Element {
		return p.textarea(c, "send", control.TextareaProps{Placeholder: placeholder, MaxLength: 280}, control.InputGroupProps{BlockEnd: func() {
			ui.Text(c, trf(c, "%d/280 characters", len(utf16.Encode([]rune(*p.value("send", "")))))).Grow(1).MinWidth(0)
			if control.InputGroupButton(c, "", control.ButtonProps{Icon: outlined.ArrowUpward(), Label: tr(c, "Send"), Size: control.IconExtraSmall}).Radius(999).Clicked() {
				p.feedback[p.recipe], p.output[p.recipe] = "Draft submitted in preview", *p.value("send", "")
			}
		}}, nil)
	})
	inputGroupSourceField(c, "Addon (Buttons)", "", func() ui.Element {
		return p.textarea(c, "comment", control.TextareaProps{Placeholder: "Share your thoughts..."}, control.InputGroupProps{BlockEnd: func() {
			ui.Box(c).Grow(1)
			if control.InputGroupButton(c, tr(c, "Cancel"), control.ButtonProps{Variant: control.Ghost, Size: control.Small}).Clicked() {
				*p.value("comment", "") = ""
			}
			p.submit(c, "comment", "Post Comment", "Comment posted in preview", nil)
		}}, func(editor ui.Element) { editor.MinHeight(120) })
	})
	inputGroupSourceField(c, "Code Editor", "", func() ui.Element { return p.codeEditor(c, "code", 300, false) })
}
