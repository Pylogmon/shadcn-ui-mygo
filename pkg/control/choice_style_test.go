package control

import (
	"image/color"

	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestChoiceStyleChangeKeepsSwitchFocusAndFitsThumb(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleLuma
	tokens.Background = s.RGB(255, 255, 255)
	tokens.Primary = s.RGB(24, 69, 134)
	themeSource := ui.NewSignal(tokens)
	on, calls := ui.NewSignal(false), 0
	r := ui.NewTester(func() {
		theme.ScopeFrom(themeSource.Get).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(s.RGB(222, 224, 228))).Children(func() {
			Switch(on, SwitchProps{OnCheckedChange: func(bool) { calls++ }}).Label("Power")
		})
	}, 180, 100)
	checkThumb := func(bounds ui.Rect, from, to int) {
		t.Helper()
		img := r.Image()
		for x := 1; x < int(bounds.W)-1; x++ {
			pixel := img.RGBAAt(int(bounds.X)+x, int(bounds.Y+bounds.H/2))
			white := pixel == (color.RGBA{255, 255, 255, 255})
			if x >= from+1 && x < to-1 && !white || (x < from-1 || x > to) && white {
				t.Fatalf("thumb pixels exceed expected range %d..%d at x=%d: %v", from, to, x, pixel)
			}
		}
	}
	checkThumb(choiceAccess(t, r, ui.RoleSwitch, "Power").Bounds, 2, 26)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeySpace)
	r.Advance(35 * time.Millisecond)
	if !on.Get() || calls != 1 || !r.FrameRequested() {
		t.Fatal("Luma did not start animating the real switch")
	}
	sera := *tokens
	sera.Style = theme.StyleSera
	themeSource.Set(&sera)
	r.Frame()
	if !r.Focused("Power") || !choiceAccess(t, r, ui.RoleSwitch, "Power").Checked || calls != 1 {
		t.Fatal("style change disturbed native switch focus or checked state")
	}
	checkThumb(choiceAccess(t, r, ui.RoleSwitch, "Power").Bounds, 17, 31)
	r.SetDirection(ui.RightToLeft)
	checkThumb(choiceAccess(t, r, ui.RoleSwitch, "Power").Bounds, 2, 16)
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("switch animation did not settle in the new geometry")
	}
}

func TestChoiceSeraSelectedRadioUsesForegroundWithoutFill(t *testing.T) {
	tokens := theme.Dark()
	tokens.Style = theme.StyleSera
	tokens.Background = s.RGB(19, 22, 28)
	tokens.Foreground = s.RGB(226, 225, 220)
	tokens.Primary = s.RGB(100, 137, 222)
	selected := ui.NewSignal("one")
	r := ui.NewTester(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Background(tokens.Background)).Children(func() {
			Radio(selected, "one", "", false).Label("One")
		})
	}, 100, 70)
	info := choiceAccess(t, r, ui.RoleRadio, "One")
	if !info.Checked {
		t.Fatal("native radio lost its selected state")
	}
	x, y := int(info.Bounds.X), int(info.Bounds.Y+info.Bounds.H/2)
	img := r.Image()
	for offset, want := range map[int]color.RGBA{
		2: {19, 22, 28, 255},
		9: {226, 225, 220, 255},
	} {
		if got := img.RGBAAt(x+offset, y); got != want {
			t.Errorf("selected Sera radio pixel at x=%d is %v, want %v", offset, got, want)
		}
	}
}
