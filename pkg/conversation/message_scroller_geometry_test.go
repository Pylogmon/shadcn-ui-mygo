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

func TestMessageScrollerCompoundNativeScrollbarDragAndFollowInterruption(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			var s MessageScrollerState
			messages := scrollerRows(8)
			p := MessageScrollerProviderProps{AutoScroll: true, DefaultScrollPosition: MessageScrollerStart}
			r, publish := scrollerFixture(t, &s, &messages, &p)
			if rtl {
				r.SetDirection(ui.RightToLeft)
			}
			x := float32(314)
			if rtl {
				x = 6
			}
			r.MoveTo(ui.Point{X: x, Y: 20})
			// A native thumb press must supersede an older queued command.
			s.ScrollToEnd()
			r.Press(ui.Point{X: x, Y: 20}, 0)
			if s.Scroll.Y() != 0 || s.Mode() != MessageScrollerFree {
				t.Fatalf("queued command overrode native thumb intent: y=%v mode=%v", s.Scroll.Y(), s.Mode())
			}
			r.MoveTo(ui.Point{X: x, Y: 60})
			bar := ui.Scrollbar{Box: ui.Rect{W: 320, H: 200}, View: 200, Content: 640}
			start, _ := bar.Thumb()
			want := bar.OffsetAt(start + 40)
			if math.Abs(float64(s.Scroll.Y()-want)) > .02 || s.Mode() != MessageScrollerFree {
				t.Fatalf("native drag y=%v want=%v mode=%v", s.Scroll.Y(), want, s.Mode())
			}
			r.CancelPress()
			if math.Abs(float64(s.Scroll.Y()-want)) > .02 || s.Scroll.Scrolling() {
				t.Fatalf("cancel did not retain MyGo's accepted offset: y=%v moving=%v", s.Scroll.Y(), s.Scroll.Scrolling())
			}
			s.ScrollToEnd()
			r.Frame()
			r.Scroll(ui.Point{X: x, Y: 100}, 0, -50)
			if s.Scroll.Y() != 390 || s.Mode() != MessageScrollerFree {
				t.Fatalf("native track wheel y=%v mode=%v", s.Scroll.Y(), s.Mode())
			}
			r.SetPreferences(ui.Preferences{})
			s.ScrollToEnd(MessageScrollerScrollOptions{Smooth: true})
			r.Frame()
			r.Advance(30 * time.Millisecond)
			bar.Offset = s.Scroll.Y()
			start, length := bar.Thumb()
			y := start + length/2
			r.MoveTo(ui.Point{X: x, Y: y})
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.MoveTo(ui.Point{X: x, Y: y - 20})
			r.Release(ui.Point{X: x, Y: y - 20})
			if s.Scroll.Scrolling() || s.Mode() != MessageScrollerFree {
				t.Fatalf("native drag did not interrupt glide: mode=%v moving=%v", s.Mode(), s.Scroll.Scrolling())
			}
			accepted := s.Scroll.Y()
			messages[len(messages)-1].height += 60
			publish()
			r.Frame()
			r.Frame()
			if s.Scroll.Y() != accepted || s.Mode() != MessageScrollerFree {
				t.Fatal("streaming resumed following after manual native scrolling")
			}
			scrollerIdle(t, r)
		})
	}
}

func TestMessageScrollerCompoundExplicitIDWinsSimultaneousDefaultChange(t *testing.T) {
	var s MessageScrollerState
	messages := scrollerRows(8)
	p := MessageScrollerProviderProps{}
	r, publish := scrollerFixture(t, &s, &messages, &p)
	p.DefaultScrollPosition = MessageScrollerStart
	publish()
	s.ScrollToMessage("message-3")
	r.Frame()
	r.Frame()
	if s.Scroll.Y() != 240 || s.Mode() != MessageScrollerJumping {
		t.Fatalf("new default overrode explicit ID y%v mode%v", s.Scroll.Y(), s.Mode())
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerCompoundContainmentAndPrependOptOut(t *testing.T) {
	var s MessageScrollerState
	var outer ui.ScrollState = *ui.NewScrollState()
	zero := float32(0)
	preserve := false
	messages := ui.NewSignalFunc(scrollerRows(8), slices.Equal)
	r := ui.NewTesterWith(func() {
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).TrackScroll(&outer).Children(func() {
			MessageScrollerWith(&s, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func() {
				MessageScrollerViewport(&s, MessageScrollerViewportProps{PreserveScrollOnPrepend: &preserve, ContainScrollAtEdges: true}, func() {
					MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero}, func() {
						ui.For(messages, func(m scrollerTestMessage) string { return m.id }, func(m scrollerTestMessage) {
							MessageScrollerItem(&s, MessageScrollerItemProps{ID: m.id}, func() {
								ui.Text(m.id).Style(style.Height(m.height))
							})
						})
					})
				})
			}).Style(style.Height(200), style.NoShrink(true))
			ui.Box().Style(style.Height(800), style.NoShrink(true))
		})
	}, 320, 250, ui.TesterOptions{ReduceMotion: true})
	r.Scroll(ui.Point{X: 100, Y: 100}, 0, -100)
	if outer.Y() != 0 || s.Scroll.Y() != 0 {
		t.Fatalf("start chain outer%v inner%v", outer.Y(), s.Scroll.Y())
	}
	s.ScrollToEnd()
	r.Frame()
	r.Scroll(ui.Point{X: 100, Y: 100}, 0, 100)
	if outer.Y() != 0 || s.Scroll.Y() != 440 {
		t.Fatalf("end chain outer%v inner%v", outer.Y(), s.Scroll.Y())
	}
	s.Scroll.ScrollTo(s.Scroll.X(), 160)
	r.Frame()
	messages.Set(append([]scrollerTestMessage{{id: "older", height: 40}}, messages.Peek()...))
	r.Frame()
	if s.Scroll.Y() != 160 {
		t.Fatalf("disabled prepend preservation y%v", s.Scroll.Y())
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerCompoundPaddedAlignmentNegativeMarginAndGap(t *testing.T) {
	var s MessageScrollerState
	zero := float32(0)
	margin := float32(12)
	r := ui.NewTesterWith(func() {
		MessageScrollerWith(&s, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart, ScrollMargin: &margin}, func() {
			MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
				MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero, PaddingStart: 24, PaddingEnd: 24}, func() {
					for i := 0; i < 6; i++ {
						MessageScrollerItem(&s, MessageScrollerItemProps{ID: fmt.Sprint(i)}, func() { ui.Text(fmt.Sprint(i)).Style(style.Height(80)) })
					}
				})
			})
		})
	}, 320, 200, ui.TesterOptions{ReduceMotion: true})
	for _, tc := range []struct {
		align MessageScrollerAlign
		y     float32
	}{{MessageScrollerAlignStart, 148}, {MessageScrollerAlignCenter, 112}, {MessageScrollerAlignEnd, 100}} {
		s.ScrollToMessage("2", MessageScrollerScrollOptions{Align: tc.align})
		r.Frame()
		if s.Scroll.Y() != tc.y {
			t.Errorf("padded %s y%v want%v", tc.align, s.Scroll.Y(), tc.y)
		}
	}
	negative := float32(-20)
	s.ScrollToMessage("2", MessageScrollerScrollOptions{ScrollMargin: &negative})
	r.Frame()
	if s.Scroll.Y() != 180 {
		t.Fatalf("negative source margin y%v want180", s.Scroll.Y())
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerCompoundTransformsAndMultipleOffscreenDynamicMeasurement(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprint(reduced), func(t *testing.T) {
			var states [3]MessageScrollerState
			heights := [3]*ui.Signal[float32]{ui.NewSignal(float32(80)), ui.NewSignal(float32(90)), ui.NewSignal(float32(100))}
			r := ui.NewTesterWith(func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					for k := range states {
						MessageScrollerWith(&states[k], MessageScrollerProviderProps{AutoScroll: true}, func() {
							MessageScrollerViewport(&states[k], MessageScrollerViewportProps{}, func() {
								MessageScrollerContent(&states[k], MessageScrollerContentProps{}, func() {
									for i := 0; i < 5; i++ {
										MessageScrollerItem(&states[k], MessageScrollerItemProps{ID: fmt.Sprintf("%d-%d", k, i)}, func() {
											ui.Textf("%d-%d", k, i).Style(style.Height(func() style.Length { return style.Offset(heights[k].Get()) }))
										})
									}
								})
							})
						}).Style(style.Height(200), style.NoShrink(true)).Style(style.Scale(.75))
					}
				})
			}, 320, 220, ui.TesterOptions{ReduceMotion: reduced})
			for pass := 0; pass < 3; pass++ {
				r.Frame()
				r.Frame()
				for k := range states {
					want := 5*heights[k].Peek() + 4*32 - 200
					if states[k].Scroll.Y() != want || states[k].Scroll.MaxY() != want {
						t.Fatalf("pass%d offscreen%d y%v max%v want%v", pass, k, states[k].Scroll.Y(), states[k].Scroll.MaxY(), want)
					}
				}
				scrollerIdle(t, r)
				for k := range heights {
					heights[k].Update(func(h float32) float32 { return h + 30 })
				}
				r.Frame()
			}
			scrollerIdle(t, r)
		})
	}
}

func TestMessageScrollerCompoundUnmountCancelsGlideAndRemountKeepsPlace(t *testing.T) {
	var s MessageScrollerState
	show := ui.NewSignal(true)
	zero := float32(0)
	r := ui.NewTester(func() {
		ui.DynamicOn(show.Get, func(shown bool) {
			if shown {
				MessageScrollerWith(&s, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func() {
					MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
						MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero}, func() {
							for i := 0; i < 30; i++ {
								MessageScrollerItem(&s, MessageScrollerItemProps{ID: fmt.Sprint(i)}, func() { ui.Text(fmt.Sprint(i)).Style(style.Height(80)) })
							}
						})
					})
				})
			} else {
				ui.Text("Other page")
			}
		})
	}, 320, 200)
	s.ScrollToEnd(MessageScrollerScrollOptions{Smooth: true})
	r.Frame()
	r.Advance(50 * time.Millisecond)
	y := s.Scroll.Y()
	show.Set(false)
	r.Frame()
	if s.mounted || s.Scrolling() || r.Animating() || s.ScrollToEnd() {
		t.Fatalf("unmounted mounted=%v scrolling=%v animating=%v", s.mounted, s.Scrolling(), r.Animating())
	}
	r.Advance(time.Second)
	scrollerIdle(t, r)
	show.Set(true)
	r.Frame()
	if math.Abs(float64(s.Scroll.Y()-y)) > .5 || s.Scroll.Scrolling() {
		t.Fatalf("remount moved saved place %v→%v", y, s.Scroll.Y())
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerCompoundEmptyEdgeCommandDoesNotQueueFutureRestore(t *testing.T) {
	var s MessageScrollerState
	messages := []scrollerTestMessage{}
	p := MessageScrollerProviderProps{}
	r, publish := scrollerFixture(t, &s, &messages, &p)
	if !s.ScrollToStart() {
		t.Fatal("mounted empty viewport rejected start")
	}
	r.Frame()
	messages = scrollerRows(6)
	publish()
	r.Frame()
	r.Frame()
	if s.Scroll.Y() != 280 {
		t.Fatalf("empty start overrode future opening default y%v", s.Scroll.Y())
	}
	scrollerIdle(t, r)
}
