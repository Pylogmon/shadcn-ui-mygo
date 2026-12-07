package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
)

func (s *State) breadcrumbPreview() {
	selection := signalField(&s.breadcrumbSelection)
	items := []navigation.BreadcrumbItem{
		{Key: "home", Label: "shadcn/ui", URL: "https://ui.shadcn.com/create"},
		{Key: "components", Label: tr("Components"), URL: "https://ui.shadcn.com/docs/components"},
		{Key: "forms", Label: tr("Forms")},
		{Key: "patterns", Label: tr("Patterns")},
		{Key: "navigation", Label: tr("Navigation")},
	}
	props := navigation.BreadcrumbProps{MaxItems: 3, EllipsisLabel: tr("Show parent routes"), OnSelect: func(item navigation.BreadcrumbItem) {
		selection.Set(tr("Selected parent: ") + item.Label)
	}}
	ui.DynamicOn(s.nativeMenus, func(native bool) {
		var err error
		if native {
			_, err = navigation.NativeBreadcrumbWith("gallery-routes", items, props)
		} else {
			_, err = navigation.BreadcrumbWith(s.Popovers, "gallery-routes", items, props)
		}
		if err != nil {
			s.popupError(err)
		}
	})
	ui.Show(func() bool { return selection.Get() != "" }, func() {
		ui.Text(selection).Role(ui.RoleStatus).Style(style.FontSize(14))
	})
}

func (s *State) paginationPreview() {
	display.Card(func() {
		s.cardHeader("Pagination", "Explore a million pages with a bounded navigation window.")
		navigation.PaginationWith(signalField(&s.PageNumber), navigation.PaginationProps{Pages: 1_000_000, Label: tr("Preview pages")})
		format := tr("Page %d of 1,000,000")
		ui.Text(func() string { return fmt.Sprintf(format, s.PageNumber.Get()) }).Role(ui.RoleStatus).Style(style.FontSize(14))
	})
}
