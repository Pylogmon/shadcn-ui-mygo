package overlay

import (
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func showBaseMotionToast(state *ToasterState, id string, height float32, fill s.Color, closed func()) {
	state.Show(ui.Toast{ID: id, Title: id, Timeout: -1, OnClose: closed}, ToastOptions{
		Layout: ToastLayoutBase, Unstyled: true,
		Content: func() { ui.Box().Style(s.Height(height), s.Background(fill)) },
	})
}

func baseMotionPixels(r *ui.Tester, fill s.Color) image.Rectangle {
	pixels := r.Image()
	want := color.RGBA{R: fill.R, G: fill.G, B: fill.B, A: 255}
	var bounds image.Rectangle
	for y := pixels.Bounds().Min.Y; y < pixels.Bounds().Max.Y; y++ {
		for x := pixels.Bounds().Min.X; x < pixels.Bounds().Max.X; x++ {
			if pixels.RGBAAt(x, y) == want {
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return bounds
}

func TestBaseToastMotionEntersAndLeavesThroughViewportEdge(t *testing.T) {
	fill := s.RGB(201, 23, 45)
	for _, pos := range []ToastPosition{ToastBottomLeft, ToastTopLeft} {
		t.Run(string(pos), func(t *testing.T) {
			var state ToasterState
			props := ToasterProps{Position: pos, Width: 200}
			r := ui.NewTester(toastTestView(&state, &props), 800, 500)
			closed := 0
			showBaseMotionToast(&state, "base", 80, fill, func() { closed++ })
			r.Frame()
			if initial := baseMotionPixels(r, fill); !initial.Empty() {
				t.Fatalf("first frame should begin outside %s: %v", pos, initial)
			}
			r.Advance(85 * time.Millisecond)
			during := baseMotionPixels(r, fill)
			if during.Empty() || during.Dy() >= 80 {
				t.Fatalf("entrance should paint part of the card at full opacity: %v", during)
			}
			r.Advance(450 * time.Millisecond)
			settled := image.Rect(16, 404, 216, 484)
			if pos == ToastTopLeft {
				settled = image.Rect(16, 16, 216, 96)
			}
			if got := baseMotionPixels(r, fill); got != settled {
				t.Fatalf("settled card = %v, want %v", got, settled)
			}
			state.Dismiss("base")
			r.Frame()
			if _, ok := r.AccessByRole(ui.RoleListItem, "base"); ok {
				t.Fatal("closing toast remains in the accessibility tree")
			}
			r.Advance(50 * time.Millisecond)
			if part := baseMotionPixels(r, fill); part.Empty() || part == settled {
				t.Fatalf("ordinary exit should move the fully colored card: %v", part)
			}
			r.Advance(400 * time.Millisecond)
			if len(state.entries) != 1 || len(state.Toasts()) != 0 || closed != 1 {
				t.Fatalf("exit should remain rendered for its 500ms transition: entries=%d closed=%d", len(state.entries), closed)
			}
			r.Advance(52 * time.Millisecond)
			if len(state.entries) != 0 || r.FrameRequested() {
				t.Fatalf("completed exit did not retire: entries=%d frame=%v", len(state.entries), r.FrameRequested())
			}
		})
	}
}

func TestBaseToastMotionRepositionsStackWhenFrontStartsClosing(t *testing.T) {
	var state ToasterState
	props := ToasterProps{Position: ToastBottomLeft, Width: 200, Expand: true}
	fill := s.RGB(201, 23, 45)
	showBaseMotionToast(&state, "older", 48, fill, nil)
	showBaseMotionToast(&state, "front", 80, s.RGB(35, 69, 201), nil)
	r := ui.NewTester(toastTestView(&state, &props), 800, 500)
	r.Advance(time.Second)
	if got := baseMotionPixels(r, fill); got != image.Rect(16, 344, 216, 392) {
		t.Fatalf("expanded position = %v", got)
	}
	state.Dismiss("front")
	r.Frame()
	r.Advance(100 * time.Millisecond)
	if got := baseMotionPixels(r, fill); got.Min.Y <= 344 || got.Min.Y >= 436 {
		t.Fatalf("older card should follow the exit with intermediate geometry: %v", got)
	}
	r.Advance(420 * time.Millisecond)
	if got := baseMotionPixels(r, fill); got != image.Rect(16, 436, 216, 484) {
		t.Fatalf("promoted card did not settle to its own height: %v", got)
	}
}

func TestBaseToastMotionExpandsAndReversesFromPaintedStack(t *testing.T) {
	var state ToasterState
	expand := ui.NewSignal(false)
	props := ToasterProps{Presentation: func() ToastPresentation { return ToastPresentation{Position: ToastBottomLeft, Expand: expand.Get()} }, Position: ToastBottomLeft, Width: 200}
	fill := s.RGB(201, 23, 45)
	showBaseMotionToast(&state, "older", 48, fill, nil)
	showBaseMotionToast(&state, "front", 80, s.RGB(35, 69, 201), nil)
	r := ui.NewTester(toastTestView(&state, &props), 800, 500)
	r.Advance(time.Second)
	peek := image.Rect(26, 392, 206, 404)
	if got := baseMotionPixels(r, fill); got != peek {
		t.Fatalf("collapsed card should shrink by 10%% and peek exactly 12 DIP: %v", got)
	}
	expand.Set(true)
	r.Frame()
	first := baseMotionPixels(r, fill)
	if first.Dx() < peek.Dx() || first.Dx() >= 200 || first.Min.Y > peek.Min.Y || first.Min.Y < 368 {
		t.Fatalf("expand skipped its first intermediate frame: %v", first)
	}
	r.Advance(100 * time.Millisecond)
	r.Frame()
	intermediate := baseMotionPixels(r, fill)
	if intermediate.Dx() <= peek.Dx() || intermediate.Dx() >= 200 || intermediate.Min.Y >= 392 || intermediate.Min.Y <= 344 {
		t.Fatalf("expanded card should interpolate scale and position: %v", intermediate)
	}
	expand.Set(false)
	r.Frame()
	reversed := baseMotionPixels(r, fill)
	if reversed.Dx() >= intermediate.Dx() || reversed.Dx() < peek.Dx() || reversed.Min.Y < intermediate.Min.Y || reversed.Min.Y >= peek.Min.Y {
		t.Fatalf("interrupted expansion did not reverse from the painted geometry: before=%v after=%v", intermediate, reversed)
	}
	r.Advance(520 * time.Millisecond)
	if got := baseMotionPixels(r, fill); got != peek || r.FrameRequested() {
		t.Fatalf("reversal did not settle: paint=%v frame=%v", got, r.FrameRequested())
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	expand.Set(true)
	r.Frame()
	if got := baseMotionPixels(r, fill); got != image.Rect(16, 344, 216, 392) {
		t.Fatalf("reduced motion should immediately place the expanded stack: %v", got)
	}
	state.Dismiss("front")
	r.Frame()
	if got := baseMotionPixels(r, fill); got != image.Rect(16, 436, 216, 484) || len(state.entries) != 1 {
		t.Fatalf("reduced motion should immediately remove and replace the front card: paint=%v rows=%d", got, len(state.entries))
	}
}

func TestBaseToastMotionSwipeExitFollowsReleasedDirection(t *testing.T) {
	var state ToasterState
	props := ToasterProps{Width: 200, SwipeDirections: []ToastSwipeDirection{ToastSwipeLeft}}
	fill := s.RGB(201, 23, 45)
	closed := 0
	showBaseMotionToast(&state, "swipe", 80, fill, func() { closed++ })
	r := ui.NewTester(toastTestView(&state, &props), 800, 500)
	r.Advance(time.Second)
	r.Press(ui.Point{X: 650, Y: 440}, 0)
	r.MoveTo(ui.Point{X: 590, Y: 440})
	released := baseMotionPixels(r, fill)
	if released != image.Rect(524, 404, 724, 484) {
		t.Fatalf("held swipe must follow the pointer: %v", released)
	}
	r.Release(ui.Point{X: 590, Y: 440})
	r.Advance(250 * time.Millisecond)
	if during := baseMotionPixels(r, fill); during.Empty() || during.Min.X >= released.Min.X-200 || during.Min.Y != released.Min.Y {
		t.Fatalf("swiped toast must travel more than one card width with its axis and opacity preserved: released=%v during=%v", released, during)
	}
	if len(state.entries) != 1 || closed != 1 {
		t.Fatalf("swiped toast did not use its 500ms exit: entries=%d closed=%d", len(state.entries), closed)
	}
	r.Advance(270 * time.Millisecond)
	if len(state.entries) != 0 || closed != 1 || !baseMotionPixels(r, fill).Empty() {
		t.Fatalf("swiped toast did not retire once: entries=%d closed=%d", len(state.entries), closed)
	}
}

func TestBaseToastMotionFadesStyledContentAndMeasuresHeight(t *testing.T) {
	var state ToasterState
	expand := ui.NewSignal(false)
	props := ToasterProps{Presentation: func() ToastPresentation { return ToastPresentation{Position: ToastBottomLeft, Expand: expand.Get()} }, Position: ToastBottomLeft, Width: 240}
	fill := s.RGB(201, 23, 45)
	state.Show(ui.Toast{Title: "older", Timeout: -1}, ToastOptions{
		Layout: ToastLayoutBase,
		Content: func() {
			ui.Box().Style(s.Width(60), s.Height(40), s.Background(fill)).Role(ui.RoleImage).Label("body swatch")
		},
	})
	height := ui.NewSignal(float32(42))
	front := ui.Toast{ID: "front", Title: "front", Timeout: -1}
	state.Show(front, ToastOptions{
		Layout:  ToastLayoutBase,
		Content: func() { ui.Box().Style(s.Height(height)) },
	})
	r := ui.NewTester(toastTestView(&state, &props), 800, 500)
	r.Advance(time.Second)
	if _, ok := r.AccessByRole(ui.RoleImage, "body swatch"); ok || !baseMotionPixels(r, fill).Empty() {
		t.Fatal("collapsed card should hide the styled body from paint and accessibility")
	}
	expand.Set(true)
	r.Frame()
	r.Advance(100 * time.Millisecond)
	swatch, ok := r.AccessByRole(ui.RoleImage, "body swatch")
	if !ok {
		t.Fatal("expanded card did not expose its body")
	}
	part := r.Image().RGBAAt(int(swatch.Bounds.X+swatch.Bounds.W/2), int(swatch.Bounds.Y+swatch.Bounds.H/2))
	if part.R < fill.R || part.G <= fill.G || part.G >= 200 || part.B <= fill.B || part.B >= 200 {
		t.Fatalf("styled body did not fade independently of the card: %v", part)
	}
	r.Advance(180 * time.Millisecond)
	if baseMotionPixels(r, fill).Empty() || !r.FrameRequested() {
		t.Fatal("content opacity should finish at 250ms while the stack is still moving")
	}
	r.Advance(250 * time.Millisecond)
	start := toastTestNode(t, r, "front").Bounds
	height.Update(func(h float32) float32 { return h + 60 })
	state.Update(front.ID, front)
	r.Frame()
	r.Advance(70 * time.Millisecond)
	mid := toastTestNode(t, r, "front").Bounds
	if mid.H <= start.H || mid.H >= start.H+60 || mid.Y+mid.H != start.Y+start.H {
		t.Fatalf("height should interpolate without moving the bottom edge: start=%v during=%v", start, mid)
	}
	r.Advance(105 * time.Millisecond)
	if got := toastTestNode(t, r, "front").Bounds; got.H != start.H+60 || got.Y+got.H != start.Y+start.H {
		t.Fatalf("height should finish at 150ms independently of stack travel: start=%v after=%v", start, got)
	}
}

func TestBaseToastMotionTransitionsLimitedCards(t *testing.T) {
	var state ToasterState
	limit := 1
	props := ToasterProps{Position: ToastBottomLeft, Width: 200, VisibleToasts: &limit}
	fill := s.RGB(201, 23, 45)
	showBaseMotionToast(&state, "older", 48, fill, nil)
	r := ui.NewTester(toastTestView(&state, &props), 800, 500)
	r.Advance(time.Second)
	showBaseMotionToast(&state, "front", 80, s.RGB(35, 69, 201), nil)
	r.Frame()
	pixel := r.Image().RGBAAt(116, 460)
	if _, ok := r.AccessByRole(ui.RoleListItem, "older"); ok || pixel.R < 180 || pixel.G >= pixel.R-8 {
		t.Fatalf("limited card should become inert as its fade begins: %v", pixel)
	}
	r.Advance(520 * time.Millisecond)
	if !baseMotionPixels(r, fill).Empty() {
		t.Fatal("limited card still paints after its fade")
	}
	state.Dismiss("front")
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleListItem, "older"); !ok || !baseMotionPixels(r, fill).Empty() {
		t.Fatal("promoted card should be accessible as its fade begins")
	}
	r.Advance(520 * time.Millisecond)
	if got := baseMotionPixels(r, fill); got != image.Rect(16, 436, 216, 484) {
		t.Fatalf("promoted card should fade in and return to the front: %v", got)
	}
}
