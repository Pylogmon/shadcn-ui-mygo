package display

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const dataTableDefaultPageSize = 10

func (s *DataTableState) pageSize() int {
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
	s.Page = max(0, min(s.Page, s.PageCount(filteredCount)-1))
	return s.Page * s.pageSize()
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
}

var dataTablePageSizes = []int{10, 20, 25, 30, 40, 50}

type dataTablePagerFocus struct{ first, last ui.Handle }

func dataTablePager(c *ui.Context, state *DataTableState, filteredCount int) {
	t := theme.TokensOf(c)
	pager := ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(12).
		Role(ui.RoleNavigation).Label("Table pagination")
	focus := ui.Local(pager, "shadcn.display.data-table.pager", func() dataTablePagerFocus { return dataTablePagerFocus{} })
	pager.Children(func() {
		ui.Text(c, fmt.Sprintf("%d results", filteredCount)).MinWidth(0).Grow(1).FontSize(13).TextColor(t.MutedForeground)
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "Rows per page").FontSize(13).FontWeight(500).AccessHidden(true)
			dataTablePageSizePicker(c, state, filteredCount)
		})
		pages := state.PageCount(filteredCount)
		current := ui.Text(c, fmt.Sprintf("Page %d of %d", min(state.Page+1, pages), pages)).FontSize(13).FontWeight(500).
			Focusable().TabStop(false).FocusRingColor(t.Ring)
		width, _ := c.Size()
		showEnds := width >= 1024
		if !showEnds && (focus.first.Focused(c) || focus.last.Focused(c)) {
			current.Focus()
		}
		first, previous := outlined.KeyboardDoubleArrowLeft(), outlined.KeyboardArrowLeft()
		next, last := outlined.KeyboardArrowRight(), outlined.KeyboardDoubleArrowRight()
		if c.Direction() == ui.RightToLeft {
			first, previous, next, last = last, next, previous, first
		}
		page := state.Page
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			button := func(label string, icon *ui.SVG, target int, disabled bool, handle *ui.Handle) {
				e := control.Button(c.Key(label), "", control.ButtonProps{
					Label: label, Icon: icon, Variant: control.Outline, Size: control.IconSmall, Disabled: disabled,
				})
				if handle != nil {
					e.Bind(handle)
				}
				if disabled && e.Focused() {
					current.Focus()
				}
				if e.Clicked() {
					state.Page = target
					c.Invalidate()
				}
			}
			if showEnds {
				button("Go to first page", first, 0, page == 0, &focus.first)
			}
			button("Previous", previous, page-1, page == 0, nil)
			button("Next", next, page+1, page >= pages-1, nil)
			if showEnds {
				button("Go to last page", last, pages-1, page >= pages-1, &focus.last)
			}
		})
	})
}

func dataTablePageSizePicker(c *ui.Context, state *DataTableState, filteredCount int) {
	size := state.pageSize()
	sizes := dataTablePageSizes
	if !slices.Contains(sizes, size) {
		sizes = append(slices.Clone(sizes), size)
		slices.Sort(sizes)
	}
	options := make([]control.Option, 0, len(sizes))
	for _, size := range sizes {
		value := strconv.Itoa(size)
		options = append(options, control.Option{Value: value, Label: value})
	}
	selected := strconv.Itoa(size)
	alignItem := false
	trigger := control.Select(c, &selected, control.SelectProps{
		Label: "Rows per page", Size: control.Small, Options: options,
		Content: control.SelectContentProps{Side: control.SelectSideTop, AlignItemWithTrigger: &alignItem},
	}).MinWidth(70)
	if trigger.Changed() {
		next, _ := strconv.Atoi(selected)
		state.SetPageSize(next, filteredCount)
		c.Invalidate()
	}
}
