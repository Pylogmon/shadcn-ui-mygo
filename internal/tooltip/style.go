package tooltip

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const (
	BubblePaddingX = 12
	bubblePaddingY = 6
	bubbleGap      = 6
	bubbleFont     = 12
)

// Profile contains the style-specific radii and arrow placement. Bubble and
// key radii multiply the theme's base radius, while arrow values are in DIPs.
type Profile struct {
	BubbleRadius, KeyRadius float32
	ArrowRadius, ArrowInset float32
}

func ProfileOf(t *theme.Tokens) Profile {
	switch t.Style.Normalized() {
	case theme.StyleLyra, theme.StyleSera:
		return Profile{}
	case theme.StyleMaia:
		return Profile{BubbleRadius: 1.8, KeyRadius: 2.6, ArrowRadius: 2, ArrowInset: 1.5}
	case theme.StyleLuma, theme.StyleRhea:
		return Profile{BubbleRadius: 1.4, KeyRadius: 1, ArrowRadius: 2, ArrowInset: 1.5}
	default:
		return Profile{BubbleRadius: .8, KeyRadius: .6, ArrowRadius: 2}
	}
}

type keycapsKey struct{}
type keycapsFrame struct{ found bool }

// RegisterKeycap applies the styled Tooltip's descendant keycap rules and
// reports whether the current build is inside its bubble.
func RegisterKeycap(c *ui.Context) bool {
	frame := *ui.Local(c.Root(), keycapsKey{}, func() *keycapsFrame { return nil })
	if frame == nil {
		return false
	}
	frame.found = true
	return true
}

// Bubble draws the inverse surface and establishes keycap styling only for
// the supplied content. The scope holds no elements beyond the current build.
func Bubble(c *ui.Context, panel ui.Element, content func()) {
	t := theme.TokensOf(c)
	profile := ProfileOf(t)
	panel.Padding(bubblePaddingY, BubblePaddingX).Gap(bubbleGap).Radius(t.Radius * profile.BubbleRadius).
		Background(t.Foreground).TextColor(t.Background).
		FontSize(theme.ControlFontSize(c, bubbleFont, 0)).LineHeight(4.0 / 3.0)
	panel.Children(func() {
		scope := ui.Local(c.Root(), keycapsKey{}, func() *keycapsFrame { return nil })
		previous := *scope
		frame := keycapsFrame{}
		*scope = &frame
		defer func() { *scope = previous }()
		content()
		if frame.found {
			// The fixed CSS uses physical right padding even in RTL.
			panel.Padding(bubblePaddingY, 6, bubblePaddingY, BubblePaddingX)
		}
	})
}
