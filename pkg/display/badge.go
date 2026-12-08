package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/linkevent"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type BadgeVariant int

const (
	BadgeDefault BadgeVariant = iota
	BadgeSecondary
	BadgeOutline
	BadgeSoft
	BadgeGhost
	BadgeLink
)

type BadgeProps struct {
	// AlignSelf positions the whole badge across its parent's axis; zero is Start.
	AlignSelf s.Alignment
	Variant   BadgeVariant
	// Color overrides BadgeDefault, BadgeOutline, BadgeSoft, BadgeLink and
	// BadgeGhost colors, including hover and focus feedback. Nil uses theme
	// styles; BadgeSecondary ignores it.
	Color       *s.Color
	ColorSource func() *s.Color
	// Surface overrides the carrying background; nil inherits its surface scope.
	Surface *s.Color
	// InheritForeground lets inert Outline/Ghost/Link content share its parent
	// action's state foreground, including icons and custom visual slots.
	InheritForeground  bool
	Label, Description string
	Icon, EndIcon      *ui.SVG
	// Leading and Trailing replace their icons inside style-sized visual slots.
	// Content replaces text. Callbacks build non-interactive content; provide
	// Label when their meaning differs from text or no text is supplied.
	Leading, Trailing, Content func()
	// Button requests a native button. URL requests a native Link instead;
	// BadgeLink by itself is only a visual variant, like upstream's span.
	Button                                    bool
	URL                                       string
	Disabled, Invalid, Busy                   bool
	DisabledSource, InvalidSource, BusySource func() bool
	// Handle binds the real button/link, including the Link in a compound badge.
	Handle *ui.Element
	// OnActivate and the returned Element.Changed are alternative action
	// notification paths. URL links also use MyGo's native URL/router action.
	OnActivate func()
}

type badgeSlotKey uint8

const (
	badgeVisual badgeSlotKey = iota
	badgeLeading
	badgeContent
	badgeTrailing
	badgeTarget
)

// Badge is the non-interactive, content-sized legacy entry point.
func Badge(text string, variant BadgeVariant) ui.Element {
	return BadgeWith(text, BadgeProps{Variant: variant})
}

// BadgeWith supports the shared styles, visual slots and native button/link
// composition. Its returned element styles the whole badge; Changed reports a
// primary activation. Handle identifies the actual focus target of a URL badge.
func BadgeWith(text string, p BadgeProps) ui.Element {
	c := ui.Current()
	tokens := theme.TokensSource()
	if tokens == nil {
		initial := theme.TokensOf()
		tokens = func() *theme.Tokens { return initial }
	}
	look := func() badgeStyle { return badgeStyleOf(tokens().Style) }
	scale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) })
	iconSize := s.Dynamic(func() s.Attr {
		size := look().icon
		return s.Of(s.Width(size), s.Height(size))
	})
	label := p.Label
	if label == "" {
		label = text
	}
	interactive := p.Button || p.OnActivate != nil || p.URL != ""
	var root, target ui.Element
	if p.URL == "" && interactive {
		root = ui.ButtonBase().Role(ui.RoleButton)
		target = root
	} else {
		root = ui.Row()
		if p.URL == "" {
			root.Role(ui.RoleText)
		} else {
			root.Role(ui.RoleNone)
		}
	}
	busy := func() bool { return p.Busy || p.BusySource != nil && p.BusySource() }
	invalid := func() bool { return p.Invalid || p.InvalidSource != nil && p.InvalidSource() }
	disabled := func() bool {
		return p.Disabled || p.DisabledSource != nil && p.DisabledSource() || interactive && busy()
	}
	motion.ApplyTransition(root.Style(s.AlignSelf(max(s.Start, p.AlignSelf)), s.NoShrink(true), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center)).
		Label(label).Description(p.Description).Disabled(disabled).DimDisabled(false).Busy(busy).Invalid(invalid).FocusRing(false))
	start, end := p.Icon != nil || p.Leading != nil, p.EndIcon != nil || p.Trailing != nil
	root.Style(s.Dynamic(func() s.Attr {
		style := look()
		font := style.font * scale
		attrs := []s.Attr{s.Radius(style.radius(tokens().Radius)), s.Gap(style.gap), s.Padding(style.paddingY, style.paddingX), s.FontSize(font), s.LineHeight(style.line), s.FontWeight(s.Weight(style.weight))}
		if style.height > 0 {
			attrs = append(attrs, s.Height(style.height+max(0, (font-style.font)*style.line)))
		} else {
			attrs = append(attrs, s.LetterSpacing(font*.1))
		}
		if start {
			attrs = append(attrs, s.PaddingStart(style.iconSide))
		}
		if end {
			attrs = append(attrs, s.PaddingEnd(style.iconSide))
		}
		return s.Of(attrs...)
	}))
	buildContent := func() {
		if start {
			ui.Box().Key(badgeLeading).Style(iconSize, s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				if p.Leading != nil {
					p.Leading()
				} else {
					ui.Icon(p.Icon).Style(iconSize)
				}
			})
		}
		if p.Content != nil {
			ui.Row().Key(badgeContent).Style(s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center)).Children(func() { p.Content() })
		} else if text != "" {
			ui.Text(func() string {
				if look().textOnly {
					return cases.Upper(language.Make(c.Locale())).String(text)
				}
				return text
			}).Key(badgeContent).Style(s.SingleLine(true))
		}
		if end {
			ui.Box().Key(badgeTrailing).Style(iconSize, s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				if p.Trailing != nil {
					p.Trailing()
				} else {
					ui.Icon(p.EndIcon).Style(iconSize)
				}
			})
		}
	}
	root.Children(func() {
		if p.URL != "" {
			// MyGo Link owns native URL/router navigation and keyboard semantics.
			// Link is text-only, so visuals occupy a separate inert sibling row.
			target = ui.Link("", p.URL).Key(badgeTarget).Label(label).Description(p.Description).Style(s.Position(s.Absolute), s.Left(-1), s.Top(-1), s.Right(-1), s.Bottom(-1), s.SingleLine(true)).
				Disabled(disabled).DimDisabled(false).Busy(busy).Invalid(invalid).FocusRing(false)
		}
		ui.Row().Key(badgeVisual).Style(s.Gap(func() float32 { return look().gap }), s.Align(s.Center)).IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true).Children(buildContent)
	})
	if p.Handle != nil && target.Valid() {
		target.Ref(p.Handle)
	}
	if target.Valid() {
		target.Style(s.Cursor(s.CursorPointer))
	}
	badgeAppearance(root, target, p, tokens, disabled, invalid)
	if target.Valid() {
		activate := func() {
			if disabled() {
				return
			}
			root.SetChanged()
			if p.OnActivate != nil {
				p.OnActivate()
			}
		}
		if p.URL != "" {
			linkevent.Observe(target, activate)
		} else {
			target.OnClick(activate)
		}
	}
	return root
}

func badgeAppearance(root, target ui.Element, p BadgeProps, tokens func() *theme.Tokens, disabled, invalid func() bool) {
	c := ui.Current()
	// Read the native palette while the badge is being built in its theme
	// scope. Retained style bindings can run outside that scope on hover.
	native := ui.Untrack(c.Theme)
	carryingSurface := theme.ResolveSurfaceFrom(nil)
	interactive := target.Valid()
	hover, pressed := ui.NewSignal(false), ui.NewSignal(false)
	if interactive {
		target.OnHover(hover.Set).OnPress(pressed.Set)
		target.Style(s.When(disabled, s.Cursor(s.CursorNotAllowed)))
	} else {
		root.OnHover(hover.Set)
	}
	root.Style(s.When(disabled, s.Opacity(.5)), s.Dynamic(func() s.Attr {
		t := tokens()
		look := badgeStyleOf(t.Style)
		color := p.Color
		if p.ColorSource != nil {
			color = p.ColorSource()
		}
		if color != nil && color.Themed() {
			color = new(native.Resolve(*color))
		}
		surface := carryingSurface()
		if p.Surface != nil {
			surface = theme.Composite(native.Resolve(*p.Surface), surface)
		}
		hot := !disabled() && (hover.Get() || pressed.Get())
		highContrast := c.Preferences().HighContrast
		attrs := []s.Attr{badgeColors(t, surface, interactive, p.Variant, color, look, hot, p.InheritForeground, highContrast)}
		bad := invalid()
		if bad {
			if look.border > 0 {
				attrs = append(attrs, s.BorderWidth(look.border), s.BorderColor(t.Destructive))
			} else {
				attrs = append(attrs, s.Shadow(s.BoxShadow{Spread: 1, Color: t.Destructive.Alpha(.4)}))
			}
		}
		if interactive && !t.DisableFocusRings {
			ring, border := t.Ring.Alpha(.5), t.Ring
			if p.Variant == BadgeSoft || color != nil && p.Variant != BadgeSecondary || bad {
				accent := t.Primary
				if color != nil {
					accent = *color
				}
				if bad {
					accent = t.Destructive
				}
				ring, border = accent.Alpha(.2), accent.Alpha(.4)
				if t.Dark {
					ring = accent.Alpha(.4)
				}
			}
			if highContrast && !bad {
				border, ring = t.Ring, t.Ring.Alpha(.5)
			}
			attrs = append(attrs, s.When(target.FocusVisible, s.BorderWidth(look.border), s.BorderColor(border), s.Shadow(s.BoxShadow{Spread: 3, Color: ring})))
		}
		return s.Of(attrs...)
	}))
}

func badgeColors(t *theme.Tokens, surface s.Color, interactive bool, variant BadgeVariant, color *s.Color, style badgeStyle, hovered, inheritForeground, highContrast bool) s.Attr {
	var instant bool
	accent := t.Primary
	if color != nil {
		accent = *color
	}
	customColor := color != nil && variant != BadgeSecondary
	bg, fg, border := t.Primary, t.PrimaryForeground, s.Transparent
	switch variant {
	case BadgeDefault:
		if customColor {
			bg = accent
		}
	case BadgeSecondary:
		bg, fg = t.Secondary, t.SecondaryForeground
	case BadgeOutline:
		bg, fg, border = s.Transparent, t.Foreground, t.Border
		if t.Dark {
			bg = t.Input.Alpha(style.darkOutlineFill)
		} else {
			bg = t.Input.Alpha(style.outlineFill)
		}
		if customColor {
			bg, fg, border = s.Transparent, accent, accent
		}
	case BadgeSoft:
		bg, fg = accent.Alpha(.1), accent
		if t.Dark {
			bg = accent.Alpha(.2)
		}
	case BadgeGhost:
		bg, fg = s.Transparent, t.Foreground
		if customColor {
			fg = accent
		}
	case BadgeLink:
		bg, fg = s.Transparent, accent
	}

	if hovered {
		switch variant {
		case BadgeGhost:
			if customColor {
				bg = accent.Alpha(.1)
				if t.Dark {
					bg = accent.Alpha(.2)
				}
			} else {
				bg, fg = t.Muted, t.MutedForeground
				if t.Dark {
					bg = t.Muted.Alpha(.5)
				}
			}
		case BadgeLink:
			// MyGo offsets from the native font's baseline. Four DIPs puts
			// the line outside this 20-DIP pill's clip with system fonts;
			// one DIP keeps it visible. Inherit decoration through the whole
			// visual subtree so custom text has the same hover behavior.

		default:
			if interactive {
				switch variant {
				case BadgeOutline:
					if customColor {
						bg = accent.Alpha(.1)
						if t.Dark {
							bg = accent.Alpha(.2)
						}
					} else {
						bg, fg = t.Muted, t.MutedForeground
					}
				case BadgeSoft:
					bg = accent.Alpha(.2)
					if t.Dark {
						bg = accent.Alpha(.3)
					}
				case BadgeSecondary:
					bg = t.Secondary.Alpha(.8)
				default:
					bg = bg.Alpha(.8)
				}
			}
		}
	}
	if style.textOnly {
		bg, border = s.Transparent, s.Transparent
		fg = t.Foreground
		if variant == BadgeSoft || customColor {
			fg = accent
		} else if variant == BadgeSecondary || variant == BadgeGhost {
			fg = t.MutedForeground
		}
		if hovered {
			if variant == BadgeSecondary || variant == BadgeGhost && !customColor {
				if interactive || variant == BadgeGhost {
					fg = t.Foreground
				}
			} else if interactive && (variant == BadgeDefault || variant == BadgeOutline || variant == BadgeSoft) {
				fg = fg.Alpha(.7)
			}
		}
		if variant == BadgeSoft || customColor {
			fg = theme.ReadableForegroundOn(fg, highContrast, surface)
		}
	} else if variant == BadgeSoft || variant == BadgeLink || customColor && (variant == BadgeGhost || variant == BadgeOutline) {
		quiet, active := s.Transparent, s.Transparent
		if variant != BadgeLink {
			tint := float32(.1)
			if t.Dark {
				tint = .2
			}
			active = accent.Alpha(tint)
			if variant == BadgeSoft {
				quiet, active = active, accent.Alpha(tint+.1)
			}
		}
		if !interactive && variant != BadgeGhost {
			active = quiet
		}
		backgrounds := []s.Color{theme.Composite(bg, surface), theme.Composite(quiet, surface), theme.Composite(active, surface)}
		fg = theme.ReadableForegroundOn(accent, highContrast, backgrounds...)
		for _, background := range backgrounds {
			if theme.Contrast(theme.Composite(fg, background), background) < 4.5 {
				instant = true
			}
		}
	}
	if !style.textOnly && customColor && variant == BadgeDefault {
		// Choose readable text against the fill composited over the theme page.
		fill := theme.Composite(bg, surface)
		fg = s.RGB(255, 255, 255)
		if theme.Contrast(s.RGB(0, 0, 0), fill) > theme.Contrast(fg, fill) {
			fg = s.RGB(0, 0, 0)
		}
	}
	attrs := []s.Attr{s.Background(bg), s.BorderWidth(style.border), s.BorderColor(border)}
	if !inheritForeground || variant != BadgeOutline && variant != BadgeGhost && variant != BadgeLink {
		attrs = append(attrs, s.TextColor(fg))
	}
	if instant {
		attrs = append(attrs, ui.Animate(nil))
	}
	if hovered && variant == BadgeLink {
		attrs = append(attrs, s.Underline(true), s.UnderlineOffset(1))
	}
	return s.Of(attrs...)
}
