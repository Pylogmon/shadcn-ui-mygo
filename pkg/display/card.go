package display

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type CardSize uint8

const (
	CardDefault CardSize = iota
	CardSmall
)

type CardProps struct {
	Label string
	Size  CardSize
	// Spacing overrides the active style's size-specific padding and slot gap.
	// SpacingSource takes precedence when the layout changes while mounted.
	Spacing       float32
	SpacingSource func() float32
	// HeaderBorder and FooterBorder insert full-width dividers, with the
	// corresponding inner spacing supplied by CardWith.
	HeaderBorder, FooterBorder bool
	// ContentBleed lets tables/images reach the side edges of the card.
	ContentBleed bool
	// MediaBottom places Media after Footer, flush with the bottom edge.
	MediaBottom bool
}

type CardSlots struct {
	Title, Description string
	// Header replaces the title/description stack, while Action remains at
	// the logical end. All callbacks receive the card's own child context.
	Header, Action func()
	Media, Content func()
	Footer         func()
}

// CardWith lays out padded compound slots, actions and edge-to-edge media.
// Card supplies uniform padding for a single content slot.
func CardWith(p CardProps, slots CardSlots) ui.Element {
	tokens := theme.TokensReader()
	look := func() cardStyle { return cardStyleOf(tokens().Style) }
	gap := func() float32 { return look().headerGap }
	spacing := func() float32 {
		gap := p.Spacing
		if p.SpacingSource != nil {
			gap = p.SpacingSource()
		}
		if gap > 0 && finite(float64(gap)) {
			return gap
		}
		if p.Size == CardSmall {
			return look().smallSpacing
		}
		return look().spacing
	}
	padding := func(edges func() (top, sides, bottom bool)) mygostyle.Attr {
		return mygostyle.Dynamic(func() mygostyle.Attr {
			top, sides, bottom := edges()
			gap := spacing()
			var y1, x, y2 float32
			if top {
				y1 = gap
			}
			if sides {
				x = gap
			}
			if bottom {
				y2 = gap
			}
			return mygostyle.Padding(y1, x, y2, x)
		})
	}
	root := cardSurface(tokens).Style(mygostyle.Gap(spacing), mygostyle.Overflow(mygostyle.Clip), padding(func() (bool, bool, bool) {
		return slots.Media == nil || p.MediaBottom, false, (slots.Media == nil || !p.MediaBottom) && (slots.Footer == nil || !look().fittedFooter)
	}))
	if p.Label != "" {
		root.Role(ui.RoleGroup).Label(p.Label)
	}
	root.Children(func() {
		theme.WithSurfaceFrom(func() mygostyle.Color { return tokens().Card }, func() {
			media := func() {
				ui.Box().Key("media").Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Overflow(mygostyle.Clip)).Children(func() { slots.Media() })
			}
			if slots.Media != nil && !p.MediaBottom {
				media()
			}
			if slots.Header != nil || slots.Title != "" || slots.Description != "" || slots.Action != nil {
				ui.Column().Key("header").Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(func() {
					header := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0),
						padding(func() (bool, bool, bool) { return false, true, p.HeaderBorder }), mygostyle.Gap(gap), mygostyle.Align(mygostyle.Start))
					header.Children(func() {
						if slots.Header != nil || slots.Title != "" || slots.Description != "" {
							ui.Column().Key("heading").Style(mygostyle.Basis(0), mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
								if slots.Header != nil {
									slots.Header()
								} else {
									if slots.Title != "" {
										CardTitle(slots.Title, p.Size)
									}
									if slots.Description != "" {
										CardDescription(slots.Description)
									}
								}
							})
						} else {
							ui.Box().Key("heading").Style(mygostyle.Grow(1))
						}
						if slots.Action != nil {
							CardAction(func() { slots.Action() })
						}
					})
					if p.HeaderBorder {
						Separator(false)
					}
				})
			}
			if slots.Content != nil {
				body := ui.Column().Key("content").Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(12))
				if !p.ContentBleed {
					body.Style(padding(func() (bool, bool, bool) { return false, true, false }))
				}
				body.Children(func() { slots.Content() })
			}
			if slots.Footer != nil {
				footerShell := ui.Column().Key("footer").Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0))
				footerFill := func() mygostyle.Color {
					if look().mutedFooter {
						return tokens().Muted.Alpha(.5)
					}
					return mygostyle.Transparent
				}
				footerShell.Style(mygostyle.Background(footerFill), mygostyle.Dynamic(func() mygostyle.Attr {
					shape := look()
					if !shape.mutedFooter {
						return mygostyle.Of()
					}
					radius := shape.corner(tokens())
					return mygostyle.Radius(0, 0, radius, radius)
				}))
				footerShell.Children(func() {
					ui.Show(func() bool { return p.FooterBorder || look().fittedFooter }, func() { Separator(false) })
					footer := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), padding(func() (bool, bool, bool) {
						fitted := look().fittedFooter
						return fitted || p.FooterBorder, true, fitted
					}), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center))
					footer.Children(func() { theme.WithSurfaceFrom(footerFill, slots.Footer) })
				})
			}
			if slots.Media != nil && p.MediaBottom {
				media()
			}
		})
	})
	return root
}

func CardTitle(title string, size ...CardSize) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	scale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) })
	look := func() cardStyle { return cardStyleOf(tokens().Style) }
	e := ui.Text(func() string {
		if look().uppercase {
			return cases.Upper(language.Make(c.Locale())).String(title)
		}
		return title
	}).Label(title).Style(mygostyle.Dynamic(func() mygostyle.Attr {
		shape := look()
		font := shape.titleFont * scale
		if len(size) > 0 && size[0] == CardSmall {
			font = shape.smallTitleFont * scale
		}
		attrs := []mygostyle.Attr{mygostyle.FontSize(font), mygostyle.LineHeight(shape.titleLine), mygostyle.FontWeight(mygostyle.Weight(shape.titleWeight))}
		if shape.uppercase {
			attrs = append(attrs, mygostyle.LetterSpacing(font*.05))
		}
		return mygostyle.Of(attrs...)
	}))
	return theme.StyleHeading(e)
}

func CardDescription(description string) ui.Element {
	tokens := theme.TokensReader()
	scale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) })
	return ui.Text(description).Style(mygostyle.Dynamic(func() mygostyle.Attr {
		t := tokens()
		shape := cardStyleOf(t.Style)
		return mygostyle.Of(mygostyle.FontSize(shape.bodyFont*scale), mygostyle.LineHeight(shape.descriptionLine), mygostyle.TextColor(t.MutedForeground))
	}))
}

func CardAction(content func()) ui.Element {
	return ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Gap(8), mygostyle.AlignSelf(mygostyle.Start)).Children(func() {
		if content != nil {
			content()
		}
	})
}
