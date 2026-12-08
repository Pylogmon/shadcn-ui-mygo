// Package overlay provides shadcn styled native dialogs, menus and floating content.
// State belongs to the caller; keyboard handling, focus restoration and accessibility
// are provided by MyGo's native base controls.
package overlay

import (
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/internal/tooltip"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type Placement int

const (
	Bottom Placement = iota
	Top
	Left
	Right
	InlineStart
	InlineEnd
)

func popupSurface(panel ui.Element, kind popupstyle.Kind) func() popupstyle.Style {
	c := ui.Current()
	tokens := theme.TokensReader()
	read := func() popupstyle.Style { return popupstyle.Of(tokens(), kind) }
	panel.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		appearance := read()
		return appearance.Attributes(tokens(), appearance.Padding, theme.ControlFontSizeIn(c, appearance.Font, 0))
	}))
	ui.Effect(func() { tokens(); panel.Repaint() })
	panel.DrawOver(func(p *ui.Painter, rect ui.Rect) {
		t, appearance := tokens(), read()
		alpha := appearance.Ring
		if t.Dark {
			alpha = appearance.DarkRing
		}
		p.Border(rect, t.Foreground.Alpha(alpha), 1, t.Radius*appearance.Radius)
	})
	return read
}

// button styles a base button while keeping all of its native behavior.
func button(b ui.Element, label string, primary bool) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	motion.ApplyTransition(b.Style(mygostyle.Height(36), mygostyle.Padding(0, 12, 0, 12), mygostyle.Radius(t.Radius), mygostyle.FontSize(14), mygostyle.FontWeight(500), mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border), mygostyle.Background(t.Background), mygostyle.TextColor(t.Foreground)))
	if primary {
		b.Style(mygostyle.Background(t.Primary), mygostyle.TextColor(t.PrimaryForeground), mygostyle.BorderWidth(0), mygostyle.BorderColor(mygostyle.Transparent))
		b.Style(mygostyle.Hover(mygostyle.Background(t.Primary.Alpha(.9))))
	} else {
		b.Style(mygostyle.Hover(mygostyle.Background(t.Accent), mygostyle.TextColor(t.AccentForeground)))
	}
	b.Children(func() { ui.Text(label).Style(mygostyle.SingleLine(true)) })
	return b
}

type TooltipProps struct {
	Placement Placement
	// HoverOnly prevents focus alone from showing or retaining the tooltip.
	// The trigger keeps its accessible description and normal keyboard focus.
	HoverOnly       bool
	HoverOnlySource func() bool
	// ConfigurePanel styles the mounted tooltip surface.
	ConfigurePanel func(ui.Element)
}

// InWindowTooltip also describes the trigger to assistive technology, and
// opens on focus unless HoverOnly is set.
func InWindowTooltip(anchor ui.Element, text string, p TooltipProps) {
	placement, _ := popupPlacement(anchor, p.Placement, PopoverAlignDefault, 6, 0)
	hoverOnly := p.HoverOnlySource
	if hoverOnly == nil {
		hoverOnly = func() bool { return p.HoverOnly }
	}
	tooltip.InWindow(anchor, text, hoverOnly, placement, p.ConfigurePanel)
}

type HoverCardProps struct {
	Placement             Placement
	Width                 float32
	OpenDelay, CloseDelay time.Duration
	// ConfigurePanel styles or observes the mounted hover card.
	ConfigurePanel func(ui.Element)
}

// InWindowHoverCard opens on pointer hover or keyboard focus.
func InWindowHoverCard(anchor ui.Element, p HoverCardProps, content func()) {
	c := ui.Current()
	settlePopupMotionOnPreferenceChange()
	open := ui.NewSignal(false)
	panelActive := ui.NewSignal(false)
	hover := tooltip.Hover(anchor)
	var cancel func()
	suppressed := false
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stop)
	openDelay := p.OpenDelay
	if openDelay <= 0 {
		openDelay = 700 * time.Millisecond
	}
	closeDelay := p.CloseDelay
	if closeDelay <= 0 {
		closeDelay = 300 * time.Millisecond
	}
	ui.Watch(func() [2]bool { return [2]bool{hover() || panelActive.Get(), anchor.FocusVisible()} }, func(state, _ [2]bool) {
		stop()
		over, focus := state[0], state[1]
		if !over && !focus {
			suppressed = false
			if open.Peek() {
				cancel = c.After(closeDelay, func() { open.Set(false) })
			}
			return
		}
		if !suppressed && !open.Peek() {
			if focus {
				open.Set(true)
			} else {
				cancel = c.After(openDelay, func() { open.Set(true) })
			}
		}
	})
	ui.Show(open, func() {
		place, _ := popupPlacement(anchor, p.Placement, PopoverAlignDefault, 4, 0)
		ui.AttachTo(anchor, place, func(panel ui.Element) {
			style := popupSurface(panel, popupstyle.HoverCard)
			width := func() float32 {
				if p.Width > 0 {
					return p.Width
				}
				return float32(style().HoverWidth)
			}
			panelOver := tooltip.Hover(panel)
			ui.Watch(func() bool { return panelOver() || panel.FocusWithin() }, func(active, _ bool) { panelActive.Set(active) })
			panel.Role(ui.RolePopup).Style(mygostyle.Width(width), mygostyle.MaxWidth(mygostyle.Percent(100))).
				OverlayShortcut(0, ui.KeyEscape, func() {
					stop()
					suppressed = true
					open.Set(false)
				}).Children(func() { theme.WithSurface(theme.TokensOf().Popover, content) })
			popupEntryMotion(panel, place, 0, true)
			if p.ConfigurePanel != nil {
				p.ConfigurePanel(panel)
			}
			ui.OnCleanup(func() { panelActive.Set(false) })
		})
	})
}
