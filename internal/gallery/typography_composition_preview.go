package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

type typographyCompositionPreviewState struct {
	sourceRecipePicker
}

var typographyCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Typography demo (docs)"},
	{Value: "h1", Label: "Heading 1 (docs)"},
	{Value: "h2", Label: "Heading 2 (docs)"},
	{Value: "h3", Label: "Heading 3 (docs)"},
	{Value: "h4", Label: "Heading 4 (docs)"},
	{Value: "p", Label: "Paragraph (docs)"},
	{Value: "quote", Label: "Blockquote (docs)"},
	{Value: "table", Label: "Typography Table (docs)"},
	{Value: "list", Label: "Typography List (docs)"},
	{Value: "code", Label: "Inline Code (docs)"},
	{Value: "lead", Label: "Lead Text (docs)"},
	{Value: "large", Label: "Large Text (docs)"},
	{Value: "small", Label: "Small Text (docs)"},
	{Value: "muted", Label: "Muted Text (docs)"},
	{Value: "rtl", Label: "Translated Typography"},
}

var typographyTextSamples = map[string]struct {
	style display.TextStyle
	text  string
}{
	"h1":    {display.H1, "Taxing Laughter: The Joke Tax Chronicles"},
	"h2":    {display.H2, "The People of the Kingdom"},
	"h3":    {display.H3, "The Joke Tax"},
	"h4":    {display.H4, "People stopped telling jokes"},
	"p":     {display.Paragraph, "The king, seeing how much happier his subjects were, realized the error of his ways and repealed the joke tax."},
	"code":  {display.InlineCode, "@radix-ui/react-alert-dialog"},
	"lead":  {display.Lead, "A modal dialog that interrupts the user with important content and expects a response."},
	"large": {display.Large, "Are you absolutely sure?"},
	"small": {display.Small, "Email address"},
	"muted": {display.Muted, "Enter your email address."},
}

func (p *typographyCompositionPreviewState) view(host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(host, native, "source-typography", "Typography compositions", "Typography configuration", "Typography language", typographyCompositionRecipes, func() {
		article := signalField(&p.recipe).Peek() == "rtl" || signalField(&p.recipe).Peek() == "demo"
		sample := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(700), s.AlignSelf(s.Center))
		if !article {
			sample.Style(s.Padding(24, 0, 24, 0), s.Align(s.Center))
		}
		sample.Children(func() {
			words := typographyWordsByLanguage["en"]
			if signalField(&p.recipe).Peek() == "rtl" {
				words = typographyWordsByLanguage[signalField(&p.language).Get()]
			} else {
				words.levels[2] = "3rd level of one-liners : 20 gold coins"
			}
			switch signalField(&p.recipe).Peek() {
			case "demo", "rtl":
				p.article(words)
			case "quote":
				display.Typography(words.quote, display.Blockquote)
			case "table":
				typographyExampleTable(words)
			case "list":
				typographyExampleList(words)
			default:
				item := typographyTextSamples[signalField(&p.recipe).Get()]
				block := display.TypographyWith(item.text, item.style, display.TypographyProps{AlignSelf: s.Center})
				if item.style == display.H1 {
					block.Style(s.TextAlign(s.Center))
				}
			}
		})
	})
}

func (p *typographyCompositionPreviewState) article(words typographyArticleWords) {
	var heading ui.Element
	display.TypographyProse(func() {
		display.Typography(words.title, display.H1).Ref(&heading)
		display.Typography(words.lead, display.Lead)
		display.Typography(words.plan, display.H2)
		display.TypographyRich(display.Paragraph, func() {
			ui.Text(words.beforeLink + " ")
			display.TypographyLink(words.link, "#").OnClick(func() {
				heading.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
			})
			ui.Text(words.afterLink)
		})
		display.Typography(words.quote, display.Blockquote)
		display.Typography(words.tax, display.H3)
		display.Typography(words.subjects, display.Paragraph)
		typographyExampleList(words)
		display.Typography(words.silence, display.Paragraph)
		display.Typography(words.revolt, display.H3)
		display.Typography(words.sneaking, display.Paragraph)
		display.Typography(words.discovery, display.Paragraph)
		display.Typography(words.rebellion, display.H3)
		display.Typography(words.uplift, display.Paragraph)
		typographyExampleTable(words)
		display.Typography(words.resolution, display.Paragraph)
		display.Typography(words.moral, display.Paragraph)
	}).Label(words.title)
}

func typographyExampleList(words typographyArticleWords) {
	items := make([]display.TypographyListItem, len(words.levels))
	for i, value := range words.levels {
		items[i].Text = value
	}
	display.TypographyList(items, display.TypographyListProps{Label: words.tax})
}

func typographyExampleTable(words typographyArticleWords) {
	rows := make([]display.TypographyTableRow, len(words.rows))
	for i, row := range words.rows {
		rows[i] = display.TypographyTableRow{Cells: row[:]}
	}
	display.TypographyTable(display.TypographyTableProps{
		Label: words.headers[0] + " / " + words.headers[1],
		Columns: []display.TypographyTableColumn{
			{Key: "treasury", Title: words.headers[0]},
			{Key: "happiness", Title: words.headers[1]},
		},
		Rows: rows, SizeColumnsToText: true,
	})
}
