package overlay

import (
	"testing"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestBindModalBoundsClipsBackdropAndBlur(t *testing.T) {
	const inset = 24
	const radius = float32(14)
	width, height := 480+2*inset, 360+2*inset

	for _, kind := range []string{"dialog", "alert-dialog", "sheet", "drawer"} {
		t.Run(kind, func(t *testing.T) {
			expanded := ui.NewSignal(false)
			open := ui.NewSignal(false)

			tt := ui.NewTesterWith(func() {
				theme.Apply()
				c := ui.Current()
				c.Root().Style(mygostyle.Background(mygostyle.Transparent))
				BindModalBounds(func() ModalBounds {
					if expanded.Get() {
						return ModalBounds{}
					}
					return ModalBounds{Top: inset, Right: inset, Bottom: inset, Left: inset, Radius: radius}
				})
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Padding(func() float32 {
					if expanded.Get() {
						return 0
					}
					return inset
				})).Children(func() {
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
						mygostyle.Background(mygostyle.RGB(240, 240, 240)),
						mygostyle.Radius(func() float32 {
							if expanded.Get() {
								return 0
							}
							return radius
						}), mygostyle.Overflow(mygostyle.Clip))
				})
				switch kind {
				case "dialog":
					Dialog(open, DialogProps{Title: "Bounded dialog", HideClose: true}, func() { ui.Text("Body") })
				case "alert-dialog":
					AlertDialog(open, AlertDialogProps{Title: "Bounded alert", Description: "Confirm"})
				case "sheet":
					Sheet(open, SheetProps{Title: "Bounded sheet", Side: Right, Size: 220, HideClose: true}, func() { ui.Text("Body") })
				case "drawer":
					Drawer(open, DrawerProps{Title: "Bounded drawer", Side: Bottom, Size: 180}, func() { ui.Text("Body") })
				}
			}, float32(width), float32(height), ui.TesterOptions{ReduceMotion: true})

			tt.Frame()
			baseline := tt.Image()

			open.Set(true)
			tt.Frame()
			pixels := tt.Image()

			// Outer margins outside the visible surface must stay completely transparent.
			for _, p := range [][2]int{
				{0, 0}, {width - 1, 0}, {0, height - 1}, {width - 1, height - 1},
				{inset / 2, height / 2}, {width - 1 - inset/2, height / 2},
				{width / 2, inset / 2}, {width / 2, height - 1 - inset/2},
			} {
				if got := pixels.RGBAAt(p[0], p[1]); got.A != 0 {
					t.Fatalf("margin pixel %v leaked backdrop: %v", p, got)
				}
			}

			// Rounded corners of the visible surface must clip both tint and blur.
			for _, p := range [][2]int{
				{inset, inset},
				{width - 1 - inset, inset},
				{inset, height - 1 - inset},
				{width - 1 - inset, height - 1 - inset},
			} {
				if got, want := pixels.RGBAAt(p[0], p[1]), baseline.RGBAAt(p[0], p[1]); got != want {
					t.Fatalf("rounded corner %v leaked backdrop: got %v, want %v", p, got, want)
				}
			}

			// Interior outside the panel should be dimmed.
			before := baseline.RGBAAt(inset+20, inset+20)
			after := pixels.RGBAAt(inset+20, inset+20)
			if after.A != 255 || after.R >= before.R {
				t.Fatalf("expected dimmed interior backdrop, before=%v after=%v", before, after)
			}

			// Expanding to zero bounds fills the whole native window.
			expanded.Set(true)
			tt.Frame()
			if corner := tt.Image().RGBAAt(0, 0); corner.A != 255 {
				t.Fatalf("expanded corner did not fill frame: %v", corner)
			}

			// Restoring returns transparent margins.
			expanded.Set(false)
			tt.Frame()
			if corner := tt.Image().RGBAAt(0, 0); corner.A != 0 {
				t.Fatalf("restored corner leaked backdrop: %v", corner)
			}
		})
	}
}

func TestBindModalBoundsConstrainsDialogHeightAndClears(t *testing.T) {
	const inset = 40
	const height = 400
	var read ModalBounds
	open := ui.NewSignal(true)
	tt := ui.NewTesterWith(func() {
		theme.Apply()
		BindModalBounds(func() ModalBounds {
			return ModalBounds{Top: inset, Right: inset, Bottom: inset, Left: inset, Radius: 12}
		})
		read = ModalBoundsOf()
		Dialog(open, DialogProps{Title: "Tall dialog", Width: 320, Height: 600, HideClose: true}, func() {
			ui.Text("Body")
		})
	}, 600, height, ui.TesterOptions{ReduceMotion: true})

	if read != (ModalBounds{Top: inset, Right: inset, Bottom: inset, Left: inset, Radius: 12}) {
		t.Fatalf("ModalBoundsOf() = %+v", read)
	}
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Tall dialog")
	if !ok {
		t.Fatal("missing dialog")
	}
	wantMax := float32(height - 2*inset - 32)
	if panel.Bounds.H > wantMax+1 {
		t.Fatalf("dialog height %.1f exceeded bounded viewport limit %.1f", panel.Bounds.H, wantMax)
	}
	if panel.Bounds.Y < inset || panel.Bounds.Y+panel.Bounds.H > height-inset {
		t.Fatalf("dialog panel %+v overflowed modal bounds", panel.Bounds)
	}

	// Clearing the binding restores zero bounds.
	var cleared ModalBounds
	tt2 := ui.NewTester(func() {
		BindModalBounds(func() ModalBounds { return ModalBounds{Top: 10, Radius: 8} })
		BindModalBounds(nil)
		cleared = ModalBoundsOf()
	}, 300, 200)
	tt2.Frame()
	if cleared != (ModalBounds{}) {
		t.Fatalf("cleared ModalBoundsOf() = %+v, want zero", cleared)
	}
}
