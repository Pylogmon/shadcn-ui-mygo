package navigation

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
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
	list := ui.Row(c).MinWidth(0).MaxWidthPercent(100).Wrap().Gap(4).AlignItems(ui.Center).Role(ui.RoleList)
	if content != nil {
		list.Children(func() { content(c) })
	}
	return list
}

func PaginationItem(c *ui.Context, content func(*ui.Context)) ui.Element {
	item := ui.Box(c).Shrink(0).Role(ui.RoleListItem)
	if content != nil {
		item.Children(func() { content(c) })
	}
	return item
}

func PaginationEllipsis(c *ui.Context) ui.Element {
	return ui.Box(c).Size(36, 36).Shrink(0).Center().IgnoreInput(true).AccessHidden(true).Children(func() {
		ui.Icon(c, outlined.MoreHoriz()).Size(16, 16).FontSize(16)
	})
}

type PaginationLinkProps struct {
	URL, Label       string
	Active, Disabled bool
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
	if p.URL == "" {
		outer = ui.ButtonBase(c)
		target = outer
	} else {
		outer = ui.Row(c).Role(ui.RoleNone)
	}
	motion.ApplyTransition(c, outer.Height(36).MinWidth(36).PaddingX(10).Gap(6).AlignItems(ui.Center).Justify(ui.Center).
		Radius(t.RadiusMD()).Border(1, ui.Transparent).FontSize(14).FontWeight(500).TextColor(t.Foreground))
	if kind == paginationNumber && utf8.RuneCountInString(text) <= 3 || kind != paginationNumber && compact {
		outer.Width(36).PaddingX(0)
	} else if kind == paginationPrevious {
		outer.PaddingStart(8)
	} else if kind == paginationNext {
		outer.PaddingEnd(8)
	}
	outer.Children(func() {
		if p.URL != "" {
			target = ui.Link(c, "", p.URL).Absolute().Left(-1).Top(-1).Right(-1).Bottom(-1).Background(ui.Transparent).TextColor(ui.Transparent)
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true).Children(func() {
			if p.Content != nil {
				p.Content(c)
				return
			}
			if kind == paginationPrevious {
				indicator.ChevronDown(c).Rotate(arrow)
			}
			if kind == paginationNumber || !compact {
				ui.Text(c, text).SingleLine()
			}
			if kind == paginationNext {
				indicator.ChevronDown(c).Rotate(arrow)
			}
		})
	})
	target.Label(label).Disabled(p.Disabled).DimDisabled(false).FocusRing(false).Cursor(ui.CursorPointer)
	hover := t.Muted
	if t.Dark {
		hover = hover.Alpha(.5)
	}
	if p.Active {
		target.Current(ui.CurrentPage)
		outer.Border(1, t.Border).Background(t.Background)
		outer.Shadow(0, 1, 2, 0, ui.RGB(0, 0, 0).Alpha(.05))
		if t.Dark {
			outer.BorderColor(t.Input).Background(t.Input.Alpha(.3))
			hover = t.Input.Alpha(.5)
		}
	}
	if target.IsDisabled() {
		outer.Opacity(.5)
	} else {
		if target.Hovered() || target.Pressed() {
			outer.Background(hover)
		}
		if target.FocusVisible() {
			outer.BorderColor(t.Ring).Shadow(0, 0, 0, 3, t.Ring.Alpha(.5))
		}
	}
	if target.Clicked() && !target.IsDisabled() {
		outer.SetChanged()
	}
	return outer, target
}
