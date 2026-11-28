package display

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func carouselNavigationButton(c *ui.Context, props control.ButtonProps, content func(), vertical, back bool) ui.Element {
	if content != nil {
		props.Icon = nil
	} else if props.Icon == nil && !props.Loading {
		switch {
		case vertical && back:
			props.Icon = outlined.ExpandLess()
		case vertical:
			props.Icon = outlined.ExpandMore()
		case back:
			props.Icon = outlined.ChevronLeft()
		default:
			props.Icon = outlined.ChevronRight()
		}
	}
	button := control.Button(c, "", props)
	if content != nil && !props.Loading {
		button.Children(content)
	}
	tokens := theme.TokensOf(c)
	switch tokens.Style.Normalized() {
	case theme.StyleLyra, theme.StyleSera:
		// These styles use the underlying Button corner treatment.
	case theme.StyleRhea:
		button.Radius(tokens.Radius * 1.8)
	default:
		button.Radius(999)
	}
	return button
}
