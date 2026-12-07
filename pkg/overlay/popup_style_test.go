package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestInWindowPopoverAndHoverCardUseSharedStyles(t *testing.T) {
	for _, hover := range []bool{false, true} {
		name, firstWidth, secondWidth := "Popover", float32(288), float32(288)
		if hover {
			name, firstWidth, secondWidth = "Hover", 256, 288
		}
		t.Run(name, func(t *testing.T) {
			initial := *theme.Light()
			initial.Style = theme.StyleLyra
			tokens := ui.NewSignal(initial)
			open := ui.NewSignal(true)
			r := ui.NewTesterWith(func() {
				theme.ScopeFrom(func() *theme.Tokens { value := tokens.Get(); return &value }).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					trigger := ui.Button("Trigger").Style(s.Position(s.Absolute), s.Left(20), s.Top(20))
					draw := func() { ui.Box().Style(s.Width(30), s.Height(20)).Role(ui.RoleImage).Label("Content") }
					configure := func(panel ui.Element) { panel.Role(ui.RoleGroup).Label("Panel") }
					if hover {
						InWindowHoverCard(trigger, HoverCardProps{ConfigurePanel: configure}, draw)
					} else {
						InWindowPopover(trigger, open, PopoverProps{ConfigurePanel: configure}, draw)
					}
				})
			}, 620, 400, ui.TesterOptions{ReduceMotion: true})
			if hover {
				r.Key(0, ui.KeyTab)
			}
			check := func(width, padding float32) {
				t.Helper()
				panel := dialogBounds(t, r, ui.RoleGroup, "Panel")
				content := dialogBounds(t, r, ui.RoleImage, "Content")
				if panel.W != width || content.X-panel.X != padding || content.Y-panel.Y != padding {
					t.Fatalf("native panel=%+v content=%+v, want width %.0f and padding %.0f", panel, content, width, padding)
				}
			}
			check(firstWidth, 10)
			tokens.Update(func(value theme.Tokens) theme.Tokens { value.Style = theme.StyleRhea; return value })
			r.Frame()
			check(secondWidth, 16)
		})
	}
}
