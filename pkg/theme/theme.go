package theme

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"sync"
	"weak"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/atomicfile"
)

// Metadata associates an immutable token snapshot with its native theme.
// There is no global current theme: every Context and Themed subtree keeps its
// own identity. Weak keys and cleanup avoid retaining finished windows/themes.
type themeMetadata struct {
	tokens     Tokens
	menu       MenuSnapshot
	fonts      FontRoles
	readFonts  func() FontRoles
	readTokens func() *Tokens
	readMenus  func() MenuSnapshot
}

// Keep the theme and its readers in one allocation. A reader can reach
// the theme through a window context, so both sides of the global index
// must be weak. A pointer to native keeps the entire allocation alive.
type registeredTheme struct {
	native ui.Theme
	data   themeMetadata
}

var metadata sync.Map // map[weak.Pointer[ui.Theme]]weak.Pointer[registeredTheme]

func registerTheme(native ui.Theme, data themeMetadata) *ui.Theme {
	entry := &registeredTheme{native: native, data: data}
	key := weak.Make(&entry.native)
	metadata.Store(key, weak.Make(entry))
	runtime.AddCleanup(entry, func(k weak.Pointer[ui.Theme]) { metadata.Delete(k) }, key)
	return &entry.native
}

func metadataFor(native *ui.Theme) *themeMetadata {
	v, ok := metadata.Load(weak.Make(native))
	if !ok {
		return nil
	}
	entry := v.(weak.Pointer[registeredTheme]).Value()
	runtime.KeepAlive(native)
	if entry == nil {
		return nil
	}
	return &entry.data
}

// Theme maps the semantic palette to MyGo and hides its default focus rings.
func (t *Tokens) Theme() *ui.Theme {
	n := ui.Theme{
		Dark: t.Dark, Background: t.Background, Surface: t.Secondary, SurfaceHover: t.Accent,
		SurfacePressed: Mix(t.Accent, t.Foreground, .08), Border: t.Border, Text: t.Foreground, TextMuted: t.MutedForeground,
		Accent: t.Primary, AccentHover: Mix(t.Primary, t.Background, .1), AccentPressed: Mix(t.Primary, t.Background, .2), AccentText: t.PrimaryForeground,
		InactiveAccent: t.Primary, Danger: t.Destructive, Warning: OKLCH(.769, .188, 70.08), Success: OKLCH(.627, .194, 149.214),
		Selection: t.Primary.Alpha(.25), Focus: style.Transparent, FocusRingWidth: 2, FocusRingOffset: 2,
		Inverse: t.Foreground, InverseText: t.Background, Scrollbar: t.MutedForeground.Alpha(.5), ScrollbarWidth: 6,
		Radius: t.Radius, Spacing: t.Spacing, FontSize: t.FontSize,
	}
	fonts := (FontRoles{Body: n.Font}).Normalized()
	return registerTheme(n, themeMetadata{tokens: *t, menu: MenuSnapshot{Color: MenuDefault, Accent: MenuSubtle, Tokens: *t, scopeTokens: *t, Fonts: fonts}, fonts: fonts})
}

// TokensOf returns a copy of the tokens of the innermost theme. Changing the
// result never changes another widget. Use Scope or Controller to apply edits.
func TokensOf() *Tokens {
	return tokensForTheme(ui.Current().Theme())
}

func tokensForTheme(native *ui.Theme) *Tokens {
	if native != nil {
		if value := metadataFor(native); value != nil {
			t := value.tokens
			return &t
		}
		if native.Dark {
			return Dark()
		}
	}
	return Light()
}

// Scope builds a container with its own complete semantic tokens. Overlays
// opened within its children inherit the same theme through MyGo.
func Scope(t *Tokens) ui.Element { return ui.Themed(menuTheme(t, nil)) }

// ScopeFrom follows a token snapshot supplied by the caller's signals.
func ScopeFrom(read func() *Tokens) ui.Element {
	return menuScopeFrom(read, nil)
}

// MenuScopeFrom follows a live palette and menu appearance.
func MenuScopeFrom(read func() *Tokens, options func() MenuOptions) ui.Element {
	return menuScopeFrom(read, options)
}

// MenuFontScopeFrom updates the palette, menu appearance and font roles
// together while keeping the scope's children mounted.
func MenuFontScopeFrom(read func() *Tokens, options func() MenuOptions, fonts func() FontRoles) ui.Element {
	return liveThemeScope(read, options, fonts)
}

func menuScopeFrom(read func() *Tokens, options func() MenuOptions) ui.Element {
	return liveThemeScope(read, options, fontRolesSource())
}

func liveThemeScope(read func() *Tokens, options func() MenuOptions, fonts func() FontRoles) ui.Element {
	menus := ui.Untrack(MenuOf)
	inherited := MenuSource()
	current := ui.NewMemo(func() Tokens { return *read() })
	tokens := func() *Tokens {
		value := current.Get()
		return &value
	}
	type scopedMenus struct {
		tokens Tokens
		menu   MenuSnapshot
	}
	snapshot := ui.NewMemo(func() scopedMenus {
		var liveOptions []MenuOptions
		if options != nil {
			liveOptions = []MenuOptions{options()}
		}
		base := menus
		if inherited != nil {
			base = inherited()
		}
		root, menu := menuSnapshotFrom(tokens(), base, liveOptions)
		if fonts != nil {
			menu.Fonts = fonts().Normalized()
		}
		return scopedMenus{root, menu}
	})
	readMenus := func() MenuSnapshot { return snapshot.Get().menu }
	return ui.Themed(func() *ui.Theme {
		return ThemeWithMenusFrom(func() *Tokens {
			value := snapshot.Get().tokens
			return &value
		}, readMenus)
	})
}

// TokensSource captures the innermost scope's live token reader, when available.
func TokensSource() func() *Tokens {
	if value := metadataFor(ui.Untrack(ui.Current().Theme)); value != nil {
		return value.readTokens
	}
	return nil
}

// TokensReader captures the active tokens for use in retained style bindings.
func TokensReader() func() *Tokens {
	if read := TokensSource(); read != nil {
		return read
	}
	initial := ui.Untrack(TokensOf)
	return func() *Tokens { return initial }
}

// ThemeWithMenusFrom creates a native theme for a window whose semantic tokens
// and menu appearance are supplied by live bindings. Descendant styles can
// capture the same readers as they are mounted.
func ThemeWithMenusFrom(tokens func() *Tokens, menus func() MenuSnapshot) *ui.Theme {
	native := tokens().ThemeWithMenus(menus())
	m := metadataFor(native)
	m.readTokens, m.readMenus = tokens, menus
	m.readFonts = func() FontRoles { return menus().Fonts }
	return native
}

// MenuScope configures Create menu appearance and its matching inverted palette
// while retaining the ordinary theme for controls outside menu surfaces.
func MenuScope(t *Tokens, menus MenuOptions) ui.Element {
	return ui.Themed(menuTheme(t, []MenuOptions{menus}))
}

// Apply installs the default shadcn palette for the window's appearance.
// Call it when mounting the window view.
func Apply() {
	c := ui.Current()
	if metadataFor(ui.Untrack(c.Theme)) != nil {
		return
	}
	(&Controller{}).Apply()
}

// ReducesMotion reports the active theme's application-level preference.
func ReducesMotion(c *ui.Context) bool {
	value := metadataFor(c.Theme())
	return value != nil && value.tokens.ReduceMotion
}

type Mode string

const (
	System    Mode = "system"
	LightMode Mode = "light"
	DarkMode  Mode = "dark"
)

// Controller is the application's theme configuration. Its zero value
// follows the desktop. Use BindController for configuration changes while a
// window is open.
type Controller struct {
	Mode        Mode        `json:"mode"`
	Preset      string      `json:"preset"`
	MenuColor   MenuColor   `json:"menuColor,omitempty"`
	MenuAccent  MenuAccent  `json:"menuAccent,omitempty"`
	Style       Style       `json:"style,omitempty"`
	ButtonStyle ButtonStyle `json:"buttonStyle,omitempty"`
	// Radius is in DIPs. Zero keeps the theme default; RadiusOverride can
	// explicitly select square corners.
	Radius         float32  `json:"radius,omitempty"`
	RadiusOverride *float32 `json:"radiusOverride,omitempty"`
	ReduceMotion   bool     `json:"reduceMotion,omitempty"`
	// DisableFocusRings hides component focus rings across the theme and its menus.
	DisableFocusRings bool `json:"disableFocusRings,omitempty"`
	// Fonts nil inherits the caller's native roles. Non-nil is an explicit
	// copied configuration; mutations at the same pointer refresh the theme.
	Fonts *FontRoles `json:"fonts,omitempty"`
}

func (s *Controller) Resolve(systemDark bool) *Tokens {
	dark := systemDark
	switch s.Mode {
	case LightMode:
		dark = false
	case DarkMode:
		dark = true
	}
	t := Preset(s.Preset, dark)
	t.Style, t.ButtonStyle = s.Style, s.ButtonStyle
	t.ReduceMotion, t.DisableFocusRings = s.ReduceMotion, s.DisableFocusRings
	if s.Radius > 0 {
		t.Radius = s.Radius
	}
	if s.RadiusOverride != nil {
		t.Radius = max(0, *s.RadiusOverride)
	}
	if (MenuOptions{Color: s.MenuColor, Accent: s.MenuAccent}).Normalized().Accent == MenuBold {
		t.Accent, t.AccentForeground = t.Primary, t.PrimaryForeground
	}
	return t
}

// Apply installs this configuration for the mounted view and follows
// desktop appearance and accessibility preferences.
func (s *Controller) Apply() {
	value := *s
	bindController(func() Controller { return value })
}

// BindController installs a configuration that can be updated by the app's
// handlers. Replace the value in the signal when changing the theme.
func BindController(settings *ui.Signal[Controller]) {
	bindController(settings.Get)
}

func bindController(read func() Controller) {
	c := ui.Current()
	type appearance struct {
		tokens Tokens
		menus  MenuSnapshot
	}
	current := ui.NewSignal(appearance{}).OwnedWrite()
	updateAppearance := func(native *ui.Theme) {
		if m := metadataFor(native); m != nil {
			current.Set(appearance{m.tokens, m.menu})
		}
	}
	readTokens := func() *Tokens {
		t := current.Get().tokens
		return &t
	}
	readMenus := func() MenuSnapshot { return current.Get().menus }
	fonts := ui.Untrack(FontsOf)
	readFonts := func() FontRoles {
		if roles := read().Fonts; roles != nil {
			return roles.Normalized()
		}
		return fonts
	}
	type configuration struct {
		controller  Controller
		fonts       FontRoles
		preferences ui.Preferences
	}
	ui.Watch(func() configuration {
		options := read()
		roles := fonts
		if options.Fonts != nil {
			roles = options.Fonts.Normalized()
		}
		options.Fonts = nil
		return configuration{options, roles, c.Preferences()}
	}, func(next, _ configuration) {
		light := next.controller.nativeTheme(false, next.fonts, next.preferences)
		dark := next.controller.nativeTheme(true, next.fonts, next.preferences)
		for _, native := range []*ui.Theme{light, dark} {
			m := metadataFor(native)
			m.readTokens, m.readMenus = readTokens, readMenus
			m.readFonts = readFonts
		}
		c.SetThemes(light, dark)
		updateAppearance(c.Theme())
		if next.controller.ReduceMotion {
			c.DisableAnimations()
		}
	})
	ui.Watch(c.Theme, func(native, _ *ui.Theme) { updateAppearance(native) })
}

func (s Controller) nativeTheme(systemDark bool, fonts FontRoles, p ui.Preferences) *ui.Theme {
	tokens := s.Resolve(systemDark)
	applyPreferences(tokens, p)
	dark := s
	dark.Mode = DarkMode
	inverted := dark.Resolve(true)
	applyPreferences(inverted, p)
	current := MenuSnapshot{Color: MenuDefault, Accent: MenuSubtle, Fonts: fonts}
	native := menuThemeFrom(tokens, current, []MenuOptions{{
		Color: s.MenuColor, Accent: s.MenuAccent, InvertedTokens: inverted,
	}})
	data := metadataFor(native)
	data.menu.textScale = 1
	if positiveFontSize(p.TextScale) {
		data.menu.textScale = p.TextScale
	}
	return native
}

func applyPreferences(t *Tokens, p ui.Preferences) {
	if positiveFontSize(p.TextScale) {
		t.FontSize *= p.TextScale
	}
	if p.HighContrast {
		t.Border = Mix(t.Border, t.Foreground, .45)
		t.Input = t.Border
		t.MutedForeground = Mix(t.MutedForeground, t.Foreground, .4)
		t.Ring = t.Foreground
		t.SidebarBorder = t.Border
		t.SidebarRing = t.Ring
	}
}

// Toggle chooses the opposite of the currently resolved appearance.
func (s *Controller) Toggle(systemDark bool) {
	if s.Resolve(systemDark).Dark {
		s.Mode = LightMode
	} else {
		s.Mode = DarkMode
	}
}

func (s *Controller) validate() error {
	if err := s.Style.Validate(); err != nil {
		return err
	}
	if err := s.ButtonStyle.Validate(); err != nil {
		return err
	}
	if err := (MenuOptions{Color: s.MenuColor, Accent: s.MenuAccent}).Validate(); err != nil {
		return err
	}
	if s.Mode != "" && s.Mode != System && s.Mode != LightMode && s.Mode != DarkMode {
		return fmt.Errorf("unknown appearance %q", s.Mode)
	}
	if s.Preset != "" {
		known := false
		for _, name := range Presets() {
			if name == s.Preset {
				known = true
			}
		}
		if !known {
			return fmt.Errorf("unknown preset %q", s.Preset)
		}
	}
	validRadius := func(v float32) bool {
		return v >= 0 && v <= 128 && !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
	}
	if !validRadius(s.Radius) || s.RadiusOverride != nil && !validRadius(*s.RadiusOverride) {
		return fmt.Errorf("radius must be between 0 and 128 DIPs")
	}
	return nil
}

// Save atomically replaces a preferences file so interruption cannot leave
// partial JSON. The caller chooses when and where preferences are persisted.
func (s *Controller) Save(path string) error {
	if err := s.validate(); err != nil {
		return err
	}
	saved := *s
	menus := (MenuOptions{Color: s.MenuColor, Accent: s.MenuAccent}).Normalized()
	saved.MenuColor, saved.MenuAccent = menus.Color, menus.Accent
	b, err := json.MarshalIndent(&saved, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(b, '\n'))
}

// Load rejects unknown fields and malformed preferences before changing state.
func (s *Controller) Load(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var next Controller
	d := json.NewDecoder(io.LimitReader(f, 64*1024))
	d.DisallowUnknownFields()
	if err = d.Decode(&next); err != nil {
		return err
	}
	var extra any
	if err = d.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple preferences objects")
		}
		return err
	}
	if err = next.validate(); err != nil {
		return err
	}
	menus := (MenuOptions{Color: next.MenuColor, Accent: next.MenuAccent}).Normalized()
	next.MenuColor, next.MenuAccent = menus.Color, menus.Accent
	*s = next
	return nil
}
