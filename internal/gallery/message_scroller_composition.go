package gallery

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
	drafts     map[string]*scrollerRecipeDraft
	popupMount uint64
}

type scrollerRecipeDraft struct {
	scroll      *conversation.MessageScrollerState
	generation  *ui.Signal[uint64]
	opening     *ui.Signal[string]
	history     *ui.Signal[bool]
	groupStage  *ui.Signal[int]
	commandMenu controlCompoundMenu

	outlineAnchor   string
	outlineRevision uint64

	playback scrollerPlayback
}

func (d *scrollerRecipeDraft) resetScroll() {
	d.scroll = new(conversation.MessageScrollerState)
	signalField(&d.generation).Update(func(n uint64) uint64 { return n + 1 })
}

func (p *scrollerCompositionPreviewState) popupKey(kind string) string {
	p.popupMount++
	return scrollerRecipeKey + "-" + kind + "-" + strconv.FormatUint(p.popupMount, 10)
}

func (p *scrollerCompositionPreviewState) view(host *desktop.Host, native bool, queue *overlay.ToasterState) {
	if p.native != native {
		for _, draft := range p.drafts {
			draft.commandMenu = controlCompoundMenu{}
			draft.playback.files = controlCompoundMenu{}
		}
	}
	p.sourceRecipePicker.view(host, native, scrollerRecipeKey, "Message Scroller compositions", "Message Scroller configuration", "", scrollerRecipes, func() {
		if p.drafts == nil {
			p.drafts = make(map[string]*scrollerRecipeDraft)
		}
		d := p.drafts[signalField(&p.recipe).Peek()]
		if d == nil {
			d = &scrollerRecipeDraft{scroll: new(conversation.MessageScrollerState), opening: ui.NewSignal("last-anchor")}
			if signalField(&p.recipe).Peek() == "opening-position" {
				d.applyOpening()
			}
			p.drafts[p.recipe.Peek()] = d
		}
		width := float32(384)
		if signalField(&p.recipe).Peek() == "visibility" || signalField(&p.recipe).Peek() == "state" || signalField(&p.recipe).Peek() == "create-chat" {
			width = 448
		}
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(width), s.MinWidth(0), s.AlignSelf(s.Center), s.Gap(16)).Children(func() {
			p.draw(host, d, queue)
		})
	}, "-command", "-outline", "-files", "-reset", "-preset")
}

type scrollerCard struct {
	title, description, caption string
	descriptionSource           func() string
	height                      float32
	action, content, footer     func()
}

func (layout scrollerCard) view() ui.Element {
	height := layout.height
	if height == 0 {
		height = 560
	}
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(16)).Children(func() {
		display.Card(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(16), s.Gap(10), s.Align(s.Start)).Children(func() {
				ui.Column().Style(s.Basis(0), s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					display.CardTitle(layout.title)
					if layout.descriptionSource == nil {
						display.CardDescription(layout.description)
					} else {
						ui.DynamicOn(layout.descriptionSource, func(text string) { display.CardDescription(text) })
					}
				})
				if layout.action != nil {
					layout.action()
				}
			})
			display.Separator(false)
			ui.Column().Style(s.Width(s.Fill), s.Basis(0), s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip)).Children(func() {
				layout.content()
			})
			if layout.footer != nil {
				display.Separator(false)
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(16), s.Gap(8)).Children(func() { layout.footer() })
			}
		}).Style(s.Padding(0), s.Gap(0), s.Width(s.Fill), s.Height(height), s.NoShrink(true), s.MinWidth(0), s.Overflow(s.Clip))
		if layout.caption != "" {
			scrollerSmallText(layout.caption).Style(s.Padding(0, 2, 0, 2))
		}
	})
}

func scrollerSmallText[T ui.StringValue](text T) ui.Element {
	return ui.Text(text).Style(s.FontSize(12), s.TextAlign(s.Center), s.Width(s.Fill), s.TextColor(ui.Untrack(theme.TokensOf).MutedForeground))
}

type scrollerTranscript struct {
	rows                    []scrollerSourceRow
	rowsSource              func() []scrollerSourceRow
	provider                conversation.MessageScrollerProviderProps
	opening                 func() conversation.MessageScrollerPosition
	padding, top            float32
	gap                     *float32
	userFace, assistantFace conversation.BubbleVariant
	busy                    func() bool
	rowBody                 func(scrollerSourceRow)
	over                    func()
}

func (d *scrollerRecipeDraft) transcript(t scrollerTranscript) {
	top := t.top
	if top == 0 {
		top = t.padding
	}
	rows := t.rowsSource
	if rows == nil {
		rows = func() []scrollerSourceRow { return t.rows }
	}
	ui.DynamicOn(signalField(&d.generation).Get, func(generation uint64) {
		state, provider := d.scroll, t.provider
		if t.opening != nil {
			provider.DefaultScrollPosition = ui.Untrack(t.opening)
		}
		conversation.MessageScrollerWith(state, provider, func() {
			conversation.MessageScrollerViewport(state, conversation.MessageScrollerViewportProps{Label: tr("Messages")}, func() {
				log := conversation.MessageScrollerContent(state, conversation.MessageScrollerContentProps{
					PaddingStart: top, PaddingEnd: t.padding, Gap: t.gap, Label: tr("Conversation messages"),
				}, func() {
					ui.ForStore(rows, func(row scrollerSourceRow) string { return row.id }, func(model *ui.Store[scrollerSourceRow]) {
						row := model.Peek()
						conversation.MessageScrollerItem(state, conversation.MessageScrollerItemProps{ID: row.id, ScrollAnchor: row.anchor}, func() {
							ui.DynamicOn(model.Get, func(row scrollerSourceRow) {
								if row.marker {
									conversation.Marker(row.text, conversation.MarkerProps{Variant: conversation.MarkerSeparator})
								} else if t.rowBody != nil {
									t.rowBody(row)
								} else {
									scrollerMessage(row, t.userFace, t.assistantFace)
								}
							})
						})
					})
				}).Style(s.PaddingStart(t.padding), s.PaddingEnd(t.padding))
				if t.busy != nil {
					log.Busy(t.busy)
				}
			})
			if t.over != nil {
				t.over()
			}
			conversation.MessageScrollerButton(state, conversation.MessageScrollerButtonProps{Label: tr("Jump to latest")})
		}).Key(generation).Style(s.Basis(0), s.Grow(1))
	})
}

func scrollerMessage(row scrollerSourceRow, userFace, assistantFace conversation.BubbleVariant) {
	align, face := conversation.Start, assistantFace
	if row.user {
		align, face = conversation.End, userFace
	}
	conversation.MessageWith(conversation.MessageProps{Align: align, Sender: row.sender, Ghost: face == conversation.Ghost}, conversation.MessageSlots{
		Content: func() {
			conversation.Bubble(conversation.BubbleProps{Variant: face}, func() {
				ui.Column().Style(s.MinWidth(0), s.Gap(8)).Children(func() {
					for _, paragraph := range strings.Split(row.text, "\n\n") {
						ui.Text(paragraph).Style(s.MinWidth(0))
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

func (p *scrollerCompositionPreviewState) command(host *desktop.Host, d *scrollerRecipeDraft) {
	items := make([]overlay.MenuItem, 0, len(scrollerCommandRows)/2)
	for _, row := range scrollerCommandRows {
		if row.user {
			items = append(items, overlay.MenuItem{Key: row.id, Label: scrollerQuestionLabel(row.text), Group: "Conversations"})
		}
	}
	label := "Jump to..."
	err := d.commandMenu.popup(host, p.native, p.popupKey("command"), desktop.MenuProps{
		OnChoose: func(id string) { scrollerJump(d.scroll, id) }, Label: label, Width: 256, Items: items, Placement: mygo.PlacementBottomEnd,
	}, func(trigger ui.Element) {
		control.StyleButton(trigger, label, control.ButtonProps{Variant: control.Secondary, Size: control.Small})
	})
	if err != nil {
		p.popupError = err.Error()
	}
}

func (p *scrollerCompositionPreviewState) outline(host *desktop.Host, d *scrollerRecipeDraft) {
	c := ui.Current()
	current := func() string { return d.scroll.Visibility().CurrentAnchorID }
	ui.Watch(current, func(now, _ string) {
		if now != d.outlineAnchor {
			d.outlineAnchor = now
			d.outlineRevision++
		}
	})
	label := "Open transcript outline"
	t := theme.TokensOf()
	trigger := control.Button("", control.ButtonProps{Label: label, Variant: control.Ghost, Size: control.Icon}).
		Style(s.Gap(0), s.NoShrink(true)).Children(func() {
		ui.Column().Style(s.Gap(4)).AccessHidden(true).IgnoreInput(true).Children(func() {
			for _, row := range scrollerOutlineRows {
				if row.user {
					ui.Box().Key(row.id).Style(s.Width(16), s.Height(2), s.Radius(1), s.Background(t.MutedForeground.Alpha(.4)),
						s.When(func() bool { return row.id == current() }, s.Background(t.Foreground)))
				}
			}
		})
	})
	placement := mygo.PlacementLeft
	if c.Direction() == ui.RightToLeft {
		placement = mygo.PlacementRight
	}
	props := desktop.HoverCardProps{Label: label, Width: 256, MaxWidth: 256, Placement: placement, Gap: 4, Revision: d.outlineRevision}
	draw := func() {
		ui.Column().Style(s.Width(244), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.DynamicOn(current, func(active string) {
				for _, row := range scrollerOutlineRows {
					if !row.user {
						continue
					}
					variant := control.Ghost
					if row.id == active {
						variant = control.Secondary
					}
					button := control.Button(scrollerQuestionLabel(row.text), control.ButtonProps{Variant: variant, Size: control.Small}).Key(row.id).Style(s.Width(s.Fill), s.Justify(s.Start))
					if row.id == active {
						button.Current(ui.CurrentLocation)
					}
					button.OnClick(func() {
						scrollerJump(d.scroll, row.id)
					})
				}
			})
		})
	}
	var err error
	key := p.popupKey("outline")
	if p.native {
		err = desktop.NativeHoverCard(host, key, trigger, props, draw)
	} else {
		err = desktop.HoverCard(host, key, trigger, props, draw)
	}
	if err != nil {
		p.popupError = err.Error()
	}
}

func (p *scrollerCompositionPreviewState) resetButton(host *desktop.Host, label string, disabled func() bool, reset func()) {
	trigger := control.Button("", control.ButtonProps{Label: label, Size: control.Icon, Variant: control.Outline, Icon: outlined.Refresh()}).
		Disabled(disabled).Style(s.When(disabled, s.Opacity(.5))).OnClick(reset)
	var err error
	key := p.popupKey("reset")
	if p.native {
		err = desktop.NativeTooltip(host, key, trigger, "Reset", desktop.TooltipProps{})
	} else {
		err = desktop.Tooltip(host, key, trigger, "Reset", desktop.TooltipProps{})
	}
	if err != nil {
		p.popupError = err.Error()
	}
}
