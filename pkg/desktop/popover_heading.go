package desktop

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type popoverHeadingKey struct{}
type popoverHeading struct{ title, description ui.Element }

func buildPopoverContent(c *ui.Context, panel ui.Element, nameFromTitle bool, content func(*ui.Context)) {
	scope := ui.Local(c.Root(), popoverHeadingKey{}, func() *popoverHeading { return nil })
	previous := *scope
	heading := popoverHeading{}
	*scope = &heading
	defer func() { *scope = previous }()
	content(c)
	if nameFromTitle && heading.title.Valid() {
		panel.LabelledBy(heading.title)
	}
	if heading.description.Valid() {
		panel.DescribedBy(heading.description)
	}
}

// PopoverHeader groups the title and description with the current style's gap.
func PopoverHeader(c *ui.Context) ui.Element {
	style := popupstyle.Of(theme.TokensOf(c), popupstyle.Popover)
	return ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(style.HeaderGap)
}

// PopoverTitle builds a style-aware heading and names the styled Popover
// when it has no explicit Label.
func PopoverTitle(c *ui.Context, title string) ui.Element {
	style := popupstyle.Of(theme.TokensOf(c), popupstyle.Popover)
	visible := title
	if style.TitleUppercase {
		visible = cases.Upper(language.Make(c.Locale())).String(title)
	}
	element := theme.StyleHeading(c, ui.Text(c, visible).Label(title).
		FontSize(theme.ControlFontSize(c, style.TitleFont, 0)).LineHeight(style.TitleLine).
		FontWeight(style.TitleWeight).Role(ui.RoleHeading).Level(2))
	if heading := *ui.Local(c.Root(), popoverHeadingKey{}, func() *popoverHeading { return nil }); heading != nil && !heading.title.Valid() {
		heading.title = element
	}
	return element
}

// PopoverDescription builds the muted description under a Popover title.
func PopoverDescription(c *ui.Context, description string) ui.Element {
	tokens := theme.TokensOf(c)
	style := popupstyle.Of(tokens, popupstyle.Popover)
	element := ui.Text(c, description).TextColor(tokens.MutedForeground).
		FontSize(theme.ControlFontSize(c, style.Font, 0)).LineHeight(style.DescriptionLine).
		Margin(style.DescriptionTop, 0, 0, 0)
	if heading := *ui.Local(c.Root(), popoverHeadingKey{}, func() *popoverHeading { return nil }); heading != nil && !heading.description.Valid() {
		heading.description = element
	}
	return element
}
