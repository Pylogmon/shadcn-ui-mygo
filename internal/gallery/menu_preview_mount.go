package gallery

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type menuPreviewMount struct {
	serial uint64
	keys   map[string]string
}

// Reactive branches can mount their replacements before the old popup owner
// cleans up. Give each mounted owner its own host key.
func (m *menuPreviewMount) next(key string) string {
	if m.keys == nil {
		m.keys = make(map[string]string)
	}
	m.serial++
	m.keys[key] = key + "-" + strconv.FormatUint(m.serial, 10)
	return m.keys[key]
}

func (m *menuPreviewMount) current(key string) string { return m.keys[key] }

type menuPreviewSelection struct {
	recipe, language, locale string
}

func menuPreviewSelected(recipe, language *ui.Signal[string], locale func() string) menuPreviewSelection {
	selection := menuPreviewSelection{recipe: recipe.Get(), locale: locale()}
	if selection.recipe == "rtl" {
		selection.language = language.Get()
	}
	return selection
}

func menuPreviewStatus(version *ui.Signal[uint64], read func() string, empty string) {
	current := func() string {
		version.Get()
		if value := read(); value != "" {
			return value
		}
		return empty
	}
	ui.Show(func() bool { return current() != "" }, func() {
		ui.Text(current).Style(style.FontSize(13)).Role(ui.RoleStatus).Label(current)
	})
}
