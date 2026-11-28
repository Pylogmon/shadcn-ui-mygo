package display

import (
	"math"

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
	Padding *float32
	// ContentWidth bounds the header/content, default 384 DIPs.
	ContentWidth float32
}

type EmptySlots struct {
	// Header replaces the whole media/title/description header when non-nil.
	// The other matching callbacks replace their props. Content follows header.
	Header, Media, Title, Description, Content func(*ui.Context)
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

func Empty(c *ui.Context, p EmptyProps) ui.Element { return EmptyWith(c, p, EmptySlots{}) }

// EmptyWith lays out a centered, bounded media/header and arbitrary native
// content. An empty state is not automatically a live region; callers can
// intentionally choose Status on the returned element when it announces news.
func EmptyWith(c *ui.Context, p EmptyProps, slots EmptySlots) ui.Element {
	t := theme.TokensOf(c)
	s := emptyStyleOf(t.Style)
	padding := s.padding
	if p.Padding != nil && emptyFinite(*p.Padding) {
		padding = max(0, *p.Padding)
	}
	width := p.ContentWidth
	if width <= 0 || !emptyFinite(width) {
		width = 384
	}
	root := ui.Column(c).FillWidth().Grow(1).MinWidth(0).AlignItems(ui.Center).Justify(ui.Center).Gap(16).Padding(padding).
		Radius(t.Radius * s.radius).BorderColor(t.Border).BorderStyle(ui.BorderDashed).TextColor(t.Foreground).
		FontSize(theme.ControlFontSize(c, s.font, 0)).LineHeight(s.contentLine).TextAlign(ui.Center)
	if p.Bordered {
		root.Border(1, t.Border)
	}
	if p.Muted {
		root.Background(t.Muted)
	}
	if p.Label != "" {
		root.Role(ui.RoleGroup).Label(p.Label)
	}
	root.Children(func() {
		if slots.Header != nil || slots.Media != nil || p.Icon != nil || slots.Title != nil || p.Title != "" || slots.Description != nil || p.Description != "" {
			EmptyHeader(c.Key(emptyHeaderKey), func(child *ui.Context) {
				if slots.Header != nil {
					slots.Header(child)
					return
				}
				if slots.Media != nil || p.Icon != nil {
					EmptyMedia(child.Key(emptyMediaKey), EmptyMediaProps{Variant: p.MediaVariant, Icon: p.Icon, Content: slots.Media})
				}
				if slots.Title != nil || p.Title != "" {
					s.title(child, ui.Column(child.Key(emptyTitleKey)).FillWidth().MinWidth(0).AlignItems(ui.Center)).Children(func() {
						if slots.Title != nil {
							slots.Title(child)
						} else {
							EmptyTitle(child, p.Title)
						}
					})
				}
				if slots.Description != nil || p.Description != "" {
					ui.Column(child.Key(emptyDescriptionKey)).FillWidth().MinWidth(0).AlignItems(ui.Center).TextColor(t.MutedForeground).LineHeight(1.625).Children(func() {
						if slots.Description != nil {
							slots.Description(child)
						} else {
							EmptyDescription(child, p.Description)
						}
					})
				}
			}).MaxWidth(width)
		}
		if slots.Content != nil || p.Action != nil {
			EmptyContent(c.Key(emptyContentKey), func(child *ui.Context) {
				if slots.Content != nil {
					slots.Content(child)
				}
				if p.Action != nil {
					p.Action()
				}
			}).MaxWidth(width)
		}
	})
	return root
}

func EmptyHeader(c *ui.Context, content func(*ui.Context)) ui.Element {
	s := emptyStyleOf(theme.TokensOf(c).Style)
	return ui.Column(c).FillWidth().MaxWidth(384).MinWidth(0).AlignItems(ui.Center).Gap(s.headerGap).TextAlign(ui.Center).Children(func() {
		if content != nil {
			content(c)
		}
	})
}

type EmptyMediaProps struct {
	Variant EmptyMediaVariant
	Icon    *ui.SVG
	// Label names an icon or a group of custom media. Custom content keeps its
	// accessible children; an unnamed simple Icon is decorative by default.
	Label      string
	Decorative bool
	Content    func(*ui.Context)
}

func EmptyMedia(c *ui.Context, p EmptyMediaProps) ui.Element {
	t := theme.TokensOf(c)
	s := emptyStyleOf(t.Style)
	iconSize := float32(24)
	root := ui.Box(c).Shrink(0).Center().Margin(0, 0, 8, 0)
	if p.Variant == EmptyMediaIcon {
		iconSize = s.icon
		root.Size(s.mediaSize, s.mediaSize).Radius(t.Radius * s.mediaRadius).Background(t.Muted).TextColor(t.Foreground)
	}
	decorative := p.Decorative || p.Label == "" && p.Icon != nil && p.Content == nil
	if decorative {
		root.IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false)
	} else if p.Label != "" {
		role := ui.RoleImage
		if p.Content != nil {
			role = ui.RoleGroup
		}
		root.Role(role).Label(p.Label)
	}
	root.Children(func() {
		ui.Box(c).Center().Children(func() {
			if p.Content != nil {
				p.Content(c)
			} else if p.Icon != nil {
				ui.Icon(c, p.Icon).Size(iconSize, iconSize).AccessHidden(true)
			}
		})
	})
	return root
}

func EmptyTitle(c *ui.Context, title string) ui.Element {
	s := emptyStyleOf(theme.TokensOf(c).Style)
	caption := title
	if s.uppercase {
		caption = cases.Upper(language.Make(c.Locale())).String(title)
	}
	return s.title(c, ui.Text(c, caption).Label(title).TextAlign(ui.Center))
}

func (s emptyStyle) title(c *ui.Context, e ui.Element) ui.Element {
	font := theme.ControlFontSize(c, s.titleFont, 0)
	return theme.StyleHeading(c, e.FontSize(font).LineHeight(s.titleLine).FontWeight(s.titleWeight).LetterSpacing(font*s.tracking))
}

func EmptyDescription(c *ui.Context, description string) ui.Element {
	t := theme.TokensOf(c)
	s := emptyStyleOf(t.Style)
	return ui.Text(c, description).FontSize(theme.ControlFontSize(c, s.font, 0)).LineHeight(1.625).
		Margin(s.descriptionTop, 0, 0, 0).TextColor(t.MutedForeground).TextAlign(ui.Center)
}

func EmptyContent(c *ui.Context, content func(*ui.Context)) ui.Element {
	s := emptyStyleOf(theme.TokensOf(c).Style)
	return ui.Column(c).FillWidth().MaxWidth(384).MinWidth(0).AlignItems(ui.Center).Gap(s.contentGap).
		FontSize(theme.ControlFontSize(c, s.font, 0)).LineHeight(s.contentLine).TextAlign(ui.Center).Children(func() {
		if content != nil {
			content(c)
		}
	})
}
