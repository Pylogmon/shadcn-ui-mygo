package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/gallery"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestGalleryPreferencesRestoreEditsAndHistoryActions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gallery", "design.json")
	state := persistentGalleryState(path)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("opening with defaults wrote a preferences file: %v", err)
	}
	settings := gallery.DefaultPreset()
	settings.Appearance, settings.Base, settings.Accent, settings.Chart = theme.DarkMode, "stone", "blue", "rose"
	settings.BodyFont, settings.HeadingFont, settings.Radius = "mono", "serif", 0
	settings.ReduceMotion, settings.NativeMenus = true, true
	settings.MenuColor, settings.MenuAccent = theme.MenuInverted, theme.MenuBold
	if err := state.ImportPreset(settings.JSON()); err != nil {
		t.Fatal(err)
	}
	checkRestart := func(want gallery.Preset) {
		t.Helper()
		restarted := persistentGalleryState(path)
		if restarted.Config != want || restarted.Theme.Mode != want.Appearance || restarted.CanUndo() || restarted.CanRedo() {
			t.Fatalf("restarted Gallery did not open at the saved design: %+v", restarted.Config)
		}
		if restarted.Name != nil && restarted.Name.Peek() == "Uncommitted demo draft" {
			t.Fatal("persisted a demo's transient state")
		}
	}
	state.Name = ui.NewSignal("Uncommitted demo draft")
	checkRestart(settings)
	if !state.Undo() {
		t.Fatal("import did not create an undo step")
	}
	checkRestart(gallery.DefaultPreset())
	if !state.Redo() {
		t.Fatal("undo did not create a redo step")
	}
	checkRestart(settings)
	state.Reset()
	checkRestart(gallery.DefaultPreset())
}

func TestGalleryPreferencesRecoverFromInvalidFile(t *testing.T) {
	for label, contents := range map[string]string{
		"truncated":      `{"version": 1,`,
		"future version": strings.Replace(gallery.DefaultPreset().JSON(), `"version": 1`, `"version": 2`, 1),
		"oversized":      strings.Repeat(" ", gallery.MaxPresetBytes+1),
	} {
		t.Run(label, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "gallery.json")
			if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
				t.Fatal(err)
			}
			state := persistentGalleryState(path)
			if state.Config != gallery.DefaultPreset() || state.CanUndo() || state.PresetWarning != presetLoadWarning {
				t.Fatalf("invalid preferences affected startup: %+v", state.Config)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != contents {
				t.Fatalf("startup rewrote the input file: %v", err)
			}
			want := gallery.DefaultPreset()
			if label == "truncated" {
				state.Reset()
			} else {
				want.Appearance = theme.LightMode
				if err := state.ApplyPreset(want); err != nil {
					t.Fatal(err)
				}
			}
			restarted := persistentGalleryState(path)
			if restarted.Config != want || restarted.PresetWarning != "" || state.PresetWarning != "" {
				t.Fatalf("a valid edit did not restore persistence: %+v", restarted.Config)
			}
		})
	}
}

func TestGalleryPreferencesStoredSystemTracksAppearanceChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gallery.json")
	state := persistentGalleryState(path)
	p := state.Config
	p.Accent = "blue"
	if err := state.ApplyPreset(p); err != nil {
		t.Fatal(err)
	}
	state = persistentGalleryState(path)
	r := ui.NewTester(state.View, 1280, 900)
	bar, ok := r.AccessByRole(ui.RoleTabList, "Component previews")
	if !ok {
		t.Fatal("missing Gallery preview tablist")
	}
	x, y := int(bar.Bounds.X+bar.Bounds.W-16), int(bar.Bounds.Y+8)
	r.SetDark(false)
	light := r.Image().RGBAAt(x, y)
	r.SetDark(true)
	if dark := r.Image().RGBAAt(x, y); dark == light || state.Config.Appearance != theme.System {
		t.Fatalf("restored system mode did not update the preview: light=%v dark=%v mode=%s", light, dark, state.Config.Appearance)
	}
	if got := persistentGalleryState(path).Config; got != p {
		t.Fatalf("system theme change replaced the saved preference: %+v", got)
	}
	p.Appearance = theme.LightMode
	if err := state.ApplyPreset(p); err != nil {
		t.Fatal(err)
	}
	state = persistentGalleryState(path)
	r = ui.NewTester(state.View, 1280, 900)
	r.SetDark(true)
	if got := r.Image().RGBAAt(x, y); got != light || state.Config.Appearance != theme.LightMode {
		t.Fatalf("system dark changed the restored explicit light preview: got=%v want=%v", got, light)
	}
}

func TestGalleryPreferencesFailedWriteKeepsTheLiveDesign(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gallery")
	path := filepath.Join(dir, "design.json")
	state := persistentGalleryState(path)
	if err := os.WriteFile(dir, []byte("blocks directory creation"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := state.Config
	settings.Appearance = theme.DarkMode
	if err := state.ApplyPreset(settings); err != nil {
		t.Fatal(err)
	}
	if state.Config != settings || state.PresetWarning != presetSaveWarning {
		t.Fatalf("write failure affected the live design or did not report the error: %+v", state.Config)
	}
	r := ui.NewTester(state.View, 1280, 900)
	r.SetLocale(gallery.LocaleChinese)
	if _, ok := r.AccessByRole(ui.RoleAlert, "无法保存设计更改。"); !ok {
		t.Fatal("accessibility tree is missing the localized storage error")
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	settings.Accent = "blue"
	if err := state.ApplyPreset(settings); err != nil {
		t.Fatal(err)
	}
	if got := persistentGalleryState(path).Config; got != settings || state.PresetWarning != "" {
		t.Fatalf("a later edit did not recover persistence: %+v", got)
	}
}

func TestGalleryPreferencesKeepSnapshotAndLaunchOverridesIsolated(t *testing.T) {
	old, err := mygo.App.Path(mygo.PathAppData)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathAppData, dir)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathAppData, old) })
	saved, err := newGalleryState("", false, false)
	if err != nil {
		t.Fatal(err)
	}
	p := gallery.DefaultPreset()
	p.Accent = "rose"
	if err := saved.ApplyPreset(p); err != nil {
		t.Fatal(err)
	}
	preset := gallery.DefaultPreset()
	preset.Accent, preset.Appearance = "blue", theme.LightMode
	presetPath := filepath.Join(dir, "explicit.json")
	if err := os.WriteFile(presetPath, []byte(preset.JSON()), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, path     string
		dark, snapshot bool
		accent         string
		appearance     theme.Mode
	}{
		{name: "snapshot defaults", snapshot: true, accent: "neutral", appearance: theme.System},
		{name: "dark override", dark: true, accent: "neutral", appearance: theme.DarkMode},
		{name: "explicit preset", path: presetPath, accent: "blue", appearance: theme.LightMode},
		{name: "explicit preset and dark snapshot", path: presetPath, snapshot: true, dark: true, accent: "blue", appearance: theme.DarkMode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state, err := newGalleryState(tc.path, tc.dark, tc.snapshot)
			if err != nil {
				t.Fatal(err)
			}
			ui.NewTester(state.View, 1280, 900)
			if state.Config.Accent != tc.accent || state.Config.Appearance != tc.appearance || state.CanUndo() {
				t.Fatalf("unexpected startup design: %+v", state.Config)
			}
			change := state.Config
			change.Accent = "green"
			if err := state.ApplyPreset(change); err != nil {
				t.Fatal(err)
			}
		})
	}
	state, err := newGalleryState("", false, false)
	if err != nil || state.Config != p {
		t.Fatalf("an override changed the saved design: %v", err)
	}
}
