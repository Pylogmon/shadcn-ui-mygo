package theme

import (
	"fmt"
	"slices"
)

// ButtonStyle selects the fixed shadcn styling for native buttons.
type ButtonStyle string

const (
	ButtonVega ButtonStyle = "vega"
	ButtonNova ButtonStyle = "nova"
	ButtonMaia ButtonStyle = "maia"
	ButtonLyra ButtonStyle = "lyra"
	ButtonMira ButtonStyle = "mira"
	ButtonLuma ButtonStyle = "luma"
	ButtonRhea ButtonStyle = "rhea"
	ButtonSera ButtonStyle = "sera"
)

var buttonStyles = [...]ButtonStyle{ButtonVega, ButtonNova, ButtonMaia, ButtonLyra, ButtonMira, ButtonLuma, ButtonRhea, ButtonSera}

func ButtonStyles() []ButtonStyle { return slices.Clone(buttonStyles[:]) }

func (s ButtonStyle) Normalized() ButtonStyle {
	if !slices.Contains(buttonStyles[:], s) {
		return ButtonVega
	}
	return s
}

func (s ButtonStyle) Validate() error {
	if s != "" && !slices.Contains(buttonStyles[:], s) {
		return fmt.Errorf("unknown button style %q", s)
	}
	return nil
}
