package display_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestPublicShimmerRetainsNativeTextAndStopsOnPreferenceChange(t *testing.T) {
	base := s.RGB(30, 70, 180)
	r := ui.NewTester(func() {
		theme.Apply()
		display.ShimmerText("正在处理 Native text", display.ShimmerTextProps{
			Base: &base, Font: ui.Font{Size: 28},
		}).Style(s.Width(220), s.SingleLine(true), s.Ellipsis("…")).Role(ui.RoleText).Description("Upload title")
	}, 300, 100)
	n, ok := r.AccessByRole(ui.RoleText, "正在处理 Native text")
	if !ok || n.Bounds.W != 220 || n.Description != "Upload title" {
		t.Fatalf("public utility lost native text composition: %+v", n)
	}
	before := append([]byte(nil), r.Image().Pix...)
	r.Advance(500 * time.Millisecond)
	if bytes.Equal(before, r.Image().Pix) || !r.FrameRequested() {
		t.Fatal("public utility did not paint a moving sweep")
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	before = append([]byte(nil), r.Image().Pix...)
	r.Advance(time.Second)
	if !bytes.Equal(before, r.Image().Pix) || r.FrameRequested() {
		t.Fatal("preference change did not stop the public utility")
	}
}
