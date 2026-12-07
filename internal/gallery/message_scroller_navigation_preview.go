package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func (p *scrollerCompositionPreviewState) draw(host *desktop.Host, d *scrollerRecipeDraft, queue *overlay.ToasterState) {
	switch signalField(&p.recipe).Peek() {
	case "commands":
		scrollerCard{
			title: "Commands", description: "Drive the transcript from outside.",
			caption: "Use the controls to jump to any message in the conversation.",
			action:  func() { p.command(host, d) },
			content: func() { d.transcript(scrollerReadingTranscript(scrollerCommandRows)) },
		}.view()
	case "visibility":
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
			scrollerCard{
				title: "Transcript Outline", description: "Track the current anchored turn.",
				content: func() {
					t := scrollerReadingTranscript(scrollerOutlineRows)
					margin := float32(12)
					t.provider.ScrollMargin = &margin
					d.transcript(t)
				},
			}.view().Style(s.Basis(0), s.Grow(1), s.MaxWidth(384))
			p.outline(host, d)
		})
		scrollerSmallText("Open the outline to jump between anchored turns as you read.")
	case "opening-position":
		d.openingCard()
	case "load-history":
		p.historyCard(host, d, queue)
	case "group-chat":
		p.groupCard(host, d)
	case "scrollable", "state":
		d.scrollStatusCard(signalField(&p.recipe).Get() == "state")
	default:
		p.playbackCard(host, d)
	}
}

func scrollerReadingTranscript(rows []scrollerSourceRow) scrollerTranscript {
	return scrollerTranscript{rows: rows, padding: 24, userFace: conversation.Muted, assistantFace: conversation.Ghost}
}

func (d *scrollerRecipeDraft) restoreOpening() {
	d.resetScroll()
	d.applyOpening()
}

func (d *scrollerRecipeDraft) applyOpening() {
	if signalField(&d.opening).Peek() == "last-anchor" {
		margin := float32(64)
		d.scroll.ScrollToMessage("open-3", conversation.MessageScrollerScrollOptions{
			Align: conversation.MessageScrollerAlignStart, ScrollMargin: &margin,
		})
	}
}

func (d *scrollerRecipeDraft) openingCard() {
	scrollerCard{
		title: "Opening Position", description: "Choose where a saved transcript opens.",
		caption: "Toggle the defaultScrollPosition to see where the transcript starts when you open the thread",
		content: func() {
			t := scrollerReadingTranscript(scrollerOpeningRows)
			t.opening = func() conversation.MessageScrollerPosition {
				return conversation.MessageScrollerPosition(d.opening.Get())
			}
			margin := float32(64)
			t.provider.ScrollMargin = &margin
			d.transcript(t)
		},
		footer: func() {
			navigation.TabsRoot(signalField(&d.opening), navigation.TabsRootProps{
				Label: "Opening Position", OnValueChange: func(string) { d.restoreOpening() },
			}, func() {
				navigation.TabsList(navigation.TabsListProps{}, func() {
					for _, position := range []string{"start", "end", "last-anchor"} {
						tab := navigation.TabsTrigger(position, navigation.TabsTriggerProps{Label: position}).Style(s.Padding(0, 6, 0, 6), s.Grow(1))
						if position == "last-anchor" {
							tab.Style(s.MinWidth(104))
						}
					}
				}).Style(s.Width(s.Fill))
			}).Style(s.Width(s.Fill))
		},
	}.view()
}

func (p *scrollerCompositionPreviewState) historyCard(host *desktop.Host, d *scrollerRecipeDraft, queue *overlay.ToasterState) {
	history := signalField(&d.history)
	rows := func() []scrollerSourceRow {
		start := 0
		if !history.Get() {
			start = len(scrollerHistoryRows) - 5
		}
		rows := append([]scrollerSourceRow(nil), scrollerHistoryRows[start:]...)
		for i := range rows {
			rows[i].anchor = false
		}
		return append(rows, scrollerSourceRow{id: "history-end", text: "End of Conversation", marker: true})
	}
	scrollerCard{
		title: "Load History", description: "Prepended messages keep your place.",
		caption: "Click Load History to load the entire conversation",
		action: func() {
			p.resetButton(host, "Reset loaded messages", func() bool { return !history.Get() }, func() {
				history.Set(false)
				d.resetScroll()
			})
		},
		content: func() {
			transcript := scrollerReadingTranscript(nil)
			transcript.rowsSource = rows
			d.transcript(transcript)
		},
		footer: func() {
			ui.DynamicOn(history.Get, func(loaded bool) {
				label := "Load History"
				if loaded {
					label = "History Loaded"
				}
				control.Button(label, control.ButtonProps{Variant: control.Secondary, Disabled: loaded}).Style(s.Width(s.Fill)).OnClick(func() {
					history.Set(true)
					if queue != nil {
						queue.Show(ui.Toast{Title: "History loaded", Description: "Scroll up to see earlier messages."}, toastSourceOptions(false))
					}
				})
			})
			scrollerSmallText("Restore earlier messages while keeping your place.")
		},
	}.view()
}

var scrollerGroupRows = []scrollerSourceRow{
	{id: "group-1", user: true, text: "@mary, the astrophage line keeps matching Venus energy output. Can you check my math?"},
	{id: "group-2", sender: "Mary (Agent)", text: "Yes. Confirmed. The curve points to a microorganism harvesting stellar energy and breeding near carbon dioxide. If @rocky agrees, this is the clue we need."},
	{id: "group-3", user: true, anchor: true, text: "ping @rocky"},
	{id: "group-4", anchor: true, marker: true, text: "Rocky has joined the chat"},
	{id: "group-5", sender: "Rocky", text: "Amaze. Astrophage eats light, makes heat, goes to carbon dioxide. Rocky has fuel model. Grace is smart."},
}

func (p *scrollerCompositionPreviewState) groupCard(host *desktop.Host, d *scrollerRecipeDraft) {
	stage := signalField(&d.groupStage)
	scrollerCard{
		title: "Group Chat", description: "A group chat with several participants and an assistant. The Marker is marked as a turn.",
		caption: "When a user joins, a marker is created. scrollAnchor on the marker marks it as the next turn",
		action: func() {
			p.resetButton(host, "Reset conversation", func() bool { return stage.Get() == 0 }, func() { stage.Set(0); d.resetScroll() })
		},
		content: func() {
			t := scrollerReadingTranscript(nil)
			t.rowsSource = func() []scrollerSourceRow { return scrollerGroupRows[:3+stage.Get()] }
			t.rowBody = func(row scrollerSourceRow) {
				face := conversation.Ghost
				if row.id == "group-5" {
					face = conversation.Tinted
				}
				scrollerMessage(row, conversation.Muted, face)
			}
			d.transcript(t)
		},
		footer: func() {
			ui.DynamicOn(stage.Get, func(step int) {
				button, hint := "Add Rocky", "This will create a marker and make it the anchor"
				if step != 0 {
					button, hint = "Send Message as Rocky", "Now send Rocky's reply into the conversation"
				}
				control.Button(button, control.ButtonProps{Variant: control.Secondary, Disabled: step == 2}).Style(s.Width(s.Fill)).OnClick(func() {
					stage.Set(min(2, step+1))
				})
				scrollerSmallText(hint)
			})
		},
	}.view()
}

func (d *scrollerRecipeDraft) scrollStatusCard(compact bool) {
	title, description := "Scroll Status", "Where the reader can go scroll to based on current scroll position."
	caption, height := "Scroll the transcript to see the footer update.", float32(560)
	rows := make([]scrollerSourceRow, 12)
	for i := range rows {
		n := i + 1
		user := i%2 == 0
		id := fmt.Sprintf("scrollable-%d", n)
		text := fmt.Sprintf("Checkpoint %d is synced. The scrollable hook updates as the viewport moves.\n\nWhen the reader is at the first message, the footer should only point them down. Once they move into the middle of the transcript, it should explain that both directions are available.\n\nAt the latest message, the footer should switch again and only point them back up.", n)
		if compact {
			id = fmt.Sprintf("state-%d", n)
			text = fmt.Sprintf("Section %d is ready. Scroll state updates without rerendering the rows.", n)
		}
		if user {
			if compact {
				text = fmt.Sprintf("Check section %d of the transcript.", n)
			} else {
				text = fmt.Sprintf("Review scroll checkpoint %d.", n)
			}
		}
		rows[i] = scrollerSourceRow{id: id, text: text, user: user, anchor: user}
	}
	footer := func() {
		status := func() string { return scrollerScrollStatus(d.scroll.Scrollable()) }
		scrollerSmallText(status).Style(s.FontSize(14)).Role(ui.RoleStatus).Label(status)
	}
	transcript := scrollerReadingTranscript(rows)
	gap := float32(16)
	transcript.gap = &gap
	transcript.provider.DefaultScrollPosition = conversation.MessageScrollerStart
	if compact {
		title, description = "Scroll State", "Read scroll state in JavaScript with the state hook."
		caption, height, footer = "", 448, nil
		transcript.top = 48
		transcript.padding = 16
		transcript.userFace, transcript.assistantFace = conversation.Primary, conversation.Muted
		transcript.over = func() { ui.DynamicOn(d.scroll.Scrollable, scrollerStatusBar) }
	}
	scrollerCard{title: title, description: description, caption: caption, height: height, footer: footer,
		content: func() { d.transcript(transcript) },
	}.view()
}

func scrollerScrollStatus(state conversation.MessageScrollerScrollable) string {
	switch {
	case state.Start && state.End:
		return "You can scroll both ways."
	case state.End:
		return "You are at the top. You can only scroll down."
	case state.Start:
		return "You are at the bottom. You can only scroll up."
	default:
		return "All messages fit in the viewport."
	}
}

func scrollerStatusBar(state conversation.MessageScrollerScrollable) {

	ui.Row().Style(s.Position(s.Absolute), s.InsetStart(12), s.InsetEnd(12), s.Top(12), s.ZIndex(5), s.Gap(6), s.Wrap(true)).IgnoreInput(true).Role(ui.RoleStatus).
		Label(scrollerScrollStatus(state)).Children(func() {
		for _, pill := range []struct {
			text string
			on   bool
		}{
			{"At top", !state.Start}, {"At bottom", !state.End}, {"Older above", state.Start}, {"Newer below", state.End},
		} {
			variant := display.BadgeOutline
			if pill.on {
				variant = display.BadgeDefault
			}
			badge := display.Badge(pill.text, variant).Key(pill.text).AccessHidden(true).IgnoreInput(true)
			if !pill.on {
				badge.Style(s.Background(theme.TokensOf().Background))
			}
		}
	})
}
