package conversation

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func attachmentStrip(state *ui.ScrollState, count int) ui.Element {
	return AttachmentGroupWith(AttachmentGroupProps{State: state, Label: "Attachment strip"}, func() {
		for i := 0; i < count; i++ {
			AttachmentWith(AttachmentProps{Name: fmt.Sprintf("Attachment %d", i+1)}, nil).
				Root.Style(s.Width(180), s.Height(50), s.Radius(0), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.RGB(200, 40, 60)))
		}
	}).Style(s.Width(260), s.Height(70))
}

func TestAttachmentGroupFadeUsesNativeOffsetAndLogicalEdges(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			var state ui.ScrollState = *ui.NewScrollState()
			r := ui.NewTesterWith(func() {
				theme.Apply()
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255))).Children(func() { attachmentStrip(&state, 4) })
			}, 400, 120, ui.TesterOptions{ReduceMotion: true})
			r.SetDirection(direction)
			bounds, _ := r.Find("Attachment strip")
			left, right := int(bounds.X+1), int(bounds.X+bounds.W-2)
			start, end := left, right
			if direction == ui.RightToLeft {
				start, end = right, left
			}
			full := color.RGBA{200, 40, 60, 255}
			sample := func(x int) color.RGBA { return r.Image().RGBAAt(x, int(bounds.Y+40)) }
			if colorDistance(sample(start), full) > 2 || sample(end).G < 200 {
				t.Fatalf("initial fade did not reveal native logical start: start=%v end=%v max=%v", sample(start), sample(end), state.MaxX())
			}
			state.ScrollTo(100, state.Y())
			r.Frame()
			r.Frame()
			if sample(start).G < 180 || sample(end).G < 180 {
				t.Fatalf("middle scroll should fade both edges: start=%v end=%v", sample(start), sample(end))
			}
			state.ScrollTo(state.MaxX(), state.Y())
			r.Frame()
			r.Frame()
			if sample(start).G < 200 || colorDistance(sample(end), full) > 2 {
				t.Fatalf("final fade did not reveal native logical end: start=%v end=%v", sample(start), sample(end))
			}
			if r.FrameRequested() {
				t.Fatal("static scroll mask scheduled an animation loop")
			}
		})
	}
}

func TestAttachmentGroupNativeWheelSnapsAndKeyboardScrolls(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			var state ui.ScrollState = *ui.NewScrollState()
			r := ui.NewTesterWith(func() {
				theme.Apply()
				attachmentStrip(&state, 4)
			}, 400, 120, ui.TesterOptions{ReduceMotion: true})
			r.SetDirection(direction)
			bounds, _ := r.Find("Attachment strip")
			delta := float32(100)
			if direction == ui.RightToLeft {
				delta = -delta
			}
			r.Scroll(ui.Point{X: bounds.X + 100, Y: bounds.Y + 30}, delta, 0)
			r.Advance(151 * time.Millisecond)
			if math.Abs(float64(state.X()-188)) > .1 || state.MaxX() != 496 {
				t.Fatalf("expected a 4-DIP snap inset with unchanged scroll reach: X=%v max=%v", state.X(), state.MaxX())
			}
			card, ok := r.AccessByRole(ui.RoleGroup, "Attachment 2")
			leading := card.Bounds.X - bounds.X
			if direction == ui.RightToLeft {
				leading = bounds.X + bounds.W - card.Bounds.X - card.Bounds.W
			}
			if !ok || math.Abs(float64(leading-4)) > .1 || card.Bounds.W != 180 {
				t.Fatalf("snap shifted the card's visible width or failed to inset it: card=%+v, leading=%v", card.Bounds, leading)
			}
			if err := r.Focus("Attachment strip"); err != nil {
				t.Fatal(err)
			}
			r.Frame()
			r.Key(0, ui.KeyEnd)
			if state.X() != state.MaxX() || state.MaxX() <= 0 {
				t.Fatalf("native End did not reach strip end: X=%v max=%v", state.X(), state.MaxX())
			}
			r.Key(0, ui.KeyHome)
			if state.X() != 0 {
				t.Fatalf("native Home did not return to strip start: X=%v", state.X())
			}
		})
	}
}

func TestAttachmentGroupFocusSnapKeepsInsetAfterReorderAndResize(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			var target ui.Element
			var scroll ui.ScrollState = *ui.NewScrollState()
			width := ui.NewSignal(float32(260))
			ids := ui.NewSignalFunc([]string{"a", "b", "c", "d"}, slices.Equal[[]string])
			r := ui.NewTesterWith(func() {
				AttachmentGroupWith(AttachmentGroupProps{State: &scroll, Label: "Files"}, func() {
					ui.For(ids.Get, func(id string) string { return id }, func(id string) {
						AttachmentWith(AttachmentProps{ID: id, Name: "File " + id}, func(card *AttachmentParts) {
							button := card.ButtonTrigger("Open " + id)
							if id == "b" {
								button.Ref(&target)
							}
						}).Root.Style(s.Width(180), s.Height(60))
					})
				}).Style(s.Width(width), s.Height(80), s.Gap(20))
			}, 410, 120, ui.TesterOptions{ReduceMotion: true})
			r.SetDirection(direction)
			target.Focus()
			r.Frame()
			check := func(offset float32) {
				t.Helper()
				group, groupOK := r.AccessByRole(ui.RoleScroll, "Files")
				card, cardOK := r.AccessByRole(ui.RoleGroup, "File b")
				button, buttonOK := r.AccessByRole(ui.RoleButton, "Open b")
				leading := card.Bounds.X - group.Bounds.X
				if direction == ui.RightToLeft {
					leading = group.Bounds.X + group.Bounds.W - card.Bounds.X - card.Bounds.W
				}
				if !groupOK || !cardOK || !buttonOK || !button.Focused || math.Abs(float64(leading-4)) > .1 || math.Abs(float64(scroll.X()-offset)) > .1 {
					t.Fatalf("focus reveal lost its inset or card identity: offset=%v leading=%v focused=%v", scroll.X(), leading, button.Focused)
				}
			}
			check(196)
			ids.Set(append([]string{"new"}, ids.Peek()...))
			r.Frame()
			check(396)
			width.Set(275)
			r.Frame()
			check(396)
		})
	}
}

func TestAttachmentGroupNativeTouchSnapsAfterRelease(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			var state ui.ScrollState = *ui.NewScrollState()
			r := ui.NewTesterWith(func() {
				attachmentStrip(&state, 4)
			}, 400, 120, ui.TesterOptions{ReduceMotion: true})
			r.SetDirection(direction)
			bounds, _ := r.Find("Attachment strip")
			x, y, sign := bounds.X+130, bounds.Y+30, float32(1)
			if direction == ui.RightToLeft {
				sign = -1
			}
			r.Touch(1, ui.TouchBegan, ui.Point{X: x, Y: y})
			r.FingerDown(ui.Point{X: x, Y: y})
			r.Touch(1, ui.TouchMoved, ui.Point{X: x - sign*20, Y: y})
			r.FingerMove(ui.Point{X: x - sign*20, Y: y})
			r.Touch(1, ui.TouchMoved, ui.Point{X: x - sign*130, Y: y})
			r.FingerMove(ui.Point{X: x - sign*130, Y: y})
			r.Advance(200 * time.Millisecond)
			if state.X() != 110 {
				t.Fatalf("native drag must follow the finger until release, got %v", state.X())
			}
			r.Touch(1, ui.TouchEnded, ui.Point{X: x - sign*130, Y: y})
			r.FingerUp(ui.Point{X: x - sign*130, Y: y})
			r.Advance(200 * time.Millisecond)
			card, ok := r.AccessByRole(ui.RoleGroup, "Attachment 2")
			leading := card.Bounds.X - bounds.X
			if direction == ui.RightToLeft {
				leading = bounds.X + bounds.W - card.Bounds.X - card.Bounds.W
			}
			if state.X() != 188 || !ok || leading != 4 {
				t.Fatalf("release should snap to the next card with its inset: X=%v leading=%v", state.X(), leading)
			}
		})
	}
}

func TestAttachmentGroupTouchUsesTheSamePaddedViewportAsTheWheel(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			const start = 22
			var state ui.ScrollState = *ui.NewScrollState()
			firstWidth, end := ui.NewSignal(float32(180)), ui.NewSignal(float32(11))
			r := ui.NewTesterWith(func() {
				AttachmentGroupWith(AttachmentGroupProps{State: &state, Label: "Files", PaddingStart: start, PaddingEndSource: end.Get}, func() {
					AttachmentWith(AttachmentProps{Name: "First file"}, nil).Root.Style(s.Width(firstWidth), s.Height(50))
					AttachmentWith(AttachmentProps{Name: "Second file"}, nil).Root.Style(s.Width(180), s.Height(50))
					AttachmentWith(AttachmentProps{Name: "Third file"}, nil).Root.Style(s.Width(180), s.Height(50))
				}).Style(s.Width(260), s.Height(70))
			}, 400, 120, ui.TesterOptions{ReduceMotion: true})
			r.SetDirection(direction)
			bounds, ok := r.Find("Files")
			if !ok {
				t.Fatal("missing scroll viewport")
			}
			x, y, sign := bounds.X+130, bounds.Y+30, float32(1)
			if direction == ui.RightToLeft {
				sign = -1
			}
			checkSecond := func(source string) {
				t.Helper()
				card, ok := r.AccessByRole(ui.RoleGroup, "Second file")
				leading := card.Bounds.X - bounds.X
				if direction == ui.RightToLeft {
					leading = bounds.X + bounds.W - card.Bounds.X - card.Bounds.W
				}
				if !ok || state.X() != 188 || leading != start+attachmentSnapInset {
					t.Errorf("%s aligned the second card at X=%g, leading=%g", source, state.X(), leading)
				}
			}
			pan := func(id uint64, distance float32) {
				t.Helper()
				x1, x2 := x-sign*20, x-sign*(20+distance)
				r.Touch(id, ui.TouchBegan, ui.Point{X: x, Y: y})
				r.FingerDown(ui.Point{X: x, Y: y})
				r.Touch(id, ui.TouchMoved, ui.Point{X: x1, Y: y})
				r.FingerMove(ui.Point{X: x1, Y: y})
				r.Touch(id, ui.TouchMoved, ui.Point{X: x2, Y: y})
				r.FingerMove(ui.Point{X: x2, Y: y})
				if state.X() != distance {
					t.Fatalf("native pan stopped at %g, want %g", state.X(), distance)
				}
				r.Advance(120 * time.Millisecond)
				r.Touch(id, ui.TouchEnded, ui.Point{X: x2, Y: y})
				r.FingerUp(ui.Point{X: x2, Y: y})
				r.Advance(200 * time.Millisecond)
			}
			r.Wheel(ui.Point{X: x, Y: y}, 100*sign, 0, true, 0)
			r.Advance(200 * time.Millisecond)
			checkSecond("wheel")
			state.ScrollTo(0, state.Y())
			r.Frame()
			pan(1, 110)
			checkSecond("touch")

			// The first snap area is 248 DIPs wide in a 227-DIP content
			// viewport. It covers the viewport at scroll offsets 0 through 17.
			firstWidth.Set(240)
			state.ScrollTo(0, state.Y())
			r.Frame()
			pan(2, 15)
			if state.X() != 15 {
				t.Errorf("touch moved an oversized card within its valid snap range to %g", state.X())
			}
			end.Set(0)
			state.ScrollTo(0, state.Y())
			r.Frame()
			pan(3, 15)
			if state.X() != 6 {
				t.Errorf("touch did not use the new padded viewport width: offset=%g, want 6", state.X())
			}
		})
	}
}

func TestAttachmentGroupTouchSnapFollowsThePanningFinger(t *testing.T) {
	for _, canceled := range []bool{false, true} {
		t.Run(fmt.Sprintf("canceled=%v", canceled), func(t *testing.T) {
			var state ui.ScrollState = *ui.NewScrollState()
			r := ui.NewTesterWith(func() {
				attachmentStrip(&state, 4)
			}, 400, 120, ui.TesterOptions{ReduceMotion: true})
			r.Touch(1, ui.TouchBegan, ui.Point{X: 180, Y: 30})
			r.FingerDown(ui.Point{X: 180, Y: 30})
			r.Touch(1, ui.TouchMoved, ui.Point{X: 160, Y: 30})
			r.FingerMove(ui.Point{X: 160, Y: 30})
			r.Touch(1, ui.TouchMoved, ui.Point{X: 50, Y: 30})
			r.FingerMove(ui.Point{X: 50, Y: 30})
			if state.X() != 110 {
				t.Fatalf("native pan did not reach the expected offset: %g", state.X())
			}
			r.Touch(2, ui.TouchBegan, ui.Point{X: 220, Y: 30})
			want := float32(188)
			if canceled {
				r.Touch(1, ui.TouchCanceled, ui.Point{})
				r.FingerCancel()
				want = 110
			} else {
				r.Advance(120 * time.Millisecond)
				r.Touch(1, ui.TouchEnded, ui.Point{X: 50, Y: 30})
				r.FingerUp(ui.Point{X: 50, Y: 30})
			}
			r.Advance(200 * time.Millisecond)
			if state.X() != want {
				t.Errorf("finishing the pan with a second contact still down: offset=%g, want %g", state.X(), want)
			}
			r.Touch(2, ui.TouchEnded, ui.Point{X: 220, Y: 30})
			r.Advance(time.Second)
			if state.X() != want || r.FrameRequested() {
				t.Errorf("lifting the second contact changed the finished pan: offset=%g, want %g, pending=%v", state.X(), want, r.FrameRequested())
			}
		})
	}
}

func TestAttachmentGroupNativeTouchWaitsForFling(t *testing.T) {
	var state ui.ScrollState = *ui.NewScrollState()
	r := ui.NewTester(func() {
		attachmentStrip(&state, 4)
	}, 400, 120)
	r.FingerDown(ui.Point{X: 180, Y: 30})
	for _, x := range []float32{160, 140, 120, 100} {
		r.Advance(30 * time.Millisecond)
		r.FingerMove(ui.Point{X: x, Y: 30})
	}
	releasedAt := state.X()
	r.FingerUp(ui.Point{X: 100, Y: 30})
	r.Advance(64 * time.Millisecond)
	if state.X() <= releasedAt || !r.FingersMoving() || state.Scrolling() {
		t.Fatalf("native fling should run before snapping: X=%v released=%v fling=%v scrolling=%v", state.X(), releasedAt, r.FingersMoving(), state.Scrolling())
	}
	r.Advance(4 * time.Second)
	if state.X() != 188 {
		t.Fatalf("fling should snap after settling, got %v", state.X())
	}
}

func TestAttachmentGroupNativeTouchLeavesVerticalPanAndNewOffsetAlone(t *testing.T) {
	var outer, state ui.ScrollState = *ui.NewScrollState(), *ui.NewScrollState()
	r := ui.NewTesterWith(func() {
		ui.ScrollView().Style(s.Width(400), s.Height(150)).TrackScroll(&outer).Children(func() {
			attachmentStrip(&state, 4)
			ui.Box().Style(s.Width(400), s.Height(200), s.NoShrink(true))
		})
	}, 400, 150, ui.TesterOptions{ReduceMotion: true})
	state.ScrollTo(40, state.Y())
	r.Frame()
	r.Touch(1, ui.TouchBegan, ui.Point{X: 150, Y: 60})
	r.FingerDown(ui.Point{X: 150, Y: 60})
	r.Touch(1, ui.TouchMoved, ui.Point{X: 150, Y: 40})
	r.FingerMove(ui.Point{X: 150, Y: 40})
	r.Touch(1, ui.TouchMoved, ui.Point{X: 150, Y: 20})
	r.FingerMove(ui.Point{X: 150, Y: 20})
	r.Advance(120 * time.Millisecond)
	r.Touch(1, ui.TouchEnded, ui.Point{X: 150, Y: 20})
	r.FingerUp(ui.Point{X: 150, Y: 20})
	r.Advance(200 * time.Millisecond)
	if outer.Y() != 20 || state.X() != 40 {
		t.Fatalf("vertical pan should scroll the parent and preserve X: Y=%v X=%v", outer.Y(), state.X())
	}

	r.Touch(2, ui.TouchBegan, ui.Point{X: 150, Y: 20})
	r.FingerDown(ui.Point{X: 150, Y: 20})
	r.Touch(2, ui.TouchMoved, ui.Point{X: 130, Y: 20})
	r.FingerMove(ui.Point{X: 130, Y: 20})
	r.Touch(2, ui.TouchMoved, ui.Point{X: 60, Y: 20})
	r.FingerMove(ui.Point{X: 60, Y: 20})
	if state.X() != 110 {
		t.Fatalf("expected horizontal pan before explicit scroll, got %v", state.X())
	}
	r.Advance(120 * time.Millisecond)
	r.Touch(2, ui.TouchEnded, ui.Point{X: 60, Y: 20})
	r.FingerUp(ui.Point{X: 60, Y: 20})
	state.ScrollTo(58, state.Y())
	r.Frame()
	r.Advance(200 * time.Millisecond)
	if state.X() != 58 {
		t.Fatalf("touch snap overrode the caller's newer offset: X=%v", state.X())
	}
}

func TestAttachmentGroupContainsHorizontalBoundaryAndLeavesVerticalWheel(t *testing.T) {
	var parent, group ui.ScrollState = *ui.NewScrollState(), *ui.NewScrollState()
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Width(360), s.Height(100)).TrackScroll(&parent).Children(func() {
			ui.Column().Style(s.Width(700)).Children(func() {
				attachmentStrip(&group, 4)
				ui.Box().Style(s.Width(700), s.Height(400))
			})
		})
	}, 400, 150, ui.TesterOptions{ReduceMotion: true})
	group.ScrollTo(group.MaxX(), group.Y())
	r.Frame()
	r.Scroll(ui.Point{X: 100, Y: 30}, 100, 0)
	if parent.X() != 0 || group.X() != group.MaxX() {
		t.Fatalf("horizontal boundary chained to parent: parent=%v group=%v/%v", parent.X(), group.X(), group.MaxX())
	}
	r.Scroll(ui.Point{X: 100, Y: 30}, 0, 30)
	if parent.Y() != 30 {
		t.Fatalf("vertical wheel was swallowed by horizontal strip: parentY=%v", parent.Y())
	}
}

func TestAttachmentGroupKeysPreserveEditorFocusAndCompositionWhenReordered(t *testing.T) {
	tokens := theme.Light()
	ids := ui.NewSignalFunc([]string{"a", "b", "c"}, slices.Equal)
	values := map[string]*ui.Signal[string]{}
	for _, id := range []string{"a", "b", "c", "new"} {
		values[id] = ui.NewSignal("")
	}
	var state ui.ScrollState = *ui.NewScrollState()
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Children(func() {
			AttachmentGroupWith(AttachmentGroupProps{State: &state, Label: "Editable attachments"}, func() {
				ui.For(ids.Get, func(id string) string { return id }, func(id string) {
					AttachmentWith(AttachmentProps{ID: id, Name: id}, func(a *AttachmentParts) {
						a.Content(func() { ui.TextInput(values[id]).Label("Rename " + id).Style(s.Width(140)) })
					}).Root.Style(s.Width(180))
				})
			}).Style(s.Width(260), s.Height(80))
		})
	}, 400, 130, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Rename a"); err != nil {
		t.Fatal(err)
	}
	r.Type("first")
	r.Compose("文", 1)
	ids.Set([]string{"new", "a", "b", "c"})
	tokens.Style = theme.StyleSera
	r.Frame()
	if !r.Focused("Rename a") {
		t.Fatal("stable attachment ID lost focused native editor on prepend and restyle")
	}
	r.Compose("文档", 2)
	r.Type("文档")
	if values["a"].Peek() != "first文档" || values["new"].Peek() != "" {
		t.Fatalf("IME composition moved to another keyed attachment: a=%q new=%q", values["a"].Peek(), values["new"].Peek())
	}
}

func TestAttachmentGroupHomeEndLeavesDescendantEditorCaretKeys(t *testing.T) {
	var state ui.ScrollState = *ui.NewScrollState()
	value := ui.NewSignal("initial")
	r := ui.NewTesterWith(func() {
		theme.Apply()
		AttachmentGroupWith(AttachmentGroupProps{State: &state}, func() {
			AttachmentWith(AttachmentProps{ID: "editor"}, func(a *AttachmentParts) {
				a.Content(func() {
					ui.TextInput(value).Label("Editable filename").Style(s.Width(140))
				})
			}).Root.Style(s.Width(180))
			Attachment(AttachmentProps{ID: "next", Name: "Another file"}).Style(s.Width(180))
		}).Style(s.Width(260), s.Height(90))
	}, 400, 140, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Editable filename"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyEnd)
	r.Type(" end")
	r.Key(0, ui.KeyHome)
	r.Type("start ")
	if value.Get() != "start initial end" || state.X() != 0 {
		t.Fatalf("strip consumed descendant editor caret keys: value=%q X=%v", value.Get(), state.X())
	}
}
