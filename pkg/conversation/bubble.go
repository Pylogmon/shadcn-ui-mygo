package conversation

import (
	"fmt"
	"math"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/linkevent"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type Alignment uint8

const (
	Start Alignment = iota
	End
)

type BubbleVariant uint8

const (
	Primary BubbleVariant = iota
	Secondary
	Muted
	Tinted
	Outline
	Destructive
	Ghost
)
const BubbleDefault = Primary

type Reaction struct {
	Key                string
	Label              string
	Count              int
	Selected, Disabled bool
	CountSource        func() int
	SelectedSource     func() bool
	DisabledSource     func() bool
	OnClick            func()
	OnSelectedChange   func(bool)
}
type BubbleTriggerKind uint8

const (
	BubbleButton BubbleTriggerKind = iota
	BubbleLink
)

// BubbleTrigger chooses a real native button or URL link for the content face.
// Put other interactive controls in a plain face rather than nesting buttons.
type BubbleTrigger struct {
	Kind           BubbleTriggerKind
	Label, URL     string
	Disabled       bool
	DisabledSource func() bool
	Handle         *ui.Element
	OnActivate     func()
	// TextOnly names the link from its styled text when Label is empty.
	// Other link faces use Label or the URL to name their native target.
	TextOnly bool
}
type BubbleProps struct {
	Key            string
	Variant        BubbleVariant
	Align          Alignment
	Disabled       bool
	DisabledSource func() bool
	// MaxWidth adds a DIP cap to the source's 80% (ghost 100%) maximum. Zero
	// leaves the source maximum; negative/nonfinite values expose Invalid.
	MaxWidth        float32
	Trigger         *BubbleTrigger
	Reactions       []Reaction
	ReactionsSource func() []Reaction
	// Expanded and Summary retain the caller-controlled convenience disclosure.
	Expanded *ui.Signal[bool]
	Summary  string
}
type BubbleContentProps struct {
	Variant        BubbleVariant
	Align          Alignment
	Disabled       bool
	DisabledSource func() bool
	Trigger        *BubbleTrigger
}
type BubbleSlots struct {
	// Content receives inherited face props. It can render one or more explicit
	// BubbleContent faces; leave nil for an empty compound shell.
	Content   func(BubbleContentProps)
	Reactions func()
}
type BubbleReactionSide uint8

const (
	BubbleReactionBottom BubbleReactionSide = iota
	BubbleReactionTop
)

type BubbleReactionAlign uint8

const (
	BubbleReactionEnd BubbleReactionAlign = iota
	BubbleReactionStart
)

type BubbleReactionsProps struct {
	Side  BubbleReactionSide
	Align BubbleReactionAlign
	Label string
	// Interactive removes the passive pill's padding, as :has(button) does.
	Interactive bool
}
type bubbleSlot uint8

const (
	bubbleFace bubbleSlot = iota
	bubbleReactions
	bubbleDisclosure
	bubbleLinkTarget
	bubbleLinkVisual
)

type bubbleIdentity struct{ key string }
type bubbleReactionIdentity struct {
	key        string
	occurrence int
}

var bubbleMessageAlignments sync.Map // map[*ui.Context]Alignment

func withBubbleMessageAlignment(align Alignment, content func()) {
	c := ui.Current()
	old, nested := bubbleMessageAlignments.Swap(c, align)
	defer func() {
		if nested {
			bubbleMessageAlignments.Store(c, old)
		} else {
			bubbleMessageAlignments.Delete(c)
		}
	}()
	if content != nil {
		content()
	}
}

func bubbleInheritedAlignment(align Alignment) Alignment {
	if parent, ok := bubbleMessageAlignments.Load(ui.Current()); ok && parent.(Alignment) == End {
		return End
	}
	return align
}

func BubbleGroup(content func()) ui.Element {
	return ui.Column().Style(s.MinWidth(0), s.Gap(8)).Children(content)
}

// Bubble preserves the original convenience API, wrapping its children in one
// content face. BubbleWith exposes the source's separate content/reaction slots.
func Bubble(p BubbleProps, content func()) ui.Element {
	return BubbleWith(p, BubbleSlots{Content: func(face BubbleContentProps) {
		BubbleContent(face, func() {
			if p.Expanded == nil {
				if content != nil {
					content()
				}
				return
			}
			ui.Show(p.Expanded, func() {
				if content != nil {
					content()
				}
			}, func() { ui.Text(p.Summary) })
			button := control.StyleButton(ui.ButtonBase(), "", control.ButtonProps{Variant: control.Link, Size: control.Small, Disabled: p.Disabled, DisabledSource: p.DisabledSource}).
				Key(bubbleDisclosure).Expanded(p.Expanded).OnClick(func() { p.Expanded.Update(func(v bool) bool { return !v }) })
			button.Children(func() {
				ui.Text(func() string {
					if p.Expanded.Get() {
						return "Show less"
					}
					return "Show more"
				})
			})
		})
	}})
}

func BubbleWith(p BubbleProps, slots BubbleSlots) ui.Element {
	align := bubbleInheritedAlignment(p.Align)
	root := ui.Column().Style(s.MinWidth(0), s.Gap(4), s.Align(s.Start), s.MaxWidth(s.Percent(80))).
		Disabled(func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }).DimDisabled(false)
	if p.Key != "" {
		root.Key(bubbleIdentity{p.Key})
	}
	if p.Variant == Ghost {
		root.Style(s.MaxWidth(s.Percent(100)))
	}
	if align == End {
		root.Style(s.AlignSelf(s.End))
	} else {
		root.Style(s.AlignSelf(s.Start))
	}
	cap := p.MaxWidth
	if math.IsNaN(float64(cap)) || math.IsInf(float64(cap), 0) || cap < 0 {
		root.Invalid(true)
		cap = 0
	}
	render := func() {
		if slots.Content != nil {
			slots.Content(BubbleContentProps{Variant: p.Variant, Align: align, Disabled: p.Disabled, DisabledSource: p.DisabledSource, Trigger: p.Trigger})
		}
		if slots.Reactions != nil {
			slots.Reactions()
			return
		}
		reactions := p.ReactionsSource
		if reactions == nil {
			reactions = func() []Reaction { return p.Reactions }
		}
		type row struct {
			key      bubbleReactionIdentity
			reaction Reaction
		}
		ui.Show(func() bool { return len(reactions()) > 0 }, func() {
			BubbleReactions(BubbleReactionsProps{Interactive: true}, func() {
				ui.ForStore(func() []row {
					items := reactions()
					rows := make([]row, 0, len(items))
					occurrences := make(map[string]int, len(items))
					for _, reaction := range items {
						key := reaction.Key
						if key == "" {
							key = reaction.Label
						}
						rows = append(rows, row{key: bubbleReactionIdentity{key, occurrences[key]}, reaction: reaction})
						occurrences[key]++
					}
					return rows
				}, func(v row) bubbleReactionIdentity { return v.key }, func(v *ui.Store[row]) {
					bubbleReaction(func() Reaction { return v.Get().reaction }).Key(v.Get().key)
				})
			})
		})
	}
	return root.Children(func() {
		if cap > 0 {
			ui.Column().Style(s.MinWidth(0), s.MaxWidth(cap), s.Gap(4)).Children(render)
		} else {
			render()
		}
	})
}

// BubbleContent is the clipped, styled face. Changed reports an activation;
// OnActivate and Handle refer to its real native target. Compound URL faces
// preserve native routing while their inert visuals can contain native boxes.
func BubbleContent(p BubbleContentProps, content func()) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	currentStyle := func() bubbleStyle { return bubbleStyleOf(tokens().Style) }
	initial := bubbleStyleOf(ui.Untrack(theme.TokensOf).Style)
	baseFont := ui.Untrack(func() float32 { return theme.ControlFontSize(initial.font, 0) })
	disabled := func() bool {
		return p.Disabled || p.DisabledSource != nil && p.DisabledSource() ||
			p.Trigger != nil && (p.Trigger.Disabled || p.Trigger.DisabledSource != nil && p.Trigger.DisabledSource())
	}
	var face, target ui.Element
	compoundLink := p.Trigger != nil && p.Trigger.Kind == BubbleLink
	if p.Trigger == nil {
		face = ui.Column()
	} else if compoundLink {
		face = ui.Column().Role(ui.RoleNone)

	} else {
		face = ui.ButtonBase()
		target = face
	}
	face.Style(s.Direction(s.Vertical), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Align(s.Stretch), s.TextAlign(s.Start), s.Gap(0), s.Dynamic(func() s.Attr {
		style, t := currentStyle(), tokens()
		return s.Of(s.Padding(style.y, style.x), s.Radius(t.Radius*style.radius), s.FontSize(baseFont*style.font/initial.font))
	}), s.BorderWidth(1), s.BorderColor(s.Transparent), s.LineHeight(1.625), s.Overflow(s.Clip)).Disabled(disabled).DimDisabled(false).FocusRing(false)
	if p.Align == End {
		face.Style(s.AlignSelf(s.End))
	} else {
		face.Style(s.AlignSelf(s.Start))
	}
	if p.Trigger != nil {
		if p.Trigger.Kind == BubbleButton {
			direction := ui.NewMemo(c.Direction)
			face.Style(s.When(func() bool { return direction.Get() == ui.RightToLeft }, s.TextAlign(s.End)))
		}
		label := p.Trigger.Label
		if compoundLink && !p.Trigger.TextOnly && label == "" {
			label = p.Trigger.URL
		}
		face.Label(label).Disabled(disabled).Style(s.Cursor(s.CursorPointer))
	}
	face.Children(func() {
		if !compoundLink {
			if content != nil {
				content()
			}
			return
		}
		// Native Link is a text node, so containers cannot be its children.
		// Keep the complete clickable face on an actual Link and construct the
		// source's non-interactive visuals in a separate native sibling.
		label := p.Trigger.Label
		if label == "" && !p.Trigger.TextOnly {
			label = p.Trigger.URL
		}
		target = ui.Link("", p.Trigger.URL).Key(bubbleLinkTarget).
			Style(s.Position(s.Absolute), s.Left(-1), s.Top(-1), s.Right(-1), s.Bottom(-1)).Disabled(disabled).DimDisabled(false).FocusRing(false)
		visual := ui.Column().Key(bubbleLinkVisual).Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Gap(0)).IgnoreInput(true).
			Disabled(true).DimDisabled(false).AccessHidden(true).Children(content)
		if label == "" {
			target.LabelledBy(visual)
		} else {
			target.Label(label).LabelledBy(face)
		}
	})
	if p.Trigger != nil && p.Trigger.Handle != nil {
		target.Ref(p.Trigger.Handle)
	}
	face.Style(s.Dynamic(func() s.Attr {
		bg, fg, border := bubbleColors(tokens(), p.Variant, false)
		if p.Variant != Muted && p.Variant != Outline && p.Variant != Ghost || p.Trigger != nil && p.Trigger.Kind == BubbleLink && p.Trigger.TextOnly {
			return s.Of(s.Background(bg), s.BorderColor(border), s.TextColor(fg))
		}
		return s.Of(s.Background(bg), s.BorderColor(border))
	}))
	if p.Variant == Ghost {
		face.Style(s.Padding(0), s.Radius(0))
	}
	if p.Trigger != nil {
		over := ui.NewSignal(false)
		target.OnHover(over.Set)
		face.Style(s.Dynamic(func() s.Attr {
			t := tokens()
			var attrs []s.Attr
			if over.Get() {
				bg, fg, border := bubbleColors(t, p.Variant, true)
				attrs = append(attrs, s.Background(bg), s.TextColor(fg), s.BorderColor(border))
			}
			if !t.DisableFocusRings && target.FocusVisible() {
				style := currentStyle()
				attrs = append(attrs, s.BorderColor(t.Ring), s.Shadow(s.BoxShadow{Spread: style.focusRing, Color: t.Ring.Alpha(style.focusAlpha)}))
			}
			return s.Of(attrs...)
		}))
		motion.ApplyTransition(face)
		activate := func() {
			if disabled() {
				return
			}
			face.SetChanged()
			if p.Trigger.OnActivate != nil {
				p.Trigger.OnActivate()
			}
		}
		if p.Trigger.Kind == BubbleLink && p.Trigger.URL != "" {
			linkevent.Observe(target, activate)
		} else {
			target.OnClick(activate)
		}
	}
	return face
}

// BubbleReactions overlaps the content without consuming layout space. The
// source align classes are physical left/right even inside an RTL bubble.
func BubbleReactions(p BubbleReactionsProps, content func()) ui.Element {
	tokens := theme.TokensReader()
	initial := bubbleStyleOf(ui.Untrack(theme.TokensOf).Style)
	font := ui.Untrack(func() float32 { return theme.ControlFontSize(initial.reactionFont, 0) })
	root := ui.Row().Style(s.Position(s.Absolute), s.ZIndex(10), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Gap(4),
		s.Dynamic(func() s.Attr {
			t := tokens()
			style := bubbleStyleOf(t.Style)
			radius := float32(999)
			if style.squareReaction {
				radius = 0
			}
			return s.Of(s.Padding(2, style.reactionX), s.Radius(radius), s.Background(t.Muted), s.TextColor(t.Foreground),
				s.FontSize(font*style.reactionFont/initial.reactionFont), s.LineHeight(style.reactionLine),
				s.Shadow(s.BoxShadow{Spread: style.reactionRing, Color: t.Card}))
		}))
	if p.Interactive {
		root.Style(s.Padding(0))
	}
	if p.Side == BubbleReactionTop {
		root.Style(s.Top(0), s.TranslatePercent(0, -75))
	} else {
		root.Style(s.Bottom(0), s.TranslatePercent(0, 75))
	}
	if p.Align == BubbleReactionStart {
		root.Style(s.Left(12))
	} else {
		root.Style(s.Right(12))
	}
	if p.Label != "" {
		if p.Interactive {
			root.Role(ui.RoleGroup)
		} else {
			root.Role(ui.RoleImage)
		}
		root.Label(p.Label)
	}
	return root.Children(content)
}

// BubbleReaction is a controlled native pressed button.
func BubbleReaction(r Reaction) ui.Element {
	button := bubbleReaction(func() Reaction { return r })
	if r.Key != "" {
		button.Key(bubbleReactionIdentity{r.Key, 0})
	}
	return button
}

func bubbleReaction(read func() Reaction) ui.Element {
	selected := func() bool {
		r := read()
		if r.SelectedSource != nil {
			return r.SelectedSource()
		}
		return r.Selected
	}
	label := func() string {
		r := read()
		count := r.Count
		if r.CountSource != nil {
			count = r.CountSource()
		}
		if count > 0 {
			return fmt.Sprintf("%s %d", r.Label, count)
		}
		return r.Label
	}
	variant := func() control.Variant {
		if selected() {
			return control.Secondary
		}
		return control.Outline
	}
	disabled := func() bool { r := read(); return r.Disabled || r.DisabledSource != nil && r.DisabledSource() }
	return control.Button("", control.ButtonProps{VariantSource: variant, Size: control.ExtraSmall, DisabledSource: disabled}).
		Label(label).Role(ui.RoleToggleButton).Checked(selected).
		Children(func() { ui.Text(label).Style(s.SingleLine(true)) }).OnClick(func() {
		r := read()
		if r.OnSelectedChange != nil {
			r.OnSelectedChange(!selected())
		}
		if r.OnClick != nil {
			r.OnClick()
		}
	})
}
