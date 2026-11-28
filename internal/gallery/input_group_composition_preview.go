package gallery

import (
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type inputGroupCompositionPreviewState struct {
	sourceRecipePicker
	values                         map[string]*string
	feedback, output               map[string]string
	copyRevision                   uint64
	copiedKey, copiedText          string
	favorites                      map[string]bool
	secure                         map[string]*bool
	fileMenu, searchMenu, areaMenu controlCompoundMenu
	searchTarget, country          string
	code                           ui.Handle
	tips                           desktop.TooltipGroup
}

var inputGroupCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Input Group demo (docs)"},
	{Value: "usage", Label: "Input Group usage (docs)"},
	{Value: "inline-start", Label: "Inline Start Addon (docs)"},
	{Value: "inline-end", Label: "Inline End Addon (docs)"},
	{Value: "block-start", Label: "Block Start Addon (docs)"},
	{Value: "block-end", Label: "Block End Addon (docs)"},
	{Value: "icon", Label: "Input Group with Icons (docs)"},
	{Value: "text", Label: "Input Group with Text (docs)"},
	{Value: "button", Label: "Input Group with Buttons (docs)"},
	{Value: "kbd", Label: "Input Group with Shortcut (docs)"},
	{Value: "dropdown", Label: "Input Group with Dropdown (docs)"},
	{Value: "spinner", Label: "Input Group with Spinner (docs)"},
	{Value: "textarea", Label: "Input Group with Textarea (docs)"},
	{Value: "custom", Label: "Autoresizing Custom Input (docs)"},
	{Value: "rtl", Label: "Translated Input Group"},
	{Value: "create-basic", Label: "Create: Basic Input Group"},
	{Value: "create-addons", Label: "Create: Input Group with Addons"},
	{Value: "create-buttons", Label: "Create: Input Group with Buttons"},
	{Value: "create-popups", Label: "Create: Input Group with Tooltip, Dropdown and Popover"},
	{Value: "create-kbd", Label: "Create: Input Group with Kbd"},
	{Value: "create-card", Label: "Create: Input Group in Card"},
	{Value: "create-textarea", Label: "Create: Input Group Textarea"},
}

func (p *inputGroupCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native, static bool) {
	if p.values == nil {
		p.values, p.feedback, p.output = map[string]*string{}, map[string]string{}, map[string]string{}
		p.favorites, p.secure = map[string]bool{}, map[string]*bool{}
		p.country = "+1"
	}
	if native != p.native {
		p.fileMenu, p.searchMenu, p.areaMenu = controlCompoundMenu{}, controlCompoundMenu{}, controlCompoundMenu{}
		for _, open := range p.secure {
			*open = false
		}
		if h != nil {
			for _, key := range []string{"file", "search", "country", "button-secure", "create-secure"} {
				h.Close("source-input-group-" + key)
			}
		}
	}
	p.sourceRecipePicker.view(c, h, native, "source-input-group", "Input Group compositions", "Input Group configuration",
		"Input Group language", inputGroupCompositionRecipes, func(child *ui.Context) {
			stack := ui.Column(child).FillWidth().MinWidth(0).MaxWidth(384).AlignSelf(ui.Center).Gap(16)
			if p.recipe == "textarea" {
				stack.MaxWidth(448)
			}
			stack.Children(func() { p.draw(child, h, static) })
			if text := p.feedback[p.recipe]; text != "" {
				ui.Text(child, tr(child, text)).FontSize(13).Role(ui.RoleStatus)
			}
			if text, ok := p.output[p.recipe]; ok {
				ui.Text(child, text).MinWidth(0).Font("monospace").Label(tr(child, "Submitted preview"))
			}
		})
}

func (p *inputGroupCompositionPreviewState) value(id, initial string) *string {
	key := p.recipe + "/" + id
	if value := p.values[key]; value != nil {
		return value
	}
	p.values[key] = &initial
	return &initial
}

func (p *inputGroupCompositionPreviewState) input(c *ui.Context, id string, input control.InputProps, group control.InputGroupProps) ui.Element {
	if input.Label == "" {
		input.Label = input.Placeholder
	}
	input.Placeholder, input.Label = tr(c, input.Placeholder), tr(c, input.Label)
	value := p.value(id, "")
	return control.InputGroup(c.Key(id), group, func() ui.Element { return control.Input(c, value, input) })
}

func (p *inputGroupCompositionPreviewState) textarea(c *ui.Context, id string, editor control.TextareaProps, group control.InputGroupProps, style func(ui.Element)) ui.Element {
	if editor.Label == "" {
		editor.Label = editor.Placeholder
	}
	editor.Placeholder, editor.Label = tr(c, editor.Placeholder), tr(c, editor.Label)
	value := p.value(id, "")
	return control.InputGroup(c.Key(id), group, func() ui.Element {
		element := control.Textarea(c, value, editor)
		if style != nil {
			style(element)
		}
		return element
	})
}

func inputGroupIcons(c *ui.Context, icons ...*ui.SVG) func() {
	return func() {
		for index, icon := range icons {
			ui.Icon(c.Key(index), icon).Size(16, 16).IgnoreInput(true).AccessHidden(true)
		}
	}
}

func inputGroupAddonButton(c *ui.Context, label string, icon *ui.SVG) ui.Element {
	return control.InputGroupButton(c, "", control.ButtonProps{Label: tr(c, label), Icon: icon, Variant: control.Ghost, Size: control.IconExtraSmall})
}

func inputGroupSourceField(c *ui.Context, label, description string, editor func() ui.Element) {
	control.Field(c, control.FieldProps{Label: tr(c, label), Description: tr(c, description)}, editor)
}

func (p *inputGroupCompositionPreviewState) spinner(c *ui.Context, label string, static bool) func() {
	return func() {
		if label != "" {
			ui.Text(c, tr(c, label))
		}
		display.Spinner(c, display.SpinnerProps{Static: static, Decorative: true}).IgnoreInput(true)
	}
}

func (p *inputGroupCompositionPreviewState) draw(c *ui.Context, h *desktop.Host, static bool) {
	switch p.recipe {
	case "usage", "demo", "kbd":
		group := control.InputGroupProps{InlineStart: inputGroupIcons(c, outlined.Search())}
		if p.recipe == "demo" {
			group.Suffix = tr(c, "12 results")
		} else if p.recipe == "kbd" {
			group.InlineEnd = func() { display.Kbd(c, "⌘K") }
		}
		p.input(c, "search", control.InputProps{Placeholder: "Search..."}, group)
	case "inline-start", "inline-end":
		placeholder, description := "Search...", "Icon positioned at the start."
		group := control.InputGroupProps{InlineStart: inputGroupIcons(c, outlined.Search())}
		password := p.recipe == "inline-end"
		if password {
			placeholder, description = "Enter password", "Icon positioned at the end."
			group.InlineStart, group.InlineEnd = nil, inputGroupIcons(c, outlined.VisibilityOff())
		}
		inputGroupSourceField(c, "Input", description, func() ui.Element {
			return p.input(c, "inline", control.InputProps{Placeholder: placeholder, Password: password}, group)
		})
	case "block-start", "block-end":
		p.blocks(c)
	case "icon":
		p.input(c, "search", control.InputProps{Placeholder: "Search..."}, control.InputGroupProps{InlineStart: inputGroupIcons(c, outlined.Search())})
		p.input(c, "email", control.InputProps{Placeholder: "Enter your email"}, control.InputGroupProps{InlineStart: inputGroupIcons(c, outlined.Mail())})
		p.input(c, "card", control.InputProps{Placeholder: "Card number"}, control.InputGroupProps{InlineStart: inputGroupIcons(c, outlined.CreditCard()), InlineEnd: inputGroupIcons(c, outlined.Check())})
		p.input(c, "card-actions", control.InputProps{Placeholder: "Card number"}, control.InputGroupProps{InlineEnd: inputGroupIcons(c, outlined.Star(), outlined.Info())})
	case "text":
		p.input(c, "amount", control.InputProps{Placeholder: "0.00"}, control.InputGroupProps{Prefix: "$", Suffix: "USD"})
		p.input(c, "domain", control.InputProps{Placeholder: "example.com"}, control.InputGroupProps{Prefix: "https://", Suffix: ".com"})
		p.input(c, "username", control.InputProps{Placeholder: "Enter your username"}, control.InputGroupProps{Suffix: "@company.com"})
		p.textarea(c, "message", control.TextareaProps{Placeholder: "Enter your message", MaxLength: 120}, control.InputGroupProps{BlockEnd: func() {
			remaining := 120 - len(utf16.Encode([]rune(*p.value("message", ""))))
			ui.Text(c, trf(c, "%d characters left", remaining)).FontSize(12)
		}}, nil)
	case "button":
		p.buttons(c, h)
	case "dropdown":
		p.dropdowns(c, h)
	case "spinner":
		p.input(c, "searching", control.InputProps{Placeholder: "Searching..."}, control.InputGroupProps{InlineEnd: p.spinner(c, "", static)})
		p.input(c, "processing", control.InputProps{Placeholder: "Processing..."}, control.InputGroupProps{InlineStart: p.spinner(c, "", static)})
		p.input(c, "saving", control.InputProps{Placeholder: "Saving changes..."}, control.InputGroupProps{InlineEnd: p.spinner(c, "Saving...", static)})
		p.input(c, "refreshing", control.InputProps{Placeholder: "Refreshing data..."}, control.InputGroupProps{InlineStart: p.spinner(c, "", static), Suffix: tr(c, "Please wait...")})
	case "textarea":
		p.codeEditor(c, "code", 200, true)
	case "custom":
		p.textarea(c, "custom", control.TextareaProps{Placeholder: "Autoresize textarea..."}, control.InputGroupProps{BlockEnd: func() {
			ui.Box(c).Grow(1)
			p.submit(c, "custom", "Submit", "Draft submitted in preview", nil)
		}}, nil)
	case "rtl":
		p.rtl(c, static)
	case "create-basic":
		p.createBasic(c)
	case "create-addons":
		p.createAddons(c)
	case "create-buttons":
		p.createButtons(c)
	case "create-popups":
		p.createPopups(c, h)
	case "create-kbd":
		p.createKbd(c, static)
	case "create-card":
		p.createCard(c)
	case "create-textarea":
		p.createTextareas(c)
	}
}

func (p *inputGroupCompositionPreviewState) submit(c *ui.Context, id, label, status string, icon *ui.SVG) {
	button := control.InputGroupButton(c, tr(c, label), control.ButtonProps{Variant: control.Default, Size: control.Small})
	if icon != nil {
		button.Children(func() { ui.Icon(c, icon).Size(14, 14).AccessHidden(true) })
	}
	if button.Clicked() {
		p.feedback[p.recipe], p.output[p.recipe] = status, *p.value(id, "")
	}
}

func (p *inputGroupCompositionPreviewState) copy(c *ui.Context, id, text string) {
	key, recipe := p.recipe+"/"+id, p.recipe
	p.copyRevision++
	revision := p.copyRevision
	if p.copiedKey == key {
		p.copiedKey = ""
	}
	c.WriteClipboardThen(text, func(err error) {
		if p.copyRevision != revision {
			return
		}
		if err != nil {
			p.feedback[recipe] = "Copy failed"
			return
		}
		p.copiedKey, p.copiedText, p.feedback[recipe] = key, text, "Copied to clipboard"
	})
}

func (p *inputGroupCompositionPreviewState) copyButton(c *ui.Context, id, text string) {
	icon := outlined.ContentCopy()
	if p.copiedKey == p.recipe+"/"+id && p.copiedText == text {
		icon = outlined.Check()
	}
	if inputGroupAddonButton(c, "Copy", icon).Clicked() {
		p.copy(c, id, text)
	}
}

func (p *inputGroupCompositionPreviewState) blocks(c *ui.Context) {
	if p.recipe == "block-start" {
		inputGroupSourceField(c, "Input", "Header positioned above the input.", func() ui.Element {
			return p.input(c, "name", control.InputProps{Placeholder: "Enter your name"}, control.InputGroupProps{BlockStart: func() { ui.Text(c, tr(c, "Full Name")) }})
		})
		inputGroupSourceField(c, "Textarea", "Header positioned above the textarea.", func() ui.Element {
			return p.textarea(c, "script", control.TextareaProps{Placeholder: inputGroupInitialDraft}, control.InputGroupProps{BlockStart: func() {
				inputGroupIcons(c, outlined.Code())()
				ui.Text(c, "script.js").Font("monospace").Grow(1).MinWidth(0)
				p.copyButton(c, "script", *p.value("script", ""))
			}}, func(editor ui.Element) { editor.Font("monospace") })
		})
		return
	}
	inputGroupSourceField(c, "Input", "Footer positioned below the input.", func() ui.Element {
		return p.input(c, "amount", control.InputProps{Placeholder: "Enter amount"}, control.InputGroupProps{BlockEnd: func() { ui.Text(c, "USD") }})
	})
	p.comment(c, "comment", "Textarea", "Write a comment...", "Post", "Footer positioned below the textarea.", "")
}

func (p *inputGroupCompositionPreviewState) comment(c *ui.Context, id, label, placeholder, post, description, language string) {
	inputGroupSourceField(c, label, description, func() ui.Element {
		return p.textarea(c, id, control.TextareaProps{Placeholder: placeholder, MaxLength: 280}, control.InputGroupProps{BlockEnd: func() {
			count := fmt.Sprintf("%d/280", len(utf16.Encode([]rune(*p.value(id, "")))))
			if language == "ar" {
				count = strings.Map(func(r rune) rune {
					if r >= '0' && r <= '9' {
						return r - '0' + '٠'
					}
					return r
				}, count)
			}
			ui.Text(c, count).Grow(1).MinWidth(0)
			p.submit(c, id, post, "Comment posted in preview", nil)
		}}, nil)
	})
}

func (p *inputGroupCompositionPreviewState) buttons(c *ui.Context, h *desktop.Host) {
	const share = "https://x.com/shadcn"
	p.value("link", share)
	p.input(c, "link", control.InputProps{Placeholder: share, Label: "Share link", ReadOnly: true}, control.InputGroupProps{InlineEnd: func() {
		p.copyButton(c, "link", share)
	}})
	p.siteInput(c, h, "button-secure").Radius(999)
	search := func() {
		p.feedback[p.recipe] = "Search submitted in preview"
		p.output[p.recipe] = *p.value("search", "")
	}
	p.input(c, "search", control.InputProps{Placeholder: "Type to search...", OnSubmit: func(string) { search() }}, control.InputGroupProps{InlineEnd: func() {
		if control.InputGroupButton(c, tr(c, "Search"), control.ButtonProps{Variant: control.Secondary}).Clicked() {
			search()
		}
	}})
}

func (p *inputGroupCompositionPreviewState) siteInput(c *ui.Context, h *desktop.Host, id string) ui.Element {
	open := p.secure[id]
	if open == nil {
		open = new(bool)
		p.secure[id] = open
	}
	return p.input(c, id, control.InputProps{Label: "Website URL"}, control.InputGroupProps{InlineStart: func() {
		anchor := control.InputGroupButton(c, "", control.ButtonProps{Label: tr(c, "Site information"), Variant: control.Secondary,
			Size: control.IconExtraSmall, Icon: outlined.Info()})
		if h != nil || anchor.Clicked() {
			build := desktop.Popover
			if p.native {
				build = desktop.NativePopover
			}
			err := build(c, h, "source-input-group-"+id, anchor, open, desktop.PopoverProps{Label: tr(c, "Site information"), Width: 280,
				Placement: mygo.PlacementBottomStart, FitContent: true}, func(child *ui.Context) {
				ui.Column(child).Gap(5).Children(func() {
					ui.Text(child, tr(child, "Your connection is not secure.")).FontWeight(500)
					ui.Text(child, tr(child, "You should not enter any sensitive information on this site."))
				})
			})
			if err != nil {
				p.popupError = err.Error()
			}
		}
		ui.Text(c, "https://")
	}, InlineEnd: func() {
		fill := material.Unfilled
		favorite := p.favorites[id]
		if favorite {
			fill = material.Filled
		}
		if inputGroupAddonButton(c, "Favorite site toggle", outlined.Star(fill)).Checked(favorite).Clicked() {
			p.favorites[id] = !favorite
		}
	}})
}

func (p *inputGroupCompositionPreviewState) drop(c *ui.Context, h *desktop.Host, state *controlCompoundMenu, id, label, caption string, icon *ui.SVG, options ...string) string {
	items := make([]overlay.MenuItem, 0, len(options))
	for _, option := range options {
		items = append(items, overlay.MenuItem{Key: option, Label: tr(c, option)})
	}
	menu := desktop.MenuProps{Label: tr(c, label), Items: items, Width: 176, Placement: mygo.PlacementBottomEnd, Gap: 8}
	if id == "country" {
		menu.Width, menu.Placement, menu.Gap = 72, mygo.PlacementBottomStart, 10
	}
	chosen, err := state.popup(c, h, p.native, "source-input-group-"+id, menu, func(anchor ui.Element) {
		props := control.ButtonProps{Label: tr(c, label), Variant: control.Ghost, Size: control.IconExtraSmall, Icon: icon}
		if caption != "" {
			props.Size = control.ExtraSmall
			props.Icon = nil
		}
		control.StyleButton(c, anchor, tr(c, caption), props)
		if caption != "" && icon != nil {
			anchor.Children(func() { ui.Icon(c, icon).Size(12, 12).AccessHidden(true) })
		}
	})
	if err != nil {
		p.popupError = err.Error()
	}
	return chosen
}

func (p *inputGroupCompositionPreviewState) dropdowns(c *ui.Context, h *desktop.Host) {
	p.input(c, "file", control.InputProps{Placeholder: "Enter file name"}, control.InputGroupProps{InlineEnd: func() {
		if chosen := p.drop(c, h, &p.fileMenu, "file", "More", "", outlined.MoreHoriz(), "Settings", "Copy path", "Open location"); chosen != "" {
			p.feedback[p.recipe] = chosen
			if chosen == "Copy path" {
				p.copy(c, "file", *p.value("file", ""))
			}
		}
	}})
	p.input(c, "query", control.InputProps{Placeholder: "Enter search query"}, control.InputGroupProps{InlineEnd: func() {
		caption := p.searchTarget
		if caption == "" {
			caption = "Search In..."
		}
		if chosen := p.drop(c, h, &p.searchMenu, "search", "Search target", caption, outlined.ExpandMore(), "Documentation", "Blog Posts", "Changelog"); chosen != "" {
			p.searchTarget, p.feedback[p.recipe] = chosen, chosen
		}
	}})
}

func (p *inputGroupCompositionPreviewState) codeEditor(c *ui.Context, id string, height float32, run bool) ui.Element {
	style := func(align control.InputGroupAlign, addon ui.Element) {
		border := theme.TokensOf(c).Border
		if align == control.InputGroupBlockStart {
			addon.InsetShadow(0, -1, 0, 0, border)
		} else if align == control.InputGroupBlockEnd {
			addon.InsetShadow(0, 1, 0, 0, border)
		}
	}
	value := p.value(id, "")
	return p.textarea(c, id, control.TextareaProps{Label: "Code editor", Placeholder: inputGroupInitialDraft, Handle: &p.code}, control.InputGroupProps{
		StyleAddon: style,
		BlockStart: func() {
			inputGroupIcons(c, outlined.Javascript())()
			ui.Text(c, "script.js").Font("monospace").Grow(1).MinWidth(0)
			if inputGroupAddonButton(c, "Reset draft", outlined.Refresh()).Clicked() {
				*value = ""
			}
			p.copyButton(c, id, *value)
		},
		BlockEnd: func() {
			line, column := inputGroupCaret(c, p.code, *value)
			ui.Text(c, trf(c, "Line %d, Column %d", line, column)).Grow(1).MinWidth(0).FontSize(12)
			if run {
				p.submit(c, id, "Run", "Code preview updated", outlined.KeyboardReturn())
			} else {
				ui.Text(c, "JavaScript").FontSize(12)
			}
		},
	}, func(editor ui.Element) { editor.MinHeight(height).Font("monospace") })
}

type inputGroupRTLWords struct {
	search, count, searching, saving, changes, label, placeholder, post, description string
}

var inputGroupTranslations = map[string]inputGroupRTLWords{
	"en": {"Search...", "12 results", "Searching...", "Saving...", "Saving changes...", "Textarea", "Write a comment...", "Post", "Footer positioned below the textarea."},
	"ar": {"بحث...", "١٢ نتيجة", "جاري البحث...", "جاري الحفظ...", "جاري حفظ التغييرات...", "منطقة النص", "اكتب تعليقًا...", "نشر", "تذييل موضع أسفل منطقة النص."},
	"he": {"חפש...", "12 תוצאות", "מחפש...", "שומר...", "שומר שינויים...", "אזור טקסט", "כתוב תגובה...", "פרסם", "כותרת תחתונה ממוקמת מתחת לאזור הטקסט."},
}

func (p *inputGroupCompositionPreviewState) rtl(c *ui.Context, static bool) {
	w := inputGroupTranslations[p.language]
	p.input(c, "search", control.InputProps{Placeholder: w.search}, control.InputGroupProps{InlineStart: inputGroupIcons(c, outlined.Search()), Suffix: w.count}).MaxWidth(320)
	p.input(c, "searching", control.InputProps{Placeholder: w.searching}, control.InputGroupProps{InlineEnd: p.spinner(c, "", static)})
	p.input(c, "saving", control.InputProps{Placeholder: w.changes}, control.InputGroupProps{InlineEnd: p.spinner(c, w.saving, static)})
	p.comment(c, "comment", w.label, w.placeholder, w.post, w.description, p.language)
}
