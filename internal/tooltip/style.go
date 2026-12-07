package tooltip

import (
	"sync"

	s "github.com/egoist/mygo/style"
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

var keycaps sync.Map // map[*ui.Context]*keycapsFrame
type keycapsFrame struct{ found bool }

// RegisterKeycap applies the styled Tooltip's descendant keycap rules and
// reports whether the current build is inside its bubble.
func RegisterKeycap() bool {
	frame, ok := keycaps.Load(ui.Current())
	if !ok {
		return false
	}
	frame.(*keycapsFrame).found = true
	return true
}

// Bubble draws the inverse surface and establishes keycap styling only for
// the supplied content. The scope holds no elements beyond the current build.
func Bubble(panel ui.Element, content func()) {
	c := ui.Current()
	tokens := theme.TokensReader()
	panel.Style(s.Padding(bubblePaddingY, BubblePaddingX), s.Gap(bubbleGap), s.LineHeight(4.0/3.0), s.Dynamic(func() s.Attr {
		t := tokens()
		profile := ProfileOf(t)
		return s.Of(s.Radius(t.Radius*profile.BubbleRadius), s.Background(t.Foreground), s.TextColor(t.Background), s.FontSize(theme.ControlFontSizeIn(c, bubbleFont, 0)))
	}))
	panel.Children(func() {
		frame := keycapsFrame{}
		previous, nested := keycaps.Swap(c, &frame)
		defer func() {
			if nested {
				keycaps.Store(c, previous)
			} else {
				keycaps.Delete(c)
			}
		}()
		content()
		if frame.found {
			// The fixed CSS uses physical right padding even in RTL.
			panel.Style(s.Padding(bubblePaddingY, 6, bubblePaddingY, BubblePaddingX))
		}
	})
}
