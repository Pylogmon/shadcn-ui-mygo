package gallery

import (
	"slices"
	"strings"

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
	values        map[string]*[]string
	query, filter string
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

func (p *toggleGroupCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, h, native, "source-toggle-group", "Toggle Group compositions", "Toggle Group configuration", "Toggle Group language", toggleGroupCompositionRecipes, func(child *ui.Context) {
		switch p.recipe {
		case "weight", "create-weight":
			p.fontWeight(child)
		case "create-input-select":
			p.inputSelect(child, h)
		default:
			p.draw(child)
		}
	}, "-filter")
}

func (p *toggleGroupCompositionPreviewState) value(key string, initial ...string) *[]string {
	if p.values == nil {
		p.values = make(map[string]*[]string)
	}
	key = p.recipe + ":" + key
	if p.values[key] == nil {
		value := slices.Clone(initial)
		p.values[key] = &value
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

func (p *toggleGroupCompositionPreviewState) draw(c *ui.Context) {
	label := tr(c, "Toggle Group")
	if p.recipe == "sizes" || p.recipe == "create-sizes" {
		items := toggleGroupTexts("Toggle ", "Top", "Bottom", "Left", "Right")
		ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
			for _, size := range []struct {
				key, label string
				size       control.Size
			}{
				{"small", "Small toggle group", control.Small},
				{"default", "Default toggle group", control.DefaultSize},
			} {
				p.group(c.Key(size.key), p.value(size.key, "top"), control.ToggleGroupProps{Label: tr(c, size.label), Size: size.size, Outline: true}, items, false)
			}
		})
		return
	}
	props := control.ToggleGroupProps{Label: label}
	var items []toggleGroupSourceItem
	var initial []string
	var fillIcons bool
	gap4, gap8 := float32(4), float32(8)
	switch p.recipe {
	case "demo", "disabled":
		items = toggleGroupFormat(true)
		props.Outline, props.Multiple = p.recipe == "demo", p.recipe == "demo"
		props.Disabled = p.recipe == "disabled"
	case "usage":
		items = toggleGroupTexts("", "A", "B", "C")
	case "outline", "create-outline":
		items, initial, props.Outline = toggleGroupTexts("Toggle ", "All", "Missed"), []string{"all"}, true
	case "spacing", "create-spacing", "create-vertical-spacing":
		items, initial = toggleGroupTexts("Toggle ", "Top", "Bottom", "Left", "Right"), []string{"top"}
		props.Size, props.Outline, props.Spacing = control.Small, p.recipe == "spacing", &gap8
		if p.recipe == "create-vertical-spacing" {
			props.Vertical, props.Spacing = true, &gap4
		}
	case "vertical", "create-vertical", "create-basic":
		items = toggleGroupFormat(false)
		props.Multiple, props.Vertical, props.Spacing = true, p.recipe != "create-basic", &gap4
		if p.recipe == "vertical" {
			initial = []string{"bold", "italic"}
		}
	case "rtl":
		text := [3]string{"List", "Grid", "Cards"}
		switch p.language {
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
		props.Size, props.Multiple, props.Outline, props.Vertical = control.Small, true, true, p.recipe == "create-vertical-icons"
	case "create-icons":
		items = []toggleGroupSourceItem{
			{value: "star", name: "Toggle star", text: "Star", icon: outlined.Star},
			{value: "heart", name: "Toggle heart", text: "Heart", icon: outlined.Favorite},
			{value: "bookmark", name: "Toggle bookmark", text: "Bookmark", icon: outlined.Bookmark},
		}
		props.Size, props.Multiple, props.Outline, fillIcons = control.Small, true, true, true
	case "create-filter", "create-vertical-outline":
		prefix := ""
		if p.recipe == "create-vertical-outline" {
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
	p.group(c, p.value("main", initial...), props, items, fillIcons)
}

func (p *toggleGroupCompositionPreviewState) group(c *ui.Context, value *[]string, props control.ToggleGroupProps, items []toggleGroupSourceItem, fillIcons bool) {
	byValue := make(map[string]toggleGroupSourceItem, len(items))
	for _, item := range items {
		props.Items = append(props.Items, control.Option{Value: item.value, Label: item.name})
		byValue[item.value] = item
	}
	if slices.ContainsFunc(items, func(item toggleGroupSourceItem) bool { return item.icon != nil || item.text != item.name }) {
		props.ItemContent = func(child *ui.Context, option control.Option, pressed bool) {
			item := byValue[option.Value]
			if item.icon != nil {
				ui.Icon(child, item.icon(toggleIconFill(fillIcons && pressed))).Size(16, 16)
			}
			if item.text != "" {
				ui.Text(child, item.text).SingleLine()
			}
		}
	}
	if fillIcons {
		props.ItemStyle = func(button ui.Element, _ control.Option, pressed bool) {
			if pressed {
				button.Background(ui.Transparent)
			}
		}
	}
	if props.Vertical {
		props.AlignSelf = ui.Center
		control.ToggleGroup(c, value, props)
		return
	}
	toggleGroupPreviewViewport(c, func() { control.ToggleGroup(c, value, props).Shrink(0) })
}

func toggleGroupPreviewViewport(c *ui.Context, build func()) {
	ui.ScrollHorizontal(c).AlignSelf(ui.Center).MinWidth(0).Label(tr(c, "Toggle Group preview viewport")).Children(func() {
		// Leave room for focus rings and the native overlay scrollbar.
		ui.Row(c).Padding(4, 4, 8, 4).Shrink(0).Children(build)
	})
}

func (p *toggleGroupCompositionPreviewState) fontWeight(c *ui.Context) {
	value := p.value("main", "normal")
	items := []control.Option{
		{Value: "light", Label: "Light"}, {Value: "normal", Label: "Normal"},
		{Value: "medium", Label: "Medium"}, {Value: "bold", Label: "Bold"},
	}
	weights := map[string]int{"light": 300, "normal": 400, "medium": 500, "bold": 700}
	tokens := theme.TokensOf(c)
	ui.Column(c).AlignSelf(ui.Center).FillWidth().MinWidth(0).MaxWidth(320).Gap(12).Children(func() {
		control.FieldLabel(c, control.FieldLabelProps{Text: tr(c, "Font Weight")}, nil)
		toggleGroupPreviewViewport(c, func() {
			control.ToggleGroup(c, value, control.ToggleGroupProps{
				Label: tr(c, "Font Weight"), Items: items, Outline: true, Size: control.Large,
				ItemContent: func(child *ui.Context, item control.Option, _ bool) {
					ui.Column(child).AlignItems(ui.Center).Gap(4).Children(func() {
						ui.Text(child, "Aa").FontSize(24).LineHeight(1).FontWeight(weights[item.Value])
						ui.Text(child, item.Label).FontSize(12).TextColor(tokens.MutedForeground)
					})
				},
				ItemStyle: func(button ui.Element, _ control.Option, _ bool) {
					button.Size(64, 64).MinWidth(64).Padding(0).Radius(tokens.RadiusXL())
				},
			}).Shrink(0)
		})
		class := "font-"
		if len(*value) > 0 {
			class += (*value)[0]
		}
		code := display.TypographyCodeSpan(c, class)
		code.Weight, code.PaddingX, code.PaddingY = 400, 4, 2
		ui.RichText(c, ui.Span{Text: "Use "}, code, ui.Span{Text: " to set the font weight."}).
			FillWidth().MinWidth(0).FontSize(14).LineHeight(1.5).TextColor(tokens.MutedForeground)
	})
}

func (p *toggleGroupCompositionPreviewState) inputSelect(c *ui.Context, h *desktop.Host) {
	if p.filter == "" {
		p.filter = "all"
	}
	ui.Row(c).FillWidth().MinWidth(0).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
		control.Input(c.Key("query"), &p.query, control.InputProps{Label: tr(c, "Search toggle options"), Placeholder: tr(c, "Search..."), Search: true}).MinWidth(120).Grow(1)
		p.choose(c.Key("filter"), h, "source-toggle-group-filter", &p.filter, "Toggle Group filter", []control.Option{
			{Value: "all", Label: "All"}, {Value: "active", Label: "Active"}, {Value: "archived", Label: "Archived"},
		}).MinWidth(0).Width(128).Shrink(0)
		p.group(c.Key("view"), p.value("main", "grid"), control.ToggleGroupProps{Label: tr(c, "View options"), Outline: true}, []toggleGroupSourceItem{
			{value: "grid", name: "Grid view", text: "Grid"}, {value: "list", name: "List view", text: "List"},
		}, false)
	})
}
