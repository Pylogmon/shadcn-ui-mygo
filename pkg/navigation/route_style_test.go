package navigation

import (
	"fmt"

	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestBreadcrumbAndPaginationRestyleKeepsNativeLinkFocus(t *testing.T) {
	preset := ui.NewSignal(theme.StyleVega)
	page, changes := ui.NewSignal(2), 0
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			tokens := theme.Light()
			tokens.Style = preset.Get()
			return tokens
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8), s.Gap(8)).Children(func() {
			Breadcrumb([]BreadcrumbItem{
				{Key: "docs", Label: "Documentation", URL: "/docs"},
				{Key: "current", Label: "Current topic"},
			})
			PaginationWith(page, PaginationProps{
				Pages: 10, Compact: true, URL: func(n int) string { return fmt.Sprintf("?page=%d", n) },
				OnPageChange: func(int) { changes++ },
			})
		})
	}, 218, 240, ui.TesterOptions{ReduceMotion: true})
	r.SetDirection(ui.RightToLeft)
	r.Key(0, ui.KeyTab)
	preset.Set(theme.StyleMira)
	r.Frame()
	if !r.Focused("Documentation") {
		t.Fatal("breadcrumb lost native link focus when restyled")
	}
	r.Key(0, ui.KeyEnter)
	r.Key(0, ui.KeyTab)
	preset.Set(theme.StyleSera)
	r.Frame()
	if !r.Focused("Go to previous page") {
		t.Fatal("pagination lost arrow focus when restyled")
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if page.Get() != 1 || changes != 1 || !r.Focused("Page 1") || len(r.OpenedURLs()) != 2 {
		t.Fatalf("boundary activation or focus transfer failed: page=%d changes=%d URLs=%v", page.Get(), changes, r.OpenedURLs())
	}
	list := routeAccess(t, r, ui.RoleNavigation, "Pagination").Bounds
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleLink && node.Bounds.Y >= list.Y &&
			(node.Bounds.X < list.X || node.Bounds.X+node.Bounds.W > list.X+list.W) {
			t.Fatalf("restyled wrapped link escaped pagination bounds: %v inside %v", node.Bounds, list)
		}
	}
}

func TestPaginationButtonPresetAndExplicitSize(t *testing.T) {
	tokens := theme.Light()
	tokens.Style, tokens.ButtonStyle = theme.StyleMira, theme.ButtonSera
	small := control.IconSmall
	var ellipsis ui.Rect
	r := ui.NewTester(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			PaginationContent(func() {
				PaginationLink("1", PaginationLinkProps{Label: "Default page"})
				PaginationLink("2", PaginationLinkProps{Label: "Small page", Size: &small})
				PaginationEllipsis().Draw(func(_ *ui.Painter, b ui.Rect) { ellipsis = b })
			})
		})
	}, 380, 140)
	regular := routeAccess(t, r, ui.RoleButton, "Default page").Bounds
	compact := routeAccess(t, r, ui.RoleButton, "Small page").Bounds
	r.Image()
	if regular.W != 40 || compact.W != 36 || ellipsis.W != 28 {
		t.Fatalf("button override or independent ellipsis differs: regular=%v small=%v ellipsis=%v", regular, compact, ellipsis)
	}
}
