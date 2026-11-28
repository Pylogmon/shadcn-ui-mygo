package desktop

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	tooltipstyle "github.com/pylogmon/shadcn-ui-mygo/internal/tooltip"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTooltipAndKeycapProfilesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                            string
		BubbleRadius, BubblePaddingX, BubblePaddingY, BubbleGap float32
		BubbleWithKeyRightPadding, ArrowRadius, ArrowInset      float32
		KeyInTooltipRadius, KeyRadius, KeyRadiusAbsolute        float32
		KeyHeight, KeyMinWidth, KeyPadding, KeyFont             float32
	}
	data, err := os.ReadFile("testdata/shadcn-tooltip/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("tooltip style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			tokens := theme.Light()
			tokens.Style, tokens.Radius = preset, 8
			tokens.Background, tokens.Foreground = ui.RGB(240, 245, 250), ui.RGB(20, 60, 100)
			tokens.Muted = ui.RGB(120, 130, 140)
			style, want := tooltipstyle.ProfileOf(tokens), fixture[preset]
			if len(want.SourceSHA256) != 64 || style.BubbleRadius != want.BubbleRadius || style.KeyRadius != want.KeyInTooltipRadius ||
				style.ArrowInset != want.ArrowInset || style.ArrowRadius != want.ArrowRadius {
				t.Fatalf("tooltip profile=%+v CSS=%+v", style, want)
			}
			frameW := int(2*tooltipArrowInset + want.BubblePaddingX + 24 + want.BubbleGap + want.KeyMinWidth + want.BubbleWithKeyRightPadding)
			frameH := int(2*tooltipArrowInset + 2*want.BubblePaddingY + want.KeyHeight)
			backend := &tooltipGeometryBackend{
				anchor:  ui.Rect{X: 60, Y: float32(110+frameH/2) - 10, W: 30, H: 20},
				content: ui.Rect{X: 100, Y: 110, W: float32(frameW), H: float32(frameH)},
				known:   true,
			}
			host := NewHostWithBackend(backend)
			options := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
			parent := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Children(func() {
					anchor := ui.Button(c, "Trigger")
					err := TooltipWith(c, host, "tip", anchor, TooltipProps{Description: "Keyboard shortcut"}, func(child *ui.Context) {
						ui.Text(child, "Tip").SingleLine().Size(24, 20).Shrink(0)
						display.Kbd(child, "I").Label("Tooltip key")
					})
					if err != nil {
						t.Fatal(err)
					}
				})
			}, 300, 160, options)
			parent.Key(0, ui.KeyTab)
			if len(backend.surfaces) != 1 {
				t.Fatalf("expected a keyboard-opened tooltip, got %d surfaces", len(backend.surfaces))
			}
			child := ui.NewTesterWith(backend.surfaces[0].view, frameW, frameH, options)
			body, bodyOK := child.Find("Tip")
			key, keyOK := child.Find("Tooltip key")
			if !bodyOK || !keyOK || body.X != tooltipArrowInset+want.BubblePaddingX ||
				key.X-body.X-body.W != want.BubbleGap || key.H != want.KeyHeight || key.W != want.KeyMinWidth ||
				key.Y != tooltipArrowInset+want.BubblePaddingY || float32(frameW-tooltipArrowInset)-key.X-key.W != want.BubbleWithKeyRightPadding {
				t.Fatalf("actual bubble layout is different: body=%+v key=%+v", body, key)
			}
			picture := child.Image()
			corner := picture.RGBAAt(tooltipArrowInset, tooltipArrowInset).A
			tip := picture.RGBAAt(1, frameH/2).A
			keyFill := picture.RGBAAt(int(key.X+4), frameH/2)
			if (corner < 128) != (want.BubbleRadius > 0) || (tip > 0) != (want.ArrowInset == 0) || keyFill.R <= tokens.Foreground.R+20 {
				t.Errorf("actual tooltip corner, arrow or automatic key tint differs: corner=%d tip=%d key=%v", corner, tip, keyFill)
			}

			standalone := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
					display.Kbd(c, "MMMMM").Label("Standalone key")
					ui.Text(c, "MMMMM").Label("Reference").AlignSelf(ui.Start).Font(c.Theme().Font).
						FontSize(theme.ControlFontSize(c, want.KeyFont, 0)).FontWeight(500)
				})
			}, 220, 90, options)
			key, keyOK = standalone.Find("Standalone key")
			reference, referenceOK := standalone.Find("Reference")
			if !keyOK || !referenceOK || key.H != want.KeyHeight || math.Abs(float64(key.W-reference.W-2*want.KeyPadding)) > 1 {
				t.Fatalf("actual standalone key dimensions differ: key=%+v text=%+v", key, reference)
			}
			capCorner := standalone.Image().RGBAAt(int(key.X), int(key.Y))
			if (capCorner.R != tokens.Muted.R) != (want.KeyRadius > 0 || want.KeyRadiusAbsolute > 0) {
				t.Errorf("standalone key radius did not match the shape: corner=%v", capCorner)
			}
		})
	}
}

func TestTooltipMotionUsesObservedSideAndSourceDuration(t *testing.T) {
	backend := &tooltipGeometryBackend{
		anchor: ui.Rect{X: 30, Y: 100, W: 40, H: 20}, content: ui.Rect{X: 80, Y: 84, W: 160, H: 52}, known: true,
	}
	host := NewHostWithBackend(backend)
	open := true
	ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		err := TooltipWith(c, host, "hint", ui.Button(c, "Trigger"), TooltipProps{Open: &open, Side: TooltipLeft, Description: "Motion hint"}, func(child *ui.Context) {
			ui.Text(child, "Animated body")
		})
		if err != nil {
			t.Fatal(err)
		}
	}, 320, 160)
	child := ui.NewTester(backend.surfaces[0].view, 160, 52)
	child.Advance(45 * time.Millisecond)
	middle, midOK := child.Find("Animated body")
	child.Advance(125 * time.Millisecond)
	settled, settledOK := child.Find("Animated body")
	if !midOK || !settledOK || settled.X-middle.X < 3 || child.FramePending() {
		t.Fatalf("tooltip did not settle from the actual right-side attachment: mid=%+v settled=%+v", middle, settled)
	}

	native := &presenceBackend{}
	host = NewHostWithBackend(native)
	parent := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		err := Tooltip(c, host, "hint", ui.Button(c, "Trigger"), "Motion hint", TooltipProps{Open: &open})
		if err != nil {
			t.Fatal(err)
		}
	}, 320, 160)
	surface := native.surfaces[0]
	child = ui.NewTester(surface.view, 160, 52)
	child.Advance(200 * time.Millisecond)
	open = false
	parent.Frame()
	child.Frame()
	child.Advance(120 * time.Millisecond)
	if surface.closes != 0 || !host.IsPresent("hint") {
		t.Fatal("tooltip surface closed before the 150 ms source exit")
	}
	if _, found := child.AccessByRole(ui.RoleTooltip, "Motion hint"); found {
		t.Fatal("closing tooltip remained accessible")
	}
	child.Advance(50 * time.Millisecond)
	if surface.closes != 1 || host.IsPresent("hint") {
		t.Fatal("tooltip surface was not retired once the exit finished")
	}
}

func TestTooltipRestyleKeepsItsNativeWindowAndTriggerFocus(t *testing.T) {
	tokens := theme.Light()
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	options := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
	parent := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			anchor := ui.Button(c, "Save")
			err := TooltipWith(c, host, "tip", anchor, TooltipProps{Description: "Save changes"}, func(child *ui.Context) {
				display.Kbd(child, "S")
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}, 320, 160, options)
	parent.Key(0, ui.KeyTab)
	if len(backend.surfaces) != 1 {
		t.Fatal("keyboard did not open a tooltip")
	}
	surface := backend.surfaces[0]
	child := ui.NewTesterWith(surface.view, 90, 54, options)
	before, ok := child.Find("S")
	if !ok || before.H != 20 {
		t.Fatalf("expected the Vega keycap, got %+v", before)
	}
	tokens.Style, tokens.Radius = theme.StyleSera, 14
	parent.Frame()
	child.Frame()
	after, ok := child.Find("S")
	trigger, found := parent.AccessByRole(ui.RoleButton, "Save")
	if len(backend.surfaces) != 1 || surface.closes != 0 || surface.invalidates == 0 ||
		!ok || after.H != 22 || !found || trigger.Description != "Save changes" || !parent.Focused("Save") {
		t.Fatalf("live theme change lost the window, key style, description or parent keyboard focus: key=%+v trigger=%+v", after, trigger)
	}
	parent.Key(0, ui.KeyEscape)
	if host.IsOpen("tip") || !parent.Focused("Save") {
		t.Fatal("Escape lost the trigger or failed to close the restyled tooltip")
	}
}
