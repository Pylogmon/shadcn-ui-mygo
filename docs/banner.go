//go:build !js

package main

import (
	_ "embed"
	"image/png"
	"io"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/fonts"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

//go:embed static/mark.svg
var bannerMark []byte

func renderBanner(name string) error {
	mark, err := ui.ParseSVG(bannerMark)
	if err != nil {
		return err
	}
	font := fonts.Geist()
	if err := font.Register(); err != nil {
		return err
	}
	appearance := theme.Controller{
		Mode: theme.DarkMode, Radius: 12,
		Fonts: &theme.FontRoles{Body: font.Family()},
	}
	accent := s.Hex("#67d7ef")
	view := func() {
		appearance.Apply()
		t := theme.TokensOf()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip), ui.GradientFill(ui.RadialGradient{
			Center: ui.Point{X: .83, Y: .61}, Radius: 590,
			Stops: []ui.GradientStop{
				{Color: s.Hex("#193b43"), At: 0},
				{Color: s.Hex("#152429"), At: .48},
				{Color: s.Hex("#0b0f12"), At: 1},
			},
		})).Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(404), s.Top(0), s.Right(0), s.Bottom(0)).Draw(func(p *ui.Painter, bounds ui.Rect) {
				mist := accent.Alpha(.18)
				for y := bounds.Y + 16; y < bounds.Y+bounds.H; y += 18 {
					for x := bounds.X + 16; x < bounds.X+bounds.W; x += 18 {
						p.Fill(ui.Rect{X: x, Y: y, W: 1.25, H: 1.25}, mist, .6)
					}
				}
			})
			ui.Column().Style(s.Position(s.Absolute), s.Left(54), s.Top(79), s.Width(336), s.Gap(18)).Children(func() {
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Image(mark).Style(s.Width(40), s.Height(40), s.NoShrink(true))
					ui.Text("shadcn/ui for MyGo").Style(s.FontSize(15), s.FontWeight(600), s.TextColor(t.Foreground))
				})
				ui.Column().Style(s.Gap(0)).Children(func() {
					ui.Text("Native UI").Style(s.FontSize(68), s.FontWeight(700), s.LetterSpacing(-4), s.LineHeight(1.02), s.TextColor(t.Foreground))
					ui.Text("for Go").Style(s.FontSize(68), s.FontWeight(700), s.LetterSpacing(-4), s.LineHeight(1.02), s.TextColor(accent))
				})
				ui.Text("Components, themes, and desktop overlays.").Style(s.FontSize(16), s.TextColor(t.MutedForeground))
				display.CodeBlock(display.CodeBlockProps{
					Title: "main.go", Language: "go", HideCopy: true, FitContent: true,
					Code: "theme.Apply()\ncontrol.Button(\"Deploy\",\n    control.ButtonProps{})",
				}).Style(s.Width(s.Fill))
			})
			bannerWorkspace(accent)
			bannerUpload()
		})
	}
	return writeFile(name, func(w io.Writer) error { return png.Encode(w, ui.Render(view, 1160, 560, 1.5)) })
}

func bannerWorkspace(accent s.Color) {
	t := theme.TokensOf()
	ui.Column().Style(s.Position(s.Absolute), s.Left(430), s.Top(58), s.Width(677), s.Height(442), s.Radius(17), s.Overflow(s.Clip), s.Background(t.Background), s.BorderWidth(1), s.BorderColor(s.Hex("#48565e")), s.Shadow(s.BoxShadow{X: 0, Y: 22, Blur: 60, Spread: 0, Color: s.RGBA(0, 0, 0, .55)})).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(40), s.NoShrink(true), s.Padding(0, 13, 0, 13), s.Gap(10), s.Align(s.Center), s.Background(t.Card), s.BorderColor(t.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Row().Style(s.Gap(5)).Children(func() {
				for _, color := range []s.Color{s.Hex("#e67c79"), s.Hex("#dcb16a"), s.Hex("#78ba9b")} {
					ui.Box().Key(color).Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(color))
				}
			})
			ui.Text("Release Studio").Style(s.FontSize(12), s.FontWeight(550), s.TextColor(t.MutedForeground))
		})
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			active := ui.NewSignal("overview")
			navigation.Sidebar(active, navigation.SidebarProps{Width: 144, Items: []navigation.NavItem{
				{Key: "overview", Label: "Overview", Group: "Workspace", Icon: outlined.Dashboard()},
				{Key: "runs", Label: "Build runs", Icon: outlined.History()},
				{Key: "artifacts", Label: "Artifacts", Icon: outlined.Inventory2()},
				{Key: "settings", Label: "Settings", Icon: outlined.Settings()},
			}}, nil).Style(s.Height(s.Fill), s.NoShrink(true), s.BorderWidth(0, 1, 0, 0))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(18), s.Gap(13)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
						ui.Text("Build overview").Style(s.FontSize(24), s.FontWeight(650), s.TextColor(t.Foreground))
						ui.Text("Desktop release pipeline").Style(s.FontSize(13), s.TextColor(t.MutedForeground))
					})
					control.Button("New build", control.ButtonProps{Color: &accent, Size: control.Small})
				})
				display.CardWith(display.CardProps{Size: display.CardSmall, Spacing: 14}, display.CardSlots{
					Title: "Build activity",
					Action: func() {
						display.Badge("Last 7 days", display.BadgeOutline)
					},
					Content: func() { bannerBuildChart(accent) },
				}).Style(s.Width(s.Fill))
				ui.Row().Style(s.Gap(12)).Children(func() {
					bannerMetric("Builds", "128")
					bannerMetric("Success rate", "98.4%")
				})
			})
		})
	})
}

func bannerBuildChart(accent s.Color) {
	display.Chart(display.ChartProps{
		Kind: display.AreaChart, Label: "Builds", Height: 148,
		Labels: []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
		Series: []display.ChartSeries{{
			Name: "Builds", Color: accent, Values: []float64{10, 14, 12, 21, 16, 24, 31},
			Style: display.ChartSeriesStyle{Gradient: &ui.LinearGradient{
				From: accent.Alpha(.5), To: accent.Alpha(.02), Angle: 180,
			}},
		}},
		Cartesian: display.ChartCartesianProps{
			HideValueAxis: true, PointScale: true,
			Margin: &display.ChartInsets{Left: 8, Right: 8},
		},
		Animation: display.ChartAnimationProps{Disabled: true}, HideTooltip: true,
	})
}

func bannerMetric(label, value string) {
	t := theme.TokensOf()
	ui.Column().Style(s.Width(111), s.Padding(10, 12), s.Gap(2), s.Background(t.Card), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(t.Border)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.TextColor(t.MutedForeground))
		ui.Text(value).Style(s.FontSize(22), s.FontWeight(600), s.TextColor(t.Foreground))
	})
}

func bannerUpload() {
	light := theme.Light()
	light.Primary = s.Hex("#16788d")
	light.PrimaryForeground = s.Hex("#ffffff")
	theme.Scope(light).Style(s.Position(s.Absolute), s.Right(27), s.Bottom(31), s.Width(253), s.Radius(14), s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 34, Spread: 0, Color: s.RGBA(0, 0, 0, .45)})).Children(func() {
		display.CardWith(display.CardProps{Size: display.CardSmall}, display.CardSlots{
			Title: "Exporting artifacts", Description: "Desktop preview · macOS arm64",
			Action: func() {
				ui.Icon(outlined.Package2()).Style(s.Width(18), s.Height(18), s.TextColor(light.Primary))
			},
			Content: func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(9), s.Align(s.Center)).Children(func() {
					display.Progress(.78, display.ProgressProps{Label: "Export progress"}).Style(s.Grow(1), s.MinWidth(0))
					ui.Text("78%").Style(s.FontWeight(600), s.FontSize(12), s.TextColor(light.MutedForeground))
				})
			},
		}).Style(s.Width(s.Fill))
	})
}
