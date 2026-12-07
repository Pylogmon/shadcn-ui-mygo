package gallery

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Match the native backend's optional live-size/focus capabilities. Keeping
// these on the existing test surface also exercises the Gallery's actual Host.
func (s *creatorPopupSurface) SetSize(width, height int) {
	s.spec.Width, s.spec.Height = width, height
	if s.tester != nil {
		s.tester.Resize(float32(width), float32(height))
	}
}
func (s *creatorPopupSurface) Focus() {
	if s.tester != nil {
		s.tester.Frame()
	}
}

func advancedPreviewTester(s *State, b *creatorPopupBackend) *ui.Tester {
	s.Popovers = desktop.NewHostWithBackend(b)
	s.selectPreview(s.Page)
	return ui.NewTester(func() {
		theme.Apply()

		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24), style.Gap(20)).Children(func() {
			ui.DynamicOn(s.previewIndex.Get, func(page int) {
				switch pages[page].Key {
				case "navigation":
					s.menubarPreview()
					s.routePanelsPreview()
				case "controls":
					s.sliderRangesPreview()
				case "display":
					s.workspacePreview()
				default:
					ui.Text("Other preview")
				}
			})
		})
	}, 1000, 700)
}

func advancedAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	a, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q: %+v", role, label, r.AccessAll())
	}
	return a
}
func advancedClick(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	if err := r.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestCreatorAdvancedMenubarPairsSwitchChooseAndCleanUp(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%v", native), func(t *testing.T) {
			s := New()
			s.Page, s.Config.NativeMenus = "navigation", native
			b := &creatorPopupBackend{}
			parent := advancedPreviewTester(s, b)
			advancedClick(t, parent, "File")
			if native {
				if len(b.surfaces) != 0 || !slices.Contains(parent.Menu(), "New project") || parent.HasText("New project") {
					t.Fatalf("native menubar did not route to system: surfaces=%d menu=%v", len(b.surfaces), parent.Menu())
				}
				if err := parent.ChooseMenuItem("Open project"); err != nil {
					t.Fatal(err)
				}
				if s.pendingMenuAction != "open" || len(parent.Menu()) != 0 {
					t.Fatalf("system action did not reach Gallery: %q menu=%v", s.pendingMenuAction, parent.Menu())
				}
			} else {
				if len(b.surfaces) != 1 || b.surfaces[0].spec.SystemPopover || parent.HasText("New project") {
					t.Fatal("themed menubar did not create an independent Flyout")
				}
				popup := b.surfaces[0]
				popup.tester.Advance(time.Second)
				if !popup.tester.HasText("New project") {
					t.Fatal("File content missing from child")
				}
				popup.tester.Key(0, ui.KeyRight)
				parent.Frame()
				popup.tester.Frame()
				if len(b.surfaces) != 1 || signalField(&s.Menubar.Active).Peek() != "edit" || !popup.tester.HasText("Undo") {
					t.Fatalf("sibling switch replaced viewport or retained old menu: surfaces=%d state=%+v texts=%v", len(b.surfaces), s.Menubar, popup.tester.Texts())
				}
				advancedClick(t, popup.tester, "Undo")
				parent.Frame()
				if s.pendingMenuAction != "undo" || s.Popovers.IsOpen("preview-menubar") {
					t.Fatalf("child result did not reach Gallery once: %q open=%v", s.pendingMenuAction, s.Popovers.IsOpen("preview-menubar"))
				}
				s.pendingMenuAction = ""
				parent.Frame()
				if s.pendingMenuAction != "" {
					t.Fatal("menubar action was repeated")
				}
				advancedClick(t, parent, "File")
				if !s.Popovers.IsOpen("preview-menubar") {
					t.Fatal("menubar did not reopen")
				}
				s.selectPreview("overview")
				parent.Frame()
				if s.Popovers.IsPresent("preview-menubar") || signalField(&s.Menubar.Open).Peek() {
					t.Fatal("leaving navigation retained its native child")
				}
			}
		})
	}
}

func TestCreatorAdvancedNavigationPairsChooseRoutesAndCleanUp(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%v", native), func(t *testing.T) {
			s := New()
			s.Page, s.Config.NativeMenus = "navigation", native
			b := &creatorPopupBackend{}
			parent := advancedPreviewTester(s, b)
			advancedClick(t, parent, "Documentation")
			if native {
				if len(b.surfaces) != 0 || !slices.Contains(parent.Menu(), "Themes") || parent.HasText("Colors and appearance that work together.") {
					t.Fatal("native route panel did not use system menu")
				}
				if err := parent.ChooseMenuItem("Themes"); err != nil {
					t.Fatal(err)
				}
				if signalField(&s.navRoute).Peek() != "themes" || !parent.HasText("Selected: themes") {
					t.Fatalf("native documentation route=%q", s.navRoute)
				}
				advancedClick(t, parent, "Components")
				if err := parent.ChooseMenuItem("Buttons"); err != nil {
					t.Fatal(err)
				}
				if signalField(&s.navRoute).Peek() != "buttons" || len(parent.Menu()) != 0 {
					t.Fatalf("native component route=%q menu=%v", s.navRoute, parent.Menu())
				}
			} else {
				if len(b.surfaces) != 1 || parent.HasText("Colors and appearance that work together.") {
					t.Fatal("documentation was not independently hosted")
				}
				popup := b.surfaces[0]
				popup.tester.Advance(time.Second)
				popup.tester.Key(0, ui.KeyRight)
				parent.Frame()
				popup.tester.Frame()
				parent.Advance(400 * time.Millisecond)
				popup.tester.Advance(400 * time.Millisecond)
				if _, ok := popup.tester.AccessByRole(ui.RoleButton, "Browse components"); !ok || len(b.surfaces) != 1 {
					t.Fatal("Gallery keyboard sibling switch was overridden by the pointer left on Documentation")
				}
				popup.tester.Key(0, ui.KeyLeft)
				parent.Frame()
				popup.tester.Frame()
				parent.Advance(400 * time.Millisecond)
				popup.tester.Advance(400 * time.Millisecond)
				advancedClick(t, popup.tester, "Themes")
				parent.Frame()
				if signalField(&s.navRoute).Peek() != "themes" || !parent.HasText("Selected: themes") || s.Popovers.IsOpen("preview-route-panels") {
					t.Fatalf("documentation route=%q open=%v", s.navRoute, s.Popovers.IsOpen("preview-route-panels"))
				}
				advancedClick(t, parent, "Components")
				popup = b.surfaces[len(b.surfaces)-1]
				popup.tester.Advance(time.Second)
				advancedClick(t, popup.tester, "Browse components")
				parent.Frame()
				if signalField(&s.navRoute).Peek() != "buttons" || !parent.HasText("Selected: buttons") {
					t.Fatalf("custom content choose did not reach Gallery: %q", s.navRoute)
				}
				advancedClick(t, parent, "Components")
				parent.Frame()
				if !s.Popovers.IsOpen("preview-route-panels") {
					t.Fatal("custom panel did not reopen")
				}
				s.selectPreview("overview")
				parent.Frame()
				if s.Popovers.IsPresent("preview-route-panels") {
					t.Fatal("leaving navigation kept independent route panel alive")
				}
			}
		})
	}
}

func TestCreatorAdvancedWorkspaceAndSliderStateSurvivesPageChanges(t *testing.T) {
	s := New()
	s.Page = "controls"
	b := &creatorPopupBackend{}
	parent := advancedPreviewTester(s, b)
	thumb := advancedAccess(t, parent, ui.RoleSlider, "Price minimum")
	parent.ClickAt(ui.Point{X: thumb.Bounds.X + thumb.Bounds.W/2, Y: thumb.Bounds.Y + thumb.Bounds.H/2})
	parent.Key(0, ui.KeyRight)
	if ([2]float64{signalField(&s.SliderRange[0]).Peek(), signalField(&s.SliderRange[1]).Peek()}) != [2]float64{30, 75} {
		t.Fatalf("price thumb not bound to Gallery state: %v", s.SliderRange)
	}
	thumb = advancedAccess(t, parent, ui.RoleSlider, "Bass")
	parent.ClickAt(ui.Point{X: thumb.Bounds.X + 8, Y: thumb.Bounds.Y + 8})
	parent.Key(0, ui.KeyUp)
	if signalField(&s.SliderBands).Peek()[0] != 25 {
		t.Fatalf("equalizer thumb not bound to Gallery state: %v", s.SliderBands)
	}
	thumb = advancedAccess(t, parent, ui.RoleSlider, "Output level")
	parent.ClickAt(ui.Point{X: thumb.Bounds.X + 8, Y: thumb.Bounds.Y + 8})
	parent.Key(0, ui.KeyDown)
	if signalField(&s.VerticalLevel).Peek() != 55 {
		t.Fatalf("vertical output not bound to Gallery state: %v", s.VerticalLevel)
	}
	s.selectPreview("display")
	parent.Frame()
	divider := advancedAccess(t, parent, ui.RoleSplitter, "Resize Files")
	x, y := divider.Bounds.X+divider.Bounds.W/2, divider.Bounds.Y+divider.Bounds.H/2
	files := signalField(&s.WorkspaceLayout).Peek()["files"]
	source := signalField(&s.EditorLayout).Peek()["source"]
	parent.Press(ui.Point{X: x, Y: y}, 0)
	parent.MoveTo(ui.Point{X: x + 60, Y: y})
	parent.Release(ui.Point{X: x + 60, Y: y})
	parent.Frame()
	if signalField(&s.WorkspaceLayout).Peek()["files"] <= files || math.Abs(signalField(&s.EditorLayout).Peek()["source"]-source) > 1e-6 {
		t.Fatalf("outer/nested layout binding incorrect: workspace=%v editor=%v", s.WorkspaceLayout, s.EditorLayout)
	}
	outer := make(display.ResizableLayout)
	for k, v := range signalField(&s.WorkspaceLayout).Peek() {
		outer[k] = v
	}
	divider = advancedAccess(t, parent, ui.RoleSplitter, "Resize Source")
	x, y = divider.Bounds.X+divider.Bounds.W/2, divider.Bounds.Y+divider.Bounds.H/2
	parent.Press(ui.Point{X: x, Y: y}, 0)
	parent.MoveTo(ui.Point{X: x, Y: y + 35})
	parent.Release(ui.Point{X: x, Y: y + 35})
	parent.Frame()
	if signalField(&s.EditorLayout).Peek()["source"] <= source {
		t.Fatalf("nested vertical splitter not bound: %v", s.EditorLayout)
	}
	for k, v := range outer {
		if math.Abs(signalField(&s.WorkspaceLayout).Peek()[k]-v) > 1e-6 {
			t.Fatal("nested resize changed outer layout")
		}
	}
	divider = advancedAccess(t, parent, ui.RoleSplitter, "Resize Files")
	parent.ClickAt(ui.Point{X: divider.Bounds.X + divider.Bounds.W/2, Y: divider.Bounds.Y + 20})
	parent.Key(0, ui.KeyEnter)
	parent.Frame()
	if signalField(&s.WorkspaceLayout).Peek()["files"] != 0 {
		t.Fatalf("file-pane collapse not bound: %v", s.WorkspaceLayout)
	}
	inner := signalField(&s.EditorLayout).Peek()["source"]
	s.selectPreview("controls")
	parent.Frame()
	if ([2]float64{signalField(&s.SliderRange[0]).Peek(), signalField(&s.SliderRange[1]).Peek()}) != [2]float64{30, 75} || signalField(&s.SliderBands).Peek()[0] != 25 || signalField(&s.VerticalLevel).Peek() != 55 || advancedAccess(t, parent, ui.RoleSlider, "Price minimum").Now != 30 {
		t.Fatal("page switch reset controlled sliders")
	}
	s.selectPreview("display")
	parent.Frame()
	if signalField(&s.WorkspaceLayout).Peek()["files"] != 0 || math.Abs(signalField(&s.EditorLayout).Peek()["source"]-inner) > 1e-6 {
		t.Fatal("page switch reset workspace layout")
	}
	parent.Advance(time.Second)
	if parent.FrameRequested() {
		t.Fatal("settled workspace scheduled idle redraws")
	}
}
