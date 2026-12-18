package desktop

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestNativeFlyoutSkipsDismissInterceptorDuringQuit(t *testing.T) {
	var surface nativeSurface
	calls := 0
	surface.SetDismissHandler(func() bool {
		calls++
		return true
	})
	quit := &mygo.CloseEvent{Quitting: true}
	surface.onClose(quit)
	if quit.DefaultPrevented() || calls != 0 {
		t.Fatal("application quit went through the flyout's dismissal policy")
	}
	closeEvent := &mygo.CloseEvent{}
	surface.onClose(closeEvent)
	if !closeEvent.DefaultPrevented() || calls != 1 {
		t.Fatal("ordinary close bypassed the flyout's dismissal policy")
	}
}

func TestNativeFlyoutDecorationsFollowSurfaceStyle(t *testing.T) {
	for _, tc := range []struct {
		name   string
		props  PopoverProps
		styled bool
	}{
		{"styled-popover", PopoverProps{Plain: true}, true},
		{"styled-tooltip", PopoverProps{Plain: true, NonFocusable: true, IgnoreMouseEvents: true, ShowInactive: true}, true},
		{"native-popover", PopoverProps{SystemStyle: true}, false},
		{"native-tooltip", PopoverProps{Plain: true, SystemStyle: true, NonFocusable: true}, false},
		{"native-hover-card", PopoverProps{Plain: true, SystemStyle: true, ShowInactive: true}, false},
		{"system-container", PopoverProps{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec, err := normalize(tc.props, ui.Rect{X: 20, Y: 40, W: 80, H: 30}, 6, ui.LeftToRight, 1)
			if err != nil {
				t.Fatal(err)
			}
			options := nativeFlyoutOptions(nil, spec, func() {})
			wantShadow := runtime.GOOS != "windows" || !tc.styled
			if options.Shadow != wantShadow {
				t.Fatalf("native shadow/outline = %v, want %v on %s", options.Shadow, wantShadow, runtime.GOOS)
			}
			wantRadius := 6
			if tc.props.SystemStyle {
				wantRadius = 0
			}
			if options.CornerRadius != wantRadius {
				t.Fatalf("native window clip radius = %d, want %d", options.CornerRadius, wantRadius)
			}
			if !options.Hidden || options.Focusable == tc.props.NonFocusable {
				t.Fatal("decoration policy changed initial visibility or keyboard ownership")
			}
		})
	}
}
