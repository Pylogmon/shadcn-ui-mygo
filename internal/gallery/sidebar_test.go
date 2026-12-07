package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorSidebarResponsiveSelectionCollapseAndDraft(t *testing.T) {
	s := New()
	s.Popovers = desktop.NewHostWithBackend(&creatorPopupBackend{})
	stylePreset := ui.NewSignal(s.Config.Style)
	r := ui.NewTester(func() {
		c := ui.Current()
		s.Theme.Apply()

		theme.ScopeFrom(func() *theme.Tokens {
			config := s.Config
			config.Style = stylePreset.Get()
			return config.Tokens(c.Theme().Dark)
		}).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24)).Children(func() { s.sidebarPreview() })
	}, 1000, 500)
	advancedClick(t, r, "Inbox")
	if signalField(&s.sidebarRoute).Peek() != "inbox" {
		t.Fatal("sidebar did not return its selected route")
	}
	advancedClick(t, r, "Workspace owner")
	r.Key(ui.Cmd, ui.KeyA)
	stylePreset.Set(theme.StyleSera)
	r.Frame()
	if !r.Focused("Workspace owner") || !r.HasText("WORKSPACE") || signalField(&s.sidebarRoute).Peek() != "inbox" {
		t.Fatal("switching sidebar style lost the focused editor, group heading, or current route")
	}
	r.Type("Native team")
	advancedClick(t, r, "Toggle sidebar")
	r.Advance(250 * time.Millisecond)
	if !signalField(&s.Sidebar.Collapsed).Peek() || signalField(&s.Name).Peek() != "Native team" {
		t.Fatal("collapsing sidebar lost draft or collapse state")
	}
	r.Resize(640, 600)
	r.Frame()
	if !s.Sidebar.IsMobile() {
		t.Fatal("embedded sidebar did not react to its narrower container")
	}
	advancedClick(t, r, "Toggle sidebar")
	r.Advance(250 * time.Millisecond)
	if !signalField(&s.Sidebar.MobileOpen).Peek() || !signalField(&s.Sidebar.Collapsed).Peek() {
		t.Fatal("mobile visibility overwrote desktop collapse state")
	}
	advancedClick(t, r, "Settings")
	r.Advance(300 * time.Millisecond)
	if signalField(&s.Sidebar.MobileOpen).Peek() || signalField(&s.sidebarRoute).Peek() != "settings" || signalField(&s.Name).Peek() != "Native team" {
		t.Fatal("mobile choice did not close/commit while retaining editor state")
	}
	if !r.Focused("Toggle sidebar") {
		t.Fatal("mobile navigation did not return focus to its trigger")
	}
}
