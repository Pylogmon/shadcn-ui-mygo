package desktop

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestSelectSharedStylesReachLiveDesktopLists(t *testing.T) {
	for _, variant := range []string{"Select", "SelectWith"} {
		t.Run(variant, func(t *testing.T) {
			tokens := theme.Light()
			profile := ui.NewSignal(theme.StyleMira)
			backend := &sizeBackend{}
			host := NewHostWithBackend(backend)
			options := []control.Option{{Value: "one", Label: "First"}, {Value: "two", Label: "Second"}}
			state := control.NewSelectState(control.SelectState{Value: control.SelectSelection{Value: "one", Valid: true}})
			value := ui.NewSignal("one")
			parent := ui.NewTesterWith(func() {

				theme.ScopeFrom(func() *theme.Tokens { current := *tokens; current.Style = profile.Get(); return &current }).Style(s.Padding(12)).Children(func() {
					var err error
					if variant == "Select" {
						_, err = Select(host, "style", value, control.SelectProps{Label: "Choose", Options: options})
					} else {
						_, err = SelectWith(host, "style", state, SelectWithProps{}, func() SelectViewProps {
							return SelectViewProps{Root: control.SelectRootProps{Options: options}, Trigger: control.SelectTriggerProps{Label: "Choose"}}
						})
					}
					if err != nil {
						t.Fatal(err)
					}
				})
			}, 280, 200, ui.TesterOptions{ReduceMotion: true})
			if height := comboFlowAccess(t, parent, ui.RoleComboBox, "Choose").Bounds.H; height != 28 {
				t.Fatalf("Mira trigger height=%g", height)
			}
			if err := parent.Click("Choose"); err != nil {
				t.Fatal(err)
			}
			if len(backend.surfaces) != 1 {
				t.Fatal("expected one desktop surface")
			}
			surface := backend.surfaces[0]
			child := ui.NewTester(surface.view, 180, 160)
			if a := comboFlowAccess(t, child, ui.RoleListItem, "First"); a.Bounds.H != 28 || !a.Selected {
				t.Fatalf("Mira option did not get its size and selection: %+v", a)
			}
			profile.Set(theme.StyleSera)
			parent.Frame()
			child.Frame()
			if a := comboFlowAccess(t, child, ui.RoleListItem, "First"); a.Bounds.H != 36 || !a.Selected {
				t.Fatalf("live desktop option did not adopt Sera: %+v", a)
			}
			if len(backend.surfaces) != 1 || surface.closes != 0 {
				t.Fatal("restyling replaced the desktop surface")
			}
			if err := child.Click("Second"); err != nil {
				t.Fatal(err)
			}
			parent.Frame()
			if variant == "Select" && value.Get() != "two" || variant == "SelectWith" && state.Peek().Value.Value != "two" || host.IsOpen("style") {
				t.Fatal("restyled desktop option did not select and close")
			}
		})
	}
}

func TestSelectAndDropdownMenuSharePopupAppearance(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleLuma
	tokens.Accent = s.RGB(235, 40, 30)
	options := theme.MenuOptions{Color: theme.MenuDefaultTranslucent}
	selected := ui.NewSignal("one")
	type appearance struct {
		firstRow ui.Point
		hover    color.RGBA
	}
	readPopup := func(label string, role ui.AccessRole, build func(*Host) error) appearance {
		t.Helper()
		backend := &fakeBackend{}
		host := NewHostWithBackend(backend)
		parent := ui.NewTesterWith(func() {
			theme.MenuScope(tokens, options).Children(func() {
				if err := build(host); err != nil {
					t.Fatal(err)
				}
			})
		}, 280, 200, ui.TesterOptions{ReduceMotion: true})
		if err := parent.Click(label); err != nil {
			t.Fatal(err)
		}
		if len(backend.surfaces) != 1 {
			t.Fatalf("%s did not open a popup", label)
		}
		child := ui.NewTesterWith(backend.surfaces[0].view, 200, 160, ui.TesterOptions{ReduceMotion: true})
		child.SetVibrancy(true)
		first := comboFlowAccess(t, child, role, "First")
		second := comboFlowAccess(t, child, role, "Second")
		x, y := int(second.Bounds.X+second.Bounds.W-40), int(second.Bounds.Center().Y)
		before := child.Image().RGBAAt(x, y)
		child.MoveTo(second.Bounds.Center())
		hover := child.Image().RGBAAt(x, y)
		if hover == before {
			t.Fatalf("%s did not highlight the hovered row", label)
		}
		return appearance{ui.Point{X: first.Bounds.X, Y: first.Bounds.Y}, hover}
	}
	menu := readPopup("Actions", ui.RoleMenuItem, func(host *Host) error {
		anchor := control.Button("Actions", control.ButtonProps{})
		return DropdownMenu(host, "menu", anchor, ui.NewSignal(false), &MenuState{}, MenuProps{
			Width: 200,
			Items: []overlay.MenuItem{{Key: "one", Label: "First"}, {Key: "two", Label: "Second"}},
		})
	})
	list := readPopup("Choice", ui.RoleListItem, func(host *Host) error {
		_, err := Select(host, "select", selected, control.SelectProps{
			Label:   "Choice",
			Options: []control.Option{{Value: "one", Label: "First"}, {Value: "two", Label: "Second"}},
		})
		return err
	})
	if list != menu {
		t.Fatalf("select inset and hover = %+v, menu = %+v", list, menu)
	}
	if selected.Peek() != "one" {
		t.Fatal("hovering changed the selected value")
	}
}
