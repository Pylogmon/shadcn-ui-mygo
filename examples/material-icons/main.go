// A native Material Symbols showcase. This example deliberately imports the
// optional all package to demonstrate dynamic lookup as well as direct symbols.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/all"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/rounded"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/sharp"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type state struct {
	dark, filled *ui.Signal[bool]
	style, query *ui.Signal[string]
	status       *ui.Signal[string]
}

func (s *state) view() {
	ui.DynamicOn(s.dark.Get, s.render)
}

func (s *state) render(dark bool) {
	controller := theme.Controller{Preset: "blue", Mode: theme.LightMode}
	if dark {
		controller.Mode = theme.DarkMode
	}
	controller.Apply()
	t := theme.TokensOf()
	ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Background(t.Background)).Children(func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(24), mygostyle.Gap(20)).Children(func() {
			display.Typography("Material Symbols", display.H1)
			ui.Text("Native vectors that follow your theme.").Style(mygostyle.TextColor(t.MutedForeground))
			display.Card(func() {
				display.Typography("Individual symbols", display.H3)
				ui.Row().Style(mygostyle.Gap(20), mygostyle.Wrap(true), mygostyle.Align(mygostyle.Center)).Children(func() {
					material.Icon(outlined.Home(), material.Props{Size: 24, Label: "Outlined home"})
					material.Icon(rounded.Favorite(material.Filled), material.Props{Size: 32, Label: "Filled rounded favorite"}).Style(mygostyle.TextColor(t.Destructive))
					material.Icon(sharp.Settings(), material.Props{Size: 24, Label: "Sharp settings"})
					material.Icon(outlined.ExpandMore(), material.Props{Size: 16, Label: "Expand"})
					control.Button("Save", control.ButtonProps{Icon: outlined.Save()}).OnClick(func() { s.status.Set("Saved") })
				})
			})
			display.Card(func() {
				display.Typography("Explore the catalog", display.H3)
				ui.Row().Style(mygostyle.Gap(16), mygostyle.Wrap(true), mygostyle.Align(mygostyle.Center)).Children(func() {
					control.NativeSelect(s.style, control.SelectProps{Label: "Symbol style", Options: []control.Option{
						{Value: "outlined", Label: "Outlined"}, {Value: "rounded", Label: "Rounded"}, {Value: "sharp", Label: "Sharp"},
					}}).Style(mygostyle.Width(160))
					control.Switch(s.filled, control.SwitchProps{Label: "Filled"})
					control.Switch(s.dark, control.SwitchProps{Label: "Dark appearance"})
				})
				control.Input(s.query, control.InputProps{Label: "Search symbols", Placeholder: "Search names, e.g. home, menu, arrow…"})
				matches := ui.NewMemoFunc(func() []string {
					var filtered []string
					query := strings.ToLower(strings.TrimSpace(s.query.Get()))
					for _, name := range all.Names() {
						if strings.Contains(name, query) {
							filtered = append(filtered, name)
						}
					}
					return filtered
				}, slices.Equal)
				ui.Text(func() string {
					return fmt.Sprintf("%d matches · %d symbols", len(matches.Get()), len(all.Names()))
				}).Style(mygostyle.FontSize(12), mygostyle.TextColor(t.MutedForeground))
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(8)).Children(func() {
					ui.For(func() []string {
						names := matches.Get()
						return names[:min(48, len(names))]
					}, func(name string) string { return name }, func(name string) {
						ui.Column().Key(name).Style(mygostyle.Width(104), mygostyle.MinHeight(76), mygostyle.Padding(8), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center), mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border), mygostyle.Radius(t.RadiusMD())).Children(func() {
							ui.DynamicOn(s.variant, func(variant material.Variant) {
								svg, err := all.Lookup(name, variant)
								if err != nil {
									panic(err)
								}
								material.Icon(svg, material.Props{Size: 24, Label: name})
							})
							ui.Text(name).Style(mygostyle.FontSize(10), mygostyle.MaxWidth(88), mygostyle.SingleLine(true))
						})
					})
				})
				ui.Show(func() bool { return len(matches.Get()) == 0 }, func() {
					ui.Text("No symbols found.").Role(ui.RoleStatus).Style(mygostyle.TextColor(t.MutedForeground))
				})

			})
			ui.Show(func() bool { return s.status.Get() != "" }, func() { ui.Text(s.status).Role(ui.RoleStatus) })
		})
	})
}

func (s *state) variant() material.Variant {
	variant := material.Variant{}
	switch s.style.Get() {
	case "rounded":
		variant.Style = material.Rounded
	case "sharp":
		variant.Style = material.Sharp
	}
	if s.filled.Get() {
		variant.Fill = material.Filled
	}
	return variant
}

func main() {
	snapshot := flag.String("snapshot", "", "render a PNG instead of opening a window")
	dark := flag.Bool("dark", false, "use the dark theme")
	flag.Parse()
	s := &state{dark: ui.NewSignal(*dark), filled: ui.NewSignal(false), style: ui.NewSignal("outlined"), query: ui.NewSignal("home"), status: ui.NewSignal("")}
	if *snapshot != "" {
		im := ui.Render(func() { c := ui.Current(); c.DisableAnimations(); s.view() }, 900, 760, 1)
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, im); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		return
	}
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{Title: "Material Symbols", Width: 900, Height: 760, Content: ui.View(s.view)})
		w.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
