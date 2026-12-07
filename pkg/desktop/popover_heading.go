package desktop

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var popoverHeadings sync.Map // map[*ui.Context]*popoverHeading
type popoverHeading struct{ title, description string }

func buildPopoverContent(panel ui.Element, nameFromTitle bool, content func()) {
	c := ui.Current()
	heading := &popoverHeading{}
	previous, nested := popoverHeadings.Swap(c, heading)
	defer func() {
		if nested {
			popoverHeadings.Store(c, previous)
		} else {
			popoverHeadings.Delete(c)
		}
	}()
	// Bind before mounting the controls so MyGo describes the panel itself.
	// This internal signal publishes the description collected by the build.
	description := ui.NewSignal("").OwnedWrite()
	panel.Description(description)
	content()
	if nameFromTitle && heading.title != "" {
		panel.Label(heading.title)
	}
	description.Set(heading.description)
}

// PopoverHeader groups the title and description with the current style's gap.
func PopoverHeader() ui.Element {
	tokens := theme.TokensReader()
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(func() float32 {
		return popupstyle.Of(tokens(), popupstyle.Popover).HeaderGap
	}))
}

// PopoverTitle builds a style-aware heading and names the styled Popover
// when it has no explicit Label.
func PopoverTitle(title string) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	visible := func() string {
		if popupstyle.Of(tokens(), popupstyle.Popover).TitleUppercase {
			return cases.Upper(language.Make(c.Locale())).String(title)
		}
		return title
	}
	element := theme.StyleHeading(ui.Text(visible).Label(title).Style(s.Dynamic(func() s.Attr {
		look := popupstyle.Of(tokens(), popupstyle.Popover)
		return s.Of(s.FontSize(theme.ControlFontSizeIn(c, look.TitleFont, 0)), s.LineHeight(look.TitleLine), s.FontWeight(s.Weight(look.TitleWeight)))
	})).Role(ui.RoleHeading).Level(2))
	if value, ok := popoverHeadings.Load(c); ok {
		heading := value.(*popoverHeading)
		if heading.title == "" {
			heading.title = title
		}
	}
	return element
}

// PopoverDescription builds the muted description under a Popover title.
func PopoverDescription(description string) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	element := ui.Text(description).Style(s.Dynamic(func() s.Attr {
		current := tokens()
		look := popupstyle.Of(current, popupstyle.Popover)
		return s.Of(s.TextColor(current.MutedForeground), s.FontSize(theme.ControlFontSizeIn(c, look.Font, 0)), s.LineHeight(look.DescriptionLine), s.Margin(look.DescriptionTop, 0, 0, 0))
	}))
	if value, ok := popoverHeadings.Load(c); ok {
		heading := value.(*popoverHeading)
		if heading.description == "" {
			heading.description = description
		}
	}
	return element
}
