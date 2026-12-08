package conversation

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/linkevent"
	"github.com/pylogmon/shadcn-ui-mygo/internal/shimmer"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"sync"
)

type MarkerVariant uint8

const (
	Inline MarkerVariant = iota
	Bordered
	Separator
)

const (
	MarkerDefault   = Inline
	MarkerBorder    = Bordered
	MarkerSeparator = Separator
)

type MarkerTriggerKind uint8

const (
	MarkerButton MarkerTriggerKind = iota
	MarkerAnchor
)

type MarkerTrigger struct {
	Kind MarkerTriggerKind
	// Label names an anchor with arbitrary native visual content. MarkerText
	// supplies a natural name; a fluent Label on the returned root overrides it.
	// Native Link accepts text children only, so compound visuals occupy a
	// separate inert row. Interactive content belongs in a static Marker.
	Label, URL string
	Disabled   bool
	Handle     *ui.Element
	OnActivate func()
}

type MarkerProps struct {
	Variant                 MarkerVariant
	Icon                    *ui.SVG
	Busy                    bool
	Key, Label              string
	TextSource, LabelSource func() string
	Status, Disabled        bool
	DisabledSource          func() bool
	Trigger                 *MarkerTrigger
	// Shimmer affects the convenience API's text only. Compound compositions
	// opt in through MarkerText; a spinner belongs in a decorative icon slot.
	Shimmer       bool
	ShimmerSource func() bool
}

type MarkerIconProps struct{ Content func() }
type MarkerTextProps struct {
	Shimmer       bool
	ShimmerSource func() bool
	TextSource    func() string
	// Color supplies a custom currentColor to the glyph-only shimmer. Plain
	// text otherwise inherits native parent color and font normally.
	Color       *mygostyle.Color
	MeasureFont *ui.Font
}

var markerScopes sync.Map // map[*ui.Context]*markerScope
type markerScope struct {
	active    bool
	uppercase func() bool
	variant   MarkerVariant
	base      func() mygostyle.Color
	text      string
}
type markerIdentity string
type markerPart uint8

const (
	markerBefore markerPart = iota
	markerIcon
	markerContent
	markerAfter
	markerTarget
	markerVisual
)

func markerInherited() markerScope {
	if scope, ok := markerScopes.Load(ui.Current()); ok {
		return *scope.(*markerScope)
	}
	return markerScope{}
}
func withMarkerScope(value markerScope, content func()) string {
	c := ui.Current()
	old, nested := markerScopes.Swap(c, &value)
	defer func() {
		if nested {
			markerScopes.Store(c, old)
		} else {
			markerScopes.Delete(c)
		}
	}()
	if content != nil {
		content()
	}
	return value.text
}

// Marker preserves the text/icon convenience entry point. Static markers are
// not live regions: explicitly choose Status or Busy for advisory updates.
func Marker(text string, p MarkerProps) ui.Element {
	if p.Label == "" && p.LabelSource == nil && (p.Trigger == nil || p.Trigger.Label == "") {
		p.Label = text
		p.LabelSource = p.TextSource
	}
	return MarkerWith(p, func() {
		if p.Icon != nil {
			MarkerIcon(p.Icon)
		}
		MarkerContent(func() {
			MarkerText(text, MarkerTextProps{Shimmer: p.Shimmer, ShimmerSource: p.ShimmerSource, TextSource: p.TextSource})
		})
	})
}

// MarkerWith builds the source's direct icon/content/control slots. A Trigger
// chooses an actual native button or URL link. Without one it adds no input.
// The returned visual root reports Changed for an activation. Trigger.Handle
// binds the actual native focus target; Label also names that target.
func MarkerWith(p MarkerProps, content func()) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	look := func() markerStyle { return markerStyleOf(tokens().Style) }
	fontScale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) })
	disabled := func() bool {
		return p.Disabled || p.DisabledSource != nil && p.DisabledSource() || p.Trigger != nil && p.Trigger.Disabled
	}
	var root, target ui.Element
	anchor := p.Trigger != nil && p.Trigger.Kind == MarkerAnchor
	if p.Trigger == nil || anchor {
		root = ui.Row()
	} else {
		root = ui.ButtonBase()
		target = root
	}
	root.Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Width(mygostyle.Fill), mygostyle.MinHeight(16),
		mygostyle.Gap(8), mygostyle.Align(mygostyle.Center), mygostyle.Dynamic(func() mygostyle.Attr {
			l, t := look(), tokens()
			font := fontScale * l.font
			align := mygostyle.Start
			if c.Direction() == ui.RightToLeft {
				align = mygostyle.End
			}
			attrs := mygostyle.Of(mygostyle.FontSize(font), mygostyle.LineHeight(l.line), mygostyle.LetterSpacing(font*l.tracking),
				mygostyle.TextColor(t.MutedForeground), mygostyle.TextAlign(align))
			if p.Trigger != nil && !disabled() {
				return mygostyle.Of(attrs, mygostyle.Hover(mygostyle.TextColor(t.Foreground)))
			}
			return attrs
		})).Disabled(disabled).DimDisabled(false).Busy(p.Busy)
	if p.Key != "" {
		root.Key(markerIdentity(p.Key))
	}
	label := p.Label
	base := func() mygostyle.Color { return tokens().MutedForeground }
	if p.Trigger != nil {
		root.Style(mygostyle.Cursor(mygostyle.CursorPointer))
		if label == "" {
			label = p.Trigger.Label
		}
		if anchor {
			root.Style(mygostyle.Underline(true), mygostyle.UnderlineOffset(3))
		}
	}
	if p.Status || p.Busy {
		root.Role(ui.RoleStatus)
	}
	if p.LabelSource != nil {
		root.Label(p.LabelSource)
	} else if label != "" {
		root.Label(label)
	}
	if p.Variant == Bordered {
		root.Style(mygostyle.BorderColor(func() mygostyle.Color { return tokens().Border }), mygostyle.Padding(0, 0, 8, 0), mygostyle.BorderWidth(0, 0, 1, 0))
	}
	buildContent := func() {
		if p.Variant == Separator {
			ui.Box().Key(markerBefore).Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Height(1), mygostyle.Background(func() mygostyle.Color { return tokens().Border }), mygostyle.Margin(0, 4, 0, 0)).AccessHidden(true).IgnoreInput(true)
		}
		natural := withMarkerScope(markerScope{active: true, variant: p.Variant, base: base, uppercase: func() bool { return look().tracking > 0 }}, content)
		if anchor && label == "" && p.LabelSource == nil {
			label = natural
			if label == "" {
				label = p.Trigger.URL
			}
			root.Label(label)
		}
		if p.Variant == Separator {
			ui.Box().Key(markerAfter).Style(mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0), mygostyle.Height(1), mygostyle.Background(func() mygostyle.Color { return tokens().Border }), mygostyle.Margin(0, 0, 0, 4)).AccessHidden(true).IgnoreInput(true)
		}
	}
	root.Children(func() {
		if !anchor {
			buildContent()
			return
		}
		// Keep URL/router navigation, Enter-only activation, focus and disabled
		// handling on an actual native Link. Its text-only child restriction
		// requires a separate decorative visual row for icon/control slots.
		root.Role(ui.RoleNone)
		target = ui.Link("", p.Trigger.URL).Key(markerTarget).Label(label).LabelledBy(root).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Disabled(disabled).DimDisabled(false)
		ui.Row().Key(markerVisual).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true).Children(buildContent)
	})
	if p.Trigger != nil && target.Valid() {
		if p.Trigger.Handle != nil {
			target.Ref(p.Trigger.Handle)
		}
		activate := func() {
			root.SetChanged()
			if p.Trigger.OnActivate != nil {
				p.Trigger.OnActivate()
			}
		}
		if anchor && p.Trigger.URL != "" {
			linkevent.Observe(target, activate)
		} else {
			target.OnClick(activate)
		}
	}
	return root
}

func MarkerIcon(icon *ui.SVG, props ...MarkerIconProps) ui.Element {
	p := MarkerIconProps{}
	if len(props) > 0 {
		p = props[0]
	}
	tokens := theme.TokensReader()
	size := func() float32 { return markerStyleOf(tokens().Style).icon }
	return ui.Box().Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).AccessHidden(true).IgnoreInput(true).Children(func() {
		if raw, ok := markerScopes.Load(ui.Current()); ok {
			scope := raw.(*markerScope)
			previous := scope.text
			defer func() { scope.text = previous }()
		}
		if p.Content != nil {
			p.Content()
		} else if icon != nil {
			ui.Icon(icon).Style(mygostyle.Width(size), mygostyle.Height(size)).AccessHidden(true).IgnoreInput(true)
		}
	})
}

func MarkerContent(content func()) ui.Element {
	root := ui.Column().Style(mygostyle.MinWidth(0), mygostyle.Shrink(1))
	if markerInherited().variant == Separator {
		root.Style(mygostyle.NoShrink(true), mygostyle.TextAlign(mygostyle.Center))
	}
	return root.Children(func() {
		if content != nil {
			content()
		}
	})
}

func MarkerText(text string, props ...MarkerTextProps) ui.Element {
	c := ui.Current()
	scope := markerInherited()
	p := MarkerTextProps{}
	if len(props) > 0 {
		p = props[0]
	}
	read := p.TextSource
	if read == nil {
		read = func() string { return text }
	}
	markerCollectText(ui.Untrack(read))
	display := func() string {
		return markerDisplayText(c, read(), scope.uppercase != nil && scope.uppercase())
	}
	tokens := theme.TokensReader()
	base := func() mygostyle.Color {
		if p.Color != nil {
			return *p.Color
		}
		if scope.active {
			return scope.base()
		}
		return tokens().MutedForeground
	}
	var root ui.Element
	if !p.Shimmer && p.ShimmerSource == nil {
		root = ui.Text(display)
		if p.Color != nil {
			root.Style(mygostyle.TextColor(base))
		}
	} else {
		measure := p.MeasureFont
		if measure == nil {
			look := markerStyleOf(ui.Untrack(theme.TokensOf).Style)
			fontSize := ui.Untrack(func() float32 { return theme.ControlFontSize(look.font, 0) })
			measure = &ui.Font{Family: ui.Untrack(c.Theme).Font, Size: fontSize, Weight: 400}
		}
		active := func() bool { return read() != "" && (p.Shimmer || p.ShimmerSource != nil && p.ShimmerSource()) }
		root = shimmer.Text(display, shimmer.Props{ActiveWhen: active, BaseSource: base, MeasureFont: measure})
	}
	return root.Label(read).Style(mygostyle.MinWidth(0),
		mygostyle.When(func() bool { return read() == "" }, mygostyle.Width(0), mygostyle.Height(0)))
}

// MarkerLink keeps native URL/router/keyboard semantics. The source's links
// stay underlined, with a three-DIP offset, including before hover.
func MarkerLink(text, url string) ui.Element {
	markerCollectText(text)
	scope := markerInherited()
	c, tokens := ui.Current(), theme.TokensReader()
	base := func() mygostyle.Color {
		if scope.active {
			return scope.base()
		}
		return tokens().MutedForeground
	}
	display := func() string { return markerDisplayText(c, text, scope.uppercase != nil && scope.uppercase()) }
	link := ui.Link(display, url).Label(text).Style(mygostyle.TextColor(base), mygostyle.Underline(true), mygostyle.UnderlineOffset(3))
	link.Style(mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Hover(mygostyle.TextColor(tokens().Foreground)) }))
	return link
}

func markerCollectText(text string) {
	if raw, ok := markerScopes.Load(ui.Current()); ok && text != "" {
		scope := raw.(*markerScope)
		if scope.text != "" {
			scope.text += " "
		}
		scope.text += text
	}
}
