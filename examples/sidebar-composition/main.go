// Sidebar content and dimensions belong to the application; the library owns
// native actions, readable colors, state feedback and accessibility.
package main

import (
	"flag"
	"image/png"
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

var icon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="currentColor"><path d="M2 2h12v12H2z"/></svg>`))

type state struct {
	tokens   *theme.Tokens
	selected *ui.Signal[string]
}

func (s *state) view() {
	c := ui.Current()
	t := s.tokens
	c.SetTheme(t.Theme())
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24), style.Gap(20), style.Background(t.Sidebar), style.TextColor(t.SidebarForeground)).Role(ui.RoleNavigation).Label("MangGo settings").Children(func() {
		theme.WithSurface(t.Sidebar, func() {
			ui.Text("MangGo · Amber").Style(style.FontSize(20), style.FontWeight(600))
			ui.Text("Navigation / 14 DIP").Style(style.TextColor(t.MutedForeground))
			for _, label := range []string{"General", "Translation", "Advanced"} {
				active := func() bool { return s.selected.Get() == label }
				p := navigation.SidebarMenuButtonProps{Label: label, IsActive: active, FontSize: 14}
				navigation.SidebarMenuButton(p, func() {
					// MangGo-specific fixed icon column and centered remaining label region.
					ui.Box().Style(style.Width(28), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() { ui.Icon(icon).Style(style.Width(16), style.Height(16)).AccessHidden(true) })
					ui.Text(label).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.TextAlign(style.Center), style.SingleLine(true))
				}).Key(label).Role(ui.RoleLink).Style(style.Width(style.Fill), style.Height(36), style.Padding(0, 10), style.BorderWidth(1), style.BorderColor(style.Transparent), style.Gap(0), style.FontWeight(400), style.When(active, style.TextColor(t.Primary))).OnClick(func() { s.selected.Set(label) })
			}
			display.Separator(false)
			// Pro remains colored at rest and in interactive states. All visual
			// children inherit one state foreground, including the inert badge.
			navigation.SidebarMenuButton(navigation.SidebarMenuButtonProps{Label: "Pro footer", Color: &t.Primary}, func() {
				display.BadgeWith("Pro", display.BadgeProps{Variant: display.BadgeOutline, InheritForeground: true})
				ui.Text("Professional Version").Style(style.SingleLine(true))
			}).Style(style.Width(style.Fill), style.Height(36), style.Padding(0, 10), style.BorderWidth(1), style.BorderColor(style.Transparent), style.Gap(6), style.FontWeight(500), style.Justify(style.Center))
			// Free follows neutral status semantics: muted at rest, Foreground when
			// hovered, pressed or focused. The badge shares exactly the same color.
			navigation.SidebarMenuButton(navigation.SidebarMenuButtonProps{Label: "Free footer", Muted: true}, func() {
				display.BadgeWith("Free", display.BadgeProps{Variant: display.BadgeOutline, InheritForeground: true})
				ui.Text("Free Version").Style(style.SingleLine(true))
			}).Style(style.Width(style.Fill), style.Height(36), style.Padding(0, 10), style.BorderWidth(1), style.BorderColor(style.Transparent), style.Gap(6), style.FontWeight(500), style.Justify(style.Center))
			ui.Text("Soft / Ghost / Outline / Link").Style(style.FontSize(12), style.TextColor(t.MutedForeground))
			ui.Row().Style(style.Gap(8)).Children(func() {
				for _, variant := range []control.Variant{control.Soft, control.Ghost, control.Outline, control.Link} {
					control.Button("Aa", control.ButtonProps{Variant: variant, Color: &t.Primary, Size: control.ExtraSmall})
				}
			})
		})
	})
}

func main() {
	snapshot := flag.String("snapshot", "", "write a PNG instead of opening a window")
	dark := flag.Bool("dark", false, "use the dark preset")
	interaction := flag.String("state", "idle", "idle, hover, pressed, focus, pro-hover, free-hover or free-focus")
	flag.Parse()
	s := &state{tokens: theme.Preset("amber", *dark), selected: ui.NewSignal("Translation")}
	if *snapshot != "" {
		r := ui.NewTesterWith(s.view, 400, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		name := "Translation"
		if *interaction == "pro-hover" {
			name = "Pro footer"
		}
		if *interaction == "free-hover" || *interaction == "free-focus" {
			name = "Free footer"
		}
		b, ok := r.Find(name)
		if !ok {
			log.Fatal("missing snapshot target")
		}
		x, y := b.X+b.W/2, b.Y+b.H/2
		switch *interaction {
		case "idle":
		case "hover", "pro-hover", "free-hover":
			r.MoveTo(ui.Point{X: x, Y: y})
		case "pressed":
			r.Press(ui.Point{X: x, Y: y}, 0)
		case "focus", "free-focus":
			for i := 0; i < 6 && !r.Focused(name); i++ {
				r.Key(0, ui.KeyTab)
			}
		default:
			log.Fatalf("unknown state %q", *interaction)
		}
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		if err = png.Encode(f, r.Image()); err != nil {
			log.Fatal(err)
		}
		if err = f.Close(); err != nil {
			log.Fatal(err)
		}
		return
	}
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "Readable sidebar composition", Width: 400, Height: 480, Hidden: true, Content: ui.View(s.view)})
		window.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
