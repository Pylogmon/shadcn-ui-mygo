package display

import (
	"fmt"
	"strings"
	"sync"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// ChartConfig is caller-owned metadata for independently composed native plots.
// The container snapshots it for its synchronous Children build. No CSS or
// palette is injected into raw marks: resolve ChartColor while building and
// pass that color value to Plot/marks or a Draw closure.
type ChartConfig map[string]ChartConfigItem

type ChartThemeColors struct{ Light, Dark s.Color }

type ChartConfigItem struct {
	Label string
	// HasLabel preserves an explicitly empty config label; a non-empty Label
	// or LabelContent is present automatically. Empty differs from absent
	// when a tooltip row falls back to the payload name.
	HasLabel bool
	// LabelContent replaces Label with arbitrary native content.
	LabelContent func()
	// Icon returns the actual native icon. Content helpers apply source size and
	// muted foreground to it; the callback runs only during the current build.
	Icon func() ui.Element
	// Color and Theme are mutually exclusive. Pointers preserve an explicit
	// transparent color, including the all-zero ui.Color value.
	Color *s.Color
	Theme *ChartThemeColors
}

type ChartContainerProps struct {
	Key, Label string
	Config     ChartConfig
}

var chartCompositionScopes sync.Map // map[*ui.Context]ChartConfig

type chartCompositionIdentity string

// Optional headings and indicators must not move native editors to another
// positional identity. These slots mirror React's retained conditional slots.
type chartCompositionPart uint8

const (
	chartTooltipHeadingPart chartCompositionPart = iota
	chartTooltipPayloadPart
	chartTooltipContentPart
	chartTooltipLabelsPart
	chartTooltipLabelPart
	chartTooltipIconPart
	chartTooltipIndicatorPart
	chartTooltipValuePart
	chartLegendIconPart
	chartLegendLabelPart
)

type chartCompositionRowKey struct{ Index int }

func chartCopyConfigItem(item ChartConfigItem) ChartConfigItem {
	if item.Color != nil {
		color := *item.Color
		item.Color = &color
	}
	if item.Theme != nil {
		colors := *item.Theme
		item.Theme = &colors
	}
	return item
}
func chartCopyConfig(config ChartConfig) ChartConfig {
	copy := make(ChartConfig, len(config))
	for key, item := range config {
		copy[key] = chartCopyConfigItem(item)
	}
	return copy
}
func chartCurrentConfig() ChartConfig {
	if config, ok := chartCompositionScopes.Load(ui.Current()); ok {
		return config.(ChartConfig)
	}
	panic("display: chart composition requires ChartContainer Children")
}

func withChartConfig(config ChartConfig, children func()) {
	c := ui.Current()
	previous, nested := chartCompositionScopes.Swap(c, config)
	defer func() {
		if nested {
			chartCompositionScopes.Store(c, previous)
		} else {
			chartCompositionScopes.Delete(c)
		}
	}()
	children()
}

// ChartConfigOf returns a detached copy of the current build's configuration.
// It panics outside ChartContainer.Children, including in deferred Draw code.
// Do not retain Context; capture the resolved values your draw callback needs.
func ChartConfigOf() ChartConfig { return chartCopyConfig(chartCurrentConfig()) }

// ChartColor resolves an entry using the innermost live native theme. A missing
// entry or an entry without a color returns false; no palette is invented.
func ChartColor(key string) (s.Color, bool) {
	c := ui.Current()
	item, ok := chartCurrentConfig()[key]
	if !ok {
		return s.Color{}, false
	}
	if item.Theme != nil {
		if c.Theme() != nil && c.Theme().Dark {
			return item.Theme.Dark, true
		}
		return item.Theme.Light, true
	}
	if item.Color != nil {
		return *item.Color, true
	}
	return s.Color{}, false
}

// ChartColorSource supplies the configured color to a native style binding
// and follows the palette of the enclosing live theme.
func ChartColorSource(key string) (func() s.Color, bool) {
	item, ok := chartCurrentConfig()[key]
	if !ok {
		return nil, false
	}
	if item.Theme == nil {
		if item.Color == nil {
			return nil, false
		}
		return func() s.Color { return *item.Color }, true
	}
	if tokens := theme.TokensSource(); tokens != nil {
		return func() s.Color {
			if tokens().Dark {
				return item.Theme.Dark
			}
			return item.Theme.Light
		}, true
	}
	color, _ := ChartColor(key)
	return func() s.Color { return color }, true
}

// ChartContainer scopes metadata around arbitrary native content, without
// choosing axes, marks, interaction, or data geometry. The source 16:9 ratio,
// centered row and 12-DIP type are defaults, overridable through fluent native
// layout. Native Plot/Rule/Anchor, controls and editors remain real children.
// Config helpers are valid only in this synchronous Children call, including
// nested native Children calls; nested/sibling containers restore the scope. Replacing the returned element's
// Children later does not reinstall this scope; use this callback as the build
// entry point. Late fluent styles do not re-run callbacks or color resolution.
func ChartContainer(p ChartContainerProps, children func()) ui.Element {
	config := chartCopyConfig(p.Config)
	for key, item := range config {
		if item.Color != nil && item.Theme != nil {
			panic(fmt.Sprintf("display: ChartConfig[%q] has both Color and Theme", key))
		}
	}
	root := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.AspectRatio(16.0/9), s.Justify(s.Center), s.FontSize(12), s.LineHeight(4.0/3))
	if p.Key != "" {
		root.Key(chartCompositionIdentity(p.Key))
	}
	if p.Label != "" {
		root.Role(ui.RoleGroup).Label(p.Label)
	}
	if children != nil {
		root.Children(func() { withChartConfig(config, children) })
	}
	return root
}

// ChartPayloadItem is the native counterpart of a Recharts payload entry.
// Non-nil Value is present automatically. HasValue distinguishes an explicit
// null (nil+true) from undefined (nil+false) for Formatter; neither paints a
// default value span. The default renderer handles numbers/strings and joins
// []any, []string, []float64 and []int like JavaScript Array.toString. Other Go
// values use fmt.Sprint; supply Formatter for another representation.
// Name/DataKey support string or numeric keys; nil means absent and "" is
// an explicit empty key. Type "none" is filtered.
// Fields holds additional top-level fields used for config indirection;
// Payload holds the original datum, including optional native ui.Color fill.
type ChartPayloadItem struct {
	Name, DataKey   any
	Type            string
	Value           any
	HasValue        bool
	Color           *s.Color
	Fields, Payload map[string]any
}

func chartPayloadField(item ChartPayloadItem, key string) any {
	switch key {
	case "name":
		return item.Name
	case "dataKey":
		return item.DataKey
	case "type":
		if item.Type != "" {
			return item.Type
		}
		return item.Fields[key]
	case "value":
		return item.Value
	case "color":
		return item.Color
	case "payload":
		return item.Payload
	}
	return item.Fields[key]
}
func chartResolvePayload(config ChartConfig, item ChartPayloadItem, key string) (ChartConfigItem, bool) {
	resolved := key
	if value, ok := chartPayloadField(item, key).(string); ok {
		resolved = value
	} else if value, ok := item.Payload[key].(string); ok {
		resolved = value
	}
	if entry, ok := config[resolved]; ok {
		return entry, true
	}
	entry, ok := config[key]
	return entry, ok
}

// ChartPayloadConfig follows the source's top-level string -> original datum
// string -> original key resolution, with fallback to config[original key]
// when the indirect key is absent. It returns a detached entry copy.
func ChartPayloadConfig(item ChartPayloadItem, key string) (ChartConfigItem, bool) {
	entry, ok := chartResolvePayload(chartCurrentConfig(), item, key)
	return chartCopyConfigItem(entry), ok
}

// ChartContentLabel preserves native label content for LabelFormatter. Render
// builds it now; neither a Context nor an Element is stored in this value.
type ChartContentLabel struct {
	Text    string
	Content func()
	// Present distinguishes an empty label value from an absent value in
	// LabelFormatter. Non-empty Text/Content are present automatically.
	Present bool
}

func (label ChartContentLabel) Render() {
	if label.Content != nil {
		label.Content()
	} else if label.Text != "" {
		ui.Text(label.Text)
	}
}
func (label ChartContentLabel) present() bool { return label.Text != "" || label.Content != nil }
func chartEntryLabel(entry ChartConfigItem) ChartContentLabel {
	return ChartContentLabel{Text: entry.Label, Content: entry.LabelContent, Present: entry.HasLabel || entry.Label != "" || entry.LabelContent != nil}
}

type ChartIndicator uint8

const (
	ChartIndicatorDot ChartIndicator = iota
	ChartIndicatorLine
	ChartIndicatorDashed
)

type ChartTooltipFormatData struct {
	Value, Name any
	Item        ChartPayloadItem
	// Index is the filtered payload index, exactly as in the source.
	Index   int
	Payload map[string]any
	// Current reads the live data for this row in retained native content.
	Current func() ChartTooltipFormatData
}
type ChartTooltipContentProps struct {
	Active        bool
	Payload       []ChartPayloadItem
	ActiveSource  func() bool
	PayloadSource func() []ChartPayloadItem
	// Config supplies chart metadata to retained content built after the
	// ChartContainer callback returned. Nil uses the enclosing container.
	Config ChartConfig
	// Nil omits the label prop. Text (even "") follows the source string-label
	// lookup. A native Content label follows the source's non-string prop path:
	// the resolved first item's config supplies its heading instead.
	Label                    *ChartContentLabel
	HideLabel, HideIndicator bool
	Indicator                ChartIndicator
	NameKey, LabelKey        string
	// Non-empty keys are present automatically. These flags distinguish an
	// explicitly empty string key from the omitted key (source ?? semantics).
	HasNameKey, HasLabelKey bool
	Color                   *s.Color
	// Formatter replaces a row only for a present value and a truthy name.
	// Null remains present when HasValue is true. Native controls are allowed.
	Formatter      func(ChartTooltipFormatData)
	LabelFormatter func(ChartContentLabel, []ChartPayloadItem)
}

func chartPayloadString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case []any:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = chartPayloadString(x)
		}
		return strings.Join(parts, ",")
	case []string:
		return strings.Join(v, ",")
	case []float64:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = fmt.Sprint(x)
		}
		return strings.Join(parts, ",")
	case []int:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = fmt.Sprint(x)
		}
		return strings.Join(parts, ",")
	default:
		return fmt.Sprint(v)
	}
}
func chartPayloadTruthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case string:
		return v != ""
	case int:
		return v != 0
	case int8:
		return v != 0
	case int16:
		return v != 0
	case int32:
		return v != 0
	case int64:
		return v != 0
	case uint:
		return v != 0
	case uint8:
		return v != 0
	case uint16:
		return v != 0
	case uint32:
		return v != 0
	case uint64:
		return v != 0
	case float64:
		return v != 0 && v == v
	case float32:
		return v != 0 && v == v
	case bool:
		return v
	}
	return true
}
func chartPayloadKey(explicit string, present bool, values ...any) string {
	if present || explicit != "" {
		return explicit
	}
	for _, value := range values {
		if value != nil {
			return chartPayloadString(value)
		}
	}
	return "value"
}
func chartDefaultPayloadValue(c *ui.Context, value any) string {
	switch value.(type) {
	case float64, float32, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return i18n.FormatNumber(chartNumberLocaleIn(c), value, i18n.NumberOptions{})
	default:
		return chartPayloadString(value)
	}
}
func chartPayloadColor(item ChartPayloadItem, override *s.Color) s.Color {
	if override != nil {
		return *override
	}
	switch color := item.Payload["fill"].(type) {
	case s.Color:
		return color
	case *s.Color:
		if color != nil {
			return *color
		}
	}
	if item.Color != nil {
		return *item.Color
	}
	return s.Color{}
}
func chartCompositionEmpty() ui.Element {
	return ui.Box().Style(s.Width(0), s.Height(0)).Hidden(true).IgnoreInput(true).AccessHidden(true)
}

// ChartTooltipContent builds the fixed source's composable tooltip content.
// The caller owns visibility/position and supplies the inspected payload; this
// helper does not invent a hover manager or bind to the high-level Chart.
func ChartTooltipContent(p ChartTooltipContentProps) ui.Element {
	config := p.Config
	if config == nil {
		config = chartCurrentConfig()
	}
	payload := func() []ChartPayloadItem {
		if p.PayloadSource != nil {
			return p.PayloadSource()
		}
		return p.Payload
	}
	active := func() bool {
		on := p.Active
		if p.ActiveSource != nil {
			on = p.ActiveSource()
		}
		return on && len(payload()) > 0
	}
	if p.ActiveSource == nil && p.PayloadSource == nil && !active() {
		return chartCompositionEmpty()
	}
	hidden := func() bool { return !active() }
	tokens := theme.TokensReader()
	nest := func() bool { return len(payload()) == 1 && p.Indicator != ChartIndicatorDot }
	renderHeading := func(nested bool) {
		ui.Dynamic(func() {
			items := payload()
			if p.HideLabel || len(items) == 0 || nest() != nested {
				return
			}
			first := items[0]
			key := chartPayloadKey(p.LabelKey, p.HasLabelKey, first.DataKey, first.Name)
			entry, _ := chartResolvePayload(config, first, key)
			heading := chartEntryLabel(entry)
			if p.LabelKey == "" && p.Label != nil && p.Label.Content == nil {
				if entry, ok := config[p.Label.Text]; ok && chartEntryLabel(entry).Present {
					heading = chartEntryLabel(entry)
				} else {
					heading = *p.Label
					heading.Present = true
				}
			}
			if heading.present() || p.LabelFormatter != nil {
				ui.Column().Key(chartTooltipHeadingPart).Style(s.FontWeight(500)).Children(func() {
					withChartConfig(config, func() {
						if p.LabelFormatter != nil {
							p.LabelFormatter(heading, items)
						} else {
							heading.Render()
						}
					})
				})
			}
		})
	}
	type tooltipRow struct {
		key   tableIdentity
		index int
		item  ChartPayloadItem
	}
	rows := func() []tooltipRow {
		items := payload()
		result := make([]tooltipRow, 0, len(items))
		seen := make(map[string]int)
		for _, item := range items {
			if item.Type != "none" {
				id := chartPayloadKey("", false, item.DataKey, item.Name)
				index := len(result)
				result = append(result, tooltipRow{tableIdentityFor(1, id, index, seen), index, item})
			}
		}
		return result
	}
	return chartTooltipSurface(tokens()).Hidden(hidden).AccessHidden(hidden).Children(func() {
		ui.Show(active, func() {
			renderHeading(false)
			ui.Column().Key(chartTooltipPayloadPart).Style(s.Gap(6)).Children(func() {
				ui.ForStore(rows, func(row tooltipRow) tableIdentity { return row.key }, func(row *ui.Store[tooltipRow]) {
					align := s.Stretch
					if p.Indicator == ChartIndicatorDot {
						align = s.Center
					}
					ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8), s.Align(align)).Children(func() {
						useFormatter := func() bool {
							item := row.Get().item
							return p.Formatter != nil && (item.HasValue || item.Value != nil) && chartPayloadTruthy(item.Name)
						}
						ui.Show(useFormatter, func() {
							current := func() ChartTooltipFormatData {
								value := row.Get()
								item := value.item
								return ChartTooltipFormatData{Value: item.Value, Name: item.Name, Item: item, Index: value.index, Payload: item.Payload}
							}
							value := ui.Untrack(current)
							value.Current = current
							withChartConfig(config, func() { p.Formatter(value) })
						}, func() {
							chartTooltipRow(p, config, tokens, func() ChartPayloadItem { return row.Get().item }, nest, renderHeading)
						})
					})
				})
			})
		})
	})
}

func chartTooltipRow(p ChartTooltipContentProps, config ChartConfig, tokens func() *theme.Tokens, item func() ChartPayloadItem, nest func() bool, renderHeading func(bool)) {
	c := ui.Current()
	entry := func() ChartConfigItem {
		value := item()
		entry, _ := chartResolvePayload(config, value, chartPayloadKey(p.NameKey, p.HasNameKey, value.Name, value.DataKey))
		return entry
	}
	muted := func() s.Color { return tokens().MutedForeground }
	ui.Show(func() bool { return entry().Icon != nil }, func() {
		ui.Dynamic(func() {
			if icon := entry().Icon; icon != nil {
				withChartConfig(config, func() {
					icon().Key(chartTooltipIconPart).Style(s.Width(10), s.Height(10), s.NoShrink(true), s.TextColor(muted)).AccessHidden(true)
				})
			}
		})
	}, func() {
		if p.HideIndicator {
			return
		}
		color := func() s.Color { return chartPayloadColor(item(), p.Color) }
		indicator := ui.Box().Key(chartTooltipIndicatorPart).Style(s.NoShrink(true), s.Radius(2)).AccessHidden(true)
		switch p.Indicator {
		case ChartIndicatorLine:
			indicator.Style(s.Width(4), s.Background(color))
		case ChartIndicatorDashed:
			indicator.Style(s.Width(3), s.BorderWidth(1.5), s.BorderColor(color), s.BorderStyle(s.Dashed),
				s.When(nest, s.Margin(2, 0, 2, 0)))
		default:
			indicator.Style(s.Width(10), s.Height(10), s.Background(color))
		}
	})
	ui.Row().Key(chartTooltipContentPart).Style(s.Grow(1), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Center), s.LineHeight(1),
		s.When(nest, s.Align(s.End))).Children(func() {
		ui.Column().Key(chartTooltipLabelsPart).Style(s.Gap(6)).Children(func() {
			renderHeading(true)
			ui.Column().Key(chartTooltipLabelPart).Style(s.TextColor(muted)).Children(func() {
				ui.Dynamic(func() {
					label := chartEntryLabel(entry())
					if label.Present {
						withChartConfig(config, label.Render)
					} else if item().Name != nil {
						ui.Text(chartPayloadString(item().Name))
					}
				})
			})
		})
		ui.Show(func() bool { return item().Value != nil }, func() {
			ui.Text(func() string { return chartDefaultPayloadValue(c, item().Value) }).Key(chartTooltipValuePart).
				Style(s.Font("monospace"), s.FontWeight(500), s.FontFeatures("tnum"), s.TextColor(func() s.Color { return tokens().Foreground }))
		})
	})
}

type ChartLegendAlign uint8

const (
	ChartLegendBottom ChartLegendAlign = iota
	ChartLegendTop
)

type ChartLegendContentProps struct {
	Payload  []ChartPayloadItem
	Config   ChartConfig
	HideIcon bool
	NameKey  string
	// HasNameKey explicitly selects the empty string key.
	HasNameKey    bool
	VerticalAlign ChartLegendAlign
}

// ChartLegendContent renders config labels/icons and payload colors. Missing
// labels remain absent, as in the source. Native item wrapping is retained so
// a narrow legend keeps whole items readable instead of overflowing its plot.
func ChartLegendContent(p ChartLegendContentProps) ui.Element {
	config := p.Config
	if config == nil {
		config = chartCurrentConfig()
	}
	if len(p.Payload) == 0 {
		return chartCompositionEmpty()
	}
	t := theme.TokensOf()
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Center), s.Justify(s.Center), s.FontSize(12), s.LineHeight(4.0/3)).Role(ui.RoleGroup).Label("Chart legend")
	if p.VerticalAlign == ChartLegendTop {
		root.Style(s.Padding(0, 0, 12, 0))
	} else {
		root.Style(s.Padding(12, 0, 0, 0))
	}
	return root.Children(func() {
		index := 0
		for _, item := range p.Payload {
			if item.Type == "none" {
				continue
			}
			entry, _ := chartResolvePayload(config, item, chartPayloadKey(p.NameKey, p.HasNameKey, item.DataKey))
			rowIndex := index
			index++
			ui.Row().Key(chartCompositionRowKey{Index: rowIndex}).Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				if entry.Icon != nil && !p.HideIcon {
					entry.Icon().Key(chartLegendIconPart).Style(s.Width(12), s.Height(12), s.NoShrink(true), s.TextColor(t.MutedForeground)).AccessHidden(true)
				} else {
					color := s.Color{}
					if item.Color != nil {
						color = *item.Color
					}
					ui.Box().Style(s.Width(8), s.Height(8), s.NoShrink(true), s.Radius(2), s.Background(color)).AccessHidden(true)
				}
				ui.Row().Key(chartLegendLabelPart).Style(s.MinWidth(0)).Children(func() { chartEntryLabel(entry).Render() })
			})
		}
	})
}
