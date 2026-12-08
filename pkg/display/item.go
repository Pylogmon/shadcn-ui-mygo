package display

import (
	"math"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/itemlayout"
	"github.com/pylogmon/shadcn-ui-mygo/internal/linkevent"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type ItemVariant uint8

const (
	ItemDefault ItemVariant = iota
	ItemOutline
	ItemMuted
)

type ItemSize uint8

const (
	ItemDefaultSize ItemSize = iota
	ItemSmall
	ItemExtraSmall
)

type ItemPrimaryKind uint8

const (
	ItemPrimaryButton ItemPrimaryKind = iota
	ItemPrimaryLink
)

// ItemPrimary supplies the primary action for the media/body region. Header,
// Footer and Actions remain sibling controls and never activate this action.
// Link uses MyGo's actual Link widget, including its native URL/router policy.
type ItemPrimary struct {
	Kind           ItemPrimaryKind
	Label, URL     string
	Disabled       bool
	DisabledSource func() bool
	Handle         *ui.Element
	OnActivate     func()
}

type ItemProps struct {
	// Key is stable among siblings; give every grouped/reordered item a unique key.
	Key                           string
	Title, Description            string
	Label                         string
	Variant                       ItemVariant
	Size                          ItemSize
	Disabled, Invalid             bool
	DisabledSource, InvalidSource func() bool
	// Leading/Trailing retain the original API. Media/Actions take precedence.
	Leading, Trailing func()
	Media             *ItemMediaProps
	Header, Footer    func()
	Content, Actions  func()
	// When Primary is set, Content and media are non-interactive visuals. Put
	// buttons/editors in Actions, Header or Footer; they keep their own focus.
	Primary *ItemPrimary
}

type itemSlot uint8

const (
	itemHeaderSlot itemSlot = iota
	itemMiddleSlot
	itemPrimarySlot
	itemTargetSlot
	itemVisualSlot
	itemMediaSlot
	itemBodySlot
	itemActionsSlot
	itemFooterSlot
)

type itemKey struct{ key string }

var itemScopes sync.Map // map[*ui.Context]*itemFrame
type itemFrame struct {
	size           ItemSize
	hasDescription bool
}

func itemScope() *itemFrame {
	if raw, ok := itemScopes.Load(ui.Current()); ok {
		return raw.(*itemFrame)
	}
	return nil
}

func itemPartSize(frame *itemFrame, sizes []ItemSize) ItemSize {
	if len(sizes) > 0 {
		return sizes[0]
	}
	if frame != nil {
		return frame.size
	}
	return ItemDefaultSize
}

var itemColorEase = ui.CubicBezier(.4, 0, .2, 1)

func (p ItemProps) disabled() bool {
	return p.Disabled || p.DisabledSource != nil && p.DisabledSource()
}
func (p ItemProps) invalid() bool { return p.Invalid || p.InvalidSource != nil && p.InvalidSource() }

// Item is a composed surface. Its returned outer Element reports Changed when
// the optional Primary activates; use Primary.OnActivate or Changed once, rather
// than treating the outer non-interactive container as a clickable button.
func Item(p ItemProps) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	dropdown := p.Size == ItemExtraSmall && itemlayout.InDropdown()
	gap := func() float32 { return itemStyleOf(tokens().Style).size(p.Size).gap }
	transition := ui.Transition{Animation: ui.Animation{Duration: motion.Fast, Ease: itemColorEase}, Colors: true}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap), s.BorderWidth(1), motion.Feedback(transition),
		s.When(p.disabled, s.Opacity(.5)),
		s.Dynamic(func() s.Attr {
			t := tokens()
			style := itemStyleOf(t.Style)
			dimensions := style.size(p.Size)
			if dropdown {
				dimensions.x, dimensions.y = 0, 0
			}
			background, border := s.Transparent, s.Transparent
			switch p.Variant {
			case ItemOutline:
				border = t.Border
			case ItemMuted:
				background = t.Muted.Alpha(.5)
			}
			if p.invalid() {
				border = t.Destructive
			}
			return s.Of(s.Padding(dimensions.y, dimensions.x), s.Radius(t.Radius*style.radius), s.BorderColor(border),
				s.Background(background), s.TextColor(t.Foreground), s.FontSize(theme.ControlFontSizeIn(c, style.font, 0)), s.LineHeight(style.line))
		})).Disabled(p.disabled).Invalid(p.invalid).DimDisabled(false)
	if p.Key != "" {
		root.Key(itemKey{p.Key})
	}
	if p.Label != "" {
		root.Role(ui.RoleGroup).Label(p.Label)
	}
	primaryDisabled := func() bool {
		return p.Primary != nil && (p.Primary.Disabled || p.Primary.DisabledSource != nil && p.Primary.DisabledSource())
	}
	var primary ui.Element
	root.Children(func() {
		c := ui.Current()
		frame := itemFrame{size: p.Size}
		old, nested := itemScopes.Swap(c, &frame)
		defer func() {
			if nested {
				itemScopes.Store(c, old)
			} else {
				itemScopes.Delete(c)
			}
		}()
		var media ui.Element
		if p.Header != nil {
			ItemHeader(p.Header)
		}
		ui.Row().Key(itemMiddleSlot).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap), s.Align(s.Center), s.Wrap(true)).Children(func() {
			region := ui.Box().Key(itemPrimarySlot).Style(s.Basis(72), s.Grow(1), s.MinWidth(0))
			region.Children(func() {
				if p.Primary != nil {
					label := p.Primary.Label
					if label == "" {
						label = p.Label
					}
					if label == "" {
						label = p.Title
					}
					if label == "" {
						label = "Item"
					}
					if p.Primary.Kind == ItemPrimaryLink {
						primary = ui.Link("", p.Primary.URL).Key(itemTargetSlot)
					} else {
						primary = ui.ButtonBase().Key(itemTargetSlot)
					}
					primary.Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Transparent), s.TextColor(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Cursor(s.CursorPointer)).Label(label).Description(p.Description).Disabled(primaryDisabled).
						FocusRing(false).Invalid(p.invalid)
					if p.Primary.Handle != nil {
						primary.Ref(p.Primary.Handle)
					}
				}
				visual := ui.Row().Key(itemVisualSlot).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap), s.Align(s.Center))
				if p.Primary != nil {
					// The real native target occupies this region. Decorative
					// children must not replace it as a pointer/AX target.
					visual.IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false)
					visual.Style(s.When(func() bool { return primaryDisabled() && !p.disabled() }, s.Opacity(.5)))
				}
				visual.Children(func() {
					if p.Media != nil || p.Leading != nil {
						media = ui.Box().Key(itemMediaSlot).Style(s.NoShrink(true))
						media.Children(func() {
							if p.Media != nil {
								ItemMedia(*p.Media)
							} else {
								p.Leading()
							}
						})
					}
					ItemContent(func() {
						if p.Content != nil {
							p.Content()
						} else {
							if p.Title != "" {
								ItemTitle(p.Title)
							}
							if p.Description != "" {
								ItemDescription(p.Description)
							}
						}
					})
				})
			})
			if p.Actions != nil || p.Trailing != nil {
				ItemActions(func() {
					if p.Actions != nil {
						p.Actions()
					} else {
						p.Trailing()
					}
				})
			}
		})
		if p.Footer != nil {
			ItemFooter(p.Footer)
		}
		if media.Valid() && frame.hasDescription {
			media.Style(s.AlignSelf(s.Start), s.Y(2))
		}
	})
	if primary.Valid() {
		hover, press := ui.NewSignal(false), ui.NewSignal(false)
		primary.OnHover(hover.Set).OnPress(press.Set)
		root.Style(s.Dynamic(func() s.Attr {
			t := tokens()
			var attrs []s.Attr
			if !p.disabled() && !primaryDisabled() && (hover.Get() || press.Get()) {
				attrs = append(attrs, s.Background(t.Muted))
			}
			if !t.DisableFocusRings && primary.FocusVisible() {
				attrs = append(attrs, s.BorderColor(t.Ring), s.Shadow(s.BoxShadow{Spread: 3, Color: t.Ring.Alpha(.5)}))
			}
			return s.Of(attrs...)
		}))
		activate := func() {
			root.SetChanged()
			if p.Primary.OnActivate != nil {
				p.Primary.OnActivate()
			}
		}
		if p.Primary.Kind == ItemPrimaryLink && p.Primary.URL != "" {
			linkevent.Observe(primary, activate)
		} else {
			primary.OnClick(activate)
		}
	}
	return root
}

type ItemMediaVariant uint8

const (
	ItemMediaDefault ItemMediaVariant = iota
	ItemMediaIcon
	ItemMediaImage
)

type ItemMediaProps struct {
	Variant    ItemMediaVariant
	Image      ui.ImageSource
	Icon       *ui.SVG
	IconSize   float32
	Label      string
	Decorative bool
	// Custom content keeps its own native accessibility/input; Label names its
	// group. Simple images/icons use an image role. Decorative makes it inert.
	Content func()
}

// ItemMedia accepts already decoded images; loading/fetching belongs to the app.
func ItemMedia(p ItemMediaProps, size ...ItemSize) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	root := ui.Box().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Justify(s.Center))
	if p.Label != "" && !p.Decorative {
		role := ui.RoleImage
		if p.Content != nil {
			role = ui.RoleGroup
		}
		root.Role(role).Label(p.Label)
	} else if p.Decorative || p.Content == nil {
		root.IgnoreInput(true).AccessHidden(true)
	}
	if p.Variant == ItemMediaImage {
		style := itemStyleOf(t.Style).size(itemPartSize(itemScope(), size))
		root.Style(s.Width(style.imageSize), s.Height(style.imageSize), s.Radius(t.Radius*style.imageRadius), s.Overflow(s.Clip))
	}
	root.Children(func() {
		visual := ui.Box().Style(s.Align(s.Center), s.Justify(s.Center))
		if p.Variant == ItemMediaImage {
			visual.Style(s.Width(s.Fill), s.Height(s.Fill))
		}
		if p.Decorative || p.Content == nil {
			visual.IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false)
		}
		visual.Children(func() {
			if p.Content != nil {
				p.Content()
			} else if p.Image != nil && p.Variant == ItemMediaImage {
				w, h := ui.ImageSize(p.Image)
				if w > 0 && h > 0 && !math.IsNaN(float64(w)) && !math.IsNaN(float64(h)) && !math.IsInf(float64(w), 0) && !math.IsInf(float64(h), 0) {
					ui.Image(func() ui.ImageSource { return p.Image }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).AccessHidden(true)
				}
			} else if p.Icon != nil {
				diameter := p.IconSize
				if diameter <= 0 || math.IsNaN(float64(diameter)) || math.IsInf(float64(diameter), 0) {
					diameter = 16
				}
				ui.Icon(p.Icon).Style(s.Width(diameter), s.Height(diameter)).AccessHidden(true)
			}
		})
	})
	return root
}

func ItemContent(content func(), size ...ItemSize) ui.Element {
	style := itemStyleOf(ui.Untrack(theme.TokensOf).Style).size(itemPartSize(itemScope(), size))
	return ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(style.contentGap)).Children(func() {
		if content != nil {
			content()
		}
	})
}

func ItemTitle(title string) ui.Element {
	c := ui.Current()
	style := itemStyleOf(ui.Untrack(theme.TokensOf).Style)
	visible := title
	if style.titleUppercase {
		visible = cases.Upper(language.Make(c.Locale())).String(title)
	}
	return ui.Text(visible).Label(title).Style(s.FontSize(ui.Untrack(func() float32 { return theme.ControlFontSize(style.titleFont, 0) })), s.FontWeight(s.Weight(
		style.titleWeight)), s.LineHeight(style.titleLine), s.MaxLines(1))
}

func ItemDescription(description string, size ...ItemSize) ui.Element {
	c := ui.Current()
	t := ui.Untrack(theme.TokensOf)
	frame := itemScope()
	if frame != nil {
		frame.hasDescription = true
	}
	style := itemStyleOf(t.Style).size(itemPartSize(frame, size))
	element := ui.Text(description).Style(s.FontSize(ui.Untrack(func() float32 { return theme.ControlFontSize(style.descriptionFont, 0) })), s.LineHeight(style.descriptionLine), s.MaxLines(2), s.TextColor(t.MutedForeground))
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		element.Style(s.TextAlign(s.End)) // The pinned description uses physical text-left.
	}
	return element
}

func ItemActions(content func()) ui.Element {
	// Native fixed-size custom controls cannot be shrunk by a parent. Only
	// genuinely overflowing actions scroll; ordinary strips stay content-sized.
	return ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.NoShrink(true), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Gap(8), s.Align(s.Center)).Children(func() {
		if content != nil {
			content()
		}
	})
}

func ItemHeader(content func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		if content != nil {
			content()
		}
	})
}

func ItemFooter(content func()) ui.Element {
	return ItemHeader(content)
}

type ItemGroupProps struct {
	Items []ItemProps
	// ItemsSource follows the collection order. Each explicit key keeps its
	// mounted item and slot callbacks. Use item-level sources for live fields.
	ItemsSource func() []ItemProps
	Label       string
	Separators  bool
	// Gap explicitly overrides auto spacing derived from the smallest item.
	Gap *float32
}

type itemGroupKey struct {
	key   string
	index int
}

// ItemGroup uses native list/list-item semantics. Explicit unique item Keys keep
// local state, caret and focus stable when data is reordered.
func ItemGroup(p ItemGroupProps) ui.Element {
	items := p.ItemsSource
	if items == nil {
		items = func() []ItemProps { return p.Items }
	}
	gap := func() float32 {
		if p.Gap != nil && *p.Gap >= 0 && !math.IsNaN(float64(*p.Gap)) && !math.IsInf(float64(*p.Gap), 0) {
			return *p.Gap
		}
		gap := float32(16)
		for _, item := range items() {
			if item.Size == ItemSmall {
				gap = min(gap, 10)
			} else if item.Size == ItemExtraSmall {
				gap = 8
			}
		}
		return gap
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap)).Role(ui.RoleList).Label(p.Label)
	type entry struct {
		key          itemGroupKey
		item         ItemProps
		index, count int
	}
	rows := func() []entry {
		items := items()
		rows := make([]entry, 0, len(items))
		for index, item := range items {
			key := itemGroupKey{key: item.Key}
			if item.Key == "" {
				key.index = index
			}
			rows = append(rows, entry{key, item, index, len(items)})
		}
		return rows
	}
	root.Children(func() {
		ui.ForStore(rows, func(row entry) itemGroupKey { return row.key }, func(row *ui.Store[entry]) {
			if p.Separators {
				ui.Show(func() bool { return row.Get().index > 0 }, func() { ItemSeparator() })
			}
			p := row.Peek().item
			label := p.Label
			if label == "" {
				label = p.Title
			}
			e := Item(p).Role(ui.RoleListItem).Label(label)
			ui.Watch(func() [2]int {
				r := row.Get()
				return [2]int{r.index + 1, r.count}
			}, func(position, _ [2]int) { e.PositionInSet(position[0], position[1]) })
		})
	})
	return root
}

func ItemSeparator() ui.Element { return Separator(false).Style(s.Margin(8, 0, 8, 0)) }
