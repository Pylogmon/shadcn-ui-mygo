package control

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComboboxHostedContentProps describes content whose independent window already
// owns placement and visibility. Native uses that window's native Theme metrics.
type ComboboxHostedContentProps struct {
	Label     string
	Native    bool
	MaxHeight float32
	// OnTab reports an accepted Tab dismissal after the current Root updates Open.
	OnTab func(backward bool)
	// OpenComplete is the owning host's current entry completion, not a timer
	// retained by the control. The host owns presence and close query cleanup.
	OpenComplete bool
	// OpenKey carries the opening arrow from the parent trigger to a child grid.
	OpenKey ui.Key
}

func (b *ComboboxScope[T]) HostedTrigger(p ComboboxTriggerProps, children func()) ui.Element {
	b.hosted = true
	return b.Trigger(p, children)
}

func (b *ComboboxScope[T]) DismissHosted() bool {
	return b.setOpen(false, "outside-press", ui.KeyUnknown)
}

// HostedContent mounts the editor and list inside the flyout's own window.
func (b *ComboboxScope[T]) HostedContent(p ComboboxHostedContentProps, children func()) ui.Element {
	b.hosted, b.native, b.popupInput = true, p.Native, true
	b.label, b.onTab, b.openKey = p.Label, p.OnTab, p.OpenKey
	b.maxHeight = func() float32 { return p.MaxHeight }
	panel := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).
		IgnoreInput(func() bool { return !b.model.Get().Open }).AccessHidden(func() bool { return !b.model.Get().Open }).
		OnKey(func(event ui.KeyEvent) bool {
			if event.Key != ui.KeyTab || event.Mods&^ui.Shift != 0 || !b.model.Peek().Open {
				return false
			}
			return b.tabFromContent(event.Mods&ui.Shift != 0)
		})
	b.buildContent(panel, children)
	return panel
}

func (b *ComboboxScope[T]) ResetHostedQuery() { b.setQuery("", "close-complete") }
