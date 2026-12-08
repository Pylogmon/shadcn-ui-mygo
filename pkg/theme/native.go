package theme

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FromNative maps the current platform UI theme onto semantic color roles. It
// never loads shadcn palette values or mutates the supplied native theme.
// These aliases let a constrained Go-rendered component retain native colors
// when the OS does not expose an equivalent widget (for example a range grid).
func FromNative(n *ui.Theme) *Tokens {
	if n == nil {
		n = ui.LightTheme()
	}
	font, spacing := n.FontSize, n.Spacing
	if font <= 0 {
		font = 14
	}
	if spacing <= 0 {
		spacing = 4
	}
	dangerText := s.RGB(255, 255, 255)
	if Contrast(n.Danger, s.RGB(0, 0, 0)) > Contrast(n.Danger, dangerText) {
		dangerText = s.RGB(0, 0, 0)
	}
	return &Tokens{
		Dark: n.Dark, Background: n.Background, Foreground: n.Text,
		Card: n.Surface, CardForeground: n.Text, Popover: n.Surface, PopoverForeground: n.Text,
		Primary: n.Accent, PrimaryForeground: n.AccentText,
		Secondary: n.Surface, SecondaryForeground: n.Text, Muted: n.Surface, MutedForeground: n.TextMuted,
		Accent: n.SurfaceHover, AccentForeground: n.Text, Destructive: n.Danger, DestructiveForeground: dangerText,
		Border: n.Border, Input: n.Border, Ring: n.Focus,
		Chart1: n.Accent, Chart2: n.Success, Chart3: n.Warning, Chart4: n.Danger, Chart5: n.TextMuted,
		Sidebar: n.Surface, SidebarForeground: n.Text, SidebarPrimary: n.Accent, SidebarPrimaryForeground: n.AccentText,
		SidebarAccent: n.SurfaceHover, SidebarAccentForeground: n.Text, SidebarBorder: n.Border, SidebarRing: n.Focus,
		Radius: n.Radius, FontSize: font, Spacing: spacing,
	}
}

// NativeScope uses platform colors and metrics and hides MyGo's focus rings.
// Semantic tokens let components paint their own rings inside the scope.
func NativeScope() ui.Element {
	native := ui.Current().Theme()
	tokens := TokensReader()
	return nativeScopeFrom(func() *ui.Theme { return native }, func() bool { return tokens().DisableFocusRings })
}

// NativeScopeFrom follows the window's platform theme and the supplied
// component focus-ring preference. Call it at the root of a platform window.
func NativeScopeFrom(disableFocusRings func() bool) ui.Element {
	return nativeScopeFrom(ui.Current().Theme, disableFocusRings)
}

func nativeScopeFrom(readNative func() *ui.Theme, disableFocusRings func() bool) ui.Element {
	c := ui.Current()
	type appearance struct {
		native ui.Theme
		menu   MenuSnapshot
	}
	current := ui.NewMemo(func() appearance {
		base := readNative()
		if base == nil {
			base = ui.LightTheme()
		}
		native := *base
		tokens := FromNative(base)
		if value, ok := metadata.Load(weak.Make(base)); ok && base.Focus == s.Transparent {
			semantic := value.(themeMetadata).tokens
			tokens.Ring, tokens.SidebarRing = semantic.Ring, semantic.SidebarRing
		}
		native.Focus = s.Transparent
		tokens.DisableFocusRings = disableFocusRings()
		menu := MenuSnapshot{
			Color: MenuDefault, Accent: MenuSubtle, Tokens: *tokens, scopeTokens: *tokens,
			Fonts: (FontRoles{Body: native.Font}).Normalized(), textScale: textScale(c),
		}
		return appearance{native, menu}
	})
	readTokens := func() *Tokens {
		tokens := current.Get().menu.Tokens
		return &tokens
	}
	readMenus := func() MenuSnapshot { return current.Get().menu }
	return ui.Themed(func() *ui.Theme {
		next := current.Get()
		remember(&next.native, &next.menu.Tokens)
		metadata.Store(weak.Make(&next.native), themeMetadata{
			tokens: next.menu.Tokens, menu: next.menu, fonts: next.menu.Fonts,
			readTokens: readTokens, readMenus: readMenus,
		})
		return &next.native
	})
}

// NativeAppearanceScope overrides runtime widget defaults inside a transparent
// container while retaining the current semantic tokens, font and menu roles.
// The configuration may read live bindings while its children stay mounted.
func NativeAppearanceScope(configure func(*ui.Theme)) ui.Element {
	base := ui.Untrack(ui.Current().Theme)
	if base == nil {
		base = ui.LightTheme()
	}
	tokens, fonts := TokensReader(), FontRolesReader()
	menus := MenuSource()
	if menus == nil {
		snapshot := MenuOf()
		menus = func() MenuSnapshot { return snapshot }
	}
	configured := ui.NewMemoFunc(func() ui.Theme {
		native := *base
		native.Font = fonts().Body
		configure(&native)
		native.Focus = s.Transparent
		return native
	}, nil)
	readFonts := func() FontRoles {
		roles := fonts()
		roles.Body = configured.Get().Font
		return roles
	}
	return ui.Themed(func() *ui.Theme {
		native := configured.Get()
		current := tokens()
		remember(&native, current)
		metadata.Store(weak.Make(&native), themeMetadata{
			tokens: *current, menu: menus(), fonts: readFonts(),
			readTokens: tokens, readMenus: menus, readFonts: readFonts,
		})
		return &native
	}).Style(s.Background(s.Transparent))
}
