package display

import (
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type AccordionItem struct {
	Key, Title, Description string
	Open                    *bool
	// Trigger builds the visible, non-interactive title of the native
	// disclosure. Title names the button and its expanded content.
	Trigger func(*ui.Context)
	// KeepMounted retains the panel after its first opening. Initially closed
	// content is built lazily, so a hidden editor's AutoFocus cannot run.
	Disabled, KeepMounted bool
	// MountClosed overrides the root's eager panel mounting when non-nil.
	MountClosed *bool
	Content     func()
}

type AccordionProps struct {
	Items    []AccordionItem
	Single   bool
	Disabled bool
	// OpenKeys binds the set of open items to the caller. It takes precedence
	// over DefaultOpenKeys and item Open pointers. Accepted input updates it.
	OpenKeys *[]string
	// DefaultOpenKeys enables component-owned state when non-nil on mount.
	// An empty slice starts with all items closed. It supplies initial values
	// for all items and takes precedence over their Open pointers.
	DefaultOpenKeys []string
	// Bordered separates rounded items, as the upstream bordered example.
	Bordered bool
	// MountClosed builds and retains panels from the first frame, even when
	// closed. Gate explicit Focus and AutoFocus in retained content on open.
	MountClosed bool
	// HeadingLevel defaults to 3. Loop optionally wraps Up/Down at the ends.
	HeadingLevel int
	Loop         bool
	// TabOnly follows Base UI's document-order navigation. Disabled headers
	// remain reachable and are announced as unavailable. Loop is ignored.
	TabOnly bool
	// OnBeforeChange can reject the full proposed set of open items before
	// any trigger change is applied. External updates do not call it.
	OnBeforeChange func(nextOpenKeys []string) bool
	OnChange       func(openKeys []string)
	// StyleItem receives only this build's actual parts. Content is the inner
	// panel, invalid while it has not mounted. Do not retain these Elements.
	StyleItem func(*ui.Context, AccordionItemParts)
}

type AccordionItemParts struct {
	Key                    string
	Open                   bool
	Root, Trigger, Content ui.Element
}

type accordionBuiltItem struct {
	item    AccordionItem
	key     string
	root    ui.Element
	trigger ui.Element
}

type accordionPanelProgressKey struct{}

// CSS ease-out, used by the pinned animate-accordion-down/up utilities.
var accordionPanelEase = ui.CubicBezier(0, 0, .58, 1)

func accordionPanelProgress(c *ui.Context, trigger ui.Element, open bool) float32 {
	target := float32(0)
	if open {
		target = 1
	}
	if motion.Reduced(c) {
		return trigger.Jump(accordionPanelProgressKey{}, target)
	}
	return trigger.AnimateWith(accordionPanelProgressKey{}, target, 200*time.Millisecond, accordionPanelEase)
}

type accordionOpenState struct {
	Seen          bool
	Open          map[string]bool
	Triggers      map[string]*ui.Handle
	useDefaults   bool
	localOpenKeys []string
}

func accordionItemKey(it AccordionItem, i int) string {
	if it.Key != "" {
		return it.Key
	}
	return "item:" + strconv.Itoa(i)
}

// Accordion uses native disclosure inputs with stable item identities.
// Tab follows document order. By default, Up/Down/Home/End move between enabled
// headers. TabOnly uses document order alone and keeps unavailable headers in it.
func Accordion(c *ui.Context, p AccordionProps) ui.Element {
	t := theme.TokensOf(c)
	style := accordionStyleOf(t.Style)
	font := theme.ControlFontSize(c, style.font, 0)
	triggerX, panelX := style.x, style.panelX
	root := ui.Column(c).FillWidth().Gap(0)
	if p.Bordered {
		triggerX, panelX = max(16, triggerX), max(16, panelX)
		root.Gap(8)
	} else if style.rootRadius > 0 {
		root.Border(1, t.Border).Radius(t.Radius * style.rootRadius).Clip()
	}
	s := ui.Local(root, "shadcn.accordion", func() accordionOpenState {
		return accordionOpenState{
			Open: make(map[string]bool), Triggers: make(map[string]*ui.Handle),
			useDefaults: p.DefaultOpenKeys != nil, localOpenKeys: slices.Clone(p.DefaultOpenKeys),
		}
	})
	managedKeys := p.OpenKeys
	if managedKeys == nil && s.useDefaults {
		managedKeys = &s.localOpenKeys
	}
	var selectedKeys []string
	if managedKeys != nil {
		selectedKeys = *managedKeys
		if p.Single && len(selectedKeys) > 1 {
			selectedKeys = selectedKeys[:1]
		}
		p.Items = accordionItemsWithOpenKeys(p.Items, selectedKeys)
	} else if p.Single {
		chosen := -1
		for i, it := range p.Items {
			if it.Open != nil && *it.Open && (chosen < 0 || s.Seen && !s.Open[accordionItemKey(it, i)]) {
				chosen = i
				if s.Seen && !s.Open[accordionItemKey(it, i)] {
					break
				}
			}
		}
		for i, it := range p.Items {
			if it.Open != nil && i != chosen {
				*it.Open = false
			}
		}
	}
	clear(s.Open)
	var enabled []string
	last := -1
	for i, it := range p.Items {
		if it.Open == nil {
			continue
		}
		key := accordionItemKey(it, i)
		s.Open[key] = *it.Open
		if s.Triggers[key] == nil {
			s.Triggers[key] = &ui.Handle{}
		}
		if !p.TabOnly && !p.Disabled && !it.Disabled {
			enabled = append(enabled, key)
		}
		last = i
	}
	for key := range s.Triggers {
		if _, exists := s.Open[key]; !exists {
			delete(s.Triggers, key)
		}
	}
	s.Seen = true
	level := p.HeadingLevel
	if level < 1 || level > 6 {
		level = 3
	}
	changed := false
	root.Children(func() {
		built := make([]accordionBuiltItem, 0, len(p.Items))
		for i, it := range p.Items {
			if it.Open == nil {
				continue
			}
			key := accordionItemKey(it, i)
			item := ui.Column(c.Key(key)).FillWidth().Shrink(0)
			if p.Bordered {
				radius := style.rootRadius
				if radius == 0 && style.triggerRadius > 0 {
					radius = 1
				}
				item.Border(1, t.Border).Radius(t.Radius * radius).Clip()
			} else if i != last {
				item.InsetShadow(0, -1, 0, 0, t.Border)
			}
			item.Children(func() {
				var trigger ui.Element
				ui.Row(c).Role(ui.RoleHeading).Level(level).FillWidth().Children(func() {
					disabled := p.Disabled || it.Disabled
					tabDisabled := disabled && p.TabOnly
					proposed := disclosureProposal(it.Open, disabled || managedKeys != nil || p.OnBeforeChange != nil)
					trigger = ui.CollapsibleBase(c, proposed).Trigger
					tr := motion.ApplyTransition(c, trigger.FillWidth().Padding(style.y, triggerX).Gap(style.gap).AlignItems(ui.Start).
						Label(it.Title).Description(it.Description).TextColor(t.Foreground).FontSize(font).LineHeight(style.line).
						FontWeight(style.weight).Radius(t.Radius*style.triggerRadius).Border(1, ui.Transparent).FocusRing(false))
					inheritedDisabled := tr.IsDisabled()
					tr.Disabled(disabled && !tabDisabled)
					tr.Bind(s.Triggers[key])
					if tabDisabled {
						disableFocusableDisclosure(tr)
					}
					if disabled {
						tr.DimDisabled(false)
						if !inheritedDisabled {
							tr.Opacity(.5)
						}
					} else if !p.TabOnly {
						accordionKeys(tr, key, enabled, s.Triggers, p.Loop)
					}
					if tr.FocusVisible() && !tr.IsDisabled() {
						tr.Border(1, t.Ring)
						if style.ring > 0 {
							tr.Shadow(0, 0, 0, style.ring, t.Ring.Alpha(style.ringAlpha))
						}
					}
					if !disabled && tr.Changed() {
						var nextKeys []string
						if managedKeys != nil {
							nextKeys = accordionToggleKey(selectedKeys, key, *proposed, p.Single)
						} else if p.OnBeforeChange != nil {
							nextKeys = accordionOpenKeys(p, it.Open, *proposed)
						}
						if p.OnBeforeChange == nil || p.OnBeforeChange(slices.Clone(nextKeys)) {
							if managedKeys != nil {
								selectedKeys = nextKeys
								*managedKeys = nextKeys
							}
							*it.Open = *proposed
							// Native input is delivered as the trigger constructor
							// returns. Normalize again before reporting the user edit.
							if p.Single && *it.Open {
								for _, other := range p.Items {
									if other.Open != nil && other.Open != it.Open {
										*other.Open = false
									}
								}
							}
							changed = true
						}
					}
				})
				built = append(built, accordionBuiltItem{item: it, key: key, root: item, trigger: trigger})
			})
		}
		// A later trigger can close an earlier item in single mode. Build
		// every header and panel once the input has resolved the full set.
		for _, section := range built {
			it := section.item
			disabled := p.Disabled || it.Disabled
			itemFill := ui.Transparent
			if *it.Open && style.rootRadius > 0 {
				itemFill = t.Muted.Alpha(.5)
				section.root.Background(itemFill)
			}
			tr := section.trigger.Expanded(*it.Open)
			progress := accordionPanelProgress(c, tr, *it.Open)
			tr.Children(func() {
				if it.Trigger != nil {
					ui.Box(c).Grow(1).MinWidth(0).IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false).
						Children(func() { theme.WithSurface(c, itemFill, func() { it.Trigger(c) }) })
				} else {
					text := ui.Text(c, it.Title).Grow(1).MinWidth(0).IgnoreInput(disabled && p.TabOnly)
					if !disabled && tr.Hovered() {
						text.Underline().UnderlineOffset(4)
					}
				}
				chevron := indicator.ChevronDown(c).Size(style.icon, style.icon).FontSize(style.icon).
					TextColor(t.MutedForeground).Shrink(0).IgnoreInput(true).AccessHidden(true)
				if *it.Open {
					chevron.Rotate(180)
				}
			})
			section.root.Children(func() {
				mountClosed := p.MountClosed
				if it.MountClosed != nil {
					mountClosed = *it.MountClosed
				}
				content := func() { theme.WithSurface(c, itemFill, it.Content) }
				panel := disclosurePanel(c, tr, progress, it.Open, it.KeepMounted, mountClosed, it.Title, content, func(inner ui.Element) {
					inner.Padding(0, panelX, style.panelBottom).FontSize(font).LineHeight(style.line)
				})
				if p.StyleItem != nil {
					p.StyleItem(c, AccordionItemParts{Key: section.key, Open: *it.Open, Root: section.root, Trigger: tr, Content: panel})
				}
			})
		}
	})
	if changed {
		root.SetChanged()
		if p.OnChange != nil {
			if managedKeys != nil {
				p.OnChange(slices.Clone(selectedKeys))
			} else {
				p.OnChange(accordionOpenKeys(p, nil, false))
			}
		}
	}
	return root
}

func accordionItemsWithOpenKeys(items []AccordionItem, keys []string) []AccordionItem {
	cloned := slices.Clone(items)
	values := make([]bool, len(cloned))
	for i, item := range cloned {
		values[i] = slices.Contains(keys, accordionItemKey(item, i))
		cloned[i].Open = &values[i]
	}
	return cloned
}

func accordionToggleKey(keys []string, key string, open, single bool) []string {
	if single {
		if open {
			return []string{key}
		}
		return []string{}
	}
	next := slices.Clone(keys)
	if open {
		return append(next, key)
	}
	return slices.DeleteFunc(next, func(current string) bool { return current == key })
}

func accordionOpenKeys(p AccordionProps, changing *bool, next bool) []string {
	keys := make([]string, 0)
	for i, it := range p.Items {
		if it.Open == nil {
			continue
		}
		open := *it.Open
		if it.Open == changing {
			open = next
		} else if p.Single && changing != nil && next {
			open = false
		}
		if open {
			keys = append(keys, accordionItemKey(it, i))
		}
	}
	return keys
}

func accordionKeys(trigger ui.Element, key string, enabled []string, handles map[string]*ui.Handle, loop bool) {
	at := -1
	for i, id := range enabled {
		if id == key {
			at = i
			break
		}
	}
	if at < 0 {
		return
	}
	to := -1
	switch {
	case trigger.Shortcut(0, ui.KeyDown):
		to = at + 1
	case trigger.Shortcut(0, ui.KeyUp):
		to = at - 1
	case trigger.Shortcut(0, ui.KeyHome):
		to = 0
	case trigger.Shortcut(0, ui.KeyEnd):
		to = len(enabled) - 1
	default:
		return
	}
	if loop {
		to = (to + len(enabled)) % len(enabled)
	} else {
		to = max(0, min(to, len(enabled)-1))
	}
	handles[enabled[to]].Focus()
}

type CollapsibleProps struct {
	Label string
	// DefaultOpen seeds local state when CollapsibleWith receives a nil open pointer.
	DefaultOpen bool
	// KeepMounted retains content after its first opening. Explicit Focus or
	// AutoFocus in retained content must be conditional on open: MyGo's direct
	// Focus currently bypasses disabled ancestors.
	// Disabled keeps the trigger in keyboard order and blocks activation.
	Disabled, KeepMounted bool
	// MountClosed builds and retains the panel from the first frame. Gate
	// explicit Focus and AutoFocus in retained content on open.
	MountClosed bool
	// OnBeforeOpenChange can reject a trigger's proposed state. External
	// changes to the open value do not call it.
	OnBeforeOpenChange func(nextOpen bool) bool
	// Trigger styles/builds the native disclosure, allowing compound layouts.
	// Nil uses the default text-and-chevron trigger.
	Trigger      func(ui.Element)
	Content      func()
	OnOpenChange func(bool)
}

func Collapsible(c *ui.Context, label string, open *bool, content func()) ui.Element {
	return CollapsibleWith(c, open, CollapsibleProps{Label: label, Content: content})
}

// CollapsibleWith preserves local content with KeepMounted or MountClosed.
// Closed/closing content is immediately removed from input and accessibility,
// while its pixels complete the reversible native disclosure animation.
func CollapsibleWith(c *ui.Context, open *bool, p CollapsibleProps) ui.Element {
	t := theme.TokensOf(c)
	root := ui.Column(c).FillWidth().Shrink(0)
	open = disclosureOpenState(root, open, p.DefaultOpen)
	root.Children(func() {
		proposed := *open
		part := ui.CollapsibleBase(c, &proposed)
		tr := part.Trigger.Label(p.Label)
		if p.Trigger != nil {
			p.Trigger(tr)
		} else {
			tr.Padding(8).Radius(t.RadiusMD()).FillWidth().Children(func() {
				ui.Text(c, p.Label).Grow(1).IgnoreInput(p.Disabled)
				indicator.ChevronDown(c).Rotate(180 * part.Progress())
			})
		}
		if p.Disabled {
			disableFocusableDisclosure(tr)
			tr.Opacity(.5)
		}
		changed := !p.Disabled && acceptDisclosureChange(tr, open, &proposed, p.OnBeforeOpenChange)
		tr.Expanded(*open)
		disclosurePanel(c, tr, part.Progress(), open, p.KeepMounted, p.MountClosed, p.Label, p.Content, nil)
		if changed {
			root.SetChanged()
			if p.OnOpenChange != nil {
				p.OnOpenChange(*open)
			}
		}
	})
	return root
}

func disclosureOpenState(root ui.Element, open *bool, defaultOpen bool) *bool {
	if open != nil {
		return open
	}
	return ui.Local(root, "shadcn.disclosure.open", func() bool { return defaultOpen })
}

// The native constructor samples progress before delivering its pending input.
// A guarded trigger receives input through a separate value so rejection keeps
// the committed state and animation target intact.
func disclosureProposal(open *bool, guarded bool) *bool {
	if !guarded {
		return open
	}
	proposed := *open
	return &proposed
}

func acceptDisclosureChange(trigger ui.Element, open, proposed *bool, before func(bool) bool) bool {
	if trigger.IsDisabled() || !trigger.Changed() || before != nil && !before(*proposed) {
		return false
	}
	*open = *proposed
	return true
}

func disableFocusableDisclosure(trigger ui.Element) {
	// Keep the unavailable trigger in Tab order and block its activation.
	trigger.AccessDisabled(true).PassThrough().HandleInput(func(event ui.InputEvent) bool {
		return event.Kind == ui.InputKeyDown && event.Mods == 0 && (event.Key == ui.KeyEnter || event.Key == ui.KeySpace)
	})
}

func disclosurePanel(c *ui.Context, trigger ui.Element, progress float32, open *bool, keep, mountClosed bool, label string, content func(), style func(ui.Element)) ui.Element {
	mounted := ui.Local(trigger, "has-opened", func() bool { return false })
	if *open {
		*mounted = true
	}
	panel := ui.Local(trigger, "controlled-panel", func() ui.Handle { return ui.Handle{} })
	if !*open && panel.FocusWithin(c) {
		trigger.Focus()
	}
	fullyClosed := !*open && progress <= 0
	if !mountClosed && (!*mounted || fullyClosed && !keep) {
		return ui.Element{}
	}
	clip := ui.Column(c).FillWidth().Shrink(0).ClipY().Role(ui.RoleRegion).Label(label).
		Hidden(fullyClosed).AccessHidden(!*open).IgnoreInput(!*open).Disabled(!*open).DimDisabled(false)
	clip.Bind(panel)
	height := ui.Local(clip, "natural-height", func() float32 { return 0 })
	var inner ui.Element
	clip.Children(func() {
		inner = ui.Column(c).FillWidth().Shrink(0).Padding(0, 0, 16, 0).FontSize(14)
		if style != nil {
			style(inner)
		}
		inner.Children(content)
		inner.Draw(func(_ *ui.Painter, r ui.Rect) {
			if *height != r.H {
				*height = r.H
				c.Invalidate()
			}
		})
	})
	trigger.Controls(clip)
	// An initial zero-height clip may cull Draw; layout still measures inner.
	if previous := inner.LayoutBounds().H; previous > 0 {
		*height = previous
	}
	if progress < 1 {
		clip.Height(max(0, progress) * *height)
	}
	return inner
}
