package conversation

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMessageScrollerLifecycleRemovedViewportRejectsEdgeAndClearsVisibility(t *testing.T) {
	var s MessageScrollerState
	show := ui.NewSignal(true)
	zero := float32(0)
	r := ui.NewTesterWith(func() {
		MessageScrollerWith(&s, MessageScrollerProviderProps{}, func() {
			ui.Show(show.Get, func() {
				MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
					MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero}, func() {
						for _, m := range scrollerRows(5) {
							MessageScrollerItem(&s, MessageScrollerItemProps{ID: m.id}, func() {
								ui.Text(m.id).Style(style.Height(m.height))
							})
						}
					})
				})
			})
		})
	}, 320, 200, ui.TesterOptions{ReduceMotion: true})
	show.Set(false)
	r.Frame()
	if s.ScrollToEnd() || s.ScrollToStart() {
		t.Error("edge command accepted after only the viewport unmounted")
	}
	if s.ScrollToMessage("message-2") {
		t.Error("removed native row still registered by ID")
	}
	if v := s.Visibility(); len(v.VisibleMessageIDs) != 0 || v.CurrentAnchorID != "" {
		t.Errorf("removed viewport retained visible native rows: %+v", v)
	}
}

func TestMessageScrollerLifecycleEmptyThenReloadAutoScrollUsesSourceFirstContentBranch(t *testing.T) {
	var s MessageScrollerState
	messages := scrollerRows(8)
	p := MessageScrollerProviderProps{AutoScroll: true}
	r, publish := scrollerFixture(t, &s, &messages, &p)
	r.Advance(200 * time.Millisecond)
	r.Scroll(ui.Point{X: 100, Y: 100}, 0, -80)
	if s.Mode() != MessageScrollerFree {
		t.Fatal("probe failed to release native follow")
	}
	messages = nil
	publish()
	r.Frame()
	r.Frame()
	messages = scrollerRows(6)
	publish()
	r.Frame()
	r.Frame()
	if s.Scroll.Y() != 280 || s.Mode() != MessageScrollerFollowing {
		t.Fatalf("source previousItemCount=0 + autoScroll should reopen at live edge; y=%v mode=%v", s.Scroll.Y(), s.Mode())
	}
}

func TestMessageScrollerLifecycleEmptyMountedEdgeCommandKeepsEarlierPendingID(t *testing.T) {
	var s MessageScrollerState
	s.ScrollToMessage("message-2")
	messages := []scrollerTestMessage{}
	p := MessageScrollerProviderProps{}
	r, publish := scrollerFixture(t, &s, &messages, &p)
	if !s.ScrollToStart() {
		t.Fatal("live empty viewport should accept edge command")
	}
	r.Frame()
	messages = scrollerRows(6)
	publish()
	r.Frame()
	r.Frame()
	if s.Scroll.Y() != 160 {
		t.Fatalf("pending ID was erased by source edge command: y=%v", s.Scroll.Y())
	}
}

func TestMessageScrollerLifecycleLateSecondInstanceOffscreenScaleDoesNotPingPong(t *testing.T) {
	var states [2]MessageScrollerState
	second := ui.NewSignal(false)
	height := ui.NewSignal(float32(80))
	r := ui.NewTesterWith(func() {
		window := ui.Current()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip)).Children(func() {
			ui.For(func() []int {
				if second.Get() {
					return []int{0, 1}
				}
				return []int{0}
			}, func(k int) int { return k }, func(k int) {
				MessageScrollerWith(&states[k], MessageScrollerProviderProps{AutoScroll: true}, func() {
					MessageScrollerViewport(&states[k], MessageScrollerViewportProps{}, func() {
						MessageScrollerContent(&states[k], MessageScrollerContentProps{}, func() {
							for i := 0; i < 5; i++ {
								MessageScrollerItem(&states[k], MessageScrollerItemProps{ID: fmt.Sprintf("%d-%d", k, i)}, func() { ui.Box().Style(style.Height(func() style.Length { return style.Offset(height.Get()) })) })
							}
						})
					})
				}).Style(style.Height(200), style.NoShrink(true)).Style(style.Scale(.75)).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
					if !second.Peek() {
						window.Post(func() { second.Set(true) })
					}
				})
			})
		})
	}, 320, 150, ui.TesterOptions{ReduceMotion: true})
	scrollerIdle(t, r)
	height.Set(140)
	r.Frame()
	r.Frame()
	for k := range states {
		if want := 5*height.Peek() + 4*32 - 200; states[k].Scroll.Y() != want {
			t.Fatalf("offscreen%d grew to y=%v want%v", k, states[k].Scroll.Y(), want)
		}
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerLifecycleNestedNativeScrollStillConsumesWheelAtTranscriptEdge(t *testing.T) {
	var s MessageScrollerState
	var child ui.ScrollState = *ui.NewScrollState()
	zero := float32(0)
	r := ui.NewTesterWith(func() {
		MessageScrollerWith(&s, MessageScrollerProviderProps{AutoScroll: true}, func() {
			MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
				MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero}, func() {
					MessageScrollerItem(&s, MessageScrollerItemProps{ID: "top"}, func() { ui.Box().Style(style.Height(300)) })
					MessageScrollerItem(&s, MessageScrollerItemProps{ID: "nested"}, func() {
						ui.ScrollView().Style(style.Height(100), style.Width(style.Fill)).TrackScroll(&child).Role(ui.RoleRegion).Label("Inner native scroll").Children(func() { ui.Box().Style(style.Height(500), style.NoShrink(true)) })
					})
				})
			})
		})
	}, 320, 200, ui.TesterOptions{ReduceMotion: true})
	r.Advance(200 * time.Millisecond)
	node, ok := r.AccessByRole(ui.RoleRegion, "Inner native scroll")
	if !ok {
		t.Fatal("missing child native viewport")
	}
	before := s.Scroll.Y()
	r.Scroll(ui.Point{X: node.Bounds.X + 30, Y: node.Bounds.Y + 30}, 0, 40)
	if child.Y() != 40 || s.Scroll.Y() != before {
		t.Fatalf("ancestor containment stole child wheel: child=%v transcript=%v want transcript%v", child.Y(), s.Scroll.Y(), before)
	}
}

func TestMessageScrollerLifecycleNativeIntentCancelsNotYetReconciledEdgeCommand(t *testing.T) {
	var s MessageScrollerState
	messages := scrollerRows(8)
	p := MessageScrollerProviderProps{AutoScroll: true, DefaultScrollPosition: MessageScrollerStart}
	r, _ := scrollerFixture(t, &s, &messages, &p)
	if !s.ScrollToEnd() {
		t.Fatal("live command rejected")
	}
	r.Scroll(ui.Point{X: 100, Y: 100}, 0, 40)
	if s.Scroll.Y() != 40 || s.Mode() != MessageScrollerFree {
		t.Fatalf("old queued edge command overrode later native wheel intent: y%v mode%v", s.Scroll.Y(), s.Mode())
	}
}

func TestMessageScrollerLifecycleRootUnmountCancelsNotYetReconciledEdgeCommand(t *testing.T) {
	var s MessageScrollerState
	show := ui.NewSignal(true)
	zero := float32(0)
	r := ui.NewTesterWith(func() {
		ui.Show(show.Get, func() {
			MessageScrollerWith(&s, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func() {
				MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
					MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero}, func() {
						for _, m := range scrollerRows(8) {
							MessageScrollerItem(&s, MessageScrollerItemProps{ID: m.id}, func() {
								ui.Text(m.id).Style(style.Height(m.height))
							})
						}
					})
				})
			})
		})
	}, 320, 200, ui.TesterOptions{ReduceMotion: true})
	s.Scroll.ScrollTo(s.Scroll.X(), 100)
	r.Frame()
	s.ScrollToEnd()
	show.Set(false)
	r.Frame()
	show.Set(true)
	r.Frame()
	if s.Scroll.Y() != 100 {
		t.Fatalf("unmounted live edge request replayed on native remount: y%v", s.Scroll.Y())
	}
}

func TestMessageScrollerLifecycleKnownIDCommandSupersedesEarlierUnknownQueue(t *testing.T) {
	var s MessageScrollerState
	s.ScrollToMessage("future")
	messages := []scrollerTestMessage{}
	p := MessageScrollerProviderProps{}
	r, publish := scrollerFixture(t, &s, &messages, &p)
	messages = scrollerRows(2)
	publish()
	r.Frame()
	r.Frame()
	if !s.ScrollToMessage("message-1") {
		t.Fatal("known message command rejected")
	}
	r.Frame()
	messages = append(messages, scrollerTestMessage{id: "future", height: 80})
	publish()
	r.Frame()
	r.Frame()
	if s.Scroll.Y() != 80 {
		t.Fatalf("superseded unknown ID jumped later: y%v", s.Scroll.Y())
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerLifecyclePendingUnknownIDSurvivesEdgesAndNativeIntent(t *testing.T) {
	for _, auto := range []bool{false, true} {
		for _, edge := range []MessageScrollerPosition{MessageScrollerStart, MessageScrollerEnd} {
			t.Run(fmt.Sprintf("%v/%s", auto, edge), func(t *testing.T) {
				var s MessageScrollerState
				s.ScrollToMessage("message-2")
				messages := []scrollerTestMessage{}
				p := MessageScrollerProviderProps{AutoScroll: auto}
				r, publish := scrollerFixture(t, &s, &messages, &p)
				if edge == MessageScrollerStart {
					s.ScrollToStart()
				} else {
					s.ScrollToEnd()
				}
				r.Scroll(ui.Point{X: 100, Y: 100}, 0, 40)
				messages = scrollerRows(6)
				publish()
				r.Frame()
				r.Frame()
				if s.Scroll.Y() != 160 || s.Mode() != MessageScrollerJumping {
					t.Fatalf("unknown queue lost after edge/gesture y%v mode%v", s.Scroll.Y(), s.Mode())
				}
				scrollerIdle(t, r)
			})
		}
	}
}

func TestMessageScrollerLifecycleContentAndViewportMountSequences(t *testing.T) {
	for _, part := range []string{"viewport", "content"} {
		t.Run(part, func(t *testing.T) {
			var s MessageScrollerState
			show := ui.NewSignal(true)
			zero := float32(0)
			r := ui.NewTesterWith(func() {
				MessageScrollerWith(&s, MessageScrollerProviderProps{}, func() {
					ui.Show(func() bool { return part != "viewport" || show.Get() }, func() {
						MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
							ui.Show(show.Get, func() {
								MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero}, func() {
									for _, m := range scrollerRows(8) {
										MessageScrollerItem(&s, MessageScrollerItemProps{ID: m.id}, func() {
											ui.Text(m.id).Style(style.Height(m.height))
										})
									}
								})
							})
						})
					})
				})
			}, 320, 200, ui.TesterOptions{ReduceMotion: true})
			s.Scroll.ScrollTo(s.Scroll.X(), 100)
			r.Frame()
			show.Set(false)
			r.Frame()
			if s.ScrollToMessage("message-2") || len(s.Visibility().VisibleMessageIDs) > 0 || s.Scrollable() != (MessageScrollerScrollable{}) {
				t.Fatal("unmounted part retained old registrations/visibility")
			}
			accepted := s.ScrollToEnd()
			if accepted != (part == "content") {
				t.Fatalf("edge availability after %s removal=%v", part, accepted)
			}
			r.Frame()
			scrollerIdle(t, r)
			show.Set(true)
			r.Frame()
			if !s.ScrollToMessage("message-2") {
				t.Fatal("remounted row was not registered")
			}
			r.Frame()
			if s.Scroll.Y() != 160 {
				t.Fatalf("remounted ID target y%v", s.Scroll.Y())
			}
			scrollerIdle(t, r)
		})
	}
}

func TestMessageScrollerLifecycleNativeIntentCancelsKnownIDAndEdges(t *testing.T) {
	for _, command := range []string{"start", "end", "message"} {
		for _, input := range []string{"wheel", "key"} {
			t.Run(command+"/"+input, func(t *testing.T) {
				var s MessageScrollerState
				messages := scrollerRows(8)
				p := MessageScrollerProviderProps{AutoScroll: true, DefaultScrollPosition: MessageScrollerStart}
				r, _ := scrollerFixture(t, &s, &messages, &p)
				if input == "key" {
					s.viewport.Focus()
					r.Frame()
				}
				switch command {
				case "start":
					s.ScrollToStart()
				case "end":
					s.ScrollToEnd()
				case "message":
					s.ScrollToMessage("message-5")
				}
				if input == "key" {
					r.Key(0, ui.KeyPageDown)
				} else {
					r.Scroll(ui.Point{X: 100, Y: 100}, 0, 40)
				}
				want := float32(40)
				if input == "key" {
					want = 160
				}
				if s.Scroll.Y() != want || s.Mode() != MessageScrollerFree {
					t.Fatalf("stale %s overrode %s y%v mode%v", command, input, s.Scroll.Y(), s.Mode())
				}
				scrollerIdle(t, r)
			})
		}
	}
}

func TestMessageScrollerLifecycleContentRemovalCancelsNativeGlide(t *testing.T) {
	var s MessageScrollerState
	show := ui.NewSignal(true)
	zero := float32(0)
	r := ui.NewTester(func() {
		MessageScrollerWith(&s, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func() {
			MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
				ui.Show(show.Get, func() {
					MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero}, func() {
						for _, m := range scrollerRows(30) {
							MessageScrollerItem(&s, MessageScrollerItemProps{ID: m.id}, func() {
								ui.Text(m.id).Style(style.Height(m.height))
							})
						}
					})
				})
			})
		})
	}, 320, 200)
	s.ScrollToEnd(MessageScrollerScrollOptions{Smooth: true})
	r.Frame()
	r.Advance(50 * time.Millisecond)
	if !s.Scroll.Scrolling() {
		t.Fatal("probe did not start native glide")
	}
	show.Set(false)
	r.Frame()
	if s.Scroll.Scrolling() || s.move != nil || s.smoothTarget != nil {
		t.Fatal("removed content retained native glide or target")
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerLifecyclePrependAndReplyCollapseKeepAnchoredReadingLine(t *testing.T) {
	var s MessageScrollerState
	messages := scrollerRows(5)
	messages[2].anchor = true
	p := MessageScrollerProviderProps{AutoScroll: true, DefaultScrollPosition: MessageScrollerLastAnchor}
	r, publish := scrollerFixture(t, &s, &messages, &p)
	messages = append([]scrollerTestMessage{{id: "older", height: 40}}, messages...)
	publish()
	messages[4].height = 0
	publish()
	messages[5].height = 0
	publish()
	r.Frame()
	r.Frame()
	if s.Scroll.Y() != 136 || s.TailSpace() != 56 || s.Mode() != MessageScrollerAnchored {
		t.Fatalf("prepend/collapse lost reading line y%v tail%v mode%v", s.Scroll.Y(), s.TailSpace(), s.Mode())
	}
	anchor, _ := r.Find("message-2")
	if anchor.Y != 64 {
		t.Fatalf("real anchored row top%v", anchor.Y)
	}
	scrollerIdle(t, r)
}
