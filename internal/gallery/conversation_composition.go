package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const compositionUpdate = "The review is ready. Check the message guide before sharing it with the team."
const compositionGuideURL = "https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/message.mdx"

var compositionReply = []string{
	"Start with the reading flow. ",
	"Keep each turn together, with enough space between the messages to follow the conversation. ",
	"New replies can keep moving into view while you're reading the latest message. ",
	"If you scroll back to an earlier turn, your place should stay put as the reply grows. ",
	"You can load older messages without losing that place, too. ",
	"Choose Jump to latest whenever you're ready to catch up, then keep the conversation going.",
}

type compositionMessage struct {
	id, sender, text string
	user             bool
}

type conversationCompositionState struct {
	follow                          *ui.Signal[bool]
	ready, streaming, sendRequested bool
	draft                           *ui.Signal[string]
	notice, streamID                string
	messages                        []compositionMessage
	sequence, history, chunk        int
	nextTick                        time.Time
	scroll                          conversation.MessageScrollerState
	editor, send, stop              ui.Element
}

func (p *conversationCompositionState) initialize() {
	if p.ready {
		return
	}
	{
		next0, next1 := true, true
		p.ready = next0
		signalField(&p.follow).Set(next1)
	}
	p.messages = []compositionMessage{
		{id: "opening-question", sender: "You", user: true, text: "How can we make a long conversation comfortable to read?"},
		{id: "opening-answer", sender: "Assistant", text: "Give every turn a clear shape. Keep the author and their message together, and leave room between topics."},
		{id: "context-question", sender: "You", user: true, text: "What happens when I scroll back to an earlier message?"},
		{id: "context-answer", sender: "Assistant", text: "Your place stays yours. New text can arrive below without pulling you away from the message you're reading."},
		{id: "history-question", sender: "You", user: true, text: "I'd also like to revisit older decisions without losing my draft."},
		{id: "history-answer", sender: "Assistant", text: "Try loading earlier messages, then write a new reply below. Your draft stays with this conversation."},
	}
}
func (p *conversationCompositionState) sendMessage(now time.Time) {
	text := strings.TrimSpace(signalField(&p.draft).Get())
	if p.streaming || text == "" {
		return
	}
	p.sequence++
	id := fmt.Sprintf("composed-%d", p.sequence)
	p.messages = append(p.messages, compositionMessage{id: id + "-you", sender: "You", text: text, user: true}, compositionMessage{id: id + "-reply", sender: "Assistant"})
	{
		next0, next1, next2 := "", "", id+"-reply"
		signalField(&p.draft).Set(next0)
		p.notice = next1
		p.streamID = next2
	}
	p.streaming, p.chunk = true, 0
	p.nextTick = now.Add(600 * time.Millisecond)
}
func (p *conversationCompositionState) advance(now time.Time) {
	if !p.streaming {
		return
	}
	if p.nextTick.IsZero() {
		p.nextTick = now.Add(600 * time.Millisecond)
	}
	if now.Before(p.nextTick) {
		return
	}
	for i := range p.messages {
		if p.messages[i].id != p.streamID {
			continue
		}
		p.messages[i].text += compositionReply[p.chunk]
		p.chunk++
		if p.chunk == len(compositionReply) {
			p.streaming = false
			p.nextTick = time.Time{}
			p.notice = "Reply complete."
		} else {
			p.nextTick = now.Add(600 * time.Millisecond)
		}
		return
	}
	p.streaming = false
	p.nextTick = time.Time{}
}
func (p *conversationCompositionState) prependHistory() {
	p.history++
	prefix := fmt.Sprintf("history-%d", p.history)
	older := []compositionMessage{
		{id: prefix + "-you", sender: "You", user: true, text: "Earlier, we agreed to leave room for both quick questions and longer replies."},
		{id: prefix + "-reply", sender: "Assistant", text: "And to keep the reading position steady when more context arrives. This is that earlier part of the conversation."},
	}
	p.messages = append(older, p.messages...)
	p.notice = "Earlier messages loaded."
}

func (s *State) conversationComposition() {
	s.ConversationComposition.initialize()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
		columns(func() { s.messageComposition() }, func() { s.markerComposition() })
		s.conversationChatComposition()
	})
}
func (s *State) messageComposition() {

	p := &s.ConversationComposition
	p.initialize()
	display.Card(func() {
		s.cardHeader("A shared update", "A profile, a little context and an action worth keeping together.")
		conversation.MessageWith(conversation.MessageProps{Key: "team-update", Label: tr("Team update")}, conversation.MessageSlots{
			Avatar: func() { display.Avatar(display.AvatarProps{Fallback: "MC", Size: 32}) },
			Header: func() { conversation.MessageMetadataText(tr("Mira Chen · Just now")) },
			Content: func() {
				conversation.BubbleWith(conversation.BubbleProps{Variant: conversation.Outline, Trigger: &conversation.BubbleTrigger{Kind: conversation.BubbleLink, Label: tr("Open the message guide"), URL: compositionGuideURL}}, conversation.BubbleSlots{Content: func(face conversation.BubbleContentProps) {
					conversation.BubbleContent(face, func() {
						ui.Row().Style(style.MinWidth(0), style.Gap(10), style.Align(style.Start)).Children(func() {
							ui.Box().Style(style.Width(24), style.Height(24), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(6), style.Background(theme.TokensOf().Muted)).AccessHidden(true).Children(func() { ui.Text("↗") })
							ui.Column().Style(style.MinWidth(0), style.Gap(4)).Children(func() {
								ui.Text(tr("Message guide")).Style(style.FontWeight(500))
								ui.Text(compositionUpdate)
							})
						})
					})
				}})
			},
			Footer: func() {
				c := ui.Current()
				conversation.MessageMetadataText(tr("Shared with the team"))
				control.Button(tr("Copy team update"), control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall}).OnClick(func() {
					c.WriteClipboard(compositionUpdate)
					p.notice = "Team update copied."
				})
			},
		})
	})
}
func (s *State) markerComposition() {
	display.Card(func() {
		s.cardHeader("A little context", "Small updates can separate a day or mark a moment.")
		conversation.Marker("Project room created", conversation.MarkerProps{})
		conversation.Marker("Design notes added", conversation.MarkerProps{Variant: conversation.MarkerBorder})
		conversation.Marker("Today", conversation.MarkerProps{Variant: conversation.MarkerSeparator})
	})
}

func (s *State) conversationChatComposition() {
	c := ui.Current()
	p := &s.ConversationComposition
	p.initialize()
	revision := ui.NewSignal(uint64(0))
	changed := func() { revision.Update(func(n uint64) uint64 { return n + 1 }) }
	streaming := func() bool { revision.Get(); return p.streaming }
	var cancel func()
	stopTimer := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stopTimer)
	var schedule func()
	schedule = func() {
		stopTimer()
		if !p.streaming {
			return
		}
		if p.nextTick.IsZero() {
			p.advance(c.Now())
		}
		cancel = c.After(max(time.Millisecond, p.nextTick.Sub(c.Now())), func() {
			cancel = nil
			p.advance(c.Now())
			changed()
			schedule()
		})
	}
	schedule()
	send := func() {
		p.sendMessage(c.Now())
		p.editor.Focus()
		changed()
		schedule()
	}
	t := theme.TokensOf()
	display.Card(func() {
		s.cardHeader("Keep your place", "Write a message, browse earlier turns and catch up whenever you're ready.")
		ui.Row().Style(style.Gap(12), style.Wrap(true), style.Align(style.Center)).Children(func() {
			control.Button(tr("Load earlier messages"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() {
				p.prependHistory()
				changed()
			})
			control.Switch(signalField(&p.follow), control.SwitchProps{Label: tr("Follow new replies"), Size: control.Small})
		})
		conversation.MessageScrollerWith(&p.scroll, conversation.MessageScrollerProviderProps{AutoScrollSource: signalField(&p.follow).Get}, func() {
			conversation.MessageScrollerViewport(&p.scroll, conversation.MessageScrollerViewportProps{Label: tr("Team conversation")}, func() {
				conversation.MessageScrollerContent(&p.scroll, conversation.MessageScrollerContentProps{PaddingStart: 16, PaddingEnd: 16, Label: tr("Conversation messages")}, func() {
					ui.ForStore(func() []compositionMessage {
						revision.Get()
						return p.messages
					}, func(message compositionMessage) string { return message.id }, func(row *ui.Store[compositionMessage]) {
						message := row.Peek()
						text := row.Select(func(message *compositionMessage) string { return message.text })
						conversation.MessageScrollerItem(&p.scroll, conversation.MessageScrollerItemProps{ID: message.id, ScrollAnchor: message.user}, func() {
							s.compositionChatMessage(message, text.Get)
						})
					})
					ui.Show(streaming, func() {
						conversation.MessageScrollerItem(&p.scroll, conversation.MessageScrollerItemProps{ID: "writing-reply"}, func() {
							conversation.MarkerWith(conversation.MarkerProps{Status: true, Busy: true}, func() {
								conversation.MarkerIcon(nil, conversation.MarkerIconProps{Content: func() { display.Spinner(display.SpinnerProps{Decorative: true}) }})
								conversation.MarkerContent(func() {
									conversation.MarkerText("Writing a reply…", conversation.MarkerTextProps{Shimmer: true})
								})
							})
						})
					})
				})
			})
			conversation.MessageScrollerButton(&p.scroll, conversation.MessageScrollerButtonProps{Direction: conversation.MessageScrollerStart, Label: tr("Back to beginning")}).Key("beginning")
			conversation.MessageScrollerButton(&p.scroll, conversation.MessageScrollerButtonProps{Label: tr("Jump to latest")}).Key("latest")
		}).Style(style.Height(340), style.NoShrink(true), style.BorderWidth(1), style.BorderColor(t.Border), style.Radius(8))
		ui.Row().Style(style.Gap(8), style.Wrap(true), style.Align(style.Center)).Children(func() {
			draft := signalField(&p.draft)
			control.Input(draft, control.InputProps{Label: tr("Chat message"), Placeholder: tr("Write a message…"), Handle: &p.editor, OnSubmit: func(string) { send() }}).
				Style(style.Basis(0), style.Grow(1), style.MinWidth(180))
			control.Button(tr("Send message"), control.ButtonProps{Size: control.Small}).
				Disabled(func() bool { return streaming() || strings.TrimSpace(draft.Get()) == "" }).Ref(&p.send).OnClick(send)
			control.Button(tr("Stop reply"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).
				Disabled(func() bool { return !streaming() }).Ref(&p.stop).OnClick(func() {
				p.streaming = false
				p.nextTick = time.Time{}
				p.notice = "Reply stopped."
				stopTimer()
				changed()
				p.editor.Focus()
			})
		})
		ui.Show(func() bool { revision.Get(); return p.notice != "" }, func() {
			ui.Text(func() string { revision.Get(); return p.notice }).Style(style.FontSize(12), style.TextColor(t.MutedForeground)).Role(ui.RoleStatus)
		})
	})
}

func (s *State) compositionChatMessage(message compositionMessage, text func() string) {
	locale := ui.Current().Locale()
	align, variant, avatar := conversation.Start, conversation.Ghost, "AI"
	if message.user {
		align, variant, avatar = conversation.End, conversation.Muted, "Y"
	}
	conversation.MessageWith(conversation.MessageProps{Align: align, Ghost: !message.user, Label: message.sender + " message"}, conversation.MessageSlots{
		Avatar: func() { display.Avatar(display.AvatarProps{Fallback: avatar, Size: 32}) },
		Header: func() { conversation.MessageMetadataText(message.sender) },
		Content: func() {
			conversation.Bubble(conversation.BubbleProps{Variant: variant}, func() {
				ui.Show(func() bool { return text() != "" }, func() {
					ui.Text(func() string { return messages.Format(locale, text(), nil) }).Selectable()
				})
			})
		},
	})
}
