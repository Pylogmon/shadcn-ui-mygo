package theme

import (
	"fmt"
	"slices"
)

// Style selects a fixed shadcn appearance profile for styled controls.
type Style string

const (
	StyleVega Style = "vega"
	StyleNova Style = "nova"
	StyleMaia Style = "maia"
	StyleLyra Style = "lyra"
	StyleMira Style = "mira"
	StyleLuma Style = "luma"
	StyleRhea Style = "rhea"
	StyleSera Style = "sera"
)

// ButtonStyle is the style type used by the button-specific override.
type ButtonStyle = Style

const (
	ButtonVega = StyleVega
	ButtonNova = StyleNova
	ButtonMaia = StyleMaia
	ButtonLyra = StyleLyra
	ButtonMira = StyleMira
	ButtonLuma = StyleLuma
	ButtonRhea = StyleRhea
	ButtonSera = StyleSera
)

var styles = [...]Style{StyleVega, StyleNova, StyleMaia, StyleLyra, StyleMira, StyleLuma, StyleRhea, StyleSera}

func Styles() []Style { return slices.Clone(styles[:]) }

func ButtonStyles() []ButtonStyle { return Styles() }

func (s Style) Normalized() Style {
	if !slices.Contains(styles[:], s) {
		return StyleVega
	}
	return s
}

func (s Style) Validate() error {
	if s != "" && !slices.Contains(styles[:], s) {
		return fmt.Errorf("unknown style %q", s)
	}
	return nil
}

// EffectiveButtonStyle resolves the explicit button override before Style.
func (t *Tokens) EffectiveButtonStyle() ButtonStyle {
	if t.ButtonStyle != "" {
		return t.ButtonStyle.Normalized()
	}
	return t.Style.Normalized()
}
