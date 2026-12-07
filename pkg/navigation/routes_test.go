package navigation

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func routeTester(view func()) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12)).Children(func() { view() })
	}, 900, 480)
}
func routeClick(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	if err := r.Click(label); err != nil {
		t.Fatal(err)
	}
}
func routeAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	node, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q: %+v", role, label, r.AccessAll())
	}
	return node
}

func TestBreadcrumbCurrentPageIsInertNativeLink(t *testing.T) {
	r := routeTester(func() {
		Breadcrumb([]BreadcrumbItem{{Key: "home", Label: "Home"}, {Key: "current", Label: "Current", URL: "https://example.com/current"}})
	})
	page := routeAccess(t, r, ui.RoleLink, "Current")
	if !page.Disabled || page.Focusable || page.Current != ui.CurrentPage {
		t.Fatalf("current crumb semantics=%+v", page)
	}
	r.ClickAt(ui.Point{X: page.Bounds.X + page.Bounds.W/2, Y: page.Bounds.Y + page.Bounds.H/2})
	if len(r.OpenedURLs()) != 0 {
		t.Fatal("current crumb navigated")
	}
}

func TestBreadcrumbCompoundHelpersUseNativeURLAndEmptyScopes(t *testing.T) {
	show := false
	draft := ui.NewSignal("draft")
	r := routeTester(func() {
		BreadcrumbNav("Custom trail", func() {
			BreadcrumbList(func() {
				BreadcrumbLink("Docs", "https://example.com/docs")
				BreadcrumbSeparator(func() {
					if show {
						ui.Text("/")
					}
				})
				BreadcrumbPage("Current")
				BreadcrumbEllipsis()
			})
		})
		ui.TextInput(draft).Label("Following custom trail")
	})
	routeClick(t, r, "Following custom trail")
	show = true
	r.Frame()
	if !r.Focused("Following custom trail") {
		t.Fatal("empty compound scope leaked identity")
	}
	routeClick(t, r, "Docs")
	if len(r.OpenedURLs()) != 1 || r.OpenedURLs()[0] != "https://example.com/docs" {
		t.Fatal("compound link did not use native URL action")
	}
	current := routeAccess(t, r, ui.RoleLink, "Current")
	if current.Current != ui.CurrentPage || !current.Disabled {
		t.Fatal("compound page metadata missing")
	}
	for _, node := range r.AccessAll() {
		if node.Name == "/" || node.Name == "…" {
			t.Fatal("decorative compound helper leaked AX")
		}
	}
}

func TestBreadcrumbLongNamesWrapInsideTheirParent(t *testing.T) {
	for _, compound := range []bool{false, true} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("compound=%t/direction=%v", compound, direction), func(t *testing.T) {
				ancestor, current := strings.Repeat("ReleaseCandidate", 6), strings.Repeat("Current work ", 4)+"item"
				if direction == ui.RightToLeft {
					ancestor, current = strings.Repeat("إصدارمرشح", 8), strings.Repeat("مهمة البحث ", 5)+"الحالية"
				}
				const target = "https://example.com/releases"
				r := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Direction(direction).Children(func() {
						ui.Column().Style(s.Width(152)).Role(ui.RoleGroup).Label("Narrow column").Children(func() {
							if !compound {
								Breadcrumb([]BreadcrumbItem{{Key: "release", Label: ancestor, URL: target}, {Key: "current", Label: current}})
								return
							}
							BreadcrumbNav("Breadcrumb", func() {
								BreadcrumbList(func() {
									BreadcrumbListItem(func() { BreadcrumbLink(ancestor, target) })
									BreadcrumbSeparator()
									BreadcrumbListItem(func() { BreadcrumbPage(current) })
								})
							})
						})
					})
				}, 380, 420)
				parent := routeAccess(t, r, ui.RoleGroup, "Narrow column").Bounds
				link := routeAccess(t, r, ui.RoleLink, ancestor)
				page := routeAccess(t, r, ui.RoleLink, current)
				for _, box := range []ui.Rect{link.Bounds, page.Bounds} {
					if box.X < parent.X-.5 || box.X+box.W > parent.X+parent.W+.5 || box.H < 32 {
						t.Errorf("label didn't wrap within %v: %v", parent, box)
					}
				}
				if page.Current != ui.CurrentPage || page.Focusable {
					t.Fatal("wrapping removed current-page semantics")
				}
				r.Key(0, ui.KeyTab)
				if !r.Focused(ancestor) {
					t.Fatal("native link could not receive keyboard focus")
				}
				r.Key(0, ui.KeyEnter)
				r.ClickAt(ui.Point{X: link.Bounds.X + link.Bounds.W/2, Y: link.Bounds.Y + link.Bounds.H - 4})
				if !slices.Equal(r.OpenedURLs(), []string{target, target}) {
					t.Fatalf("native link did not cover the wrapped lines: %v", r.OpenedURLs())
				}
			})
		}
	}
}

func TestBreadcrumbCurrentVisualHasOneAccessibleLink(t *testing.T) {
	r := routeTester(func() {
		Breadcrumb([]BreadcrumbItem{{Key: "home", Label: "Home"}, {Key: "current", Label: "Current", Content: func() {
			ui.Link("Decorative text", "https://example.com/visual")
		}}})
		ui.Button("After breadcrumb")
	})
	page := routeAccess(t, r, ui.RoleLink, "Current")
	if _, exists := r.AccessByRole(ui.RoleLink, "Decorative text"); exists {
		t.Error("decorative current content created a second accessible link")
	}
	r.ClickAt(ui.Point{X: page.Bounds.X + page.Bounds.W/2, Y: page.Bounds.Y + page.Bounds.H/2})
	if len(r.OpenedURLs()) != 0 {
		t.Fatal("decorative current content handled a click")
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyTab)
	if !r.Focused("After breadcrumb") {
		t.Fatal("current content appeared in the keyboard order")
	}
}

func TestBreadcrumbChevronIsFixedAndMirrorsInRTL(t *testing.T) {
	var box ui.Rect
	r := routeTester(func() {
		BreadcrumbSeparator().Style(s.AlignSelf(s.Start)).Draw(func(_ *ui.Painter, bounds ui.Rect) { box = bounds })
	})
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		r.SetDirection(direction)
		if box.W != 14 || box.H != 14 {
			t.Fatalf("separator size=%v, want 14×14", box)
		}
		image := r.Image()
		x, y := int(box.X+box.W/2), int(box.Y+box.H/2)
		background := image.RGBAAt(x, y-8)
		tip := 0
		for dx := -6; dx <= 6; dx++ {
			if image.RGBAAt(x+dx, y) != background {
				tip += dx
			}
		}
		if direction == ui.LeftToRight && tip <= 0 || direction == ui.RightToLeft && tip >= 0 {
			t.Errorf("separator pointed the wrong way in %v: %d", direction, tip)
		}
	}
}

func TestPaginationHugePageCountRendersBoundedWindow(t *testing.T) {
	page := ui.NewSignal(math.MaxInt)
	r := routeTester(func() { Pagination(page, PaginationProps{Pages: math.MaxInt}) })
	current := routeAccess(t, r, ui.RoleButton, "Page "+strconv.Itoa(math.MaxInt))
	if current.Current != ui.CurrentPage || !routeAccess(t, r, ui.RoleButton, "Next ›").Disabled {
		t.Fatal("max int page lost current/boundary semantics")
	}
	count := 0
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleButton {
			count++
		}
	}
	if count > 7 {
		t.Fatalf("huge count built %d controls", count)
	}
	routeClick(t, r, "‹ Previous")
	if page.Get() != math.MaxInt-1 {
		t.Fatalf("previous overflowed: %d", page.Get())
	}
}

func TestPaginationExplicitZeroCountsAndOversizedWindow(t *testing.T) {
	zero := 0
	page := ui.NewSignal(5)
	invalid := false
	p := PaginationProps{Pages: 10, SiblingCount: &zero, BoundaryCount: &zero, MaxVisible: 1}
	r := routeTester(func() { PaginationWith(page, p) })
	if _, ok := r.AccessByRole(ui.RoleButton, "Page 5"); !ok {
		t.Fatal("explicit zero windows hid current")
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Page 1"); ok {
		t.Fatal("zero boundaries still rendered first page")
	}
	tooMany := math.MaxInt
	p.SiblingCount = &tooMany
	r = routeTester(func() { PaginationWith(page, p) })
	invalid = routeAccess(t, r, ui.RoleNavigation, "Pagination").Invalid
	if !invalid || page.Get() != 5 {
		t.Fatal("oversized requested window was silently truncated or changed value")
	}
}

func TestPaginationWindowArithmeticAndExplicitBoundaries(t *testing.T) {
	seed := uint64(9347)
	for i := 0; i < 1200; i++ {
		seed = seed*6364136223846793005 + 1
		pages := int(seed%10000) + 1
		if i%7 == 0 {
			pages = math.MaxInt - int(seed%1000)
		}
		page := int(seed%uint64(pages)) + 1
		siblings, boundaries := int(seed%7), int((seed>>4)%5)
		numbers, ok := paginationNumbers(pages, page, siblings, boundaries, 100)
		if !ok || !slices.Contains(numbers, page) {
			t.Fatalf("lost current: pages=%d page=%d nums=%v", pages, page, numbers)
		}
		for j, n := range numbers {
			if n < 1 || n > pages || j > 0 && n <= numbers[j-1] {
				t.Fatalf("invalid bounded ascending window: %v", numbers)
			}
		}
		if boundaries > 0 && (!slices.Contains(numbers, 1) || !slices.Contains(numbers, pages)) {
			t.Fatal("boundary disappeared")
		}
	}
}

func TestPaginationNativeURLRouterAndSameEventCallback(t *testing.T) {
	page, calls, changes := ui.NewSignal(3), 0, 0
	router := ui.NewRouter("/notes?page=3")
	r := ui.NewTester(func() {
		theme.Apply()
		router.View(func(route *ui.Route) {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				PaginationWith(page, PaginationProps{Pages: 8, URL: func(n int) string { return fmt.Sprintf("?page=%d", n) }, OnPageChange: func(int) { calls++ }}).OnChange(func() {
					changes++
				})
			})
		})
	}, 900, 250)
	routeClick(t, r, "Page 4")
	if page.Get() != 4 || router.Query("page") != "4" || calls != 1 || changes != 1 || len(r.OpenedURLs()) != 0 {
		t.Fatalf("native router/event mismatch page=%d route=%s callbacks=%d changed=%d urls=%v", page.Get(), router.Location(), calls, changes, r.OpenedURLs())
	}
	r.Frame()
	if calls != 1 || changes != 1 {
		t.Fatal("page event repeated on an idle frame")
	}
}

func TestPaginationLinksUseEnterOnlyAndDisabledAncestry(t *testing.T) {
	page, calls := ui.NewSignal(1), 0
	disabled := ui.NewSignal(false)
	r := routeTester(func() {
		ui.Column().Disabled(disabled).Children(func() {
			PaginationWith(page, PaginationProps{Pages: 3, URL: func(n int) string { return fmt.Sprintf("https://example.com/?page=%d", n) }, PageContent: func(n int, _ bool) { ui.Text(strconv.Itoa(n)) }, OnPageChange: func(int) { calls++ }})
		})
	})
	link := routeAccess(t, r, ui.RoleLink, "Page 2")
	r.ClickAt(ui.Point{X: link.Bounds.X + link.Bounds.W/2, Y: link.Bounds.Y + link.Bounds.H/2})
	if page.Get() != 2 || calls != 1 || len(r.OpenedURLs()) != 1 {
		t.Fatal("actual native link did not activate")
	}
	r.Key(0, ui.KeySpace)
	if len(r.OpenedURLs()) != 1 {
		t.Fatal("space activated native link")
	}
	r.Key(0, ui.KeyEnter)
	if len(r.OpenedURLs()) != 2 || calls != 1 {
		t.Fatal("Enter did not navigate without duplicate page change")
	}
	disabled.Set(true)
	r.Frame()
	link = routeAccess(t, r, ui.RoleLink, "Page 3")
	r.ClickAt(ui.Point{X: link.Bounds.X + link.Bounds.W/2, Y: link.Bounds.Y + link.Bounds.H/2})
	if page.Get() != 2 || len(r.OpenedURLs()) != 2 {
		t.Fatal("disabled ancestor did not suppress URL action")
	}
}

func TestPaginationCompactRTLAndCustomEmptyContentIdentity(t *testing.T) {
	page := ui.NewSignal(2)
	show := false
	text := ui.NewSignal("Draft")
	r := routeTester(func() {
		PaginationWith(page, PaginationProps{Pages: 8, Compact: true, PageContent: func(n int, _ bool) {
			if show {
				ui.Text(fmt.Sprint(n))
			}
		}})
		ui.TextInput(text).Label("After pages")
	})
	routeClick(t, r, "After pages")
	show = true
	r.Frame()
	if !r.Focused("After pages") {
		t.Fatal("empty page callback leaked identity to following editor")
	}
	previous := routeAccess(t, r, ui.RoleButton, "Go to previous page")
	if previous.Bounds.W != 36 || r.HasText("Previous") {
		t.Fatal("compact previous did not use icon-only width")
	}
	r.SetDirection(ui.RightToLeft)
	previous = routeAccess(t, r, ui.RoleButton, "Go to previous page")
	next := routeAccess(t, r, ui.RoleButton, "Go to next page")
	if previous.Bounds.X <= next.Bounds.X {
		t.Fatal("RTL pagination order was not mirrored")
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("pagination did not settle")
	}
}

func TestPaginationPreviousNextKeepNativeFocusAcrossTargets(t *testing.T) {
	for _, linked := range []bool{false, true} {
		t.Run(fmt.Sprint(linked), func(t *testing.T) {
			page := ui.NewSignal(2)
			p := PaginationProps{Pages: 8}
			if linked {
				p.URL = func(n int) string { return fmt.Sprintf("https://example.com/?page=%d", n) }
			}
			r := routeTester(func() { PaginationWith(page, p) })
			routeClick(t, r, "Go to next page")
			if page.Get() != 3 || !r.Focused("Go to next page") {
				t.Fatalf("next activation replaced focused target: page=%d", page.Get())
			}
			r.Key(0, ui.KeyEnter)
			if page.Get() != 4 || !r.Focused("Go to next page") {
				t.Fatal("Enter could not repeat next navigation")
			}
			routeClick(t, r, "Go to previous page")
			r.Key(0, ui.KeyEnter)
			if page.Get() != 2 || !r.Focused("Go to previous page") {
				t.Fatal("previous target did not preserve keyboard activation")
			}
		})
	}
}

func TestPaginationBoundaryKeepsKeyboardFocusOnCurrentPage(t *testing.T) {
	for _, linked := range []bool{false, true} {
		t.Run(fmt.Sprintf("linked=%t", linked), func(t *testing.T) {
			zero, page := 0, ui.NewSignal(2)
			var changes []int
			p := PaginationProps{Pages: 3, SiblingCount: &zero, BoundaryCount: &zero,
				OnPageChange: func(n int) { changes = append(changes, n) }}
			role := ui.RoleButton
			if linked {
				p.URL = func(n int) string { return fmt.Sprintf("https://example.com/?page=%d", n) }
				role = ui.RoleLink
			}
			r := routeTester(func() {
				ui.Button("Before pagination")
				PaginationWith(page, p)
				ui.Button("After pagination")
			})
			for _, step := range []struct {
				label, current, outside string
				enter, leave            ui.Modifiers
				n                       int
			}{
				{"Go to next page", "Page 3", "After pagination", ui.Shift, 0, 3},
				{"Go to previous page", "Page 1", "Before pagination", 0, ui.Shift, 1},
			} {
				page.Set(2)
				r.Frame()
				routeClick(t, r, step.outside)
				r.Key(step.enter, ui.KeyTab)
				if !r.Focused(step.label) {
					t.Fatalf("Tab did not reach %q", step.label)
				}
				r.Key(0, ui.KeyEnter)
				current, boundary := routeAccess(t, r, role, step.current), routeAccess(t, r, role, step.label)
				if page.Get() != step.n || current.Current != ui.CurrentPage || !current.Focused || !boundary.Disabled || boundary.Focused {
					t.Errorf("page=%d current flag=%v current focus=%t boundary disabled=%t boundary focus=%t", page.Get(), current.Current, current.Focused, boundary.Disabled, boundary.Focused)
				}
				r.Key(step.leave, ui.KeyTab)
				if !r.Focused(step.outside) {
					t.Errorf("Tab did not leave the pagination for %q", step.outside)
				}
			}
			if !slices.Equal(changes, []int{3, 1}) || linked && len(r.OpenedURLs()) != 2 {
				t.Fatalf("focus repair replayed an event: changes=%v URLs=%v", changes, r.OpenedURLs())
			}
		})
	}
}

func TestPaginationCurrentVegaBorderAndRTLArrowPixels(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			page := ui.NewSignal(2)
			var outline, outlineHover, ghostHover ui.Rect
			surface := s.RGB(225, 233, 241)
			r := ui.NewTesterWith(func() {
				theme.Scope(theme.Preset("neutral", dark)).Children(func() {
					tokens := theme.TokensOf()
					border, rest, active, ghost := tokens.Border, tokens.Background, tokens.Muted, tokens.Muted
					if dark {
						border, rest, active, ghost = tokens.Input, tokens.Input.Alpha(.3), tokens.Input.Alpha(.5), tokens.Muted.Alpha(.5)
					}
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12), s.Background(surface)).Children(func() {
						PaginationWith(page, PaginationProps{Pages: 8, Compact: true})
						ui.Row().Style(s.Gap(16)).Children(func() {
							ui.Box().Style(s.Width(36), s.Height(36), s.BorderWidth(1), s.BorderColor(border), s.Background(rest), s.Radius(tokens.RadiusMD())).
								Draw(func(_ *ui.Painter, b ui.Rect) { outline = b })
							ui.Box().Style(s.Width(36), s.Height(36), s.Background(active)).Draw(func(_ *ui.Painter, b ui.Rect) { outlineHover = b })
							ui.Box().Style(s.Width(36), s.Height(36), s.Background(ghost)).Draw(func(_ *ui.Painter, b ui.Rect) { ghostHover = b })
						})
					})
				})
			}, 700, 200, ui.TesterOptions{ReduceMotion: true})
			current := routeAccess(t, r, ui.RoleButton, "Page 2").Bounds
			if current.W != 36 || current.H != 36 {
				t.Fatalf("Vega icon metrics=%+v", current)
			}
			pixel := func(rect ui.Rect, x, y float32) color.RGBA {
				return r.Image().RGBAAt(int(rect.X+x), int(rect.Y+y))
			}
			if border, fill := pixel(current, 18, 0), pixel(current, 4, 18); border != pixel(outline, 18, 0) || fill != pixel(outline, 4, 18) {
				t.Errorf("current outline=%v/%v want %v/%v", border, fill, pixel(outline, 18, 0), pixel(outline, 4, 18))
			}
			if pixel(current, 18, 36) == pixel(outline, 18, 36) {
				t.Error("current Vega outline is missing its outer shadow")
			}
			for _, tc := range []struct{ bounds, reference ui.Rect }{{current, outlineHover},
				{routeAccess(t, r, ui.RoleButton, "Page 3").Bounds, ghostHover},
			} {
				r.MoveTo(ui.Point{X: tc.bounds.X + 4, Y: tc.bounds.Y + 18})
				if got, want := pixel(tc.bounds, 4, 18), pixel(tc.reference, 4, 18); got != want {
					t.Errorf("hover color=%v want %v", got, want)
				}
			}
			r.MoveTo(ui.Point{X: 5, Y: 5})
			r.SetDirection(ui.RightToLeft)
			previous := routeAccess(t, r, ui.RoleButton, "Go to previous page").Bounds
			next := routeAccess(t, r, ui.RoleButton, "Go to next page").Bounds
			tip := func(bounds ui.Rect) int {
				img := r.Image()
				x, y := int(bounds.X+bounds.W/2), int(bounds.Y+bounds.H/2)
				background := img.RGBAAt(x, y-10)
				total := 0
				for dx := -6; dx <= 6; dx++ {
					if img.RGBAAt(x+dx, y) != background {
						total += dx
					}
				}
				return total
			}
			if previous.X <= next.X || tip(previous) <= 0 || tip(next) >= 0 {
				t.Fatalf("RTL previous/next arrow pixels did not flip: %d, %d", tip(previous), tip(next))
			}
		})
	}
}

func TestPaginationLongPageTextDoesNotPaintOutsideNumericControl(t *testing.T) {
	page, zero := ui.NewSignal(math.MaxInt), 0
	var background s.Color
	r := ui.NewTester(func() {
		theme.Apply()
		background = theme.TokensOf().Background
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(background)).Children(func() {
			PaginationWith(page, PaginationProps{Pages: math.MaxInt, SiblingCount: &zero, BoundaryCount: &zero, HidePreviousNext: true})
		})
	}, 500, 160)
	box := routeAccess(t, r, ui.RoleButton, "Page "+strconv.Itoa(math.MaxInt)).Bounds
	label := strconv.Itoa(math.MaxInt)
	reference := ui.NewTester(func() {
		ui.Text(label).Style(s.FontSize(14), s.FontWeight(500), s.AlignSelf(s.Start))
	}, 500, 100)
	text, ok := reference.Find(label)
	if !ok || box.W < text.W+2 {
		t.Fatalf("large page control truncates its actual native text: control=%+v text=%+v", box, text)
	}
	im := r.Image()
	want := color.RGBA{R: background.R, G: background.G, B: background.B, A: background.A}
	for y := int(box.Y); y < int(box.Y+box.H); y++ {
		for x := int(box.X) - 50; x < int(box.X+box.W)+50; x++ {
			if x >= int(box.X)-2 && x <= int(box.X+box.W)+2 {
				continue
			}
			if got := im.RGBAAt(x, y); got != want {
				t.Fatalf("large page text painted outside control at%d,%d: %v", x, y, got)
			}
		}
	}
}

func routeCrumbs() []BreadcrumbItem {
	return []BreadcrumbItem{{Key: "home", Label: "Home"}, {Key: "docs", Label: "Documentation"}, {Key: "components", Label: "Components"}, {Key: "data", Label: "Data"}, {Key: "current", Label: "Current"}}
}

func TestBreadcrumbNativeLinksRouterAndCustomSeparator(t *testing.T) {
	router := ui.NewRouter("/notes/42")
	chosen := ""
	r := ui.NewTester(func() {
		theme.Apply()
		router.View(func(route *ui.Route) {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				_, err := BreadcrumbWith(nil, "route", []BreadcrumbItem{{Key: "edit", Label: "Edit note", URL: "edit"}, {Key: "current", Label: "Current"}}, BreadcrumbProps{Separator: func() { ui.Text("/") }, OnSelect: func(item BreadcrumbItem) { chosen = item.Key }})
				if err != nil {
					t.Fatal(err)
				}
			})
		})
	}, 600, 200)
	routeClick(t, r, "Edit note")
	if router.Path() != "/notes/edit" || chosen != "edit" || !r.HasText("/") || len(r.OpenedURLs()) != 0 {
		t.Fatal("breadcrumb native link bypassed router or custom separator")
	}
}

func TestBreadcrumbThemedOverflowIsIndependentAndChoosesOnce(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	items := routeCrumbs()
	chosen := ""
	calls := 0
	r := routeTester(func() {

		_, err := BreadcrumbWith(h, "trail", items, BreadcrumbProps{MaxItems: 3, OnSelect: func(item BreadcrumbItem) { chosen = item.Key; calls++ }})
		if err != nil {
			t.Fatal(err)
		}
	})
	if r.HasText("Documentation") || r.HasText("Components") {
		t.Fatal("overflow ancestors painted into parent")
	}
	routeClick(t, r, "Show breadcrumb ancestors")
	if len(b.surfaces) != 1 || b.surfaces[0].spec.SystemPopover {
		t.Fatal("themed overflow did not use independent plain Flyout")
	}
	child := b.surfaces[0].child()
	if !child.HasText("Components") {
		t.Fatal("overflow content did not build in child context")
	}
	routeClick(t, child, "Components")
	r.Frame()
	if chosen != "components" || calls != 1 {
		t.Fatalf("overflow result=%q calls=%d", chosen, calls)
	}
	r.Frame()
	if calls != 1 {
		t.Fatal("overflow choice repeated")
	}
}

func TestBreadcrumbNativeOverflowUsesOSMenus(t *testing.T) {
	chosen := ""
	calls := 0
	r := routeTester(func() {
		c := ui.Current()
		c.SetMenuPresentation(ui.SystemMenus)
		_, err := NativeBreadcrumbWith("native", routeCrumbs(), BreadcrumbProps{MaxItems: 3, OnSelect: func(item BreadcrumbItem) { chosen = item.Key; calls++ }})
		if err != nil {
			t.Fatal(err)
		}
	})
	routeClick(t, r, "Show breadcrumb ancestors")
	if strings.Join(r.Menu(), ",") != "Documentation,Components,Data" || r.HasText("Documentation") {
		t.Fatalf("not OS menu: %v", r.Menu())
	}
	if err := r.ChooseMenuItem("Data"); err != nil {
		t.Fatal(err)
	}
	if chosen != "data" || calls != 1 {
		t.Fatal("native menu did not choose once")
	}
}

func TestBreadcrumbPendingOverflowRechecksCurrentRoute(t *testing.T) {
	for _, change := range []string{"url", "disabled", "removed", "current"} {
		t.Run(change, func(t *testing.T) {
			b := &panelBackend{}
			h := desktop.NewHostWithBackend(b)
			items := routeCrumbs()
			items[2].URL = "https://old.example.com/"
			source := ui.NewSignalFunc(slices.Clone(items), nil)
			calls := 0
			chosen := ""
			r := routeTester(func() {

				_, err := BreadcrumbWith(h, "pending", items, BreadcrumbProps{MaxItems: 3, ItemsSource: source.Get, OnSelect: func(item BreadcrumbItem) { chosen = item.Key; calls++ }})
				if err != nil {
					t.Fatal(err)
				}
			})
			routeClick(t, r, "Show breadcrumb ancestors")
			child := b.surfaces[0].child()
			routeClick(t, child, "Components")
			switch change {
			case "url":
				items[2].URL = "https://new.example.com/"
			case "disabled":
				items[2].Disabled = true
			case "removed":
				items = append(items[:2], items[3:]...)
			case "current":
				items = items[:3]
			}
			source.Set(slices.Clone(items))
			r.Frame()
			if change == "url" {
				if calls != 1 || chosen != "components" || len(r.OpenedURLs()) != 1 || r.OpenedURLs()[0] != "https://new.example.com/" {
					t.Fatalf("stale URL used: chosen=%s calls=%d urls=%v", chosen, calls, r.OpenedURLs())
				}
			} else if calls != 0 || chosen != "" || len(r.OpenedURLs()) != 0 {
				t.Fatalf("stale route dispatched: chosen=%s calls=%d urls=%v", chosen, calls, r.OpenedURLs())
			}
		})
	}
}

func TestBreadcrumbStructureUpdatesOpenChildAndOwnerRemovalDropsLateResult(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	items := routeCrumbs()
	visible := ui.NewSignal(true)
	maxItems := ui.NewSignal(3)
	source := ui.NewSignalFunc(slices.Clone(items), nil)
	calls := 0
	r := routeTester(func() {

		ui.Show(visible.Get, func() {
			_, err := BreadcrumbWith(h, "owner", items, BreadcrumbProps{MaxItemsSource: maxItems.Get, ItemsSource: source.Get, OnSelect: func(BreadcrumbItem) { calls++ }})
			if err != nil {
				t.Fatal(err)
			}
		})
	})
	routeClick(t, r, "Show breadcrumb ancestors")
	surface := b.surfaces[0]
	child := surface.child()
	items[2].Disabled = true
	items[1].Label = "Updated docs"
	source.Set(slices.Clone(items))
	r.Frame()
	child.Frame()
	if !child.HasText("Updated docs") || !routeAccess(t, child, ui.RoleMenuItem, "Components").Disabled {
		t.Fatal("changed structure did not refresh child")
	}
	maxItems.Set(4)
	r.Frame()
	child.Frame()
	if child.HasText("Data") {
		t.Fatal("changed overflow window did not refresh child")
	}
	lateClosed := surface.closed
	visible.Set(false)
	r.Frame()
	child.Key(0, ui.KeyEnter)
	visible.Set(true)
	r.Frame()
	routeClick(t, r, "Show breadcrumb ancestors")
	if len(b.surfaces) != 2 {
		t.Fatalf("owner removal did not release first surface: %d", len(b.surfaces))
	}
	lateClosed()
	r.Frame()
	if b.surfaces[1].closes != 0 || !routeAccess(t, r, ui.RoleButton, "Show breadcrumb ancestors").Expanded {
		t.Fatal("late old close affected remounted owner")
	}
	if calls != 0 {
		t.Fatal("unmounted owner received old result")
	}
}

func TestBreadcrumbStableKeyReorderRetainsNativeFocus(t *testing.T) {
	items := []BreadcrumbItem{{Key: "alpha", Label: "Alpha"}, {Key: "beta", Label: "Beta"}, {Key: "current", Label: "Current"}}
	source := ui.NewSignalFunc(slices.Clone(items), nil)
	r := routeTester(func() {
		_, err := BreadcrumbWith(nil, "keyed", nil, BreadcrumbProps{ItemsSource: source.Get})
		if err != nil {
			t.Fatal(err)
		}
	})
	routeClick(t, r, "Beta")
	if !r.Focused("Beta") {
		t.Fatal("native crumb did not receive focus")
	}
	items[0], items[1] = items[1], items[0]
	source.Set(slices.Clone(items))
	r.Frame()
	if !r.Focused("Beta") {
		t.Fatal("reordered crumb lost stable keyed focus")
	}
	r.SetDirection(ui.RightToLeft)
	alpha := routeAccess(t, r, ui.RoleButton, "Alpha")
	beta := routeAccess(t, r, ui.RoleButton, "Beta")
	if beta.Bounds.X <= alpha.Bounds.X {
		t.Fatal("RTL breadcrumb order was not mirrored")
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("breadcrumb kept idle frames")
	}
}

func TestBreadcrumbMissingHostAndEmptyCallbacksDoNotFallbackOrLeak(t *testing.T) {
	show := ui.NewSignal(false)
	value := ui.NewSignal("draft")
	errors := 0
	var lastErr error
	r := routeTester(func() {
		items := routeCrumbs()
		items[0].Content = func() {
			ui.Show(show.Get, func() { ui.Text("Visual home") })
		}
		_, err := BreadcrumbWith(nil, "no-host", items, BreadcrumbProps{MaxItems: 3, Separator: func() {
			ui.Show(show.Get, func() { ui.Text("/") })
		}, OnError: func(err error) {
			lastErr = err
			errors++
		}})
		if err != nil {
			t.Fatal(err)
		}
		ui.TextInput(value).Label("After trail")
	})
	routeClick(t, r, "After trail")
	show.Set(true)
	r.Frame()
	if !r.Focused("After trail") {
		t.Fatal("empty crumb/separator callback leaked a key")
	}
	routeClick(t, r, "Show breadcrumb ancestors")
	if lastErr == nil || errors != 1 || r.HasText("Documentation") {
		t.Fatal("opening without Host did not report explicit error")
	}
	r.Frame()
	if errors != 1 {
		t.Fatal("missing Host entered an error/redraw loop")
	}
}

func TestPaginationGeneratedWrapKeepsTargetsInNarrowContainer(t *testing.T) {
	page := ui.NewSignal(12000)
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			PaginationWith(page, PaginationProps{Pages: math.MaxInt, Label: "Narrow pages"})
		})
	}, 224, 300)
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		r.SetDirection(direction)
		landmark := routeAccess(t, r, ui.RoleNavigation, "Narrow pages").Bounds
		if landmark.H <= 36 {
			t.Fatal("the page list did not wrap")
		}
		for _, item := range r.AccessAll() {
			if item.Role == ui.RoleButton && (item.Bounds.X < landmark.X-1 || item.Bounds.X+item.Bounds.W > landmark.X+landmark.W+1) {
				t.Fatalf("a wrapped target escaped %v: %v", landmark, item.Bounds)
			}
		}
		before := page.Get()
		routeClick(t, r, "Go to next page")
		if page.Get() != before+1 || !r.Focused("Go to next page") {
			t.Fatal("a wrapped link was unreachable or lost focus")
		}
	}
}
