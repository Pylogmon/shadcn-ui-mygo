package gallery

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestGalleryAssetFingerprints(t *testing.T) {
	type fingerprint struct {
		SHA256  string
		GitBlob string
	}
	raw, err := os.ReadFile("asset-fingerprints.json")
	if err != nil {
		t.Fatal(err)
	}
	var fingerprints map[string]fingerprint
	if err := json.Unmarshal(raw, &fingerprints); err != nil {
		t.Fatal(err)
	}

	raw, err = os.ReadFile("scroll-area-assets/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var scroll struct {
		Images []struct {
			File string
			fingerprint
		}
	}
	if err := json.Unmarshal(raw, &scroll); err != nil {
		t.Fatal(err)
	}
	for _, asset := range scroll.Images {
		fingerprints["scroll-area-assets/"+asset.File] = asset.fingerprint
	}

	paths, err := filepath.Glob("*-assets/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		switch filepath.Ext(path) {
		case ".jpg", ".png":
			if _, ok := fingerprints[filepath.ToSlash(path)]; !ok {
				t.Errorf("missing fingerprint for %s", path)
			}
		}
	}
	for path, want := range fingerprints {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(filepath.FromSlash(path))
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != want.SHA256 {
				t.Errorf("SHA-256 = %s, want %s", got, want.SHA256)
			}
			if want.GitBlob != "" {
				hash := sha1.New()
				fmt.Fprintf(hash, "blob %d\x00", len(data))
				hash.Write(data)
				if got := fmt.Sprintf("%x", hash.Sum(nil)); got != want.GitBlob {
					t.Errorf("Git blob = %s, want %s", got, want.GitBlob)
				}
			}
		})
	}
}
