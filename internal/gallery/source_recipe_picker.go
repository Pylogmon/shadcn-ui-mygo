package gallery

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

type sourceRecipePicker struct {
	recipe, language *ui.Signal[string]
	popupError       string
	native           bool
	nativeSource     func() bool
	pickerMount      uint64
	translated       func(string) bool
}

func (p *sourceRecipePicker) view(h *desktop.Host, native bool, key, title, configuration, language string, recipes []control.Option, draw func(), extraMenus ...string) {
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr(title)}, display.CardSlots{
		Title: tr(title),
		Content: func() {
			p.content(h, native, key, configuration, language, recipes, draw)
		},
	})
}

func (p *sourceRecipePicker) content(h *desktop.Host, native bool, key, configuration, language string, recipes []control.Option, draw func()) {
	if p.recipe == nil {
		p.recipe = ui.NewSignal("demo")
	}
	if p.language == nil {
		p.language = ui.NewSignal("ar")
	}
	recipe, locale := p.recipe, p.language
	p.native = native
	window := ui.Current()
	translated := p.translated
	if translated == nil {
		translated = func(recipe string) bool { return recipe == "rtl" }
	}
	type chooser struct {
		locale string
		native bool
	}
	ui.DynamicOn(func() chooser {
		mode := native
		if p.nativeSource != nil {
			mode = p.nativeSource()
		}
		return chooser{window.Locale(), mode}
	}, func(value chooser) {
		p.native = value.native
		// The replacement picker can mount before its predecessor is released.
		p.pickerMount++
		popupKey := key + "-" + strconv.FormatUint(p.pickerMount, 10)
		p.choose(h, popupKey+"-config", recipe, configuration, recipes)
		if language != "" {
			ui.Show(func() bool { return translated(recipe.Get()) }, func() {
				p.choose(h, popupKey+"-language", locale, language, statusLanguages())
			})
		}
	})
	type selection struct{ recipe, language, windowLocale string }
	ui.DynamicOn(func() selection {
		current := selection{recipe: recipe.Get(), windowLocale: window.Locale()}
		if language != "" && translated(current.recipe) {
			current.language = locale.Get()
		}
		return current
	}, func(current selection) {
		body := ui.Column().Key(current.recipe).Style(s.Width(s.Fill), s.MinWidth(0))
		if current.language != "" {
			body.Direction(childDirection(current.language))
		}
		body.Children(draw)
	})
	if p.popupError != "" {
		ui.Text(p.popupError).Role(ui.RoleAlert)
	}
}

func (p *sourceRecipePicker) choose(h *desktop.Host, key string, value *ui.Signal[string], label string, options []control.Option) ui.Element {
	props := control.SelectProps{Label: tr(label), Options: localizedOptions(options)}
	if p.native {
		return control.NativeSelect(value, props)
	}
	element, err := previewSelect(h, key, value, props)
	if err != nil {
		p.popupError = err.Error()
	}
	return element
}

// previewSelect uses the in-window chooser when the preview runs without an
// independent popup host, including the headless Gallery and web builds.
func previewSelect(host *desktop.Host, key string, value *ui.Signal[string], props control.SelectProps) (ui.Element, error) {
	if host == nil && desktop.HostOf() == nil {
		return control.Select(value, props), nil
	}
	return desktop.Select(host, key, value, props)
}

func recipeStatus(source func() string, role ui.AccessRole, attrs ...s.Attr) {
	window := ui.Current()
	read := func() string { return messages.Format(window.Locale(), source(), nil) }
	ui.Show(func() bool { return source() != "" }, func() {
		ui.Text(read).Label(read).Role(role).Style(attrs...)
	})
}
