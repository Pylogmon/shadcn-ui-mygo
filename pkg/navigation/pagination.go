package navigation

import (
	"strconv"

	s "github.com/egoist/mygo/style"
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
	PageContent  func(int, bool)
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

// Pagination binds a one-based page number.
func Pagination(page *ui.Signal[int], p PaginationProps) ui.Element {
	if p.PreviousLabel == "" {
		p.PreviousLabel = "‹ Previous"
	}
	if p.NextLabel == "" {
		p.NextLabel = "Next ›"
	}
	return PaginationWith(page, p)
}

func PaginationWith(page *ui.Signal[int], p PaginationProps) ui.Element {
	label := p.Label
	if label == "" {
		label = "Pagination"
	}
	root := PaginationNav(label, nil).Style(s.Width(s.Fill)).Disabled(p.Disabled)
	if page == nil || p.Pages < 0 {
		return root.Invalid(true)
	}
	if p.Pages == 0 {
		return root
	}
	clamp := func(index int) int { return min(p.Pages, max(1, index)) }
	current := func() int { return clamp(page.Get()) }
	ui.Watch(page.Get, func(index, _ int) { page.Set(clamp(index)) })
	siblings, boundaries, budget := p.Siblings, 1, p.MaxVisible
	if siblings <= 0 {
		siblings = 1
	}
	if p.SiblingCount != nil {
		siblings = *p.SiblingCount
	}
	if p.BoundaryCount != nil {
		boundaries = *p.BoundaryCount
	}
	if budget <= 0 {
		budget = 4096
	}
	type window struct {
		numbers []int
		valid   bool
	}
	read := ui.NewMemoFunc(func() window {
		numbers, ok := paginationNumbers(p.Pages, current(), siblings, boundaries, budget)
		return window{numbers, ok && siblings >= 0 && boundaries >= 0}
	}, nil)
	root.Invalid(func() bool { return !read.Get().valid }).Disabled(func() bool { return p.Disabled || !read.Get().valid })
	var previous, next ui.Element
	visible := map[int]ui.Element{}
	choose := func(to int) {
		if to == page.Peek() || p.Disabled || !read.Get().valid {
			return
		}
		boundary := to == 1 && previous.Focused() || to == p.Pages && next.Focused()
		page.Set(to)
		if boundary {
			if target := visible[to]; target.Valid() {
				target.Focus()
			} else {
				ui.Current().After(0, func() { visible[to].Focus() })
			}
		}
		root.SetChanged()
		if p.OnPageChange != nil {
			p.OnPageChange(to)
		}
	}
	root.Children(func() {
		ui.Show(func() bool { return read.Get().valid }, func() {
			PaginationContent(func() {
				arrow := func(kind paginationControlKind, caption, label string, delta int, handle *ui.Element) {
					readPage := func() int {
						at := current()
						if at == 1 && delta < 0 || at == p.Pages && delta > 0 {
							return at
						}
						return clamp(at + delta)
					}
					props := PaginationLinkProps{
						Label: label, Compact: p.Compact, AlwaysShowText: p.AlwaysShowText,
						DisabledSource: func() bool { return p.Disabled || readPage() == current() },
						OnActivate:     func() { choose(readPage()) },
					}
					if p.URL != nil {
						props.URLSource = func() string { return p.URL(readPage()) }
					}
					PaginationItem(func() { mountPaginationControl(kind, caption, props, handle) }).Key(paginationKey{kind: uint8(kind)})
				}
				if !p.HidePreviousNext {
					arrow(paginationPrevious, p.PreviousText, p.PreviousLabel, -1, &previous)
				}
				ui.For(func() []paginationKey {
					numbers := read.Get().numbers
					keys := make([]paginationKey, 0, len(numbers)+2)
					last := 0
					for _, n := range numbers {
						if last > 0 && n-last > 1 {
							keys = append(keys, paginationKey{kind: 3, page: n})
						}
						keys = append(keys, paginationKey{kind: uint8(paginationNumber), page: n})
						last = n
					}
					return keys
				}, func(key paginationKey) paginationKey { return key }, func(key paginationKey) {
					if key.kind == 3 {
						PaginationEllipsis()
						return
					}
					n := key.page
					label := "Page " + strconv.Itoa(n)
					if p.PageLabel != nil {
						label = p.PageLabel(n)
					}
					props := PaginationLinkProps{Label: label, Disabled: p.Disabled, Compact: p.Compact, AlwaysShowText: p.AlwaysShowText,
						ActiveSource: func() bool { return n == current() }, OnActivate: func() { choose(n) },
					}
					if p.URL != nil {
						props.URL = p.URL(n)
					}
					if p.PageContent != nil {
						props.Content = func() {
							ui.DynamicOn(props.ActiveSource, func(active bool) { p.PageContent(n, active) })
						}
					}
					PaginationItem(func() {
						_, visible[n] = paginationControl(paginationNumber, strconv.Itoa(n), props)
						ui.OnCleanup(func() { delete(visible, n) })
					})
				})
				if !p.HidePreviousNext {
					arrow(paginationNext, p.NextText, p.NextLabel, 1, &next)
				}
			})
		})
	})
	return root
}
