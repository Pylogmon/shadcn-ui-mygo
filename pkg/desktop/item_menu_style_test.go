package desktop

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestDropdownMenuExtraSmallItemUsesOnlyItsBorderPadding(t *testing.T) {
	for _, dropdown := range []bool{false, true} {
		name, wantX, wantY := "Plain", float32(11), float32(9)
		build := Menu
		if dropdown {
			name, wantX, wantY, build = "Dropdown", 1, 1, DropdownMenu
		}
		t.Run(name, func(t *testing.T) {
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			open := true
			state := MenuState{}
			options := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
			ui.NewTesterWith(func(c *ui.Context) {
				theme.Apply(c)
				props := MenuProps{
					Items: []overlay.MenuItem{{Key: "report", Label: "Report"}}, Width: 240, ItemHeight: 60,
					ItemContent: func(child *ui.Context, _ overlay.MenuItem) {
						display.Item(child, display.ItemProps{
							Label: "Report item", Size: display.ItemExtraSmall,
							Leading: func() { ui.Text(child, "Thumbnail").FontSize(12).Size(16, 16) },
						})
					},
				}
				if _, err := build(c, host, "reports", ui.Button(c, "Open"), &open, &state, props); err != nil {
					t.Fatal(err)
				}
			}, 400, 240, options)
			if len(backend.surfaces) != 1 {
				t.Fatal("expected an independent menu")
			}
			child := ui.NewTesterWith(backend.surfaces[0].view, 250, 140, options)
			item, itemOK := child.Find("Report item")
			media, mediaOK := child.Find("Thumbnail")
			if !itemOK || !mediaOK || media.X-item.X != wantX || media.Y-item.Y != wantY {
				t.Fatalf("item padding differs in %s menu: item=%v media=%v want=%v,%v", name, item, media, wantX, wantY)
			}
		})
	}
}
