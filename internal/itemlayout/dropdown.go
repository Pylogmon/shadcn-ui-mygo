package itemlayout

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

var dropdownContexts sync.Map // map[*ui.Context]struct{}

// InDropdown reports whether the current content belongs to a styled dropdown.
func InDropdown() bool {
	_, ok := dropdownContexts.Load(ui.Current())
	return ok
}

// WithDropdown scopes the construction of custom dropdown row content.
func WithDropdown(build func()) {
	c := ui.Current()
	if _, nested := dropdownContexts.LoadOrStore(c, struct{}{}); !nested {
		defer dropdownContexts.Delete(c)
	}
	build()
}
