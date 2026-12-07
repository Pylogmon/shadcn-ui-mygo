// Package control implements shadcn's form and action components for MyGo.
// State is owned by the caller; native MyGo controls provide focus, keyboard,
// clipboard, and accessibility behavior.
package control

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/bidi"
)

type Variant uint8

const (
	Default Variant = iota
	Secondary
	Outline
	Ghost
	Soft
	Link
)

type Size uint8

const (
	DefaultSize Size = iota
	Small
	Large
	Icon
	ExtraSmall
	IconExtraSmall
	IconSmall
	IconLarge
)

type ButtonProps struct {
	Variant       Variant
	VariantSource func() Variant
	Size          Size
	// Color overrides Default, Outline, Soft, Link and Ghost colors, including
	// hover and focus feedback. Nil uses theme styles; Secondary ignores it.
	// Colored text is derived separately from the unmodified fill/border accent.
	Color       *s.Color
	ColorSource func() *s.Color
	// Surface overrides the carrying background for contrast calculation.
	// Nil inherits the enclosing library/theme.WithSurface scope.
	Surface *s.Color
	// FontSize overrides the theme/Size font in unscaled DIPs. Zero inherits.
	FontSize                      float32
	Disabled, Invalid             bool
	DisabledSource, InvalidSource func() bool
	// Loading exposes busy state, replaces the leading icon with a spinner and
	// suppresses activation without changing the accessible label.
	Loading       bool
	LoadingSource func() bool
	// Icon is optional; icon-only buttons should also set Label.
	Icon       *ui.SVG
	IconSource func() *ui.SVG
	Label      string
}

func (p ButtonProps) variant() Variant {
	if p.VariantSource != nil {
		return p.VariantSource()
	}
	return p.Variant
}

func (p ButtonProps) isLoading() bool {
	return p.Loading || p.LoadingSource != nil && p.LoadingSource()
}

func (p ButtonProps) isDisabled() bool {
	return p.Disabled || p.DisabledSource != nil && p.DisabledSource()
}

func (p ButtonProps) isInvalid() bool {
	return p.Invalid || p.InvalidSource != nil && p.InvalidSource()
}

func metrics(size Size) (height, padding float32) {
	switch size {
	case Small:
		return 32, 10
	case Large:
		return 40, 10
	case ExtraSmall:
		return 24, 8
	case IconExtraSmall:
		return 24, 0
	case IconSmall:
		return 32, 0
	case IconLarge:
		return 40, 0
	case Icon:
		return 36, 0
	default:
		return 36, 10
	}
}

func Button(label string, p ButtonProps) ui.Element {
	return StyleButton(ui.ButtonBase(), label, p)
}

// StyleButton also styles a native menu or dialog trigger without replacing its behavior.
func StyleButton(b ui.Element, label string, p ButtonProps) ui.Element {
	return styleButton(b, label, p, false)
}

func styleButton(b ui.Element, label string, p ButtonProps, addon bool) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	applyButtonSurface(b, b, p, addon)
	caption := func() string {
		if buttonStyleProfiles[tokens().EffectiveButtonStyle()].uppercase {
			return cases.Upper(language.Make(c.Locale())).String(label)
		}
		return label
	}
	if p.Label == "" && label != "" {
		b.Label(label)
	}
	var hovered *ui.Signal[bool]
	if p.Variant == Link || p.VariantSource != nil {
		hovered = ui.NewSignal(false)
		b.OnHover(hovered.Set)
	}
	b.Children(func() {
		if p.Icon != nil || p.IconSource != nil || p.Loading || p.LoadingSource != nil {
			icon := func() float32 {
				m, _ := buttonDimensions(tokens(), p, addon)
				return m.icon
			}
			type graphic struct {
				loading bool
				icon    *ui.SVG
			}
			ui.DynamicOn(func() graphic {
				if p.isLoading() {
					return graphic{loading: true}
				}
				source := p.Icon
				if p.IconSource != nil {
					source = p.IconSource()
				}
				return graphic{icon: source}
			}, func(current graphic) {
				if current.loading {
					indicator.Spinner(indicator.Props{Decorative: true}).Style(s.Width(icon), s.Height(icon))
				} else if current.icon != nil {
					ui.Icon(current.icon).Style(s.Width(icon), s.Height(icon))
				}
			})
		}
		if label != "" {
			text := ui.Text(caption).Style(s.SingleLine(true))
			if buttonHasRTLText(label) {
				// Shape RTL runs without re-breaking at their measured width.
				// A constrained button still clips the caption to its own box.
				text.Style(s.NoWrap(true), s.Overflow(s.ClipX))
			}
			if hovered != nil {
				text.Style(s.Underline(func() bool {
					return p.variant() == Link && (tokens().EffectiveButtonStyle() == theme.ButtonSera || hovered.Get() && !p.isDisabled() && !p.isLoading())
				}), s.UnderlineOffset(4))
			}
		}
	})
	return registerButtonGroupItem(b, groupItem{outlineSource: func() bool { return p.variant() == Outline }})
}

// StyleButtonSurface applies button appearance to a composed surface using a
// native target's input state. The caller builds its own content. The returned
// height, icon size and content gap are in DIPs.
func StyleButtonSurface(surface, target ui.Element, p ButtonProps) (height, iconSize, gap float32) {
	readMetrics := applyButtonSurface(surface, target, p, false)
	metrics := ui.Untrack(readMetrics)
	m, height := metrics.size, metrics.height
	return height, m.icon, m.gap
}

func buttonDimensions(t *theme.Tokens, p ButtonProps, addon bool) (buttonStyleSize, float32) {
	m := buttonStyleProfiles[t.EffectiveButtonStyle()].size(p.Size)
	radius := t.Radius * m.radiusScale
	if m.radiusMax > 0 {
		radius = min(radius, m.radiusMax)
	}
	if addon {
		m, radius = inputGroupButtonMetrics(t, p.Size, m, radius)
	}
	return m, radius
}

type buttonSurfaceMetrics struct {
	size   buttonStyleSize
	height float32
}

func applyButtonSurface(b, target ui.Element, p ButtonProps, addon bool) func() buttonSurfaceMetrics {
	c := ui.Current()
	tokens := theme.TokensReader()
	scale := theme.ControlFontSize(1, 0)
	override := theme.ControlFontSize(0, p.FontSize)
	fontHeight := func(m buttonStyleSize) (font, height float32) {
		font = m.font * scale
		if override > 0 {
			font = override
		}
		padding := min(8, max(0, m.height-m.font*m.lineHeight))
		return font, max(m.height, font*m.lineHeight+padding)
	}
	motion.ApplyTransition(b.Style(s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
		Disabled(func() bool { return p.isDisabled() || p.isLoading() }).Busy(p.isLoading).Invalid(p.isInvalid).FocusRing(false))
	iconOnly := p.Size == Icon || p.Size == IconExtraSmall || p.Size == IconSmall || p.Size == IconLarge
	var active func() bool
	if b != target {
		over, pressed := ui.NewSignal(false), ui.NewSignal(false)
		target.OnHover(over.Set).OnPress(pressed.Set)
		active = func() bool { return over.Get() || pressed.Get() }
	}
	surface := theme.ResolveSurfaceFrom(p.Surface)
	b.Style(s.Dynamic(func() s.Attr {
		t := tokens()
		look := t.EffectiveButtonStyle()
		m, radius := buttonDimensions(t, p, addon)
		font, height := fontHeight(m)
		current := p
		current.Variant = p.variant()
		if p.ColorSource != nil {
			current.Color = p.ColorSource()
		}
		current.Invalid = p.isInvalid()
		current.Disabled, current.Loading = p.isDisabled(), p.isLoading()
		attrs := []s.Attr{s.Height(height), s.Padding(0, m.padding, 0, m.padding), s.Gap(m.gap), s.Radius(radius), s.FontSize(font), s.LineHeight(m.lineHeight), s.FontWeight(500),
			buttonColors(current, t, look, c.Preferences().HighContrast, surface(), active, target.FocusVisible)}
		if iconOnly {
			attrs = append(attrs, s.Width(height))
		} else if current.Icon != nil || current.Loading {
			attrs = append(attrs, s.PaddingStart(m.leading))
		}
		if buttonStyleProfiles[look].uppercase {
			attrs = append(attrs, s.FontWeight(600), s.LetterSpacing(font*.1))
		}
		return s.Of(attrs...)
	}))
	if p.Label != "" {
		b.Label(p.Label)
	}
	b.Style(s.When(p.isDisabled, s.Cursor(s.CursorNotAllowed)), s.When(p.isLoading, s.Cursor(s.CursorWait)))
	return func() buttonSurfaceMetrics {
		m, _ := buttonDimensions(tokens(), p, addon)
		_, height := fontHeight(m)
		return buttonSurfaceMetrics{m, height}
	}
}

func buttonColors(p ButtonProps, t *theme.Tokens, style theme.ButtonStyle, highContrast bool, surface s.Color, active, focused func() bool) s.Attr {
	profile := buttonStyleProfiles[style]
	var attrs []s.Attr
	accent := t.Primary
	if p.Color != nil {
		accent = *p.Color
	}
	customColor := p.Color != nil && p.Variant != Secondary
	bg, fg, border := t.Primary, t.PrimaryForeground, s.Transparent
	switch p.Variant {
	case Default:
		if customColor {
			bg = accent
		}
	case Secondary:
		bg, fg = t.Secondary, t.SecondaryForeground
	case Outline:
		bg, border = buttonOutline(t, style, false)
		fg = t.Foreground
		if customColor {
			bg, fg, border = s.Transparent, accent, accent
		}
	case Ghost:
		bg, fg = s.Transparent, t.Foreground
		if customColor {
			fg = accent
		}
	case Soft:
		bg, fg = accent.Alpha(.1), accent
		if t.Dark {
			bg = accent.Alpha(.2)
		}
	case Link:
		bg, fg = s.Transparent, accent
	}
	hoverBG, hoverBorder := bg, border
	switch p.Variant {
	case Outline, Ghost:
		if customColor {
			hoverBG = accent.Alpha(.1)
			if t.Dark {
				hoverBG = accent.Alpha(.2)
			}
		} else if p.Variant == Outline {
			hoverBG, hoverBorder = buttonOutline(t, style, true)
		} else if t.Dark {
			hoverBG = t.Muted.Alpha(.5)
		} else {
			hoverBG = t.Muted
		}
	case Soft:
		hoverBG = accent.Alpha(.2)
		if t.Dark {
			hoverBG = accent.Alpha(.3)
		}
	case Link:
	case Secondary:
		hoverBG = theme.Mix(t.Secondary, t.Foreground, .05)
	default:
		hoverBG = bg.Alpha(.8)
	}
	hoverFG := fg
	if p.Variant == Soft || p.Variant == Link || customColor && (p.Variant == Ghost || p.Variant == Outline) {
		quiet := theme.Composite(bg, surface)
		active := theme.Composite(hoverBG, surface)
		minimum := float64(4.5)
		if highContrast {
			minimum = 7
		}
		fg = theme.ReadableForegroundOn(accent, highContrast, quiet, active)
		hoverFG = fg
		if theme.Contrast(theme.Composite(fg, active), active) < minimum {
			hoverFG = theme.EnsureContrast(accent, active, minimum)
			attrs = append(attrs, ui.Animate(nil))
		}
	}
	if customColor && p.Variant == Default {
		contrastText := func(color s.Color) s.Color {
			fill := theme.Composite(color, surface)
			black, white := s.RGB(0, 0, 0), s.RGB(255, 255, 255)
			if theme.Contrast(black, fill) > theme.Contrast(white, fill) {
				return black
			}
			return white
		}
		fg, hoverFG = contrastText(bg), contrastText(hoverBG)
	}
	attrs = append(attrs, s.Background(bg), s.TextColor(fg), s.BorderWidth(1), s.BorderColor(border))
	if !p.Disabled && !p.Loading {
		feedback := s.Of(s.Background(hoverBG), s.TextColor(hoverFG), s.BorderColor(hoverBorder))
		if active == nil {
			attrs = append(attrs, s.Hover(feedback), s.Pressed(feedback))
		} else {
			attrs = append(attrs, s.When(active, feedback))
		}
	}
	if style == theme.ButtonVega && p.Variant == Outline && !customColor {
		attrs = append(attrs, s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(.05)}))
	}
	if p.Invalid {
		dangerBorder, alpha := t.Destructive, float32(.2)
		if t.Dark {
			dangerBorder, alpha = dangerBorder.Alpha(.5), .4
		}
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(dangerBorder), s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: profile.ringWidth, Color: t.Destructive.Alpha(alpha)}))
	}
	if !p.Disabled && !p.Loading {
		ring := t.Ring.Alpha(profile.ringAlpha)
		border = t.Ring
		if p.Variant == Soft || customColor || p.Invalid {
			color := accent
			if p.Invalid {
				color = t.Destructive
			}
			ring = color.Alpha(.2)
			border = color.Alpha(.4)
			if t.Dark {
				ring = color.Alpha(.4)
			}
		}
		if highContrast && !p.Invalid {
			border, ring = t.Ring, t.Ring.Alpha(.5)
		}
		shadow := s.BoxShadow{Spread: profile.ringWidth, Color: ring}
		focusShadow := s.Shadow(shadow)
		if p.Invalid {
			focusShadow = s.Shadow(shadow, shadow)
		}
		focusStyle := s.Of(s.BorderColor(border), focusShadow)
		if active == nil {
			attrs = append(attrs, s.FocusVisible(focusStyle))
		} else {
			attrs = append(attrs, s.When(focused, focusStyle))
		}
	}
	return s.Of(attrs...)
}

func buttonOutline(t *theme.Tokens, style theme.ButtonStyle, active bool) (fill, border s.Color) {
	fill, border = t.Background, t.Border
	switch style {
	case theme.ButtonMaia:
		if active {
			return t.Input.Alpha(.5), border
		}
		return t.Input.Alpha(.3), border
	case theme.ButtonMira:
		if active {
			return t.Input.Alpha(.5), border
		}
		if t.Dark {
			return t.Input.Alpha(.3), border
		}
		return s.Transparent, border
	case theme.ButtonLuma, theme.ButtonRhea, theme.ButtonSera:
		if t.Dark {
			if active {
				return t.Input.Alpha(.3), border
			}
			return s.Transparent, border
		}
		if style == theme.ButtonSera {
			fill = s.Transparent
		}
	default:
		if t.Dark {
			if active {
				return t.Input.Alpha(.5), t.Input
			}
			return t.Input.Alpha(.3), t.Input
		}
	}
	if active {
		fill = t.Muted
	}
	return fill, border
}

func buttonHasRTLText(label string) bool {
	for _, r := range label {
		properties, _ := bidi.LookupRune(r)
		switch properties.Class() {
		case bidi.R, bidi.AL:
			return true
		}
	}
	return false
}
