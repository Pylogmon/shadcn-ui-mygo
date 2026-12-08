package display

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type EmptyMediaVariant uint8

const (
	EmptyMediaDefault EmptyMediaVariant = iota
	EmptyMediaIcon
)

type EmptyProps struct {
	Title, Description string
	// Action retains the original callback API, following typed Content.
	Action          func()
	Label           string
	Icon            *ui.SVG
	MediaVariant    EmptyMediaVariant
	Bordered, Muted bool
	// Padding accepts an explicit zero; nil uses the current style's insets.
	Padding       *float32
	PaddingSource func() float32
	// ContentWidth bounds the header/content, default 384 DIPs.
	ContentWidth float32
}

type EmptySlots struct {
	// Header replaces the whole media/title/description header when non-nil.
	// The other matching callbacks replace their props. Content follows header.
	Header, Media, Title, Description, Content func()
}

type emptySlotKey uint8

const (
	emptyHeaderKey emptySlotKey = iota
	emptyMediaKey
	emptyTitleKey
	emptyDescriptionKey
	emptyContentKey
)

func emptyFinite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

func Empty(p EmptyProps) ui.Element { return EmptyWith(p, EmptySlots{}) }

// EmptyWith lays out a centered, bounded media/header and arbitrary native
// content. An empty state is not automatically a live region; callers can
// intentionally choose Status on the returned element when it announces news.
func EmptyWith(p EmptyProps, slots EmptySlots) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	s := emptyStyleOf(t.Style)
	padding := func() float32 {
		value := s.padding
		if p.PaddingSource != nil {
			value = p.PaddingSource()
		} else if p.Padding != nil {
			value = *p.Padding
		}
		if !emptyFinite(value) {
			return s.padding
		}
		return max(0, value)
	}
	width := p.ContentWidth
	if width <= 0 || !emptyFinite(width) {
		width = 384
	}
	root := ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Justify(style.Center), style.Gap(16), style.Padding(padding), style.Radius(t.Radius*s.radius), style.BorderColor(t.Border), style.BorderStyle(style.Dashed), style.TextColor(t.Foreground), style.FontSize(ui.Untrack(func() float32 { return theme.ControlFontSize(s.font, 0) })), style.LineHeight(s.contentLine), style.TextAlign(style.Center))
	if p.Bordered {
		root.Style(style.BorderWidth(1), style.BorderColor(t.Border))
	}
	if p.Muted {
		root.Style(style.Background(t.Muted))
	}
	if p.Label != "" {
		root.Role(ui.RoleGroup).Label(p.Label)
	}
	root.Children(func() {
		if slots.Header != nil || slots.Media != nil || p.Icon != nil || slots.Title != nil || p.Title != "" || slots.Description != nil || p.Description != "" {
			EmptyHeader(func() {
				if slots.Header != nil {
					slots.Header()
					return
				}
				if slots.Media != nil || p.Icon != nil {
					EmptyMedia(EmptyMediaProps{Variant: p.MediaVariant, Icon: p.Icon, Content: slots.Media}).Key(emptyMediaKey)
				}
				if slots.Title != nil || p.Title != "" {
					s.title(ui.Column().Key(emptyTitleKey).Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center))).Children(func() {
						if slots.Title != nil {
							slots.Title()
						} else {
							EmptyTitle(p.Title)
						}
					})
				}
				if slots.Description != nil || p.Description != "" {
					ui.Column().Key(emptyDescriptionKey).Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.TextColor(t.MutedForeground), style.LineHeight(1.625)).Children(func() {
						if slots.Description != nil {
							slots.Description()
						} else {
							EmptyDescription(p.Description)
						}
					})
				}
			}).Key(emptyHeaderKey).Style(style.MaxWidth(width))
		}
		if slots.Content != nil || p.Action != nil {
			EmptyContent(func() {
				if slots.Content != nil {
					slots.Content()
				}
				if p.Action != nil {
					p.Action()
				}
			}).Key(emptyContentKey).Style(style.MaxWidth(width))
		}
	})
	return root
}

func EmptyHeader(content func()) ui.Element {
	s := emptyStyleOf(ui.Untrack(theme.TokensOf).Style)
	return ui.Column().Style(style.Width(style.Fill), style.MaxWidth(384), style.MinWidth(0), style.Align(style.Center), style.Gap(s.headerGap), style.TextAlign(style.Center)).Children(func() {
		if content != nil {
			content()
		}
	})
}

type EmptyMediaProps struct {
	Variant EmptyMediaVariant
	Icon    *ui.SVG
	// Label names an icon or a group of custom media. Custom content keeps its
	// accessible children; an unnamed simple Icon is decorative by default.
	Label            string
	Decorative       bool
	DecorativeSource func() bool
	Content          func()
}

func EmptyMedia(p EmptyMediaProps) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	s := emptyStyleOf(t.Style)
	iconSize := float32(24)
	root := ui.Box().Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Margin(0, 0, 8, 0))
	if p.Variant == EmptyMediaIcon {
		iconSize = s.icon
		root.Style(style.Width(s.mediaSize), style.Height(s.mediaSize), style.Radius(t.Radius*s.mediaRadius), style.Background(t.Muted), style.TextColor(t.Foreground))
	}
	decorative := func() bool {
		return p.Decorative || p.DecorativeSource != nil && p.DecorativeSource() || p.Label == "" && p.Icon != nil && p.Content == nil
	}
	root.IgnoreInput(decorative).AccessHidden(decorative).Disabled(decorative).DimDisabled(false)
	if p.Label != "" {
		role := ui.RoleImage
		if p.Content != nil {
			role = ui.RoleGroup
		}
		root.Role(role).Label(p.Label)
	}
	root.Children(func() {
		ui.Box().Style(style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			if p.Content != nil {
				p.Content()
			} else if p.Icon != nil {
				ui.Icon(p.Icon).Style(style.Width(iconSize), style.Height(iconSize)).AccessHidden(true)
			}
		})
	})
	return root
}

func EmptyTitle(title string) ui.Element {
	c := ui.Current()
	s := emptyStyleOf(ui.Untrack(theme.TokensOf).Style)
	caption := title
	if s.uppercase {
		caption = cases.Upper(language.Make(c.Locale())).String(title)
	}
	return s.title(ui.Text(caption).Label(title).Style(style.TextAlign(style.Center)))
}

func (s emptyStyle) title(e ui.Element) ui.Element {
	font := ui.Untrack(func() float32 { return theme.ControlFontSize(s.titleFont, 0) })
	return theme.StyleHeading(e.Style(style.FontSize(font), style.LineHeight(s.titleLine), style.FontWeight(style.Weight(s.titleWeight)), style.LetterSpacing(font*s.tracking)))
}

func EmptyDescription(description string) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	s := emptyStyleOf(t.Style)
	return ui.Text(description).Style(style.FontSize(ui.Untrack(func() float32 { return theme.ControlFontSize(s.font, 0) })), style.LineHeight(1.625), style.Margin(s.descriptionTop, 0, 0, 0), style.TextColor(t.MutedForeground), style.TextAlign(style.Center))
}

func EmptyContent(content func()) ui.Element {
	s := emptyStyleOf(ui.Untrack(theme.TokensOf).Style)
	return ui.Column().Style(style.Width(style.Fill), style.MaxWidth(384), style.MinWidth(0), style.Align(style.Center), style.Gap(s.contentGap), style.FontSize(ui.Untrack(func() float32 { return theme.ControlFontSize(s.font, 0) })), style.LineHeight(s.contentLine), style.TextAlign(style.Center)).Children(func() {
		if content != nil {
			content()
		}
	})
}
