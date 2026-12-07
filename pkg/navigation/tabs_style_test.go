package navigation

import (
	"fmt"
	"image/color"

	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTabsLineIndicatorPaintsBeyondTriggerOnLogicalEnd(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("vertical=%v/%s", vertical, direction), func(t *testing.T) {
				tokens := theme.Light()
				tokens.Style = theme.StyleSera
				tokens.Foreground, tokens.Background = s.RGB(0, 245, 0), s.RGB(0, 0, 0)
				value := ui.NewSignal("one")
				r := ui.NewTesterWith(func() {
					theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Background)).Children(func() {
						TabsRoot(value, TabsRootProps{Vertical: vertical}, func() {
							TabsList(TabsListProps{Variant: TabsLine}, func() {
								TabsTrigger("one", TabsTriggerProps{Label: "Selected tab", HideLabel: true}).Style(s.Width(80), s.Height(32))
							})
						})
					})
				}, 240, 140, ui.TesterOptions{ReduceMotion: true})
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
	preset := ui.NewSignal(theme.StyleVega)
	value, changes := ui.NewSignal("one"), 0
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			tokens := theme.Light()
			tokens.Style = preset.Get()
			return tokens
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			TabsRoot(value, TabsRootProps{OnValueChange: func(string) { changes++ }}, func() {
				TabsList(TabsListProps{}, func() {
					TabsTrigger("one", TabsTriggerProps{Label: "ilerleme"})
					TabsTrigger("two", TabsTriggerProps{Label: "sonraki"})
				})
				TabsContent("one", TabsContentProps{}, func() { ui.Text("First panel") })
				TabsContent("two", TabsContentProps{}, func() { ui.Text("Second panel") })
			})
		})
	}, 380, 160, ui.TesterOptions{ReduceMotion: true})
	r.SetLocale("tr-TR")
	r.Key(0, ui.KeyTab)
	preset.Set(theme.StyleSera)
	r.Frame()
	first, ok := r.AccessByRole(ui.RoleTab, "ilerleme")
	if !ok || !first.Focused || !first.Selected || first.Bounds.H != 31 || !r.HasText("İLERLEME") || changes != 0 {
		t.Fatalf("Sera restyling changed native selection, focus or localized text: %+v texts=%v", first, r.Texts())
	}
	r.Key(0, ui.KeyRight)
	second, ok := r.AccessByRole(ui.RoleTab, "sonraki")
	if !ok || !second.Focused || !second.Selected || value.Get() != "two" || changes != 1 || !r.HasText("Second panel") {
		t.Fatalf("native keyboard navigation after restyling selected %q (%d changes): %+v", value.Get(), changes, second)
	}
}
