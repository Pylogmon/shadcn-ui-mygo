package gallery

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/chartcatalog"
)

func TestGalleryChartSourceDirectoryKeepsDraftsAndBoundSearch(t *testing.T) {
	s := New()
	s.selectPreview("display")
	signalField(&s.Email).Set("draft@example.test")
	signalField(&s.Query).Set("global query")
	r := ui.NewTesterWith(func() {
		s.Theme.Apply()
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Show(func() bool { return s.previewIndex.Get() == previewPageIndex("display") }, s.chartSourcePreview, func() {
				ui.Text("Another page")
			})
		})
	}, 900, 1050, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Find chart example"); err != nil {
		t.Fatal(err)
	}
	r.Type("chart-tooltip-advanced")
	if signalField(&s.chartCatalogue.Query).Peek() != "chart-tooltip-advanced" || !r.HasText("800 kcal") {
		t.Fatal("source directory search did not render the selected actual tooltip")
	}
	model := s.chartCatalogue.Model("chart-tooltip-advanced")
	signalField(&model.Selected).Set(3)
	s.selectPreview("overview")
	r.SetDark(true)
	s.selectPreview("display")
	r.SetDark(false)
	if signalField(&s.chartCatalogue.Model("chart-tooltip-advanced").Selected).Peek() != 3 || signalField(&s.Email).Peek() != "draft@example.test" || signalField(&s.Query).Peek() != "global query" {
		t.Fatal("chart directory changed Gallery draft/global-search state")
	}
	count := 0
	for _, entry := range chartcatalog.Entries() {
		if entry.Section == "catalogue" {
			count++
		}
	}
	if count != 70 {
		t.Fatalf("Gallery directory has %d source entries", count)
	}
}
