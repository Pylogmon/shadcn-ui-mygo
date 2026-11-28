package main

import (
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/pylogmon/shadcn-ui-mygo/internal/atomicfile"
	"github.com/pylogmon/shadcn-ui-mygo/internal/gallery"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const presetLoadWarning = "Could not open your saved design. Using defaults."
const presetSaveWarning = "Could not save your design changes."

func newGalleryState(presetPath string, dark, isolated bool) (*gallery.State, error) {
	var state *gallery.State
	switch {
	case presetPath != "":
		loaded, err := readGalleryState(presetPath)
		if err != nil {
			return nil, err
		}
		state = loaded
	case dark || isolated:
		state = gallery.New()
	default:
		dir, err := mygo.App.Path(mygo.PathAppData)
		if err != nil {
			log.Printf("could not locate Gallery design preferences: %v", err)
			state = gallery.New()
			state.PresetWarning = presetLoadWarning
			return state, nil
		}
		state = persistentGalleryState(filepath.Join(dir, "shadcn-ui-mygo", "gallery.json"))
	}
	if dark {
		state.Theme.Mode = theme.DarkMode
	}
	return state, nil
}

func persistentGalleryState(path string) *gallery.State {
	state, err := readGalleryState(path)
	if err != nil {
		state = gallery.New()
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("could not load Gallery design preferences: %v", err)
			state.PresetWarning = presetLoadWarning
		}
	}
	state.OnPresetChange = func(p gallery.Preset) {
		state.PresetWarning = ""
		if err := atomicfile.Write(path, []byte(p.JSON())); err != nil {
			log.Printf("could not save Gallery design preferences: %v", err)
			state.PresetWarning = presetSaveWarning
		}
	}
	return state
}

func readGalleryState(path string) (*gallery.State, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, gallery.MaxPresetBytes+1))
	if err != nil {
		return nil, err
	}
	p, err := gallery.ParsePreset(string(data))
	if err != nil {
		return nil, err
	}
	return gallery.NewWithPreset(p)
}
