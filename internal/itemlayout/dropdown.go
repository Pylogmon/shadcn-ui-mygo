package itemlayout

import "github.com/egoist/mygo/ui"

type dropdownKey struct{}

func dropdown(c *ui.Context) *bool {
	return ui.Local(c.Root(), dropdownKey{}, func() bool { return false })
}

// InDropdown reports whether the current content belongs to a styled dropdown.
func InDropdown(c *ui.Context) bool { return *dropdown(c) }

// WithDropdown marks the current build of custom dropdown row content.
func WithDropdown(c *ui.Context, build func()) {
	scope := dropdown(c)
	previous := *scope
	*scope = true
	defer func() { *scope = previous }()
	build()
}
