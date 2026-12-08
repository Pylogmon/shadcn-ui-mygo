package conversation

import (
	"math"
	"strconv"
	"sync"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/linkevent"
	"github.com/pylogmon/shadcn-ui-mygo/internal/shimmer"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type TraceStatus string

const (
	Pending  TraceStatus = "pending"
	Running  TraceStatus = "running"
	Complete TraceStatus = "complete"
	Error    TraceStatus = "error"
)

type TraceStep struct {
	ID, Title, Description, Detail string
	Status                         TraceStatus
	StatusSource                   func() TraceStatus
	Icon                           *ui.SVG
	Children                       []TraceStep
	OnAction                       func()
	// Open controls any nested disclosure directly. Nil uses TraceState.
	Open                  *ui.Signal[bool]
	Disabled, KeepMounted bool
	URL                   string
	Content               func()
	OnOpenChange          func(bool)
}
type TraceState struct {
	// Expanded retains the compatible unique top-level ID entries.
	Expanded map[string]*ui.Signal[bool]
	paths    map[string]*ui.Signal[bool]
}
type TraceLineProps struct {
	Status         TraceStatus
	StatusSource   func() TraceStatus
	Label          string
	Disabled       bool
	DisabledSource func() bool
	hovered        func() bool
}
type TraceTitleProps struct{ Status TraceStatus }
type TraceIconProps struct{ Suffix bool }
type TraceCollapsibleProps struct {
	Label                 string
	Status                TraceStatus
	StatusSource          func() TraceStatus
	Disabled, KeepMounted bool
	// Trigger builds icon/title/description slots; a chevron is added.
	Trigger      func()
	Content      func()
	OnOpenChange func(bool)
}

type traceScope struct {
	status  func() TraceStatus
	base    func() mygostyle.Color
	hovered func() bool
}

var traceScopes sync.Map // map[*ui.Context]traceScope

type tracePart uint8

const (
	traceChevronSlot tracePart = iota
	traceDetailSlot
	traceNestedSlot
	traceLinkTarget
	traceLinkVisual
)

type traceNodeKey string

func traceColor(t *theme.Tokens, status TraceStatus, hovered bool) mygostyle.Color {
	if status == Error {
		return t.Destructive
	}
	if hovered {
		return t.Foreground
	}
	return t.MutedForeground
}
func withTraceScope(scope traceScope, content func()) {
	c := ui.Current()
	old, nested := traceScopes.Swap(c, scope)
	defer func() {
		if nested {
			traceScopes.Store(c, old)
		} else {
			traceScopes.Delete(c)
		}
	}()
	if content != nil {
		content()
	}
}

func traceInheritedStyle(override TraceStatus) (func() TraceStatus, func() mygostyle.Color) {
	var scope traceScope
	if raw, ok := traceScopes.Load(ui.Current()); ok {
		scope = raw.(traceScope)
	}
	if override != "" {
		status := func() TraceStatus { return override }
		return status, traceColorBinding(status, scope.hovered)
	}
	if scope.base != nil {
		return scope.status, scope.base
	}
	status := func() TraceStatus { return Complete }
	return status, traceColorBinding(status, nil)
}

func traceColorBinding(status func() TraceStatus, hovered func() bool) func() mygostyle.Color {
	tokens := theme.TokensReader()
	return func() mygostyle.Color {
		return traceColor(tokens(), status(), hovered != nil && hovered())
	}
}

// This fallback estimates the default shimmer band only. Native glyphs keep
// their actual inherited family and weight, including later fluent overrides.
func traceMeasurementFont() ui.Font {
	c := ui.Current()
	family := ui.Untrack(c.Theme).Font
	if family == "" {
		family = "system-ui"
	}
	style := traceStyleOf(ui.Untrack(theme.TokensOf).Style)
	return ui.Font{Family: family, Size: ui.Untrack(func() float32 { return theme.ControlFontSize(style.font, 0) }), Weight: 400}
}

// TraceGroup creates the source's min-width-zero vertical group, without
// automatic actions, status icons, or live announcements.
func TraceGroup(content func()) ui.Element {
	style := traceStyleOf(ui.Untrack(theme.TokensOf).Style)
	return ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(style.gap)).Children(func() {
		if content != nil {
			content()
		}
	})
}

// TraceLine is static. TraceAction, TraceLink and TraceCollapsible provide
// actual native interaction independently of its visual status.
func TraceLine(p TraceLineProps, content func()) ui.Element {
	status := p.StatusSource
	if status == nil {
		status = func() TraceStatus { return p.Status }
	}
	base := traceColorBinding(status, p.hovered)
	style := traceStyleOf(ui.Untrack(theme.TokensOf).Style)
	line := ui.Row().Style(mygostyle.AlignSelf(mygostyle.Start), mygostyle.Shrink(1), mygostyle.MaxWidth(mygostyle.Percent(100)), mygostyle.MinWidth(0), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center), mygostyle.FontSize(ui.Untrack(func() float32 { return theme.ControlFontSize(style.font, 0) })), mygostyle.LineHeight(style.line), mygostyle.TextColor(base))
	motion.ApplyTransition(line)
	line.Style(mygostyle.Opacity(func() float32 {
		if status() == Pending {
			return .6
		}
		return 1
	}))
	return line.Children(func() { withTraceScope(traceScope{status, base, p.hovered}, content) })
}
func traceControl(e ui.Element, p TraceLineProps) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	style := traceStyleOf(t.Style)
	e.Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.AlignSelf(mygostyle.Start), mygostyle.Shrink(1), mygostyle.MaxWidth(mygostyle.Percent(100)), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Radius(t.Radius*style.radius), mygostyle.Cursor(mygostyle.CursorPointer)).DimDisabled(false).FocusRing(false)
	if p.Label != "" {
		e.Label(p.Label)
	}
	drawTraceFocus(e, e.FocusVisible)
	return e
}

func drawTraceFocus(e ui.Element, visible func() bool) {
	t := ui.Untrack(theme.TokensOf)
	look := traceStyleOf(t.Style)
	e.Style(mygostyle.When(visible, mygostyle.Shadow(mygostyle.BoxShadow{Spread: look.focusRing, Color: t.FocusRingColor().Alpha(look.focusAlpha)})))
}

// TraceAction returns an accessible native button for an action.
func TraceAction(p TraceLineProps, content func()) ui.Element {
	hovered := ui.NewSignal(false)
	button := traceControl(ui.ButtonBase().Disabled(p.disabled), p).Style(mygostyle.Gap(0)).OnHover(hovered.Set)
	p.hovered = hovered.Get
	return button.Children(func() { TraceLine(p, content) })
}

func (p TraceLineProps) disabled() bool {
	return p.Disabled || p.DisabledSource != nil && p.DisabledSource()
}
func TraceIcon(icon *ui.SVG, props ...TraceIconProps) ui.Element {
	p := TraceIconProps{}
	if len(props) > 0 {
		p = props[0]
	}
	size := traceStyleOf(ui.Untrack(theme.TokensOf).Style).icon
	root := ui.Box().Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).AccessHidden(true).IgnoreInput(true)
	if p.Suffix {
		root.Style(mygostyle.Margin(0, 0, 0, -4))
	}
	return root.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(mygostyle.Width(size), mygostyle.Height(size)).AccessHidden(true).IgnoreInput(true)
		}
	})
}

// TraceTitle inherits its direct line's status and hover color. Complete can
// explicitly override a running title to neutral. Native truncation keeps AX.
func TraceTitle(text string, props ...TraceTitleProps) ui.Element {
	p := TraceTitleProps{}
	if len(props) > 0 {
		p = props[0]
	}
	status, base := traceInheritedStyle(p.Status)
	measure := traceMeasurementFont()
	title := shimmer.Text(text, shimmer.Props{ActiveWhen: func() bool { return status() == Running && text != "" }, BaseSource: base, MeasureFont: &measure}).
		Style(mygostyle.MinWidth(0), mygostyle.Shrink(1), mygostyle.SingleLine(true))
	motion.ApplyTransition(title)
	if text == "" {
		title.Style(mygostyle.Width(0), mygostyle.Height(0))
	}
	return title
}
func TraceDescription(text string) ui.Element {
	description := ui.Text(text).
		Style(mygostyle.TextColor(theme.TokensOf().MutedForeground.Alpha(.7)), mygostyle.FontFeatures("tnum"), mygostyle.NoShrink(true), mygostyle.SingleLine(true))
	if text == "" {
		description.Style(mygostyle.Width(0), mygostyle.Height(0))
	}
	return description
}

// TraceLink creates a native text link for use inside a TraceLine.
func TraceLink(text, url string, props ...TraceLineProps) ui.Element {
	p := TraceLineProps{}
	if len(props) > 0 {
		p = props[0]
	}
	status, base := traceInheritedStyle(p.Status)
	style := traceStyleOf(ui.Untrack(theme.TokensOf).Style)
	link := ui.Link(text, url).Style(mygostyle.FontSize(ui.Untrack(func() float32 { return theme.ControlFontSize(style.font, 0) })), mygostyle.LineHeight(style.line), mygostyle.TextColor(base), mygostyle.MinWidth(0), mygostyle.Shrink(1), mygostyle.SingleLine(true)).Disabled(p.disabled).DimDisabled(false)
	if p.Label != "" {
		link.Label(p.Label)
	}
	if p.Status == Pending {
		link.Style(mygostyle.Opacity(.6))
	}
	tokens := theme.TokensReader()
	link.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		return mygostyle.Hover(mygostyle.TextColor(traceColor(tokens(), status(), true)))
	}))
	motion.ApplyTransition(link)
	return link
}

// TraceLinkWith creates one native link across the icon, title, description and
// suffix. p.Label names the link and defaults to the URL. The returned row
// reports Changed when the native link activates.
func TraceLinkWith(url string, p TraceLineProps, content func()) ui.Element {
	face := traceControl(ui.Row().Role(ui.RoleNone), TraceLineProps{})
	label := p.Label
	if label == "" {
		label = url
	}
	var link ui.Element
	face.Children(func() {
		link = ui.Link("", url).Key(traceLinkTarget).Label(label).
			Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Top(0), mygostyle.Right(0), mygostyle.Bottom(0)).Disabled(p.disabled).DimDisabled(false).FocusRing(false)
		over := ui.NewSignal(false)
		link.OnHover(over.Set)
		p.hovered = over.Get
		ui.Row().Key(traceLinkVisual).Style(mygostyle.MinWidth(0), mygostyle.Shrink(1)).IgnoreInput(true).
			Disabled(true).DimDisabled(false).AccessHidden(true).Children(func() { TraceLine(p, content) })
	})
	drawTraceFocus(face, link.FocusVisible)
	if url != "" {
		linkevent.Observe(link, func() { face.SetChanged() })
	} else {
		link.OnClick(func() { face.SetChanged() })
	}
	return face
}

// TraceCollapsibleTrigger styles an existing native trigger. Its content is
// line slots; the source chevron has its own four-DIP gap and physical rotation.
func TraceCollapsibleTrigger(trigger ui.Element, status TraceStatus, progress func() float32, content func()) ui.Element {
	return traceCollapsibleTrigger(trigger, func() TraceStatus { return status }, progress, content)
}

func traceCollapsibleTrigger(trigger ui.Element, status func() TraceStatus, progress func() float32, content func()) ui.Element {
	p := TraceLineProps{StatusSource: status}
	size := traceStyleOf(ui.Untrack(theme.TokensOf).Style).icon
	traceControl(trigger, p).Style(mygostyle.Gap(4))
	over := ui.NewSignal(false)
	trigger.OnHover(over.Set)
	p.hovered = over.Get
	motion.ApplyTransition(trigger.Style(mygostyle.TextColor(traceColorBinding(status, p.hovered))))
	return trigger.Children(func() {
		TraceLine(p, content)
		ui.Box().Key(traceChevronSlot).Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).AccessHidden(true).IgnoreInput(true).Children(func() {
			ui.Icon(traceChevronIcon).Style(mygostyle.Width(size), mygostyle.Height(size)).Style(mygostyle.Rotate(func() float32 {
				value := progress()
				if math.IsNaN(float64(value)) {
					return 0
				}
				return 90 * max(0, min(1, value))
			}), motion.Feedback(ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}, Pose: true})).AccessHidden(true).IgnoreInput(true)
		})
	})
}

// TraceCollapsibleContent styles the source inner panel. Its indentation and
// border remain physically left in RTL. The main component owns animated clip.
func TraceCollapsibleContent(content func()) ui.Element {
	tokens := theme.TokensReader()
	inner := ui.Column().Style(mygostyle.AlignSelf(mygostyle.Stretch), mygostyle.MinWidth(0), mygostyle.NoShrink(true), mygostyle.BorderWidth(0, 0, 0, 1)).
		Style(mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			style := traceStyleOf(t.Style)
			attrs := []mygostyle.Attr{mygostyle.Margin(style.panelTop, 0, tracePanelBottomMargin, style.panelLeft),
				mygostyle.BorderColor(t.Border), mygostyle.Padding(0, 4, 0, style.panelPadding), mygostyle.TextColor(t.MutedForeground)}
			if style.panelLine > 0 {
				attrs = append(attrs, mygostyle.LineHeight(style.panelLine))
			}
			return mygostyle.Of(attrs...)
		}))
	return inner.Children(func() {
		if content != nil {
			content()
		}
	})
}

// TraceCollapsible is controlled by caller state. KeepMounted is lazy until
// its first opening. Closed content leaves input/AX immediately while native
// measured height finishes the reversible 200ms disclosure animation.
func TraceCollapsible(open *ui.Signal[bool], p TraceCollapsibleProps) ui.Element {
	if open == nil {
		panic("conversation: TraceCollapsible requires an open signal")
	}
	status := p.StatusSource
	if status == nil {
		status = func() TraceStatus { return p.Status }
	}
	props := display.CollapsibleRootProps{Label: p.Label, Disabled: p.Disabled, KeepMounted: p.KeepMounted, OnOpenChange: p.OnOpenChange}
	return display.CollapsibleRoot(open, props, func(scope *display.CollapsibleScope) {
		scope.Trigger(display.CollapsibleTriggerProps{Style: func(trigger ui.Element) {
			traceCollapsibleTrigger(trigger.Role(ui.RoleButton).DimDisabled(false), status, func() float32 {
				if scope.Open() {
					return 1
				}
				return 0
			}, p.Trigger)
		}}, nil)
		scope.Content(display.CollapsibleContentProps{}, func() { TraceCollapsibleContent(p.Content) })
	})
}

func tracePath(parent, id string, index, ordinal int) string {
	if id == "" {
		return parent + "/i" + strconv.Itoa(index)
	}
	return parent + "/k" + strconv.Itoa(len(id)) + ":" + id + ":" + strconv.Itoa(ordinal)
}
func Trace(state *TraceState, steps []TraceStep) ui.Element {
	if state == nil {
		panic("conversation: Trace requires caller-owned state")
	}
	if state.Expanded == nil {
		state.Expanded = map[string]*ui.Signal[bool]{}
	}
	if state.paths == nil {
		state.paths = map[string]*ui.Signal[bool]{}
	}
	return traceSteps(state, steps, "").Role(ui.RoleGroup).Label("Trace")
}
func traceSteps(state *TraceState, steps []TraceStep, parent string) ui.Element {
	counts := map[string]int{}
	for _, step := range steps {
		counts[step.ID]++
	}
	seen := map[string]int{}
	return TraceGroup(func() {
		for i, step := range steps {
			ordinal := seen[step.ID]
			seen[step.ID]++
			path := tracePath(parent, step.ID, i, ordinal)
			line := func() {
				if step.Icon != nil {
					TraceIcon(step.Icon)
				}
				TraceTitle(step.Title)
				if step.Description != "" {
					TraceDescription(step.Description)
				}
			}
			expandable := step.Detail != "" || step.Content != nil || len(step.Children) > 0
			if expandable {
				values, key := state.paths, path
				topLevel := parent == "" && step.ID != "" && counts[step.ID] == 1
				if topLevel {
					values, key = state.Expanded, step.ID
				}
				open := step.Open
				if open == nil {
					open = values[key]
					if open == nil {
						open = ui.NewSignal(false)
						values[key] = open
					}
				}
				var model *ui.Signal[*ui.Signal[bool]]
				if step.Open == nil && topLevel && (step.OnOpenChange != nil || step.OnAction != nil) {
					model = ui.NewSignal(open)
					open = ui.NewSignal(open.Peek())
					ui.Watch(func() bool { return model.Get().Get() }, func(on, _ bool) { open.Set(on) })
				}
				TraceCollapsible(open, TraceCollapsibleProps{Label: step.Title, Status: step.Status, StatusSource: step.StatusSource, Disabled: step.Disabled, KeepMounted: step.KeepMounted, Trigger: line,
					OnOpenChange: func(next bool) {
						if model != nil {
							model.Peek().Set(next)
						}
						if step.OnOpenChange != nil {
							step.OnOpenChange(next)
						}
						if step.OnAction != nil {
							step.OnAction()
						}
						if model != nil {
							if current := state.Expanded[key]; current != nil {
								model.Set(current)
								open.Set(current.Peek())
							}
						}
					},
					Content: func() {
						if step.Detail != "" {
							ui.Text(step.Detail).Key(traceDetailSlot).Selectable()
						}
						if step.Content != nil {
							step.Content()
						}
						if len(step.Children) > 0 {
							traceSteps(state, step.Children, path)
						}
					},
				}).Key(traceNodeKey(path))
			} else if step.URL != "" {
				TraceLine(TraceLineProps{Status: step.Status, StatusSource: step.StatusSource}, func() {
					if step.Icon != nil {
						TraceIcon(step.Icon)
					}
					TraceLink(step.Title, step.URL, TraceLineProps{Disabled: step.Disabled})
					if step.Description != "" {
						TraceDescription(step.Description)
					}
				})
			} else if step.OnAction != nil {
				TraceAction(TraceLineProps{Status: step.Status, StatusSource: step.StatusSource, Label: step.Title, Disabled: step.Disabled}, line).Key(traceNodeKey(path)).OnClick(func() {
					step.OnAction()
				})
			} else {
				TraceLine(TraceLineProps{Status: step.Status, StatusSource: step.StatusSource}, line).Key(traceNodeKey(path))
			}
		}
	})
}
