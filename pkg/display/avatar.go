package display

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type AvatarSize uint8

const (
	AvatarDefault AvatarSize = iota // 32 DIPs
	AvatarSmall                     // 24 DIPs
	AvatarLarge                     // 40 DIPs
)

type AvatarImageStatus string

const (
	AvatarImageIdle    AvatarImageStatus = "idle"
	AvatarImageLoading AvatarImageStatus = "loading"
	AvatarImageLoaded  AvatarImageStatus = "loaded"
	AvatarImageError   AvatarImageStatus = "error"
)

type AvatarProps struct {
	Key             string
	Image           ui.ImageSource
	Fallback, Label string
	// Size explicitly sets the diameter in DIPs; Scale supplies upstream sizes.
	Size  float32
	Scale AvatarSize
	// Image is already decoded by MyGo. Loading/Error describe an app-owned
	// asynchronous load; publish its result on the UI thread with Window.Update.
	Loading bool
	Error   error
	// FallbackDelay starts at mount and passes once, like Avatar.Fallback.delay.
	// A later image change does not restart an already completed delay.
	FallbackDelay         time.Duration
	OnLoadingStatusChange func(AvatarImageStatus)
	FallbackContent       func()
	Badge                 *AvatarBadgeProps
	Decorative            bool
}

func avatarDiameter(size float32, scale AvatarSize) float32 {
	if validAvatarDiameter(size) {
		return size
	}
	switch scale {
	case AvatarSmall:
		return 24
	case AvatarLarge:
		return 40
	default:
		return 32
	}
}

func validAvatarDiameter(size float32) bool {
	return size > 0 && !math.IsNaN(float64(size)) && !math.IsInf(float64(size), 0)
}

func avatarStatus(p AvatarProps) AvatarImageStatus {
	if p.Error != nil {
		return AvatarImageError
	}
	if p.Loading {
		return AvatarImageLoading
	}
	if p.Image == nil {
		return AvatarImageIdle
	}
	w, h := ui.ImageSize(p.Image)
	if w <= 0 || h <= 0 || math.IsNaN(float64(w)) || math.IsNaN(float64(h)) || math.IsInf(float64(w), 0) || math.IsInf(float64(h), 0) {
		return AvatarImageError
	}
	return AvatarImageLoaded
}

// Avatar shows a decoded image or a delayed fallback. It performs no network
// I/O; loading belongs to the application's native resource lifecycle.
func Avatar(p AvatarProps) ui.Element { return avatar(func() AvatarProps { return p }, false) }

// AvatarFrom binds image status, size and fallback content without replacing the
// native avatar or restarting its fallback delay.
func AvatarFrom(read func() AvatarProps) ui.Element { return avatar(read, false) }

func avatar(read func() AvatarProps, grouped bool) ui.Element {
	c := ui.Current()
	initial, tokens := ui.Untrack(theme.TokensOf), theme.TokensSource()
	if tokens == nil {
		tokens = func() *theme.Tokens { return initial }
	}
	p := ui.Untrack(read)
	size := func() float32 { current := read(); return avatarDiameter(current.Size, current.Scale) }
	diameter := func() style.Length { return style.Offset(size()) }
	root := ui.Box().Style(style.Width(diameter), style.Height(diameter), style.NoShrink(true), style.Radius(func() float32 { return size() / 2 })).
		Role(ui.RoleImage).Label(func() string {
		current := read()
		if current.Label != "" {
			return current.Label
		}
		return current.Fallback
	}).AccessHidden(func() bool { return read().Decorative }).Description(func() string {
		if badge := read().Badge; badge != nil {
			return badge.Label
		}
		return ""
	})
	if grouped {
		root.Style(style.Dynamic(func() style.Attr { return style.Shadow(style.BoxShadow{Spread: 2, Color: tokens().Background}) }))
	}
	if p.Key != "" {
		root.Key(p.Key)
	}
	status := ui.NewMemo(func() AvatarImageStatus { return avatarStatus(read()) })
	ui.Watch(status.Get, func(value, _ AvatarImageStatus) {
		if report := read().OnLoadingStatusChange; report != nil {
			report(value)
		}
	})
	fallback := ui.NewSignal(p.FallbackDelay <= 0)
	if !fallback.Peek() {
		ui.OnCleanup(c.After(p.FallbackDelay, func() { fallback.Set(true) }))
	}
	showFallback := func() bool { return status.Get() != AvatarImageLoaded && fallback.Get() }
	fontScale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) })
	root.Children(func() {
		face := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(func() float32 { return size() / 2 }),
			style.Overflow(style.Clip), style.Align(style.Center), style.Justify(style.Center)).AccessHidden(true)
		face.Style(style.Dynamic(func() style.Attr {
			if !showFallback() {
				return style.Of()
			}
			current, t := read(), tokens()
			font, line := float32(14), float32(20.0/14)
			if current.Scale == AvatarSmall {
				font, line = 12, 16.0/12
			}
			if validAvatarDiameter(current.Size) {
				font = size() * .35
			}
			return style.Of(style.Background(t.Muted), style.TextColor(t.MutedForeground), style.FontSize(font*fontScale), style.LineHeight(line))
		}))
		face.Children(func() {
			ui.Show(func() bool { return status.Get() == AvatarImageLoaded }, func() {
				ui.Image(func() ui.ImageSource { return read().Image }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill)).AccessHidden(true)
			})
			ui.Show(showFallback, func() {
				ui.Dynamic(func() {
					current := read()
					if current.FallbackContent != nil {
						current.FallbackContent()
					} else {
						ui.Text(current.Fallback).Style(style.SingleLine(true)).AccessHidden(true)
					}
				})
			})
		})
		type edge struct {
			Border style.Color
			Dark   bool
		}
		ui.DynamicOn(func() edge { t := tokens(); return edge{t.Border, t.Dark} }, func(p edge) { avatarEdge(p.Border, p.Dark) })
		type badgeView struct {
			props *AvatarBadgeProps
			size  float32
		}
		ui.DynamicOn(func() badgeView { return badgeView{read().Badge, size()} }, func(view badgeView) {
			if view.props == nil {
				return
			}
			badge := *view.props
			if !validAvatarDiameter(badge.Size) {
				badge.Size = 10
				if view.size <= 24 {
					badge.Size = 8
				} else if view.size >= 40 {
					badge.Size = 12
				}
			}
			avatarBadge(badge, view.size > 24).Style(style.Position(style.Absolute), style.InsetEnd(0), style.Bottom(0)).AccessHidden(true)
		})
	})
	return root
}

type AvatarBadgeProps struct {
	Label   string
	Icon    *ui.SVG
	Size    float32
	Color   *style.Color // nil uses Primary
	Content func()
}

// AvatarBadge is a non-interactive status mark. AvatarProps.Badge positions it
// on the image and includes its label in the avatar's accessible description.
func AvatarBadge(p AvatarBadgeProps) ui.Element { return avatarBadge(p, true) }

func avatarBadge(p AvatarBadgeProps, showIcon bool) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	size := p.Size
	if !validAvatarDiameter(size) {
		size = 10
	}
	background, foreground := t.Primary, t.PrimaryForeground
	if p.Color != nil {
		background = *p.Color
		surface := ui.Untrack(func() style.Color { return theme.ResolveSurface(p.Color) })
		foreground = theme.EnsureContrast(foreground, surface, 3)
	}
	return ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true), style.Radius(size/2), style.Background(background), style.TextColor(foreground), style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 2, Color: t.Background}), style.Align(style.Center), style.Justify(style.Center)).Role(ui.RoleImage).Label(p.Label).Children(func() {
		if !showIcon {
			return
		}
		if p.Content != nil {
			p.Content()
		} else if p.Icon != nil {
			ui.Icon(p.Icon).Style(style.Width(8), style.Height(8)).AccessHidden(true)
		}
	})
}

type AvatarGroupProps struct {
	Items []AvatarProps
	Label string
	// Max limits visible avatars; Total includes members not in Items.
	// Zero Max shows all supplied items; zero Total uses len(Items).
	Max, Total int
	Scale      AvatarSize
	Size       float32
	// Overlap defaults to 8 DIPs, as the upstream -space-x-2 group.
	Overlap      float32
	CountLabel   func(int) string
	CountIcon    *ui.SVG // replaces the number when CountContent is nil
	CountContent func(int)
}

type avatarGroupCountKey struct{}

// AvatarGroup overlaps keyed avatars and optionally adds a remaining-count
// member. Give each AvatarProps.Key a stable value when reordering a group.
func AvatarGroup(p AvatarGroupProps) ui.Element {
	return AvatarGroupFrom(func() AvatarGroupProps { return p })
}

// AvatarGroupFrom reorders existing native members by their keys and updates the
// remaining-count member as its inventory and visible limit change.
func AvatarGroupFrom(read func() AvatarGroupProps) ui.Element {
	type memberKey struct {
		key   string
		index int
	}
	type member struct {
		key   memberKey
		props AvatarProps
	}
	visible := func(p AvatarGroupProps) int {
		if p.Max > 0 {
			return min(len(p.Items), p.Max)
		}
		return len(p.Items)
	}
	members := func() []member {
		p := read()
		items := make([]member, 0, visible(p))
		for i, item := range p.Items[:visible(p)] {
			if p.Scale != AvatarDefault {
				item.Scale = p.Scale
			}
			if validAvatarDiameter(p.Size) {
				item.Size = p.Size
			}
			key := memberKey{key: item.Key}
			if key.key == "" {
				key.index = i
			}
			items = append(items, member{key, item})
		}
		return items
	}
	gap := func() float32 {
		if overlap := read().Overlap; validAvatarDiameter(overlap) {
			return -overlap
		}
		return -8
	}
	root := ui.Row().Style(style.Align(style.Center), style.Gap(gap)).Role(ui.RoleGroup).Label(func() string { return read().Label })
	return root.Children(func() {
		ui.ForStore(members, func(m member) memberKey { return m.key }, func(row *ui.Store[member]) {
			avatar(func() AvatarProps { return row.Get().props }, true).Key(row.Peek().key)
		})
		ui.Dynamic(func() {
			p := read()
			n := visible(p)
			more := max(len(p.Items), p.Total) - n
			if more <= 0 {
				return
			}
			label := fmt.Sprintf("%d more people", more)
			if p.CountLabel != nil {
				label = p.CountLabel(more)
			}
			scale, size := avatarGroupCountSize(p, n)
			AvatarGroupCount(more, AvatarGroupCountProps{Label: label, Scale: scale, Size: size, Icon: p.CountIcon, Content: p.CountContent})
		})
	})
}

func avatarGroupCountSize(p AvatarGroupProps, visible int) (AvatarSize, float32) {
	if validAvatarDiameter(p.Size) || p.Scale != AvatarDefault || visible == 0 {
		return p.Scale, p.Size
	}
	scale := AvatarDefault
	for _, member := range p.Items[:visible] {
		// The source's small descendant rule follows the large rule.
		if member.Scale == AvatarSmall {
			return AvatarSmall, 0
		}
		if member.Scale == AvatarLarge {
			scale = AvatarLarge
		}
	}
	if scale != AvatarDefault {
		return scale, 0
	}
	return scale, p.Items[0].Size
}

type AvatarGroupCountProps struct {
	Label   string
	Size    float32
	Scale   AvatarSize
	Icon    *ui.SVG // replaces the number when Content is nil
	Content func(int)
}

func AvatarGroupCount(count int, p AvatarGroupCountProps) ui.Element {
	t := theme.TokensOf()
	size := avatarDiameter(p.Size, p.Scale)
	font, line := avatarCountFont(t.Style)
	label := p.Label
	if label == "" {
		label = fmt.Sprintf("%d more people", max(0, count))
	}
	return ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true), style.Radius(size/2), style.Background(t.Muted), style.TextColor(t.MutedForeground), style.FontSize(theme.ControlFontSize(font, 0)), style.LineHeight(line), style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 2, Color: t.Background}), style.Align(style.Center), style.Justify(style.Center)).Role(ui.RoleImage).Label(label).Children(func() {
		if p.Content != nil {
			p.Content(count)
		} else if p.Icon != nil {
			iconSize := avatarCountIconSize(size)
			ui.Icon(p.Icon).Style(style.Width(iconSize), style.Height(iconSize)).AccessHidden(true)
		} else {
			ui.Textf("+%d", max(0, count)).AccessHidden(true)
		}
	})
}
