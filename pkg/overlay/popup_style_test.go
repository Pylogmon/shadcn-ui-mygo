package overlay

import (
	"testing"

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
			tokens := theme.Light()
			tokens.Style = theme.StyleLyra
			open := true
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Children(func() {
					trigger := ui.Button(c, "Trigger").Absolute().Left(20).Top(20)
					draw := func() { ui.Box(c).Size(30, 20).Role(ui.RoleImage).Label("Content") }
					var panel ui.Element
					if hover {
						panel = InWindowHoverCard(c, trigger, HoverCardProps{}, draw)
					} else {
						panel = InWindowPopover(c, trigger, &open, PopoverProps{}, draw)
					}
					panel.Role(ui.RoleGroup).Label("Panel")
				})
			}, 620, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if hover {
				if err := r.Click("Trigger"); err != nil {
					t.Fatal(err)
				}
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
			tokens.Style = theme.StyleRhea
			r.Frame()
			check(secondWidth, 16)
		})
	}
}
