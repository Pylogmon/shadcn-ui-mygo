package gallery

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type toggleGroupCompositionPreviewState struct {
	sourceRecipePicker
	values map[string]*ui.Signal[[]string]
	query  *ui.Signal[string]
	filter *ui.Signal[string]
}

var toggleGroupCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Formatting (docs)"},
	{Value: "usage", Label: "Toggle Group usage (docs)"},
	{Value: "outline", Label: "Outline (docs)"},
	{Value: "sizes", Label: "Sizes (docs)"},
	{Value: "spacing", Label: "Spacing (docs)"},
	{Value: "vertical", Label: "Vertical (docs)"},
	{Value: "disabled", Label: "Disabled (docs)"},
	{Value: "weight", Label: "Font Weight (docs)"},
	{Value: "rtl", Label: "Translated View Options"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-outline", Label: "Create: Outline"},
	{Value: "create-outline-icons", Label: "Create: Outline With Icons"},
	{Value: "create-sizes", Label: "Create: Sizes"},
	{Value: "create-spacing", Label: "Create: With Spacing"},
	{Value: "create-icons", Label: "Create: With Icons"},
	{Value: "create-filter", Label: "Create: Filter"},
	{Value: "create-date", Label: "Create: Date Range"},
	{Value: "create-sort", Label: "Create: Sort"},
	{Value: "create-input-select", Label: "Create: With Input and Select"},
	{Value: "create-vertical", Label: "Create: Vertical Toggle Group"},
	{Value: "create-vertical-outline", Label: "Create: Vertical Outline"},
	{Value: "create-vertical-icons", Label: "Create: Vertical Outline With Icons"},
	{Value: "create-vertical-spacing", Label: "Create: Vertical With Spacing"},
	{Value: "create-weight", Label: "Create: Font Weight Selector"},
}

func (p *toggleGroupCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(h, native, "source-toggle-group", "Toggle Group compositions", "Toggle Group configuration", "Toggle Group language", toggleGroupCompositionRecipes, func() {
		switch signalField(&p.recipe).Get() {
		case "weight", "create-weight":
			p.fontWeight()
		case "create-input-select":
			p.inputSelect(h)
		default:
			p.draw()
		}
	}, "-filter")
}

func (p *toggleGroupCompositionPreviewState) value(key string, initial ...string) *ui.Signal[[]string] {
	if p.values == nil {
		p.values = make(map[string]*ui.Signal[[]string])
	}
	key = signalField(&p.recipe).Get() + ":" + key
	if p.values[key] == nil {
		value := slices.Clone(initial)
		p.values[key] = newSignalValue(value)
	}
	return p.values[key]
}

type toggleGroupSourceItem struct {
	value, name, text string
	icon              func(...material.Fill) *ui.SVG
}

func toggleGroupTexts(prefix string, labels ...string) []toggleGroupSourceItem {
	items := make([]toggleGroupSourceItem, len(labels))
	for i, label := range labels {
		value, name := strings.ToLower(label), label
		if prefix != "" {
			name = prefix + value
		}
		items[i] = toggleGroupSourceItem{value: value, name: name, text: label}
	}
	return items
}

func toggleGroupFormat(strikethrough bool) []toggleGroupSourceItem {
	last := "underline"
	if strikethrough {
		last = "strikethrough"
	}
	return []toggleGroupSourceItem{
		{value: "bold", name: "Toggle bold", icon: outlined.FormatBold},
		{value: "italic", name: "Toggle italic", icon: outlined.FormatItalic},
		{value: last, name: "Toggle " + last, icon: outlined.FormatUnderlined},
	}
}

func (p *toggleGroupCompositionPreviewState) draw() {
	label := tr("Toggle Group")
	if signalField(&p.recipe).Get() == "sizes" || signalField(&p.recipe).Get() == "create-sizes" {
		items := toggleGroupTexts("Toggle ", "Top", "Bottom", "Left", "Right")
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(16)).Children(func() {
			for _, size := range []struct {
				key, label string
				size       control.Size
			}{
				{"small", "Small toggle group", control.Small},
				{"default", "Default toggle group", control.DefaultSize},
			} {
				p.group(p.value(size.key, "top"), control.ToggleGroupProps{Label: tr(size.label), Size: size.size, Outline: true}, items, false)
			}
		})
		return
	}
	props := control.ToggleGroupProps{Label: label}
	var items []toggleGroupSourceItem
	var initial []string
	var fillIcons bool
	gap4, gap8 := float32(4), float32(8)
	switch signalField(&p.recipe).Get() {
	case "demo", "disabled":
		items = toggleGroupFormat(true)
		props.Outline, props.Multiple = signalField(&p.recipe).Get() == "demo", signalField(&p.recipe).Get() == "demo"
		props.Disabled = signalField(&p.recipe).Get() == "disabled"
	case "usage":
		items = toggleGroupTexts("", "A", "B", "C")
	case "outline", "create-outline":
		items, initial, props.Outline = toggleGroupTexts("Toggle ", "All", "Missed"), []string{"all"}, true
	case "spacing", "create-spacing", "create-vertical-spacing":
		items, initial = toggleGroupTexts("Toggle ", "Top", "Bottom", "Left", "Right"), []string{"top"}
		props.Size, props.Outline, props.Spacing = control.Small, signalField(&p.recipe).Get() == "spacing", &gap8
		if signalField(&p.recipe).Get() == "create-vertical-spacing" {
			props.Vertical, props.Spacing = true, &gap4
		}
	case "vertical", "create-vertical", "create-basic":
		items = toggleGroupFormat(false)
		props.Multiple, props.Vertical, props.Spacing = true, signalField(&p.recipe).Get() != "create-basic", &gap4
		if signalField(&p.recipe).Get() == "vertical" {
			initial = []string{"bold", "italic"}
		}
	case "rtl":
		text := [3]string{"List", "Grid", "Cards"}
		switch signalField(&p.language).Get() {
		case "ar":
			text = [3]string{"قائمة", "شبكة", "بطاقات"}
		case "he":
			text = [3]string{"רשימה", "רשת", "כרטיסים"}
		}
		for i, value := range []string{"list", "grid", "cards"} {
			items = append(items, toggleGroupSourceItem{value: value, name: text[i], text: text[i]})
		}
		initial, props.Outline = []string{"list"}, true
	case "create-outline-icons", "create-vertical-icons":
		items = toggleGroupFormat(false)
		props.Size, props.Multiple, props.Outline, props.Vertical = control.Small, true, true, signalField(&p.recipe).Get() == "create-vertical-icons"
	case "create-icons":
		items = []toggleGroupSourceItem{
			{value: "star", name: "Toggle star", text: "Star", icon: outlined.Star},
			{value: "heart", name: "Toggle heart", text: "Heart", icon: outlined.Favorite},
			{value: "bookmark", name: "Toggle bookmark", text: "Bookmark", icon: outlined.Bookmark},
		}
		props.Size, props.Multiple, props.Outline, fillIcons = control.Small, true, true, true
	case "create-filter", "create-vertical-outline":
		prefix := ""
		if signalField(&p.recipe).Get() == "create-vertical-outline" {
			prefix, props.Vertical = "Toggle ", true
		}
		items, initial = toggleGroupTexts(prefix, "All", "Active", "Completed", "Archived"), []string{"all"}
		props.Size, props.Outline = control.Small, true
	case "create-date":
		items = []toggleGroupSourceItem{
			{value: "today", name: "Today", text: "Today"},
			{value: "week", name: "This Week", text: "This Week"},
			{value: "month", name: "This Month", text: "This Month"},
			{value: "year", name: "This Year", text: "This Year"},
		}
		initial, props.Size, props.Outline = []string{"today"}, control.Small, true
	case "create-sort":
		items = []toggleGroupSourceItem{
			{value: "newest", name: "Newest", text: "Newest", icon: outlined.ArrowDownward},
			{value: "oldest", name: "Oldest", text: "Oldest", icon: outlined.ArrowUpward},
			{value: "popular", name: "Popular", text: "Popular", icon: outlined.TrendingUp},
		}
		initial, props.Size, props.Outline = []string{"newest"}, control.Small, true
	}
	p.group(p.value("main", initial...), props, items, fillIcons)
}

func (p *toggleGroupCompositionPreviewState) group(value *ui.Signal[[]string], props control.ToggleGroupProps, items []toggleGroupSourceItem, fillIcons bool) {
	byValue := make(map[string]toggleGroupSourceItem, len(items))
	for _, item := range items {
		props.Items = append(props.Items, control.Option{Value: item.value, Label: item.name})
		byValue[item.value] = item
	}
	if slices.ContainsFunc(items, func(item toggleGroupSourceItem) bool { return item.icon != nil || item.text != item.name }) {
		props.ItemContent = func(option control.Option, pressed func() bool) {
			item := byValue[option.Value]
			if item.icon != nil {
				ui.Icon(func() *ui.SVG { return item.icon(toggleIconFill(fillIcons && pressed())) }).Style(s.Width(16), s.Height(16))
			}
			if item.text != "" {
				ui.Text(item.text).Style(s.SingleLine(true))
			}
		}
	}
	if fillIcons {
		props.ItemStyle = func(button ui.Element, _ control.Option, pressed func() bool) {
			button.Style(s.When(pressed, s.Background(s.Transparent)))
		}
	}
	if props.Vertical {
		props.AlignSelf = s.Center
		control.ToggleGroup(value, props)
		return
	}
	toggleGroupPreviewViewport(func() { control.ToggleGroup(value, props).Style(s.NoShrink(true)) })
}

func toggleGroupPreviewViewport(build func()) {
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.AlignSelf(s.Center), s.MinWidth(0)).Label(tr("Toggle Group preview viewport")).Children(func() {
		// Leave room for focus rings and the native overlay scrollbar.
		ui.Row().Style(s.Padding(4, 4, 8, 4), s.NoShrink(true)).Children(build)
	})
}

func (p *toggleGroupCompositionPreviewState) fontWeight() {
	value := p.value("main", "normal")
	items := []control.Option{
		{Value: "light", Label: "Light"}, {Value: "normal", Label: "Normal"},
		{Value: "medium", Label: "Medium"}, {Value: "bold", Label: "Bold"},
	}
	weights := map[string]int{"light": 300, "normal": 400, "medium": 500, "bold": 700}
	tokens := theme.TokensOf()
	ui.Column().Style(s.AlignSelf(s.Center), s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(320), s.Gap(12)).Children(func() {
		control.FieldLabel(control.FieldLabelProps{Text: tr("Font Weight")}, nil)
		toggleGroupPreviewViewport(func() {
			control.ToggleGroup(value, control.ToggleGroupProps{
				Label: tr("Font Weight"), Items: items, Outline: true, Size: control.Large,
				ItemContent: func(item control.Option, _ func() bool) {
					ui.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
						ui.Text("Aa").Style(s.FontSize(24), s.LineHeight(1), s.FontWeight(s.Weight(weights[item.Value])))
						ui.Text(item.Label).Style(s.FontSize(12), s.TextColor(tokens.MutedForeground))
					})
				},
				ItemStyle: func(button ui.Element, _ control.Option, _ func() bool) {
					button.Style(s.Width(64), s.Height(64), s.MinWidth(64), s.Padding(0), s.Radius(tokens.RadiusXL()))
				},
			}).Style(s.NoShrink(true))
		})
		template := display.TypographyCodeSpan("")
		template.Style = s.Of(template.Style, s.FontWeight(400), s.Padding(2, 4))
		ui.Spans(func() []ui.Span {
			class := "font-"
			if selected := value.Get(); len(selected) > 0 {
				class += selected[0]
			}
			code := template
			code.Text = class
			return []ui.Span{{Text: "Use "}, code, {Text: " to set the font weight."}}
		}).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(14), s.LineHeight(1.5), s.TextColor(tokens.MutedForeground))
	})
}

func (p *toggleGroupCompositionPreviewState) inputSelect(h *desktop.Host) {

	if signalField(&p.filter).Get() == "" {
		signalField(&p.filter).Set("all")
	}
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
		control.Input(signalField(&p.query), control.InputProps{Label: tr("Search toggle options"), Placeholder: tr("Search..."), Search: true}).Key("query").Style(s.MinWidth(120), s.Grow(1))
		p.choose(h, "source-toggle-group-filter", signalField(&p.filter), "Toggle Group filter", []control.Option{
			{Value: "all", Label: "All"}, {Value: "active", Label: "Active"}, {Value: "archived", Label: "Archived"},
		}).Style(s.MinWidth(0), s.Width(128), s.NoShrink(true))
		p.group(p.value("main", "grid"), control.ToggleGroupProps{Label: tr("View options"), Outline: true}, []toggleGroupSourceItem{
			{value: "grid", name: "Grid view", text: "Grid"}, {value: "list", name: "List view", text: "List"},
		}, false)
	})
}
