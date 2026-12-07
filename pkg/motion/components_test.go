package motion_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestComponentsApplyReducedMotionDuringRunningFeedback(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			tokens := theme.Light()
			if dark {
				tokens = theme.Dark()
			}
			invalid, selected, page := ui.NewSignal(false), ui.NewSignal(0), ui.NewSignal(1)
			text, code := ui.NewSignal("Value"), ui.NewSignal("1234")
			view := func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
						ui.DynamicOn(invalid.Get, func(invalid bool) {
							buttonProps, badgeProps := control.ButtonProps{}, display.BadgeProps{}
							if invalid {
								buttonProps = control.ButtonProps{Variant: control.Soft, Color: &tokens.Destructive}
								badgeProps = display.BadgeProps{Variant: display.BadgeSoft, Color: &tokens.Destructive}
							}
							control.Button("Action", buttonProps)
							display.BadgeWith("Status", badgeProps)
							control.Input(text, control.InputProps{Label: "Name", Invalid: invalid})
							control.InputOTP(code, control.InputOTPProps{Length: 4, Invalid: invalid})
						})
						navigation.Tabs(selected, navigation.TabsProps{Variant: navigation.TabsLine, Items: []navigation.TabItem{{Label: "First"}, {Label: "Second"}}}, nil)
						navigation.PaginationWith(page, navigation.PaginationProps{Pages: 3})
					})
				})
			}
			r := ui.NewTester(view, 500, 380)
			invalid.Set(true)
			selected.Set(1)
			page.Set(2)
			r.Frame()
			r.Advance(30 * time.Millisecond)
			if !r.FrameRequested() {
				t.Fatal("component feedback did not begin animating")
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			reference := ui.NewTesterWith(view, 500, 380, ui.TesterOptions{ReduceMotion: true})
			if !bytes.Equal(r.Image().Pix, reference.Image().Pix) {
				t.Fatal("running components did not immediately match their static reduced-motion rendering")
			}
			if r.FrameRequested() {
				t.Fatal("running component feedback kept scheduling reduced-motion frames")
			}
			r.SetPreferences(ui.Preferences{})
			invalid.Set(false)
			selected.Set(0)
			page.Set(1)
			r.Frame()
			if !r.FrameRequested() {
				t.Fatal("component feedback did not resume after restoring animation")
			}
			r.Advance(time.Second)
			if r.FrameRequested() {
				t.Fatal("restored component feedback did not settle")
			}
		})
	}
}
