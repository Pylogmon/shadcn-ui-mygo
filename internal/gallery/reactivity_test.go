package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
)

func TestGalleryPagesMountWithoutReactiveDiagnostics(t *testing.T) {
	for _, mode := range []string{"in-window", "desktop"} {
		for _, page := range pages {
			t.Run(mode+"/"+page.Key, func(t *testing.T) {
				state := New()
				state.Page = page.Key
				if mode == "desktop" {
					state.Popovers = desktop.NewHostWithBackend(&creatorPopupBackend{})
				}
				view := ui.NewTester(state.View, 1280, 900)
				view.Resize(500, 720)
				view.Frame()
				for _, diagnostic := range []struct {
					name  string
					sites []string
				}{
					{"signal reads outside bindings", view.Untracked()},
					{"signal writes in view construction", view.OwnedWrites()},
					{"watches without dependencies", view.StaticEffects()},
				} {
					if len(diagnostic.sites) != 0 {
						sites := slices.Clone(diagnostic.sites)
						slices.Sort(sites)
						t.Errorf("%s: %v", diagnostic.name, slices.Compact(sites))
					}
				}
			})
		}
	}
}
