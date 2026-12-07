package gallery

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type carouselPreviewState struct {
	initialized                           bool
	layout                                *ui.Signal[string]
	compact, loop, short                  *ui.Signal[bool]
	horizontal, vertical, rtl             *ui.Signal[int]
	order                                 []int
	orderVersion                          *ui.Signal[uint64]
	notes                                 [5]*ui.Signal[string]
	horizontalView, verticalView, rtlView display.CarouselSnapshot
	controllers                           [4]*display.CarouselController
	autoplay                              *display.CarouselAutoplay
	autoplayRoot                          ui.Element
	autoplayHovered                       bool
	autoplaySelected                      *ui.Signal[int]
	autoplayView                          display.CarouselSnapshot
	alignment                             *ui.Signal[string]
	attraction                            *ui.Signal[string]
	free, skip                            *ui.Signal[bool]
	selectionEvents                       int
}

var carouselProjectNames = [...]string{"Discover", "Create", "Review", "Publish", "Share"}

func (s *State) carouselPreview() {
	c := ui.Current()
	p := &s.carousels
	if !p.initialized {
		{
			next0, next1 := true, "half"
			p.initialized = next0
			signalField(&p.layout).Set(next1)
		}
		p.order = []int{0, 1, 2, 3, 4}
		signalField(&p.attraction).Set("25")
		signalField(&p.alignment).Set("start")
	}
	ensure := func(index, selected int) *display.CarouselController {
		if p.controllers[index] == nil || p.controllers[index].Snapshot().Destroyed {
			p.controllers[index], _ = display.NewCarouselController(display.CarouselOptions{StartIndex: display.CarouselValue(selected)})
			if index == 0 {
				p.controllers[index].On(display.CarouselSelect, display.NewCarouselListener(func(*display.CarouselController, display.CarouselEventType) { p.selectionEvents++ }))
			}
		}
		return p.controllers[index]
	}
	vertical := ensure(1, signalField(&p.vertical).Get())
	rtl := ensure(2, signalField(&p.rtl).Get())
	autoplayController := ensure(3, signalField(&p.autoplaySelected).Get())
	if p.autoplay == nil {
		p.autoplay, _ = display.NewCarouselAutoplay(display.CarouselAutoplayOptions{Delay: display.CarouselValue(2 * time.Second), StopOnInteraction: display.CarouselValue(true)})
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Gap(20)).Children(func() {
		explorer := display.Card(func() {
			s.cardHeader("Carousel", "Browse projects, change the layout and keep a note with each card.")
			control.RadioGroup(signalField(&p.layout), control.RadioGroupProps{Label: tr("Carousel layout"), Horizontal: true, Options: localizedOptions([]control.Option{
				{Value: "full", Label: "One card"}, {Value: "half", Label: "Two cards"}, {Value: "third", Label: "Three cards"},
				{Value: "responsive", Label: "Responsive cards"}, {Value: "size", Label: "Responsive item size"}, {Value: "fixed", Label: "Fixed card width"},
			})}).Style(style.Wrap(true), style.MinWidth(0))
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				control.Switch(signalField(&p.compact), control.SwitchProps{Label: tr("Compact card spacing"), Size: control.Small})
				control.Switch(signalField(&p.loop), control.SwitchProps{Label: tr("Loop project cards"), Size: control.Small})
				control.Switch(signalField(&p.short), control.SwitchProps{Label: tr("Show only two projects"), Size: control.Small})
				control.Button(tr("Reverse projects"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() {
					slices.Reverse(p.order)
					signalField(&p.orderVersion).Update(func(n uint64) uint64 { return n + 1 })

				})
			})
			geometry := ui.NewSignalFunc(display.CarouselSnapshot{}, nil)
			horizontal := ensure(0, signalField(&p.horizontal).Peek())
			type behavior struct {
				attraction, alignment string
				loop, free, skip      bool
			}
			ui.Watch(func() behavior {
				return behavior{signalField(&p.attraction).Get(), signalField(&p.alignment).Get(),
					signalField(&p.loop).Get(), signalField(&p.free).Get(), signalField(&p.skip).Get()}
			}, func(config, _ behavior) {
				attraction := 25.
				switch config.attraction {
				case "0":
					attraction = 0
				case "40":
					attraction = 40
				}
				align := display.CarouselAlignStart
				if config.alignment == "center" {
					align = display.CarouselAlignCenter
				}
				horizontal.Configure(display.CarouselOptions{
					Align: &display.CarouselAlignment{Mode: align}, Loop: &config.loop,
					Duration: &attraction, DragFree: &config.free, SkipSnaps: &config.skip,
				})
			})
			window := c.Size()
			basis := func() display.CarouselBasis {
				switch signalField(&p.layout).Get() {
				case "full":
					return display.CarouselBasis{}
				case "third":
					return display.CarouselFraction(1.0 / 3)
				case "fixed":
					return display.CarouselFixed(220)
				case "size":
					if window.Get().Width >= 1024 {
						return display.CarouselFraction(1.0 / 3)
					}
				case "responsive":
					width := window.Get().Width
					if width >= 1024 {
						return display.CarouselFraction(1.0 / 3)
					}
					if width < 640 {
						return display.CarouselBasis{}
					}
				}
				return display.CarouselFraction(.5)
			}
			spacing := func() float32 {
				if signalField(&p.compact).Get() {
					return 4
				}
				return 16
			}
			ui.Box().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 48)).Children(func() {
				display.CarouselContainer(signalField(&p.horizontal), display.CarouselContainerProps{
					Key: "project-cards", Label: tr("Project carousel"), Height: 180,
					Align: display.CarouselAlignStart, Controller: horizontal,
				}, func() {
					display.CarouselContentFor(display.CarouselContentProps{SpacingSource: spacing}, func() []int {
						signalField(&p.orderVersion).Get()
						if signalField(&p.short).Get() {
							return p.order[:2]
						}
						return p.order
					}, func(int) display.CarouselItemProps {
						return display.CarouselItemProps{BasisSource: basis}
					}, func(id int) {
						s.carouselProjectCard(id, true)
					})
					display.CarouselPrevious(display.CarouselControlProps{Label: tr("Previous project")})
					display.CarouselNext(display.CarouselControlProps{Label: tr("Next project")})
					view := display.CarouselSnapshotReader()
					ui.WatchFunc(view, func(current, _ display.CarouselSnapshot) {
						p.horizontalView = current
						geometry.Set(current)
					}, nil)
				})
			})
			carouselPreviewPosition(geometry.Get)
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
				control.RadioGroup(signalField(&p.attraction), control.RadioGroupProps{Label: tr("Carousel motion"), Horizontal: true, Options: localizedOptions([]control.Option{{Value: "25", Label: "Default motion"}, {Value: "40", Label: "Gentler motion"}, {Value: "0", Label: "Instant motion"}})}).Style(style.Wrap(true))
				control.RadioGroup(signalField(&p.alignment), control.RadioGroupProps{Label: tr("Card alignment"), Horizontal: true, Options: localizedOptions([]control.Option{{Value: "start", Label: "Start alignment"}, {Value: "center", Label: "Centered alignment"}})})
				control.Switch(signalField(&p.free), control.SwitchProps{Label: tr("Free dragging"), Size: control.Small})
				control.Switch(signalField(&p.skip), control.SwitchProps{Label: tr("Skip snap positions"), Size: control.Small})
			})
			ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
				control.Button(tr("Jump to first"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() {
					p.controllers[0].ScrollTo(0, true)
				})
				control.Button(tr("Jump to last"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() {
					horizontal := p.controllers[0]
					horizontal.ScrollTo(len(horizontal.ScrollSnapList())-1, true)
				})
				summary := tr("%d selections · %.0f%% through")
				ui.Text(func() string {
					geometry.Get()
					return fmt.Sprintf(summary, p.selectionEvents, math.Abs(p.controllers[0].ScrollProgress())*100)
				}).Style(style.FontSize(12), style.TextColor(theme.TokensOf().MutedForeground))
			})

			ui.Show(func() bool { return signalField(&p.loop).Get() && !geometry.Get().Loop }, func() {
				ui.Text(tr("This layout needs more projects to loop.")).Style(style.FontSize(12), style.TextColor(theme.TokensOf().MutedForeground))
			})
		}).Key("carousel-explorer").Label(tr("Carousel explorer")).Style(style.NoShrink(true))
		s.revealComponent("carousel", explorer)

		display.Card(func() {
			geometry := ui.NewSignalFunc(display.CarouselSnapshot{}, nil)
			s.cardHeader("Autoplay carousel", "Cards advance every two seconds. Hover or interact to pause, then press Play to resume.")
			outer := ui.Box().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 48)).Ref(&p.autoplayRoot)
			outer.OnHover(func(hovered bool) {
				if hovered != p.autoplayHovered {
					p.autoplayHovered = hovered
					if hovered {
						p.autoplay.Stop()
					} else {
						p.autoplay.Reset()
					}
				}
			})
			outer.Children(func() {
				display.CarouselContainer(signalField(&p.autoplaySelected), display.CarouselContainerProps{Key: "autoplay-projects", Label: tr("Autoplay project carousel"), Count: 5, Height: 160, Controller: autoplayController, Plugins: []display.CarouselPlugin{p.autoplay}, Align: display.CarouselAlignStart}, func() {
					display.CarouselContent(display.CarouselContentProps{}, func() {
						for id := range 5 {
							display.CarouselItem(id, display.CarouselItemProps{Key: id}, func() { s.carouselProjectCard(id, false) })
						}
					})
					display.CarouselPrevious(display.CarouselControlProps{Label: tr("Previous autoplay project")})
					display.CarouselNext(display.CarouselControlProps{Label: tr("Next autoplay project")})
					view := display.CarouselSnapshotReader()
					ui.WatchFunc(view, func(current, _ display.CarouselSnapshot) {
						p.autoplayView = current
						geometry.Set(current)
					}, nil)
				})
			})
			ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
				play, pause := tr("Play autoplay"), tr("Pause autoplay")
				label := func() string {
					geometry.Get()
					if p.autoplay.IsPlaying() {
						return pause
					}
					return play
				}
				control.Button("", control.ButtonProps{Variant: control.Outline, Size: control.Small}).
					Label(label).Children(func() { ui.Text(label).Style(style.SingleLine(true)) }).OnClick(func() {
					if p.autoplay.IsPlaying() {
						p.autoplay.Stop()
					} else {
						p.autoplay.Play()
					}
				})
				control.Button(tr("Restart autoplay timer"), control.ButtonProps{Variant: control.Ghost, Size: control.Small}).OnClick(func() {
					p.autoplay.Reset()
				})
				control.Button(tr("Play with instant transitions"), control.ButtonProps{Variant: control.Ghost, Size: control.Small}).OnClick(func() {
					p.autoplay.Play(true)
				})
			})
			carouselPreviewPosition(geometry.Get)
		}).Key("carousel-autoplay").Label(tr("Autoplay carousel example")).Style(style.NoShrink(true))
		columns(func() {
			display.Card(func() {
				geometry := ui.NewSignalFunc(display.CarouselSnapshot{}, nil)
				s.cardHeader("Vertical carousel", "Use the arrows above and below to browse the collection.")
				spacing := float32(4)
				ui.Box().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(52, 24)).Children(func() {
					display.CarouselContainer(signalField(&p.vertical), display.CarouselContainerProps{
						Key: "vertical-projects", Label: tr("Vertical project carousel"), Count: 5, Height: 270,
						Vertical: true, Align: display.CarouselAlignStart, Controller: vertical,
					}, func() {
						display.CarouselContent(display.CarouselContentProps{Spacing: &spacing}, func() {
							for id := range 5 {
								display.CarouselItem(id, display.CarouselItemProps{Key: id, Basis: display.CarouselFraction(.5)}, func() { s.carouselProjectCard(id, false) })
							}
						})
						display.CarouselPrevious(display.CarouselControlProps{Label: tr("Previous vertical project")})
						display.CarouselNext(display.CarouselControlProps{Label: tr("Next vertical project")})
						view := display.CarouselSnapshotReader()
						ui.WatchFunc(view, func(current, _ display.CarouselSnapshot) {
							p.verticalView = current
							geometry.Set(current)
						}, nil)
					})
				})
				carouselPreviewPosition(geometry.Get)
			}).Key("carousel-vertical").Label(tr("Vertical carousel example")).Style(style.NoShrink(true))
		}, func() {
			display.Card(func() {
				geometry := ui.NewSignalFunc(display.CarouselSnapshot{}, nil)
				s.cardHeader("Right-to-left carousel", "The next card follows the reading direction.")
				ui.Box().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 48)).Direction(ui.RightToLeft).Children(func() {
					options := display.CarouselOptions{Direction: display.CarouselValue(display.CarouselRTL)}
					display.CarouselContainer(signalField(&p.rtl), display.CarouselContainerProps{
						Key: "rtl-projects", Label: tr("RTL project carousel"), Count: 5, Height: 180,
						Align: display.CarouselAlignStart, Controller: rtl, Options: &options,
					}, func() {
						display.CarouselContent(display.CarouselContentProps{}, func() {
							for id := range 5 {
								display.CarouselItem(id, display.CarouselItemProps{Key: id}, func() { s.carouselProjectCard(id, false) })
							}
						})
						display.CarouselPrevious(display.CarouselControlProps{Label: tr("Previous RTL project")})
						display.CarouselNext(display.CarouselControlProps{Label: tr("Next RTL project")})
						view := display.CarouselSnapshotReader()
						ui.WatchFunc(view, func(current, _ display.CarouselSnapshot) {
							p.rtlView = current
							geometry.Set(current)
						}, nil)
					})
				})
				carouselPreviewPosition(geometry.Get)
			}).Key("carousel-rtl").Label(tr("RTL carousel example")).Style(style.NoShrink(true))
		})
	})
}

func (s *State) carouselProjectCard(id int, editable bool) {
	t := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.Padding(16), style.Gap(10), style.Radius(t.RadiusMD()), style.BorderWidth(1), style.BorderColor(t.Border), style.Background(t.Card)).Children(func() {
		ui.Textf("%02d", id+1).Style(style.FontSize(24), style.FontWeight(600))
		ui.Text(carouselProjectNames[id]).Style(style.FontWeight(600), style.SingleLine(true))
		if editable {
			control.Input(signalField(&s.carousels.notes[id]), control.InputProps{Label: tr("Notes for ") + carouselProjectNames[id], Placeholder: tr("Add a note…"), Size: control.Small}).Style(style.MinWidth(0))
			clear := control.Button(tr("Clear note"), control.ButtonProps{
				Label: trf("Clear note for %s", carouselProjectNames[id]), Variant: control.Ghost, Size: control.ExtraSmall,
			})
			display.CarouselSlideAction(clear, func() { signalField(&s.carousels.notes[id]).Set("") })
		}
	})
}

func carouselPreviewPosition(read func() display.CarouselSnapshot) {
	pattern := tr("Position %d of %d · %d projects")
	ui.Text(func() string {
		snapshot := read()
		return fmt.Sprintf(pattern, snapshot.SelectedSnap+1, len(snapshot.Snaps), snapshot.SlideCount)
	}).Style(style.FontSize(12), style.TextColor(theme.TokensOf().MutedForeground))
}
