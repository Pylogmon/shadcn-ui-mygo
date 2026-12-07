// Package chartcatalog shares fixed shadcn source examples across Gallery and
// runnable native apps. Rendering uses only public kit/native APIs.
package chartcatalog

import "github.com/egoist/mygo/ui"

type Options struct {
	Selected, SelectedSeries *ui.Signal[int]
	Animate                  bool
	Range, Series, Month     string
}
