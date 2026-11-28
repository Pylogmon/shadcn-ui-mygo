package navigation

import (
	"fmt"
	"image/color"

	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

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
