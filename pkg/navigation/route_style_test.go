package navigation

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestBreadcrumbAndPaginationStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                         string
		CrumbFont, CrumbLine                 float32
		CrumbGap, CrumbWideGap, CrumbItemGap float32
		CrumbEllipsis, CrumbDots             float32
		CrumbUppercase                       bool
		PageGap, PageEllipsis, PageDots      float32
		PageArrowPadding, PageIconButton     float32
	}
	data, err := os.ReadFile("testdata/shadcn-routes/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("route style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want, s := fixture[preset], routeStyleOf(preset)
			got := metrics{
				SourceSHA256: want.SourceSHA256, CrumbFont: s.crumbFont, CrumbLine: s.crumbLine, CrumbGap: s.crumbGap,
				CrumbWideGap: s.crumbWideGap, CrumbItemGap: s.crumbItemGap, CrumbEllipsis: s.crumbEllipsis,
				CrumbDots: s.crumbDots, CrumbUppercase: s.crumbUppercase, PageGap: s.pageGap, PageEllipsis: s.pageEllipsis,
				PageDots: s.pageDots, PageArrowPadding: s.pageArrowPadding, PageIconButton: want.PageIconButton,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style = preset
			for _, width := range []int{500, 700} {
				t.Run(fmt.Sprint(width), func(t *testing.T) {
					var separator, crumbEllipsis, pageEllipsis ui.Rect
					r := ui.NewTesterWith(func(c *ui.Context) {
						theme.Scope(c, tokens).Fill().Padding(16).Gap(12).Children(func() {
							BreadcrumbList(c, func(list *ui.Context) {
								BreadcrumbListItem(list, func(child *ui.Context) {
									BreadcrumbLink(child, "Parent", "/parent")
									ui.Box(child).Size(12, 12).Role(ui.RoleImage).Label("Inline marker")
								}).Label("Parent item")
								BreadcrumbSeparator(list).Draw(func(_ *ui.Painter, b ui.Rect) { separator = b })
								BreadcrumbEllipsis(list).Draw(func(_ *ui.Painter, b ui.Rect) { crumbEllipsis = b })
								BreadcrumbPage(list, "ilerleme")
							})
							PaginationContent(c, func(list *ui.Context) {
								PaginationPrevious(list, "Back", PaginationLinkProps{Label: "Back a page", Compact: true})
								PaginationLink(list, "3", PaginationLinkProps{Label: "Page three", Active: true})
								PaginationEllipsis(list).Draw(func(_ *ui.Painter, b ui.Rect) { pageEllipsis = b })
							})
							caption := "ilerleme"
							if want.CrumbUppercase {
								caption = "İLERLEME"
							}
							reference := ui.Text(c, caption).Label("Reference title").AlignSelf(ui.Start).FontSize(want.CrumbFont).LineHeight(want.CrumbLine)
							if want.CrumbUppercase {
								reference.LetterSpacing(want.CrumbFont * .025)
							}
						})
					}, width, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					r.SetLocale("tr-TR")
					r.Image()
					parent := routeAccess(t, r, ui.RoleLink, "Parent").Bounds
					item := routeAccess(t, r, ui.RoleListItem, "Parent item").Bounds
					marker := routeAccess(t, r, ui.RoleImage, "Inline marker").Bounds
					title := routeAccess(t, r, ui.RoleLink, "ilerleme")
					ref, found := r.Find("Reference title")
					crumbGap := want.CrumbGap
					if width >= 640 {
						crumbGap = want.CrumbWideGap
					}
					if marker.X-parent.X-parent.W != want.CrumbItemGap || separator.X-item.X-item.W != crumbGap ||
						separator.W != 14 || crumbEllipsis.X-separator.X-separator.W != crumbGap || crumbEllipsis.W != want.CrumbEllipsis ||
						!found || math.Abs(float64(title.Bounds.W-ref.W)) > 1 || !title.Disabled || title.Current != ui.CurrentPage {
						t.Fatalf("native breadcrumb differs: item=%v link=%v marker=%v separator=%v ellipsis=%v page=%v reference=%v", item, parent, marker, separator, crumbEllipsis, title.Bounds, ref)
					}
					back := routeAccess(t, r, ui.RoleButton, "Back a page").Bounds
					page := routeAccess(t, r, ui.RoleButton, "Page three")
					if back.W != want.PageIconButton || back.H != back.W || page.Bounds.W != want.PageIconButton || page.Bounds.H != page.Bounds.W ||
						page.Current != ui.CurrentPage || page.Bounds.X-back.X-back.W != want.PageGap ||
						pageEllipsis.W != want.PageEllipsis || pageEllipsis.X-page.Bounds.X-page.Bounds.W != want.PageGap {
						t.Fatalf("native pagination differs: back=%v page=%v ellipsis=%v", back, page.Bounds, pageEllipsis)
					}
				})
			}
		})
	}
}

func TestBreadcrumbAndPaginationRestyleKeepsNativeLinkFocus(t *testing.T) {
	tokens := theme.Light()
	page, changes := 2, 0
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(8).Gap(8).Children(func() {
			Breadcrumb(c, []BreadcrumbItem{
				{Key: "docs", Label: "Documentation", URL: "/docs"},
				{Key: "current", Label: "Current topic"},
			})
			PaginationWith(c, &page, PaginationProps{
				Pages: 10, Compact: true, URL: func(n int) string { return fmt.Sprintf("?page=%d", n) },
				OnPageChange: func(int) { changes++ },
			})
		})
	}, 218, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.SetDirection(ui.RightToLeft)
	r.Key(0, ui.KeyTab)
	tokens.Style = theme.StyleMira
	r.Frame()
	if !r.Focused("Documentation") {
		t.Fatal("breadcrumb lost native link focus when restyled")
	}
	r.Key(0, ui.KeyEnter)
	r.Key(0, ui.KeyTab)
	tokens.Style = theme.StyleSera
	r.Frame()
	if !r.Focused("Go to previous page") {
		t.Fatal("pagination lost arrow focus when restyled")
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if page != 1 || changes != 1 || !r.Focused("Page 1") || len(r.OpenedURLs()) != 2 {
		t.Fatalf("boundary activation or focus transfer failed: page=%d changes=%d URLs=%v", page, changes, r.OpenedURLs())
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
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			PaginationContent(c, func(child *ui.Context) {
				PaginationLink(child, "1", PaginationLinkProps{Label: "Default page"})
				PaginationLink(child, "2", PaginationLinkProps{Label: "Small page", Size: &small})
				PaginationEllipsis(child).Draw(func(_ *ui.Painter, b ui.Rect) { ellipsis = b })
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
