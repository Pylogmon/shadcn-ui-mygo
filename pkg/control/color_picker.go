package control

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// ColorSwatchShape controls both preset swatches and the optional custom well.
type ColorSwatchShape uint8

const (
	ColorSwatchRounded ColorSwatchShape = iota
	ColorSwatchSquare
	ColorSwatchCircle
)

// ColorOption is a preset color. An empty Label uses its hexadecimal value.
type ColorOption struct {
	Color    s.Color
	Label    string
	Disabled bool
}

type ColorPickerProps struct {
	Label, Description string
	// AlignSelf positions the control across its parent's axis; zero is Start.
	AlignSelf s.Alignment
	// Nil uses DefaultColorOptions; an empty slice shows no presets.
	Colors       []ColorOption
	ColorsSource func() []ColorOption
	// Custom adds an equally sized rainbow well before the presets. It opens
	// MyGo's ColorPicker in a window-local popover, including alpha and hex input.
	Custom       bool
	CustomSource func() bool
	CustomLabel  string
	Shape        ColorSwatchShape
	ShapeSource  func() ColorSwatchShape
	// SwatchSize is in DIPs; zero uses 48. Outlines scale with the swatch.
	// Spacing defaults to 24; a pointer permits an explicit zero. Invalid
	// dimensions fall back to the defaults.
	SwatchSize                      float32
	Spacing                         *float32
	SwatchSizeSource, SpacingSource func() float32
	Disabled, Invalid               bool
	DisabledSource                  func() bool
	OnValueChange                   func(s.Color)
}

// DefaultColorOptions returns an independent copy of the reference palette.
func DefaultColorOptions() []ColorOption {
	return []ColorOption{
		{Color: s.Hex("#193cb8"), Label: "Blue"},
		{Color: s.Hex("#6e11b0"), Label: "Purple"},
		{Color: s.Hex("#8a0194"), Label: "Magenta"},
		{Color: s.Hex("#a50036"), Label: "Red"},
		{Color: s.Hex("#973c00"), Label: "Orange"},
		{Color: s.Hex("#016630"), Label: "Green"},
		{Color: s.Hex("#005f78"), Label: "Teal"},
		{Color: s.Hex("#e7e5e4"), Label: "White"},
	}
}

type colorPickerOptionKey struct {
	color      s.Color
	occurrence int
}

type colorPickerPart uint8

const (
	colorPickerCustom colorPickerPart = iota
	colorPickerPresets
	colorPickerPanel
)

type colorPickerSwatch struct {
	element ui.Element
	color   func() s.Color
	custom  bool
}

// ColorPicker selects a caller-owned RGBA color. Presets are native radios:
// arrows/Home/End select, disabled options are skipped, and Tab enters at the
// selected preset. Custom is a separate native keyboard target. Selection is
// never cleared by clicking it again. Changed and OnValueChange report edits
// once in the input frame, including edits made in MyGo's picker.
func ColorPicker(value *ui.Signal[s.Color], p ColorPickerProps) ui.Element {
	if value == nil {
		panic("control: ColorPicker requires color state")
	}
	c := ui.Current()
	tokens := theme.TokensReader()
	fieldInvalid := fieldInvalidSource()
	invalid := func() bool { return p.Invalid || fieldInvalid() }
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	custom := func() bool { return p.Custom || p.CustomSource != nil && p.CustomSource() }
	size := func() float32 {
		value := p.SwatchSize
		if p.SwatchSizeSource != nil {
			value = p.SwatchSizeSource()
		}
		if value > 0 && finiteNumber(float64(value)) {
			return value
		}
		return 48
	}
	spacing := func() float32 {
		value := float32(24)
		if p.SpacingSource != nil {
			value = p.SpacingSource()
		} else if p.Spacing != nil {
			value = *p.Spacing
		}
		if value >= 0 && finiteNumber(float64(value)) {
			return value
		}
		return 24
	}
	shape := func() ColorSwatchShape {
		if p.ShapeSource != nil {
			return p.ShapeSource()
		}
		return p.Shape
	}
	defaults := DefaultColorOptions()
	colors := ui.NewMemoFunc(func() []ColorOption {
		options := p.Colors
		if p.ColorsSource != nil {
			options = p.ColorsSource()
		}
		if options == nil {
			return defaults
		}
		return options
	}, slices.Equal)
	label := p.Label
	if label == "" {
		label = "Color"
	}
	root := ui.Row().Style(s.AlignSelf(max(s.Start, p.AlignSelf)), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Gap(spacing), s.Align(s.Start)).Role(ui.RoleGroup).Label(label).Description(p.Description).
		Disabled(disabled).DimDisabled(false).Invalid(invalid)
	open := ui.NewSignal(false)
	ui.Watch(disabled, func(off, _ bool) {
		if off {
			open.Set(false)
		}
	})
	changed := func() {
		root.SetChanged()
		if p.OnValueChange != nil {
			p.OnValueChange(value.Peek())
		}
	}
	root.Children(func() {
		ui.Show(custom, func() {
			ui.OnCleanup(func() { open.Set(false) })
			name := p.CustomLabel
			if name == "" {
				name = "Custom color"
			}
			hex := func() string { return colorPickerHex(value.Get()) }
			well := ui.ButtonBase().Key(colorPickerCustom).Role(ui.RoleColorWell).
				Label(name).Description(hex).Value(hex)
			well.OnClick(func() { open.Set(!open.Peek()) })
			well.DrawOver(func(p *ui.Painter, _ ui.Rect) {
				if p.Disabled() && open.Peek() {
					c.Post(func() {
						if well.Valid() {
							open.Set(false)
						}
					})
				}
			})
			ui.PopoverBase(well, open, func(panel ui.Element) {
				panel.Key(colorPickerPanel).Label(name).Style(s.Direction(s.Vertical), s.Padding(12), s.BorderWidth(1),
					s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, .18)}), s.Dynamic(func() s.Attr {
						t := tokens()
						return s.Of(s.Radius(t.RadiusLG()), s.Background(t.Popover), s.TextColor(t.PopoverForeground), s.BorderColor(t.Border))
					}))
				ui.ColorPicker(value).OnChange(changed)
			}, ui.Placement{Side: ui.SideBottom, Offset: 8})
			customSelected := func() bool {
				chosen := value.Get()
				for _, option := range colors.Get() {
					if option.Color == chosen {
						return false
					}
				}
				return true
			}
			styleColorSwatch(colorPickerSwatch{element: well, custom: true, color: value.Get}, customSelected, size, shape, invalid)

		})
		ui.Show(func() bool { return len(colors.Get()) > 0 }, func() {
			type preset struct {
				key    colorPickerOptionKey
				option ColorOption
			}
			list := ui.NewMemoFunc(func() []preset {
				options := colors.Get()
				presets := make([]preset, 0, len(options))
				occurrences := map[s.Color]int{}
				for _, option := range options {
					key := colorPickerOptionKey{option.Color, occurrences[option.Color]}
					occurrences[option.Color]++
					presets = append(presets, preset{key, option})
				}
				return presets
			}, slices.Equal)
			ui.RadioGroup(func() {
				ui.ForStore(list.Get, func(row preset) colorPickerOptionKey { return row.key }, func(row *ui.Store[preset]) {
					color := row.Peek().option.Color
					hex := colorPickerHex(color)
					radio := ui.RadioBase(value, color).Label(func() string {
						if name := row.Get().option.Label; name != "" {
							return name
						}
						return hex
					}).Description(hex).Disabled(func() bool { return row.Get().option.Disabled }).OnChange(changed)
					styleColorSwatch(colorPickerSwatch{element: radio, color: func() s.Color { return color }},
						func() bool { return value.Get() == color }, size, shape, invalid)
				})
			}).Key(colorPickerPresets).
				Style(s.Direction(s.Horizontal), s.Wrap(true), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Shrink(1), s.Gap(spacing)).
				Label(label).FocusGroup(ui.Horizontal).Orientation(ui.Horizontal)
		})
	})
	return root
}

func colorPickerHex(color s.Color) string {
	if color.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", color.R, color.G, color.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", color.R, color.G, color.B, color.A)
}

func styleColorSwatch(swatch colorPickerSwatch, selected func() bool, size func() float32, shape func() ColorSwatchShape, invalid func() bool) {
	tokens := theme.TokensReader()
	corner := func() float32 {
		switch shape() {
		case ColorSwatchSquare:
			return 0
		case ColorSwatchCircle:
			return size() / 2
		default:
			return size() * 7 / 24
		}
	}
	e := swatch.element.Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Padding(0), s.Radius(corner), s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Cursor(s.CursorPointer)).FocusRing(false).
		DimDisabled(false).Invalid(invalid)
	e.Style(s.Disabled(s.Opacity(.5), s.Cursor(s.CursorNotAllowed)))
	type paintState struct {
		color             s.Color
		selected, focused bool
	}
	state := ui.NewMemo(func() paintState {
		return paintState{swatch.color(), selected(), e.FocusVisible()}
	})
	ui.Effect(func() {
		state.Get()
		tokens()
		invalid()
		e.Repaint()
	})
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		appearance := state.Peek()
		t, size, radius := tokens(), size(), corner()
		swatchColor := appearance.color
		color := theme.Composite(swatchColor, t.Background)
		ring := color
		if theme.Contrast(ring, t.Background) < 1.5 {
			ring = t.Foreground
		}
		if !swatch.custom && swatchColor.A < 255 {
			color = theme.Composite(swatchColor, s.RGB(230, 230, 230))
		}
		foreground := s.RGB(255, 255, 255)
		if theme.Contrast(s.RGB(0, 0, 0), color) > theme.Contrast(foreground, color) {
			foreground = s.RGB(0, 0, 0)
		}
		outline := func(amount, width float32, color s.Color) {
			// The reference outline is sized for a 48-DIP swatch.
			width *= size / 48
			// Expand the fill's snapped edges by whole pixels so opposite
			// sides of the ring stay equally far from the swatch.
			scale := p.Scale()
			pixel := func(dip float32) float32 { return float32(math.Round(float64(dip * scale))) }
			padding := pixel(amount * size / 48)
			left, top := pixel(r.X), pixel(r.Y)
			right, bottom := pixel(r.X+r.W), pixel(r.Y+r.H)
			bounds := ui.Rect{
				X: (left - padding) / scale,
				Y: (top - padding) / scale,
				W: (right - left + 2*padding) / scale,
				H: (bottom - top + 2*padding) / scale,
			}
			rad := radius
			if rad > 0 {
				rad += padding / scale
			}
			p.Border(bounds, color, width, rad)
		}
		if appearance.selected {
			outline(7, 4, ring)
		}
		if appearance.focused {
			outline(11, 2, t.FocusRingColor())
		}
		if invalid() {
			outline(7, 2, t.Destructive)
		}
		if swatch.custom {
			p.FillConicGradient(r, ui.ConicGradient{Stops: []ui.GradientStop{
				{Color: s.Hex("#ef4444"), At: 0}, {Color: s.Hex("#facc15"), At: 1.0 / 6},
				{Color: s.Hex("#22c55e"), At: 2.0 / 6}, {Color: s.Hex("#06b6d4"), At: 3.0 / 6},
				{Color: s.Hex("#3b82f6"), At: 4.0 / 6}, {Color: s.Hex("#a855f7"), At: 5.0 / 6},
				{Color: s.Hex("#ef4444"), At: 1},
			}}, radius)
			p.FillRadialGradient(r, ui.RadialGradient{Stops: []ui.GradientStop{
				{Color: s.RGBA(255, 255, 255, .9), At: 0}, {Color: s.Transparent, At: 1},
			}}, radius)
			if appearance.selected {
				d := size * .6
				p.Fill(ui.Rect{X: r.X + (size-d)/2, Y: r.Y + (size-d)/2, W: d, H: d}, color, d/2)
			}
		} else {
			p.Fill(r, t.Background, radius)
			if swatchColor.A < 255 {
				// Clip edge cells with the same rounded bounds as the swatch.
				// A checker gradient stays within those bounds without extra nodes.
				p.FillConicGradient(r, ui.ConicGradient{Stops: []ui.GradientStop{
					{Color: s.RGB(255, 255, 255), At: 0}, {Color: s.RGB(255, 255, 255), At: .25},
					{Color: s.RGB(204, 204, 204), At: .25}, {Color: s.RGB(204, 204, 204), At: .5},
					{Color: s.RGB(255, 255, 255), At: .5}, {Color: s.RGB(255, 255, 255), At: .75},
					{Color: s.RGB(204, 204, 204), At: .75}, {Color: s.RGB(204, 204, 204), At: 1},
				}}, radius)
			}
			p.Fill(r, swatchColor, radius)
		}
		if appearance.selected {
			d := min(float32(24), size*.5)
			p.Icon(check, ui.Rect{X: r.X + (size-d)/2, Y: r.Y + (size-d)/2, W: d, H: d}, foreground)
		}
	})
}
