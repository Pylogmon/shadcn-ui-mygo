package display

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAlertVisualIconSlotCannotCreateHiddenKeyboardStop(t *testing.T) {
	r := displayTester(func() {
		AlertWith(AlertProps{Title: "Notice"}, AlertSlots{Icon: func() { ui.Button("Hidden icon control") }})
		ui.Button("Visible next action")
	})
	r.Key(0, ui.KeyTab)
	if !r.Focused("Visible next action") {
		t.Fatal("decorative icon slot retained an invisible keyboard target")
	}
}
