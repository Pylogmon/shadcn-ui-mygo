package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type componentPreviewKey string

// Each target identifies a currently built preview, rather than an Element
// retained across frames. Unknown/fuzzy queries keep the existing page search.
var componentSearchTargets = []struct {
	page, anchor string
	names        []string
}{
	{"overview", "card", []string{"Card", "Card compositions", "CardSpacing", "Meeting Notes"}},
	{"controls", "button", []string{"Button"}},
	{"controls", "switch", []string{"Switch"}},
	{"controls", "toggle", []string{"Toggle"}},
	{"controls", "toggle-group", []string{"Toggle Group"}},
	{"controls", "checkbox", []string{"Checkbox"}},
	{"controls", "radio", []string{"Radio", "RadioGroup"}},
	{"controls", "textarea", []string{"Textarea"}},
	{"controls", "input", []string{"Input"}},
	{"controls", "booking", []string{"DatePickerInput", "DateInput", "TimeInput", "NumberInput", "FileInput", "Plan a booking"}},
	{"controls", "input-otp", []string{"InputOTP"}},
	{"controls", "slider", []string{"Slider"}},
	{"controls", "color-picker", []string{"ColorPicker", "Color Picker", "颜色选择"}},
	{"controls", "select", []string{"Select"}},
	{"controls", "native-select", []string{"Native Select"}},
	{"controls", "label", []string{"Label"}},
	{"controls", "field", []string{"Field", "FieldComposition", "FieldSet", "FieldGroup"}},
	{"controls", "input-group", []string{"InputGroup", "Input Group compositions"}},
	{"controls", "button-group", []string{"ButtonGroup"}},
	{"controls", "combobox", []string{"Combobox", "Autocomplete"}},
	{"controls", "multi-combobox", []string{"MultiCombobox"}},
	{"display", "accordion", []string{"Accordion"}},
	{"display", "collapsible", []string{"Collapsible"}},
	{"display", "disclosure", []string{"Disclosure"}},
	{"display", "calendar", []string{"Calendar", "Calendar compositions"}},
	{"display", "date-picker", []string{"Date Picker", "Date Picker compositions"}},
	{"content", "alert", []string{"Alert", "AlertColors"}},
	{"content", "empty", []string{"Empty", "EmptySearch"}},
	{"content", "item", []string{"Item"}},
	{"content", "badge", []string{"Badge"}},
	{"overlays", "popover", []string{"Popover"}},
	{"overlays", "tooltip", []string{"Tooltip", "Tooltip compositions"}},
	{"overlays", "hover-card", []string{"HoverCard"}},
	{"overlays", "dropdown-menu", []string{"DropdownMenu"}},
	{"overlays", "dialog", []string{"Dialog"}},
	{"overlays", "alert-dialog", []string{"Alert Dialog", "AlertDialog"}},
	{"overlays", "sheet", []string{"Sheet"}},
	{"overlays", "drawer", []string{"Drawer"}},
	{"overlays", "command", []string{"Command", "Command Palette"}},
	{"overlays", "toast", []string{"Toast"}},
	{"overlays", "sonner", []string{"Sonner"}},
	{"navigation", "context-menu", []string{"ContextMenu"}},
	{"navigation", "menubar", []string{"Menubar"}},
	{"navigation", "sidebar", []string{"Sidebar", "Sidebar compositions"}},
	{"navigation", "navigation-menu", []string{"Navigation Menu"}},
	{"navigation", "breadcrumb", []string{"Breadcrumb"}},
	{"navigation", "pagination", []string{"Pagination"}},
	{"navigation", "tabs", []string{"Tabs"}},
	{"text-layout", "kbd", []string{"Kbd", "Keyboard"}},
	{"text-layout", "typography", []string{"Typography", "Typography compositions"}},
	{"text-layout", "code-block", []string{"Code Block", "Code Block compositions"}},
	{"text-layout", "spinner", []string{"Spinner"}},
	{"display", "skeleton", []string{"Skeleton"}},
	{"display", "table", []string{"Table"}},
	{"display", "data-table", []string{"Data Table", "DataTable", "Data Table compositions", "Payments", "Payment"}},
	{"display", "progress", []string{"Progress"}},
	{"display", "avatar", []string{"Avatar", "AvatarGroup", "Avatar compositions"}},
	{"display", "resizable", []string{"Resizable", "ResizablePanelGroup", "Resizable compositions"}},
	{"display", "chart", []string{"Chart", "Chart catalogue", "Chart source catalogue", "BarChart", "LineChart", "AreaChart", "PieChart", "DonutChart", "RadarChart", "RadialChart"}},
	{"display", "carousel", []string{"Carousel", "Slides", "Slideshow", "Carousel explorer"}},
	{"text-layout", "separator", []string{"Separator"}},
	{"text-layout", "scroll-area", []string{"Scroll Area"}},
	{"text-layout", "aspect-ratio", []string{"Aspect Ratio"}},
	{"text-layout", "direction", []string{"Direction", "DirectionProvider"}},
	{"conversation", "trace", []string{"Trace", "Trace compositions"}},
	{"conversation", "marker", []string{"Marker", "Marker compositions"}},
	{"conversation", "attachment", []string{"Attachment", "Attachment compositions"}},
	{"conversation", "bubble", []string{"Bubble", "Bubble compositions"}},
	{"conversation", "message", []string{"Message", "Message compositions"}},
	{"conversation", "message-scroller", []string{"Message Scroller", "MessageScroller", "Message Scroller compositions"}},
	{"conversation", "questionnaire", []string{"Questionnaire", "Questionnaire compositions"}},
}

func componentSearchName(name string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\n', '\r', '-', '_':
			return -1
		}
		return r
	}, strings.ToLower(name))
}

func componentSearchTarget(page, query string) string {
	name := componentSearchName(query)
	for _, target := range componentSearchTargets {
		if target.page != page {
			continue
		}
		for _, alias := range target.names {
			if name == componentSearchName(alias) || name == componentSearchName(messages.Format(LocaleChinese, alias, nil)) {
				return target.anchor
			}
		}
	}
	return ""
}

func (s *State) revealComponent(id string, element ui.Element) {
	if s.previewSections == nil {
		s.previewSections = make(map[string]ui.Element)
	}
	s.previewSections[id] = element
	ui.OnCleanup(func() {
		if s.previewSections[id] == element {
			delete(s.previewSections, id)
		}
	})
	s.scrollToPendingPreview(id, element)
}

func (s *State) scrollToPendingPreview(id string, element ui.Element) {
	if s.pendingPreview == id && element.Valid() {
		element.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Start})
		s.pendingPreview = ""
	}
}

func (s *State) componentPreview(id string, build func()) {
	section := ui.Column().Key(componentPreviewKey(id)).Style(style.Width(style.Fill), style.MinWidth(0))
	section.Children(build)
	s.revealComponent(id, section)
}
