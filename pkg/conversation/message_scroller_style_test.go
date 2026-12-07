package conversation

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestMessageScrollerCompoundNativeFontInheritancePixelsAndVegaGap(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, family := range []string{"monospace", "serif"} {
			t.Run(fmt.Sprintf("%v/%s", dark, family), func(t *testing.T) {
				render := func(reference bool) *ui.Tester {
					var s MessageScrollerState
					return ui.NewTesterWith(func() {
						tokens := theme.Light()
						if dark {
							tokens = theme.Dark()
						}
						theme.Scope(tokens).Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tokens.Background), style.Font(family), style.FontSize(22), style.FontWeight(700), style.LineHeight(1.6), style.TextColor(style.RGB(30, 110, 150))).Children(func() {
							items := func() {
								for _, text := range []string{"MMMM inherited native text", "Second message"} {
									if reference {
										ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true)).Children(func() { ui.Text(text) })
									} else {
										MessageScrollerItem(&s, MessageScrollerItemProps{ID: text}, func() { ui.Text(text) })
									}
								}
							}
							if reference {
								ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip)).Children(func() {
									ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
										ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(style.Percent(100)), style.NoShrink(true), style.Gap(32)).Children(func() { items() })
									})
								})
							} else {
								MessageScrollerWith(&s, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func() {
									MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() { MessageScrollerContent(&s, MessageScrollerContentProps{}, items) })
								})
							}
						})
					}, 460, 220, ui.TesterOptions{ReduceMotion: true})
				}
				actual, reference := render(false), render(true)
				if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
					t.Fatal("compound scopes changed inherited native glyph/font/line metrics")
				}
				first, _ := actual.Find("MMMM inherited native text")
				second, _ := actual.Find("Second message")
				if math.Abs(float64(second.Y-first.Y-first.H-32)) > .001 {
					t.Fatalf("Vega gap %v", second.Y-first.Y-first.H)
				}
				scrollerIdle(t, actual)
			})
		}
	}
}

func TestMessageScrollerCompoundUsesMyGoScrollbarThemeAndVisibility(t *testing.T) {
	var s MessageScrollerState
	zero := float32(0)
	tokens := theme.Light()
	tokens.Border = style.RGB(20, 190, 130)
	native := tokens.Theme()
	native.Scrollbar = style.RGB(190, 20, 130)
	tokens.Background = style.RGB(250, 245, 240)
	r := ui.NewTesterWith(func() {
		ui.Themed(native).Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tokens.Background)).Children(func() {
			MessageScrollerWith(&s, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func() {
				MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
					MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero}, func() {
						for i := 0; i < 8; i++ {
							MessageScrollerItem(&s, MessageScrollerItemProps{ID: fmt.Sprint(i)}, func() { ui.Text(fmt.Sprint(i)).Style(style.Height(80)) })
						}
					})
				})
			})
		})
	}, 320, 200, ui.TesterOptions{ReduceMotion: true})
	if got := r.Image().RGBAAt(315, 20); got != (color.RGBA{250, 245, 240, 255}) {
		t.Fatalf("native auto scrollbar showed before hover: %v", got)
	}
	r.MoveTo(ui.Point{X: 100, Y: 50})
	if got := r.Image().RGBAAt(315, 20); got != (color.RGBA{190, 20, 130, 255}) {
		t.Fatalf("native theme scrollbar=%v", got)
	}
	s.ScrollToEnd()
	r.Frame()
	if !s.AutoScrolling() {
		t.Fatal("automatic scroll status absent")
	}
	if got := r.Image().RGBAAt(315, 170); got != (color.RGBA{190, 20, 130, 255}) {
		t.Fatalf("automatic scrolling changed native scrollbar visibility: %v", got)
	}
	r.Advance(181 * time.Millisecond)
	r.Frame()
	if got := r.Image().RGBAAt(315, 170); got != (color.RGBA{190, 20, 130, 255}) {
		t.Fatalf("settled native scrollbar=%v", got)
	}
	scrollerIdle(t, r)
}

func TestMessageScrollerCompoundFluentRTLUsesNativeOverlayWithoutGutter(t *testing.T) {
	var s MessageScrollerState
	zero := float32(0)
	r := ui.NewTesterWith(func() {
		MessageScrollerWith(&s, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart}, func() {
			MessageScrollerViewport(&s, MessageScrollerViewportProps{}, func() {
				MessageScrollerContent(&s, MessageScrollerContentProps{Gap: &zero}, func() {
					for i := 0; i < 8; i++ {
						MessageScrollerItem(&s, MessageScrollerItemProps{ID: fmt.Sprint(i)}, func() { ui.Text(fmt.Sprint(i)).Style(style.Height(80)) })
					}
				})
			})
		}).Direction(ui.RightToLeft)
	}, 320, 200, ui.TesterOptions{ReduceMotion: true})
	first, _ := r.Find("0")
	if first.X != 0 || first.W != 320 {
		t.Fatalf("native overlay reserved a custom RTL gutter=%v", first)
	}
	scrollerIdle(t, r)
}
