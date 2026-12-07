package navigation

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestSidebarExternalTriggerBeforeLayoutControlsPanel(t *testing.T) {
	state, route := &SidebarState{}, ui.NewSignal("home")
	mobile := ui.NewSignal(false)
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			SidebarTrigger(state).Label("External sidebar trigger")
			_, err := SidebarWith(nil, "external", route, state, SidebarLayoutProps{Mobile: mobile, HideTrigger: true, Label: "External navigation", Items: sidebarTestItems()}, nil)
			if err != nil {
				t.Fatal(err)
			}
		})
	}, 1000, 500)
	trigger := sidebarTestAccess(t, r, ui.RoleButton, "External sidebar trigger")
	panel := sidebarTestAccess(t, r, ui.RoleNavigation, "External navigation")
	if len(trigger.Controls) != 1 || trigger.Controls[0] != panel.Name {
		t.Fatalf("external trigger lost panel association: trigger=%+v panel=%+v", trigger, panel)
	}
}

func TestSidebarValidatesAllGroupKeysBeforeInitializingState(t *testing.T) {
	for _, test := range []struct {
		name   string
		groups []SidebarGroup
	}{
		{"cross-group item", []SidebarGroup{{Key: "first", Items: []SidebarItem{{Key: "duplicate", Label: "First"}}}, {Key: "second", Items: []SidebarItem{{Key: "duplicate", Label: "Second"}}}}},
		{"section matches route", []SidebarGroup{{Key: "existing", Collapsible: true}}},
		{"blank section", []SidebarGroup{{Key: "before", Collapsible: true, DefaultOpen: true}, {Collapsible: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			state, route := SidebarState{Groups: map[string]*ui.Signal[bool]{"saved": ui.NewSignal(true)}}, ui.NewSignal("existing")
			ui.NewTester(func() {
				element, err := SidebarWith(nil, "groups", route, &state, SidebarLayoutProps{
					Items:  []SidebarItem{{Key: "existing", Children: []SidebarItem{{Key: "child"}}, DefaultOpen: true}},
					Groups: test.groups,
				}, nil)
				if err == nil || !element.Valid() || len(state.Groups) != 1 || !state.Groups["saved"].Peek() || route.Get() != "existing" {
					t.Fatalf("invalid group configuration changed caller-owned data: route=%q, groups=%v, error=%v", route.Get(), state.Groups, err)
				}
			}, 500, 420)
		})
	}
}
