package gallery

import (
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type inputGroupCompositionPreviewState struct {
	sourceRecipePicker
	values                         map[string]*ui.Signal[string]
	results                        map[string]*ui.Signal[inputGroupResult]
	copyRevision                   uint64
	copied                         *ui.Signal[inputGroupCopy]
	favorites                      map[string]*ui.Signal[bool]
	secure                         map[string]*ui.Signal[bool]
	fileMenu, searchMenu, areaMenu controlCompoundMenu
	searchTarget, country          *ui.Signal[string]
	code                           *ui.TextAreaElement
	tips                           desktop.TooltipGroup
}

type inputGroupResult struct {
	feedback, output string
	submitted        bool
}

type inputGroupCopy struct{ key, text string }

func (p *inputGroupCompositionPreviewState) result(recipe string) *ui.Signal[inputGroupResult] {
	if state := p.results[recipe]; state != nil {
		return state
	}
	state := ui.NewSignal(inputGroupResult{})
	p.results[recipe] = state
	return state
}

func (p *inputGroupCompositionPreviewState) feedback(recipe, text string) {
	p.result(recipe).Update(func(current inputGroupResult) inputGroupResult {
		current.feedback = text
		return current
	})
}

func (p *inputGroupCompositionPreviewState) submitted(status, text string) {
	p.result(p.recipe.Peek()).Set(inputGroupResult{feedback: status, output: text, submitted: true})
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

func (p *inputGroupCompositionPreviewState) view(h *desktop.Host, native, static bool) {
	if p.values == nil {
		p.values, p.results = map[string]*ui.Signal[string]{}, map[string]*ui.Signal[inputGroupResult]{}
		p.favorites, p.secure = map[string]*ui.Signal[bool]{}, map[string]*ui.Signal[bool]{}
		p.copied = ui.NewSignal(inputGroupCopy{})
		p.country, p.searchTarget = ui.NewSignal("+1"), ui.NewSignal("")
	}
	if native != p.native {
		p.fileMenu, p.searchMenu, p.areaMenu = controlCompoundMenu{}, controlCompoundMenu{}, controlCompoundMenu{}
		for _, open := range p.secure {
			open.Set(false)
		}
		if h != nil {
			for _, key := range []string{"file", "search", "country", "button-secure", "create-secure"} {
				h.Close("source-input-group-" + key)
			}
		}
	}
	p.sourceRecipePicker.view(h, native, "source-input-group", "Input Group compositions", "Input Group configuration",
		"Input Group language", inputGroupCompositionRecipes, func() {
			stack := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(384), s.AlignSelf(s.Center), s.Gap(16))
			if signalField(&p.recipe).Get() == "textarea" {
				stack.Style(s.MaxWidth(448))
			}
			stack.Children(func() { p.draw(h, static) })
			result := p.result(p.recipe.Peek())
			window := ui.Current()
			ui.Show(func() bool { return result.Get().feedback != "" }, func() {
				ui.Text(func() string { return messages.Format(window.Locale(), result.Get().feedback, nil) }).Style(s.FontSize(13)).Role(ui.RoleStatus)
			})
			ui.Show(func() bool { return result.Get().submitted }, func() {
				ui.Text(func() string { return result.Get().output }).Style(s.MinWidth(0), s.Font("monospace")).Label(tr("Submitted preview"))
			})
		})
}

func (p *inputGroupCompositionPreviewState) value(id, initial string) *ui.Signal[string] {
	key := signalField(&p.recipe).Get() + "/" + id
	if value := p.values[key]; value != nil {
		return value
	}
	signal := ui.NewSignal(initial)
	p.values[key] = signal
	return signal
}

func (p *inputGroupCompositionPreviewState) input(id string, input control.InputProps, group control.InputGroupProps) ui.Element {

	if input.Label == "" {
		input.Label = input.Placeholder
	}
	input.Placeholder, input.Label = tr(input.Placeholder), tr(input.Label)
	value := p.value(id, "")
	return control.InputGroup(group, func() ui.Element { return control.Input(value, input) }).Key(id)
}

func (p *inputGroupCompositionPreviewState) textarea(id string, editor control.TextareaProps, group control.InputGroupProps, style func(ui.Element)) ui.Element {

	if editor.Label == "" {
		editor.Label = editor.Placeholder
	}
	editor.Placeholder, editor.Label = tr(editor.Placeholder), tr(editor.Label)
	value := p.value(id, "")
	return control.InputGroup(group, func() ui.Element {
		element := control.Textarea(value, editor)
		if style != nil {
			style(element)
		}
		return element
	}).Key(id)
}

func inputGroupIcons(icons ...*ui.SVG) func() {
	return func() {
		for index, icon := range icons {
			ui.Icon(icon).Key(index).Style(s.Width(16), s.Height(16)).IgnoreInput(true).AccessHidden(true)
		}
	}
}

func inputGroupAddonButton(label string, icon *ui.SVG) ui.Element {
	return control.InputGroupButton("", control.ButtonProps{Label: tr(label), Icon: icon, Variant: control.Ghost, Size: control.IconExtraSmall})
}

func inputGroupSourceField(label, description string, editor func() ui.Element) {
	control.Field(control.FieldProps{Label: tr(label), Description: tr(description)}, editor)
}

func (p *inputGroupCompositionPreviewState) spinner(label string, static bool) func() {
	return func() {
		if label != "" {
			ui.Text(tr(label))
		}
		display.Spinner(display.SpinnerProps{Static: static, Decorative: true}).IgnoreInput(true)
	}
}

func (p *inputGroupCompositionPreviewState) draw(h *desktop.Host, static bool) {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Get() {
	case "usage", "demo", "kbd":
		group := control.InputGroupProps{InlineStart: inputGroupIcons(outlined.Search())}
		if signalField(&p.recipe).Get() == "demo" {
			group.Suffix = tr("12 results")
		} else if signalField(&p.recipe).Get() == "kbd" {
			group.InlineEnd = func() { display.Kbd("⌘K") }
		}
		p.input("search", control.InputProps{Placeholder: "Search..."}, group)
	case "inline-start", "inline-end":
		placeholder, description := "Search...", "Icon positioned at the start."
		group := control.InputGroupProps{InlineStart: inputGroupIcons(outlined.Search())}
		password := signalField(&p.recipe).Get() == "inline-end"
		if password {
			placeholder, description = "Enter password", "Icon positioned at the end."
			group.InlineStart, group.InlineEnd = nil, inputGroupIcons(outlined.VisibilityOff())
		}
		inputGroupSourceField("Input", description, func() ui.Element {
			return p.input("inline", control.InputProps{Placeholder: placeholder, Password: password}, group)
		})
	case "block-start", "block-end":
		p.blocks()
	case "icon":
		p.input("search", control.InputProps{Placeholder: "Search..."}, control.InputGroupProps{InlineStart: inputGroupIcons(outlined.Search())})
		p.input("email", control.InputProps{Placeholder: "Enter your email"}, control.InputGroupProps{InlineStart: inputGroupIcons(outlined.Mail())})
		p.input("card", control.InputProps{Placeholder: "Card number"}, control.InputGroupProps{InlineStart: inputGroupIcons(outlined.CreditCard()), InlineEnd: inputGroupIcons(outlined.Check())})
		p.input("card-actions", control.InputProps{Placeholder: "Card number"}, control.InputGroupProps{InlineEnd: inputGroupIcons(outlined.Star(), outlined.Info())})
	case "text":
		p.input("amount", control.InputProps{Placeholder: "0.00"}, control.InputGroupProps{Prefix: "$", Suffix: "USD"})
		p.input("domain", control.InputProps{Placeholder: "example.com"}, control.InputGroupProps{Prefix: "https://", Suffix: ".com"})
		p.input("username", control.InputProps{Placeholder: "Enter your username"}, control.InputGroupProps{Suffix: "@company.com"})
		p.textarea("message", control.TextareaProps{Placeholder: "Enter your message", MaxLength: 120}, control.InputGroupProps{BlockEnd: func() {
			remaining := 120 - len(utf16.Encode([]rune(p.value("message", "").Get())))
			ui.Text(trf("%d characters left", remaining)).Style(s.FontSize(12))
		}}, nil)
	case "button":
		p.buttons(h)
	case "dropdown":
		p.dropdowns(h)
	case "spinner":
		p.input("searching", control.InputProps{Placeholder: "Searching..."}, control.InputGroupProps{InlineEnd: p.spinner("", static)})
		p.input("processing", control.InputProps{Placeholder: "Processing..."}, control.InputGroupProps{InlineStart: p.spinner("", static)})
		p.input("saving", control.InputProps{Placeholder: "Saving changes..."}, control.InputGroupProps{InlineEnd: p.spinner("Saving...", static)})
		p.input("refreshing", control.InputProps{Placeholder: "Refreshing data..."}, control.InputGroupProps{InlineStart: p.spinner("", static), Suffix: tr("Please wait...")})
	case "textarea":
		p.codeEditor("code", 200, true)
	case "custom":
		p.textarea("custom", control.TextareaProps{Placeholder: "Autoresize textarea..."}, control.InputGroupProps{BlockEnd: func() {
			ui.Box().Style(s.Grow(1))
			p.submit("custom", "Submit", "Draft submitted in preview", nil)
		}}, nil)
	case "rtl":
		p.rtl(static)
	case "create-basic":
		p.createBasic()
	case "create-addons":
		p.createAddons()
	case "create-buttons":
		p.createButtons()
	case "create-popups":
		p.createPopups(h)
	case "create-kbd":
		p.createKbd(static)
	case "create-card":
		p.createCard()
	case "create-textarea":
		p.createTextareas()
	}
}

func (p *inputGroupCompositionPreviewState) submit(id, label, status string, icon *ui.SVG) {
	button := control.InputGroupButton(tr(label), control.ButtonProps{Variant: control.Default, Size: control.Small})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if icon != nil {
		button.Children(func() { ui.Icon(icon).Style(s.Width(14), s.Height(14)).AccessHidden(true) })
	}
	button.OnClick(func() {
		p.submitted(status, p.value(id, "").Get())
	})
}

func (p *inputGroupCompositionPreviewState) copy(id, text string) {
	c := ui.Current()
	key, recipe := signalField(&p.recipe).Get()+"/"+id, signalField(&p.recipe).Get()
	p.copyRevision++
	revision := p.copyRevision
	if p.copied.Peek().key == key {
		p.copied.Set(inputGroupCopy{})
	}
	c.WriteClipboardThen(text, func(err error) {
		if p.copyRevision != revision {
			return
		}
		if err != nil {
			p.feedback(recipe, "Copy failed")
			return
		}
		p.copied.Set(inputGroupCopy{key, text})
		p.feedback(recipe, "Copied to clipboard")
	})
}

func (p *inputGroupCompositionPreviewState) copyButton(id string, text func() string) {
	key := p.recipe.Peek() + "/" + id
	inputGroupAddonButton("Copy", nil).OnClick(func() { p.copy(id, text()) }).Children(func() {
		ui.Icon(func() *ui.SVG {
			if p.copied.Get() == (inputGroupCopy{key, text()}) {
				return outlined.Check()
			}
			return outlined.ContentCopy()
		}).Style(s.Width(14), s.Height(14)).AccessHidden(true)
	})
}

func (p *inputGroupCompositionPreviewState) blocks() {
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if signalField(&p.recipe).Get() == "block-start" {
		inputGroupSourceField("Input", "Header positioned above the input.", func() ui.Element {
			return p.input("name", control.InputProps{Placeholder: "Enter your name"}, control.InputGroupProps{BlockStart: func() { ui.Text(tr("Full Name")) }})
		})
		inputGroupSourceField("Textarea", "Header positioned above the textarea.", func() ui.Element {
			return p.textarea("script", control.TextareaProps{Placeholder: inputGroupInitialDraft}, control.InputGroupProps{BlockStart: func() {
				inputGroupIcons(outlined.Code())()
				ui.Text("script.js").Style(s.Font("monospace"), s.Grow(1), s.MinWidth(0))
				p.copyButton("script", p.value("script", "").Get)
			}}, func(editor ui.Element) { editor.Style(s.Font("monospace")) })
		})
		return
	}
	inputGroupSourceField("Input", "Footer positioned below the input.", func() ui.Element {
		return p.input("amount", control.InputProps{Placeholder: "Enter amount"}, control.InputGroupProps{BlockEnd: func() { ui.Text("USD") }})
	})
	p.comment("comment", "Textarea", "Write a comment...", "Post", "Footer positioned below the textarea.", "")
}

func (p *inputGroupCompositionPreviewState) comment(id, label, placeholder, post, description, language string) {
	inputGroupSourceField(label, description, func() ui.Element {
		return p.textarea(id, control.TextareaProps{Placeholder: placeholder, MaxLength: 280}, control.InputGroupProps{BlockEnd: func() {
			value := p.value(id, "")
			ui.Text(func() string {
				count := fmt.Sprintf("%d/280", len(utf16.Encode([]rune(value.Get()))))
				if language != "ar" {
					return count
				}
				return strings.Map(func(r rune) rune {
					if r >= '0' && r <= '9' {
						return r - '0' + '٠'
					}
					return r
				}, count)
			}).Style(s.Grow(1), s.MinWidth(0))
			p.submit(id, post, "Comment posted in preview", nil)
		}}, nil)
	})
}

func (p *inputGroupCompositionPreviewState) buttons(h *desktop.Host) {
	const share = "https://x.com/shadcn"
	p.value("link", share)
	p.input("link", control.InputProps{Placeholder: share, Label: "Share link", ReadOnly: true}, control.InputGroupProps{InlineEnd: func() {
		p.copyButton("link", func() string { return share })
	}})
	p.siteInput(h, "button-secure").Style(s.Radius(999))
	search := func() {
		p.submitted("Search submitted in preview", p.value("search", "").Get())
	}
	p.input("search", control.InputProps{Placeholder: "Type to search...", OnSubmit: func(string) { search() }}, control.InputGroupProps{InlineEnd: func() {
		control.InputGroupButton(tr("Search"), control.ButtonProps{Variant: control.Secondary}).OnClick(func() {
			search()
		})
	}})
}

func (p *inputGroupCompositionPreviewState) siteInput(h *desktop.Host, id string) ui.Element {
	open := p.secure[id]
	if open == nil {
		open = ui.NewSignal(false)
		p.secure[id] = open
	}
	return p.input(id, control.InputProps{Label: "Website URL"}, control.InputGroupProps{InlineStart: func() {
		anchor := control.InputGroupButton("", control.ButtonProps{Label: tr("Site information"), Variant: control.Secondary,
			Size: control.IconExtraSmall, Icon: outlined.Info()})
		if h != nil {
			build := desktop.Popover
			if p.native {
				build = desktop.NativePopover
			}
			err := build(h, "source-input-group-"+id, anchor, open, desktop.PopoverProps{Label: tr("Site information"), Width: 280,
				Placement: mygo.PlacementBottomStart, FitContent: true}, func() {
				ui.Column().Style(s.Gap(5)).Children(func() {
					ui.Text(tr("Your connection is not secure.")).Style(s.FontWeight(500))
					ui.Text(tr("You should not enter any sensitive information on this site."))
				})
			})
			if err != nil {
				p.popupError = err.Error()
			}
		}
		ui.Text("https://")
	}, InlineEnd: func() {
		favorite := p.favorites[id]
		if favorite == nil {
			favorite = ui.NewSignal(false)
			p.favorites[id] = favorite
		}
		inputGroupAddonButton("Favorite site toggle", nil).Checked(favorite).OnClick(func() {
			favorite.Set(!favorite.Peek())
		}).Children(func() {
			ui.Icon(func() *ui.SVG { return outlined.Star(toggleIconFill(favorite.Get())) }).Style(s.Width(14), s.Height(14)).AccessHidden(true)
		})
	}})
}

func (p *inputGroupCompositionPreviewState) drop(h *desktop.Host, state *controlCompoundMenu, id, label string, caption func() string, icon *ui.SVG, choose func(string), options ...string) {
	items := make([]overlay.MenuItem, 0, len(options))
	for _, option := range options {
		items = append(items, overlay.MenuItem{Key: option, Label: tr(option)})
	}
	menu := desktop.MenuProps{OnChoose: choose, Label: tr(label), Items: items, Width: 176, Placement: mygo.PlacementBottomEnd, Gap: 8}
	if id == "country" {
		menu.Width, menu.Placement, menu.Gap = 72, mygo.PlacementBottomStart, 10
	}
	err := state.popup(h, p.native, "source-input-group-"+id, menu, func(anchor ui.Element) {
		styleInputGroupMenuAnchor(anchor, label, caption, icon)
	})
	if err != nil {
		p.popupError = err.Error()
	}
}

func styleInputGroupMenuAnchor(anchor ui.Element, label string, caption func() string, icon *ui.SVG) {
	props := control.ButtonProps{Label: tr(label), Variant: control.Ghost, Size: control.IconExtraSmall, Icon: icon}
	if caption != nil {
		props.Size = control.ExtraSmall
		props.Icon = nil
	}
	control.StyleButton(anchor, "", props)
	if caption != nil {
		window := ui.Current()
		anchor.Children(func() {
			ui.Text(func() string { return messages.Format(window.Locale(), caption(), nil) }).Style(s.SingleLine(true))
			if icon != nil {
				ui.Icon(icon).Style(s.Width(12), s.Height(12)).AccessHidden(true)
			}
		})
	}
}

func (p *inputGroupCompositionPreviewState) dropdowns(h *desktop.Host) {
	p.input("file", control.InputProps{Placeholder: "Enter file name"}, control.InputGroupProps{InlineEnd: func() {
		p.drop(h, &p.fileMenu, "file", "More", nil, outlined.MoreHoriz(), func(chosen string) {
			p.feedback(p.recipe.Peek(), chosen)
			if chosen == "Copy path" {
				p.copy("file", p.value("file", "").Get())
			}
		}, "Settings", "Copy path", "Open location")
	}})
	p.input("query", control.InputProps{Placeholder: "Enter search query"}, control.InputGroupProps{InlineEnd: func() {
		caption := func() string {
			if target := p.searchTarget.Get(); target != "" {
				return target
			}
			return "Search In..."
		}
		p.drop(h, &p.searchMenu, "search", "Search target", caption, outlined.ExpandMore(), func(chosen string) {
			p.searchTarget.Set(chosen)
			p.feedback(p.recipe.Peek(), chosen)
		}, "Documentation", "Blog Posts", "Changelog")
	}})
}

func (p *inputGroupCompositionPreviewState) codeEditor(id string, height float32, run bool) ui.Element {
	style := func(align control.InputGroupAlign, addon ui.Element) {
		border := theme.TokensOf().Border
		if align == control.InputGroupBlockStart {
			addon.Style(s.Shadow(s.BoxShadow{X: 0, Y: -1, Blur: 0, Spread: 0, Color: border, Inset: true}))
		} else if align == control.InputGroupBlockEnd {
			addon.Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: border, Inset: true}))
		}
	}
	value := p.value(id, "")
	window := ui.Current()
	caret := ui.NewSignal([2]int{1, 1})
	var start, end int
	backward := false
	pending, mounted := false, true
	updateCaret := func() {
		if pending {
			return
		}
		pending = true
		window.Post(func() {
			pending = false
			if !mounted || p.code == nil || !p.code.Valid() {
				return
			}
			low, high := p.code.TextSelection()
			// MyGo reports an ordered range. The endpoint that moved is the
			// caret when the other endpoint remains the selection anchor.
			if low != start || high != end {
				backward = low < high && low != start && high == end
			}
			start, end = low, high
			index := end
			if backward {
				index = start
			}
			line, column := inputGroupCaretPosition(value.Peek(), index)
			caret.Set([2]int{line, column})
		})
	}
	ui.OnCleanup(func() { mounted = false })
	ui.Watch(value.Get, func(_, _ string) { updateCaret() })
	return p.textarea(id, control.TextareaProps{Label: "Code editor", Placeholder: inputGroupInitialDraft, Editor: &p.code}, control.InputGroupProps{
		StyleAddon: style,
		BlockStart: func() {
			inputGroupIcons(outlined.Javascript())()
			ui.Text("script.js").Style(s.Font("monospace"), s.Grow(1), s.MinWidth(0))
			// TODO(mygo 1.0): this handler changes *value, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			inputGroupAddonButton("Reset draft", outlined.Refresh()).OnClick(func() {
				value.Set("")
			})
			p.copyButton(id, value.Get)
		},
		BlockEnd: func() {
			format := tr("Line %d, Column %d")
			ui.Text(func() string {
				position := caret.Get()
				return fmt.Sprintf(format, position[0], position[1])
			}).Style(s.Grow(1), s.MinWidth(0), s.FontSize(12))
			if run {
				p.submit(id, "Run", "Code preview updated", outlined.KeyboardReturn())
			} else {
				ui.Text("JavaScript").Style(s.FontSize(12))
			}
		},
	}, func(editor ui.Element) {
		p.code.OnTextKey(func(ui.TextKey) bool { updateCaret(); return false })
		editor.Style(s.MinHeight(height), s.Font("monospace")).OnPointer(func(ui.PointerEvent) { updateCaret() })
	})
}

type inputGroupRTLWords struct {
	search, count, searching, saving, changes, label, placeholder, post, description string
}

var inputGroupTranslations = map[string]inputGroupRTLWords{
	"en": {"Search...", "12 results", "Searching...", "Saving...", "Saving changes...", "Textarea", "Write a comment...", "Post", "Footer positioned below the textarea."},
	"ar": {"بحث...", "١٢ نتيجة", "جاري البحث...", "جاري الحفظ...", "جاري حفظ التغييرات...", "منطقة النص", "اكتب تعليقًا...", "نشر", "تذييل موضع أسفل منطقة النص."},
	"he": {"חפש...", "12 תוצאות", "מחפש...", "שומר...", "שומר שינויים...", "אזור טקסט", "כתוב תגובה...", "פרסם", "כותרת תחתונה ממוקמת מתחת לאזור הטקסט."},
}

func (p *inputGroupCompositionPreviewState) rtl(static bool) {
	w := inputGroupTranslations[signalField(&p.language).Get()]
	p.input("search", control.InputProps{Placeholder: w.search}, control.InputGroupProps{InlineStart: inputGroupIcons(outlined.Search()), Suffix: w.count}).Style(s.MaxWidth(320))
	p.input("searching", control.InputProps{Placeholder: w.searching}, control.InputGroupProps{InlineEnd: p.spinner("", static)})
	p.input("saving", control.InputProps{Placeholder: w.changes}, control.InputGroupProps{InlineEnd: p.spinner(w.saving, static)})
	p.comment("comment", w.label, w.placeholder, w.post, w.description, signalField(&p.language).Get())
}
