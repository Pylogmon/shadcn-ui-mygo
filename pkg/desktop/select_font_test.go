package desktop

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestSelectLargeFontsCrossNativeContextAndRefreshWithoutRemount(t *testing.T) {
	b := &sizeBackend{}
	h := NewHostWithBackend(b)
	value := ui.NewSignal("one")
	font, override := ui.NewSignal(float32(28)), ui.NewSignal(float32(0))
	var triggerText, optionText, reference ui.Rect
	const sample = "MMMM"
	const scale = float32(1.5)
	parent := ui.NewTesterWith(func() {
		BindHost(h)
		theme.ScopeFrom(func() *theme.Tokens {
			tokens := theme.Light()
			tokens.FontSize = font.Get()
			return tokens
		}).Style(s.Gap(8)).Children(func() {
			anchor, err := Select(nil, "large", value, control.SelectProps{Label: "Large choice", FontSizeSource: override.Get, Options: []control.Option{{Value: "one", Label: sample, Group: "Choices"}, {Value: "two", Label: "Two", Group: "Choices"}},
				TriggerContent: func(o control.Option) {
					ui.Text(o.Label).DrawOver(func(_ *ui.Painter, r ui.Rect) { triggerText = r })
				},
				ItemContent: func(o control.Option) {
					text := ui.Text(o.Label).Style(s.AlignSelf(s.Start))
					if o.Value == "one" {
						text.DrawOver(func(_ *ui.Painter, r ui.Rect) { optionText = r })
					}
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			anchor.Style(s.AlignSelf(s.Start))
			ui.Text(sample).Style(s.AlignSelf(s.Start), s.FontSize(func() float32 {
				if size := override.Get(); size > 0 {
					return size * scale
				}
				return font.Get() * scale
			})).DrawOver(func(_ *ui.Painter, r ui.Rect) { reference = r })
		})
	}, 640, 260, ui.TesterOptions{ReduceMotion: true, Preferences: ui.Preferences{TextScale: scale}})
	if err := parent.Click("Large choice"); err != nil {
		t.Fatal(err)
	}
	// The backend's independent tester deliberately has default preferences;
	// the menu must use the parent's resolved typography snapshot.
	child := ui.NewTesterWith(b.surfaces[0].view, 640, 400, ui.TesterOptions{ReduceMotion: true})
	assertFont := func(expected float32) {
		t.Helper()
		// Menu text is regular weight; compare against its native measurement.
		var expectedWidth float32
		ui.NewTester(func() {
			expectedWidth = ui.ShapeText(sample, s.FontSize(expected), 1000).Width
		}, 640, 200)
		if math.Abs(float64(optionText.W-expectedWidth)) > .1 || math.Abs(float64(triggerText.W-reference.W)) > .1 {
			t.Fatalf("native popup/trigger lost resolved font: trigger=%v option=%v reference=%v expected option width=%g", triggerText, optionText, reference, expectedWidth)
		}
		row, ok := child.AccessByRole(ui.RoleListItem, sample)
		if !ok || row.Bounds.H < expected*(20.0/14)+12-.1 || row.Bounds.H < optionText.H {
			t.Fatalf("native option row clipped large text: row=%+v text=%v", row, optionText)
		}
	}
	assertFont(42)
	font.Set(35)
	parent.Frame()
	parent.Frame()
	child.Frame()
	assertFont(52.5)
	override.Set(20)
	parent.Frame()
	parent.Frame()
	child.Frame()
	assertFont(30)
	if len(b.surfaces) != 1 || b.surfaces[0].closes != 0 || len(b.sizes) == 0 {
		t.Fatal("font update remounted an existing resize-capable native popup")
	}
	parent.Frame()
	child.Frame()
	b.surfaces[0].invalidates = 0
	parent.Frame()
	if b.surfaces[0].invalidates != 0 || parent.FrameRequested() || child.FrameRequested() {
		t.Fatal("stable typography kept scheduling native frames")
	}
}
