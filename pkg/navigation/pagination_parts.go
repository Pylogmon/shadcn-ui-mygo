package navigation

import (
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/internal/linkevent"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// PaginationNav builds the native navigation landmark for explicit page lists.
func PaginationNav(label string, content func()) ui.Element {
	if label == "" {
		label = "Pagination"
	}
	root := ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Justify(s.Center)).Role(ui.RoleNavigation).Label(label)
	if content != nil {
		root.Children(func() { content() })
	}
	return root
}

func PaginationContent(content func()) ui.Element {
	tokens := theme.TokensReader()
	list := ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Wrap(true),
		s.Gap(func() float32 { return routeStyleOf(tokens().Style).pageGap }), s.Align(s.Center)).Role(ui.RoleList)
	if content != nil {
		list.Children(func() { content() })
	}
	return list
}

func PaginationItem(content func()) ui.Element {
	item := ui.Box().Style(s.NoShrink(true), s.MinWidth(0), s.MaxWidth(s.Percent(100))).Role(ui.RoleListItem)
	if content != nil {
		item.Children(func() { content() })
	}
	return item
}

func PaginationEllipsis() ui.Element {
	tokens := theme.TokensReader()
	box := func() float32 { return routeStyleOf(tokens().Style).pageEllipsis }
	return ui.Box().Style(s.Width(box), s.Height(box), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).IgnoreInput(true).AccessHidden(true).Children(func() {
		dots := func() float32 { return routeStyleOf(tokens().Style).pageDots }
		ui.Icon(outlined.MoreHoriz()).Style(s.Width(dots), s.Height(dots))
	})
}

type PaginationLinkProps struct {
	URL, Label string
	// URLSource supplies the current destination for a retained pagination slot.
	URLSource                    func() string
	Active, Disabled             bool
	ActiveSource, DisabledSource func() bool
	OnActivate                   func()
	// Size overrides the default button size for a compound item. Nil uses
	// square controls for short page numbers and compact previous/next.
	Size *control.Size
	// Compact removes the previous/next text while retaining the accessible
	// label. AlwaysShowText overrides automatic compact sizing below 640 DIPs.
	Compact, AlwaysShowText bool
	// Content replaces the non-interactive visual. The native link or button
	// still owns focus and reports activation through the returned Changed().
	Content func()
}

type paginationControlKind uint8

const (
	paginationNumber paginationControlKind = iota
	paginationPrevious
	paginationNext
)

// PaginationLink uses a native Link when URL is provided, and a native Button
// for application-owned actions. Each activation sets Changed on the result.
func PaginationLink(text string, p PaginationLinkProps) ui.Element {
	return mountPaginationControl(paginationNumber, text, p, nil)
}

func PaginationPrevious(text string, p PaginationLinkProps) ui.Element {
	return mountPaginationControl(paginationPrevious, text, p, nil)
}

func PaginationNext(text string, p PaginationLinkProps) ui.Element {
	return mountPaginationControl(paginationNext, text, p, nil)
}

func (p PaginationLinkProps) active() bool {
	return p.Active || p.ActiveSource != nil && p.ActiveSource()
}

func (p PaginationLinkProps) disabled() bool {
	return p.Disabled || p.DisabledSource != nil && p.DisabledSource()
}

// MyGo's native Link takes a fixed URL. Replace only that control when
// its destination changes and forward focus to the current target.
func mountPaginationControl(kind paginationControlKind, text string, p PaginationLinkProps, ref *ui.Element) ui.Element {
	if p.URLSource == nil {
		outer, target := paginationControl(kind, text, p)
		if ref != nil {
			*ref = target
		}
		return outer
	}
	holder := ui.Box().Role(ui.RoleNone)
	activate := p.OnActivate
	p.OnActivate = func() {
		holder.SetChanged()
		if activate != nil {
			activate()
		}
	}
	var target ui.Element
	holder.Children(func() {
		ui.DynamicOn(p.URLSource, func(url string) {
			restore := target.Focused()
			current := p
			current.URL = url
			_, target = paginationControl(kind, text, current)
			if ref != nil {
				*ref = target
			}
			if restore && !current.disabled() {
				target.Focus()
			}
		})
	})
	return holder
}

func paginationControl(kind paginationControlKind, text string, p PaginationLinkProps) (outer, target ui.Element) {
	c := ui.Current()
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
	rotation := func() float32 {
		if c.Direction() == ui.RightToLeft {
			return -arrow
		}
		return arrow
	}
	window := c.Size()
	compact := func() bool { return p.Compact || !p.AlwaysShowText && window.Get().Width < 640 }
	tokens := theme.TokensReader()
	size := control.DefaultSize
	if kind == paginationNumber && utf8.RuneCountInString(text) <= 3 || kind != paginationNumber && p.Compact {
		size = control.Icon
	}
	if p.Size != nil {
		size = *p.Size
	}
	iconOnly := size == control.Icon || size == control.IconExtraSmall || size == control.IconSmall || size == control.IconLarge
	variant := func() control.Variant {
		if p.active() {
			return control.Outline
		}
		return control.Ghost
	}
	caption := func() string {
		if tokens().EffectiveButtonStyle() == theme.ButtonSera {
			return cases.Upper(language.Make(c.Locale())).String(text)
		}
		return text
	}
	if p.URL == "" {
		outer = ui.ButtonBase()
		target = outer
	} else {
		outer = ui.Row().Role(ui.RoleNone)
	}
	outer.Children(func() {
		if p.URL != "" {
			target = ui.Link("", p.URL).Style(s.Position(s.Absolute), s.Left(-1), s.Top(-1), s.Right(-1), s.Bottom(-1), s.Background(s.Transparent), s.TextColor(s.Transparent))
		}
		target.Label(label).Disabled(p.disabled).DimDisabled(false).FocusRing(false).Style(s.Cursor(s.CursorPointer))
		height, icon, gap := control.StyleButtonSurface(outer, target, control.ButtonProps{Size: size, VariantSource: variant, DisabledSource: p.disabled})
		outer.Style(s.MinWidth(height), s.MaxWidth(s.Percent(100)))
		if !iconOnly {
			if kind == paginationPrevious {
				outer.Style(s.PaddingStart(func() float32 { return routeStyleOf(tokens().Style).pageArrowPadding }))
			} else if kind == paginationNext {
				outer.Style(s.PaddingEnd(func() float32 { return routeStyleOf(tokens().Style).pageArrowPadding }))
			}
		}
		ui.Row().Style(s.MinWidth(0), s.Gap(gap), s.Align(s.Center)).IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true).Children(func() {
			if p.Content != nil {
				p.Content()
				return
			}
			if kind == paginationPrevious {
				indicator.ChevronDown().Style(s.Width(icon), s.Height(icon), s.FontSize(icon), s.Rotate(rotation))
			}
			ui.Show(func() bool { return kind == paginationNumber || !compact() && !iconOnly }, func() {
				ui.Text(caption).Style(s.MinWidth(0), s.SingleLine(true), s.Overflow(s.ClipX))
			})
			if kind == paginationNext {
				indicator.ChevronDown().Style(s.Width(icon), s.Height(icon), s.FontSize(icon), s.Rotate(rotation))
			}
		})
	})
	switch {
	case p.Active:
		target.Current(ui.CurrentPage)
	case p.ActiveSource != nil:
		navigationCurrent(target, p.ActiveSource)
	default:
		target.Current(ui.CurrentNone)
	}
	activate := func() {
		if !target.Valid() || p.disabled() {
			return
		}
		outer.SetChanged()
		if p.OnActivate != nil {
			p.OnActivate()
		}
	}
	if p.URL == "" || p.URL == "#" {
		target.OnClick(activate)
	} else {
		linkevent.Observe(target, func() { c.Post(activate) })
	}
	if p.URL != "" {
		target.OnKey(func(ev ui.KeyEvent) bool { return ev.Key == ui.KeySpace })
	}

	return outer, target
}
