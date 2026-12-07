package display

import (
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
)

// CarouselContainerProps configures the composed carousel. Selected values and
// OnSelect are SNAP indices, which may differ from the number of slides. Align
// defaults to center, as in the source primitive; its multiple-item examples
// explicitly choose CarouselAlignStart. Count is the number of CarouselItems.
type CarouselContainerProps struct {
	Key, Label string
	Count      int
	// Controller is application-owned. Options contains explicit source patches;
	// only supplied fields override compatibility props. Hooks are frame-only.
	Controller *CarouselController
	Options    *CarouselOptions
	// OptionsSource binds live option patches and takes precedence over Options.
	OptionsSource func() *CarouselOptions
	// Plugins is an ordered application-owned list: nil preserves, a non-nil
	// empty slice clears. Repeated identities/names follow source ordering.
	Plugins                  []CarouselPlugin
	Hooks                    CarouselWatchHooks
	Vertical, Loop, Disabled bool
	NoDrag                   bool
	Height                   float32
	Align                    CarouselAlign
	Contain                  CarouselContain
	// Duration/DragThreshold configure the nil-Controller/nil-Options/nil-Plugins
	// compatibility profile. Source engine options live in Options; a negative
	// Duration additionally requests the native instant-motion policy.
	Duration      time.Duration
	DragThreshold float32
	OnSelect      func(int)
}

type CarouselContentProps struct {
	// Nil uses the source's 16-DIP compensated leading padding. Point to zero
	// for no spacing. Negative/nonfinite values are treated as zero.
	Spacing *float32
	// SpacingSource binds live spacing and takes precedence over Spacing.
	SpacingSource func() float32
}

type CarouselItemProps struct {
	// Comparable, unique keys preserve editor and Local state across reorders.
	// Nil, noncomparable, nonreflexive or duplicate keys fall back to the index.
	Key   any
	Basis CarouselBasis
	// BasisSource binds the slide basis and takes precedence over Basis.
	BasisSource func() CarouselBasis
}

type CarouselControlProps struct {
	Label    string
	Disabled bool
	// Button overrides the default outline/icon-small styling when supplied.
	Button *control.ButtonProps
	// Content draws a custom icon or label. Loading shows the button's spinner.
	Content func()
}

// CarouselSnapshot is detached geometry/selection state for the resolved layout.
// Snaps are logical track translations in DIPs; Visible contains slide indices
// and includes partially visible slides during native dragging/animation.
type CarouselSnapshot struct {
	SelectedSnap, SlideCount         int
	Snaps                            []float32
	Visible                          []int
	CanScrollPrevious, CanScrollNext bool
	Loop                             bool
}

type carouselContainerKey string
type carouselIndexKey int
type carouselItemKey struct{ value any }
type carouselPart uint8

const (
	carouselViewportPart carouselPart = iota
	carouselTrackPart
	carouselPreviousPart
	carouselNextPart
)

type carouselBoundItem struct {
	index  int
	handle ui.Element
	basis  func() CarouselBasis
}

type carouselCompositionState struct {
	rtl             bool
	extent, spacing float32
	bases           []CarouselBasis
	readSpacing     func() float32
	geometry        carouselGeometry
}

type carouselCompositionBuild struct {
	root, viewport ui.Element
	navigation     []ui.Element
	state          *carouselCompositionState
	p              CarouselContainerProps
	selected       *int
	choose         func(int)
	keys           func(ui.Element)
	inContent      bool
	seen           []bool
	usedKeys       map[any]bool
	current        []carouselBoundItem
	readItems      func() ([]carouselBoundItem, bool)
	position       float32
	geometry       carouselGeometry
	controller     *carouselControllerBuild
	revision       *ui.Signal[uint64]
}

var carouselScopes sync.Map // map[*ui.Context]*carouselCompositionBuild

func (b *carouselCompositionBuild) axis() style.Axis {
	b.revision.Get()
	if b.controller.engine.resolved.Axis == CarouselVertical {
		return style.Vertical
	}
	return style.Horizontal
}

func (b *carouselCompositionBuild) linkNavigation() {
	if b.viewport.Valid() {
		for _, button := range b.navigation {
			button.Controls(b.viewport)
		}
	}
}

func carouselWithBuild(c *ui.Context, build *carouselCompositionBuild, children func()) {
	previous, nested := carouselScopes.Swap(c, build)
	defer func() {
		if nested {
			carouselScopes.Store(c, previous)
		} else {
			carouselScopes.Delete(c)
		}
	}()
	if children != nil {
		children()
	}
}

func carouselCurrent() *carouselCompositionBuild {
	if build, ok := carouselScopes.Load(ui.Current()); ok {
		return build.(*carouselCompositionBuild)
	}
	panic("display: Carousel composition requires CarouselContainer Children")
}

// CarouselContainer composes one CarouselContent and independent controls.
// It binds the selected snap and retains the viewport, track and slides.
func CarouselContainer(selected *ui.Signal[int], p CarouselContainerProps, children func()) ui.Element {
	return carouselControllerContainer(selected, p, children)
}

func CarouselContent(p CarouselContentProps, children func()) ui.Element {
	return carouselControllerContent(carouselCurrent(), p, children)
}

// CarouselContentFor mounts a retained slide for each unique key. It keeps
// each slide's children and editor state when keys move within the sequence.
// Count is derived from keys; each item's BasisSource can change independently.
func CarouselContentFor[K comparable](p CarouselContentProps, keys func() []K, itemProps func(K) CarouselItemProps, children func(K)) ui.Element {
	c, b := ui.Current(), carouselCurrent()
	type slot struct {
		key   K
		index int
	}
	rows := ui.NewMemoFunc(func() []slot {
		list := keys()
		order := make([]slot, len(list))
		seen := make(map[K]bool, len(list))
		for index, key := range list {
			if !reflect.ValueOf(&key).Elem().Comparable() || key != key || seen[key] {
				panic("display: CarouselContentFor requires unique comparable keys")
			}
			seen[key] = true
			order[index] = slot{key, index}
		}
		return order
	}, nil)
	mounted := make(map[K]carouselBoundItem)
	changed := ui.NewSignal(uint64(0)).OwnedWrite()
	count := func() int { return len(rows.Get()) }
	b.seen = nil
	b.readItems = func() ([]carouselBoundItem, bool) {
		order := rows.Get()
		changed.Get()
		items := make([]carouselBoundItem, 0, len(order))
		for _, row := range order {
			item, ok := mounted[row.key]
			if !ok {
				return nil, false
			}
			item.index = row.index
			items = append(items, item)
		}
		return items, true
	}
	return carouselControllerContent(b, p, func() {
		ui.ForStore(rows, func(row slot) K { return row.key }, func(row *ui.Store[slot]) {
			key := row.Peek().key
			props := itemProps(key)
			index := row.Select(func(value *slot) int { return value.index }).Get
			item := mountCarouselItem(b, carouselItemKey{key}, props, index, count)
			mounted[key] = item
			changed.Update(func(n uint64) uint64 { return n + 1 })
			ui.OnCleanup(func() {
				if mounted[key].handle == item.handle {
					delete(mounted, key)
					changed.Update(func(n uint64) uint64 { return n + 1 })
				}
			})
			if children != nil {
				item.handle.Children(func() {
					inContent := b.inContent
					b.inContent = true
					defer func() { b.inContent = inContent }()
					carouselWithBuild(c, b, func() { children(key) })
				})
			}
		})
	})
}

func CarouselItem(index int, p CarouselItemProps, children func()) ui.Element {
	b := carouselCurrent()
	if !b.inContent || index < 0 || index >= b.p.Count || b.seen[index] || index != len(b.current) {
		panic("display: CarouselItem requires each declared index in order inside CarouselContent")
	}
	b.seen[index] = true
	key := any(carouselIndexKey(index))
	if p.Key != nil && reflect.ValueOf(p.Key).Comparable() && p.Key == p.Key {
		candidate := carouselItemKey{p.Key}
		if !b.usedKeys[candidate] {
			key = candidate
		}
	}
	b.usedKeys[key] = true
	item := mountCarouselItem(b, key, p, func() int { return index }, func() int { return b.p.Count })
	b.current = append(b.current, item)
	if children != nil {
		item.handle.Children(children)
	}
	return item.handle
}

func mountCarouselItem(b *carouselCompositionBuild, key any, p CarouselItemProps, index, count func() int) carouselBoundItem {
	basis := p.BasisSource
	if basis == nil {
		basis = func() CarouselBasis { return p.Basis }
	}
	item := ui.Box().Key(key).Style(style.NoShrink(true), style.MinWidth(0)).
		Role(ui.RoleGroup).RoleDescription("slide").Label(func() string { return fmt.Sprintf("Slide %d of %d", index()+1, count()) })
	hidden := func() bool {
		b.revision.Get()
		_, shown := carouselControllerItemVisual(b, index(), item)
		return !shown && b.state.extent > 0
	}
	item.AccessHidden(hidden).IgnoreInput(hidden)
	size := func() float32 {
		b.revision.Get()
		index := index()
		g := b.geometry
		if index < len(g.sizes) {
			return g.sizes[index]
		}
		return 0
	}
	item.Style(style.Dynamic(func() style.Attr {
		axis := b.axis()
		shift, _ := carouselControllerItemVisual(b, index(), item)
		spacing := b.state.spacing
		if axis == style.Vertical {
			return style.Of(style.Width(style.Fill), style.Height(size()), style.Padding(spacing, 0, 0, 0), style.Y(shift))
		}
		if b.state.rtl {
			shift = -shift
		}
		return style.Of(style.Width(size()), style.PaddingStart(spacing), style.X(shift))
	}))
	return carouselBoundItem{ui.Untrack(index), item, basis}
}

// CarouselSnapshotOf reads a detached snapshot in the current composition.
// For live summaries, capture CarouselSnapshotReader while composing.
func CarouselSnapshotOf() CarouselSnapshot { return CarouselSnapshotReader()() }

func CarouselSnapshotReader() func() CarouselSnapshot {
	b := carouselCurrent()
	return func() CarouselSnapshot {
		b.revision.Get()
		e := b.controller.engine
		snapshot := CarouselSnapshot{SelectedSnap: e.selected, SlideCount: b.p.Count, Loop: e.geometry.loop}
		for _, snap := range e.geometry.snaps {
			snapshot.Snaps = append(snapshot.Snaps, float32(snap))
		}
		snapshot.CanScrollPrevious = e.geometry.counter(e.selected-1) != e.selected
		snapshot.CanScrollNext = e.geometry.counter(e.selected+1) != e.selected
		for _, item := range b.current {
			_, shown := carouselControllerItemVisual(b, item.index, item.handle)
			if shown {
				snapshot.Visible = append(snapshot.Visible, item.index)
			}
		}
		return snapshot
	}
}

func CarouselPrevious(p CarouselControlProps) ui.Element { return carouselControl(p, true) }

func CarouselNext(p CarouselControlProps) ui.Element { return carouselControl(p, false) }

func carouselControl(p CarouselControlProps, previous bool) ui.Element {
	b := carouselCurrent()
	e := b.controller.engine
	label, part, delta := "Next slide", carouselNextPart, 1
	if previous {
		label, part, delta = "Previous slide", carouselPreviousPart, -1
	}
	if p.Label != "" {
		label = p.Label
	}
	props := control.ButtonProps{Variant: control.Outline, Size: control.IconSmall}
	if p.Button != nil {
		props = *p.Button
	}
	props.Label = label
	unavailable := func() bool {
		b.revision.Get()
		return !e.ready || !e.resolved.Active || e.geometry.counter(e.selected+delta) == e.selected
	}
	vertical := func() bool { return b.axis() == style.Vertical }
	back := func() bool { return previous != (!vertical() && e.resolved.Direction == CarouselRTL) }
	button := carouselNavigationButton(props, p.Content, vertical, back).Key(part).Style(style.Position(style.Absolute))
	b.navigation = append(b.navigation, button)
	ui.Watch(unavailable, func(inactive, _ bool) {
		carouselReturnBoundaryFocus(b.root, button, inactive && !b.p.Disabled)
	})
	button.Disabled(func() bool {
		return props.Disabled || props.Loading || props.DisabledSource != nil && props.DisabledSource() ||
			props.LoadingSource != nil && props.LoadingSource() || p.Disabled || b.p.Disabled || unavailable()
	})
	button.Style(style.Dynamic(func() style.Attr {
		if b.axis() == style.Vertical {
			inset := style.Bottom(style.Offset(-48))
			if previous {
				inset = style.Top(style.Offset(-48))
			}
			return style.Of(style.Left(style.Percent(50)), style.TranslatePercent(-50, 0), inset)
		}
		inset := style.Right(style.Offset(-48))
		if previous != (e.resolved.Direction == CarouselRTL) {
			inset = style.Left(style.Offset(-48))
		}
		return style.Of(style.Top(style.Percent(50)), style.TranslatePercent(0, -50), inset)
	}))
	b.keys(button)
	return button.OnClick(func() { b.choose(e.selected + delta) })
}
