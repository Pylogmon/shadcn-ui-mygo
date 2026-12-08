package conversation

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"sync"
)

type MessageProps struct {
	Sender                 string
	Align                  Alignment
	Avatar, Header, Footer func()
	Key, Label             string
	// Ghost declares that this message contains a ghost face: the source's
	// descendant selector removes header/footer horizontal padding. MyGo has
	// no public descendant data-slot query.
	Ghost bool
	// HasFooter declares a footer in a custom Children composition. The
	// standard Footer slot is detected directly, even when its callback is empty.
	HasFooter bool
}

type MessageSlots struct {
	Avatar, Header, Content, Footer func()
	// Children replaces the standard avatar/content assembly. Compose the
	// exported native slot helpers in source order; they add no fake controls.
	Children func()
}

type messagePart uint8

const (
	messageAvatar messagePart = iota
	messageContent
	messageHeader
	messageBody
	messageFooter
)

type messageIdentity string
type messageScope struct {
	active, inContent, ghost, footer bool
	align                            Alignment
}

var messageScopes sync.Map // map[*ui.Context]messageScope

func messageInherited() messageScope {
	if scope, ok := messageScopes.Load(ui.Current()); ok {
		return scope.(messageScope)
	}
	return messageScope{}
}

func withMessageScope(value messageScope, content func()) {
	c := ui.Current()
	old, nested := messageScopes.Swap(c, value)
	defer func() {
		if nested {
			messageScopes.Store(c, old)
		} else {
			messageScopes.Delete(c)
		}
	}()
	if content != nil {
		content()
	}
}

func MessageGroup(content func()) ui.Element {
	style := messageStyleOf(theme.TokensOf().Style)
	return ui.Column().Style(mygostyle.MinWidth(0), mygostyle.Gap(style.groupGap)).Children(func() {
		if content != nil {
			content()
		}
	})
}

// Message owns the row and metadata; compose Bubble inside content for a face.
func Message(p MessageProps, content func()) ui.Element {
	return MessageWith(p, MessageSlots{Content: func() {
		if content != nil {
			content()
		}
	}})
}

// MessageWith composes all source slots. The end variant reverses only native
// layout, preserving source/Tab order. Applications own the controls, actions,
// image loading and transport inside each slot.
func MessageWith(p MessageProps, slots MessageSlots) ui.Element {
	if slots.Avatar == nil && p.Avatar != nil {
		slots.Avatar = func() { p.Avatar() }
	}
	if slots.Header == nil {
		if p.Header != nil {
			slots.Header = func() { p.Header() }
		} else if p.Sender != "" {
			slots.Header = func() { MessageMetadataText(p.Sender) }
		}
	}
	if slots.Footer == nil && p.Footer != nil {
		slots.Footer = func() { p.Footer() }
	}
	label := p.Label
	if label == "" {
		label = p.Sender
	}
	style := messageStyleOf(ui.Untrack(theme.TokensOf).Style)
	root := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(style.rowGap), mygostyle.Align(mygostyle.Stretch), mygostyle.FontSize(ui.Untrack(func() float32 { return theme.ControlFontSize(style.font, 0) })), mygostyle.LineHeight(style.line)).Role(ui.RoleArticle).Label(label)
	if p.Key != "" {
		root.Key(messageIdentity(p.Key))
	}
	if p.Align == End {
		root.Style(mygostyle.Reverse(true))
	}
	scope := messageScope{active: true, align: p.Align, ghost: p.Ghost, footer: p.HasFooter || slots.Children == nil && slots.Footer != nil}
	return root.Children(func() {
		withMessageScope(scope, func() {
			withBubbleMessageAlignment(p.Align, func() {
				if slots.Children != nil {
					slots.Children()
					return
				}
				if slots.Avatar != nil {
					MessageAvatar(slots.Avatar)
				}
				MessageContent(func() {
					if slots.Header != nil {
						MessageHeader(slots.Header)
					}
					// The scoped context keeps an optional header from borrowing
					// the identity of native controls built through the body context.
					if slots.Content != nil {
						ui.Column().Key(messageBody).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(slots.Content)
					}
					if slots.Footer != nil {
						MessageFooter(slots.Footer)
					}
				})
			})
		})
	})
}

// MessageSlot applies the source's end-aligned direct data-slot child rule to
// another native component (for example Attachment), without adding a wrapper.
// Bubble and the message header/footer already inherit this automatically.
// Raw text is deliberately left in normal content flow.
func MessageSlot(element ui.Element) ui.Element {
	scope := messageInherited()
	if scope.active && scope.inContent && scope.align == End {
		element.Style(mygostyle.AlignSelf(mygostyle.End))
	}
	return element
}

func MessageAvatar(content func()) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	avatar := ui.Column().Style(mygostyle.MinWidth(32), mygostyle.NoShrink(true), mygostyle.AlignSelf(mygostyle.End), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Overflow(mygostyle.Clip), mygostyle.Radius(999), mygostyle.Background(t.Muted))
	if messageInherited().footer {
		avatar.Style(mygostyle.Y(-32))
	}
	return avatar.Children(func() {
		if content != nil {
			content()
		}
	})
}

func MessageContent(content func()) ui.Element {
	scope := messageInherited()
	scope.inContent = true
	style := messageStyleOf(ui.Untrack(theme.TokensOf).Style)
	return ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Shrink(1), mygostyle.Gap(style.contentGap)).Children(func() {
		withMessageScope(scope, func() {
			if content != nil {
				content()
			}
		})
	})
}

func MessageHeader(content func()) ui.Element {
	return messageMetadata(false, content)
}
func MessageFooter(content func()) ui.Element {
	return messageMetadata(true, content)
}
func messageMetadata(footer bool, content func()) ui.Element {
	scope := messageInherited()
	t := ui.Untrack(theme.TokensOf)
	style := messageStyleOf(t.Style)
	font := ui.Untrack(func() float32 { return theme.ControlFontSize(style.metadataFont, 0) })
	row := ui.Row().Style(mygostyle.MaxWidth(mygostyle.Percent(100)), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.FontSize(font), mygostyle.LineHeight(style.metadataLine), mygostyle.FontWeight(500), mygostyle.TextColor(t.MutedForeground))
	if style.tracking > 0 {
		row.Style(mygostyle.LetterSpacing(font * style.tracking))
	}
	if !scope.ghost {
		row.Style(mygostyle.Padding(0, style.metadataX, 0, style.metadataX))
	}
	if footer && scope.align == End {
		row.Style(mygostyle.Justify(mygostyle.End))
	}
	MessageSlot(row)
	return row.Children(func() {
		if content != nil {
			content()
		}
	})
}
