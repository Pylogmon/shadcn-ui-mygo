package overlay

import (
	"slices"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type DrawerIndentProps struct {
	Scale        float32
	Lift, Radius *float32
}

type drawerIndentScope struct {
	drawers *ui.Signal[[]drawerIndentEntry]
	release *ui.Animated
	reduced func() bool
	held    *ui.Signal[bool]
}

type drawerIndentEntry struct {
	progress ui.Reader[float32]
	open     *ui.Signal[bool]
}

var drawerIndentScopes sync.Map // map[*ui.Context]*drawerIndentScope

func (f *drawerIndentScope) add(progress ui.Reader[float32], open *ui.Signal[bool]) {
	f.drawers.Update(func(values []drawerIndentEntry) []drawerIndentEntry {
		return append(slices.Clone(values), drawerIndentEntry{progress, open})
	})
	ui.OnCleanup(func() {
		f.drawers.Update(func(values []drawerIndentEntry) []drawerIndentEntry {
			return slices.DeleteFunc(slices.Clone(values), func(entry drawerIndentEntry) bool { return entry.progress == progress })
		})
		if from := progress.Peek(); !f.reduced() && from > f.release.Peek() {
			f.release.Jump(from)
			replaced := slices.ContainsFunc(f.drawers.Peek(), func(entry drawerIndentEntry) bool { return entry.open.Peek() })
			f.held.Set(replaced)
			if !replaced {
				f.release.Set(0)
			}
		}
	})
}

func (f *drawerIndentScope) progress() float32 {
	v := f.release.Get()
	for _, entry := range f.drawers.Get() {
		v = max(v, entry.progress.Get())
	}
	return v
}

// DrawerProvider coordinates the page pose for the drawers in its content.
func DrawerProvider(content func()) {
	if content == nil {
		return
	}
	c := ui.Current()
	scope := &drawerIndentScope{
		drawers: ui.NewSignalFunc[[]drawerIndentEntry](nil, nil).OwnedWrite(),
		release: ui.NewAnimated(0, ui.Animation{Duration: 450 * time.Millisecond, Ease: motion.EaseOut}),
		reduced: motion.ReducedSource(),
		held:    ui.NewSignal(false),
	}
	type replacement struct {
		held, open bool
		progress   float32
		release    float32
	}
	ui.Watch(func() replacement {
		next := replacement{held: scope.held.Get()}
		if next.held {
			next.release = scope.release.Get()
			for _, entry := range scope.drawers.Get() {
				next.open = entry.open.Get() || next.open
				next.progress = max(next.progress, entry.progress.Get())
			}
		}
		return next
	}, func(next, _ replacement) {
		if !next.held {
			return
		}
		switch {
		case next.progress >= next.release:
			scope.held.Set(false)
			scope.release.Jump(0)
		case !next.open:
			scope.held.Set(false)
			scope.release.Set(0)
		}
	})
	previous, nested := drawerIndentScopes.Swap(c, scope)
	defer func() {
		if nested {
			drawerIndentScopes.Store(c, previous)
		} else {
			drawerIndentScopes.Delete(c)
		}
	}()
	content()
}

// DrawerIndentBackground paints the area behind the indented page.
func DrawerIndentBackground() ui.Element {
	e := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
		s.ZIndex(-1), s.Background(theme.TokensOf().Muted), s.Opacity(0)).IgnoreInput(true).AccessHidden(true)
	if scope, ok := drawerIndentScopes.Load(ui.Current()); ok {
		e.Style(s.Opacity(scope.(*drawerIndentScope).progress))
	}
	return e
}

func DrawerIndent(p DrawerIndentProps, content func()) ui.Element {
	t := theme.TokensOf()
	e := ui.Column().Style(s.MinWidth(0), s.Background(t.Background), s.Overflow(s.Clip))
	if raw, ok := drawerIndentScopes.Load(ui.Current()); ok {
		scope := raw.(*drawerIndentScope)
		scale := p.Scale
		if !drawerFinite(scale) || scale <= 0 || scale > 1 {
			scale = .96
		}
		lift, radius := modalSpace(p.Lift, 12), modalSpace(p.Radius, t.RadiusXL())
		e.Style(s.Origin(.5, 0), s.Scale(func() float32 { return 1 - (1-scale)*scope.progress() }),
			s.Y(func() float32 { return -lift * scope.progress() }), s.Radius(func() float32 { return radius * scope.progress() }),
			motion.Feedback(ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true}))
	}
	if content != nil {
		e.Children(content)
	}
	return e
}
