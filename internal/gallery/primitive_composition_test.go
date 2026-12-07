package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorPrimitiveCompositionsShareApplicationModels(t *testing.T) {
	s := New()
	page := ui.NewSignal("controls")
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(20)).Children(func() {
			ui.Show(func() bool { return page.Get() == "controls" }, s.choiceVariantsPreview, s.composedProjectTabs)
		})
	}, 1000, 700, ui.TesterOptions{ReduceMotion: true})
	advancedClick(t, r, "Italic")
	advancedClick(t, r, "Selected formatting")
	list := advancedAccess(t, r, ui.RoleList, "")
	if !list.Multiselectable {
		t.Fatal("formatting menu was not an actual no-editor multiple listbox")
	}
	option := advancedAccess(t, r, ui.RoleListItem, "Underline")
	r.ClickAt(ui.Point{X: option.Bounds.X + option.Bounds.W/2, Y: option.Bounds.Y + option.Bounds.H/2})
	r.Frame()
	if !slices.Equal(signalField(&s.formatting).Peek(), []string{"bold", "italic", "underline"}) || !r.HasText("3 styles selected") {
		t.Fatalf("multiple selection did not share the formatting model: %v", s.formatting)
	}
	r.Key(0, ui.KeyEscape)
	if !advancedAccess(t, r, ui.RoleToggleButton, "Underline").Checked {
		t.Fatal("Select did not update the corresponding toggle")
	}
	page.Set("navigation")
	r.Frame()
	advancedClick(t, r, "Activity")
	if s.lineTab != 1 || !r.HasText("Your latest project updates.") {
		t.Fatal("composed tabs did not update the existing application selection")
	}
	tab := advancedAccess(t, r, ui.RoleTab, "Activity")
	panel := advancedAccess(t, r, ui.RoleTabPanel, "Activity")
	if !slices.Equal(tab.Controls, []string{panel.Name}) {
		t.Fatal("external panel lost its native tab relation")
	}
	advancedClick(t, r, "Show current view")
	if signalField(&s.status).Peek() != "Current view: Activity" || s.lineTab != 1 {
		t.Fatal("header action did not use the actual selected view")
	}
	page.Set("controls")
	r.Frame()
	if !r.HasText("3 styles selected") || !advancedAccess(t, r, ui.RoleToggleButton, "Underline").Checked {
		t.Fatal("leaving the preview discarded caller-owned formatting values")
	}
	page.Set("navigation")
	r.Frame()
	if !advancedAccess(t, r, ui.RoleTab, "Activity").Selected || !r.HasText("Your latest project updates.") {
		t.Fatal("leaving the preview discarded the current tab")
	}
}

func TestCreatorComposedTabsFitNarrowAndPreserveNativeKeys(t *testing.T) {
	s := New()
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { s.composedProjectTabs() })
	}, 360, 280, ui.TesterOptions{ReduceMotion: true})
	advancedClick(t, r, "Overview")
	r.Key(0, ui.KeyRight)
	if s.lineTab != 1 || !advancedAccess(t, r, ui.RoleTab, "Activity").Selected {
		t.Fatal("independent list did not use native arrow navigation")
	}
	for _, roleAndName := range []struct {
		role ui.AccessRole
		name string
	}{{ui.RoleTabList, "Project view"}, {ui.RoleButton, "Show current view"}, {ui.RoleTabPanel, "Activity"}} {
		bounds := advancedAccess(t, r, roleAndName.role, roleAndName.name).Bounds
		if bounds.X < 19.5 || bounds.X+bounds.W > 340.5 {
			t.Fatalf("narrow composition escaped its parent: %s %+v", roleAndName.name, bounds)
		}
	}
}
