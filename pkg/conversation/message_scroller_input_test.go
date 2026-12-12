package conversation

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMessageScrollerCompoundButtonsNativeFocusAXAndPreventDefault(t *testing.T) {
	var s MessageScrollerState
	zero := float32(0)
	prevent := true
	calls := 0
	r := ui.NewTesterWith(func() {
		MessageScrollerWith(&s, MessageScrollerProviderProps{AutoScroll: true, DefaultScrollPosition: MessageScrollerStart}, func() {
			MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
				MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero, Label: "Transcript"}, func() {
					for i := 0; i < 8; i++ {
						MessageScrollerItem(&s, MessageScrollerItemProps{ID: fmt.Sprint(i)}, func() { ui.Text(fmt.Sprint(i)).Style(style.Height(80)) })
					}
				})
			})
			MessageScrollerButton(&s, MessageScrollerButtonProps{Direction: MessageScrollerStart, Instant: true})
			MessageScrollerButton(&s, MessageScrollerButtonProps{Instant: true, OnClick: func() bool { calls++; return !prevent }})
		})
	}, 320, 200, ui.TesterOptions{ReduceMotion: true})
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
	if calls != 1 || s.Scroll.Y() != 0 {
		t.Fatalf("prevent calls%v y%v", calls, s.Scroll.Y())
	}
	prevent = false
	if err := r.Click("Scroll to end"); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || s.Scroll.Y() != 440 || !s.viewport.Focused() {
		t.Fatalf("click calls%v y%v viewportfocus%v", calls, s.Scroll.Y(), s.viewport.Focused())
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
			r, _ := scrollerFixture(t, &s, &messages, &p)
			r.SetPreferences(ui.Preferences{})
			if !s.ScrollToEnd(MessageScrollerScrollOptions{Smooth: true}) {
				t.Fatal("end request rejected")
			}
			r.Frame()
			r.Advance(50 * time.Millisecond)
			if s.Scroll.Y() <= 0 || s.Scroll.Y() >= 2200 || !s.Scroll.Scrolling() {
				t.Fatalf("not a real native glide y=%v moving=%v", s.Scroll.Y(), s.Scroll.Scrolling())
			}
			switch action {
			case "wheel":
				r.Scroll(ui.Point{X: 100, Y: 100}, 0, -50)
				if s.Mode() != MessageScrollerFree {
					t.Fatalf("wheel retained mode%v", s.Mode())
				}
				y := s.Scroll.Y()
				r.Advance(time.Second)
				r.Frame()
				if math.Abs(float64(s.Scroll.Y()-y)) > .5 || s.Scroll.Scrolling() {
					t.Fatalf("wheel did not cancel y%v→%v moving%v", y, s.Scroll.Y(), s.Scroll.Scrolling())
				}
			case "key":
				s.viewport.Focus()
				r.Frame()
				r.Key(0, ui.KeyHome)
				if s.Scroll.Y() != 0 || s.Scroll.Scrolling() || s.Mode() != MessageScrollerFree {
					t.Fatalf("Home y%v moving%v mode%v", s.Scroll.Y(), s.Scroll.Scrolling(), s.Mode())
				}
			case "reduce":
				r.SetPreferences(ui.Preferences{ReduceMotion: true})
				if s.Scroll.Y() != 2200 || s.Scroll.Scrolling() {
					t.Fatalf("running reduce y%v moving%v", s.Scroll.Y(), s.Scroll.Scrolling())
				}
			case "reduce-with-new-command":
				if !s.ScrollToMessage("message-3", MessageScrollerScrollOptions{Smooth: true}) {
					t.Fatal("replacement target rejected")
				}
				r.SetPreferences(ui.Preferences{ReduceMotion: true})
				if s.Scroll.Y() != 240 || s.Scroll.Scrolling() {
					t.Fatalf("reduced motion restored the superseded target: y=%v moving=%v", s.Scroll.Y(), s.Scroll.Scrolling())
				}
			case "hidden":
				r.SetWindowHidden(true)
				r.Advance(time.Second)
				r.SetWindowHidden(false)
				r.Frame()
				r.Advance(time.Second)
				if s.Scroll.Y() != 2200 || s.Scroll.Scrolling() {
					t.Fatalf("resume y%v moving%v", s.Scroll.Y(), s.Scroll.Scrolling())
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
	r, publish := scrollerFixture(t, &transcript, &messages, &props)
	start := transcript.Scroll.Y()
	if start == 0 || transcript.Mode() != MessageScrollerAnchored {
		t.Fatalf("fixture did not start at the turn anchor: y=%g mode=%v", start, transcript.Mode())
	}
	r.Touch(1, ui.TouchBegan, ui.Point{X: 100, Y: 80})
	r.FingerDown(ui.Point{X: 100, Y: 80})
	if transcript.Mode() != MessageScrollerAnchored {
		t.Fatal("landing a finger released the anchor before movement")
	}
	r.Touch(1, ui.TouchMoved, ui.Point{X: 100, Y: 110})
	if transcript.Mode() != MessageScrollerFree {
		t.Fatalf("touch motion left the turn anchored: mode=%v", transcript.Mode())
	}
	r.FingerMove(ui.Point{X: 100, Y: 110})
	r.Touch(1, ui.TouchMoved, ui.Point{X: 100, Y: 145})
	r.FingerMove(ui.Point{X: 100, Y: 145})
	r.Advance(120 * time.Millisecond)
	r.Touch(1, ui.TouchEnded, ui.Point{X: 100, Y: 145})
	r.FingerUp(ui.Point{X: 100, Y: 145})
	read := transcript.Scroll.Y()
	if read >= start {
		t.Fatal("native finger scrolling did not move the viewport")
	}
	messages[len(messages)-1].height += 120
	publish()
	r.Frame()
	r.Frame()
	if transcript.Mode() != MessageScrollerFree || transcript.Scroll.Y() != read {
		t.Fatalf("streamed content pulled the reader back toward the anchor: y=%g mode=%v", transcript.Scroll.Y(), transcript.Mode())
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
	var nested ui.ScrollState = *ui.NewScrollState()
	r := ui.NewTester(func() {
		MessageScrollerWith(&transcript, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func() {
			MessageScrollerViewport(&transcript, MessageScrollerViewportProps{}, func() {
				MessageScrollerContent(&transcript, MessageScrollerContentProps{}, func() {
					MessageScrollerItem(&transcript, MessageScrollerItemProps{ID: "nested"}, func() {
						ui.ScrollView().Style(style.Width(style.Fill), style.Height(520)).TrackScroll(&nested).Role(ui.RoleRegion).Label("Attachment details").Children(func() {
							ui.Box().Style(style.Height(800), style.NoShrink(true))
						})
					})
					MessageScrollerItem(&transcript, MessageScrollerItemProps{ID: "result"}, func() { ui.Text("Result").Style(style.Height(900)) })
				})
			})
		})
	}, 320, 200)
	if !transcript.ScrollToMessage("result", MessageScrollerScrollOptions{Smooth: true}) {
		t.Fatal("message jump rejected")
	}
	r.Frame()
	r.Advance(45 * time.Millisecond)
	y := transcript.Scroll.Y()
	if !transcript.Scroll.Scrolling() || y <= 0 || y >= 250 {
		t.Fatalf("expected a running jump over the nested viewport: y=%v moving=%v", y, transcript.Scroll.Scrolling())
	}
	if device == "touch" {
		r.Touch(1, ui.TouchBegan, ui.Point{X: 80, Y: 80})
		r.FingerDown(ui.Point{X: 80, Y: 80})
		y = transcript.Scroll.Y()
		r.Touch(1, ui.TouchMoved, ui.Point{X: 80, Y: 50})
		if transcript.Mode() != MessageScrollerFree || transcript.Scroll.Scrolling() {
			t.Fatalf("touch contact did not stop the jump before nested scrolling: mode=%v moving=%v", transcript.Mode(), transcript.Scroll.Scrolling())
		}
		r.FingerMove(ui.Point{X: 80, Y: 50})
		r.Touch(1, ui.TouchMoved, ui.Point{X: 80, Y: 10})
		r.FingerMove(ui.Point{X: 80, Y: 10})
		// Hold before release so this measures the completed pan.
		r.Advance(120 * time.Millisecond)
		r.Touch(1, ui.TouchEnded, ui.Point{X: 80, Y: 10})
		r.FingerUp(ui.Point{X: 80, Y: 10})
	} else {
		r.Scroll(ui.Point{X: 80, Y: 80}, 0, 40)
	}
	if nested.Y() != 40 || transcript.Mode() != MessageScrollerFree {
		t.Fatalf("native %s did not reach nested content or release jump mode: child=%v mode=%v", device, nested.Y(), transcript.Mode())
	}
	r.Advance(time.Second)
	if transcript.Scroll.Scrolling() || math.Abs(float64(transcript.Scroll.Y()-y)) > .5 {
		t.Fatalf("interrupted transcript kept gliding from %v to %v", y, transcript.Scroll.Y())
	}
	if !transcript.ScrollToEnd(MessageScrollerScrollOptions{Smooth: true}) {
		t.Fatal("a new jump was rejected after the interruption")
	}
	r.Frame()
	r.Advance(2 * time.Second)
	if transcript.Scroll.Scrolling() || math.Abs(float64(transcript.Scroll.Y()-transcript.Scroll.MaxY())) > .5 || nested.Y() != 40 {
		t.Fatalf("new jump failed to reach the end without moving the child: y=%v max=%v child=%v", transcript.Scroll.Y(), transcript.Scroll.MaxY(), nested.Y())
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerCompoundEditorSelectionIMEAndKeyedReorder(t *testing.T) {
	var s MessageScrollerState
	zero := float32(0)
	ids := ui.NewSignalFunc([]string{"one", "two", "three"}, slices.Equal)
	text := ui.NewSignal("original")
	var selectionScope ui.Element
	var editor ui.Element
	r := ui.NewTesterWith(func() {
		MessageScrollerWith(&s, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func() {
			MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
				MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero}, func() {
					ui.For(ids, func(id string) string { return id }, func(id string) {
						MessageScrollerItem(&s, MessageScrollerItemProps{ID: id}, func() {
							if id == "two" {
								ui.TextInput(text).Label("Message editor").Ref(&editor).Style(style.Height(50))
							} else {
								row := ui.Column().Selectable().Children(func() { ui.Text(id).Style(style.Height(50)) })
								if id == "one" {
									selectionScope = row
								}
							}
						})
					})
				})
			})
		})
	}, 320, 200, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Message editor"); err != nil {
		t.Fatal(err)
	}
	r.Key(ui.Cmd, ui.KeyA)
	r.Compose("中文", 2)
	ids.Set([]string{"three", "two", "one"})
	r.Frame()
	if !editor.Focused() {
		t.Fatal("stable message lost native editor focus")
	}
	r.Type("替换")
	if text.Get() != "替换" {
		t.Fatalf("keyed native selection/IME lost: %q", text.Get())
	}
	if err := r.Click("one"); err != nil {
		t.Fatal(err)
	}
	row, _ := r.Find("one")
	r.Press(ui.Point{X: row.X + 2, Y: row.Y + 8}, 0)
	r.MoveTo(ui.Point{X: row.X + 30, Y: row.Y + 8})
	r.Release(ui.Point{X: row.X + 30, Y: row.Y + 8})
	if parts := selectionScope.SelectedTexts(); len(parts) == 0 || parts[0].End <= parts[0].Start {
		t.Fatalf("native message text selection absent %+v", parts)
	}
	scrollerIdle(t, r)
}
