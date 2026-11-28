package gallery

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const scrollerRecipeKey = "source-message-scroller"

var scrollerRecipes = []control.Option{
	{Value: "demo", Label: "Message Scroller demo (docs)"},
	{Value: "anchoring", Label: "Anchoring Turns (docs)"},
	{Value: "group-chat", Label: "Message Scroller Group Chat (docs)"},
	{Value: "previous-context", Label: "Keeping Context Visible (docs)"},
	{Value: "streaming", Label: "Following the Live Edge (docs)"},
	{Value: "opening-position", Label: "Opening Saved Threads (docs)"},
	{Value: "load-history", Label: "Loading Earlier Messages (docs)"},
	{Value: "animation", Label: "Animating New Messages (docs)"},
	{Value: "commands", Label: "Jumping to Messages (docs)"},
	{Value: "visibility", Label: "Tracking the Reader's Position (docs)"},
	{Value: "scrollable", Label: "Reading Scroll State (docs)"},
	{Value: "state", Label: "Message Scroller State"},
	{Value: "create-chat", Label: "Message Scroller Chat (Create)"},
}

type scrollerSourceRow struct {
	id, text, sender     string
	user, anchor, marker bool
}

type scrollerCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*scrollerRecipeDraft
}

type scrollerRecipeDraft struct {
	scroll      *conversation.MessageScrollerState
	generation  int
	opening     string
	history     bool
	groupStage  int
	commandMenu controlCompoundMenu

	outlineAnchor   string
	outlineRevision uint64

	playback scrollerPlayback
}

func (d *scrollerRecipeDraft) resetScroll() {
	d.scroll = new(conversation.MessageScrollerState)
	d.generation++
}

func (p *scrollerCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool, queue *overlay.ToasterState) {
	if p.native != native {
		for _, draft := range p.drafts {
			draft.commandMenu = controlCompoundMenu{}
			draft.playback.files = controlCompoundMenu{}
		}
	}
	p.sourceRecipePicker.view(c, host, native, scrollerRecipeKey, "Message Scroller compositions", "Message Scroller configuration", "", scrollerRecipes, func(child *ui.Context) {
		if p.drafts == nil {
			p.drafts = make(map[string]*scrollerRecipeDraft)
		}
		d := p.drafts[p.recipe]
		if d == nil {
			d = &scrollerRecipeDraft{scroll: new(conversation.MessageScrollerState), opening: "last-anchor"}
			if p.recipe == "opening-position" {
				d.restoreOpening()
			}
			p.drafts[p.recipe] = d
		}
		width := float32(384)
		if p.recipe == "visibility" || p.recipe == "state" || p.recipe == "create-chat" {
			width = 448
		}
		ui.Column(child).FillWidth().MaxWidth(width).MinWidth(0).AlignSelf(ui.Center).Gap(16).Children(func() {
			p.draw(child, host, d, queue)
		})
	}, "-command", "-outline", "-files", "-reset", "-preset")
}

type scrollerCard struct {
	title, description, caption string
	height                      float32
	action, content, footer     func(*ui.Context)
}

func (layout scrollerCard) view(c *ui.Context) ui.Element {
	height := layout.height
	if height == 0 {
		height = 560
	}
	return ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
		display.Card(c, func() {
			ui.Row(c).FillWidth().MinWidth(0).Padding(16).Gap(10).AlignItems(ui.Start).Children(func() {
				ui.Column(c).Basis(0).Grow(1).MinWidth(0).Gap(4).Children(func() {
					display.CardTitle(c, layout.title)
					display.CardDescription(c, layout.description)
				})
				if layout.action != nil {
					layout.action(c)
				}
			})
			display.Separator(c, false)
			ui.Column(c).FillWidth().Basis(0).Grow(1).MinHeight(0).MinWidth(0).Clip().Children(func() {
				layout.content(c)
			})
			if layout.footer != nil {
				display.Separator(c, false)
				ui.Column(c).FillWidth().MinWidth(0).Padding(16).Gap(8).Children(func() { layout.footer(c) })
			}
		}).Padding(0).Gap(0).FillWidth().Height(height).Shrink(0).MinWidth(0).Clip()
		if layout.caption != "" {
			scrollerSmallText(c, layout.caption).PaddingX(2)
		}
	})
}

func scrollerSmallText(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(12).TextAlign(ui.Center).FillWidth().TextColor(theme.TokensOf(c).MutedForeground)
}

type scrollerTranscript struct {
	rows                    []scrollerSourceRow
	provider                conversation.MessageScrollerProviderProps
	padding, top            float32
	gap                     *float32
	userFace, assistantFace conversation.BubbleVariant
	busy                    bool
	rowBody                 func(*ui.Context, scrollerSourceRow)
	over                    func(*ui.Context)
}

func (d *scrollerRecipeDraft) transcript(c *ui.Context, t scrollerTranscript) {
	top := t.top
	if top == 0 {
		top = t.padding
	}
	conversation.MessageScrollerWith(c.Key(d.generation), d.scroll, t.provider, func(child *ui.Context) {
		conversation.MessageScrollerViewport(child, conversation.MessageScrollerViewportProps{Label: tr(child, "Messages")}, func(viewport *ui.Context) {
			conversation.MessageScrollerContent(viewport, conversation.MessageScrollerContentProps{
				PaddingStart: top, PaddingEnd: t.padding, Gap: t.gap, Label: tr(viewport, "Conversation messages"),
			}, func(content *ui.Context) {
				for _, row := range t.rows {
					conversation.MessageScrollerItem(content, conversation.MessageScrollerItemProps{ID: row.id, ScrollAnchor: row.anchor}, func(item *ui.Context) {
						if row.marker {
							conversation.Marker(item, row.text, conversation.MarkerProps{Variant: conversation.MarkerSeparator})
						} else if t.rowBody != nil {
							t.rowBody(item, row)
						} else {
							scrollerMessage(item, row, t.userFace, t.assistantFace)
						}
					})
				}
			}).PaddingX(t.padding).Busy(t.busy)
		})
		if t.over != nil {
			t.over(child)
		}
		conversation.MessageScrollerButton(child, conversation.MessageScrollerButtonProps{Label: tr(child, "Jump to latest")})
	}).Basis(0).Grow(1)
}

func scrollerMessage(c *ui.Context, row scrollerSourceRow, userFace, assistantFace conversation.BubbleVariant) {
	align, face := conversation.Start, assistantFace
	if row.user {
		align, face = conversation.End, userFace
	}
	conversation.MessageWith(c, conversation.MessageProps{Align: align, Sender: row.sender, Ghost: face == conversation.Ghost}, conversation.MessageSlots{
		Content: func(child *ui.Context) {
			conversation.Bubble(child, conversation.BubbleProps{Variant: face}, func() {
				ui.Column(child).MinWidth(0).Gap(8).Children(func() {
					for _, paragraph := range strings.Split(row.text, "\n\n") {
						ui.Text(child, paragraph).MinWidth(0)
					}
				})
			})
		},
	})
}

func scrollerJump(scroll *conversation.MessageScrollerState, id string) {
	if id != "" {
		scroll.ScrollToMessage(id, conversation.MessageScrollerScrollOptions{Align: conversation.MessageScrollerAlignStart, Smooth: true})
	}
}

func scrollerQuestionLabel(text string) string {
	runes := []rune(text)
	if len(runes) > 42 {
		return string(runes[:39]) + "..."
	}
	return text
}

func (p *scrollerCompositionPreviewState) command(c *ui.Context, host *desktop.Host, d *scrollerRecipeDraft) {
	items := make([]overlay.MenuItem, 0, len(scrollerCommandRows)/2)
	for _, row := range scrollerCommandRows {
		if row.user {
			items = append(items, overlay.MenuItem{Key: row.id, Label: scrollerQuestionLabel(row.text), Group: "Conversations"})
		}
	}
	label := "Jump to..."
	id, err := d.commandMenu.popup(c, host, p.native, scrollerRecipeKey+"-command", desktop.MenuProps{
		Label: label, Width: 256, Items: items, Placement: mygo.PlacementBottomEnd,
	}, func(trigger ui.Element) {
		control.StyleButton(c, trigger, label, control.ButtonProps{Variant: control.Secondary, Size: control.Small})
	})
	if err != nil {
		p.popupError = err.Error()
	}
	scrollerJump(d.scroll, id)
}

func (p *scrollerCompositionPreviewState) outline(c *ui.Context, host *desktop.Host, d *scrollerRecipeDraft) {
	current := d.scroll.Visibility().CurrentAnchorID
	if current != d.outlineAnchor {
		d.outlineAnchor = current
		d.outlineRevision++
	}
	label := "Open transcript outline"
	t := theme.TokensOf(c)
	trigger := control.Button(c, "", control.ButtonProps{Label: label, Variant: control.Ghost, Size: control.Icon}).
		Gap(0).Shrink(0).Children(func() {
		ui.Column(c).Gap(4).AccessHidden(true).IgnoreInput(true).Children(func() {
			for _, row := range scrollerOutlineRows {
				if row.user {
					color := t.MutedForeground.Alpha(.4)
					if row.id == current {
						color = t.Foreground
					}
					ui.Box(c.Key(row.id)).Size(16, 2).Radius(1).Background(color)
				}
			}
		})
	})
	placement := mygo.PlacementLeft
	if c.Direction() == ui.RightToLeft {
		placement = mygo.PlacementRight
	}
	props := desktop.HoverCardProps{Label: label, Width: 256, MaxWidth: 256, Placement: placement, Gap: 4, Revision: d.outlineRevision}
	draw := func(child *ui.Context) {
		ui.Column(child).Width(244).MinWidth(0).Gap(4).Children(func() {
			for _, row := range scrollerOutlineRows {
				if !row.user {
					continue
				}
				variant := control.Ghost
				if row.id == current {
					variant = control.Secondary
				}
				button := control.Button(child.Key(row.id), scrollerQuestionLabel(row.text), control.ButtonProps{Variant: variant, Size: control.Small}).FillWidth().Justify(ui.Start)
				if row.id == current {
					button.Current(ui.CurrentLocation)
				}
				if button.Clicked() {
					scrollerJump(d.scroll, row.id)
				}
			}
		})
	}
	var err error
	if p.native {
		err = desktop.NativeHoverCard(c, host, scrollerRecipeKey+"-outline", trigger, props, draw)
	} else {
		err = desktop.HoverCard(c, host, scrollerRecipeKey+"-outline", trigger, props, draw)
	}
	if err != nil {
		p.popupError = err.Error()
	}
}

func (p *scrollerCompositionPreviewState) resetButton(c *ui.Context, host *desktop.Host, label string, disabled bool, reset func()) {
	trigger := control.Button(c, "", control.ButtonProps{Label: label, Size: control.Icon, Variant: control.Outline, Icon: outlined.Refresh(), Disabled: disabled})
	if trigger.Clicked() {
		reset()
		c.Invalidate()
	}
	var err error
	if p.native {
		err = desktop.NativeTooltip(c, host, scrollerRecipeKey+"-reset", trigger, "Reset", desktop.TooltipProps{})
	} else {
		err = desktop.Tooltip(c, host, scrollerRecipeKey+"-reset", trigger, "Reset", desktop.TooltipProps{})
	}
	if err != nil {
		p.popupError = err.Error()
	}
}
