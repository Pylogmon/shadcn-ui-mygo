package display

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestResizableNativeLengthsFollowMeasuredRoom(t *testing.T) {
	var layout *ui.Signal[ResizableLayout] = testSignalValue(*new(ResizableLayout))
	var sizes []ResizablePanelResize
	var commits int
	draft := ui.NewSignal("draft")
	var group ResizablePanelGroupParts
	r := ui.NewTester(func() {
		theme.Apply()
		group = ResizablePanelGroupWith(layout, ResizablePanelGroupProps{
			Panels: []ResizablePanelProps{
				{ID: "a", Sizes: ResizablePanelSizes{Default: "160px", Min: "80dip", Max: "250dip"},
					OnResize: func(event ResizablePanelResize) { sizes = append(sizes, event) },
					Content: func() {
						ui.TextInput(draft).Label("Draft")
					}},
				{ID: "b"}, {ID: "c"},
			},
			OnLayoutCommitted: func(ResizableLayout) { commits++ },
		})
	}, 402, 240)
	r.Frame()
	assertWidth := func(id string, want float32) {
		t.Helper()
		got := panelTestAccess(t, r, ui.RoleGroup, id).Bounds.W
		if math.Abs(float64(got-want)) > .1 {
			t.Fatalf("pane %q is %g DIPs, want %g", id, got, want)
		}
	}
	assertWidth("a", 160)
	assertWidth("b", 120)
	if len(sizes) != 1 || sizes[0].Size.DIPs != 160 || sizes[0].Previous != nil || commits != 0 {
		t.Fatalf("initial measurements=%+v, commits=%d", sizes, commits)
	}
	if err := r.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	r.Resize(802, 240)
	r.Frame()
	assertWidth("a", 250)
	if len(sizes) != 2 || sizes[1].Size.DIPs != 250 || sizes[1].Previous == nil || sizes[1].Previous.DIPs != 160 ||
		!r.Focused("Draft") || commits != 0 {
		t.Fatalf("resize lost focus or reported provisional geometry: sizes=%+v commits=%d", sizes, commits)
	}
	if group.ResizeLength("a", "20pt") || !group.ResizeLength("a", "20vw") {
		t.Fatal("native length request did not validate units")
	}
	r.Frame()
	assertWidth("a", 160.4)
	h := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
	r.ClickAt(ui.Point{X: h.X + h.W/2, Y: h.Y + h.H/2})
	r.Key(0, ui.KeyHome)
	assertWidth("a", 80)
	h = panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
	point := h.Center()
	r.PressButton(point, 0, 2)
	r.ReleaseButton(point, 0)
	assertWidth("a", 160)
	if commits != 3 || r.FrameRequested() {
		t.Fatalf("commits=%d, frame pending=%t", commits, r.FrameRequested())
	}
}

func TestResizableVerticalFontAndWindowLengthsPreserveCollapsedSize(t *testing.T) {
	var layout *ui.Signal[ResizableLayout] = testSignalValue(*new(ResizableLayout))
	tokens := theme.Light()
	tokens.FontSize = 20
	r := ui.NewTester(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ResizablePanelGroup(layout, ResizablePanelGroupProps{
				Vertical: true,
				Panels: []ResizablePanelProps{
					{ID: "a", Collapsible: true, Sizes: ResizablePanelSizes{Default: "4em", Min: "4rem", Max: "50vh", Collapsed: "40px"}},
					{ID: "b"},
				},
			})
		})
	}, 600, 401)
	if got := layout.Get()["a"]; math.Abs(got-20) > 1e-7 {
		t.Fatalf("scoped em default gave %g%%, want 20%%", got)
	}
	r.Key(0, ui.KeyTab)
	if splitter := panelTestAccess(t, r, ui.RoleSplitter, "Resize a"); math.Abs(splitter.Max-50.125) > 1e-6 {
		t.Fatalf("window-relative limit is %+v", splitter)
	}
	r.Key(0, ui.KeyEnter)
	if got := layout.Get()["a"]; math.Abs(got-10) > 1e-7 {
		t.Fatalf("initial collapse gave %g%%, want 10%%", got)
	}
	r.Resize(600, 1001)
	if got := layout.Get()["a"]; math.Abs(got-4) > 1e-7 || !r.Focused("Resize a") {
		t.Fatalf("window resize changed collapsed size or focus: layout=%v", layout.Get())
	}
	r.Key(0, ui.KeyEnter)
	if got := layout.Get()["a"]; math.Abs(got-20) > 1e-7 {
		t.Fatalf("collapse lost the preceding expanded share: %v", layout.Get())
	}
}

func TestResizableNativeLengthsWaitForClippedGroupWidth(t *testing.T) {
	var layout *ui.Signal[ResizableLayout] = testSignalValue(*new(ResizableLayout))
	var events []ResizablePanelResize
	width := ui.NewSignal(float32(1))
	r := ui.NewTester(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Height(500), s.NoShrink(true))
			ResizablePanelGroup(layout, ResizablePanelGroupProps{
				Panels: []ResizablePanelProps{
					{ID: "a", Sizes: ResizablePanelSizes{Default: "90dip"},
						OnResize: func(event ResizablePanelResize) { events = append(events, event) }},
					{ID: "b"},
				},
			}).Style(s.Width(width.Get), s.Height(120), s.Grow(0), s.NoShrink(true))
		})
	}, 360, 240)
	if layout.Get() != nil || len(events) != 0 || r.FrameRequested() {
		t.Fatalf("unmeasured group wrote a provisional size: layout=%v events=%v", layout.Get(), events)
	}
	width.Set(301)
	r.Frame()
	r.Frame()
	if math.Abs(layout.Get()["a"]-30) > 1e-7 || len(events) != 1 || events[0].Size.DIPs != 90 || r.FrameRequested() {
		t.Fatalf("clipped group failed to measure: layout=%v events=%v", layout.Get(), events)
	}
}
