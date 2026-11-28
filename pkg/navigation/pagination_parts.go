package navigation

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// PaginationNav builds the native navigation landmark for explicit page lists.
func PaginationNav(c *ui.Context, label string, content func(*ui.Context)) ui.Element {
	if label == "" {
		label = "Pagination"
	}
	root := ui.Row(c).MinWidth(0).MaxWidthPercent(100).Justify(ui.Center).Role(ui.RoleNavigation).Label(label)
	if content != nil {
		root.Children(func() { content(c) })
	}
	return root
}

func PaginationContent(c *ui.Context, content func(*ui.Context)) ui.Element {
	style := routeStyleOf(theme.TokensOf(c).Style)
	list := ui.Row(c).MinWidth(0).MaxWidthPercent(100).Wrap().Gap(style.pageGap).AlignItems(ui.Center).Role(ui.RoleList)
	if content != nil {
		list.Children(func() { content(c) })
	}
	return list
}

func PaginationItem(c *ui.Context, content func(*ui.Context)) ui.Element {
	item := ui.Box(c).Shrink(0).MinWidth(0).MaxWidthPercent(100).Role(ui.RoleListItem)
	if content != nil {
		item.Children(func() { content(c) })
	}
	return item
}

func PaginationEllipsis(c *ui.Context) ui.Element {
	style := routeStyleOf(theme.TokensOf(c).Style)
	return ui.Box(c).Size(style.pageEllipsis, style.pageEllipsis).Shrink(0).Center().IgnoreInput(true).AccessHidden(true).Children(func() {
		ui.Icon(c, outlined.MoreHoriz()).Size(style.pageDots, style.pageDots)
	})
}

type PaginationLinkProps struct {
	URL, Label       string
	Active, Disabled bool
	// Size overrides the default button size for a compound item. Nil uses
	// square controls for short page numbers and compact previous/next.
	Size *control.Size
	// Compact removes the previous/next text while retaining the accessible
	// label. AlwaysShowText overrides automatic compact sizing below 640 DIPs.
	Compact, AlwaysShowText bool
	// Content replaces the non-interactive visual. The native link or button
	// still owns focus and reports activation through the returned Changed().
	Content func(*ui.Context)
}

type paginationControlKind uint8

const (
	paginationNumber paginationControlKind = iota
	paginationPrevious
	paginationNext
)

// PaginationLink uses a native Link when URL is provided, and a native Button
// for application-owned actions. Each activation sets Changed on the result.
func PaginationLink(c *ui.Context, text string, p PaginationLinkProps) ui.Element {
	outer, _ := paginationControl(c, paginationNumber, text, p)
	return outer
}

func PaginationPrevious(c *ui.Context, text string, p PaginationLinkProps) ui.Element {
	outer, _ := paginationControl(c, paginationPrevious, text, p)
	return outer
}

func PaginationNext(c *ui.Context, text string, p PaginationLinkProps) ui.Element {
	outer, _ := paginationControl(c, paginationNext, text, p)
	return outer
}

func paginationControl(c *ui.Context, kind paginationControlKind, text string, p PaginationLinkProps) (outer, target ui.Element) {
	label := p.Label
	arrow := float32(0)
	switch kind {
	case paginationPrevious:
		arrow = 90
		if text == "" {
			text = "Previous"
		}
		if label == "" {
			label = "Go to previous page"
		}
	case paginationNext:
		arrow = -90
		if text == "" {
			text = "Next"
		}
		if label == "" {
			label = "Go to next page"
		}
	default:
		if label == "" {
			label = text
		}
	}
	if c.Direction() == ui.RightToLeft {
		arrow = -arrow
	}
	width, _ := c.Size()
	compact := p.Compact || !p.AlwaysShowText && width < 640
	t := theme.TokensOf(c)
	style := routeStyleOf(t.Style)
	size := control.DefaultSize
	if kind == paginationNumber && utf8.RuneCountInString(text) <= 3 || kind != paginationNumber && compact {
		size = control.Icon
	}
	if p.Size != nil {
		size = *p.Size
	}
	iconOnly := size == control.Icon || size == control.IconExtraSmall || size == control.IconSmall || size == control.IconLarge
	variant := control.Ghost
	if p.Active {
		variant = control.Outline
	}
	caption := text
	if t.EffectiveButtonStyle() == theme.ButtonSera {
		caption = cases.Upper(language.Make(c.Locale())).String(text)
	}
	if p.URL == "" {
		outer = ui.ButtonBase(c)
		target = outer
	} else {
		outer = ui.Row(c).Role(ui.RoleNone)
	}
	outer.Children(func() {
		if p.URL != "" {
			target = ui.Link(c, "", p.URL).Absolute().Left(-1).Top(-1).Right(-1).Bottom(-1).Background(ui.Transparent).TextColor(ui.Transparent)
		}
		target.Label(label).Disabled(p.Disabled).DimDisabled(false).FocusRing(false).Cursor(ui.CursorPointer)
		height, icon, gap := control.StyleButtonSurface(c, outer, target, control.ButtonProps{Size: size, Variant: variant, Disabled: target.IsDisabled()})
		outer.MinWidth(height).MaxWidthPercent(100)
		if !iconOnly {
			if kind == paginationPrevious {
				outer.PaddingStart(style.pageArrowPadding)
			} else if kind == paginationNext {
				outer.PaddingEnd(style.pageArrowPadding)
			}
		}
		ui.Row(c).MinWidth(0).Gap(gap).AlignItems(ui.Center).IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true).Children(func() {
			if p.Content != nil {
				p.Content(c)
				return
			}
			if kind == paginationPrevious {
				indicator.ChevronDown(c).Size(icon, icon).FontSize(icon).Rotate(arrow)
			}
			if kind == paginationNumber || !compact && !iconOnly {
				ui.Text(c, caption).MinWidth(0).SingleLine().ClipX()
			}
			if kind == paginationNext {
				indicator.ChevronDown(c).Size(icon, icon).FontSize(icon).Rotate(arrow)
			}
		})
	})
	if p.Active {
		target.Current(ui.CurrentPage)
	}
	if target.Clicked() && !target.IsDisabled() {
		outer.SetChanged()
	}
	return outer, target
}
