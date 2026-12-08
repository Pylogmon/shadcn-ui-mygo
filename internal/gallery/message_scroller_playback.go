package gallery

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
	preset  *ui.Signal[string]
	peek    *ui.Signal[float64]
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

func (p *scrollerPlayback) next(rows []scrollerSourceRow, preset string, stream bool) {
	c := ui.Current()
	if p.shown >= len(rows) || !p.started.IsZero() {
		return
	}
	row := rows[p.shown]
	p.shown++
	if row.user && preset != "" && !motion.Reduced() {
		p.enterID, p.enterPreset, p.entered = row.id, preset, c.Now()
	}
	if stream {
		p.started, p.partial = c.Now(), ""
	}

}

func (p *scrollerPlayback) advance(script scrollerScript, schedule func(time.Duration)) string {
	c := ui.Current()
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
		schedule(-elapsed)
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
	schedule(script.tick - elapsed%script.tick)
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

func (p *scrollerCompositionPreviewState) playbackCard(host *desktop.Host, d *scrollerRecipeDraft) {
	recipe := p.recipe.Peek()
	if recipe == "anchoring" {
		p.anchoringCard(host, d)
		return
	}
	script, ok := scrollerScripts[recipe]
	if !ok {
		return
	}
	play, c := &d.playback, ui.Current()
	if !play.ready {
		play.reset(script.initial)
		play.peek = ui.NewSignal(float64(64))
		play.preset = ui.NewSignal("fade")
	}
	create, previous, animation := recipe == "create-chat", recipe == "previous-context", recipe == "animation"
	var timer func()
	var update func()
	stopTimer := func() {
		if timer != nil {
			timer()
			timer = nil
		}
	}
	ui.OnCleanup(stopTimer)
	advance := func() string {
		return play.advance(script, func(delay time.Duration) {
			timer = c.After(delay, func() { update() })
		})
	}
	initial := advance()
	status := ui.NewSignal(initial)
	shown := ui.NewSignal(play.shown)
	rows := ui.NewSignalFunc(play.visible(script.rows, create && initial == "submitted"), slices.Equal)
	busy := func() bool { return status.Get() != "ready" }
	update = func() {
		stopTimer()
		next := advance()
		shown.Set(play.shown)
		status.Set(next)
		rows.Set(play.visible(script.rows, create && next == "submitted"))
	}
	layout := script.scrollerCard
	layout.action = func() {
		p.resetButton(host, script.resetLabel, func() bool { return busy() || shown.Get() == 0 && recipe != "demo" }, func() {
			play.reset(script.initial)
			if previous {
				play.peek.Set(64)
			}
			d.resetScroll()
			update()
		})
	}
	if create {
		layout.descriptionSource, layout.action = func() string { return "Status: " + status.Get() }, nil
	}
	layout.content = func() {
		ui.DynamicOn(func() bool { return shown.Get() == 0 && script.emptyTitle != "" }, func(empty bool) {
			if empty {
				scrollerEmpty(script.emptyTitle, script.emptyDetail)
				return
			}
			t := scrollerReadingTranscript(nil)
			t.rowsSource, t.busy = rows.Get, busy
			t.provider.AutoScroll = recipe == "streaming"
			if previous {
				margin := float32(24)
				t.provider.ScrollMargin = &margin
				t.provider.ScrollPreviousItemPeekSource = func() float32 { return float32(play.peek.Get()) }
			}
			if create {
				t.userFace, t.assistantFace = conversation.Primary, conversation.Muted
			}
			t.rowBody = func(row scrollerSourceRow) {
				if row.id == "thinking" {
					markerRecipeSpinner(row.text, conversation.MarkerProps{Busy: true})
					return
				}
				if create {
					align, face := conversation.Start, t.assistantFace
					if row.user {
						align, face = conversation.End, t.userFace
					}
					messageRecipeRow(row.text, align, face, nil, nil)
					return
				}
				play.paintRow(row, t.userFace, t.assistantFace)
			}
			d.transcript(t)
		})
	}
	layout.footer = func() {
		if animation {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
				p.choose(host, p.popupKey("preset"), play.preset, "Animation preset", scrollerAnimationChoices).Style(s.Basis(0), s.Grow(1))
				scrollerSend("Send Message", func() bool { return busy() || shown.Get() >= len(script.rows) }, func() {
					play.next(script.rows, play.preset.Peek(), true)
					update()
				})
			})
			return
		}
		p.composer(host, play, script, shown, busy, create, previous, update)
	}
	layout.view()
}

func scrollerEmpty(title, detail string) {
	padding := float32(16)
	display.Empty(display.EmptyProps{Title: title, Description: detail, Icon: outlined.ChatBubble(), MediaVariant: display.EmptyMediaIcon, Padding: &padding}).
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center))
}

func scrollerSend(label string, disabled func() bool, send func()) {
	control.Button("", control.ButtonProps{Label: label, Size: control.Icon, Icon: outlined.ArrowUpward()}).
		Disabled(disabled).Style(s.When(disabled, s.Opacity(.5))).OnClick(send)
}

func (p *scrollerCompositionPreviewState) anchoringCard(host *desktop.Host, d *scrollerRecipeDraft) {
	play := &d.playback
	if !play.ready {
		play.reset(0)
		play.role = "user"
	}
	shown := ui.NewSignal(play.shown)
	reset := func() {
		play.reset(0)
		d.resetScroll()
		shown.Set(0)
	}
	scrollerCard{
		title: "Anchoring Turns", description: "Choose which role settles near the top edge.",
		caption: "Toggle the anchor role, then send messages to compare where turns settle.",
		action: func() {
			p.resetButton(host, "Reset anchored turns", func() bool { return shown.Get() == 0 }, reset)
		},
		content: func() {
			ui.DynamicOn(func() bool { return shown.Get() == 0 }, func(empty bool) {
				if empty {
					scrollerEmpty("No anchored messages yet", "Send the first message to see the selected role anchor.")
					return
				}
				t := scrollerReadingTranscript(nil)
				t.rowsSource = func() []scrollerSourceRow {
					rows := slices.Clone(scrollerAnchoringRows[:shown.Get()])
					for i := range rows {
						rows[i].anchor = rows[i].user == (play.role == "user")
					}
					return rows
				}
				t.rowBody = func(row scrollerSourceRow) { play.paintRow(row, t.userFace, t.assistantFace) }
				d.transcript(t)
			})
		},
		footer: func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
				selected := newSignalValue([]string{play.role})
				control.ToggleGroup(selected, control.ToggleGroupProps{
					Label: "Select scroll anchor role", Size: control.Small,
					Items: []control.Option{{Value: "user", Label: "User"}, {Value: "assistant", Label: "Assistant"}},
					ItemStyle: func(button ui.Element, option control.Option, _ func() bool) {
						button.Label("Anchor " + option.Value + " messages")
					},
					OnValueChange: func(next []string) {
						if len(next) > 0 && next[0] != play.role {
							play.role = next[0]
							reset()
						}
					},
				})
				ui.Box().Style(s.Grow(1))
				scrollerSend("Send Message", func() bool { return shown.Get() >= len(scrollerAnchoringRows) }, func() {
					play.next(scrollerAnchoringRows, "slide-up", false)
					shown.Set(play.shown)
				})
			})
		},
	}.view()
}

func (p *scrollerCompositionPreviewState) composer(host *desktop.Host, play *scrollerPlayback, script scrollerScript, shown *ui.Signal[int], busy func() bool, create, previous bool, update func()) {
	recipe := p.recipe.Peek()
	prompt := ui.NewSignal("")
	ui.Watch(func() string {
		next := shown.Get()
		if busy() {
			if create {
				return ""
			}
			next++
		}
		if next < len(script.rows) {
			return script.rows[next].text
		}
		if recipe == "streaming" {
			return "No messages queued. Reset the stream."
		}
		if !create {
			return "No messages queued. Reset the conversation."
		}
		return ""
	}, func(text, _ string) { prompt.Set(text) })
	disabled := func() bool { return busy() || shown.Get() >= len(script.rows) }
	control.InputGroup(control.InputGroupProps{BlockEnd: func() {
		if !create {
			p.filesMenu(host, play)
			if previous {
				ui.Row().Style(s.Width(112), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%.0fpx", play.peek.Get()) }).Style(s.FontSize(12), s.NoShrink(true))
					control.Slider(play.peek, control.SliderProps{Min: 64, Max: 128, Step: 1, Label: "Previous context peek", DisabledSource: busy}).Style(s.Basis(0), s.Grow(1))
				})
			}
		}
		ui.Box().Style(s.Grow(1))
		ui.DynamicOn(func() bool { return create && busy() }, func(stoppable bool) {
			if stoppable {
				control.InputGroupButton("", control.ButtonProps{Label: "Stop", Size: control.IconSmall, Variant: control.Outline, Icon: outlined.StopCircle()}).OnClick(func() {
					play.stop()
					update()
				})
				return
			}
			control.InputGroupButton("", control.ButtonProps{Label: "Send", Size: control.IconSmall, Icon: outlined.ArrowUpward()}).
				Disabled(disabled).Style(s.When(disabled, s.Opacity(.5))).OnClick(func() {
				preset := "slide-up"
				if create {
					preset = ""
				}
				play.next(script.rows, preset, true)
				update()
			})
		})
	}}, func() ui.Element {
		if create {
			return control.Textarea(prompt, control.TextareaProps{
				Label: "Queued message", Placeholder: "Ask me anything...", ReadOnly: true, Rows: 1,
			}).Style(s.FontSize(14), s.Height(40), s.MinHeight(40), s.Padding(10, 0, 10, 0))
		}
		return ui.Text(prompt.Get).Style(s.Width(s.Fill), s.Height(56), s.Padding(10, 12), s.FontSize(14), s.LineHeight(1.4), s.MaxLines(2),
			s.When(disabled, s.TextColor(ui.Untrack(theme.TokensOf).MutedForeground)))
	})
}

func (p *scrollerCompositionPreviewState) filesMenu(host *desktop.Host, play *scrollerPlayback) {
	label := "Add files"
	err := play.files.popup(host, p.native, p.popupKey("files"), desktop.MenuProps{
		Label: label, Width: 176, Placement: mygo.PlacementTopStart, Items: []overlay.MenuItem{
			{Key: "files", Label: "Add Photos & Files", Icon: outlined.AttachFile()}, {Separator: true},
			{Key: "image", Label: "Create Image", Icon: outlined.Image()},
			{Key: "research", Label: "Deep Research", Icon: outlined.TravelExplore()},
			{Key: "web", Label: "Web Search", Icon: outlined.Language()},
		},
	}, func(button ui.Element) {
		control.StyleButton(button, "", control.ButtonProps{Label: label, Variant: control.Outline, Size: control.IconSmall, Icon: outlined.Add()})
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

func (p *scrollerPlayback) paintRow(row scrollerSourceRow, userFace, assistantFace conversation.BubbleVariant) {
	c := ui.Current()
	enter := scrollerEntrances[p.enterPreset]
	elapsed := c.Now().Sub(p.entered)
	if p.enterID != row.id || elapsed >= enter.duration || motion.Reduced() {
		scrollerMessage(row, userFace, assistantFace)
		return
	}
	fraction := ui.NewAnimated(float32(elapsed)/float32(enter.duration),
		ui.Animation{Duration: enter.duration - elapsed, Ease: ui.Linear})
	fraction.Set(1)
	progress := func() float32 {
		f := fraction.Get()
		if f >= 1 {
			return 1
		}
		if enter.stiffness != 0 {
			const mass = .7
			rate := enter.damping / (2 * mass)
			omega := math.Sqrt(enter.stiffness/mass - rate*rate)
			at := float64(f) * enter.duration.Seconds()
			return float32(1 - math.Exp(-rate*at)*(math.Cos(omega*at)+rate/omega*math.Sin(omega*at)))
		}
		if enter.x != 0 || p.enterPreset == "slide-up" {
			return scrollerSlideEase(f)
		}
		return scrollerFadeEase(f)
	}
	layer := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0),
		s.Opacity(func() float32 { return max(0, min(1, progress())) }),
		s.X(func() float32 { return enter.x * (1 - progress()) }),
		s.Y(func() float32 { return enter.y * (1 - progress()) }),
		s.Scale(func() float32 { return 1 - enter.scale*(1-progress()) }))
	if enter.trailing {
		layer.Style(s.Origin(1, 1))
	}
	layer.Children(func() { scrollerMessage(row, userFace, assistantFace) })
}
