// Package control implements shadcn's form and action components for MyGo.
// State is owned by the caller; native MyGo controls provide focus, keyboard,
// clipboard, and accessibility behavior.
package control

import (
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
	Variant Variant
	Size    Size
	// Color overrides Default, Outline, Soft, Link and Ghost colors, including
	// hover and focus feedback. Nil uses theme styles; Secondary ignores it.
	// Colored text is derived separately from the unmodified fill/border accent.
	Color *ui.Color
	// Surface overrides the carrying background for contrast calculation.
	// Nil inherits the enclosing library/theme.WithSurface scope.
	Surface *ui.Color
	// FontSize overrides the theme/Size font in unscaled DIPs. Zero inherits.
	FontSize          float32
	Disabled, Invalid bool
	// Loading exposes busy state, replaces the leading icon with a spinner and
	// suppresses activation without changing the accessible label.
	Loading bool
	// Icon is optional; icon-only buttons should also set Label.
	Icon  *ui.SVG
	Label string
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

func Button(c *ui.Context, label string, p ButtonProps) ui.Element {
	return StyleButton(c, ui.ButtonBase(c), label, p)
}

// StyleButton also styles a native menu or dialog trigger without replacing its behavior.
func StyleButton(c *ui.Context, b ui.Element, label string, p ButtonProps) ui.Element {
	return styleButton(c, b, label, p, false)
}

func styleButton(c *ui.Context, b ui.Element, label string, p ButtonProps, addon bool) ui.Element {
	m, style, _ := applyButtonSurface(c, b, b, p, addon)
	caption := label
	if buttonStyleProfiles[style].uppercase {
		caption = cases.Upper(language.Make(c.Locale())).String(label)
		if p.Label == "" && label != "" {
			b.Label(label)
		}
	}
	b.Children(func() {
		if p.Loading {
			indicator.Spinner(c, indicator.Props{Decorative: true, Size: m.icon})
		} else if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(m.icon, m.icon)
		}
		if caption != "" {
			text := ui.Text(c, caption).SingleLine()
			if buttonHasRTLText(caption) {
				// Shape RTL runs without re-breaking at their measured width.
				// A constrained button still clips the caption to its own box.
				text.NoWrap().ClipX()
			}
			if p.Variant == Link && (style == theme.ButtonSera || b.Hovered() && !p.Disabled && !p.Loading) {
				text.Underline().UnderlineOffset(4)
			}
		}
	})
	return registerButtonGroupItem(c, b, groupItem{outline: p.Variant == Outline})
}

// StyleButtonSurface applies button appearance to a composed surface using a
// native target's input state. The caller builds its own content. The returned
// height, icon size and content gap are in DIPs.
func StyleButtonSurface(c *ui.Context, surface, target ui.Element, p ButtonProps) (height, iconSize, gap float32) {
	m, _, height := applyButtonSurface(c, surface, target, p, false)
	return height, m.icon, m.gap
}

func applyButtonSurface(c *ui.Context, b, target ui.Element, p ButtonProps, addon bool) (buttonStyleSize, theme.ButtonStyle, float32) {
	t := theme.TokensOf(c)
	style := t.EffectiveButtonStyle()
	profile := buttonStyleProfiles[style]
	m := profile.size(p.Size)
	radius := t.Radius * m.radiusScale
	if m.radiusMax > 0 {
		radius = min(radius, m.radiusMax)
	}
	if addon {
		m, radius = inputGroupButtonMetrics(t, p.Size, m, radius)
	}
	font := theme.ControlFontSize(c, m.font, p.FontSize)
	// Compact profiles use the space left by their default line as padding.
	padding := min(8, max(0, m.height-m.font*m.lineHeight))
	h := max(m.height, font*m.lineHeight+padding)
	motion.ApplyTransition(c, b.Height(h).PaddingX(m.padding).Gap(m.gap).Radius(radius).FontSize(font).LineHeight(m.lineHeight).FontWeight(500).
		AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
		Disabled(p.Disabled || p.Loading).Busy(p.Loading).Invalid(p.Invalid).FocusRing(false))
	iconOnly := p.Size == Icon || p.Size == IconExtraSmall || p.Size == IconSmall || p.Size == IconLarge
	if !iconOnly && (p.Icon != nil || p.Loading) {
		b.PaddingStart(m.leading)
	}
	accent := t.Primary
	if p.Color != nil {
		accent = *p.Color
	}
	customColor := p.Color != nil && p.Variant != Secondary
	bg, fg, border := t.Primary, t.PrimaryForeground, ui.Transparent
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
			bg, fg, border = ui.Transparent, accent, accent
		}
	case Ghost:
		bg, fg = ui.Transparent, t.Foreground
		if customColor {
			fg = accent
		}
	case Soft:
		bg, fg = accent.Alpha(.1), accent
		if t.Dark {
			bg = accent.Alpha(.2)
		}
	case Link:
		bg, fg = ui.Transparent, accent
	}
	if !target.IsDisabled() && (target.Hovered() || target.Pressed()) {
		switch p.Variant {
		case Outline, Ghost:
			if customColor {
				bg = accent.Alpha(.1)
				if t.Dark {
					bg = accent.Alpha(.2)
				}
			} else if p.Variant == Outline {
				bg, border = buttonOutline(t, style, true)
			} else {
				bg, fg = t.Muted, t.Foreground
				if t.Dark {
					bg = t.Muted.Alpha(.5)
				}
			}
		case Soft:
			bg = accent.Alpha(.2)
			if t.Dark {
				bg = accent.Alpha(.3)
			}
		case Link:
		case Secondary:
			bg = theme.Mix(t.Secondary, t.Foreground, .05)
		default:
			bg = bg.Alpha(.8)
		}
	}
	surface := theme.ResolveSurface(c, p.Surface)
	if p.Variant == Soft || p.Variant == Link || customColor && (p.Variant == Ghost || p.Variant == Outline) {
		quiet, active := ui.Transparent, ui.Transparent
		if p.Variant != Link {
			tint := float32(.1)
			if t.Dark {
				tint = .2
			}
			active = accent.Alpha(tint)
			if p.Variant == Soft {
				quiet, active = active, accent.Alpha(tint+.1)
			}
		}
		backgrounds := []ui.Color{theme.Composite(bg, surface), theme.Composite(quiet, surface), theme.Composite(active, surface)}
		fg = theme.ReadableForeground(c, accent, backgrounds...)
		for _, background := range backgrounds {
			if theme.Contrast(theme.Composite(fg, background), background) < 4.5 {
				// Opposite-polarity custom surfaces cannot share readable text.
				// Show their state fill immediately using the native transition.
				b.Transition(ui.ElementTransition{Duration: -1, Colors: true})
			}
		}
	}
	if customColor && p.Variant == Default {
		// Choose readable text against the fill composited over the theme page.
		fill := theme.Composite(bg, surface)
		fg = ui.RGB(255, 255, 255)
		if theme.Contrast(ui.RGB(0, 0, 0), fill) > theme.Contrast(fg, fill) {
			fg = ui.RGB(0, 0, 0)
		}
	}
	b.Background(bg).TextColor(fg).Border(1, border)
	if style == theme.ButtonVega && p.Variant == Outline && !customColor {
		b.Shadow(0, 1, 2, 0, ui.RGB(0, 0, 0).Alpha(.05))
	}
	if p.Invalid {
		dangerBorder, alpha := t.Destructive, float32(.2)
		if t.Dark {
			dangerBorder, alpha = dangerBorder.Alpha(.5), .4
		}
		b.Border(1, dangerBorder).Shadow(0, 0, 0, profile.ringWidth, t.Destructive.Alpha(alpha))
	}
	if target.FocusVisible() {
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
		if c.Preferences().HighContrast && !p.Invalid {
			border, ring = t.Ring, t.Ring.Alpha(.5)
		}
		b.Border(1, border).Shadow(0, 0, 0, profile.ringWidth, ring)
	}
	if iconOnly {
		b.Width(h)
	}
	if p.Label != "" {
		b.Label(p.Label)
	}
	if profile.uppercase {
		b.FontWeight(600).LetterSpacing(font * .1)
	}
	if p.Disabled {
		b.DimDisabled(false).Opacity(.5).Cursor(ui.CursorNotAllowed)
	}
	if p.Loading {
		b.Cursor(ui.CursorWait)
	}
	return m, style, h
}

func buttonOutline(t *theme.Tokens, style theme.ButtonStyle, active bool) (fill, border ui.Color) {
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
		return ui.Transparent, border
	case theme.ButtonLuma, theme.ButtonRhea, theme.ButtonSera:
		if t.Dark {
			if active {
				return t.Input.Alpha(.3), border
			}
			return ui.Transparent, border
		}
		if style == theme.ButtonSera {
			fill = ui.Transparent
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
