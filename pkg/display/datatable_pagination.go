package display

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const dataTableDefaultPageSize = 10

func (s *DataTableState) pageSize() int {
	s.track()
	if s.PageSize > 0 {
		return s.PageSize
	}
	return dataTableDefaultPageSize
}

// PageCount returns the number of pages for a filtered row count. An empty
// table has zero pages, and a nonpositive PageSize uses the default of ten.
func (s *DataTableState) PageCount(filteredCount int) int {
	if filteredCount <= 0 {
		return 0
	}
	return 1 + (filteredCount-1)/s.pageSize()
}

func (s *DataTableState) pageStart(filteredCount int) int {
	return max(0, min(s.Page, s.PageCount(filteredCount)-1)) * s.pageSize()
}

// SetPageSize changes the page size, retaining the previous page's first row
// in the new page when possible. Pass the filtered count returned by DataRows.
// Nonpositive sizes leave the current settings unchanged.
func (s *DataTableState) SetPageSize(size, filteredCount int) {
	if size <= 0 {
		return
	}
	start := s.pageStart(filteredCount)
	s.PageSize, s.Page = size, start/size
	s.notify()
}

var dataTablePageSizes = []int{10, 20, 25, 30, 40, 50}

func dataTablePager(state *DataTableState, total func() int) {
	c := ui.Current()
	tokens := theme.TokensReader()
	page := func() int { return state.pageStart(total()) / state.pageSize() }
	pages := func() int { return state.PageCount(total()) }
	pager := ui.Row().Role(ui.RoleNavigation).Label("Table pagination").
		Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(12))
	pager.Children(func() {
		ui.Text(func() string { return strconv.Itoa(total()) + " results" }).Style(style.MinWidth(0), style.Grow(1), style.FontSize(13),
			style.TextColor(func() style.Color { return tokens().MutedForeground }))
		ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Text("Rows per page").Style(style.FontSize(13), style.FontWeight(500)).AccessHidden(true)
			dataTablePageSizePicker(state, total)
		})
		current := ui.Text(func() string { return fmt.Sprintf("Page %d of %d", min(page()+1, pages()), pages()) }).
			Focusable().TabStop(false).FocusRing(false).Style(style.FontSize(13), style.FontWeight(500), style.Dynamic(func() style.Attr {
			return style.FocusVisible(style.Shadow(style.BoxShadow{Spread: 3, Color: tokens().FocusRingColor().Alpha(.5)}))
		}))
		first, previous := outlined.KeyboardDoubleArrowLeft(), outlined.KeyboardArrowLeft()
		next, last := outlined.KeyboardArrowRight(), outlined.KeyboardDoubleArrowRight()
		if ui.Untrack(c.Direction) == ui.RightToLeft {
			first, previous, next, last = last, next, previous, first
		}
		ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			button := func(label string, icon *ui.SVG, target func() int, disabled func() bool) ui.Element {
				e := control.Button("", control.ButtonProps{Label: label, Icon: icon, Variant: control.Outline, Size: control.IconSmall}).
					Disabled(disabled).OnClick(func() {
					state.SetPage(target())
					if disabled() {
						current.Focus()
					}
				})
				ui.Watch(disabled, func(on, _ bool) {
					if on && e.Focused() {
						current.Focus()
					}
				})
				return e
			}
			var firstPage, lastPage ui.Element
			ends := ui.NewSignal(false)
			ui.Watch(func() bool { return c.Size().Get().Width >= 1024 }, func(wide, _ bool) {
				// Move focus before Show removes the buttons and clears their focus.
				if !wide && (firstPage.Focused() || lastPage.Focused()) {
					current.Focus()
				}
				ends.Set(wide)
			})
			noPrev := func() bool { return page() == 0 }
			noNext := func() bool { return page() >= pages()-1 }
			ui.Show(ends, func() { firstPage = button("Go to first page", first, func() int { return 0 }, noPrev) })
			button("Previous", previous, func() int { return page() - 1 }, noPrev)
			button("Next", next, func() int { return page() + 1 }, noNext)
			ui.Show(ends, func() { lastPage = button("Go to last page", last, func() int { return pages() - 1 }, noNext) })
		})
	})
}

func dataTablePageSizePicker(state *DataTableState, total func() int) {
	size := ui.NewMemo(state.pageSize)
	options := func() []control.Option {
		current := size.Get()
		sizes := dataTablePageSizes
		if !slices.Contains(sizes, current) {
			sizes = append(slices.Clone(sizes), current)
			slices.Sort(sizes)
		}
		choices := make([]control.Option, 0, len(sizes))
		for _, n := range sizes {
			value := strconv.Itoa(n)
			choices = append(choices, control.Option{Value: value, Label: value})
		}
		return choices
	}
	value := ui.NewSignal(strconv.Itoa(size.Peek()))
	ui.Watch(size.Get, func(n, _ int) { value.Set(strconv.Itoa(n)) })
	alignItem := false
	control.Select(value, control.SelectProps{
		Label: "Rows per page", Size: control.Small, OptionsSource: options,
		Content: control.SelectContentProps{Side: control.SelectSideTop, AlignItemWithTrigger: &alignItem},
		OnChange: func(text string) {
			if n, err := strconv.Atoi(text); err == nil {
				state.SetPageSize(n, total())
			}
		},
	}).Style(style.MinWidth(70))
}
