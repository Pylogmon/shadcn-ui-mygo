package desktop

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type sizeBackend struct {
	fakeBackend
	sizes [][2]int
}
type sizeSurface struct {
	*fakeSurface
	backend *sizeBackend
}

func (b *sizeBackend) Open(spec Spec, view func(), closed func()) (Surface, error) {
	s, err := b.fakeBackend.Open(spec, view, closed)
	if err != nil {
		return nil, err
	}
	return &sizeSurface{s.(*fakeSurface), b}, nil
}
func (s *sizeSurface) SetSize(width, height int) {
	s.spec.Width, s.spec.Height = width, height
	s.backend.sizes = append(s.backend.sizes, [2]int{width, height})
}
func TestPopoverSizeCapabilityPreservesIndependentTree(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(map[bool]string{false: "shadcn", true: "native"}[native], func(t *testing.T) {
			b := &sizeBackend{}
			h := NewHostWithBackend(b)
			open := ui.NewSignal(true)
			size := ui.NewSignal([2]int{240, 180})
			created := 0
			parent := ui.NewTester(func() {
				theme.Apply()

				anchor := ui.Button("Resize")
				props := PopoverProps{Size: func() (int, int) {
					current := size.Get()
					return current[0], current[1]
				}}
				content := func() {
					body := ui.Column()
					created++
					value := ui.NewSignal(0)
					body.Children(func() {
						ui.Button("Increment").OnClick(func() { value.Update(func(n int) int { return n + 1 }) })
						ui.Text(func() string { return fmt.Sprintf("Value %d", value.Get()) })
					})
				}
				var err error
				if native {
					err = NativePopover(h, "resizable", anchor, open, props, content)
				} else {
					err = Popover(h, "resizable", anchor, open, props, content)
				}
				if err != nil {
					t.Fatal(err)
				}
			}, 500, 300)
			child := ui.NewTester(b.surfaces[0].view, 240, 180)
			child.Advance(300 * time.Millisecond)
			baseline := created
			child.Click("Increment")
			size.Set([2]int{420, 280})
			parent.Frame()
			child.Resize(420, 280)
			if len(b.surfaces) != 1 || b.surfaces[0].closes != 0 || len(b.sizes) != 1 || b.sizes[0] != [2]int{420, 280} {
				t.Fatalf("resized by recreation: surfaces=%d sizes=%v", len(b.surfaces), b.sizes)
			}
			if created != baseline || !child.HasText("Value 1") {
				t.Fatalf("resize lost child state created=%d baseline=%d texts=%v", created, baseline, child.Texts())
			}
			parent.Frame()
			if len(b.sizes) != 1 {
				t.Fatal("idle frame resized again")
			}
		})
	}
}
func TestPopoverSizeCapabilityStillRecreatesImmutableNativeOptions(t *testing.T) {
	b := &sizeBackend{}
	h := NewHostWithBackend(b)
	open := ui.NewSignal(true)
	focusable := ui.NewSignal(true)
	parent := ui.NewTester(func() {

		anchor := ui.Button("Trigger")
		if err := Popover(h, "options", anchor, open, PopoverProps{Width: 240, Height: 180, NonFocusableSource: func() bool { return !focusable.Get() }}, func() { ui.Text("Content") }); err != nil {
			t.Fatal(err)
		}
	}, 500, 300)
	focusable.Set(false)
	parent.Frame()
	if len(b.surfaces) != 2 || b.surfaces[0].closes != 1 || len(b.sizes) != 0 {
		t.Fatal("immutable changes did not replace native surface")
	}
}
func TestPopoverParentDirectionPropagatesAndRefreshesOpenChild(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(map[bool]string{false: "shadcn", true: "native"}[native], func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			open := ui.NewSignal(true)
			direction := ui.NewSignal(ui.RightToLeft)
			childDirection := ui.LeftToRight
			parent := ui.NewTester(func() {

				root := ui.Column().Direction(direction.Peek())
				ui.Watch(direction.Get, func(next, _ ui.Direction) { root.Direction(next) })
				root.Children(func() {
					anchor := ui.Button("Direction")
					fn := Popover
					if native {
						fn = NativePopover
					}
					if err := fn(h, "direction", anchor, open, PopoverProps{}, func() {
						child := ui.Current()
						ui.Watch(child.Direction, func(direction, _ ui.Direction) { childDirection = direction })
						ui.Row().Children(func() { ui.Text("First"); ui.Text("Second") })
					}); err != nil {
						t.Fatal(err)
					}
				})
			}, 500, 300)
			child := ui.NewTester(b.surfaces[0].view, 280, 180)
			child.Advance(300 * time.Millisecond)
			if childDirection != ui.RightToLeft {
				t.Fatal("parent RTL did not cross native Context boundary")
			}
			first, _ := child.Find("First")
			second, _ := child.Find("Second")
			if first.X <= second.X {
				t.Fatal("native child did not lay out right to left")
			}
			parent.Frame()
			parent.Frame()
			b.surfaces[0].invalidates = 0
			direction.Set(ui.LeftToRight)
			parent.Frame()
			if b.surfaces[0].invalidates != 1 || len(b.surfaces) != 1 {
				t.Fatal("live direction change did not invalidate existing child once")
			}
			child.Frame()
			if childDirection != ui.LeftToRight {
				t.Fatal("open native child retained old direction")
			}
			parent.Frame()
			if b.surfaces[0].invalidates != 1 {
				t.Fatal("stable direction kept invalidating child")
			}
		})
	}
}

func TestPopoverWithoutSizeCapabilityKeepsReplacementBehavior(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	open := ui.NewSignal(true)
	width := ui.NewSignal(240)
	parent := ui.NewTester(func() {

		if err := Popover(h, "fallback", ui.Button("Resize"), open, PopoverProps{Size: func() (int, int) { return width.Get(), 180 }}, func() { ui.Text("Content") }); err != nil {
			t.Fatal(err)
		}
	}, 500, 300)
	width.Set(420)
	parent.Frame()
	if len(b.surfaces) != 2 || b.surfaces[0].closes != 1 {
		t.Fatal("legacy surface without SetSize did not recreate")
	}
}
