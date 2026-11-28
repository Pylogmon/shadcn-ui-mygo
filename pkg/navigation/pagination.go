package navigation

import (
	"strconv"

	"github.com/egoist/mygo/ui"
)

type PaginationProps struct {
	Pages, Siblings int
	// Explicit counts permit zero. Nil SiblingCount retains legacy Siblings
	// (zero means one); nil BoundaryCount shows the first and last page.
	SiblingCount, BoundaryCount                         *int
	Label, PreviousLabel, NextLabel                     string
	PreviousText, NextText                              string
	PageLabel                                           func(int) string
	Compact, AlwaysShowText, Disabled, HidePreviousNext bool
	// URL supplies actual native Link targets instead of buttons. PageContent
	// builds non-interactive visuals; the native button/link owns activation.
	URL          func(int) string
	PageContent  func(*ui.Context, int, bool)
	OnPageChange func(int)
	// MaxVisible bounds generated numeric controls, default 4096. An oversized
	// requested window is Invalid/inert rather than silently truncated.
	MaxVisible int
}

type paginationKey struct {
	kind uint8
	page int
}
type paginationRange struct{ first, last int }

// paginationNumbers touches only requested windows, not every page. Arithmetic
// uses distances from bounds so counts near the largest int cannot overflow.
func paginationNumbers(pages, current, siblings, boundaries, budget int) ([]int, bool) {
	if pages <= 0 {
		return nil, true
	}
	siblings, boundaries = max(0, siblings), max(0, boundaries)
	left := current - min(current-1, siblings)
	right := current + min(pages-current, siblings)
	ranges := []paginationRange{}
	if boundaries > 0 {
		ranges = append(ranges, paginationRange{1, min(pages, boundaries)})
	}
	ranges = append(ranges, paginationRange{left, right})
	if boundaries > 0 {
		ranges = append(ranges, paginationRange{pages - min(pages-1, boundaries-1), pages})
	}
	// Three already mostly sorted ranges: a small insertion sort avoids work
	// proportional to the total number of pages.
	for i := 1; i < len(ranges); i++ {
		for j := i; j > 0 && ranges[j].first < ranges[j-1].first; j-- {
			ranges[j], ranges[j-1] = ranges[j-1], ranges[j]
		}
	}
	merged := ranges[:0]
	for _, r := range ranges {
		if len(merged) > 0 {
			last := &merged[len(merged)-1]
			if r.first <= last.last || last.last < pages && r.first == last.last+1 {
				last.last = max(last.last, r.last)
				continue
			}
		}
		merged = append(merged, r)
	}
	count := 0
	for _, r := range merged {
		n := r.last - r.first
		if n >= budget-count {
			return nil, false
		}
		count += n + 1
	}
	numbers := make([]int, 0, count)
	for _, r := range merged {
		for n := r.first; ; n++ {
			numbers = append(numbers, n)
			if n == r.last {
				break
			}
		}
	}
	return numbers, true
}

// Pagination preserves the one-based legacy entry point and reports only a
// user's page change. PaginationWith returns the composable native container.
func Pagination(c *ui.Context, page *int, p PaginationProps) bool {
	if p.PreviousLabel == "" {
		p.PreviousLabel = "‹ Previous"
	}
	if p.NextLabel == "" {
		p.NextLabel = "Next ›"
	}
	return PaginationWith(c, page, p).Changed()
}

func PaginationWith(c *ui.Context, page *int, p PaginationProps) ui.Element {
	label := p.Label
	if label == "" {
		label = "Pagination"
	}
	root := PaginationNav(c, label, nil).FillWidth().Disabled(p.Disabled)
	if page == nil || p.Pages < 0 {
		return root.Invalid(true)
	}
	if p.Pages == 0 {
		return root
	}
	*page = max(1, min(*page, p.Pages))
	before := *page
	siblings := p.Siblings
	if siblings <= 0 {
		siblings = 1
	}
	if p.SiblingCount != nil {
		siblings = *p.SiblingCount
	}
	boundaries := 1
	if p.BoundaryCount != nil {
		boundaries = *p.BoundaryCount
	}
	budget := p.MaxVisible
	if budget <= 0 {
		budget = 4096
	}
	numbers, valid := paginationNumbers(p.Pages, *page, siblings, boundaries, budget)
	if siblings < 0 || boundaries < 0 || !valid {
		return root.Invalid(true).Disabled(true)
	}
	root.Children(func() {
		PaginationContent(c, func(current *ui.Context) {
			var currentPage ui.Element
			var boundaryFocused bool
			button := func(kind paginationControlKind, n int, text, accessible string, disabled bool) {
				// Previous and next keep an identity independent of destination.
				keyPage := n
				if kind != paginationNumber {
					keyPage = 0
				}
				PaginationItem(current.Key(paginationKey{uint8(kind), keyPage}), func(child *ui.Context) {
					props := PaginationLinkProps{
						Label: accessible, Active: kind == paginationNumber && n == before,
						Disabled: disabled || p.Disabled, Compact: p.Compact, AlwaysShowText: p.AlwaysShowText,
					}
					if p.URL != nil {
						props.URL = p.URL(n)
					}
					if kind == paginationNumber && p.PageContent != nil {
						props.Content = func(ctx *ui.Context) { p.PageContent(ctx, n, props.Active) }
					}
					control, target := paginationControl(child, kind, text, props)
					if props.Active {
						currentPage = target
					}
					if disabled && target.Focused() {
						boundaryFocused = true
					}
					if control.Changed() && !root.IsDisabled() {
						*page = n
					}
				})
			}
			if !p.HidePreviousNext {
				button(paginationPrevious, max(1, before-1), p.PreviousText, p.PreviousLabel, before <= 1)
			}
			last := 0
			for _, n := range numbers {
				if last > 0 && n-last > 1 {
					PaginationEllipsis(current.Key(paginationKey{3, n}))
				}
				pageLabel := "Page " + strconv.Itoa(n)
				if p.PageLabel != nil {
					pageLabel = p.PageLabel(n)
				}
				button(paginationNumber, n, strconv.Itoa(n), pageLabel, false)
				last = n
			}
			if !p.HidePreviousNext {
				target := before
				if target < p.Pages {
					target++
				}
				button(paginationNext, target, p.NextText, p.NextLabel, before >= p.Pages)
			}
			if boundaryFocused && !currentPage.IsDisabled() {
				// The arrow kept its identity but can no longer take keyboard input.
				currentPage.Focus()
				c.Invalidate()
			}
		})
	})
	if before != *page {
		root.SetChanged()
		if p.OnPageChange != nil {
			p.OnPageChange(*page)
		}
		c.Invalidate()
	}
	return root
}
