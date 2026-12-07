package desktop

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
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
