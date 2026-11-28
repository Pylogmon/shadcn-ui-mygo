package display

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCarouselNavigationStylesMatchFixedCSS(t *testing.T) {
	data, err := os.ReadFile("testdata/shadcn-carousel/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixed map[theme.Style]struct {
		SourceSHA256, Corner    string
		Size, Icon, RadiusScale float32
	}
	if err := json.Unmarshal(data, &fixed); err != nil {
		t.Fatal(err)
	}
	if len(fixed) != len(theme.Styles()) {
		t.Fatal("carousel style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want := fixed[preset]
			if len(want.SourceSHA256) != 64 {
				t.Fatal("missing fixed CSS checksum")
			}
			tokens := theme.Light()
			tokens.Style = preset
			tokens.Radius = 4
			tokens.Border = ui.RGB(50, 100, 150)
			tokens.Foreground = ui.RGB(20, 40, 40)
			selected, legacySelected := 1, 1
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(64).Gap(16).Children(func() {
					CarouselContainer(c, &selected, CarouselContainerProps{Count: 3, Height: 80}, func(c *ui.Context) {
						CarouselContent(c, CarouselContentProps{}, func(c *ui.Context) {
							for i := range 3 {
								CarouselItem(c, i, CarouselItemProps{}, nil)
							}
						})
						CarouselPrevious(c, CarouselControlProps{Label: "Composed previous"})
						CarouselNext(c, CarouselControlProps{Label: "Composed next"})
					})
					CarouselWith(c, &legacySelected, CarouselProps{Count: 3, Height: 48}, nil)
					ui.Row(c).Gap(16).Children(func() {
						for i, icon := range []*ui.SVG{outlined.ChevronLeft(), outlined.ChevronRight()} {
							face := control.Button(c, "", control.ButtonProps{Variant: control.Outline, Size: control.IconSmall, Label: fmt.Sprintf("Reference %d", i)})
							switch want.Corner {
							case "full":
								face.Radius(want.Size / 2)
							case "button":
							default:
								face.Radius(want.RadiusScale * tokens.Radius)
							}
							face.Children(func() { ui.Icon(c, icon).Size(want.Icon, want.Icon) })
						}
					})
				})
			}, 420, 370, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			image := r.Image()
			for index, labels := range [][2]string{{"Composed previous", "Previous slide"}, {"Composed next", "Next slide"}} {
				actual, legacy := carouselButtonBounds(t, r, labels[0]), carouselButtonBounds(t, r, labels[1])
				if actual.W != want.Size || actual.H != want.Size || legacy.W != want.Size || legacy.H != want.Size {
					t.Fatalf("navigation size differs from %g DIP: composed=%+v legacy=%+v", want.Size, actual, legacy)
				}
				ref := carouselButtonBounds(t, r, fmt.Sprintf("Reference %d", index))
				for y := range int(want.Size) {
					for x := range int(want.Size) {
						got := image.RGBAAt(int(actual.X)+x, int(actual.Y)+y)
						expected := image.RGBAAt(int(ref.X)+x, int(ref.Y)+y)
						if got != expected {
							t.Fatalf("%s pixel at (%d,%d) differs from %s corner and %g-DIP icon: %v vs %v", labels[0], x, y, want.Corner, want.Icon, got, expected)
						}
					}
				}
			}
		})
	}
}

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
