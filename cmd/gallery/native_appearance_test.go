//go:build gallery_native_e2e

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo"
	"github.com/pylogmon/shadcn-ui-mygo/internal/gallery"
)

const nativeAppearanceMenu = "SHADCN_GALLERY_TEST_APPEARANCE_MENU"

func installNativeAppearanceMenu() {
	// The test changes the child application's effective appearance.
	mygo.Theme.SetSource(mygo.ThemeLight)
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: "Verification",
			Submenu: []*mygo.MenuItem{
				{Label: "Light appearance", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.Theme.SetSource(mygo.ThemeLight) }},
				{Label: "Dark appearance", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.Theme.SetSource(mygo.ThemeDark) }},
			},
		},
	}))
}

func TestNativeGallerySystemAppearance(t *testing.T) {
	t.Setenv(nativeAppearanceMenu, "1")
	preset := gallery.DefaultPreset()
	preset.ReduceMotion = true
	appData, path := writeNativeGalleryPreset(t, preset)
	d := launchNativeGallery(t, appData)
	d.waitForWindow(t)

	check := func(mode string, dark bool) {
		t.Helper()
		if got := d.tree(t).find("comboBox", "Appearance").Value; got != mode {
			t.Fatalf("Gallery reports appearance %q, want %q", got, mode)
		}
		want := preset.Tokens(dark).Card
		if got := d.previewBackground(t); got != (color.NRGBA{R: want.R, G: want.G, B: want.B, A: want.A}) {
			t.Fatalf("painted preview color in %s mode dark=%t is %v, want %v", mode, dark, got, want)
		}
	}
	chooseAppearance := func(item string) {
		t.Helper()
		d.call(t, "menu", map[string]any{"window": d.window, "path": []string{"Verification", item}}, nil)
		d.idle(t)
	}

	check("System", false)
	chooseAppearance("Dark appearance")
	check("System", true)
	chooseAppearance("Light appearance")
	check("System", false)
	if data, err := os.ReadFile(path); err != nil || string(data) != preset.JSON() {
		t.Fatalf("effective appearance changed the saved System preset: %v", err)
	}

	button := d.tree(t).find("button", "Toggle theme")
	if button.ID == "" {
		t.Fatal("Gallery theme toggle is missing")
	}
	d.call(t, "act", map[string]any{"window": d.window, "id": button.ID, "action": "press"}, nil)
	d.idle(t)
	check("Dark", true)
	chooseAppearance("Dark appearance")
	chooseAppearance("Light appearance")
	check("Dark", true)
}

func (d *nativeGalleryDriver) previewBackground(t *testing.T) color.NRGBA {
	t.Helper()
	tabs := d.tree(t).find("tabList", "Component previews")
	if tabs.ID == "" || tabs.Bounds.Width < 40 || tabs.Bounds.Height < 16 {
		t.Fatal("Gallery preview tabs are missing or clipped")
	}
	var content nativeGalleryRect
	for _, window := range d.windows(t) {
		if window.ID == d.window {
			content = window.ContentBounds
			break
		}
	}
	if content.Width <= 0 || content.Height <= 0 {
		t.Fatal("Gallery native window has no content size")
	}
	var capture struct{ PNG []byte }
	d.call(t, "capture", map[string]int{"window": d.window}, &capture)
	img, err := png.Decode(bytes.NewReader(capture.PNG))
	if err != nil {
		t.Fatalf("read the painted Gallery frame: %v", err)
	}
	// Sample the tab strip above the text and inside the rounded corner.
	bounds := img.Bounds()
	point := image.Pt(
		bounds.Min.X+int((tabs.Bounds.X+20)*float64(bounds.Dx())/content.Width),
		bounds.Min.Y+int((tabs.Bounds.Y+8)*float64(bounds.Dy())/content.Height),
	)
	if !point.In(bounds) {
		t.Fatalf("preview sample is outside the native frame: %v", point)
	}
	return color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
}
