package overlay

import (
	"math"
	"time"

	mygostyle "github.com/egoist/mygo/style"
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
	// InitialFocus and ReturnFocus identify controls available during the
	// corresponding opening and closing transitions.
	InitialFocus, ReturnFocus *ui.Element
	// ContentPadding/Gap accept explicit zero; nil uses the current style. Padding
	// insets the content, header and footer, not the scroll viewport.
	ContentPadding, ContentGap *float32
	// NoScroll lets content manage scrolling. With Height, the body fills the
	// space between the header and footer so child lists need no manual height.
	NoScroll bool
	Footer   func()
	// ConfigurePanel styles or observes the mounted surface.
	ConfigurePanel func(ui.Element)
	// OnBeforeDismiss can reject a user dismissal before open changes.
	// Programmatic updates to open apply directly.
	OnBeforeDismiss func(ModalDismissReason) bool
	// OnOpenChange reports close requests made by this component. Changing the
	// caller-owned open value before building it does not report a user event.
	OnOpenChange func(bool)
	// OnOpenChangeComplete reports a finished entrance or exit, including
	// programmatic changes. It runs after the transition settles.
	OnOpenChangeComplete func(bool)
}

type modalOptions struct {
	preventOutside, preventEscape, nonModal bool
	trapFocus                               bool
	duration                                time.Duration
	initialFocus, returnFocus               *ui.Element
	onOpenChange                            func(bool)
	onBeforeDismiss                         func(ModalDismissReason) bool
	onComplete                              func(bool)
	shift                                   func(ui.Direction) ui.Point
	scale                                   float32
}

func present(open *ui.Signal[bool], p modalOptions, draw func(back, panel ui.Element, dismiss func(ModalDismissReason) bool)) {
	if open == nil {
		return
	}
	c := ui.Current()
	reduce := motion.ReducedSource()
	dismiss := func(reason ModalDismissReason) bool {
		if !open.Peek() || p.onBeforeDismiss != nil && !p.onBeforeDismiss(reason) {
			return false
		}
		open.Set(false)
		if p.onOpenChange != nil {
			p.onOpenChange(false)
		}
		return true
	}
	outside := false
	closing := ui.NewSignal(false)
	progress := ui.NewAnimated(0, ui.Animation{Duration: p.duration, Ease: motion.EaseOut})
	var cancel func()
	var opened, disposed bool
	var transition uint64
	ui.Watch(open.Get, func(shown, _ bool) {
		if !shown && !opened {
			return
		}
		if cancel != nil {
			cancel()
		}
		transition++
		current := transition
		opened = shown
		target := float32(0)
		if shown {
			target = 1
			outside = false
		}
		delay := p.duration
		if reduce() {
			delay = 0
			progress.Jump(target)
		} else {
			progress.Set(target)
		}
		closing.Set(!shown && delay > 0)
		cancel = c.After(delay, func() {
			cancel = nil
			if !shown {
				closing.Set(false)
				if !outside && p.returnFocus != nil && p.returnFocus.Valid() {
					target := *p.returnFocus
					target.Focus()
					if !target.Focused() {
						c.Post(func() {
							if !disposed && transition == current && !open.Peek() {
								target.Focus()
								if p.onComplete != nil {
									p.onComplete(false)
								}
							}
						})
						return
					}
				}
			}
			if p.onComplete != nil {
				p.onComplete(shown)
			}
		})
	})
	ui.OnCleanup(func() {
		disposed = true
		if cancel != nil {
			cancel()
		}
	})
	ui.Show(func() bool { return open.Get() || closing.Get() }, func() {
		direction := ui.Untrack(c.Direction)
		ui.Overlay(func() {
			back := ui.Column().Direction(direction).Style(mygostyle.Position(mygostyle.Absolute),
				mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Opacity(progress.Get)).
				OverlayShortcut(0, ui.KeyEscape, func() {
					if !p.preventEscape {
						dismiss(ModalDismissEscape)
					}
				})
			styleModalBackdropBounds(back, c)
			if p.nonModal || p.trapFocus {
				back.PassThrough(true)
			}
			if !p.nonModal || p.trapFocus {
				back.Modal()
			}
			back.Children(func() {
				panel := ui.Column().Role(ui.RoleDialog).
					IgnoreInput(func() bool { return !open.Get() }).AccessHidden(func() bool { return !open.Get() })
				if !p.preventOutside {
					if p.nonModal || p.trapFocus {
						panel.OnPressOutside(func() {
							outside = dismiss(ModalDismissOutsidePress)
						})
					} else {
						back.OnPointer(func(event ui.PointerEvent) {
							if event.Kind == ui.PointerPress && event.Button == 0 && !panel.Bounds().Contains(event.Window) {
								dismiss(ModalDismissOutsidePress)
							}
						})
					}
				}
				draw(back, panel, dismiss)
				if p.scale > 0 {
					panel.Style(mygostyle.Scale(func() float32 { return p.scale + (1-p.scale)*progress.Get() }))
				}
				if p.shift != nil {
					shift := p.shift(direction)
					panel.Style(mygostyle.X(func() float32 { return shift.X * (1 - progress.Get()) }),
						mygostyle.Y(func() float32 { return shift.Y * (1 - progress.Get()) }))
				}
				ui.Watch(open.Get, func(shown, _ bool) {
					if shown && p.initialFocus != nil && p.initialFocus.Valid() {
						target := *p.initialFocus
						target.AutoFocus()
						target.Focus()
					}
				})
			})
		})
	})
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
func Dialog(open *ui.Signal[bool], p DialogProps, content func()) {
	t := ui.Untrack(theme.TokensOf)
	style := modalStyleOf(t)
	dialogWithStyle(open, p, content, t, style, style.dialog, nil)
}

func dialogWithStyle(open *ui.Signal[bool], p DialogProps, content func(), t *theme.Tokens, style modalStyle, heading modalHeadingStyle, configure func(ui.Element)) {
	c := ui.Current()
	maxHeight := func() float32 {
		limit := max(float32(1), modalViewportSize(c).Height-32)
		height, _ := modalDimension(p.MaxHeight, limit)
		return min(limit, height)
	}
	_, validMax := modalDimension(p.MaxHeight, 0)
	width, validWidth := modalDimension(p.Width, style.width)
	height, validHeight := modalDimension(p.Height, 0)
	padding := modalSpace(p.ContentPadding, style.padding)
	present(open, modalOptions{
		preventOutside: p.PreventOutsideDismiss, preventEscape: p.PreventEscapeDismiss, duration: 100 * time.Millisecond,
		initialFocus: p.InitialFocus, returnFocus: p.ReturnFocus, onOpenChange: p.OnOpenChange, onBeforeDismiss: p.OnBeforeDismiss,
		onComplete: p.OnOpenChangeComplete, scale: .95,
	}, func(back, panel ui.Element, dismiss func(ModalDismissReason) bool) {
		close := style.dialogClose.fit(ui.Untrack(maxHeight))
		if height > 0 {
			close = close.fit(height)
		}
		close = close.fit(min(width, max(1, modalViewportSizePeek(c).Width-32)))
		style.backdrop(back.Style(mygostyle.Padding(16)), 1)
		style.dialogSurface(panel, heading).Style(mygostyle.Direction(mygostyle.Vertical), mygostyle.Gap(modalSpace(p.ContentGap, style.gap)), mygostyle.Padding(0), mygostyle.Width(width), mygostyle.MaxWidth(mygostyle.Percent(
			100)), mygostyle.MaxHeight(maxHeight), mygostyle.MinHeight(0)).Label(p.Title).Description(p.Description).
			Invalid(!validMax || !validWidth || !validHeight)
		if height > 0 {
			panel.Style(mygostyle.Height(func() float32 { return min(height, maxHeight()) }))
		}
		if !p.HideClose {
			panel.Style(mygostyle.MinHeight(func() float32 { return min(maxHeight(), close.inset+close.size+2) }))
		}
		if p.HideHeader && content == nil && p.Footer == nil {
			panel.Style(mygostyle.Padding(padding))
		}
		if p.ConfigurePanel != nil {
			p.ConfigurePanel(panel)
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
				styledModalHeader(p.Title, p.Description, heading, reserve).Style(mygostyle.Padding(padding, padding, bottom, padding))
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
					body = ui.Column().Style(mygostyle.Padding(top, padding, bottom, padding), mygostyle.Gap(12))
				} else {
					body = ui.ScrollView().Style(mygostyle.MaxHeight(maxHeight)).Label("Dialog content")
				}
				// Grow retains intrinsic sizing in an auto-height panel and also
				// fills a height applied by the caller to the returned panel.
				body.Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.MinHeight(0), mygostyle.Shrink(1), mygostyle.Grow(1))
				if p.NoScroll {
					body.Children(content)
				} else {
					body.Children(func() {
						ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.NoShrink(true), mygostyle.Padding(top, padding, bottom, padding), mygostyle.Gap(12)).Children(content)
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
					modalFooter(func() { theme.WithSurface(theme.Composite(fill, t.Popover), p.Footer) }).
						Style(mygostyle.Padding(padding), mygostyle.Background(fill), mygostyle.BorderWidth(1), mygostyle.BorderWidth(1, 0, 0, 0), mygostyle.BorderColor(t.Border), mygostyle.Radius(0, 0, radius, radius))
				} else {
					modalFooter(p.Footer).Style(mygostyle.Padding(top, padding, padding, padding))
				}
			}
			if !p.HideClose {
				label := p.CloseLabel
				if label == "" {
					label = "Close dialog"
				}
				styledModalClose(label, close, dismiss)
			}
		})
		if configure != nil {
			configure(panel)
		}
	})
}

func styledModalHeader(title, description string, style modalHeadingStyle, reserve float32) ui.Element {
	return ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true), mygostyle.Gap(style.gap)).Children(func() {
		if title != "" {
			style.title(title).Style(mygostyle.PaddingEnd(reserve))
		}
		if description != "" {
			style.description(ui.Text(description))
		}
	})
}

func modalFooter(content func()) ui.Element {
	c := ui.Current()
	footer := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true), mygostyle.Gap(8),
		mygostyle.Justify(mygostyle.End), mygostyle.When(func() bool { return modalViewportSize(c).Width < 640 },
			mygostyle.Direction(mygostyle.Vertical), mygostyle.Reverse(true)))
	return footer.Children(content)
}
func styledModalClose(label string, s modalCloseStyle, dismiss func(ModalDismissReason) bool) ui.Element {
	b := control.StyleButton(ui.ButtonBase(), "", control.ButtonProps{Label: label, Size: control.IconSmall, Variant: control.Ghost}).
		Style(mygostyle.Width(s.size), mygostyle.Height(s.size), mygostyle.Position(mygostyle.Absolute), mygostyle.Top(s.inset), mygostyle.InsetEnd(s.inset))
	if s.fill {
		tokens := theme.TokensReader()
		b.Style(mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			return mygostyle.Of(mygostyle.Background(t.Secondary), mygostyle.Hover(mygostyle.Background(t.Accent)),
				mygostyle.Pressed(mygostyle.Background(t.Accent)))
		}))
	}
	icon := min(s.icon, s.size)
	b.Children(func() {
		indicator.Close().Style(mygostyle.Width(icon), mygostyle.Height(icon), mygostyle.FontSize(icon))
	})
	b.OnClick(func() { dismiss(ModalDismissCloseButton) })
	return b
}

type AlertDialogProps struct {
	Title, Description                      string
	CancelLabel, ActionLabel                string
	Destructive, Small                      bool
	Pending, ActionDisabled, CancelDisabled bool
	// PendingState follows an in-flight request while the dialog stays mounted.
	PendingState            *ui.Signal[bool]
	AllowCancelWhilePending bool
	Media, Content          func()
	// DescriptionContent replaces the visible text with native content.
	// Description still provides the dialog's accessible description.
	DescriptionContent func()
	// Style hooks configure the actual native elements for the current build.
	// They run after default styling and must not retain the Element.
	StyleCancel, StyleAction, StyleMedia func(ui.Element)
	// OnBeforeDismiss can reject an enabled Cancel button or Escape dismissal.
	OnBeforeDismiss           func(ModalDismissReason) bool
	OnOpenChangeComplete      func(bool)
	OnCancel, OnAction        func()
	InitialFocus, ReturnFocus *ui.Element
}

// AlertDialog calls OnAction for each enabled confirmation. Set Pending while a request is in progress.
func AlertDialog(open *ui.Signal[bool], p AlertDialogProps) {
	c := ui.Current()
	t := ui.Untrack(theme.TokensOf)
	style := modalStyleOf(t)
	width := style.alertWidth
	if p.Small {
		width = style.smallAlertWidth
	}
	narrow := func() bool { return modalViewportSize(c).Width < 640 }
	awayFromCenter := func() bool { return !narrow() }
	pending := func() bool { return p.Pending || p.PendingState != nil && p.PendingState.Get() }
	locked := func() bool { return pending() && !p.AllowCancelWhilePending }
	footer := func() {
		var row ui.Element
		if p.Small {
			row = ui.Box().Style(mygostyle.Columns(mygostyle.Repeat(2, mygostyle.Fr(1))), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8))
		} else {
			row = ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8), mygostyle.Justify(mygostyle.End),
				mygostyle.When(narrow, mygostyle.Direction(mygostyle.Vertical), mygostyle.Reverse(true)))
		}
		row.Children(func() {
			cancel, action := p.CancelLabel, p.ActionLabel
			if cancel == "" {
				cancel = "Cancel"
			}
			if action == "" {
				action = "Continue"
			}
			cancelDisabled := func() bool { return p.CancelDisabled || locked() }
			cb := control.Button(cancel, control.ButtonProps{Variant: control.Outline, Disabled: p.CancelDisabled})
			if p.Small {
				cb.Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center))
			}
			if p.StyleCancel != nil {
				p.StyleCancel(cb)
			}
			cb.Disabled(cancelDisabled).Style(mygostyle.When(cancelDisabled, mygostyle.Opacity(.5)))
			if p.InitialFocus == nil && !ui.Untrack(cancelDisabled) {
				cb.AutoFocus()
			}
			cb.OnClick(func() {
				if !open.Peek() || cancelDisabled() || p.OnBeforeDismiss != nil && !p.OnBeforeDismiss(ModalDismissCloseButton) {
					return
				}
				open.Set(false)
				if p.OnCancel != nil {
					p.OnCancel()
				}
			})
			actionProps := control.ButtonProps{Disabled: p.ActionDisabled}
			if p.Destructive {
				actionProps.Color = &t.Destructive
			}
			b := control.Button(action, actionProps).Busy(pending)
			if p.Small {
				b.Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center))
			}
			if p.StyleAction != nil {
				p.StyleAction(b)
			}
			actionDisabled := func() bool { return p.ActionDisabled || pending() }
			b.Disabled(actionDisabled).Style(mygostyle.When(actionDisabled, mygostyle.Opacity(.5))).OnClick(p.OnAction)
		})
	}
	dialogWithStyle(open, DialogProps{
		Title: p.Title, Description: p.Description, HideHeader: true, Width: width, HideClose: true,
		PreventOutsideDismiss: true, InitialFocus: p.InitialFocus, ReturnFocus: p.ReturnFocus,
		OnBeforeDismiss: func(reason ModalDismissReason) bool {
			return !locked() && (p.OnBeforeDismiss == nil || p.OnBeforeDismiss(reason))
		}, Footer: footer,
		OnOpenChangeComplete: p.OnOpenChangeComplete, ContentGap: &style.alertGap,
	}, func() {
		header := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true), mygostyle.Gap(style.alert.gap), mygostyle.Align(mygostyle.Center), mygostyle.TextAlign(mygostyle.Center))
		if !p.Small {
			header.Style(mygostyle.When(awayFromCenter, mygostyle.Align(mygostyle.Start), mygostyle.TextAlign(mygostyle.Start)))
			if p.Media != nil {
				header.Style(mygostyle.When(awayFromCenter, mygostyle.Direction(mygostyle.Horizontal), mygostyle.Gap(style.mediaGap)))
			}
		}
		header.Children(func() {
			if p.Media != nil {
				radius := t.Radius * style.mediaRadius
				if style.mediaRadius < 0 {
					radius = style.mediaSize / 2
				}
				media := ui.Box().Style(mygostyle.Width(style.mediaSize), mygostyle.Height(style.mediaSize), mygostyle.NoShrink(true), mygostyle.Margin(0, 0, 8, 0), mygostyle.Radius(radius), mygostyle.Background(t.Muted), mygostyle.FontSize(style.mediaIcon), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center))
				if p.StyleMedia != nil {
					p.StyleMedia(media)
				}
				media.Children(p.Media)
			}
			text := ui.Column().Style(mygostyle.MinWidth(0), mygostyle.Gap(style.alert.gap))
			if p.Small {
				text.Style(mygostyle.Width(mygostyle.Fill))
			} else {
				text.Style(mygostyle.When(narrow, mygostyle.Width(mygostyle.Fill)), mygostyle.When(awayFromCenter, mygostyle.Grow(1)))
			}
			text.Children(func() {
				if p.Title != "" {
					style.alert.title(p.Title)
				}
				if p.DescriptionContent != nil {
					style.alert.description(ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0))).Children(func() {
						p.DescriptionContent()
					})
				} else if p.Description != "" {
					style.alert.description(ui.Text(p.Description))
				}
			})
		})
		if p.Content != nil {
			p.Content()
		}
	}, t, style, style.alert, func(dialog ui.Element) {
		dialog.Role(ui.RoleAlertDialog).Busy(pending)
		if !p.Small {
			dialog.Style(mygostyle.When(narrow, mygostyle.Width(320)))
		}
	})
}

type SheetProps struct {
	Title, Description string
	// CloseLabel names the built-in close button for assistive technology.
	CloseLabel string
	Side       Placement
	// LogicalSide maps Left/Right to the logical start/end of the parent scope.
	LogicalSide bool
	Size        float32
	// SizeSource supplies the sheet's live extent along its placement axis.
	SizeSource                                  func() float32
	HideClose, HideHeader                       bool
	PreventOutsideDismiss, PreventEscapeDismiss bool
	InitialFocus, ReturnFocus                   *ui.Element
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
func Sheet(open *ui.Signal[bool], p SheetProps, content func()) {
	c := ui.Current()
	t := ui.Untrack(theme.TokensOf)
	style := modalStyleOf(t)
	dimension := func() float32 {
		if p.SizeSource != nil {
			return p.SizeSource()
		}
		return p.Size
	}
	padding := modalSpace(p.ContentPadding, style.sheetPadding)
	shift := func(direction ui.Direction) ui.Point {
		return drawerPoint(40, logicalSide(p.Side, p.LogicalSide, direction))
	}
	present(open, modalOptions{
		preventOutside: p.PreventOutsideDismiss, preventEscape: p.PreventEscapeDismiss, duration: 200 * time.Millisecond,
		initialFocus: p.InitialFocus, returnFocus: p.ReturnFocus, onOpenChange: p.OnOpenChange, onBeforeDismiss: p.OnBeforeDismiss,
		onComplete: p.OnOpenChangeComplete, shift: shift,
	}, func(back, panel ui.Element, dismiss func(ModalDismissReason) bool) {
		side := logicalSide(p.Side, p.LogicalSide, c.Direction())
		size := func() float32 {
			window := modalViewportSize(c)
			available, fallback := window.Width, min(float32(384), max(1, window.Width*.75))
			if side == Top || side == Bottom {
				available, fallback = window.Height, 384
			}
			size, _ := modalDimension(dimension(), fallback)
			return min(size, max(1, available*.9))
		}
		close := style.sheetClose.fit(modalViewportSizePeek(c).Height)
		if side == Top || side == Bottom {
			close = close.fit(ui.Untrack(size))
		}
		style.backdrop(back, 1)
		style.surface(panel, style.sheet).Style(mygostyle.Direction(mygostyle.Vertical), mygostyle.Gap(modalSpace(p.ContentGap, style.sheetGap)), mygostyle.Padding(padding), mygostyle.Position(mygostyle.Absolute), mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border)).Label(p.Title).Description(p.Description).Invalid(func() bool {
			_, valid := modalDimension(dimension(), 0)
			return !valid
		})
		style.shadowPanel(panel, true)
		switch side {
		case Top:
			panel.Style(mygostyle.Top(0), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Height(size), mygostyle.BorderWidth(0, 0, 1, 0))
		case Bottom:
			panel.Style(mygostyle.Bottom(0), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Height(size), mygostyle.BorderWidth(1, 0, 0, 0))
		case Left:
			panel.Style(mygostyle.Left(0), mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Width(size), mygostyle.BorderWidth(0, 1, 0, 0))
		default:
			panel.Style(mygostyle.Right(0), mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Width(size), mygostyle.BorderWidth(0, 0, 0, 1))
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
					styledModalHeader(p.Title, p.Description, style.sheet, reserve)
				}
			}
			if content != nil {
				ui.ScrollView().Style(mygostyle.Grow(1), mygostyle.MinHeight(0), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12)).Children(func() {
					ui.Column().Style(mygostyle.NoShrink(true), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12)).Children(content)
				})
			}
			if p.Footer != nil {
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true), mygostyle.Gap(8)).Children(p.Footer)
			}
			if !p.HideClose {
				label := p.CloseLabel
				if label == "" {
					label = "Close sheet"
				}
				styledModalClose(label, close, dismiss)
			}
		})
	})
}
