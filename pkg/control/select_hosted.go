package control

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// SelectHostedPointer carries a captured trigger gesture between window
// builds. Point uses the receiving window's layout coordinates.
type SelectHostedPointer struct {
	Point                     ui.Point
	Moved, Dragged, Released  bool
	Canceled, Held, LongPress bool
}

// SelectHostedListProps configures a list rendered in a separate window. The
// window owns popup placement and visibility. MaxHeight must be positive.
type SelectHostedListProps struct {
	Label    string
	Trigger  SelectTriggerProps
	FontSize float32
	// ResolvedFont gives the parent window’s preference-adjusted list font.
	ResolvedFont func() float32
	MaxHeight    float32
	OpenFromEnd  bool
	// OpenedByTouch keeps pointer hover scroll controls out of a tap-opened list.
	OpenedByTouch bool
	OnTab         func(backward bool)
	ItemContent   func(Option)
	// Pointer carries a parent-captured gesture into the current child build.
	Pointer *ui.Signal[SelectHostedPointer]
	// Position consumes the measured local boxes and returns the desired Y
	// scroll offset. Returning ScrollY preserves manual scroll.
	Position         func(SelectListGeometry) float32
	GeometryRevision func() uint64
}

// SelectListGeometry uses the child content's layout coordinates.
type SelectListGeometry struct {
	Value, Row, Viewport ui.Rect
	ScrollY, MaxScrollY  float32
	// OpeningValue follows the opening row by key. If that row disappears,
	// the current active row becomes the new horizontal reference.
	OpeningValue ui.Rect
}

// HostedTrigger binds the parent trigger to the model shared with a child window.
func (b *SelectScope) HostedTrigger(p SelectTriggerProps, placeholder string, render func(SelectValueView)) ui.Element {
	b.hosted = true
	return b.Trigger(p, func() {
		b.Value(SelectValueProps{Placeholder: placeholder}, render)
	})
}

// HostedOpenedByTouch reports how the current opening was triggered.
func (b *SelectScope) HostedOpenedByTouch() bool { return b.openedByTouch.Peek() }

// HostedUnavailable reports whether the live parent trigger can act.
func (b *SelectScope) HostedUnavailable() bool { return b.disposed || b.disabled() }

func (b *SelectScope) HostedOpenFromEnd() bool { return b.openDirection < 0 }

func (b *SelectScope) ObserveHostedValue(observe func(trigger, value ui.Rect)) {
	trigger, value := b.trigger, b.value
	var lastTrigger, lastValue ui.Rect
	value.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		tb, vb := trigger.LayoutBounds(), value.LayoutBounds()
		if tb == lastTrigger && vb == lastValue {
			return
		}
		lastTrigger, lastValue = tb, vb
		b.ctx.Post(func() {
			if value.Valid() {
				observe(tb, vb)
			}
		})
	})
}

// CaptureHostedPointer enables mouse-down opening and reports the gesture in
// the parent window's layout coordinates.
func (b *SelectScope) CaptureHostedPointer() *ui.Signal[SelectHostedPointer] {
	b.capture = true
	return b.pointer
}

func (b *SelectScope) CancelHostedOpen() { b.setOpen(false, "cancel-open") }

func (b *SelectScope) DismissHosted() bool { return b.setOpen(false, "outside-press") }

// HostedSelectFont captures the parent's typography for native list content.
func HostedSelectFont(p SelectTriggerProps, listSize float32) func() float32 {
	tokens := theme.TokensReader()
	fontSize := theme.ControlFontSizeReader()
	return func() float32 {
		override := listSize
		if override <= 0 || !finiteNumber(float64(override)) {
			override = selectFontOverride(p.FontSize, p.FontSizeSource)
		}
		return fontSize(selectReferenceFont(selectstyle.Of(tokens().Style), p.Size), override)
	}
}

func (b *SelectScope) HostedList(p SelectHostedListProps) ui.Element {
	b.hosted = true
	b.onTab = p.OnTab
	b.triggerDisabled = func() bool {
		return p.Trigger.Disabled || p.Trigger.DisabledSource != nil && p.Trigger.DisabledSource()
	}
	b.openedByTouch = ui.NewSignal(p.OpenedByTouch)
	b.openDirection = 1
	if p.OpenFromEnd {
		b.openDirection = -1
	}
	b.contentFont = p.ResolvedFont
	if b.contentFont == nil {
		b.contentFont = HostedSelectFont(p.Trigger, p.FontSize)
	}
	b.maxHeight = func() float32 { return p.MaxHeight }
	panel := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxHeight(p.MaxHeight)).
		IgnoreInput(func() bool { return !b.model.Get().Open }).AccessHidden(func() bool { return !b.model.Get().Open })
	b.buildPanel(panel, runtime.GOOS == "windows", func() { b.optionList(p.Label, p.ItemContent) })
	var initial SelectSelection
	ui.Watch(func() bool { return b.model.Get().Open }, func(open, _ bool) {
		if open {
			b.focusOpening()
			initial = b.active.Peek()
		}
	})
	if p.Pointer != nil {
		ui.Watch(p.Pointer.Get, func(pointer, _ SelectHostedPointer) {
			b.applyPointer(pointer)
		})
	}
	if p.Position != nil {
		type positioning struct {
			layout   SelectListGeometry
			revision uint64
		}
		var previous positioning
		if p.GeometryRevision != nil {
			ui.Watch(p.GeometryRevision, func(_, _ uint64) { panel.Repaint() })
		}
		panel.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			row := b.rows[b.active.Peek().Value]
			box := SelectListGeometry{
				Value: row.text.LayoutBounds(), Row: row.element.LayoutBounds(), Viewport: b.list.LayoutBounds(),
				ScrollY: b.scroll.Y(), MaxScrollY: b.scroll.MaxY(), OpeningValue: b.rows[initial.Value].text.LayoutBounds(),
			}
			next := positioning{layout: box}
			if p.GeometryRevision != nil {
				next.revision = p.GeometryRevision()
			}
			if next == previous {
				return
			}
			previous = next
			b.ctx.Post(func() {
				if panel.Valid() {
					// Opening focus may reveal a row after this paint. Position the
					// window using the geometry from the resulting scroll offset.
					if b.scroll.Y() != box.ScrollY || b.scroll.MaxY() != box.MaxScrollY || b.reveal.Valid {
						previous = positioning{}
						panel.Repaint()
						return
					}
					if target := p.Position(box); target != box.ScrollY {
						b.scroll.ScrollTo(b.scroll.X(), target)
					}
				}
			})
		})
	}
	return panel
}
