package control

import (
	"math"

	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestSelectAlignedRestyleKeepsFocusAndValueCenter(t *testing.T) {
	tokens := theme.Light()
	profile := ui.NewSignal(theme.StyleVega)
	state := testSignalValue(SelectState{Value: SelectSelection{"2", true}, Open: true})
	options := selectSourceOptions(5)
	var runtime *SelectScope
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens { current := *tokens; current.Style = profile.Get(); return &current }).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Box().Style(style.Position(style.Absolute), style.Left(150), style.Top(200)).Children(func() {
				SelectRoot(state, SelectRootProps{Options: options}, func(b *SelectScope) {
					runtime = b
					b.Trigger(SelectTriggerProps{Label: "Aligned"}, nil).Style(style.Width(188))
					b.Content(SelectContentProps{}, func() { b.optionList("Choices", nil) })
				})
			})
		})
	}, 600, 500, ui.TesterOptions{ReduceMotion: true})
	profile.Set(theme.StyleSera)
	r.Frame()
	r.Frame()
	active := selectSourceOption(t, r, "Item 02")
	value := runtime.value.LayoutBounds()
	if !active.Focused || !active.Selected || active.Bounds.H != 36 || !state.Get().Open {
		t.Fatalf("restyling lost native focus, selection or aligned placement: %+v", active)
	}
	if delta := active.Bounds.Y + active.Bounds.H/2 - value.Y - value.H/2; math.Abs(float64(delta)) > 1 {
		t.Fatalf("Sera option center moved away from the trigger value: delta %.2f", delta)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if state.Get().Open || state.Get().Value != (SelectSelection{"3", true}) || !r.Focused("Aligned") {
		t.Fatalf("restyled list failed to select and restore trigger focus: %+v", state.Get())
	}
}
