package display

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestResizableNativeLengthsFollowMeasuredRoom(t *testing.T) {
	var layout ResizableLayout
	var sizes []ResizablePanelResize
	var commits int
	draft := "draft"
	var resize func(*ui.Context, ResizablePanelGroupParts)
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		group := ResizablePanelGroupWith(c, &layout, ResizablePanelGroupProps{
			Panels: []ResizablePanelProps{
				{ID: "a", Sizes: ResizablePanelSizes{Default: "160px", Min: "80dip", Max: "250dip"},
					OnResize: func(event ResizablePanelResize) { sizes = append(sizes, event) },
					Content:  func(c *ui.Context) { ui.TextInput(c, &draft).Label("Draft") }},
				{ID: "b"}, {ID: "c"},
			},
			OnLayoutCommitted: func(ResizableLayout) { commits++ },
		})
		if resize != nil {
			action := resize
			resize = nil
			action(c, group)
		}
	}, 402, 240)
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
	r.SetSize(802, 240)
	assertWidth("a", 250)
	if len(sizes) != 2 || sizes[1].Size.DIPs != 250 || sizes[1].Previous == nil || sizes[1].Previous.DIPs != 160 ||
		!r.Focused("Draft") || commits != 0 {
		t.Fatalf("resize lost focus or reported provisional geometry: sizes=%+v commits=%d", sizes, commits)
	}
	resize = func(c *ui.Context, group ResizablePanelGroupParts) {
		if group.ResizeLength(c, "a", "20pt") || !group.ResizeLength(c, "a", "20vw") {
			t.Fatal("native length request did not validate units")
		}
	}
	r.Frame()
	assertWidth("a", 160.4)
	h := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
	r.ClickAt(h.X+h.W/2, h.Y+h.H/2)
	r.Key(0, ui.KeyHome)
	assertWidth("a", 80)
	h = panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
	r.ClickAt(h.X+h.W/2, h.Y+h.H/2)
	r.ClickAt(h.X+h.W/2, h.Y+h.H/2)
	assertWidth("a", 160)
	if commits != 3 || r.FramePending() {
		t.Fatalf("commits=%d, frame pending=%t", commits, r.FramePending())
	}
}

func TestResizableVerticalFontAndWindowLengthsPreserveCollapsedSize(t *testing.T) {
	var layout ResizableLayout
	tokens := theme.Light()
	tokens.FontSize = 20
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			ResizablePanelGroup(c, &layout, ResizablePanelGroupProps{
				Vertical: true,
				Panels: []ResizablePanelProps{
					{ID: "a", Collapsible: true, Sizes: ResizablePanelSizes{Default: "4em", Min: "4rem", Max: "50vh", Collapsed: "40px"}},
					{ID: "b"},
				},
			})
		})
	}, 600, 401)
	if got := layout["a"]; math.Abs(got-20) > 1e-7 {
		t.Fatalf("scoped em default gave %g%%, want 20%%", got)
	}
	r.Key(0, ui.KeyTab)
	if splitter := panelTestAccess(t, r, ui.RoleSplitter, "Resize a"); math.Abs(splitter.Max-50.125) > 1e-6 {
		t.Fatalf("window-relative limit is %+v", splitter)
	}
	r.Key(0, ui.KeyEnter)
	if got := layout["a"]; math.Abs(got-10) > 1e-7 {
		t.Fatalf("initial collapse gave %g%%, want 10%%", got)
	}
	r.SetSize(600, 1001)
	if got := layout["a"]; math.Abs(got-4) > 1e-7 || !r.Focused("Resize a") {
		t.Fatalf("window resize changed collapsed size or focus: layout=%v", layout)
	}
	r.Key(0, ui.KeyEnter)
	if got := layout["a"]; math.Abs(got-20) > 1e-7 {
		t.Fatalf("collapse lost the preceding expanded share: %v", layout)
	}
}

func TestResizableNativeLengthsWaitForClippedGroupWidth(t *testing.T) {
	var layout ResizableLayout
	var events []ResizablePanelResize
	width := float32(1)
	r := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().Children(func() {
			ui.Box(c).Height(500).Shrink(0)
			ResizablePanelGroup(c, &layout, ResizablePanelGroupProps{
				Panels: []ResizablePanelProps{
					{ID: "a", Sizes: ResizablePanelSizes{Default: "90dip"},
						OnResize: func(event ResizablePanelResize) { events = append(events, event) }},
					{ID: "b"},
				},
			}).Width(width).Height(120).Grow(0).Shrink(0)
		})
	}, 360, 240)
	if layout != nil || len(events) != 0 || r.FramePending() {
		t.Fatalf("unmeasured group wrote a provisional size: layout=%v events=%v", layout, events)
	}
	width = 301
	r.Frame()
	if math.Abs(layout["a"]-30) > 1e-7 || len(events) != 1 || events[0].Size.DIPs != 90 || r.FramePending() {
		t.Fatalf("clipped group failed to measure: layout=%v events=%v", layout, events)
	}
}
