package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

type typographyCompositionPreviewState struct {
	sourceRecipePicker
	router *ui.Router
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

func (p *typographyCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, host, native, "source-typography", "Typography compositions", "Typography configuration", "Typography language", typographyCompositionRecipes, func(child *ui.Context) {
		article := p.recipe == "rtl" || p.recipe == "demo"
		sample := ui.Column(child).FillWidth().MinWidth(0).MaxWidth(700).AlignSelf(ui.Center)
		if !article {
			sample.PaddingY(24).AlignItems(ui.Center)
		}
		sample.Children(func() {
			words := typographyWordsByLanguage["en"]
			if p.recipe == "rtl" {
				words = typographyWordsByLanguage[p.language]
			} else {
				words.levels[2] = "3rd level of one-liners : 20 gold coins"
			}
			switch p.recipe {
			case "demo", "rtl":
				p.article(child, words)
			case "quote":
				display.Typography(child, words.quote, display.Blockquote)
			case "table":
				typographyExampleTable(child, words)
			case "list":
				typographyExampleList(child, words)
			default:
				item := typographyTextSamples[p.recipe]
				block := display.TypographyWith(child, item.text, item.style, display.TypographyProps{AlignSelf: ui.Center})
				if item.style == display.H1 {
					block.TextAlign(ui.Center)
				}
			}
		})
	})
}

func (p *typographyCompositionPreviewState) article(c *ui.Context, words typographyArticleWords) {
	if p.router == nil {
		p.router = newRoutePreviewRouter("/typography-examples")
	}
	p.router.View(c, func(_ *ui.Route) {
		reveal := false
		prose := display.TypographyProse(c, func(child *ui.Context) {
			display.Typography(child, words.title, display.H1)
			display.Typography(child, words.lead, display.Lead)
			display.Typography(child, words.plan, display.H2)
			display.TypographyRich(child, display.Paragraph, func(inline *ui.Context) {
				ui.Text(inline, words.beforeLink+" ")
				reveal = display.TypographyLink(inline, words.link, "#").Clicked()
				ui.Text(inline, words.afterLink)
			})
			display.Typography(child, words.quote, display.Blockquote)
			display.Typography(child, words.tax, display.H3)
			display.Typography(child, words.subjects, display.Paragraph)
			typographyExampleList(child, words)
			display.Typography(child, words.silence, display.Paragraph)
			display.Typography(child, words.revolt, display.H3)
			display.Typography(child, words.sneaking, display.Paragraph)
			display.Typography(child, words.discovery, display.Paragraph)
			display.Typography(child, words.rebellion, display.H3)
			display.Typography(child, words.uplift, display.Paragraph)
			typographyExampleTable(child, words)
			display.Typography(child, words.resolution, display.Paragraph)
			display.Typography(child, words.moral, display.Paragraph)
		}).Label(words.title)
		if reveal {
			prose.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
		}
	}).Grow(0)
}

func typographyExampleList(c *ui.Context, words typographyArticleWords) {
	items := make([]display.TypographyListItem, len(words.levels))
	for i, value := range words.levels {
		items[i].Text = value
	}
	display.TypographyList(c, items, display.TypographyListProps{Label: words.tax})
}

func typographyExampleTable(c *ui.Context, words typographyArticleWords) {
	rows := make([]display.TypographyTableRow, len(words.rows))
	for i, row := range words.rows {
		rows[i] = display.TypographyTableRow{Cells: row[:]}
	}
	display.TypographyTable(c, display.TypographyTableProps{
		Label: words.headers[0] + " / " + words.headers[1],
		Columns: []display.TypographyTableColumn{
			{Key: "treasury", Title: words.headers[0]},
			{Key: "happiness", Title: words.headers[1]},
		},
		Rows: rows, SizeColumnsToText: true,
	})
}
