package conversation

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestMessageScrollerCompoundButtonsNativeFocusAXAndPreventDefault(t *testing.T) {
	var s MessageScrollerState
	zero := float32(0)
	prevent := true
	calls := 0
	viewportFocused := false
	r := ui.NewTesterWith(func(c *ui.Context) {
		MessageScrollerWith(c, &s, MessageScrollerProviderProps{AutoScroll: true, DefaultScrollPosition: MessageScrollerStart}, func(c *ui.Context) {
			MessageScrollerViewport(c, MessageScrollerViewportProps{}, func(c *ui.Context) {
				MessageScrollerContent(c, MessageScrollerContentProps{Gap: &zero, Label: "Transcript"}, func(c *ui.Context) {
					for i := 0; i < 8; i++ {
						MessageScrollerItem(c, MessageScrollerItemProps{ID: fmt.Sprint(i)}, func(c *ui.Context) { ui.Text(c, fmt.Sprint(i)).Height(80) })
					}
				})
			})
			MessageScrollerButton(c.Key("start"), MessageScrollerButtonProps{Direction: MessageScrollerStart, Instant: true})
			MessageScrollerButton(c.Key("end"), MessageScrollerButtonProps{Instant: true, OnClick: func() bool { calls++; return !prevent }})
		})
		viewportFocused = s.Scroll.Handle.Focused(c)
	}, 320, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if _, ok := r.AccessByRole(ui.RoleRegion, "Messages"); !ok {
		t.Fatal("native region absent")
	}
	if _, ok := r.AccessByRole(ui.RoleLog, "Transcript"); !ok {
		t.Fatal("native log absent")
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Scroll to start"); ok {
		t.Fatal("inactive start exposed to accessibility")
	}
	end, ok := r.AccessByRole(ui.RoleButton, "Scroll to end")
	if !ok {
		t.Fatal("active end absent")
	}
	if end.Bounds.W != 32 || end.Bounds.H != 32 || end.Bounds.X != 144 || end.Bounds.Y != 152 {
		t.Fatalf("button geometry=%v", end.Bounds)
	}
	if err := r.Click("Scroll to end"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || s.Scroll.Y != 0 {
		t.Fatalf("prevent calls%v y%v", calls, s.Scroll.Y)
	}
	prevent = false
	if err := r.Click("Scroll to end"); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || s.Scroll.Y != 440 || !viewportFocused {
		t.Fatalf("click calls%v y%v viewportfocus%v", calls, s.Scroll.Y, viewportFocused)
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Scroll to end"); ok {
		t.Fatal("caught-up end still exposed")
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerCompoundSmoothInputCancellationAndRunningReducedMotion(t *testing.T) {
	for _, action := range []string{"wheel", "key", "reduce", "reduce-with-new-command", "hidden"} {
		t.Run(action, func(t *testing.T) {
			var s MessageScrollerState
			messages := scrollerRows(30)
			p := MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}
			r := scrollerFixture(t, &s, &messages, &p)
			r.SetPreferences(ui.Preferences{})
			if !s.ScrollToEnd(MessageScrollerScrollOptions{Smooth: true}) {
				t.Fatal("end request rejected")
			}
			r.Frame()
			r.Advance(50 * time.Millisecond)
			if s.Scroll.Y <= 0 || s.Scroll.Y >= 2200 || !s.Scroll.Scrolling() {
				t.Fatalf("not a real native glide y=%v moving=%v", s.Scroll.Y, s.Scroll.Scrolling())
			}
			switch action {
			case "wheel":
				r.Scroll(100, 100, 0, -50)
				if s.Mode() != MessageScrollerFree {
					t.Fatalf("wheel retained mode%v", s.Mode())
				}
				y := s.Scroll.Y
				r.Advance(time.Second)
				r.Frame()
				if math.Abs(float64(s.Scroll.Y-y)) > .5 || s.Scroll.Scrolling() {
					t.Fatalf("wheel did not cancel y%v→%v moving%v", y, s.Scroll.Y, s.Scroll.Scrolling())
				}
			case "key":
				s.Scroll.Handle.Focus()
				r.Frame()
				r.Key(0, ui.KeyHome)
				if s.Scroll.Y != 0 || s.Scroll.Scrolling() || s.Mode() != MessageScrollerFree {
					t.Fatalf("Home y%v moving%v mode%v", s.Scroll.Y, s.Scroll.Scrolling(), s.Mode())
				}
			case "reduce":
				r.SetPreferences(ui.Preferences{ReduceMotion: true})
				if s.Scroll.Y != 2200 || s.Scroll.Scrolling() {
					t.Fatalf("running reduce y%v moving%v", s.Scroll.Y, s.Scroll.Scrolling())
				}
			case "reduce-with-new-command":
				if !s.ScrollToMessage("message-3", MessageScrollerScrollOptions{Smooth: true}) {
					t.Fatal("replacement target rejected")
				}
				r.SetPreferences(ui.Preferences{ReduceMotion: true})
				if s.Scroll.Y != 240 || s.Scroll.Scrolling() {
					t.Fatalf("reduced motion restored the superseded target: y=%v moving=%v", s.Scroll.Y, s.Scroll.Scrolling())
				}
			case "hidden":
				r.SetWindowHidden(true)
				r.Advance(time.Second)
				r.SetWindowHidden(false)
				r.Frame()
				r.Advance(time.Second)
				if s.Scroll.Y != 2200 || s.Scroll.Scrolling() {
					t.Fatalf("resume y%v moving%v", s.Scroll.Y, s.Scroll.Scrolling())
				}
			}
			scrollerIdle(t, r)
		})
	}
}

func TestMessageScrollerCompoundTouchReleasesTurnAnchor(t *testing.T) {
	var transcript MessageScrollerState
	messages := scrollerRows(5)
	messages[2].anchor = true
	props := MessageScrollerProviderProps{AutoScroll: true, DefaultScrollPosition: MessageScrollerLastAnchor}
	r := scrollerFixture(t, &transcript, &messages, &props)
	start := transcript.Scroll.Y
	if start == 0 || transcript.Mode() != MessageScrollerAnchored {
		t.Fatalf("fixture did not start at the turn anchor: y=%g mode=%v", start, transcript.Mode())
	}
	r.TouchDown(1, 100, 80)
	r.FingerDown(100, 80)
	if transcript.Mode() != MessageScrollerAnchored {
		t.Fatal("landing a finger released the anchor before movement")
	}
	r.TouchMove(1, 100, 110)
	if transcript.Mode() != MessageScrollerFree {
		t.Fatalf("touch motion left the turn anchored: mode=%v", transcript.Mode())
	}
	r.FingerMove(100, 110)
	r.TouchMove(1, 100, 145)
	r.FingerMove(100, 145)
	r.TouchUp(1, 100, 145)
	r.FingerUp(100, 145)
	read := transcript.Scroll.Y
	if read >= start {
		t.Fatal("native finger scrolling did not move the viewport")
	}
	messages[len(messages)-1].height += 120
	r.Frame()
	if transcript.Mode() != MessageScrollerFree || transcript.Scroll.Y != read {
		t.Fatalf("streamed content pulled the reader back toward the anchor: y=%g mode=%v", transcript.Scroll.Y, transcript.Mode())
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerCompoundNestedScrollStopsOnlyTheTranscriptJump(t *testing.T) {
	for _, device := range []string{"wheel", "touch"} {
		t.Run(device, func(t *testing.T) { testMessageScrollerNestedScroll(t, device) })
	}
}

func testMessageScrollerNestedScroll(t *testing.T, device string) {
	t.Helper()
	var transcript MessageScrollerState
	var nested ui.ScrollState
	notes := editor.State{Buffer: editor.NewBuffer(strings.Repeat("Attachment details\n", 100)), ReadOnly: true}
	nestedY := func() float32 {
		if device == "touch" {
			return float32(notes.ScrollY())
		}
		return nested.Y
	}
	r := ui.NewTester(func(c *ui.Context) {
		MessageScrollerWith(c, &transcript, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func(c *ui.Context) {
			MessageScrollerViewport(c, MessageScrollerViewportProps{}, func(c *ui.Context) {
				MessageScrollerContent(c, MessageScrollerContentProps{}, func(c *ui.Context) {
					MessageScrollerItem(c, MessageScrollerItemProps{ID: "nested"}, func(c *ui.Context) {
						if device == "touch" {
							// This native editor takes scrolling in its input handler,
							// before MyGo passes an event to the transcript.
							editor.View(c, &notes).FillWidth().Height(520)
							return
						}
						ui.Scroll(c).FillWidth().Height(520).TrackScroll(&nested).Role(ui.RoleRegion).Label("Attachment details").Children(func() {
							ui.Box(c).Height(800).Shrink(0)
						})
					})
					MessageScrollerItem(c, MessageScrollerItemProps{ID: "result"}, func(c *ui.Context) { ui.Text(c, "Result").Height(900) })
				})
			})
		})
	}, 320, 200)
	if !transcript.ScrollToMessage("result", MessageScrollerScrollOptions{Smooth: true}) {
		t.Fatal("message jump rejected")
	}
	r.Frame()
	r.Advance(45 * time.Millisecond)
	y := transcript.Scroll.Y
	if !transcript.Scroll.Scrolling() || y <= 0 || y >= 250 {
		t.Fatalf("expected a running jump over the nested viewport: y=%v moving=%v", y, transcript.Scroll.Scrolling())
	}
	if device == "touch" {
		r.TouchDown(1, 80, 80)
		r.FingerDown(80, 80)
		y = transcript.Scroll.Y
		r.TouchMove(1, 80, 50)
		if transcript.Mode() != MessageScrollerFree || transcript.Scroll.Scrolling() {
			t.Fatalf("touch contact did not stop the jump before nested scrolling: mode=%v moving=%v", transcript.Mode(), transcript.Scroll.Scrolling())
		}
		r.FingerMove(80, 50)
		r.TouchMove(1, 80, 10)
		r.FingerMove(80, 10)
		r.TouchUp(1, 80, 10)
		r.FingerUp(80, 10)
	} else {
		r.Scroll(80, 80, 0, 40)
	}
	if nestedY() != 40 || transcript.Mode() != MessageScrollerFree {
		t.Fatalf("native %s did not reach nested content or release jump mode: child=%v mode=%v", device, nestedY(), transcript.Mode())
	}
	r.Advance(time.Second)
	if transcript.Scroll.Scrolling() || math.Abs(float64(transcript.Scroll.Y-y)) > .5 {
		t.Fatalf("interrupted transcript kept gliding from %v to %v", y, transcript.Scroll.Y)
	}
	if !transcript.ScrollToEnd(MessageScrollerScrollOptions{Smooth: true}) {
		t.Fatal("a new jump was rejected after the interruption")
	}
	r.Frame()
	r.Advance(2 * time.Second)
	if transcript.Scroll.Scrolling() || math.Abs(float64(transcript.Scroll.Y-transcript.Scroll.MaxY)) > .5 || nestedY() != 40 {
		t.Fatalf("new jump failed to reach the end without moving the child: y=%v max=%v child=%v", transcript.Scroll.Y, transcript.Scroll.MaxY, nestedY())
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerCompoundEditorSelectionIMEAndKeyedReorder(t *testing.T) {
	var s MessageScrollerState
	zero := float32(0)
	ids := []string{"one", "two", "three"}
	text := "original"
	focused := false
	selectionStart, selectionEnd := 0, 0
	var editor ui.Handle
	r := ui.NewTesterWith(func(c *ui.Context) {
		MessageScrollerWith(c, &s, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func(c *ui.Context) {
			MessageScrollerViewport(c, MessageScrollerViewportProps{}, func(c *ui.Context) {
				MessageScrollerContent(c, MessageScrollerContentProps{Gap: &zero}, func(c *ui.Context) {
					for _, id := range ids {
						MessageScrollerItem(c, MessageScrollerItemProps{ID: id}, func(c *ui.Context) {
							if id == "two" {
								ui.TextInput(c, &text).Label("Message editor").Bind(&editor).Height(50)
							} else {
								text := ui.Text(c, id).Selectable().Height(50)
								if id == "one" {
									selectionStart, selectionEnd = text.TextSelection()
								}
							}
						})
					}
				})
			})
		})
		focused = editor.Focused(c)
	}, 320, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := r.Click("Message editor"); err != nil {
		t.Fatal(err)
	}
	r.Key(ui.Cmd, ui.KeyA)
	r.Compose("中文", 2)
	ids = []string{"three", "two", "one"}
	r.Frame()
	if !focused {
		t.Fatal("stable message lost native editor focus")
	}
	r.Type("替换")
	if text != "替换" {
		t.Fatalf("keyed native selection/IME lost: %q", text)
	}
	if err := r.Click("one"); err != nil {
		t.Fatal(err)
	}
	row, _ := r.Find("one")
	r.Press(row.X+2, row.Y+20)
	r.Move(row.X+30, row.Y+20)
	r.Release(row.X+30, row.Y+20)
	if selectionEnd <= selectionStart {
		t.Fatalf("native message text selection absent %d:%d", selectionStart, selectionEnd)
	}
	scrollerIdle(t, r)
}
