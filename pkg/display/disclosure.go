package display

import (
	"slices"
	"strconv"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type AccordionItem struct {
	Key, Title, Description string
	Open                    *ui.Signal[bool]
	// Trigger builds the visible, non-interactive title of the native
	// disclosure. Title names the button and its expanded content.
	Trigger func()
	// KeepMounted retains the panel after its first opening. Initially closed
	// content is built lazily, so a hidden editor's AutoFocus cannot run.
	Disabled, KeepMounted bool
	// MountClosed overrides the root's eager panel mounting when non-nil.
	MountClosed *bool
	Content     func()
}

type AccordionProps struct {
	Items       []AccordionItem
	ItemsSource func() []AccordionItem
	Single      bool
	Disabled    bool
	// DisabledSource binds a live disabled state for the accordion.
	DisabledSource func() bool
	// OpenKeys binds the set of open items to the caller. It takes precedence
	// over DefaultOpenKeys and item Open pointers. Accepted input updates it.
	OpenKeys *ui.Signal[[]string]
	// DefaultOpenKeys enables component-owned state when non-nil on mount.
	// An empty slice starts with all items closed. It supplies initial values
	// for all items and takes precedence over their Open pointers.
	DefaultOpenKeys []string
	// Bordered separates rounded items, as the upstream bordered example.
	Bordered bool
	// MountClosed builds and retains panels from the first frame, even when
	// closed. Gate explicit Focus and AutoFocus in retained content on open.
	MountClosed       bool
	MountClosedSource func() bool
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
	// StyleItem styles the retained elements for each mounted item. Content is
	// the inner panel. Use Open as a binding for styles that follow expansion.
	StyleItem func(AccordionItemParts)
}

type AccordionItemParts struct {
	Key                    string
	Open                   func() bool
	Root, Trigger, Content ui.Element
}

func accordionItemKey(it AccordionItem, i int) string {
	if it.Key != "" {
		return it.Key
	}
	return "item:" + strconv.Itoa(i)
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

type CollapsibleProps struct {
	Label string
	// DefaultOpen seeds local state when CollapsibleWith receives a nil open pointer.
	DefaultOpen bool
	// KeepMounted retains content after its first opening. Explicit Focus or
	// AutoFocus in retained content must be conditional on open: MyGo's direct
	// Focus currently bypasses disabled ancestors.
	// Disabled keeps the trigger in keyboard order and blocks activation.
	Disabled, KeepMounted bool
	DisabledSource        func() bool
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

// Accordion builds independently keyed disclosures and an optional shared
// selection model for the set of expanded keys.
func Accordion(p AccordionProps) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	scale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) })
	look := func() accordionStyle { return accordionStyleOf(tokens().Style) }
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill))
	if p.Bordered {
		root.Style(mygostyle.Gap(8))
	} else {
		root.Style(mygostyle.Dynamic(func() mygostyle.Attr {
			t, shape := tokens(), look()
			if shape.rootRadius == 0 {
				return mygostyle.Of()
			}
			return mygostyle.Of(mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border), mygostyle.Radius(t.Radius*shape.rootRadius), mygostyle.Overflow(mygostyle.Clip))
		}))
	}
	managed := p.OpenKeys
	if managed == nil && p.DefaultOpenKeys != nil {
		managed = ui.NewSignalFunc(slices.Clone(p.DefaultOpenKeys), slices.Equal)
	}
	type itemRow struct {
		key  string
		item AccordionItem
	}
	rows := ui.NewMemoFunc(func() []itemRow {
		items := p.Items
		if p.ItemsSource != nil {
			items = p.ItemsSource()
		}
		rows := make([]itemRow, 0, len(items))
		seen := make(map[string]bool, len(items))
		for i, item := range items {
			if managed == nil && item.Open == nil {
				continue
			}
			key := accordionItemKey(item, i)
			if seen[key] {
				panic("display.Accordion: duplicate key " + key)
			}
			seen[key] = true
			rows = append(rows, itemRow{key, item})
		}
		return rows
	}, nil)
	if p.Single && managed == nil {
		initial := true
		var pending string
		normalize := func(chosen string) {
			current := rows.Peek()
			for _, row := range current {
				if row.key == chosen && row.item.Open.Peek() {
					for _, other := range current {
						if other.key != chosen {
							other.item.Open.Set(false)
						}
					}
					return
				}
			}
		}
		ui.WatchFunc(func() []string {
			var open []string
			for _, row := range rows.Get() {
				if row.item.Open.Get() {
					open = append(open, row.key)
				}
			}
			return open
		}, func(open, previous []string) {
			first := initial
			initial = false
			if len(open) < 2 {
				return
			}
			chosen := open[0]
			for _, key := range open {
				if !slices.Contains(previous, key) {
					chosen = key
					break
				}
			}
			if first {
				normalize(chosen)
			} else if pending == "" {
				pending = chosen
				c.Post(func() {
					if root.Valid() {
						normalize(pending)
					}
					pending = ""
				})
			}
		}, slices.Equal)
	}
	states := make(map[string]*ui.Signal[bool])
	current := func() []string {
		if managed != nil {
			keys := managed.Peek()
			if p.Single && len(keys) > 1 {
				keys = keys[:1]
			}
			return keys
		}
		var keys []string
		for _, item := range rows.Peek() {
			if state := states[item.key]; state != nil && state.Peek() {
				keys = append(keys, item.key)
			}
		}
		return keys
	}
	level := p.HeadingLevel
	if level < 1 || level > 6 {
		level = 3
	}
	handles := make(map[string]ui.Element)
	groupDisabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	root.Children(func() {
		ui.ForStore(rows, func(item itemRow) string { return item.key }, func(row *ui.Store[itemRow]) {
			key, item := row.Peek().key, row.Peek().item
			state := item.Open
			if managed != nil || state == nil {
				state = ui.NewSignal(false)
			}
			states[key] = state
			if managed != nil {
				ui.Watch(func() bool {
					keys := managed.Get()
					if p.Single && len(keys) > 1 {
						keys = keys[:1]
					}
					return slices.Contains(keys, key)
				}, func(open, _ bool) { state.Set(open) })
			}
			disabled := func() bool { return groupDisabled() || row.Get().item.Disabled }
			title := func() string { return row.Get().item.Title }
			var proposed []string
			section := CollapsibleRoot(state, CollapsibleRootProps{
				Label: item.Title, DisabledSource: disabled, KeepMounted: item.KeepMounted,
				OnBeforeOpenChange: func(next bool) bool {
					proposed = accordionToggleKey(current(), key, next, p.Single)
					return p.OnBeforeChange == nil || p.OnBeforeChange(slices.Clone(proposed))
				},
				OnOpenChange: func(bool) {
					if managed != nil {
						managed.Set(slices.Clone(proposed))
					}
					if p.Single {
						for other, state := range states {
							if other != key {
								state.Set(false)
							}
						}
					}
					keys := slices.Clone(proposed)
					c.Post(func() {
						if root.Valid() {
							root.SetChanged()
							if p.OnChange != nil {
								p.OnChange(keys)
							}
						}
					})
				},
			}, func(scope *CollapsibleScope) {
				var trigger ui.Element
				ui.Row().Role(ui.RoleHeading).Level(level).Style(mygostyle.Width(mygostyle.Fill)).Children(func() {
					trigger = scope.Trigger(CollapsibleTriggerProps{Label: item.Title, Style: func(e ui.Element) {
						e.Label(title).Description(func() string { return row.Get().item.Description }).FocusRing(false).Style(mygostyle.Width(mygostyle.Fill),
							mygostyle.Align(mygostyle.Start), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Transparent),
							mygostyle.Dynamic(func() mygostyle.Attr {
								t, shape := tokens(), look()
								padding := shape.x
								if p.Bordered {
									padding = max(16, padding)
								}
								return mygostyle.Of(mygostyle.Padding(shape.y, padding), mygostyle.Gap(shape.gap),
									mygostyle.TextColor(t.Foreground), mygostyle.FontSize(shape.font*scale), mygostyle.LineHeight(shape.line),
									mygostyle.FontWeight(mygostyle.Weight(shape.weight)), mygostyle.Radius(t.Radius*shape.triggerRadius),
									mygostyle.When(func() bool { return !tokens().DisableFocusRings && e.FocusVisible() }, mygostyle.BorderColor(t.Ring), mygostyle.Shadow(mygostyle.BoxShadow{Spread: shape.ring, Color: t.Ring.Alpha(shape.ringAlpha)})))
							}))
						if !p.TabOnly {
							e.Disabled(disabled).DimDisabled(false)
						}
						motion.ApplyTransition(e)
					}}, func() {
						ui.DynamicOn(func() *itemRow { return new(row.Get()) }, func(current *itemRow) {
							if content := current.item.Trigger; content != nil {
								ui.Box().Style(mygostyle.Grow(1), mygostyle.MinWidth(0)).IgnoreInput(true).AccessHidden(true).Children(content)
							} else {
								ui.Text(title).Style(mygostyle.Grow(1), mygostyle.MinWidth(0))
							}
						})
						indicator.ChevronDown().Style(mygostyle.Dynamic(func() mygostyle.Attr {
							icon := look().icon
							return mygostyle.Of(mygostyle.Width(icon), mygostyle.Height(icon), mygostyle.FontSize(icon), mygostyle.TextColor(tokens().MutedForeground))
						}), mygostyle.NoShrink(true),
							mygostyle.When(scope.Open, mygostyle.Rotate(180))).IgnoreInput(true).AccessHidden(true)
					})
				})
				handles[key] = trigger
				ui.OnCleanup(func() {
					if handles[key] == trigger {
						delete(handles, key)
						delete(states, key)
					}
				})
				if !p.TabOnly {
					trigger.OnKey(func(e ui.KeyEvent) bool {
						if e.Mods != 0 || disabled() {
							return false
						}
						var enabled []string
						for _, item := range rows.Peek() {
							if !item.item.Disabled {
								enabled = append(enabled, item.key)
							}
						}
						at := slices.Index(enabled, key)
						next := at
						switch e.Key {
						case ui.KeyDown:
							next++
						case ui.KeyUp:
							next--
						case ui.KeyHome:
							next = 0
						case ui.KeyEnd:
							next = len(enabled) - 1
						default:
							return false
						}
						if p.Loop {
							next = (next + len(enabled)) % len(enabled)
						} else {
							next = max(0, min(next, len(enabled)-1))
						}
						handles[enabled[next]].Focus()
						return true
					})
				}
				mount := func() bool {
					if local := row.Get().item.MountClosed; local != nil {
						return *local
					}
					return p.MountClosed || p.MountClosedSource != nil && p.MountClosedSource()
				}
				content := scope.Content(CollapsibleContentProps{Label: item.Title, MountClosedSource: mount}, func() {
					ui.DynamicOn(func() *itemRow { return new(row.Get()) }, func(current *itemRow) {
						if render := current.item.Content; render != nil {
							render()
						}
					})
				})
				content.Root.Label(title)
				content.Content.Style(mygostyle.Dynamic(func() mygostyle.Attr {
					shape := look()
					x := shape.panelX
					if p.Bordered {
						x = max(16, x)
					}
					return mygostyle.Of(mygostyle.Padding(0, x, shape.panelBottom, x), mygostyle.FontSize(shape.font*scale), mygostyle.LineHeight(shape.line))
				}))
				if p.StyleItem != nil {
					p.StyleItem(AccordionItemParts{Key: key, Open: state.Get, Root: scope.root, Trigger: trigger, Content: content.Content})
				}
			}).Key(key)
			section.Style(mygostyle.Dynamic(func() mygostyle.Attr {
				t, shape := tokens(), look()
				var attrs []mygostyle.Attr
				if p.Bordered {
					radius := shape.rootRadius
					if radius == 0 && shape.triggerRadius > 0 {
						radius = 1
					}
					attrs = append(attrs, mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border), mygostyle.Radius(t.Radius*radius), mygostyle.Overflow(mygostyle.Clip))
				} else if items := rows.Get(); len(items) > 0 && items[len(items)-1].key != key {
					attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{Y: -1, Color: t.Border, Inset: true}))
				}
				if shape.rootRadius > 0 && state.Get() {
					attrs = append(attrs, mygostyle.Background(t.Muted.Alpha(.5)))
				}
				return mygostyle.Of(attrs...)
			}))
		})
	})
	return root
}

func Collapsible(label string, open *ui.Signal[bool], content func()) ui.Element {
	return CollapsibleWith(open, CollapsibleProps{Label: label, Content: content})
}

func CollapsibleWith(open *ui.Signal[bool], p CollapsibleProps) ui.Element {
	return CollapsibleRoot(open, CollapsibleRootProps{Label: p.Label, DefaultOpen: p.DefaultOpen,
		Disabled: p.Disabled, DisabledSource: p.DisabledSource, KeepMounted: p.KeepMounted, OnBeforeOpenChange: p.OnBeforeOpenChange, OnOpenChange: p.OnOpenChange},
		func(scope *CollapsibleScope) {
			scope.Trigger(CollapsibleTriggerProps{Style: p.Trigger}, nil)
			scope.Content(CollapsibleContentProps{MountClosed: p.MountClosed}, p.Content)
		})
}
