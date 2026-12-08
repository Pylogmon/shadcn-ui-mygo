package navigation

import (
	"errors"
	"net/url"
	"slices"
	"strconv"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/internal/linkevent"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type BreadcrumbItem struct {
	Key, Label, Description, URL string
	Icon                         *ui.SVG
	Disabled                     bool
	// Content replaces this crumb's non-interactive visual content.
	Content func()
}

type BreadcrumbProps struct {
	Label, EllipsisLabel string
	// MaxItems collapses middle ancestors, retaining the first and current
	// crumb. Values below three are raised to three when collapsing is needed.
	MaxItems                 int
	MaxItemsSource           func() int
	ItemsSource              func() []BreadcrumbItem
	Separator                func()
	OnSelect                 func(BreadcrumbItem)
	OnError                  func(error)
	Router                   *ui.Router
	MenuWidth, MenuMaxHeight float32
}

type breadcrumbKey struct {
	kind uint8
	id   string
}

// Breadcrumb builds a navigation trail of native links.
func Breadcrumb(items []BreadcrumbItem) ui.Element {
	root, _ := breadcrumb(nil, "", items, BreadcrumbProps{}, false)
	return root
}

func BreadcrumbWith(h *desktop.Host, key string, items []BreadcrumbItem, p BreadcrumbProps) (ui.Element, error) {
	if key == "" {
		return ui.Element{}, errors.New("navigation: BreadcrumbWith needs a stable key")
	}
	return breadcrumb(h, key, items, p, false)
}

func NativeBreadcrumbWith(key string, items []BreadcrumbItem, p BreadcrumbProps) (ui.Element, error) {
	if key == "" {
		return ui.Element{}, errors.New("navigation: NativeBreadcrumbWith needs a stable key")
	}
	return breadcrumb(nil, key, items, p, true)
}

type breadcrumbModel struct {
	items                  []BreadcrumbItem
	ids                    []string
	hiddenStart, hiddenEnd int
}

func breadcrumbItems(items []BreadcrumbItem, limit int) breadcrumbModel {
	model := breadcrumbModel{items: slices.Clone(items), ids: make([]string, len(items)), hiddenStart: -1, hiddenEnd: -1}
	occurrences := map[string]int{}
	for i, item := range items {
		id := "index:" + strconv.Itoa(i)
		if item.Key != "" {
			ordinal := occurrences[item.Key]
			occurrences[item.Key]++
			id = "key:" + strconv.Quote(item.Key) + ":" + strconv.Itoa(ordinal)
		}
		model.ids[i] = id
	}
	if limit > 0 && len(items) > max(3, limit) {
		model.hiddenStart = 1
		model.hiddenEnd = len(items) - (max(3, limit) - 2)
	}
	return model
}

func breadcrumb(h *desktop.Host, key string, items []BreadcrumbItem, p BreadcrumbProps, native bool) (ui.Element, error) {
	c := ui.Current()
	tokens := theme.TokensReader()
	style := func() routeStyle { return routeStyleOf(tokens().Style) }
	root := breadcrumbNav(p.Label)
	if key != "" {
		root.Key(breadcrumbKey{0, key})
	}
	model := ui.NewMemoFunc(func() breadcrumbModel {
		current, limit := items, p.MaxItems
		if p.ItemsSource != nil {
			current = p.ItemsSource()
		}
		if p.MaxItemsSource != nil {
			limit = p.MaxItemsSource()
		}
		return breadcrumbItems(current, limit)
	}, nil)
	activate := func(id string, route bool) {
		if !root.Valid() {
			return
		}
		current := model.Get()
		i := slices.Index(current.ids, id)
		if i < 0 || i == len(current.items)-1 || current.items[i].Disabled {
			return
		}
		item := current.items[i]
		if route && item.URL != "" {
			navigateURL(p.Router, c, item.URL)
		}
		if p.OnSelect != nil {
			p.OnSelect(item)
		}
		root.SetChanged()
	}
	menuItems := func() []overlay.MenuItem {
		current := model.Get()
		if current.hiddenStart < 0 {
			return nil
		}
		menu := make([]overlay.MenuItem, 0, current.hiddenEnd-current.hiddenStart)
		for n := current.hiddenStart; n < current.hiddenEnd; n++ {
			item := current.items[n]
			menu = append(menu, overlay.MenuItem{Key: current.ids[n], Label: item.Label, Disabled: item.Disabled, Icon: item.Icon})
		}
		return menu
	}
	const overflow = "overflow"
	visible := func() []string {
		current := model.Get()
		if current.hiddenStart < 0 {
			return current.ids
		}
		ids := make([]string, 0, 2+len(current.ids)-current.hiddenEnd)
		ids = append(ids, current.ids[:current.hiddenStart]...)
		ids = append(ids, overflow)
		return append(ids, current.ids[current.hiddenEnd:]...)
	}
	var resultErr error
	root.Children(func() {
		BreadcrumbList(func() {
			ui.For(visible, func(id string) string { return id }, func(id string) {
				ui.Show(func() bool { return len(model.Get().ids) > 0 && model.Get().ids[0] != id }, func() {
					BreadcrumbSeparator(p.Separator)
				})
				if id == overflow {
					label := p.EllipsisLabel
					if label == "" {
						label = "Show breadcrumb ancestors"
					}
					BreadcrumbListItem(func() {
						render := func(trigger ui.Element) {
							motion.ApplyTransition(trigger.Label(label).Style(mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
								mygostyle.Dynamic(func() mygostyle.Attr {
									size, t := style().crumbEllipsis, tokens()
									return mygostyle.Of(mygostyle.Width(size), mygostyle.Height(size), mygostyle.Radius(t.RadiusSM()),
										mygostyle.TextColor(t.MutedForeground), mygostyle.Hover(mygostyle.TextColor(t.Foreground)))
								}))).Children(func() { BreadcrumbEllipsis() })
						}
						if native {
							desktop.NativeMenu(overlay.MenuProps{ItemsSource: menuItems, OnChoose: func(id string) { activate(id, true) }}, render)
							return
						}
						trigger := ui.ButtonBase()
						render(trigger)
						choose := func(id string) { c.Post(func() { activate(id, true) }) }
						err := desktop.Menu(h, "breadcrumb-overflow:"+key, trigger, ui.NewSignal(false), &desktop.MenuState{},
							desktop.MenuProps{ItemsSource: menuItems, Label: label, Width: p.MenuWidth, MaxHeight: p.MenuMaxHeight,
								OnChoose: choose, OnError: p.OnError})
						if err != nil {
							resultErr = err
						}
					})
					return
				}
				read := func() BreadcrumbItem {
					current := model.Get()
					if index := slices.Index(current.ids, id); index >= 0 {
						return current.items[index]
					}
					return BreadcrumbItem{Disabled: true}
				}
				last := func() bool {
					current := model.Get()
					return len(current.ids) > 0 && current.ids[len(current.ids)-1] == id
				}
				BreadcrumbListItem(func() { breadcrumbItemControl(read, last, func() { activate(id, false) }) })
			})
		})
	})
	return root, resultErr
}

func breadcrumbItemControl(read func() BreadcrumbItem, current func() bool, activate func()) {
	tokens := theme.TokensReader()
	gap := func() float32 { return routeStyleOf(tokens().Style).crumbItemGap }
	label := func() string { return read().Label }
	description := func() string { return read().Description }
	disabled := func() bool { return current() || read().Disabled }
	region := motion.ApplyTransition(ui.Row().Role(ui.RoleNone).Style(mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center)))
	var target ui.Element
	region.Children(func() {
		type destination struct {
			url     string
			current bool
		}
		ui.DynamicOn(func() destination { return destination{read().URL, current()} }, func(next destination) {
			restore := target.Focused()
			switch {
			case next.current:
				target = ui.Box().Role(ui.RoleLink).Current(ui.CurrentPage)
			case next.url != "":
				target = ui.Link("", next.url)
				linkevent.Observe(target, activate)
			default:
				target = ui.ButtonBase().OnClick(activate)
			}
			target.Label(label).Description(description).Disabled(disabled).DimDisabled(false).FocusRing(false).
				Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Background(mygostyle.Transparent))
			if !next.current {
				target.Style(mygostyle.Cursor(mygostyle.CursorPointer))
			}
			target.Style(mygostyle.Dynamic(func() mygostyle.Attr {
				t := tokens()
				if t.DisableFocusRings {
					return mygostyle.Attr{}
				}
				return mygostyle.FocusVisible(mygostyle.Radius(t.RadiusSM()), mygostyle.Shadow(mygostyle.BoxShadow{Spread: 2, Color: t.Ring.Alpha(.5)}))
			}))
			if restore && !disabled() {
				target.Focus()
			}
		})
		ui.Row().Style(mygostyle.Gap(gap), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center)).
			IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true).Children(func() {
			ui.Dynamic(func() { breadcrumbVisual(read()) })
		})
	})
	region.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		t := tokens()
		if current() {
			return mygostyle.Of(mygostyle.TextColor(t.Foreground), mygostyle.FontWeight(400))
		}
		if disabled() {
			return mygostyle.Opacity(.5)
		}
		return mygostyle.Hover(mygostyle.TextColor(t.Foreground))
	}))
}

func breadcrumbVisual(item BreadcrumbItem) {
	if item.Content != nil {
		item.Content()
		return
	}
	if item.Icon != nil {
		ui.Icon(item.Icon).Style(mygostyle.Width(14), mygostyle.Height(14)).AccessHidden(true)
	}
	breadcrumbText(item.Label)
}

func breadcrumbText(label string) ui.Element {
	c := ui.Current()
	style := routeStyleOf(ui.Untrack(theme.TokensOf).Style)
	visible := label
	if style.crumbUppercase {
		visible = cases.Upper(language.Make(c.Locale())).String(label)
	}
	return style.crumbTypography(ui.Text(visible).Label(label).Style(mygostyle.MinWidth(0)))
}

func navigateURL(router *ui.Router, context *ui.Context, target string) {
	if target == "" {
		return
	}
	u, err := url.Parse(target)
	if err == nil && !u.IsAbs() && u.Host == "" && router != nil {
		router.Push(target)
		return
	}
	context.OpenURL(target)
}

// BreadcrumbNav and the compound helpers support custom native compositions.
// Content callbacks build in their actual container; empty content never leaves
// a pending Context.Key for a following sibling.
func BreadcrumbNav(label string, content func()) ui.Element {
	return breadcrumbNav(label).Children(func() {
		if content != nil {
			content()
		}
	})
}

func breadcrumbNav(label string) ui.Element {
	if label == "" {
		label = "Breadcrumb"
	}
	return ui.Row().Style(mygostyle.MinWidth(0), mygostyle.MaxWidth(mygostyle.Percent(100))).Role(ui.RoleNavigation).Label(label)
}

func BreadcrumbList(content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(theme.TokensOf)
	style := routeStyleOf(t.Style)
	size := c.Size()
	gap := func() float32 {
		if size.Get().Width < 640 {
			return style.crumbGap
		}
		return style.crumbWideGap
	}
	return style.crumbTypography(ui.Row().Style(mygostyle.MinWidth(0), mygostyle.MaxWidth(mygostyle.Percent(100)), mygostyle.Wrap(true), mygostyle.Gap(gap), mygostyle.Align(mygostyle.Center))).
		Style(mygostyle.TextColor(t.MutedForeground)).Role(ui.RoleList).Children(func() {
		if content != nil {
			content()
		}
	})
}

// BreadcrumbListItem wraps a link, a current page or a custom native control
// in the breadcrumb's list semantics.
func BreadcrumbListItem(content func()) ui.Element {
	style := routeStyleOf(ui.Untrack(theme.TokensOf).Style)
	item := ui.Row().Style(mygostyle.MinWidth(0), mygostyle.MaxWidth(mygostyle.Percent(100)), mygostyle.Gap(style.crumbItemGap), mygostyle.Align(mygostyle.Center)).Role(ui.RoleListItem)
	if content != nil {
		item.Children(func() { content() })
	}
	return item
}

// BreadcrumbLink returns the visual container; an optional Handle binds its
// actual native Link. MyGo's text Link always underlines on hover, so keeping
// its empty target separate preserves shadcn's color-only hover appearance.
func BreadcrumbLink(label, url string, handle ...*ui.Element) ui.Element {
	tokens := theme.TokensReader()
	t := ui.Untrack(tokens)
	root := motion.ApplyTransition(ui.Row().Style(mygostyle.MinWidth(0), mygostyle.TextColor(t.MutedForeground)).Role(ui.RoleNone))
	var target ui.Element
	root.Children(func() {
		target = ui.Link("", url).Label(label).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).FocusRing(false)
		if len(handle) > 0 && handle[0] != nil {
			target.Ref(handle[0])
		}
		breadcrumbText(label).IgnoreInput(true).AccessHidden(true)
	})
	root.Style(mygostyle.Hover(mygostyle.TextColor(t.Foreground)),
		mygostyle.When(func() bool { return !tokens().DisableFocusRings && target.FocusVisible() }, mygostyle.Radius(t.RadiusSM()), mygostyle.Shadow(mygostyle.BoxShadow{Spread: 2, Color: t.Ring.Alpha(.5)})))
	linkevent.Observe(target, func() { root.SetChanged() })
	return root
}

func BreadcrumbPage(label string) ui.Element {
	return breadcrumbText(label).Style(mygostyle.FontWeight(400), mygostyle.TextColor(ui.Untrack(theme.TokensOf).Foreground)).
		Role(ui.RoleLink).Current(ui.CurrentPage).Disabled(true).DimDisabled(false)
}

func BreadcrumbSeparator(content ...func()) ui.Element {
	c := ui.Current()
	return ui.Box().Style(mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false).Children(func() {
		if len(content) > 0 && content[0] != nil {
			content[0]()
			return
		}
		indicator.ChevronDown().Style(mygostyle.Width(14), mygostyle.Height(14), mygostyle.FontSize(14), mygostyle.Rotate(func() float32 {
			if c.Direction() == ui.RightToLeft {
				return 90
			}
			return -90
		}))
	})
}

func BreadcrumbEllipsis() ui.Element {
	style := routeStyleOf(ui.Untrack(theme.TokensOf).Style)
	return ui.Box().Style(mygostyle.Width(style.crumbEllipsis), mygostyle.Height(style.crumbEllipsis), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false).Children(func() {
		ui.Icon(outlined.MoreHoriz()).Style(mygostyle.Width(style.crumbDots), mygostyle.Height(style.crumbDots))
	})
}
