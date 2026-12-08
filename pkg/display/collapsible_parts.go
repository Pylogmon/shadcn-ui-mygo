package display

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// CollapsibleRootProps separates the native disclosure state from its layout.
// KeepMounted retains content after its first opening. As with CollapsibleWith,
// explicit Focus/AutoFocus in retained children must be conditional on Open.
// Disabled keeps the trigger in keyboard order and blocks activation.
type CollapsibleRootProps struct {
	Label string
	// DefaultOpen seeds local state when CollapsibleRoot receives a nil signal.
	DefaultOpen           bool
	Disabled, KeepMounted bool
	// DisabledSource binds a live disabled state for every trigger.
	DisabledSource func() bool
	// OnBeforeOpenChange can reject a trigger's proposed state. External
	// changes to the open value do not call it.
	OnBeforeOpenChange func(nextOpen bool) bool
	OnOpenChange       func(bool)
}

type CollapsibleTriggerProps struct {
	Label string
	// Disabled keeps this trigger in keyboard order and blocks activation.
	Disabled bool
	// Style changes the existing native disclosure trigger. It must not retain
	// the Element. Nil supplies the usual text-and-chevron appearance.
	Style func(ui.Element)
}

type CollapsibleContentProps struct {
	Label string
	// MountClosed builds and retains the panel from the first frame. Gate
	// explicit Focus and AutoFocus in retained content on Open.
	MountClosed       bool
	MountClosedSource func() bool
}

// CollapsibleContentParts contains this build's actual clipping root and inner
// content. Put padding/gap on Content so the native height animation measures
// them; Root can take grid span, width, margin and alignment declarations.
type CollapsibleContentParts struct{ Root, Content ui.Element }

// CollapsibleScope supplies a disclosure's retained trigger and content.
type CollapsibleScope struct {
	open                 *ui.Signal[bool]
	props                CollapsibleRootProps
	progress             *ui.Animated
	root, trigger, panel ui.Element
	context              *ui.Context
	removed              bool
}

func CollapsibleRoot(open *ui.Signal[bool], p CollapsibleRootProps, build func(*CollapsibleScope)) ui.Element {
	if open == nil {
		open = ui.NewSignal(p.DefaultOpen)
	}
	c := ui.Current()
	tokens := theme.TokensReader()
	target := func() float32 {
		if open.Get() {
			return 1
		}
		return 0
	}
	progress := ui.NewAnimated(ui.Untrack(target), ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(0, 0, .58, 1)})
	type disclosureMotion struct {
		target  float32
		reduced bool
	}
	ui.Watch(func() disclosureMotion {
		return disclosureMotion{target(), tokens().ReduceMotion || motion.ReducedIn(c)}
	}, func(next, _ disclosureMotion) {
		if next.reduced {
			progress.Jump(next.target)
		} else {
			progress.Set(next.target)
		}
	})
	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true))
	scope := &CollapsibleScope{open: open, props: p, progress: progress, root: root, context: c}
	ui.OnCleanup(func() { scope.removed = true })
	root.Children(func() {
		if build != nil {
			build(scope)
		}
	})
	if !scope.trigger.Valid() {
		panic("display.CollapsibleRoot: declare one Trigger")
	}
	if scope.panel.Valid() {
		scope.trigger.Controls(scope.panel)
	}
	ui.Watch(open.Get, func(on, _ bool) {
		if !on && scope.panel.FocusWithin() {
			scope.trigger.Focus()
		}
	})
	return root
}

func (s *CollapsibleScope) Open() bool {
	s.checkMounted()
	return s.open.Get()
}

func (s *CollapsibleScope) Progress() float32 {
	s.checkMounted()
	return s.progress.Get()
}

func (s *CollapsibleScope) checkMounted() {
	if s.removed {
		panic("display.CollapsibleScope: the disclosure has been removed")
	}
}

func (s *CollapsibleScope) Trigger(p CollapsibleTriggerProps, children func()) ui.Element {
	s.checkMounted()
	if s.trigger.Valid() {
		panic("display.CollapsibleRoot: declare one Trigger")
	}
	label := p.Label
	if label == "" {
		label = s.props.Label
	}
	disabled := func() bool {
		return s.props.Disabled || p.Disabled || s.props.DisabledSource != nil && s.props.DisabledSource()
	}
	trigger := ui.CollapsibleBase(s.open).Trigger.Key("collapsible-trigger").Label(label).
		AccessDisabled(disabled).PassThrough(disabled).OnClick(func() {
		next := !s.open.Peek()
		if disabled() || s.props.OnBeforeOpenChange != nil && !s.props.OnBeforeOpenChange(next) {
			return
		}
		s.open.Set(next)
		s.context.Post(func() {
			if s.removed {
				return
			}
			s.root.SetChanged()
			if s.props.OnOpenChange != nil {
				s.props.OnOpenChange(next)
			}
		})
	})
	s.trigger = trigger
	if p.Style != nil {
		p.Style(trigger)
	} else {
		t := ui.Untrack(theme.TokensOf)
		trigger.Style(style.Width(style.Fill), style.Padding(8), style.Gap(8), style.Align(style.Center), style.Radius(t.RadiusMD()))
	}
	trigger.Style(style.When(disabled, style.Opacity(.5)))
	trigger.Children(func() {
		if children != nil {
			children()
			return
		}
		if p.Style == nil {
			ui.Text(label).Style(style.Grow(1), style.MinWidth(0)).IgnoreInput(true)
			indicator.ChevronDown().Style(style.When(s.Open, style.Rotate(180)))
		}
	})
	return trigger
}

func (s *CollapsibleScope) Content(p CollapsibleContentProps, children func()) CollapsibleContentParts {
	s.checkMounted()
	if s.panel.Valid() {
		panic("display.CollapsibleRoot: declare one Content")
	}
	label := p.Label
	if label == "" {
		label = s.props.Label
	}
	closed := func() bool { return !s.open.Get() }
	hidden := func() bool { return closed() && s.Progress() <= 0 }
	panel := ui.Column().Key("collapsible-content").Role(ui.RoleRegion).Label(label).
		Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Overflow(style.ClipY)).
		AccessHidden(closed).IgnoreInput(closed).Disabled(closed).DimDisabled(false).Hidden(hidden).
		OnFocusLeave(func() {
			if closed() && s.trigger.Valid() {
				s.trigger.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	s.panel = panel
	var inner ui.Element
	panel.Children(func() {
		inner = ui.Column().Key("collapsible-inner").Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true))
		inner.Children(func() {
			opened := ui.NewSignal(s.open.Peek())
			if s.props.KeepMounted {
				ui.Watch(s.open.Get, func(open, _ bool) {
					if open {
						opened.Set(true)
					}
				})
			}
			ui.Show(func() bool {
				return p.MountClosed || p.MountClosedSource != nil && p.MountClosedSource() ||
					s.open.Get() || s.Progress() > 0 || s.props.KeepMounted && opened.Get()
			}, children)
		})
	})
	contentSize := inner.Size()
	panel.Style(style.Height(func() style.Length {
		p := s.Progress()
		if p >= 1 {
			return style.Auto
		}
		return style.Offset(max(0, p) * contentSize.Get().Height)
	}))
	return CollapsibleContentParts{Root: panel, Content: inner}
}
