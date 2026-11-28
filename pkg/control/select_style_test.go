package control

import (
	"math"

	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestSelectAlignedRestyleKeepsFocusAndValueCenter(t *testing.T) {
	tokens := theme.Light()
	state := SelectState{Value: SelectSelection{"2", true}, Open: true}
	options := selectSourceOptions(5)
	var runtime *selectRuntime
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			ui.Box(c).Absolute().Left(150).Top(200).Children(func() {
				SelectRoot(c, &state, SelectRootProps{Options: options}, func(b *SelectScope) {
					runtime = b.f.s
					b.Trigger(c, SelectTriggerProps{Label: "Aligned"}, nil).Width(188)
					b.Content(c, SelectContentProps{}, func() { b.optionList(c, "Choices", nil) })
				})
			})
		})
	}, 600, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tokens.Style = theme.StyleSera
	r.Frame()
	active := selectSourceOption(t, r, "Item 02")
	value := runtime.valueBox
	if !runtime.aligned || !active.Focused || !active.Selected || active.Bounds.H != 36 || !state.Open {
		t.Fatalf("restyling lost native focus, selection or aligned placement: %+v", active)
	}
	if delta := active.Bounds.Y + active.Bounds.H/2 - value.Y - value.H/2; math.Abs(float64(delta)) > 1 {
		t.Fatalf("Sera option center moved away from the trigger value: delta %.2f", delta)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if state.Open || state.Value != (SelectSelection{"3", true}) || !r.Focused("Aligned") {
		t.Fatalf("restyled list failed to select and restore trigger focus: %+v", state)
	}
}
