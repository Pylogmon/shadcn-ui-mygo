package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func (p *scrollerCompositionPreviewState) draw(c *ui.Context, host *desktop.Host, d *scrollerRecipeDraft, queue *overlay.ToasterState) {
	switch p.recipe {
	case "commands":
		scrollerCard{
			title: "Commands", description: "Drive the transcript from outside.",
			caption: "Use the controls to jump to any message in the conversation.",
			action:  func(child *ui.Context) { p.command(child, host, d) },
			content: func(child *ui.Context) { d.transcript(child, scrollerReadingTranscript(scrollerCommandRows)) },
		}.view(c)
	case "visibility":
		ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
			scrollerCard{
				title: "Transcript Outline", description: "Track the current anchored turn.",
				content: func(child *ui.Context) {
					t := scrollerReadingTranscript(scrollerOutlineRows)
					margin := float32(12)
					t.provider.ScrollMargin = &margin
					d.transcript(child, t)
				},
			}.view(c).Basis(0).Grow(1).MaxWidth(384)
			p.outline(c, host, d)
		})
		scrollerSmallText(c, "Open the outline to jump between anchored turns as you read.")
	case "opening-position":
		d.openingCard(c)
	case "load-history":
		p.historyCard(c, host, d, queue)
	case "group-chat":
		p.groupCard(c, host, d)
	case "scrollable", "state":
		d.scrollStatusCard(c, p.recipe == "state")
	default:
		p.playbackCard(c, host, d)
	}
}

func scrollerReadingTranscript(rows []scrollerSourceRow) scrollerTranscript {
	return scrollerTranscript{rows: rows, padding: 24, userFace: conversation.Muted, assistantFace: conversation.Ghost}
}

func (d *scrollerRecipeDraft) restoreOpening() {
	d.resetScroll()
	if d.opening == "last-anchor" {
		margin := float32(64)
		d.scroll.ScrollToMessage("open-3", conversation.MessageScrollerScrollOptions{
			Align: conversation.MessageScrollerAlignStart, ScrollMargin: &margin,
		})
	}
}

func (d *scrollerRecipeDraft) openingCard(c *ui.Context) {
	scrollerCard{
		title: "Opening Position", description: "Choose where a saved transcript opens.",
		caption: "Toggle the defaultScrollPosition to see where the transcript starts when you open the thread",
		content: func(child *ui.Context) {
			t := scrollerReadingTranscript(scrollerOpeningRows)
			t.provider.DefaultScrollPosition = conversation.MessageScrollerPosition(d.opening)
			margin := float32(64)
			t.provider.ScrollMargin = &margin
			d.transcript(child, t)
		},
		footer: func(child *ui.Context) {
			navigation.TabsRoot(child, &d.opening, navigation.TabsRootProps{
				Label: "Opening Position", OnValueChange: func(string) { d.restoreOpening() },
			}, func(current *ui.Context) {
				navigation.TabsList(current, navigation.TabsListProps{}, func(tabs *ui.Context) {
					for _, position := range []string{"start", "end", "last-anchor"} {
						tab := navigation.TabsTrigger(tabs, position, navigation.TabsTriggerProps{Label: position}).PaddingX(6).Grow(1)
						if position == "last-anchor" {
							tab.MinWidth(104)
						}
					}
				}).FillWidth()
			}).FillWidth()
		},
	}.view(c)
}

func (p *scrollerCompositionPreviewState) historyCard(c *ui.Context, host *desktop.Host, d *scrollerRecipeDraft, queue *overlay.ToasterState) {
	start := 0
	if !d.history {
		start = len(scrollerHistoryRows) - 5
	}
	rows := append([]scrollerSourceRow(nil), scrollerHistoryRows[start:]...)
	for i := range rows {
		rows[i].anchor = false
	}
	rows = append(rows, scrollerSourceRow{id: "history-end", text: "End of Conversation", marker: true})
	scrollerCard{
		title: "Load History", description: "Prepended messages keep your place.",
		caption: "Click Load History to load the entire conversation",
		action: func(child *ui.Context) {
			p.resetButton(child, host, "Reset loaded messages", !d.history, func() {
				d.history = false
				d.resetScroll()
			})
		},
		content: func(child *ui.Context) { d.transcript(child, scrollerReadingTranscript(rows)) },
		footer: func(child *ui.Context) {
			label := "Load History"
			if d.history {
				label = "History Loaded"
			}
			if control.Button(child, label, control.ButtonProps{Variant: control.Secondary, Disabled: d.history}).FillWidth().Clicked() {
				d.history = true
				if queue != nil {
					queue.Show(ui.Toast{Title: "History loaded", Description: "Scroll up to see earlier messages."}, toastSourceOptions(false))
				}
				child.Invalidate()
			}
			scrollerSmallText(child, "Restore earlier messages while keeping your place.")
		},
	}.view(c)
}

var scrollerGroupRows = []scrollerSourceRow{
	{id: "group-1", user: true, text: "@mary, the astrophage line keeps matching Venus energy output. Can you check my math?"},
	{id: "group-2", sender: "Mary (Agent)", text: "Yes. Confirmed. The curve points to a microorganism harvesting stellar energy and breeding near carbon dioxide. If @rocky agrees, this is the clue we need."},
	{id: "group-3", user: true, anchor: true, text: "ping @rocky"},
	{id: "group-4", anchor: true, marker: true, text: "Rocky has joined the chat"},
	{id: "group-5", sender: "Rocky", text: "Amaze. Astrophage eats light, makes heat, goes to carbon dioxide. Rocky has fuel model. Grace is smart."},
}

func (p *scrollerCompositionPreviewState) groupCard(c *ui.Context, host *desktop.Host, d *scrollerRecipeDraft) {
	scrollerCard{
		title: "Group Chat", description: "A group chat with several participants and an assistant. The Marker is marked as a turn.",
		caption: "When a user joins, a marker is created. scrollAnchor on the marker marks it as the next turn",
		action: func(child *ui.Context) {
			p.resetButton(child, host, "Reset conversation", d.groupStage == 0, func() { d.groupStage = 0; d.resetScroll() })
		},
		content: func(child *ui.Context) {
			t := scrollerReadingTranscript(scrollerGroupRows[:3+d.groupStage])
			t.rowBody = func(item *ui.Context, row scrollerSourceRow) {
				face := conversation.Ghost
				if row.id == "group-5" {
					face = conversation.Tinted
				}
				scrollerMessage(item, row, conversation.Muted, face)
			}
			d.transcript(child, t)
		},
		footer: func(child *ui.Context) {
			button, hint := "Add Rocky", "This will create a marker and make it the anchor"
			if d.groupStage != 0 {
				button, hint = "Send Message as Rocky", "Now send Rocky's reply into the conversation"
			}
			if control.Button(child, button, control.ButtonProps{Variant: control.Secondary, Disabled: d.groupStage == 2}).FillWidth().Clicked() {
				d.groupStage++
				child.Invalidate()
			}
			scrollerSmallText(child, hint)
		},
	}.view(c)
}

func (d *scrollerRecipeDraft) scrollStatusCard(c *ui.Context, compact bool) {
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
	footer := func(child *ui.Context) {
		scrollerSmallText(child, scrollerScrollStatus(d.scroll.Scrollable())).FontSize(14).Role(ui.RoleStatus)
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
		transcript.over = func(child *ui.Context) { scrollerStatusBar(child, d.scroll.Scrollable()) }
	}
	scrollerCard{title: title, description: description, caption: caption, height: height, footer: footer,
		content: func(child *ui.Context) { d.transcript(child, transcript) },
	}.view(c)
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

func scrollerStatusBar(c *ui.Context, state conversation.MessageScrollerScrollable) {
	ui.Row(c).Absolute().Start(12).End(12).Top(12).ZIndex(5).Gap(6).Wrap().IgnoreInput(true).Role(ui.RoleStatus).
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
			badge := display.Badge(c.Key(pill.text), pill.text, variant).AccessHidden(true).IgnoreInput(true)
			if !pill.on {
				badge.Background(theme.TokensOf(c).Background)
			}
		}
	})
}
