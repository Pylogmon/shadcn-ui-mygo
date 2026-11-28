//go:build !js

package main

import (
	_ "embed"
	"image/png"
	"io"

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
	accent := ui.Hex("#67d7ef")
	view := func(c *ui.Context) {
		appearance.Apply(c)
		t := theme.TokensOf(c)
		ui.Box(c).Fill().Clip().RadialGradient(ui.RadialGradient{
			Center: ui.Point{X: .83, Y: .61}, Radius: 590,
			Stops: []ui.GradientStop{
				{Color: ui.Hex("#193b43"), At: 0},
				{Color: ui.Hex("#152429"), At: .48},
				{Color: ui.Hex("#0b0f12"), At: 1},
			},
		}).Children(func() {
			ui.Box(c).Absolute().Left(404).Top(0).Right(0).Bottom(0).Draw(func(p *ui.Painter, bounds ui.Rect) {
				mist := accent.Alpha(.18)
				for y := bounds.Y + 16; y < bounds.Y+bounds.H; y += 18 {
					for x := bounds.X + 16; x < bounds.X+bounds.W; x += 18 {
						p.Fill(ui.Rect{X: x, Y: y, W: 1.25, H: 1.25}, mist, .6)
					}
				}
			})
			ui.Column(c).Absolute().Left(54).Top(79).Width(336).Gap(18).Children(func() {
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Image(c, mark).Size(40, 40).Shrink(0)
					ui.Text(c, "shadcn/ui for MyGo").FontSize(15).FontWeight(600).TextColor(t.Foreground)
				})
				ui.Column(c).Gap(0).Children(func() {
					ui.Text(c, "Native UI").FontSize(68).FontWeight(700).LetterSpacing(-4).LineHeight(1.02).TextColor(t.Foreground)
					ui.Text(c, "for Go").FontSize(68).FontWeight(700).LetterSpacing(-4).LineHeight(1.02).TextColor(accent)
				})
				ui.Text(c, "Components, themes, and desktop overlays.").FontSize(16).Wrap().TextColor(t.MutedForeground)
				display.CodeBlock(c, display.CodeBlockProps{
					Title: "main.go", Language: "go", HideCopy: true, FitContent: true,
					Code: "theme.Apply(c)\ncontrol.Button(c, \"Deploy\",\n    control.ButtonProps{})",
				}).FillWidth()
			})
			bannerWorkspace(c, accent)
			bannerUpload(c)
		})
	}
	return writeFile(name, func(w io.Writer) error { return png.Encode(w, ui.Render(view, 1160, 560, 1.5)) })
}

func bannerWorkspace(c *ui.Context, accent ui.Color) {
	t := theme.TokensOf(c)
	ui.Column(c).Absolute().Left(430).Top(58).Size(677, 442).Radius(17).Clip().
		Background(t.Background).Border(1, ui.Hex("#48565e")).Shadow(0, 22, 60, 0, ui.RGBA(0, 0, 0, .55)).Children(func() {
		ui.Row(c).FillWidth().Height(40).Shrink(0).PaddingX(13).Gap(10).AlignItems(ui.Center).
			Background(t.Card).BorderColor(t.Border).BorderWidth(0, 0, 1, 0).Children(func() {
			ui.Row(c).Gap(5).Children(func() {
				for _, color := range []ui.Color{ui.Hex("#e67c79"), ui.Hex("#dcb16a"), ui.Hex("#78ba9b")} {
					ui.Box(c.Key(color)).Size(7, 7).Radius(4).Background(color)
				}
			})
			ui.Text(c, "Release Studio").FontSize(12).FontWeight(550).TextColor(t.MutedForeground)
		})
		ui.Row(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
			active := "overview"
			navigation.Sidebar(c, &active, navigation.SidebarProps{Width: 144, Items: []navigation.NavItem{
				{Key: "overview", Label: "Overview", Group: "Workspace", Icon: outlined.Dashboard()},
				{Key: "runs", Label: "Build runs", Icon: outlined.History()},
				{Key: "artifacts", Label: "Artifacts", Icon: outlined.Inventory2()},
				{Key: "settings", Label: "Settings", Icon: outlined.Settings()},
			}}, nil).FillHeight().Shrink(0).BorderWidth(0, 1, 0, 0)
			ui.Column(c).Grow(1).MinWidth(0).Padding(18).Gap(13).Children(func() {
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
						ui.Text(c, "Build overview").FontSize(24).FontWeight(650).TextColor(t.Foreground)
						ui.Text(c, "Desktop release pipeline").FontSize(13).TextColor(t.MutedForeground)
					})
					control.Button(c, "New build", control.ButtonProps{Color: &accent, Size: control.Small})
				})
				display.CardWith(c, display.CardProps{Size: display.CardSmall, Spacing: 14}, display.CardSlots{
					Title: "Build activity",
					Action: func(c *ui.Context) {
						display.Badge(c, "Last 7 days", display.BadgeOutline)
					},
					Content: func(c *ui.Context) { bannerBuildChart(c, accent) },
				}).FillWidth()
				ui.Row(c).Gap(12).Children(func() {
					bannerMetric(c.Key("total"), "Builds", "128")
					bannerMetric(c.Key("success"), "Success rate", "98.4%")
				})
			})
		})
	})
}

func bannerBuildChart(c *ui.Context, accent ui.Color) {
	display.Chart(c, display.ChartProps{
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

func bannerMetric(c *ui.Context, label, value string) {
	t := theme.TokensOf(c)
	ui.Column(c).Width(111).Padding(10, 12).Gap(2).
		Background(t.Card).Radius(t.Radius).Border(1, t.Border).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(t.MutedForeground)
		ui.Text(c, value).FontSize(22).FontWeight(600).TextColor(t.Foreground)
	})
}

func bannerUpload(c *ui.Context) {
	light := theme.Light()
	light.Primary = ui.Hex("#16788d")
	light.PrimaryForeground = ui.Hex("#ffffff")
	theme.Scope(c, light).Absolute().Right(27).Bottom(31).Width(253).
		Radius(14).Shadow(0, 12, 34, 0, ui.RGBA(0, 0, 0, .45)).Children(func() {
		display.CardWith(c, display.CardProps{Size: display.CardSmall}, display.CardSlots{
			Title: "Exporting artifacts", Description: "Desktop preview · macOS arm64",
			Action: func(c *ui.Context) { ui.Icon(c, outlined.Package2()).Size(18, 18).TextColor(light.Primary) },
			Content: func(c *ui.Context) {
				ui.Row(c).FillWidth().Gap(9).AlignItems(ui.Center).Children(func() {
					display.Progress(c, .78, display.ProgressProps{Label: "Export progress"}).Grow(1).MinWidth(0)
					ui.Text(c, "78%").FontWeight(600).FontSize(12).TextColor(light.MutedForeground)
				})
			},
		}).FillWidth()
	})
}
