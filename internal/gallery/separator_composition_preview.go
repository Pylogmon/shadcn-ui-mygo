package gallery

import (
	s "github.com/egoist/mygo/style"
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

func (p *separatorCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(h, native, "source-separator", "Separator compositions", "Separator configuration",
		"Separator language", separatorCompositionRecipes, p.draw)
}

func (p *separatorCompositionPreviewState) draw() {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Peek() {
	case "demo", "create-horizontal", "rtl":
		p.introduction()
	case "usage":
		display.Separator(false).Style(s.MaxWidth(384), s.AlignSelf(s.Center))
	case "vertical", "create-vertical":
		ui.Row().Style(s.Height(20), s.Gap(16), s.Align(s.Center), s.AlignSelf(s.Center)).Children(func() {
			for i, word := range []string{"Blog", "Docs", "Source"} {
				if i > 0 {
					display.Separator(true)
				}
				ui.Text(word).Style(s.FontSize(14))
			}
		})
	case "menu", "create-menu":
		separatorMenu(signalField(&p.recipe).Get() == "create-menu")
	case "list", "create-list":
		separatorList()
	}
}

func (p *separatorCompositionPreviewState) introduction() {
	subtitle := "The Foundation for your Design System"
	description := "A set of beautifully designed components that you can customize, extend, and build on."
	if signalField(&p.recipe).Peek() == "rtl" {
		switch signalField(&p.language).Get() {
		case "ar":
			subtitle = "الأساس لنظام التصميم الخاص بك"
			description = "مجموعة من المكونات المصممة بشكل جميل يمكنك تخصيصها وتوسيعها والبناء عليها."
		case "he":
			subtitle = "הבסיס למערכת העיצוב שלך"
			description = "סט של רכיבים מעוצבים בצורה יפה שאתה יכול להתאים אישית, להרחיב ולבנות עליהם."
		}
	}
	subtitleGap := float32(6)
	if signalField(&p.recipe).Peek() == "create-horizontal" {
		subtitleGap = 4
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(384), s.AlignSelf(s.Center), s.Gap(16), s.FontSize(14)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(subtitleGap)).Children(func() {
			ui.Text("shadcn/ui").Style(s.FontWeight(500), s.LineHeight(1))
			ui.Text(subtitle).Style(s.TextColor(ui.Untrack(theme.TokensOf).MutedForeground))
		})
		display.Separator(false)
		ui.Text(description)
	})
}

func separatorMenu(create bool) {
	size := ui.Current().Size()
	narrow := func() bool { return size.Get().Width < 768 }
	tokens := theme.TokensReader()
	items := []struct{ title, description string }{
		{"Settings", "Manage preferences"}, {"Account", "Profile & security"}, {"Help", "Support & docs"},
	}
	ui.Row().Style(s.MinWidth(0), s.Gap(16), s.Align(s.Center), s.AlignSelf(s.Center), s.FontSize(14), s.When(narrow, s.Gap(8))).Children(func() {
		draw := func(i int) {
			item := items[i]
			if i > 0 {
				display.Separator(true)
			}
			ui.Column().Key(item.title).Style(s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Text(item.title).Style(s.FontWeight(500))
				ui.Text(item.description).Style(s.FontSize(12), s.TextColor(func() s.Color { return tokens().MutedForeground }))
			})
		}
		draw(0)
		draw(1)
		ui.Show(func() bool { return create || !narrow() }, func() { draw(2) })
	})
}

func separatorList() {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(384), s.AlignSelf(s.Center), s.Gap(8), s.FontSize(14)).Role(ui.RoleList).Children(func() {
		for i, terms := range [][2]string{{"Item 1", "Value 1"}, {"Item 2", "Value 2"}, {"Item 3", "Value 3"}} {
			if i > 0 {
				display.Separator(false)
			}
			ui.Row().Key(i).Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(8)).Role(ui.RoleListItem).Children(func() {
				ui.Text(terms[0])
				ui.Text(terms[1]).Style(s.TextColor(theme.TokensOf().MutedForeground))
			})
		}
	})
}
