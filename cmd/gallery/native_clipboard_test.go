//go:build gallery_native_e2e

package main

import (
	"os"
	"slices"
	"testing"

	"github.com/pylogmon/shadcn-ui-mygo/internal/gallery"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestNativeGalleryClipboard(t *testing.T) {
	if os.Getenv("SHADCN_GALLERY_CLIPBOARD_TEST") != "1" {
		t.Skip("requires a disposable desktop clipboard")
	}
	preset := gallery.DefaultPreset()
	preset.Base, preset.Chart, preset.BodyFont = "stone", "red", "mono"
	preset.Appearance, preset.ReduceMotion = theme.DarkMode, true
	exportData, _ := writeNativeGalleryPreset(t, preset)
	importData, path := writeNativeGalleryPreset(t, gallery.DefaultPreset())

	press := func(d *nativeGalleryDriver, label string) {
		t.Helper()
		button := d.tree(t).find("button", label)
		if button.ID == "" || slices.Contains(button.States, "offscreen") {
			t.Fatalf("could not find visible %q button", label)
		}
		d.call(t, "act", map[string]any{"window": d.window, "id": button.ID, "action": "press"}, nil)
	}

	exporter := launchNativeGallery(t, exportData)
	exporter.waitForWindow(t)
	press(exporter, "Copy preset")
	if _, ok := exporter.waitForTree(t, func(tree nativeGalleryTree) bool {
		if tree.find("status", "Could not copy preset.").ID != "" {
			t.Fatal("Gallery reported that the clipboard write failed")
		}
		return tree.find("status", "Preset copied").ID != ""
	}); !ok {
		t.Fatal("Gallery did not confirm the clipboard write")
	}

	// Keep the exporter alive while the importer reads the clipboard on X11.
	importer := launchNativeGallery(t, importData)
	importer.waitForWindow(t)
	press(importer, "Open preset")
	if _, ok := importer.waitForTree(t, func(tree nativeGalleryTree) bool {
		return tree.find("dialog", "Open preset").ID != ""
	}); !ok {
		t.Fatal("Gallery did not open the preset dialog")
	}
	press(importer, "Paste clipboard")
	if tree, ok := importer.waitForTree(t, func(tree nativeGalleryTree) bool {
		got, err := gallery.ParsePreset(tree.find("textField", "Preset JSON").Value)
		return err == nil && got == preset
	}); !ok {
		got, err := gallery.ParsePreset(tree.find("textField", "Preset JSON").Value)
		t.Fatalf("the second process did not paste the exported design: %+v, %v", got, err)
	}
	press(importer, "Apply preset")
	if _, ok := importer.waitForTree(t, func(tree nativeGalleryTree) bool {
		return tree.find("dialog", "Open preset").ID == "" && tree.find("status", "Preset applied").ID != ""
	}); !ok {
		t.Fatal("Gallery did not complete the clipboard import")
	}
	saved, err := readGalleryState(path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Config != preset {
		t.Fatalf("Gallery saved %+v after importing, want %+v", saved.Config, preset)
	}
}
