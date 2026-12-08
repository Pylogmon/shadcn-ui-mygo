package theme

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	// FontInherit makes headings follow the body role. It is not a body family.
	FontInherit = "inherit"
	// FontSystem explicitly selects the native interface font. An empty Body
	// also selects it; an empty Heading instead means FontInherit.
	FontSystem = "system"
)

// FontRoles contains native family names or comma-separated fallback lists,
// not asset/catalog identifiers. The zero value keeps native defaults: system
// body and inherited headings. Values are copied across scopes and windows.
// Registration of optional font files remains an application/asset concern.
type FontRoles struct {
	Body, Heading string
}

func (f FontRoles) Normalized() FontRoles {
	if f.Body == FontSystem {
		f.Body = ""
	}
	if f.Heading == "" {
		f.Heading = FontInherit
	}
	return f
}

// HeadingFamily resolves the heading role to a native family list. StyleHeading
// additionally preserves ordinary ancestor inheritance for FontInherit.
func (f FontRoles) HeadingFamily() string {
	f = f.Normalized()
	if f.Heading == FontInherit {
		return f.Body
	}
	if f.Heading == FontSystem {
		return ""
	}
	return f.Heading
}

// FontsOf reads the innermost role snapshot. Body always reflects the actual
// native Theme.Font, including applications that set that public field directly.
// MyGo has no public computed-font getter for arbitrary ancestor .Font calls;
// use FontScope or Theme.Font when a family must cross a window boundary.
func FontsOf() FontRoles {
	c := ui.Current()
	f := FontRoles{}.Normalized()
	if native := c.Theme(); native != nil {
		if value, ok := metadata.Load(weak.Make(native)); ok {
			f = value.(themeMetadata).fonts.Normalized()
		}
		f.Body = native.Font
	}
	return f
}

func fontRolesSource() func() FontRoles {
	if value, ok := metadata.Load(weak.Make(ui.Untrack(ui.Current().Theme))); ok {
		return value.(themeMetadata).readFonts
	}
	return nil
}

// FontRolesReader captures the active font roles for a retained style binding.
func FontRolesReader() func() FontRoles {
	if read := fontRolesSource(); read != nil {
		return read
	}
	fonts := ui.Untrack(FontsOf)
	return func() FontRoles { return fonts }
}

// FontScope changes only font roles, retaining all native theme properties and
// menu/color metadata. Body is explicit (empty means system); to change only
// headings, copy FontsOf(), change Heading, and pass the result here. Children
// inherit the body; leaving the scope restores its parent's roles.
func FontScope(fonts FontRoles) ui.Element {
	build := fontThemeBuilder()
	return ui.Themed(build(fonts, nil))
}

// BindFontScope changes font roles while keeping the scope's children mounted.
func BindFontScope(fonts *ui.Signal[FontRoles]) ui.Element {
	build := fontThemeBuilder()
	return ui.Themed(func() *ui.Theme { return build(fonts.Get(), fonts.Get) })
}

func fontThemeBuilder() func(FontRoles, func() FontRoles) *ui.Theme {
	c := ui.Current()
	base := c.Theme()
	if base == nil {
		base = ui.LightTheme()
	}
	tokens, menu := TokensReader(), ui.Untrack(MenuOf)
	readMenus := MenuSource()
	return func(fonts FontRoles, read func() FontRoles) *ui.Theme {
		fonts = fonts.Normalized()
		native := *base
		native.Font = fonts.Body
		currentTokens := tokens()
		remember(&native, currentTokens)
		menuWithFonts := func() MenuSnapshot {
			current := menu
			if readMenus != nil {
				current = readMenus()
			}
			current.Fonts = fonts
			if read != nil {
				current.Fonts = read().Normalized()
			}
			return current
		}
		metadata.Store(weak.Make(&native), themeMetadata{
			tokens: *currentTokens, menu: menuWithFonts(), fonts: fonts,
			readFonts: read, readTokens: tokens, readMenus: menuWithFonts,
		})
		return &native
	}
}

// StyleHeading applies the source cn-font-heading role to an existing title.
// Inherit leaves its native ancestor font untouched, preserving old defaults
// and local .Font composition; an explicit role also works for FontSystem.
func StyleHeading(e ui.Element) ui.Element {
	if read := fontRolesSource(); read != nil {
		return e.Style(s.Dynamic(func() s.Attr { return headingFont(read()) }))
	}
	return e.Style(headingFont(FontsOf()))
}

func headingFont(fonts FontRoles) s.Attr {
	switch fonts.Normalized().Heading {
	case FontInherit:
		return s.Of()
	case FontSystem:
		return s.Font("system-ui")
	default:
		return s.Font(fonts.Heading)
	}
}
