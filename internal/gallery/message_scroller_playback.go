package gallery

import (
	"fmt"
	"math"
	"regexp"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type scrollerPlayback struct {
	ready   bool
	shown   int
	cut     map[int]string
	started time.Time
	offsets [][]int
	partial string
	preset  string
	peek    float64
	role    string
	files   controlCompoundMenu

	enterID, enterPreset string
	entered              time.Time
}

type scrollerScript struct {
	scrollerCard
	rows                    []scrollerSourceRow
	resetLabel              string
	emptyTitle, emptyDetail string
	initial                 int
	tick                    time.Duration
	pause                   []time.Duration
}

var scrollerScripts = map[string]scrollerScript{
	"demo": {
		scrollerCard: scrollerCard{title: "New Chat", description: "How can I help you today?", caption: "Demo is read only. Press send to send messages."},
		rows:         scrollerDemoRows, resetLabel: "Reset conversation", emptyTitle: "Morning, shadcn!",
		emptyDetail: "What are we working on today? Press send to start a new conversation", tick: 20 * time.Millisecond,
	},
	"streaming": {
		scrollerCard: scrollerCard{title: "Streaming Messages", description: "Auto-scroll follows the live edge of the conversation.", caption: "Streaming is simulated. `autoScroll` is enabled."},
		rows:         scrollerDemoRows, resetLabel: "Reset stream", emptyTitle: "Ready to Stream",
		emptyDetail: "Press send to stream a scripted launch summary.", tick: 20 * time.Millisecond,
	},
	"previous-context": {
		scrollerCard: scrollerCard{title: "Keeping Context Visible", description: "New turns keep part of the previous reply in view.", caption: "Adjust the slider and send. Observe the previous message peak"},
		rows:         scrollerDemoRows, resetLabel: "Reset context example", initial: 2, tick: 35 * time.Millisecond,
	},
	"animation": {
		scrollerCard: scrollerCard{title: "Animation", description: "Choose how user messages are animated when they are added to the conversation.", caption: "Select an animation then click send to see it in action."},
		rows:         scrollerAnimationRows, resetLabel: "Reset animated messages", emptyTitle: "No Messages Yet",
		emptyDetail: "Click the button below to send the first message.", tick: 15 * time.Millisecond,
	},
	"create-chat": {
		scrollerCard: scrollerCard{title: "How can I help you today?"},
		rows:         scrollerCreateRows, tick: 10 * time.Millisecond,
		pause: []time.Duration{2 * time.Second, 2 * time.Second, 2 * time.Second, time.Second},
	},
}

var scrollerWord = regexp.MustCompile(`\S+\s*|\s+`)

func (p *scrollerPlayback) reset(shown int) {
	p.ready, p.shown, p.cut = true, shown, nil
	p.started, p.entered, p.partial, p.enterID = time.Time{}, time.Time{}, "", ""
}

func (p *scrollerPlayback) next(c *ui.Context, rows []scrollerSourceRow, preset string, stream bool) {
	if p.shown >= len(rows) || !p.started.IsZero() {
		return
	}
	row := rows[p.shown]
	p.shown++
	if row.user && preset != "" && !motion.Reduced(c) {
		p.enterID, p.enterPreset, p.entered = row.id, preset, c.Now()
	}
	if stream {
		p.started, p.partial = c.Now(), ""
	}
	c.Invalidate()
}

func (p *scrollerPlayback) advance(c *ui.Context, script scrollerScript) string {
	const ready = "ready"
	if p.started.IsZero() {
		return ready
	}
	pause := time.Second
	if script.pause != nil {
		pause = script.pause[p.shown/2]
	}
	elapsed := c.Now().Sub(p.started) - pause
	if elapsed < 0 {
		c.After(-elapsed)
		return "submitted"
	}
	if p.offsets == nil {
		p.offsets = make([][]int, len(script.rows))
	}
	points := p.offsets[p.shown]
	if points == nil {
		for _, match := range scrollerWord.FindAllStringIndex(script.rows[p.shown].text, -1) {
			points = append(points, match[1])
		}
		p.offsets[p.shown] = points
	}
	count := int(elapsed / script.tick)
	if count >= len(points) {
		p.shown++
		p.started, p.partial = time.Time{}, ""
		return ready
	}
	if count > 0 {
		p.partial = script.rows[p.shown].text[:points[count-1]]
	}
	c.After(script.tick - elapsed%script.tick)
	return "streaming"
}

func (p *scrollerPlayback) stop() {
	if p.started.IsZero() {
		return
	}
	if p.cut == nil {
		p.cut = make(map[int]string)
	}
	p.cut[p.shown] = p.partial
	p.shown++
	p.started, p.partial = time.Time{}, ""
}

func (p *scrollerPlayback) visible(rows []scrollerSourceRow, thinking bool) []scrollerSourceRow {
	visible := make([]scrollerSourceRow, 0, p.shown+1)
	for i, row := range rows[:p.shown] {
		if part, stopped := p.cut[i]; stopped {
			if part == "" {
				continue
			}
			row.text = part
		}
		visible = append(visible, row)
	}
	if p.partial != "" {
		row := rows[p.shown]
		row.text = p.partial
		visible = append(visible, row)
	} else if thinking {
		visible = append(visible, scrollerSourceRow{id: "thinking", text: "Thinking..."})
	}
	return visible
}

func (p *scrollerCompositionPreviewState) playbackCard(c *ui.Context, host *desktop.Host, d *scrollerRecipeDraft) {
	if p.recipe == "anchoring" {
		p.anchoringCard(c, host, d)
		return
	}
	script, ok := scrollerScripts[p.recipe]
	if !ok {
		return
	}
	play := &d.playback
	if !play.ready {
		play.reset(script.initial)
		play.peek, play.preset = 64, "fade"
	}
	status := play.advance(c, script)
	busy := status != "ready"
	create, previous, animation := p.recipe == "create-chat", p.recipe == "previous-context", p.recipe == "animation"
	layout := script.scrollerCard
	layout.action = func(child *ui.Context) {
		disabled := busy || play.shown == 0 && p.recipe != "demo"
		p.resetButton(child, host, script.resetLabel, disabled, func() {
			play.reset(script.initial)
			if previous {
				play.peek = 64
			}
			d.resetScroll()
		})
	}
	if create {
		layout.description, layout.action = "Status: "+status, nil
	}
	layout.content = func(child *ui.Context) {
		if play.shown == 0 && script.emptyTitle != "" {
			scrollerEmpty(child, script.emptyTitle, script.emptyDetail)
			return
		}
		t := scrollerReadingTranscript(play.visible(script.rows, create && status == "submitted"))
		t.busy = busy
		t.provider.AutoScroll = p.recipe == "streaming"
		if previous {
			margin, peek := float32(24), float32(play.peek)
			t.provider.ScrollMargin, t.provider.ScrollPreviousItemPeek = &margin, &peek
		}
		if create {
			t.userFace, t.assistantFace = conversation.Primary, conversation.Muted
		}
		t.rowBody = func(item *ui.Context, row scrollerSourceRow) {
			if row.id == "thinking" {
				markerRecipeSpinner(item, row.text, conversation.MarkerProps{Busy: true})
				return
			}
			if create {
				align, face := conversation.Start, t.assistantFace
				if row.user {
					align, face = conversation.End, t.userFace
				}
				messageRecipeRow(item, row.text, align, face, nil, nil)
				return
			}
			play.paintRow(item, row, t.userFace, t.assistantFace)
		}
		d.transcript(child, t)
	}
	layout.footer = func(child *ui.Context) {
		if animation {
			ui.Row(child).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
				p.choose(child, host, scrollerRecipeKey+"-preset", &play.preset, "Animation preset", scrollerAnimationChoices).Basis(0).Grow(1)
				scrollerSend(child, "Send Message", busy || play.shown == len(script.rows), func() {
					play.next(child, script.rows, play.preset, true)
				})
			})
			return
		}
		p.composer(child, host, play, script, busy, create, previous)
	}
	layout.view(c)
}

func scrollerEmpty(c *ui.Context, title, detail string) {
	padding := float32(16)
	display.Empty(c, display.EmptyProps{Title: title, Description: detail, Icon: outlined.ChatBubble(), MediaVariant: display.EmptyMediaIcon, Padding: &padding}).
		Fill().Justify(ui.Center)
}

func scrollerSend(c *ui.Context, label string, disabled bool, send func()) {
	if control.Button(c, "", control.ButtonProps{Label: label, Size: control.Icon, Icon: outlined.ArrowUpward(), Disabled: disabled}).Clicked() {
		send()
	}
}

func (p *scrollerCompositionPreviewState) anchoringCard(c *ui.Context, host *desktop.Host, d *scrollerRecipeDraft) {
	play := &d.playback
	if !play.ready {
		play.reset(0)
		play.role = "user"
	}
	scrollerCard{
		title: "Anchoring Turns", description: "Choose which role settles near the top edge.",
		caption: "Toggle the anchor role, then send messages to compare where turns settle.",
		action: func(child *ui.Context) {
			p.resetButton(child, host, "Reset anchored turns", play.shown == 0, func() { play.reset(0); d.resetScroll() })
		},
		content: func(child *ui.Context) {
			if play.shown == 0 {
				scrollerEmpty(child, "No anchored messages yet", "Send the first message to see the selected role anchor.")
				return
			}
			rows := play.visible(scrollerAnchoringRows, false)
			for i := range rows {
				rows[i].anchor = rows[i].user == (play.role == "user")
			}
			t := scrollerReadingTranscript(rows)
			t.rowBody = func(item *ui.Context, row scrollerSourceRow) { play.paintRow(item, row, t.userFace, t.assistantFace) }
			d.transcript(child, t)
		},
		footer: func(child *ui.Context) {
			ui.Row(child).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
				selected := []string{play.role}
				control.ToggleGroup(child, &selected, control.ToggleGroupProps{
					Label: "Select scroll anchor role", Size: control.Small,
					Items: []control.Option{{Value: "user", Label: "User"}, {Value: "assistant", Label: "Assistant"}},
					ItemStyle: func(button ui.Element, option control.Option, _ bool) {
						button.Label("Anchor " + option.Value + " messages")
					},
					OnValueChange: func(next []string) {
						if len(next) > 0 && next[0] != play.role {
							play.role = next[0]
							play.reset(0)
							d.resetScroll()
							child.Invalidate()
						}
					},
				})
				ui.Box(child).Grow(1)
				scrollerSend(child, "Send Message", play.shown == len(scrollerAnchoringRows), func() {
					play.next(child, scrollerAnchoringRows, "slide-up", false)
				})
			})
		},
	}.view(c)
}

func (p *scrollerCompositionPreviewState) composer(c *ui.Context, host *desktop.Host, play *scrollerPlayback, script scrollerScript, busy, create, previous bool) {
	next := play.shown
	if busy {
		next++
	}
	prompt := ""
	if next < len(script.rows) {
		prompt = script.rows[next].text
	} else if !create {
		prompt = "No messages queued. Reset the conversation."
		if p.recipe == "streaming" {
			prompt = "No messages queued. Reset the stream."
		}
	}
	control.InputGroup(c, control.InputGroupProps{BlockEnd: func() {
		if !create {
			p.filesMenu(c, host, play)
			if previous {
				ui.Row(c).Width(112).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("%.0fpx", play.peek)).FontSize(12).Shrink(0)
					control.Slider(c, &play.peek, control.SliderProps{Min: 64, Max: 128, Step: 1, Label: "Previous context peek", Disabled: busy}).Basis(0).Grow(1)
				})
			}
		}
		ui.Box(c).Grow(1)
		if create && busy {
			if control.InputGroupButton(c, "", control.ButtonProps{Label: "Stop", Size: control.IconSmall, Variant: control.Outline, Icon: outlined.StopCircle()}).Clicked() {
				play.stop()
				c.Invalidate()
			}
		} else if control.InputGroupButton(c, "", control.ButtonProps{Label: "Send", Size: control.IconSmall, Icon: outlined.ArrowUpward(), Disabled: busy || next >= len(script.rows)}).Clicked() {
			preset := "slide-up"
			if create {
				preset = ""
			}
			play.next(c, script.rows, preset, true)
		}
	}}, func() ui.Element {
		if create {
			if busy {
				prompt = ""
			}
			return control.Textarea(c.Key(next), &prompt, control.TextareaProps{
				Label: "Queued message", Placeholder: "Ask me anything...", ReadOnly: true, Rows: 1,
			}).FontSize(14).Height(40).MinHeight(40).PaddingY(10)
		}
		text := ui.Text(c, prompt).FillWidth().Height(56).Padding(10, 12).FontSize(14).LineHeight(1.4).MaxLines(2)
		if busy || next >= len(script.rows) {
			text.TextColor(theme.TokensOf(c).MutedForeground)
		}
		return text
	})
}

func (p *scrollerCompositionPreviewState) filesMenu(c *ui.Context, host *desktop.Host, play *scrollerPlayback) {
	label := "Add files"
	_, err := play.files.popup(c, host, p.native, scrollerRecipeKey+"-files", desktop.MenuProps{
		Label: label, Width: 176, Placement: mygo.PlacementTopStart, Items: []overlay.MenuItem{
			{Key: "files", Label: "Add Photos & Files", Icon: outlined.AttachFile()}, {Separator: true},
			{Key: "image", Label: "Create Image", Icon: outlined.Image()},
			{Key: "research", Label: "Deep Research", Icon: outlined.TravelExplore()},
			{Key: "web", Label: "Web Search", Icon: outlined.Language()},
		},
	}, func(button ui.Element) {
		control.StyleButton(c, button, "", control.ButtonProps{Label: label, Variant: control.Outline, Size: control.IconSmall, Icon: outlined.Add()})
	})
	if err != nil {
		p.popupError = err.Error()
	}
}

var scrollerAnimationChoices = []control.Option{
	{Value: "fade", Label: "Fade"}, {Value: "slide-up", Label: "Slide Up"}, {Value: "slide-side", Label: "Slide Side"},
	{Value: "pop", Label: "Pop"}, {Value: "spring-bounce", Label: "Spring Bounce"},
	{Value: "blur-fade", Label: "Blur Fade"}, {Value: "scale-fade", Label: "Scale Fade"},
}

type scrollerEntrance struct {
	duration           time.Duration
	x, y, scale, blur  float32
	stiffness, damping float64
	trailing           bool
}

var scrollerEntrances = map[string]scrollerEntrance{
	"fade":          {duration: 220 * time.Millisecond},
	"slide-up":      {duration: 260 * time.Millisecond, y: 10},
	"slide-side":    {duration: 280 * time.Millisecond, x: 18},
	"pop":           {duration: 400 * time.Millisecond, y: 6, scale: .06, stiffness: 500, damping: 34, trailing: true},
	"spring-bounce": {duration: 440 * time.Millisecond, y: 12, scale: .04, stiffness: 520, damping: 30},
	"blur-fade":     {duration: 280 * time.Millisecond, y: 6, blur: 4},
	"scale-fade":    {duration: 240 * time.Millisecond, scale: .02},
}

var scrollerSlideEase = ui.CubicBezier(.16, 1, .3, 1)
var scrollerFadeEase = ui.CubicBezier(0, 0, .58, 1)

func (p *scrollerPlayback) paintRow(c *ui.Context, row scrollerSourceRow, userFace, assistantFace conversation.BubbleVariant) {
	enter := scrollerEntrances[p.enterPreset]
	elapsed := c.Now().Sub(p.entered)
	if p.enterID != row.id || elapsed >= enter.duration || motion.Reduced(c) {
		scrollerMessage(c, row, userFace, assistantFace)
		return
	}
	c.After(min(16*time.Millisecond, enter.duration-elapsed))
	fraction := float32(elapsed) / float32(enter.duration)
	progress := scrollerFadeEase(fraction)
	if enter.x != 0 || p.enterPreset == "slide-up" {
		progress = scrollerSlideEase(fraction)
	}
	if enter.stiffness != 0 {
		// Underdamped response using the source's mass, stiffness and damping.
		const mass = .7
		rate := enter.damping / (2 * mass)
		omega := math.Sqrt(enter.stiffness/mass - rate*rate)
		t := elapsed.Seconds()
		progress = float32(1 - math.Exp(-rate*t)*(math.Cos(omega*t)+rate/omega*math.Sin(omega*t)))
	}
	remaining := 1 - progress
	layer := ui.Column(c).FillWidth().MinWidth(0).Opacity(max(0, min(1, progress))).
		Translate(enter.x*remaining, enter.y*remaining).Scale(1-enter.scale*remaining, 1-enter.scale*remaining)
	if enter.trailing {
		layer.TransformOrigin(1, 1)
	}
	if enter.blur > 0 {
		layer.Blur(enter.blur * remaining)
	}
	layer.Children(func() { scrollerMessage(c, row, userFace, assistantFace) })
}
