package display

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCarouselNavigationCustomContentWaitsForLoading(t *testing.T) {
	selected := 1
	var changes []int
	button := control.ButtonProps{Size: control.IconLarge, Variant: control.Outline, Icon: outlined.Add(), Loading: true}
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Padding(64).Children(func() {
			CarouselContainer(c, &selected, CarouselContainerProps{Count: 3, Height: 80, Label: "Tour", OnSelect: func(i int) { changes = append(changes, i) }}, func(c *ui.Context) {
				CarouselContent(c, CarouselContentProps{}, func(c *ui.Context) {
					for i := range 3 {
						CarouselItem(c, i, CarouselItemProps{}, nil)
					}
				})
				CarouselNext(c, CarouselControlProps{Label: "Advance", Button: &button, Content: func(c *ui.Context) {
					ui.Text(c, "Go")
				}})
			})
		})
	}, 420, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	busy, ok := r.AccessByRole(ui.RoleButton, "Advance")
	if !ok || !busy.Disabled || !busy.Busy || r.HasText("Go") || busy.Bounds.W != 40 || busy.Bounds.H != 40 {
		t.Fatalf("loading button did not keep its accessible busy state and custom size: %+v", busy)
	}
	r.ClickAt(busy.Bounds.X+busy.Bounds.W/2, busy.Bounds.Y+busy.Bounds.H/2)
	if len(changes) != 0 || selected != 1 {
		t.Fatal("loading navigation button activated")
	}
	button.Loading = false
	r.Frame()
	if !r.HasText("Go") {
		t.Fatal("custom control content did not return after loading")
	}
	if err := r.Click("Advance"); err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0] != 2 || selected != 2 || !r.Focused("Tour") {
		t.Fatalf("restored control did not navigate once and return boundary focus: selection=%d changes=%v", selected, changes)
	}
}

func carouselButtonBounds(t *testing.T, r *ui.Tester, name string) ui.Rect {
	t.Helper()
	button, ok := r.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("missing carousel button %q", name)
	}
	return button.Bounds
}
