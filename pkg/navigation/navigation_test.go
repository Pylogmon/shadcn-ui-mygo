package navigation

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTabsKeyboardSkipsDisabled(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			Tabs(selected, TabsProps{Items: []TabItem{{Label: "Account"}, {Label: "Unavailable", Disabled: true}, {Label: "Password"}}}, func(i int) { ui.Text([]string{"Account panel", "Disabled panel", "Password panel"}[i]) })
		})
	}, 480, 320)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Account") {
		t.Fatal("Tab did not enter the tab list")
	}
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != 2 || !tt.HasText("Password panel") {
		t.Fatalf("selected=%d, texts=%q", selected.Peek(), tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleTab, "Password")
	if !ok || !info.Selected {
		t.Fatalf("selected tab accessibility %+v, %v", info, ok)
	}
	tt.Key(0, ui.KeyHome)
	if selected.Peek() != 0 {
		t.Fatal("Home did not select the first tab")
	}
}

func TestPaginationBoundsAndCurrentPage(t *testing.T) {
	page := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() { Pagination(page, PaginationProps{Pages: 8}) })
	}, 800, 200)
	previous, ok := tt.AccessByRole(ui.RoleButton, "‹ Previous")
	if !ok || !previous.Disabled {
		t.Fatal("previous was not disabled on first page")
	}
	if err := tt.Click("Next ›"); err != nil {
		t.Fatal(err)
	}
	if page.Peek() != 2 {
		t.Fatalf("page=%d", page.Peek())
	}
	current, ok := tt.AccessByRole(ui.RoleButton, "Page 2")
	if !ok || current.Current != ui.CurrentPage {
		t.Fatalf("current page=%+v found=%v", current, ok)
	}
	if err := tt.Click("Page 8"); err != nil {
		t.Fatal(err)
	}
	if page.Peek() != 8 {
		t.Fatalf("page=%d", page.Peek())
	}
	next, _ := tt.AccessByRole(ui.RoleButton, "Next ›")
	if !next.Disabled {
		t.Fatal("next was not disabled on last page")
	}
}

func TestBreadcrumbAndSidebarExposeCurrentRoute(t *testing.T) {
	selected := ui.NewSignal("home")
	crumb := ""
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Sidebar(selected, SidebarProps{Label: "Workspace", Collapsed: collapsed, Items: []NavItem{{Key: "home", Label: "Home"}, {Key: "settings", Label: "Settings"}}}, nil)
			ui.Column().Style(s.Padding(24)).Children(func() {
				_, err := BreadcrumbWith(nil, "trail", []BreadcrumbItem{{Key: "home", Label: "All workspaces"}, {Key: "settings", Label: "Preferences"}}, BreadcrumbProps{OnSelect: func(item BreadcrumbItem) { crumb = item.Key }})
				if err != nil {
					t.Fatal(err)
				}
			})
		})
	}, 800, 400)
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != "settings" {
		t.Fatal("sidebar did not change route")
	}
	current, _ := tt.AccessByRole(ui.RoleButton, "Settings")
	if current.Current != ui.CurrentPage {
		t.Fatal("sidebar did not expose current route")
	}
	if err := tt.Click("All workspaces"); err != nil {
		t.Fatal(err)
	}
	if crumb != "home" {
		t.Fatalf("breadcrumb chose %q", crumb)
	}
	if err := tt.Click("Collapse sidebar"); err != nil {
		t.Fatal(err)
	}
	if !collapsed.Peek() {
		t.Fatal("collapse toggle failed")
	}
}
