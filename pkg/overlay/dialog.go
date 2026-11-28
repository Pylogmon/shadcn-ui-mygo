package overlay

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// ModalDismissReason identifies the user action that would close a modal.
type ModalDismissReason uint8

const (
	ModalDismissOutsidePress ModalDismissReason = iota + 1
	ModalDismissEscape
	ModalDismissCloseButton
	ModalDismissSwipe
)

type DialogProps struct {
	Title, Description string
	// CloseLabel names the built-in close button for assistive technology.
	CloseLabel                                  string
	Width, Height, MaxHeight                    float32
	HideClose, HideHeader                       bool
	PreventOutsideDismiss, PreventEscapeDismiss bool
	// InitialFocus and ReturnFocus identify real controls, never frame Elements.
	InitialFocus, ReturnFocus *ui.Handle
	// ContentPadding/Gap accept explicit zero; nil uses the current style. Padding
	// insets the content, header and footer, not the scroll viewport.
	ContentPadding, ContentGap *float32
	// NoScroll lets content manage scrolling. With Height, the body fills the
	// space between the header and footer so child lists need no manual height.
	NoScroll bool
	Footer   func()
	// OnBeforeDismiss can reject a user dismissal before open changes.
	// Programmatic updates to open apply directly.
	OnBeforeDismiss func(ModalDismissReason) bool
	// OnOpenChange reports close requests made by this component. Changing the
	// caller-owned open value before building it does not report a user event.
	OnOpenChange func(bool)
	// OnOpenChangeComplete reports a finished entrance or exit, including
	// programmatic changes. It runs during a build after the final state draws.
	OnOpenChangeComplete func(bool)
}

type presence struct {
	active, entered, closing, returnPending bool
	trapFocused, outsideDismissed           bool
	openComplete, closePending, painted     bool
}
type modalFocusFallbackKey struct{}
type modalSurfaceKey uint64
type modalCompletionKey uint64

type modalOptions struct {
	preventOutside, preventEscape, nonModal bool
	trapFocus                               bool
	duration                                time.Duration
	initialFocus, returnFocus               *ui.Handle
	onOpenChange                            func(bool)
	onBeforeDismiss                         func(ModalDismissReason) bool
	onComplete                              func(bool)
	openSettled                             func() bool
	allowDismiss                            func() bool // Queried once the overlay contents have been built.
	preview, entranceProgress               float32
}

// present retains the native modal scope through the exit. Closing content
// keeps its pixels but accepts neither input nor accessibility actions.
func present(c *ui.Context, open *bool, p modalOptions, draw func(back, panel ui.Element, progress float32)) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	marker := ui.Box(c).Absolute().Size(0, 0).AccessHidden(true).IgnoreInput(true)
	s := ui.Local(marker, "shadcn.presence", func() presence { return presence{} })
	surfaceKey := modalSurfaceKey(marker.ID())
	if !*open && p.preview > 0 {
		var back, panel ui.Element
		ui.Overlay(c.Key(surfaceKey), func() {
			back = ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).IgnoreInput(true).AccessHidden(true)
			back.Children(func() {
				panel = ui.Box(c).Role(ui.RoleDialog).Disabled(true).DimDisabled(false).IgnoreInput(true).AccessHidden(true)
			})
		})
		panel.Children(func() { draw(back, panel, p.preview) })
		return panel
	}
	before := *open
	if *open {
		if s.closing {
			s.outsideDismissed = false
		}
		if s.closing || !s.active {
			s.openComplete, s.closePending, s.painted = false, false, false
		}
		s.active, s.closing, s.returnPending = true, false, false
	} else if s.active {
		s.closing = true
	}
	if !s.active {
		if s.returnPending {
			s.returnPending = false
			if p.returnFocus != nil {
				p.returnFocus.Focus(c)
			}
		}
		if s.closePending {
			if p.onComplete == nil || s.painted {
				s.closePending, s.painted = false, false
				if p.onComplete != nil {
					p.onComplete(false)
					if *open {
						c.Invalidate()
					}
				}
			} else {
				observeModalCompletion(c, marker.ID(), s)
			}
		}
		return ui.Element{}
	}
	shown := true
	finished := false
	opened := false
	opening := !s.entered && *open
	paint := func(back, panel ui.Element) {
		if !s.entered {
			panel.Jump("presence", p.entranceProgress)
			s.entered = true
		}
		target := float32(1)
		if s.closing {
			target = 0
		}
		duration := p.duration
		if duration <= 0 {
			duration = 100 * time.Millisecond
		}
		progress := target
		if motion.Reduced(c) {
			progress = panel.Jump("presence", target)
		} else {
			progress = panel.AnimateWith("presence", target, duration, motion.EaseOut)
		}
		if s.closing {
			panel.Disabled(true).DimDisabled(false).IgnoreInput(true).AccessHidden(true)
		}
		finished = s.closing && progress <= 0
		opened = !s.closing && progress >= 1 && panel.Settled("presence")
		draw(back, panel, progress)
	}
	var result ui.Element
	var backdrop ui.Element
	if p.nonModal || p.trapFocus {
		ui.Overlay(c.Key(surfaceKey), func() {
			backdrop = ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).PassThrough()
			backdrop.Children(func() {
				result = ui.Box(c).Role(ui.RoleDialog)
				result.Clicked() // panel background absorbs presses above the window
				if p.trapFocus && *open {
					// A static panel still owns the scope. Actual controls are
					// visited first, since they are children of result.
					ui.Box(c.Key(modalFocusFallbackKey{})).Absolute().Size(0, 0).PassThrough().TabStop(false).FocusRing(false).AccessHidden(true)
				}
			})
		})
	} else {
		result = ui.DialogBase(c.Key(surfaceKey), &shown, func(back, _ ui.Element) { backdrop = back })
	}
	// Native Overlay records the opener when its builder returns. Append
	// content afterwards so content AutoFocus cannot replace that opener.
	// Children keeps the real panel's Context, ancestry and native trap.
	result.Children(func() { paint(backdrop, result) })
	if *open && (p.allowDismiss == nil || p.allowDismiss()) {
		var reason ModalDismissReason
		if p.trapFocus || p.nonModal {
			// Reserve Escape for the front scope even when dismissal is blocked.
			escape := result.OverlayShortcut(0, ui.KeyEscape)
			if !p.trapFocus || s.trapFocused {
				if !p.preventOutside && result.PressedOutside() {
					reason = ModalDismissOutsidePress
				} else if escape && !p.preventEscape {
					reason = ModalDismissEscape
				}
			}
		} else if !shown {
			if backdrop.Clicked() {
				if !p.preventOutside {
					reason = ModalDismissOutsidePress
				}
			} else if !p.preventEscape {
				reason = ModalDismissEscape
			}
		}
		if reason != 0 && requestModalDismiss(open, p.onBeforeDismiss, reason) {
			s.outsideDismissed = p.trapFocus && reason == ModalDismissOutsidePress
		}
	}
	if opening && p.initialFocus != nil && *open {
		p.initialFocus.Focus(c)
	}
	if before && !*open {
		s.closing = true
		result.Disabled(true).DimDisabled(false).IgnoreInput(true).AccessHidden(true)
		c.Invalidate()
	}
	if p.trapFocus {
		if *open {
			// Modal scopes keyboard and accessibility. The backdrop itself
			// is absent from hit testing, so window controls keep pointer input.
			backdrop.Modal().DrawOver(func(_ *ui.Painter, _ ui.Rect) { s.trapFocused = backdrop.FocusWithin() })
		} else {
			s.trapFocused = false
		}
	}
	if before != *open && p.onOpenChange != nil {
		p.onOpenChange(*open)
	}
	if finished {
		*s = presence{returnPending: p.returnFocus != nil && !s.outsideDismissed, closePending: p.onComplete != nil}
		c.Invalidate()
	} else if *open && !s.closing && opened && !s.openComplete && (p.openSettled == nil || p.openSettled()) {
		if p.onComplete == nil || s.painted {
			s.openComplete, s.painted = true, false
			if p.onComplete != nil {
				p.onComplete(true)
				if !*open {
					c.Invalidate()
				}
			}
		} else {
			observeModalCompletion(c, marker.ID(), s)
		}
	} else {
		s.painted = false
	}
	return result
}

// Wait for the committed tree, including native focus changes, before
// delivering the callback in the next build. This also avoids reporting an
// intermediate build that was replaced in the same frame.
func observeModalCompletion(c *ui.Context, id uint64, state *presence) {
	services := c.Services()
	c.Root().Children(func() {
		ui.Box(c.Key(modalCompletionKey(id))).Absolute().Left(0).Top(0).Size(1, 1).IgnoreInput(true).AccessHidden(true).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				if !state.painted {
					state.painted = true
					services.Invalidate()
				}
			})
	})
}

func requestModalDismiss(open *bool, before func(ModalDismissReason) bool, reason ModalDismissReason) bool {
	if !*open || before != nil && !before(reason) {
		return false
	}
	*open = false
	return true
}

func modalDimension(v, fallback float32) (float32, bool) {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return fallback, false
	}
	if v <= 0 {
		return fallback, true
	}
	return v, true
}
func modalSpace(v *float32, fallback float32) float32 {
	if v == nil || math.IsNaN(float64(*v)) || math.IsInf(float64(*v), 0) {
		return fallback
	}
	return max(0, *v)
}

// Dialog is a constrained native modal with a real scroll viewport, native
// nested focus trapping, cancellable exit motion and optional explicit focus.
func Dialog(c *ui.Context, open *bool, p DialogProps, content func()) ui.Element {
	t := theme.TokensOf(c)
	style := modalStyleOf(t)
	return dialogWithStyle(c, open, p, content, t, style, style.dialog)
}

func dialogWithStyle(c *ui.Context, open *bool, p DialogProps, content func(), t *theme.Tokens, style modalStyle, heading modalHeadingStyle) ui.Element {
	windowWidth, windowHeight := c.Size()
	limit := max(float32(1), windowHeight-32)
	maxHeight, validMax := modalDimension(p.MaxHeight, limit)
	maxHeight = min(limit, maxHeight)
	width, validWidth := modalDimension(p.Width, style.width)
	height, validHeight := modalDimension(p.Height, 0)
	padding := modalSpace(p.ContentPadding, style.padding)
	close := style.dialogClose.fit(maxHeight)
	if height > 0 {
		close = close.fit(min(height, maxHeight))
	}
	close = close.fit(min(width, max(1, windowWidth-32)))
	return present(c, open, modalOptions{
		preventOutside: p.PreventOutsideDismiss, preventEscape: p.PreventEscapeDismiss, duration: 100 * time.Millisecond,
		initialFocus: p.InitialFocus, returnFocus: p.ReturnFocus, onOpenChange: p.OnOpenChange, onBeforeDismiss: p.OnBeforeDismiss,
		onComplete: p.OnOpenChangeComplete,
	}, func(back, panel ui.Element, progress float32) {
		style.backdrop(c, back.Padding(16), progress)
		style.dialogSurface(c, panel, t, heading).Column().Gap(modalSpace(p.ContentGap, style.gap)).Padding(0).
			Width(width).MaxWidthPercent(100).MaxHeight(maxHeight).MinHeight(0).
			Label(p.Title).Description(p.Description).Opacity(progress).Scale(.95+.05*progress, .95+.05*progress).
			Invalid(!validMax || !validWidth || !validHeight)
		if height > 0 {
			panel.Height(min(height, maxHeight))
		}
		if !p.HideClose {
			panel.MinHeight(min(maxHeight, close.inset+close.size+2))
		}
		if p.HideHeader && content == nil && p.Footer == nil {
			panel.Padding(padding)
		}
		panel.Children(func() {
			if !p.HideHeader {
				bottom := float32(0)
				if content == nil && p.Footer == nil {
					bottom = padding
				}
				reserve := float32(0)
				if !p.HideClose {
					reserve = max(0, close.inset+close.size+4-padding)
				}
				styledModalHeader(c, p.Title, p.Description, heading, reserve).Padding(padding, padding, bottom, padding)
			}
			if content != nil {
				top, bottom := float32(0), float32(0)
				if p.HideHeader {
					top = padding
				}
				if p.Footer == nil {
					bottom = padding
				}
				var body ui.Element
				if p.NoScroll {
					body = ui.Column(c).Padding(top, padding, bottom, padding).Gap(12)
				} else {
					body = ui.Scroll(c).MaxHeight(maxHeight).Label("Dialog content")
				}
				// Grow retains intrinsic sizing in an auto-height panel and also
				// fills a height applied by the caller to the returned panel.
				body.FillWidth().MinWidth(0).MinHeight(0).Shrink(1).Grow(1)
				if p.NoScroll {
					body.Children(content)
				} else {
					body.Children(func() {
						ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(top, padding, bottom, padding).Gap(12).Children(content)
					})
				}
			}
			if p.Footer != nil {
				top := float32(0)
				if p.HideHeader && content == nil {
					top = padding
				}
				if style.footerFill {
					fill := t.Muted.Alpha(.5)
					radius := style.corner(t)
					modalFooter(c, func() { theme.WithSurface(c, theme.Composite(fill, t.Popover), p.Footer) }).
						Padding(padding).Background(fill).Radius(0, 0, radius, radius).Border(1, t.Border).BorderWidth(1, 0, 0, 0)
				} else {
					modalFooter(c, p.Footer).Padding(top, padding, padding, padding)
				}
			}
			if !p.HideClose {
				label := p.CloseLabel
				if label == "" {
					label = "Close dialog"
				}
				styledModalClose(c, open, label, close, p.OnBeforeDismiss)
			}
		})
	})
}

func styledModalHeader(c *ui.Context, title, description string, style modalHeadingStyle, reserve float32) ui.Element {
	t := theme.TokensOf(c)
	return ui.Column(c).FillWidth().Shrink(0).Gap(style.gap).Children(func() {
		if title != "" {
			style.title(c, title).PaddingEnd(reserve)
		}
		if description != "" {
			style.description(c, ui.Text(c, description), t.MutedForeground)
		}
	})
}

func dialogHeader(c *ui.Context, title, description string) ui.Element {
	t := theme.TokensOf(c)
	return ui.Column(c).FillWidth().Shrink(0).Gap(8).Children(func() {
		if title != "" {
			theme.StyleHeading(c, ui.Text(c, title).FontSize(18).FontWeight(500).LineHeight(1).PaddingEnd(24).Role(ui.RoleHeading).Level(2))
		}
		if description != "" {
			ui.Text(c, description).FontSize(14).TextColor(t.MutedForeground)
		}
	})
}
func modalFooter(c *ui.Context, content func()) ui.Element {
	width, _ := c.Size()
	footer := ui.Row(c).FillWidth().Shrink(0).Gap(8).Justify(ui.End)
	if width < 640 {
		footer.Column().Reverse()
	}
	return footer.Children(content)
}
func modalClose(c *ui.Context, open *bool, label string, inset float32, before func(ModalDismissReason) bool) ui.Element {
	t := theme.TokensOf(c)
	b := ui.ButtonBase(c).Label(label).Size(24, 24).Absolute().Top(inset).End(inset).Radius(t.RadiusSM()).Center()
	if b.Hovered() {
		b.Background(t.Accent)
	}
	b.Children(func() { ui.Text(c, "×").FontSize(20).TextColor(t.MutedForeground).AccessHidden(true) })
	if b.Clicked() {
		requestModalDismiss(open, before, ModalDismissCloseButton)
	}
	return b
}

func styledModalClose(c *ui.Context, open *bool, label string, s modalCloseStyle, before func(ModalDismissReason) bool) ui.Element {
	b := control.StyleButton(c, ui.ButtonBase(c), "", control.ButtonProps{Label: label, Size: control.IconSmall, Variant: control.Ghost}).
		Size(s.size, s.size).Absolute().Top(s.inset).End(s.inset)
	if s.fill && !b.Hovered() && !b.Pressed() {
		b.Background(theme.TokensOf(c).Secondary)
	}
	icon := min(s.icon, s.size)
	b.Children(func() { indicator.Close(c).Size(icon, icon).FontSize(icon) })
	if b.Clicked() {
		requestModalDismiss(open, before, ModalDismissCloseButton)
	}
	return b
}

type AlertDialogProps struct {
	Title, Description                      string
	CancelLabel, ActionLabel                string
	Destructive, Small                      bool
	Pending, ActionDisabled, CancelDisabled bool
	AllowCancelWhilePending                 bool
	Media, Content                          func()
	// DescriptionContent replaces the visible text with native content.
	// Description still provides the dialog's accessible description.
	DescriptionContent func(*ui.Context)
	// Style hooks configure the actual native elements for the current build.
	// They run after default styling and must not retain the Element.
	StyleCancel, StyleAction, StyleMedia func(ui.Element)
	// OnBeforeDismiss can reject an enabled Cancel button or Escape dismissal.
	OnBeforeDismiss           func(ModalDismissReason) bool
	OnOpenChangeComplete      func(bool)
	OnCancel                  func()
	InitialFocus, ReturnFocus *ui.Handle
}

// AlertDialog returns true once per enabled action, without automatically
// closing. Set Pending during asynchronous work to prevent duplicate actions.
func AlertDialog(c *ui.Context, open *bool, p AlertDialogProps) bool {
	t := theme.TokensOf(c)
	style := modalStyleOf(t)
	accepted := false
	windowWidth, _ := c.Size()
	width := style.alertWidth
	if p.Small {
		width = style.smallAlertWidth
	} else if windowWidth < 640 {
		width = 320
	}
	locked := p.Pending && !p.AllowCancelWhilePending
	footer := func() {
		var row ui.Element
		if p.Small {
			row = ui.Grid(c).Columns(2).FillWidth().Gap(8)
		} else {
			row = ui.Row(c).FillWidth().Gap(8).Justify(ui.End)
			if windowWidth < 640 {
				row.Column().Reverse()
			}
		}
		row.Children(func() {
			cancel, action := p.CancelLabel, p.ActionLabel
			if cancel == "" {
				cancel = "Cancel"
			}
			if action == "" {
				action = "Continue"
			}
			cb := control.Button(c, cancel, control.ButtonProps{Variant: control.Outline, Disabled: p.CancelDisabled || locked})
			if p.Small {
				cb.FillWidth().MinWidth(0).Center()
			}
			if p.StyleCancel != nil {
				p.StyleCancel(cb)
				if p.CancelDisabled || locked {
					cb.Disabled(true)
				}
			}
			if p.InitialFocus == nil && !cb.IsDisabled() {
				cb.AutoFocus()
			}
			if cb.Clicked() && requestModalDismiss(open, p.OnBeforeDismiss, ModalDismissCloseButton) {
				if p.OnCancel != nil {
					p.OnCancel()
				}
			}
			actionProps := control.ButtonProps{Disabled: p.Pending || p.ActionDisabled}
			if p.Destructive {
				actionProps.Color = &t.Destructive
			}
			b := control.Button(c, action, actionProps).Busy(p.Pending)
			if p.Small {
				b.FillWidth().MinWidth(0).Center()
			}
			if p.StyleAction != nil {
				p.StyleAction(b)
				if p.Pending || p.ActionDisabled {
					b.Disabled(true)
				}
			}
			accepted = b.Clicked()
		})
	}
	dialog := dialogWithStyle(c, open, DialogProps{
		Title: p.Title, Description: p.Description, HideHeader: true, Width: width, HideClose: true,
		PreventOutsideDismiss: true, PreventEscapeDismiss: locked, InitialFocus: p.InitialFocus, ReturnFocus: p.ReturnFocus,
		OnBeforeDismiss: p.OnBeforeDismiss, Footer: footer,
		OnOpenChangeComplete: p.OnOpenChangeComplete, ContentGap: &style.alertGap,
	}, func() {
		center := p.Small || windowWidth < 640
		header := ui.Column(c).FillWidth().Shrink(0).Gap(style.alert.gap).AlignItems(ui.Center).TextAlign(ui.Center)
		if !center {
			header.AlignItems(ui.Start).TextAlign(ui.Start)
			if p.Media != nil {
				header.Row().Gap(style.mediaGap)
			}
		}
		header.Children(func() {
			if p.Media != nil {
				radius := t.Radius * style.mediaRadius
				if style.mediaRadius < 0 {
					radius = style.mediaSize / 2
				}
				media := ui.Box(c).Size(style.mediaSize, style.mediaSize).Shrink(0).Margin(0, 0, 8, 0).
					Radius(radius).Background(t.Muted).FontSize(style.mediaIcon).Center()
				if p.StyleMedia != nil {
					p.StyleMedia(media)
				}
				media.Children(p.Media)
			}
			text := ui.Column(c).MinWidth(0).Gap(style.alert.gap)
			if !center {
				text.Grow(1)
			} else {
				text.FillWidth()
			}
			text.Children(func() {
				if p.Title != "" {
					style.alert.title(c, p.Title)
				}
				if p.DescriptionContent != nil {
					style.alert.description(c, ui.Column(c).FillWidth().MinWidth(0), t.MutedForeground).Children(func() {
						p.DescriptionContent(c)
					})
				} else if p.Description != "" {
					style.alert.description(c, ui.Text(c, p.Description), t.MutedForeground)
				}
			})
		})
		if p.Content != nil {
			p.Content()
		}
	}, t, style, style.alert)
	dialog.Role(ui.RoleAlertDialog).Busy(p.Pending)
	return accepted
}

type SheetProps struct {
	Title, Description string
	// CloseLabel names the built-in close button for assistive technology.
	CloseLabel string
	Side       Placement
	// LogicalSide maps Left/Right to the logical start/end of the parent scope.
	LogicalSide                                 bool
	Size                                        float32
	HideClose, HideHeader                       bool
	PreventOutsideDismiss, PreventEscapeDismiss bool
	InitialFocus, ReturnFocus                   *ui.Handle
	ContentPadding, ContentGap                  *float32
	// Header optionally replaces the visible title and description. The
	// Title and Description fields still label the native modal.
	Header func()
	Footer func()
	// OnBeforeDismiss can reject a user dismissal before open changes.
	OnBeforeDismiss      func(ModalDismissReason) bool
	OnOpenChange         func(bool)
	OnOpenChangeComplete func(bool)
}

func logicalSide(side Placement, logical bool, direction ui.Direction) Placement {
	if logical && direction == ui.RightToLeft {
		if side == Left {
			return Right
		}
		if side == Right {
			return Left
		}
	}
	return side
}

// Sheet is an edge modal. Left/Right remain physical unless LogicalSide is set.
func Sheet(c *ui.Context, open *bool, p SheetProps, content func()) ui.Element {
	t := theme.TokensOf(c)
	style := modalStyleOf(t)
	side := logicalSide(p.Side, p.LogicalSide, c.Direction())
	width, height := c.Size()
	available := width
	if side == Top || side == Bottom {
		available = height
	}
	fallback := float32(384)
	if side != Top && side != Bottom {
		fallback = min(fallback, max(1, width*.75))
	}
	size, valid := modalDimension(p.Size, fallback)
	size = min(size, max(float32(1), available*.9))
	padding := modalSpace(p.ContentPadding, style.sheetPadding)
	close := style.sheetClose.fit(height)
	if side == Top || side == Bottom {
		close = close.fit(size)
	}
	return present(c, open, modalOptions{
		preventOutside: p.PreventOutsideDismiss, preventEscape: p.PreventEscapeDismiss, duration: 200 * time.Millisecond,
		initialFocus: p.InitialFocus, returnFocus: p.ReturnFocus, onOpenChange: p.OnOpenChange, onBeforeDismiss: p.OnBeforeDismiss,
		onComplete: p.OnOpenChangeComplete,
	}, func(back, panel ui.Element, progress float32) {
		style.backdrop(c, back, progress)
		style.surface(c, panel, t, style.sheet).Column().Gap(modalSpace(p.ContentGap, style.sheetGap)).Padding(padding).
			Label(p.Title).Description(p.Description).Absolute().Opacity(progress).Invalid(!valid).Border(1, t.Border)
		style.shadowPanel(panel, true)
		offset := float32(40) * (1 - progress)
		switch side {
		case Top:
			panel.Top(-offset).Left(0).Right(0).Height(size).BorderWidth(0, 0, 1, 0)
		case Bottom:
			panel.Bottom(-offset).Left(0).Right(0).Height(size).BorderWidth(1, 0, 0, 0)
		case Left:
			panel.Left(-offset).Top(0).Bottom(0).Width(size).BorderWidth(0, 1, 0, 0)
		default:
			panel.Right(-offset).Top(0).Bottom(0).Width(size).BorderWidth(0, 0, 0, 1)
		}
		panel.Children(func() {
			if !p.HideHeader {
				if p.Header != nil {
					p.Header()
				} else {
					reserve := float32(0)
					if !p.HideClose {
						reserve = max(0, close.inset+close.size+4-padding)
					}
					styledModalHeader(c, p.Title, p.Description, style.sheet, reserve)
				}
			}
			if content != nil {
				ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().Gap(12).Children(func() { ui.Column(c).Shrink(0).FillWidth().Gap(12).Children(content) })
			}
			if p.Footer != nil {
				ui.Column(c).FillWidth().Shrink(0).Gap(8).Children(p.Footer)
			}
			if !p.HideClose {
				label := p.CloseLabel
				if label == "" {
					label = "Close sheet"
				}
				styledModalClose(c, open, label, close, p.OnBeforeDismiss)
			}
		})
	})
}
