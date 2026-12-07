package navigation

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func tabView(selected *ui.Signal[int], p *TabsProps) func() {
	return func() {
		theme.Apply()
		ui.Column().Style(style.Padding(16)).Children(func() {
			Tabs(selected, *p, func(i int) { ui.Text(p.Items[i].Label + " content") })
			ui.Button("After tabs")
		})
	}
}

func TestTabsKeyboardFollowsNativeFocusOrder(t *testing.T) {
	for _, manual := range []bool{false, true} {
		selected := ui.NewSignal(0)
		p := TabsProps{Manual: manual, NoLoop: true, Items: []TabItem{{Label: "First"}, {Label: "Unavailable", Disabled: true}, {Label: "Third"}, {Label: "Last"}}}
		r := ui.NewTester(tabView(selected, &p), 480, 250)
		r.Key(0, ui.KeyTab)
		r.Key(0, ui.KeyRight)
		want := 2
		if manual {
			want = 0
		}
		if selected.Peek() != want || !r.Focused("Third") {
			t.Fatalf("manual=%v selection=%d, focus=%v", manual, selected.Peek(), r.Focused("Third"))
		}
		r.Key(0, ui.KeyEnter)
		if selected.Peek() != 2 {
			t.Fatal("Enter did not activate the focused tab")
		}
		r.Key(0, ui.KeyRight)
		r.Key(0, ui.KeyRight)
		if !r.Focused("Last") {
			t.Fatal("keyboard loop moved past the last tab")
		}
		if manual && selected.Peek() != 2 || !manual && selected.Peek() != 3 {
			t.Fatalf("manual=%v final selection=%d", manual, selected.Peek())
		}
	}
}

func TestTabsKeyboardUsesCurrentOrderAndSkipsDisabled(t *testing.T) {
	selected := ui.NewSignal(0)
	changed := ui.NewSignal(false)
	items := []TabItem{{Key: "a", Label: "A"}, {Key: "b", Label: "B"}, {Key: "c", Label: "C"}, {Key: "d", Label: "D"}}
	r := ui.NewTester(func() {
		ui.DynamicOn(changed.Get, func(reordered bool) {
			current := items
			if reordered {
				current = []TabItem{{Key: "c", Label: "C", Disabled: true}, items[1], items[0]}
			}
			Tabs(selected, TabsProps{Items: current}, nil)
		})
	}, 480, 250)
	changed.Set(true)
	r.Frame()
	r.Key(0, ui.KeyTab)
	if selected.Peek() != 1 || !r.Focused("B") || r.HasText("D") {
		t.Fatal("selection or focus used the old tab order")
	}
	r.Key(0, ui.KeyRight)
	if selected.Peek() != 2 || !r.Focused("A") {
		t.Fatal("navigation did not follow current order")
	}
}

func TestTabsManualActivationAndPanelRelationships(t *testing.T) {
	selected := ui.NewSignal(0)
	p := TabsProps{Label: "Settings", Manual: true, Items: []TabItem{{Label: "Account"}, {Label: "Unavailable", Disabled: true}, {Label: "Security"}}}
	r := ui.NewTester(tabView(selected, &p), 520, 250)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyRight)
	if selected.Peek() != 0 || !r.Focused("Security") || !r.HasText("Account content") {
		t.Fatalf("manual arrow selected=%d focus=%v texts=%v", selected.Peek(), r.Focused("Security"), r.Texts())
	}
	r.Key(0, ui.KeyEnter)
	if selected.Peek() != 2 || !r.HasText("Security content") {
		t.Fatal("Enter did not activate manual tab")
	}
	tab, ok := r.AccessByRole(ui.RoleTab, "Security")
	if !ok || !tab.Selected || !slices.Equal(tab.Controls, []string{"Security"}) {
		t.Fatalf("tab relations %+v", tab)
	}
	panel, ok := r.AccessByRole(ui.RoleTabPanel, "Security")
	if !ok || panel.RoleDescription != "" || !panel.Focusable {
		t.Fatalf("native tab panel %+v", panel)
	}
	r.Key(0, ui.KeyTab)
	if info, _ := r.AccessByRole(ui.RoleTabPanel, "Security"); !info.Focused {
		t.Fatalf("Tab did not enter active panel %+v", info)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("After tabs") {
		t.Fatal("Tab did not leave panel")
	}
}
func TestTabsOrientationNoLoopAndRTL(t *testing.T) {
	selected := ui.NewSignal(0)
	p := TabsProps{NoLoop: true, Items: []TabItem{{Label: "First"}, {Label: "Second"}, {Label: "Third"}}}
	r := ui.NewTester(tabView(selected, &p), 520, 250)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyUp)
	if selected.Peek() != 0 {
		t.Fatal("horizontal tabs used Up")
	}
	r.Key(0, ui.KeyLeft)
	if selected.Peek() != 0 || !r.Focused("First") {
		t.Fatal("NoLoop wrapped backward")
	}
	r.Key(0, ui.KeyEnd)
	r.Key(0, ui.KeyRight)
	if selected.Peek() != 2 || !r.Focused("Third") {
		t.Fatal("NoLoop wrapped forward")
	}
	r.SetDirection(ui.RightToLeft)
	r.Key(0, ui.KeyRight)
	if selected.Peek() != 1 {
		t.Fatalf("RTL right chose %d", selected.Peek())
	}
	p.Vertical = true
	r = ui.NewTester(tabView(selected, &p), 520, 250)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyLeft)
	if selected.Peek() != 1 {
		t.Fatal("vertical tabs used Left")
	}
	r.Key(0, ui.KeyDown)
	if selected.Peek() != 2 {
		t.Fatal("vertical Down did not choose next tab")
	}
	list, _ := r.AccessByRole(ui.RoleTabList, "")
	if !list.Vertical {
		t.Fatalf("vertical list %+v", list)
	}
}
func TestTabsNormalizeDisabledRemovedAndEmpty(t *testing.T) {
	selected := ui.NewSignal(0)
	p := TabsProps{Items: []TabItem{{Key: "a", Label: "First", Disabled: true}, {Key: "b", Label: "Second"}}}
	itemCount := ui.NewSignal(len(p.Items))
	r := ui.NewTester(func() {
		ui.DynamicOn(itemCount.Get, func(count int) {
			props := p
			props.Items = props.Items[:count]
			Tabs(selected, props, func(i int) { ui.Text(props.Items[i].Label + " content") })
		})
	}, 520, 250)
	if selected.Peek() != 1 || !r.HasText("Second content") {
		t.Fatal("disabled selection was not normalized")
	}
	itemCount.Set(1)
	r.Frame()
	if selected.Peek() != -1 {
		t.Fatalf("all disabled kept selection %d", selected.Peek())
	}
	itemCount.Set(0)
	r.Frame()
	if selected.Peek() != -1 {
		t.Fatal("empty selection not -1")
	}
}
func TestTabsIndicatorAnimationAndReducedMotion(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		t.Run(map[bool]string{false: "animated", true: "reduced"}[reduce], func(t *testing.T) {
			selected := ui.NewSignal(0)
			p := TabsProps{Variant: TabsLine, Items: []TabItem{{Label: "First"}, {Label: "Second"}}}
			r := ui.NewTesterWith(tabView(selected, &p), 520, 250, ui.TesterOptions{ReduceMotion: reduce})
			if err := r.Click("Second"); err != nil {
				t.Fatal(err)
			}
			if !reduce && !r.FrameRequested() {
				t.Fatal("indicator transition did not schedule frames")
			}
			r.Advance(400 * time.Millisecond)
			if r.FrameRequested() {
				t.Fatal("indicator did not settle")
			}
		})
	}
}
