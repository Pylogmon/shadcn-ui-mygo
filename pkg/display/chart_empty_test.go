package display

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestChartLegacyEmptySurfacesDoNotReserveParentGaps(t *testing.T) {
	for _, name := range []string{"tooltip", "legend"} {
		t.Run(name, func(t *testing.T) {
			populated := ui.NewSignal(false)
			text := ui.NewSignal("Original")
			r := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10)).Children(func() {
					ui.Box().Style(s.Width(20), s.Height(20)).Label("Before")
					ui.Show(populated, func() {
						if name == "tooltip" {
							data := ChartTooltipData{}
							{
								data.Items = []ChartTooltipItem{{Label: "Revenue", Value: 20, Color: s.RGB(20, 80, 220)}}
							}
							ChartTooltip(data)
						} else {
							var items []ChartLegendItem
							{
								items = []ChartLegendItem{{Label: "Revenue", Color: s.RGB(20, 80, 220)}}
							}
							ChartLegend(items)
						}
					})
					ui.TextInput(text).Label("After editor")
				})
			}, 400, 260)
			checkGap := func() {
				before, _ := r.Find("Before")
				after, _ := r.Find("After editor")
				if gap := after.Y - before.Y - before.H; gap != 10 {
					t.Fatalf("empty %s reserved a flex slot: gap%g want10", name, gap)
				}
			}
			checkGap()
			if err := r.Click("After editor"); err != nil {
				t.Fatal(err)
			}
			r.Command("selectAll")
			populated.Set(true)
			r.Frame()
			if !r.HasText("Revenue") {
				t.Fatal("nonempty surface failed to enter the native layout")
			}
			populated.Set(false)
			r.Frame()
			checkGap()
			r.Type("Retained")
			if text.Get() != "Retained" || !r.Focused("After editor") {
				t.Fatal("empty/content toggles remounted the adjacent editor")
			}
		})
	}
}
