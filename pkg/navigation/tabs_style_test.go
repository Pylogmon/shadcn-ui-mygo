package navigation

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTabsStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                          string
		ListHeight, ListPad, ListRadius       float32
		VerticalListPad, VerticalListRadius   float32
		X, Y, VerticalX, VerticalY, IconStart float32
		Radius, VerticalRadius, Gap, Icon     float32
		Font, Line, PanelFont, PanelLine      float32
		Weight                                int
		Uppercase, Shadow, TransparentBorder  bool
	}
	data, err := os.ReadFile("testdata/shadcn-tabs/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(fixture) != len(styles) {
		t.Fatal("tabs style inventory differs from fixed CSS")
	}
	for _, style := range styles {
		t.Run(string(style), func(t *testing.T) {
			want, s := fixture[style], tabsStyleOf(style)
			got := metrics{SourceSHA256: want.SourceSHA256, ListHeight: s.listHeight, ListPad: s.listPad, ListRadius: s.listRadius,
				VerticalListPad: s.verticalListPad, VerticalListRadius: s.verticalListRadius,
				X: s.x, Y: s.y, VerticalX: s.verticalX, VerticalY: s.verticalY, IconStart: s.iconStart,
				Radius: s.radius, VerticalRadius: s.verticalRadius, Gap: s.gap, Icon: s.icon,
				Font: s.font, Line: s.line, PanelFont: s.panelFont, PanelLine: s.panelLine, Weight: s.weight,
				Uppercase: s.uppercase, Shadow: s.shadow, TransparentBorder: s.transparentBorder,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Errorf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style = style
			index, value := 0, "one"
			r := ui.NewTester(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(20).Gap(12).Children(func() {
					Tabs(c, &index, TabsProps{Label: "Indexed", Items: []TabItem{{Label: "First"}, {Label: "Second"}}}, nil)
					TabsRoot(c, &value, TabsRootProps{}, func(c *ui.Context) {
						TabsList(c, TabsListProps{Label: "Composed", Variant: TabsLine}, func(c *ui.Context) {
							TabsTrigger(c, "one", TabsTriggerProps{Label: "Composed first"})
							TabsTrigger(c, "two", TabsTriggerProps{Label: "Composed second"})
						})
					})
				})
			}, 410, 200)
			for _, spec := range []struct {
				list, first, second string
				gap                 float32
			}{{"Indexed", "First", "Second", 0}, {"Composed", "Composed first", "Composed second", 4}} {
				list, listOK := r.AccessByRole(ui.RoleTabList, spec.list)
				first, firstOK := r.AccessByRole(ui.RoleTab, spec.first)
				second, secondOK := r.AccessByRole(ui.RoleTab, spec.second)
				if !listOK || !firstOK || !secondOK || !first.Selected || second.Selected || list.Bounds.H != want.ListHeight ||
					first.Bounds.H != want.ListHeight-2*want.ListPad-1 || first.Bounds.X-list.Bounds.X != want.ListPad ||
					second.Bounds.X-first.Bounds.X-first.Bounds.W != spec.gap {
					t.Errorf("%s: list=%+v first=%+v second=%+v", spec.list, list, first, second)
				}
			}
		})
	}
}

func TestTabsLineIndicatorPaintsBeyondTriggerOnLogicalEnd(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("vertical=%v/%s", vertical, direction), func(t *testing.T) {
				tokens := theme.Light()
				tokens.Style = theme.StyleSera
				tokens.Foreground, tokens.Background = ui.RGB(0, 245, 0), ui.RGB(0, 0, 0)
				value := "one"
				r := ui.NewTesterWith(func(c *ui.Context) {
					theme.Scope(c, tokens).Fill().Padding(20).Background(tokens.Background).Children(func() {
						TabsRoot(c, &value, TabsRootProps{Vertical: vertical}, func(c *ui.Context) {
							TabsList(c, TabsListProps{Variant: TabsLine}, func(c *ui.Context) {
								TabsTrigger(c, "one", TabsTriggerProps{Label: "Selected tab", HideLabel: true}).Size(80, 32)
							})
						})
					})
				}, 240, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				r.SetDirection(direction)
				tab, ok := r.AccessByRole(ui.RoleTab, "Selected tab")
				if !ok || !tab.Selected {
					t.Fatal("line variant lost native selection")
				}
				im, box := r.Image(), tab.Bounds
				green := color.RGBA{G: 245, A: 255}
				matches := 0
				for offset := range 6 {
					x, y := int(box.X+box.W/2), int(box.Y+box.H)+offset
					if vertical {
						x, y = int(box.X+box.W)+offset, int(box.Y+box.H/2)
						if direction == ui.RightToLeft {
							x = int(box.X) - 1 - offset
						}
					}
					if im.RGBAAt(x, y) == green {
						matches++
					}
				}
				if matches != 2 {
					t.Errorf("expected two painted pixels beyond the actual trigger, found %d at %v", matches, box)
				}
			})
		}
	}
}

func TestTabsSeraRestyleRetainsNativeNamesAndFocus(t *testing.T) {
	tokens := theme.Light()
	value, changes := "one", 0
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Children(func() {
			TabsRoot(c, &value, TabsRootProps{OnValueChange: func(string) { changes++ }}, func(c *ui.Context) {
				TabsList(c, TabsListProps{}, func(c *ui.Context) {
					TabsTrigger(c, "one", TabsTriggerProps{Label: "ilerleme"})
					TabsTrigger(c, "two", TabsTriggerProps{Label: "sonraki"})
				})
				TabsContent(c, "one", TabsContentProps{}, func(c *ui.Context) { ui.Text(c, "First panel") })
				TabsContent(c, "two", TabsContentProps{}, func(c *ui.Context) { ui.Text(c, "Second panel") })
			})
		})
	}, 380, 160, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.SetLocale("tr-TR")
	r.Key(0, ui.KeyTab)
	tokens.Style = theme.StyleSera
	r.Frame()
	first, ok := r.AccessByRole(ui.RoleTab, "ilerleme")
	if !ok || !first.Focused || !first.Selected || first.Bounds.H != 31 || !r.HasText("İLERLEME") || changes != 0 {
		t.Fatalf("Sera restyling changed native selection, focus or localized text: %+v texts=%v", first, r.Texts())
	}
	r.Key(0, ui.KeyRight)
	second, ok := r.AccessByRole(ui.RoleTab, "sonraki")
	if !ok || !second.Focused || !second.Selected || value != "two" || changes != 1 || !r.HasText("Second panel") {
		t.Fatalf("native keyboard navigation after restyling selected %q (%d changes): %+v", value, changes, second)
	}
}
