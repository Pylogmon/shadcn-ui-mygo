package desktop

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestHostedPopoverDeclaresItsActualTextSurface(t *testing.T) {
	icon := ui.MustParseSVG([]byte(`<svg viewBox="0 0 12 12" fill="currentColor"><path d="M0 0h12v12H0z"/></svg>`))
	for _, dark := range []bool{false, true} {
		tokens := theme.Preset("amber", dark)
		tokens.Popover = s.RGB(245, 230, 200)
		if !dark {
			tokens.Popover = s.RGB(40, 50, 65)
		}
		backend := &fakeBackend{}
		host := NewHostWithBackend(backend)
		open := ui.NewSignal(true)
		ui.NewTesterWith(func() {
			c := ui.Current()
			c.SetTheme(tokens.Theme())
			anchor := control.Button("Open", control.ButtonProps{})
			if err := Popover(host, "readable", anchor, open, PopoverProps{}, func() {
				if theme.SurfaceOf() != tokens.Popover {
					t.Errorf("hosted text surface=%v want %v", theme.SurfaceOf(), tokens.Popover)
				}
				control.Button("", control.ButtonProps{Variant: control.Soft, Size: control.Icon, Icon: icon, Label: "Colored"})
			}); err != nil {
				t.Fatal(err)
			}
		}, 400, 200, ui.TesterOptions{ReduceMotion: true})
		if len(backend.surfaces) != 1 {
			t.Fatal("hosted popover did not open")
		}
		r := ui.NewTesterWith(backend.surfaces[0].view, 288, 200, ui.TesterOptions{ReduceMotion: true})
		b, ok := r.Find("Colored")
		if !ok {
			t.Fatal("missing hosted colored action")
		}
		for _, hover := range []bool{false, true} {
			if hover {
				r.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			}
			img := r.Image()
			fg, bg := img.RGBAAt(int(b.X+b.W/2), int(b.Y+b.H/2)), img.RGBAAt(int(b.X+b.W/2), int(b.Y+3))
			if theme.Contrast(s.RGB(fg.R, fg.G, fg.B), s.RGB(bg.R, bg.G, bg.B)) < 4.5 {
				t.Fatalf("hosted foreground=%v background=%v", fg, bg)
			}
		}
		host.CloseAll()
	}
}
