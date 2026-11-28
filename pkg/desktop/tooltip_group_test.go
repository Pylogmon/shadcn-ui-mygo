package desktop

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTooltipGroupActiveOnlyHandoffDoesNotDependOnBuildOrder(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		t.Run(fmt.Sprintf("reverse=%t", reverse), func(t *testing.T) {
			backend := &presenceBackend{}
			host := NewHostWithBackend(backend)
			group := TooltipGroup{Timeout: -1}
			var events []string
			names := []string{"First", "Second"}
			if reverse {
				slices.Reverse(names)
			}
			parent := ui.NewTester(func(c *ui.Context) {
				host.BeginFrame()
				defer host.EndFrame()
				ui.Row(c).Padding(20).Gap(30).Children(func() {
					for _, name := range names {
						anchor := ui.Button(c.Key(name), name)
						p := TooltipProps{Group: &group, OpenDelay: 180 * time.Millisecond, OnOpenChange: func(open bool) {
							sign := "-"
							if open {
								sign = "+"
							}
							events = append(events, sign+name)
						}}
						if err := Tooltip(c, host, name, anchor, name+" details", p); err != nil {
							t.Fatal(err)
						}
					}
				})
			}, 380, 140)
			moveOver(t, parent, "First")
			parent.Advance(180 * time.Millisecond)
			if !host.IsOpen("First") {
				t.Fatal("first tooltip did not open")
			}
			first := backend.surfaces[0]
			child := ui.NewTester(first.view, 250, 90)
			child.Advance(200 * time.Millisecond)
			moveOver(t, parent, "Second")
			if host.IsPresent("First") || !host.IsOpen("Second") || first.closes != 1 {
				t.Fatalf("direct handoff waited for the full delay: %v", events)
			}
			if want := []string{"+First", "-First", "+Second"}; !slices.Equal(events, want) {
				t.Fatalf("handoff callback order was %v, want %v", events, want)
			}
			parent.Move(375, 130)
			moveOver(t, parent, "First")
			parent.Advance(179 * time.Millisecond)
			if host.IsOpen("First") {
				t.Fatal("the group stayed warm after an idle frame")
			}
			parent.Advance(time.Millisecond)
			if !host.IsOpen("First") {
				t.Fatal("the cold tooltip did not open at its delay")
			}
		})
	}
}

func TestTooltipGroupProgrammaticHandoffSynchronizesBoundMembers(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		t.Run(fmt.Sprintf("reverse=%t", reverse), func(t *testing.T) {
			backend := &presenceBackend{}
			host := NewHostWithBackend(backend)
			group := TooltipGroup{Timeout: -1}
			first, second, visible := false, false, true
			names := []string{"First bound", "Second bound"}
			if reverse {
				slices.Reverse(names)
			}
			var closed []string
			parent := ui.NewTester(func(c *ui.Context) {
				host.BeginFrame()
				defer host.EndFrame()
				ui.Row(c).Padding(20).Gap(28).Children(func() {
					for _, name := range names {
						if !visible && name == "Second bound" {
							continue
						}
						bound := &first
						if name == "Second bound" {
							bound = &second
						}
						p := TooltipProps{Group: &group, Open: bound, DefaultOpen: true, TrackCursorAxis: TooltipCursorBoth,
							OpenDelay: 200 * time.Millisecond, OnOpenChange: func(open bool) {
								if open || *bound {
									t.Fatal("application opening or a stale binding reached the dismissal callback")
								}
								closed = append(closed, name)
							}}
						if err := Tooltip(c, host, name, ui.Button(c.Key(name), name), name+" details", p); err != nil {
							t.Fatal(err)
						}
					}
				})
			}, 480, 140)
			if len(backend.surfaces) != 0 {
				t.Fatal("default opening superseded a bound closed value")
			}
			first = true
			parent.Frame()
			parent.Advance(time.Second)
			bound, _ := parent.AccessByRole(ui.RoleButton, "First bound")
			if len(backend.surfaces) != 1 || !host.IsOpen("First bound") || backend.surfaces[0].spec.Anchor != bound.Bounds {
				t.Fatal("application opening did not remain attached to its real trigger")
			}
			removed := backend.surfaces[0]
			second = true
			parent.Frame()
			if first || !second || host.IsPresent("First bound") || !host.IsOpen("Second bound") || removed.closes != 1 || !slices.Equal(closed, []string{"First bound"}) {
				t.Fatalf("group handoff lost state or notification: first=%t second=%t closed=%v", first, second, closed)
			}
			first = true
			parent.Frame()
			removed.onClosed()
			parent.Frame()
			if !first || second || !host.IsOpen("First bound") || host.IsPresent("Second bound") || !slices.Equal(closed, []string{"First bound", "Second bound"}) {
				t.Fatal("old native state reversed a new opening or emitted a duplicate close")
			}
			parent.Key(0, ui.KeyEscape)
			if first || !slices.Equal(closed, []string{"First bound", "Second bound", "First bound"}) {
				t.Fatalf("Escape did not synchronize the newly active binding: %v", closed)
			}
			second = true
			parent.Frame()
			visible = false
			parent.Frame()
			if second || host.IsPresent("Second bound") || group.active != nil || len(closed) != 3 {
				t.Fatal("removing the active anchor left a binding or a group member alive")
			}
		})
	}
}

func TestTooltipGroupReplacesRetainedExitPixelsWithAnInstantSibling(t *testing.T) {
	backend := &presenceBackend{}
	host := NewHostWithBackend(backend)
	var group TooltipGroup
	parent := ui.NewTester(func(c *ui.Context) {
		host.BeginFrame()
		defer host.EndFrame()
		ui.Row(c).Padding(20).Gap(30).Children(func() {
			for _, name := range []string{"First", "Second"} {
				anchor := ui.Button(c.Key(name), name)
				if err := Tooltip(c, host, name, anchor, name+" details", TooltipProps{Group: &group}); err != nil {
					t.Fatal(err)
				}
			}
		})
	}, 380, 140)
	moveOver(t, parent, "First")
	first := backend.surfaces[0]
	child := ui.NewTester(first.view, 250, 90)
	child.Advance(200 * time.Millisecond)
	parent.Move(375, 130)
	if !host.IsPresent("First") || host.IsOpen("First") {
		t.Fatal("fixture did not retain the first tooltip's ordinary exit")
	}
	moveOver(t, parent, "Second")
	if !host.IsOpen("Second") || host.IsPresent("First") || first.closes != 1 || len(backend.surfaces) != 2 {
		t.Fatal("sibling handoff left the previous exit on screen")
	}
	child = ui.NewTester(backend.surfaces[1].view, 250, 90)
	initial := append([]byte(nil), child.Image().Pix...)
	child.Advance(200 * time.Millisecond)
	if !child.HasText("Second details") || !bytes.Equal(initial, child.Image().Pix) {
		t.Fatal("warm sibling entered with an extra fade or omitted its content")
	}
}

func TestTooltipGroupHandoffSkipsDelayAndDoesNotRestoreOldFocusHint(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	var group TooltipGroup
	var events []string
	parent := ui.NewTester(func(c *ui.Context) {
		host.BeginFrame()
		defer host.EndFrame()
		ui.Row(c).Padding(20).Gap(30).Children(func() {
			for _, name := range []string{"First", "Second"} {
				anchor := ui.Button(c.Key(name), name)
				p := TooltipProps{Group: &group, OpenDelay: 180 * time.Millisecond, OnOpenChange: func(open bool) {
					if open {
						events = append(events, "+"+name)
					} else {
						events = append(events, "-"+name)
					}
				}}
				if err := Tooltip(c, host, name, anchor, name+" details", p); err != nil {
					t.Fatal(err)
				}
			}
		})
	}, 380, 140)
	parent.Key(0, ui.KeyTab)
	if !host.IsOpen("First") || !parent.Focused("First") {
		t.Fatal("keyboard focus did not open the first tooltip")
	}
	moveOver(t, parent, "Second")
	if !host.IsOpen("Second") || host.IsPresent("First") || !parent.Focused("First") || len(backend.surfaces) != 2 {
		t.Fatal("hover did not replace the focused sibling immediately")
	}
	parent.Move(375, 130)
	parent.Advance(time.Second)
	if host.IsPresent("Second") || host.IsPresent("First") || !parent.Focused("First") {
		t.Fatal("a displaced tooltip reopened under resting keyboard focus")
	}
	if !slices.Equal(events, []string{"+First", "-First", "+Second", "-Second"}) {
		t.Fatalf("group callbacks were duplicated or dropped: %v", events)
	}
}

func TestTooltipGroupWarmWindowExpiresAndUnmountClearsOwner(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	var group TooltipGroup
	showFirst := true
	parent := ui.NewTester(func(c *ui.Context) {
		host.BeginFrame()
		defer host.EndFrame()
		ui.Row(c).Padding(20).Gap(30).Children(func() {
			for _, name := range []string{"First", "Second"} {
				if name == "First" && !showFirst {
					ui.Box(c.Key(name)).Width(80)
					continue
				}
				anchor := ui.Button(c.Key(name), name)
				if err := NativeTooltip(c, host, name, anchor, name+" details", TooltipProps{Group: &group, OpenDelay: 180 * time.Millisecond}); err != nil {
					t.Fatal(err)
				}
			}
		})
	}, 380, 140)
	moveOver(t, parent, "First")
	parent.Advance(179 * time.Millisecond)
	if host.IsOpen("First") {
		t.Fatal("the first pointer tooltip ignored its cold delay")
	}
	parent.Advance(time.Millisecond)
	if !host.IsOpen("First") {
		t.Fatal("the first tooltip did not open at its delay")
	}
	parent.Move(375, 130)
	parent.Advance(399 * time.Millisecond)
	moveOver(t, parent, "Second")
	if !host.IsOpen("Second") {
		t.Fatal("a sibling entering during the 400 ms idle window was delayed")
	}
	parent.Move(375, 130)
	parent.Advance(400 * time.Millisecond)
	moveOver(t, parent, "First")
	if host.IsOpen("First") {
		t.Fatal("the group stayed warm at the timeout boundary")
	}
	parent.Advance(180 * time.Millisecond)
	showFirst = false
	parent.Frame()
	if host.IsPresent("First") || group.active != nil {
		t.Fatal("group retained a removed active trigger")
	}
	moveOver(t, parent, "Second")
	if host.IsOpen("Second") {
		t.Fatal("unmount left the group warm")
	}
	parent.Advance(180 * time.Millisecond)
	if !host.IsOpen("Second") {
		t.Fatal("the remaining tooltip did not work after unmount")
	}
}
