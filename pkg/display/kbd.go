package display

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/tooltip"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type KbdProps struct {
	// AlignSelf positions the keycap across its parent's axis; zero is Start.
	AlignSelf          s.Alignment
	Label, Description string
	Icon, EndIcon      *ui.SVG
	// Content replaces the key's non-interactive visuals. Give Label for
	// custom content whose meaning cannot be read from key.
	Content func()
	// InTooltip also applies the inverse keycap style in custom tooltip
	// surfaces. desktop.TooltipWith applies it to descendants automatically.
	InTooltip bool
}

type KbdGroupProps struct {
	// AlignSelf positions the whole group across its parent's axis; zero is Start.
	AlignSelf s.Alignment
}

type kbdPart uint8

const (
	kbdVisual kbdPart = iota
	kbdLeading
	kbdText
	kbdTrailing
)

func Kbd(key string) ui.Element { return KbdWith(key, KbdProps{}) }

// KbdWith is an inert, content-sized keycap. It does not install a shortcut;
// the application's native shortcut and its accessible name remain separate.
func KbdWith(key string, p KbdProps) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	fonts := theme.FontRolesReader()
	insideTooltip := tooltip.RegisterKeycap()
	label := p.Label
	if label == "" {
		label = key
	}
	root := ui.Row().Style(s.AlignSelf(max(s.Start, p.AlignSelf)), s.NoShrink(true),
		s.Gap(4), s.Align(s.Center), s.Justify(s.Center), s.FontWeight(500),
		s.Font(func() string {
			family := fonts().Body
			if family == "" {
				return "system-ui"
			}
			return family
		}),
		s.Dynamic(func() s.Attr {
			t := tokens()
			background, foreground := t.Muted, t.MutedForeground
			var height, padding, size, line float32 = 20, 4, 12, 4.0 / 3
			radius := t.RadiusSM()
			switch t.Style.Normalized() {
			case theme.StyleLyra:
				radius = 0
			case theme.StyleSera:
				height, padding, radius = 22, 6, 0
			case theme.StyleLuma:
				height, padding, radius = 22, 6, t.RadiusLG()
			case theme.StyleRhea:
				radius = t.RadiusLG()
			case theme.StyleMira:
				radius, size, line = 2, 10, 1.5
			}
			if p.InTooltip || insideTooltip {
				radius = t.Radius * tooltip.ProfileOf(t).KeyRadius
				alpha := float32(.2)
				if t.Dark {
					alpha = .1
				}
				background, foreground = t.Background.Alpha(alpha), t.Background
			}
			return s.Of(s.Height(height), s.MinWidth(height), s.Padding(0, padding, 0, padding), s.Radius(radius),
				s.Background(background), s.TextColor(foreground), s.FontSize(theme.ControlFontSizeIn(c, size, 0)), s.LineHeight(line))
		}),
	).Role(ui.RoleText).Label(label).Description(p.Description).IgnoreInput(true).FocusRing(false)
	if label == "" {
		root.Role(ui.RoleNone)
	}
	root.Children(func() {
		ui.Row().Key(kbdVisual).Style(s.Gap(4), s.Align(s.Center)).IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true).Children(func() {
			if p.Content != nil {
				p.Content()
				return
			}
			if p.Icon != nil {
				ui.Icon(p.Icon).Key(kbdLeading).Style(s.Width(12), s.Height(12))
			}
			if key != "" {
				ui.Text(key).Key(kbdText).Style(s.SingleLine(true))
			}
			if p.EndIcon != nil {
				ui.Icon(p.EndIcon).Key(kbdTrailing).Style(s.Width(12), s.Height(12))
			}
		})
	})
	return root
}

func KbdGroup(content func()) ui.Element {
	return KbdGroupWith(KbdGroupProps{}, content)
}

// KbdGroupWith configures the outer row independently of its inert keycaps.
func KbdGroupWith(p KbdGroupProps, content func()) ui.Element {
	return ui.Row().Style(s.AlignSelf(max(s.Start, p.AlignSelf)), s.Gap(4), s.Align(s.Center)).Role(ui.RoleNone).Children(func() {
		if content != nil {
			content()
		}
	})
}

// KbdShortcut formats physical modifiers for this native desktop. ui.Cmd is
// already Command on macOS and Control elsewhere; key is the visible key name.
func KbdShortcut(modifiers ui.Modifiers, key string) ui.Element {
	return KbdShortcutWith(modifiers, key, KbdGroupProps{})
}

// KbdShortcutWith adds outer alignment to the platform-formatted shortcut.
func KbdShortcutWith(modifiers ui.Modifiers, key string, p KbdGroupProps) ui.Element {
	return KbdGroupWith(p, func() {
		for _, modifier := range kbdModifiers(modifiers, runtime.GOOS) {
			Kbd(modifier)
		}
		if key != "" {
			Kbd(key)
		}
	})
}

func kbdModifiers(modifiers ui.Modifiers, platform string) []string {
	keys := []struct {
		bit  ui.Modifiers
		name string
	}{{ui.Ctrl, "Ctrl"}, {ui.Alt, "Alt"}, {ui.Shift, "Shift"}, {ui.Super, "Super"}}
	if platform == "darwin" {
		keys = []struct {
			bit  ui.Modifiers
			name string
		}{{ui.Ctrl, "⌃"}, {ui.Alt, "⌥"}, {ui.Shift, "⇧"}, {ui.Super, "⌘"}}
	}
	if platform == "windows" {
		keys[3].name = "Win"
	}
	var result []string
	for _, key := range keys {
		if modifiers&key.bit != 0 {
			result = append(result, key.name)
		}
	}
	return result
}
