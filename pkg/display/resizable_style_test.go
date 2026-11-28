package display

import (
	"encoding/json"
	"image/color"
	"os"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestResizableSeparatorStylesMatchFixedCSS(t *testing.T) {
	data, err := os.ReadFile("testdata/shadcn-resizable/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixed map[theme.Style]struct {
		SourceSHA256               string
		Width, Height, RadiusScale float32
	}
	if err := json.Unmarshal(data, &fixed); err != nil {
		t.Fatal(err)
	}
	if len(fixed) != len(theme.Styles()) {
		t.Fatal("separator style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want := fixed[preset]
			tokens := theme.Light()
			tokens.Style, tokens.Radius = preset, 20
			tokens.Background, tokens.Border = ui.RGB(249, 242, 234), ui.RGB(40, 80, 180)
			tokens.Ring, tokens.Primary = ui.RGB(44, 149, 66), ui.RGB(180, 63, 44)
			if len(want.SourceSHA256) != 64 || resizableGripRadius(tokens) != want.RadiusScale*tokens.Radius {
				t.Fatalf("grip radius does not match fixed CSS: %g at radius %g", resizableGripRadius(tokens), tokens.Radius)
			}
			for _, axis := range []string{"horizontal", "vertical"} {
				t.Run(axis, func(t *testing.T) {
					vertical, handle := axis == "vertical", true
					layout := ResizableLayout{"first": 50, "second": 50}
					r := ui.NewTester(func(c *ui.Context) {
						theme.Scope(c, tokens).Fill().Children(func() {
							ResizablePanelGroup(c, &layout, ResizablePanelGroupProps{
								Panels: []ResizablePanelProps{{ID: "first"}, {ID: "second"}}, Vertical: vertical, WithHandle: handle,
							}).Absolute().Left(26).Top(26).Size(241, 193)
						})
					}, 300, 250)
					r.SetScale(2)
					b := panelTestAccess(t, r, ui.RoleSplitter, "Resize first").Bounds
					point := func(cross, along float32) (x, y float32) {
						if vertical {
							cross, along = along, cross
						}
						return b.X + b.W/2 + cross, b.Y + b.H/2 + along
					}
					check := func(cross, along float32, expected ui.Color) {
						t.Helper()
						x, y := point(cross, along)
						pixel := r.Image().RGBAAt(int(x*2), int(y*2))
						if pixel != (color.RGBA{R: expected.R, G: expected.G, B: expected.B, A: expected.A}) {
							t.Fatalf("pixel at cross=%g along=%g = %v, want %v", cross, along, pixel, expected)
						}
					}
					cross, along := want.Width/2, want.Height/2
					check(cross-.25, 0, tokens.Border)
					check(cross+.25, 0, tokens.Background)
					check(.75, along-1.25, tokens.Border)
					check(1.25, along+.25, tokens.Background)
					corner := tokens.Background
					if want.RadiusScale == 0 {
						corner = tokens.Border
					}
					check(cross-.25, along-.25, corner)
					check(.25, 24, tokens.Border)
					check(.75, 24, tokens.Background)
					idle := r.Image()
					r.Move(point(0, 24))
					if !slices.Equal(r.Image().Pix, idle.Pix) {
						t.Fatal("hover restyled the source border")
					}
					r.Key(0, ui.KeyTab)
					if !r.Focused("Resize first") {
						t.Fatal("tab did not focus the native splitter")
					}
					check(.25, 24, tokens.Border)
					check(.75, 24, tokens.Ring)
					check(1.25, 24, tokens.Ring)
					check(1.75, 24, tokens.Background)
					check(.75, 0, tokens.Border)
					handle = false
					r.Frame()
					check(.75, 0, tokens.Ring)
					after := panelTestAccess(t, r, ui.RoleSplitter, "Resize first")
					if after.Bounds != b || !after.Focused || after.Now != 50 {
						t.Fatalf("toggling the handle changed the splitter target or focus: %+v", after)
					}
				})
			}
		})
	}
}

func TestResizableFingerCaptureInScrollingPanelCommitsAndCancels(t *testing.T) {
	layout := ResizableLayout{"a": 50, "b": 50}
	scroll := ui.ScrollState{}
	var commits []ResizableLayout
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		ui.Scroll(c).Fill().TrackScroll(&scroll).Children(func() {
			ResizablePanelGroup(c, &layout, ResizablePanelGroupProps{
				Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b"}}, WithHandle: true,
				OnLayoutCommitted: func(l ResizableLayout) { commits = append(commits, l) },
			}).Width(301).Height(140).Grow(0).Shrink(0)
			ui.Box(c).Height(400)
		})
	}, 320, 250, ui.TesterOptions{Preferences: ui.Preferences{Pointer: ui.PointerCoarse, ReduceMotion: true}})
	if scroll.MaxY <= 0 {
		t.Fatal("the splitter fixture must be inside a vertically scrollable view")
	}
	start := func() (float32, float32) {
		b := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
		return b.X + b.W/2 + 8, b.Y + b.H/2
	}
	x, y := start()
	r.FingerDown(x, y)
	r.FingerMove(x+30, y-36)
	if layout["a"] != 60 || len(commits) != 0 || scroll.Y != 0 {
		t.Fatalf("coarse grip did not capture touch inside the scroll view: layout=%v commits=%v scrollY=%g", layout, commits, scroll.Y)
	}
	r.FingerUp(x+30, y-36)
	if len(commits) != 1 || commits[0]["a"] != 60 {
		t.Fatalf("finger release did not commit exactly once: %v", commits)
	}
	x, y = start()
	r.FingerDown(x, y)
	r.FingerMove(x+30, y-36)
	if layout["a"] != 70 {
		t.Fatalf("second finger drag did not update the live layout: %v", layout)
	}
	r.FingerCancel()
	if layout["a"] != 60 || len(commits) != 1 || scroll.Y != 0 {
		t.Fatalf("touch cancellation did not restore the layout: layout=%v commits=%v scrollY=%g", layout, commits, scroll.Y)
	}
	r.FingerDown(50, 120)
	r.FingerMove(50, 94)
	r.FingerMove(50, 54)
	r.FingerUp(50, 54)
	if scroll.Y <= 0 || layout["a"] != 60 || len(commits) != 1 {
		t.Fatalf("touch outside the splitter did not scroll normally: layout=%v commits=%v scrollY=%g", layout, commits, scroll.Y)
	}
}

func TestResizableDisableCursorPreservesPointerAndKeyboardResize(t *testing.T) {
	for _, axis := range []string{"horizontal", "vertical"} {
		t.Run(axis, func(t *testing.T) {
			layout := ResizableLayout{"a": 50, "b": 50}
			p := ResizablePanelGroupProps{
				Panels:   []ResizablePanelProps{{ID: "a"}, {ID: "b"}},
				Vertical: axis == "vertical",
			}
			r := panelTester(&layout, &p, nil, false)
			bounds := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
			outX, outY := x+20, y
			cursor, key := ui.CursorResizeEW, ui.KeyRight
			if p.Vertical {
				outX, outY = x, y+20
				cursor, key = ui.CursorResizeNS, ui.KeyDown
			}
			r.Move(x, y)
			if got := r.Cursor(); got != cursor {
				t.Fatalf("splitter cursor is %v, want %v", got, cursor)
			}
			p.DisableCursor = true
			r.Frame()
			if got := r.Cursor(); got != ui.CursorDefault {
				t.Fatalf("resize cursor is still active: %v", got)
			}
			r.Press(x, y)
			r.Move(outX, outY)
			r.Release(outX, outY)
			size := layout["a"]
			if size <= 50 || !r.Focused("Resize a") {
				t.Fatalf("drag failed with the cursor disabled: %v", layout)
			}
			r.Key(0, key)
			if layout["a"] != size+2 {
				t.Fatalf("keyboard resize failed with the cursor disabled: %v", layout)
			}
		})
	}
}
