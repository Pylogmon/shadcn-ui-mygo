package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestNativeMenuSamplesItemsWhenOpened(t *testing.T) {
	for _, context := range []bool{false, true} {
		name := "dropdown"
		if context {
			name = "context"
		}
		t.Run(name, func(t *testing.T) {
			label := ui.NewSignal("Original action")
			builds := 0
			props := MenuProps{ItemsSource: func() []MenuItem {
				builds++
				return []MenuItem{{Key: "action", Label: label.Get()}}
			}}
			r := ui.NewTester(func() {
				ui.Current().SetMenuPresentation(ui.PopoverMenus)
				if context {
					NativeContextMenu(ui.Button("Actions"), props)
				} else {
					NativeDropdownMenu(props, func(b ui.Element) { button(b, "Actions", false) })
				}
			}, 400, 240)
			open := func() {
				t.Helper()
				click := r.Click
				if context {
					click = r.RightClick
				}
				if err := click("Actions"); err != nil {
					t.Fatal(err)
				}
			}
			open()
			label.Set("Updated action")
			r.Frame()
			if builds != 1 || !r.HasText("Original action") || r.HasText("Updated action") {
				t.Fatalf("open menu changed after its source updated: builds=%d, text=%v", builds, r.Texts())
			}
			r.Key(0, ui.KeyEscape)
			open()
			if builds != 2 || !r.HasText("Updated action") {
				t.Fatalf("reopened menu did not read the current source: builds=%d, text=%v", builds, r.Texts())
			}
		})
	}
}

func TestInWindowMenuThemeWrappersPreserveTranslucentBackdrop(t *testing.T) {
	for _, family := range []string{"dropdown", "context", "submenu"} {
		t.Run(family, func(t *testing.T) {
			open := ui.NewSignal(false)
			items := []MenuItem{{Key: "leaf", Label: "Leaf"}}
			if family == "submenu" {
				items = []MenuItem{{Key: "more", Label: "More", Children: items}}
			}
			r := ui.NewTester(func() {
				c := ui.Current()
				c.Root().Style(s.Background(s.RGB(0, 70, 220)))
				c.SetMenuPresentation(ui.PopoverMenus)
				theme.MenuScope(theme.Preset("neutral", true), theme.MenuOptions{Color: theme.MenuDefaultTranslucent}).Style(s.Background(s.Transparent), s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					if family == "context" {
						target := ui.Box().Style(s.Width(120), s.Height(32)).Focusable().Label("Document")
						InWindowContextMenu(target, MenuProps{Items: items})
					} else {
						InWindowDropdownMenu(open, MenuProps{Items: items}, func(b ui.Element) { button(b, "Actions", false) })
					}
				})
			}, 600, 300)
			if family == "context" {
				if err := r.RightClick("Document"); err != nil {
					t.Fatal(err)
				}
			} else if err := r.Click("Actions"); err != nil {
				t.Fatal(err)
			}
			if family == "submenu" {
				r.Key(0, ui.KeyDown)
				r.Key(0, ui.KeyRight)
			}
			item, ok := r.AccessByRole(ui.RoleMenuItem, "Leaf")
			if !ok {
				t.Fatal("menu content missing")
			}
			pixel := r.Image().RGBAAt(int(item.Bounds.X+item.Bounds.W-24), int(item.Bounds.Y+item.Bounds.H/2))
			if int(pixel.B)-int(pixel.R) < 20 {
				t.Fatalf("theme wrapper covered the blue backdrop: %v", pixel)
			}
		})
	}
}
