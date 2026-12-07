package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func carouselNavigationButton(props control.ButtonProps, content func(), vertical, back func() bool) ui.Element {
	if content != nil {
		props.Icon = nil
		props.IconSource = nil
	} else if props.Icon == nil && props.IconSource == nil {
		props.IconSource = func() *ui.SVG {
			switch {
			case vertical() && back():
				return outlined.ExpandLess()
			case vertical():
				return outlined.ExpandMore()
			case back():
				return outlined.ChevronLeft()
			default:
				return outlined.ChevronRight()
			}
		}
	}
	button := control.Button("", props)
	if content != nil {
		button.Children(func() {
			ui.Show(func() bool { return !props.Loading && (props.LoadingSource == nil || !props.LoadingSource()) }, content)
		})
	}
	tokens := theme.TokensReader()
	button.Style(s.Dynamic(func() s.Attr {
		t := tokens()
		switch t.Style.Normalized() {
		case theme.StyleLyra, theme.StyleSera:
			return s.Of()
		case theme.StyleRhea:
			return s.Radius(t.Radius * 1.8)
		default:
			return s.Radius(999)
		}
	}))
	return button
}
