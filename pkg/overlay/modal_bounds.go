package overlay

import (
	"math"
	"sync"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ModalBounds describes the visible window surface that modal backdrops and
// panels should stay within, in DIPs. Zero bounds cover the whole window.
type ModalBounds struct {
	Top, Right, Bottom, Left float32
	Radius                   float32
}

type modalBoundsBinding struct {
	read func() ModalBounds
}

type modalBoundsSlot struct {
	current *ui.Signal[*modalBoundsBinding]
}

var modalBoundsRegistry sync.Map // map[*ui.Context]*modalBoundsSlot

// BindModalBounds associates live visible-surface bounds with the mounted
// window view so modal backdrops, blur, and sizing stay inside framed or
// rounded surfaces. Passing nil clears the binding.
func BindModalBounds(read func() ModalBounds) {
	c := ui.Current()
	if read == nil {
		if v, ok := modalBoundsRegistry.Load(c); ok {
			slot := v.(*modalBoundsSlot)
			slot.current.Set(nil)
			modalBoundsRegistry.CompareAndDelete(c, slot)
		}
		return
	}
	var slot *modalBoundsSlot
	if v, ok := modalBoundsRegistry.Load(c); ok {
		slot = v.(*modalBoundsSlot)
	} else {
		created := &modalBoundsSlot{current: ui.NewSignal[*modalBoundsBinding](nil)}
		actual, _ := modalBoundsRegistry.LoadOrStore(c, created)
		slot = actual.(*modalBoundsSlot)
	}
	binding := &modalBoundsBinding{read: read}
	slot.current.Set(binding)
	ui.OnCleanup(func() {
		if slot.current.Peek() == binding {
			slot.current.Set(nil)
			modalBoundsRegistry.CompareAndDelete(c, slot)
		}
	})
}

// ModalBoundsOf returns the active modal bounds for the current window, or
// zero bounds when unbound.
func ModalBoundsOf() ModalBounds {
	return modalBoundsIn(ui.Current(), false)
}

func modalBoundsIn(c *ui.Context, peek bool) ModalBounds {
	v, ok := modalBoundsRegistry.Load(c)
	if !ok {
		return ModalBounds{}
	}
	slot := v.(*modalBoundsSlot)
	var binding *modalBoundsBinding
	if peek {
		binding = slot.current.Peek()
	} else {
		binding = slot.current.Get()
	}
	if binding == nil || binding.read == nil {
		return ModalBounds{}
	}
	var raw ModalBounds
	if peek {
		raw = ui.Untrack(binding.read)
	} else {
		raw = binding.read()
	}
	return normalizeModalBounds(raw)
}

func normalizeModalBounds(b ModalBounds) ModalBounds {
	clamp := func(v float32) float32 {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 {
			return 0
		}
		return v
	}
	return ModalBounds{
		Top:    clamp(b.Top),
		Right:  clamp(b.Right),
		Bottom: clamp(b.Bottom),
		Left:   clamp(b.Left),
		Radius: clamp(b.Radius),
	}
}

func modalViewportSize(c *ui.Context) ui.Size {
	size := c.Size().Get()
	b := modalBoundsIn(c, false)
	return ui.Size{
		Width:  max(1, size.Width-b.Left-b.Right),
		Height: max(1, size.Height-b.Top-b.Bottom),
	}
}

func modalViewportSizePeek(c *ui.Context) ui.Size {
	size := c.Size().Peek()
	b := modalBoundsIn(c, true)
	return ui.Size{
		Width:  max(1, size.Width-b.Left-b.Right),
		Height: max(1, size.Height-b.Top-b.Bottom),
	}
}

func styleModalBackdropBounds(back ui.Element, c *ui.Context) {
	back.Style(
		mygostyle.Top(func() float32 { return modalBoundsIn(c, false).Top }),
		mygostyle.Right(func() float32 { return modalBoundsIn(c, false).Right }),
		mygostyle.Bottom(func() float32 { return modalBoundsIn(c, false).Bottom }),
		mygostyle.Left(func() float32 { return modalBoundsIn(c, false).Left }),
		mygostyle.Radius(func() float32 { return modalBoundsIn(c, false).Radius }),
		mygostyle.When(func() bool {
			b := modalBoundsIn(c, false)
			return b.Top > 0 || b.Right > 0 || b.Bottom > 0 || b.Left > 0 || b.Radius > 0
		}, mygostyle.Overflow(mygostyle.Clip)),
	)
}
