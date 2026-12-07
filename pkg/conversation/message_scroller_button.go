package conversation

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// MessageScrollerButton jumps to the appropriate edge of the transcript.
func MessageScrollerButton(state *MessageScrollerState, p MessageScrollerButtonProps, content ...func()) ui.Element {
	start := p.Direction == MessageScrollerStart
	active := func() bool {
		edges := state.Scrollable()
		if start {
			return edges.Start
		}
		return edges.End
	}
	label := p.Label
	if label == "" {
		if start {
			label = "Scroll to start"
		} else {
			label = "Scroll to end"
		}
	}
	tokens := theme.TokensReader()
	t := ui.Untrack(tokens)
	inactive := func() bool { return !active() }
	button := control.Button("", control.ButtonProps{Variant: control.Secondary, Size: control.IconSmall, Label: label}).
		Style(style.Position(style.Absolute), style.Left(style.Percent(50)), style.TranslatePercent(-50, 0),
			style.Background(t.Background), style.TextColor(t.Foreground), style.BorderWidth(1), style.BorderColor(t.Border),
			style.Hover(style.Background(t.Muted)), style.Pressed(style.Background(t.Muted)), style.Dynamic(func() style.Attr {
				t := tokens()
				if t.DisableFocusRings {
					return style.Attr{}
				}
				return style.Focused(style.BorderColor(t.Ring))
			})).
		Disabled(inactive).DimDisabled(false).IgnoreInput(inactive).AccessHidden(inactive)
	dy := float32(32)
	if start {
		button.Style(style.Top(16))
		dy = -dy
	} else {
		button.Style(style.Bottom(16))
	}
	button.Style(style.When(inactive, style.Y(dy), style.Scale(.95), style.Opacity(0)),
		motion.Feedback(ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}, Pose: true, Opacity: true, Colors: true}))
	button.Children(func() {
		if len(content) > 0 && content[0] != nil {
			content[0]()
			return
		}
		icon := ui.Icon(messageScrollerArrowDownIcon()).Style(style.Width(16), style.Height(16)).IgnoreInput(true).AccessHidden(true)
		if start {
			icon.Style(style.Rotate(180))
		}
	})
	button.OnClick(func() {
		if p.OnClick != nil && !p.OnClick() {
			return
		}
		opts := MessageScrollerScrollOptions{Smooth: !p.Instant}
		if start {
			state.ScrollToStart(opts)
		} else {
			state.ScrollToEnd(opts)
		}
		state.viewport.Focus()
	})
	return button
}
