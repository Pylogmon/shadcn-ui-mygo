package desktop_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type fontProbeSurface struct {
	view        func()
	invalidates int
}

func (f *fontProbeSurface) SetAnchor(ui.Rect) {}
func (f *fontProbeSurface) Invalidate()       { f.invalidates++ }
func (f *fontProbeSurface) Close()            {}

type fontProbeBackend struct{ child *fontProbeSurface }

func (b *fontProbeBackend) Open(_ desktop.Spec, view func(), _ func()) (desktop.Surface, error) {
	b.child = &fontProbeSurface{view: view}
	return b.child, nil
}
func (b *fontProbeBackend) InvalidateParent() {}
func TestPublicStyledFlyoutInheritsActualNativeMono(t *testing.T) {
	b := &fontProbeBackend{}
	host := desktop.NewHostWithBackend(b)
	open := ui.NewSignal(true)
	family := ui.NewSignal("monospace")
	sample := "iiiiiiiiWWWWWWWW01234567"
	var parentWidth, childWidth float32
	var childFamily string
	parent := ui.NewTesterWith(func() {
		theme.Apply()
		roles := ui.NewSignal(theme.FontRoles{Body: family.Peek()})
		ui.Watch(family.Get, func(name, _ string) { roles.Set(theme.FontRoles{Body: name}) })
		theme.BindFontScope(roles).Children(func() {
			ui.Row().Children(func() { ui.Text(sample).Style(s.FontSize(20)).Label("Parent font sample") })
			anchor := ui.Button("Open font probe")
			if err := host.Popover("font-probe", anchor, open, desktop.PopoverProps{Plain: true, Width: 500, ManualTrigger: true}, func() {
				ui.Watch(theme.FontsOf, func(f, _ theme.FontRoles) { childFamily = f.Body })
				ui.Row().Children(func() {
					ui.Text(sample).Style(s.FontSize(20), s.TextColor(s.RGB(255, 0, 0))).Role(ui.RoleHeading)
				})
			}); err != nil {
				t.Fatal(err)
			}
		})
	}, 500, 150, ui.TesterOptions{ReduceMotion: true})
	if b.child == nil {
		t.Fatal("no styled child")
	}
	parentBounds, _ := parent.Find("Parent font sample")
	parentWidth = parentBounds.W
	child := ui.NewTester(b.child.view, 500, 150)
	measure := func() float32 {
		bounds, _ := child.Find(sample)
		return bounds.W
	}
	childWidth = measure()
	t.Logf("native public measurement: parent family=%q width=%g child family=%q width=%g", family.Peek(), parentWidth, childFamily, childWidth)
	if childFamily != "monospace" || math.Abs(float64(parentWidth-childWidth)) > .1 {
		t.Errorf("styled child lost the native body family")
	}
	parent.Frame()
	parent.Frame()
	b.child.invalidates = 0
	family.Set("Georgia")
	parent.Frame()
	parentBounds, _ = parent.Find("Parent font sample")
	parentWidth = parentBounds.W
	child.Frame()
	childWidth = measure()
	t.Logf("font-only update: invalidates=%d parent width=%g child family=%q width=%g", b.child.invalidates, parentWidth, childFamily, childWidth)
	if b.child.invalidates != 1 || childFamily != "Georgia" || math.Abs(float64(parentWidth-childWidth)) > .1 {
		t.Errorf("font-only update did not refresh the existing child")
	}
}

func TestPublicNativeFlyoutKeepsPlatformFont(t *testing.T) {
	b := &fontProbeBackend{}
	host := desktop.NewHostWithBackend(b)
	open := ui.NewSignal(true)
	fonts := theme.FontRoles{Body: "monospace", Heading: "Georgia"}
	controller := theme.Controller{Fonts: &fonts}
	var actual theme.FontRoles
	parent := ui.NewTester(func() {
		controller.Apply()

		anchor := ui.Button("Open platform font probe")
		if err := desktop.NativePopover(host, "native-font", anchor, open, desktop.PopoverProps{ManualTrigger: true}, func() {
			actual = theme.FontsOf()
			ui.Text("Native family")
		}); err != nil {
			t.Fatal(err)
		}
	}, 500, 150)
	platform := *ui.LightTheme()
	platform.Font = "Georgia"
	child := ui.NewTester(func() { c := ui.Current(); c.SetTheme(&platform); b.child.view() }, 400, 150)
	if actual != (theme.FontRoles{Body: "Georgia", Heading: theme.FontInherit}) {
		t.Fatalf("NativePopover inherited styled parent roles: %+v", actual)
	}
	fonts.Body, fonts.Heading = "Georgia", "monospace"
	parent.Frame()
	child.Frame()
	if actual != (theme.FontRoles{Body: "Georgia", Heading: theme.FontInherit}) {
		t.Fatal("live styled font changes replaced native theme")
	}
}
