package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type separatorCompositionPreviewState struct{ sourceRecipePicker }

var separatorCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Separator demo (docs)"},
	{Value: "usage", Label: "Separator usage (docs)"},
	{Value: "vertical", Label: "Vertical Separator (docs)"},
	{Value: "menu", Label: "Separator Menu (docs)"},
	{Value: "list", Label: "Separated List (docs)"},
	{Value: "rtl", Label: "Translated Separator"},
	{Value: "create-horizontal", Label: "Create: Horizontal Separator"},
	{Value: "create-vertical", Label: "Create: Vertical Separator"},
	{Value: "create-menu", Label: "Create: Vertical Separator Menu"},
	{Value: "create-list", Label: "Create: Separated List"},
}

func (p *separatorCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, h, native, "source-separator", "Separator compositions", "Separator configuration",
		"Separator language", separatorCompositionRecipes, p.draw)
}

func (p *separatorCompositionPreviewState) draw(c *ui.Context) {
	switch p.recipe {
	case "demo", "create-horizontal", "rtl":
		p.introduction(c)
	case "usage":
		display.Separator(c, false).MaxWidth(384).AlignSelf(ui.Center)
	case "vertical", "create-vertical":
		ui.Row(c).Height(20).Gap(16).AlignItems(ui.Center).AlignSelf(ui.Center).Children(func() {
			for i, word := range []string{"Blog", "Docs", "Source"} {
				if i > 0 {
					display.Separator(c, true)
				}
				ui.Text(c, word).FontSize(14)
			}
		})
	case "menu", "create-menu":
		separatorMenu(c, p.recipe == "create-menu")
	case "list", "create-list":
		separatorList(c)
	}
}

func (p *separatorCompositionPreviewState) introduction(c *ui.Context) {
	subtitle := "The Foundation for your Design System"
	description := "A set of beautifully designed components that you can customize, extend, and build on."
	if p.recipe == "rtl" {
		switch p.language {
		case "ar":
			subtitle = "الأساس لنظام التصميم الخاص بك"
			description = "مجموعة من المكونات المصممة بشكل جميل يمكنك تخصيصها وتوسيعها والبناء عليها."
		case "he":
			subtitle = "הבסיס למערכת העיצוב שלך"
			description = "סט של רכיבים מעוצבים בצורה יפה שאתה יכול להתאים אישית, להרחיב ולבנות עליהם."
		}
	}
	subtitleGap := float32(6)
	if p.recipe == "create-horizontal" {
		subtitleGap = 4
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(384).AlignSelf(ui.Center).Gap(16).FontSize(14).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(subtitleGap).Children(func() {
			ui.Text(c, "shadcn/ui").FontWeight(500).LineHeight(1)
			ui.Text(c, subtitle).TextColor(theme.TokensOf(c).MutedForeground)
		})
		display.Separator(c, false)
		ui.Text(c, description)
	})
}

func separatorMenu(c *ui.Context, create bool) {
	items := []struct{ title, description string }{
		{"Settings", "Manage preferences"}, {"Account", "Profile & security"}, {"Help", "Support & docs"},
	}
	width, _ := c.Size()
	gap := float32(16)
	if width < 768 {
		gap = 8
		if !create {
			items = items[:2]
		}
	}
	ui.Row(c).MinWidth(0).Gap(gap).AlignItems(ui.Center).AlignSelf(ui.Center).FontSize(14).Children(func() {
		for i, item := range items {
			if i > 0 {
				display.Separator(c, true)
			}
			ui.Column(c.Key(item.title)).MinWidth(0).Gap(4).Children(func() {
				ui.Text(c, item.title).FontWeight(500)
				ui.Text(c, item.description).FontSize(12).TextColor(theme.TokensOf(c).MutedForeground)
			})
		}
	})
}

func separatorList(c *ui.Context) {
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(384).AlignSelf(ui.Center).Gap(8).FontSize(14).Role(ui.RoleList).Children(func() {
		for i, terms := range [][2]string{{"Item 1", "Value 1"}, {"Item 2", "Value 2"}, {"Item 3", "Value 3"}} {
			if i > 0 {
				display.Separator(c, false)
			}
			ui.Row(c.Key(i)).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Role(ui.RoleListItem).Children(func() {
				ui.Text(c, terms[0])
				ui.Text(c, terms[1]).TextColor(theme.TokensOf(c).MutedForeground)
			})
		}
	})
}
