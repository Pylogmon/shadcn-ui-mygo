package display

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestKbdUsesThemeBodyFamilyInsideSpecializedFontScope(t *testing.T) {
	native := theme.Light().Theme()
	native.Font = "serif"
	view := func(parent, override string) func() {
		return func() {
			ui.Themed(native).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(native.Background)).Children(func() {
				ui.Column().Style(s.Padding(20), s.Font(parent)).Children(func() {
					key := Kbd("Command").Label("Key cap")
					if override != "" {
						key.Style(s.Font(override))
					}
				})
			})
		}
	}
	monospaceParent := ui.NewTester(view("monospace", ""), 250, 100)
	reference := ui.NewTester(view("serif", ""), 250, 100)
	if !bytes.Equal(monospaceParent.Image().Pix, reference.Image().Pix) {
		t.Fatal("keycap inherited a specialized parent font instead of the configured body family")
	}
	custom := ui.NewTester(view("serif", "monospace"), 250, 100)
	if bytes.Equal(custom.Image().Pix, reference.Image().Pix) {
		t.Fatal("keycap's explicit fluent font override did not apply")
	}
}
