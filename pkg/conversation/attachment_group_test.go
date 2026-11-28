package conversation

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func attachmentStrip(c *ui.Context, state *ui.ScrollState, count int) ui.Element {
	return AttachmentGroupWith(c, AttachmentGroupProps{State: state, Label: "Attachment strip"}, func(c *ui.Context) {
		for i := 0; i < count; i++ {
			AttachmentWith(c.Key(i), AttachmentProps{Name: fmt.Sprintf("Attachment %d", i+1)}, nil).
				Root.Size(180, 50).Radius(0).Border(0, ui.Transparent).Background(ui.RGB(200, 40, 60))
		}
	}).Size(260, 70)
}

func TestAttachmentGroupFadeUsesNativeOffsetAndLogicalEdges(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			var state ui.ScrollState
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Apply(c)
				ui.Box(c).Fill().Background(ui.RGB(255, 255, 255)).Children(func() { attachmentStrip(c, &state, 4) })
			}, 400, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
				t.Fatalf("initial fade did not reveal native logical start: start=%v end=%v max=%v", sample(start), sample(end), state.MaxX)
			}
			state.X = 100
			r.Frame()
			if sample(start).G < 180 || sample(end).G < 180 {
				t.Fatalf("middle scroll should fade both edges: start=%v end=%v", sample(start), sample(end))
			}
			state.X = state.MaxX
			r.Frame()
			if sample(start).G < 200 || colorDistance(sample(end), full) > 2 {
				t.Fatalf("final fade did not reveal native logical end: start=%v end=%v", sample(start), sample(end))
			}
			if r.FramePending() {
				t.Fatal("static scroll mask scheduled an animation loop")
			}
		})
	}
}

func TestAttachmentGroupNativeWheelSnapsAndKeyboardScrolls(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			var state ui.ScrollState
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Apply(c)
				attachmentStrip(c, &state, 4)
			}, 400, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r.SetDirection(direction)
			bounds, _ := r.Find("Attachment strip")
			delta := float32(100)
			if direction == ui.RightToLeft {
				delta = -delta
			}
			r.Scroll(bounds.X+100, bounds.Y+30, delta, 0)
			r.Advance(151 * time.Millisecond)
			if math.Abs(float64(state.X-188)) > .1 || state.MaxX != 496 {
				t.Fatalf("expected a 4-DIP snap inset with unchanged scroll reach: X=%v max=%v", state.X, state.MaxX)
			}
			card, ok := r.AccessByRole(ui.RoleGroup, "Attachment 2")
			leading := card.Bounds.X - bounds.X
			if direction == ui.RightToLeft {
				leading = bounds.X + bounds.W - card.Bounds.X - card.Bounds.W
			}
			if !ok || math.Abs(float64(leading-4)) > .1 || card.Bounds.W != 180 {
				t.Fatalf("snap shifted the card's visible width or failed to inset it: card=%+v, leading=%v", card.Bounds, leading)
			}
			state.Handle.Focus()
			r.Frame()
			r.Key(0, ui.KeyEnd)
			if state.X != state.MaxX || state.MaxX <= 0 {
				t.Fatalf("native End did not reach strip end: X=%v max=%v", state.X, state.MaxX)
			}
			r.Key(0, ui.KeyHome)
			if state.X != 0 {
				t.Fatalf("native Home did not return to strip start: X=%v", state.X)
			}
		})
	}
}

func TestAttachmentGroupFocusSnapKeepsInsetAfterReorderAndResize(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			var target ui.Handle
			var scroll ui.ScrollState
			width := float32(260)
			ids := []string{"a", "b", "c", "d"}
			r := ui.NewTesterWith(func(c *ui.Context) {
				AttachmentGroupWith(c, AttachmentGroupProps{State: &scroll, Label: "Files"}, func(c *ui.Context) {
					for _, id := range ids {
						AttachmentWith(c, AttachmentProps{ID: id, Name: "File " + id}, func(card *AttachmentParts) {
							button := card.ButtonTrigger("Open " + id)
							if id == "b" {
								button.Bind(&target)
							}
						}).Root.Size(180, 60)
					}
				}).Size(width, 80).Gap(20)
			}, 410, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
				if !groupOK || !cardOK || !buttonOK || !button.Focused || math.Abs(float64(leading-4)) > .1 || math.Abs(float64(scroll.X-offset)) > .1 {
					t.Fatalf("focus reveal lost its inset or card identity: offset=%v leading=%v focused=%v", scroll.X, leading, button.Focused)
				}
			}
			check(196)
			ids = append([]string{"new"}, ids...)
			r.Frame()
			check(396)
			width = 275
			r.Frame()
			check(396)
		})
	}
}

func TestAttachmentGroupNativeTouchSnapsAfterRelease(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			var state ui.ScrollState
			r := ui.NewTesterWith(func(c *ui.Context) {
				attachmentStrip(c, &state, 4)
			}, 400, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r.SetDirection(direction)
			bounds, _ := r.Find("Attachment strip")
			x, y, sign := bounds.X+130, bounds.Y+30, float32(1)
			if direction == ui.RightToLeft {
				sign = -1
			}
			r.TouchDown(1, x, y)
			r.FingerDown(x, y)
			r.TouchMove(1, x-sign*20, y)
			r.FingerMove(x-sign*20, y)
			r.TouchMove(1, x-sign*130, y)
			r.FingerMove(x-sign*130, y)
			r.Advance(200 * time.Millisecond)
			if state.X != 110 {
				t.Fatalf("native drag must follow the finger until release, got %v", state.X)
			}
			r.TouchUp(1, x-sign*130, y)
			r.FingerUp(x-sign*130, y)
			r.Advance(200 * time.Millisecond)
			card, ok := r.AccessByRole(ui.RoleGroup, "Attachment 2")
			leading := card.Bounds.X - bounds.X
			if direction == ui.RightToLeft {
				leading = bounds.X + bounds.W - card.Bounds.X - card.Bounds.W
			}
			if state.X != 188 || !ok || leading != 4 {
				t.Fatalf("release should snap to the next card with its inset: X=%v leading=%v", state.X, leading)
			}
		})
	}
}

func TestAttachmentGroupTouchUsesTheSamePaddedViewportAsTheWheel(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(map[ui.Direction]string{ui.LeftToRight: "LTR", ui.RightToLeft: "RTL"}[direction], func(t *testing.T) {
			const start = 22
			var state ui.ScrollState
			firstWidth, end := float32(180), float32(11)
			r := ui.NewTesterWith(func(c *ui.Context) {
				AttachmentGroupWith(c, AttachmentGroupProps{State: &state, Label: "Files", PaddingStart: start, PaddingEnd: end}, func(c *ui.Context) {
					AttachmentWith(c.Key("first"), AttachmentProps{Name: "First file"}, nil).Root.Size(firstWidth, 50)
					AttachmentWith(c.Key("second"), AttachmentProps{Name: "Second file"}, nil).Root.Size(180, 50)
					AttachmentWith(c.Key("third"), AttachmentProps{Name: "Third file"}, nil).Root.Size(180, 50)
				}).Size(260, 70)
			}, 400, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
				if !ok || state.X != 188 || leading != start+attachmentSnapInset {
					t.Errorf("%s aligned the second card at X=%g, leading=%g", source, state.X, leading)
				}
			}
			pan := func(id uint64, distance float32) {
				t.Helper()
				x1, x2 := x-sign*20, x-sign*(20+distance)
				r.TouchDown(id, x, y)
				r.FingerDown(x, y)
				r.TouchMove(id, x1, y)
				r.FingerMove(x1, y)
				r.TouchMove(id, x2, y)
				r.FingerMove(x2, y)
				if state.X != distance {
					t.Fatalf("native pan stopped at %g, want %g", state.X, distance)
				}
				r.TouchUp(id, x2, y)
				r.FingerUp(x2, y)
				r.Advance(200 * time.Millisecond)
			}
			r.Wheel(x, y, 100*sign, 0)
			r.Advance(200 * time.Millisecond)
			checkSecond("wheel")
			state.X = 0
			r.Frame()
			pan(1, 110)
			checkSecond("touch")

			// The first snap area is 248 DIPs wide in a 227-DIP content
			// viewport. It covers the viewport at scroll offsets 0 through 17.
			firstWidth, state.X = 240, 0
			r.Frame()
			pan(2, 15)
			if state.X != 15 {
				t.Errorf("touch moved an oversized card within its valid snap range to %g", state.X)
			}
			end, state.X = 0, 0
			r.Frame()
			pan(3, 15)
			if state.X != 6 {
				t.Errorf("touch did not use the new padded viewport width: offset=%g, want 6", state.X)
			}
		})
	}
}

func TestAttachmentGroupTouchSnapFollowsThePanningFinger(t *testing.T) {
	for _, canceled := range []bool{false, true} {
		t.Run(fmt.Sprintf("canceled=%v", canceled), func(t *testing.T) {
			var state ui.ScrollState
			r := ui.NewTesterWith(func(c *ui.Context) {
				attachmentStrip(c, &state, 4)
			}, 400, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r.TouchDown(1, 180, 30)
			r.FingerDown(180, 30)
			r.TouchMove(1, 160, 30)
			r.FingerMove(160, 30)
			r.TouchMove(1, 50, 30)
			r.FingerMove(50, 30)
			if state.X != 110 {
				t.Fatalf("native pan did not reach the expected offset: %g", state.X)
			}
			r.TouchDown(2, 220, 30)
			want := float32(188)
			if canceled {
				r.TouchCancel(1)
				r.FingerCancel()
				want = 110
			} else {
				r.TouchUp(1, 50, 30)
				r.FingerUp(50, 30)
			}
			r.Advance(200 * time.Millisecond)
			if state.X != want {
				t.Errorf("finishing the pan with a second contact still down: offset=%g, want %g", state.X, want)
			}
			r.TouchUp(2, 220, 30)
			r.Advance(time.Second)
			if state.X != want || r.FramePending() {
				t.Errorf("lifting the second contact changed the finished pan: offset=%g, want %g, pending=%v", state.X, want, r.FramePending())
			}
		})
	}
}

func TestAttachmentGroupNativeTouchWaitsForFling(t *testing.T) {
	var state ui.ScrollState
	r := ui.NewTester(func(c *ui.Context) {
		attachmentStrip(c, &state, 4)
	}, 400, 120)
	r.TouchDown(1, 180, 30)
	r.FingerDown(180, 30)
	for _, x := range []float32{160, 140, 120, 100} {
		r.Advance(60 * time.Millisecond)
		r.TouchMove(1, x, 30)
		r.FingerMove(x, 30)
	}
	releasedAt := state.X
	r.TouchUp(1, 100, 30)
	r.FingerUp(100, 30)
	r.Advance(180 * time.Millisecond)
	if state.X <= releasedAt || state.Scrolling() {
		t.Fatalf("native fling should run before snapping: X=%v released=%v scrolling=%v", state.X, releasedAt, state.Scrolling())
	}
	r.Advance(4 * time.Second)
	if state.X != 188 {
		t.Fatalf("fling should snap after settling, got %v", state.X)
	}
}

func TestAttachmentGroupNativeTouchLeavesVerticalPanAndNewOffsetAlone(t *testing.T) {
	var outer, state ui.ScrollState
	r := ui.NewTesterWith(func(c *ui.Context) {
		ui.Scroll(c).Size(400, 150).TrackScroll(&outer).Children(func() {
			attachmentStrip(c, &state, 4)
			ui.Box(c).Size(400, 200).Shrink(0)
		})
	}, 400, 150, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	state.X = 40
	r.Frame()
	r.TouchDown(1, 150, 60)
	r.FingerDown(150, 60)
	r.TouchMove(1, 150, 40)
	r.FingerMove(150, 40)
	r.TouchMove(1, 150, 20)
	r.FingerMove(150, 20)
	r.TouchUp(1, 150, 20)
	r.FingerUp(150, 20)
	r.Advance(200 * time.Millisecond)
	if outer.Y != 20 || state.X != 40 {
		t.Fatalf("vertical pan should scroll the parent and preserve X: Y=%v X=%v", outer.Y, state.X)
	}

	r.TouchDown(2, 150, 20)
	r.FingerDown(150, 20)
	r.TouchMove(2, 130, 20)
	r.FingerMove(130, 20)
	r.TouchMove(2, 60, 20)
	r.FingerMove(60, 20)
	if state.X != 110 {
		t.Fatalf("expected horizontal pan before explicit scroll, got %v", state.X)
	}
	r.TouchUp(2, 60, 20)
	r.FingerUp(60, 20)
	state.X = 58
	r.Frame()
	r.Advance(200 * time.Millisecond)
	if state.X != 58 {
		t.Fatalf("touch snap overrode the caller's newer offset: X=%v", state.X)
	}
}

func TestAttachmentGroupContainsHorizontalBoundaryAndLeavesVerticalWheel(t *testing.T) {
	var parent, group ui.ScrollState
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		ui.ScrollBoth(c).Size(360, 100).TrackScroll(&parent).Children(func() {
			ui.Column(c).Width(700).Children(func() {
				attachmentStrip(c, &group, 4)
				ui.Box(c).Size(700, 400)
			})
		})
	}, 400, 150, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	group.X = group.MaxX
	r.Frame()
	r.Scroll(100, 30, 100, 0)
	if parent.X != 0 || group.X != group.MaxX {
		t.Fatalf("horizontal boundary chained to parent: parent=%v group=%v/%v", parent.X, group.X, group.MaxX)
	}
	r.Scroll(100, 30, 0, 30)
	if parent.Y != 30 {
		t.Fatalf("vertical wheel was swallowed by horizontal strip: parentY=%v", parent.Y)
	}
}

func TestAttachmentGroupKeysPreserveEditorFocusAndCompositionWhenReordered(t *testing.T) {
	tokens := theme.Light()
	ids := []string{"a", "b", "c"}
	values := map[string]*string{}
	for _, id := range []string{"a", "b", "c", "new"} {
		value := ""
		values[id] = &value
	}
	var state ui.ScrollState
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Children(func() {
			AttachmentGroupWith(c, AttachmentGroupProps{State: &state, Label: "Editable attachments"}, func(c *ui.Context) {
				for _, id := range ids {
					AttachmentWith(c, AttachmentProps{ID: id, Name: id}, func(a *AttachmentParts) {
						a.Content(func(c *ui.Context) { ui.TextInput(c, values[id]).Label("Rename " + id).Width(140) })
					}).Root.Width(180)
				}
			}).Size(260, 80)
		})
	}, 400, 130, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := r.Click("Rename a"); err != nil {
		t.Fatal(err)
	}
	r.Type("first")
	r.Compose("文", 1)
	ids = []string{"new", "a", "b", "c"}
	tokens.Style = theme.StyleSera
	r.Frame()
	if !r.Focused("Rename a") {
		t.Fatal("stable attachment ID lost focused native editor on prepend and restyle")
	}
	r.Compose("文档", 2)
	r.Type("文档")
	if *values["a"] != "first文档" || *values["new"] != "" {
		t.Fatalf("IME composition moved to another keyed attachment: a=%q new=%q", *values["a"], *values["new"])
	}
}

func TestAttachmentGroupHomeEndLeavesDescendantEditorCaretKeys(t *testing.T) {
	var state ui.ScrollState
	value := "initial"
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		AttachmentGroupWith(c, AttachmentGroupProps{State: &state}, func(c *ui.Context) {
			AttachmentWith(c, AttachmentProps{ID: "editor"}, func(a *AttachmentParts) {
				a.Content(func(c *ui.Context) { ui.TextInput(c, &value).Label("Editable filename").Width(140) })
			}).Root.Width(180)
			Attachment(c, AttachmentProps{ID: "next", Name: "Another file"}).Width(180)
		}).Size(260, 90)
	}, 400, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := r.Click("Editable filename"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyEnd)
	r.Type(" end")
	r.Key(0, ui.KeyHome)
	r.Type("start ")
	if value != "start initial end" || state.X != 0 {
		t.Fatalf("strip consumed descendant editor caret keys: value=%q X=%v", value, state.X)
	}
}
