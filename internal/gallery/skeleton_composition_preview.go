package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

type skeletonCompositionPreviewState struct{ loadingCompositionPicker }

var skeletonCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Profile Placeholder (docs)"},
	{Value: "usage", Label: "Skeleton usage (docs)"},
	{Value: "avatar", Label: "Avatar (docs)"},
	{Value: "card", Label: "Card (docs)"},
	{Value: "text", Label: "Text (docs)"},
	{Value: "form", Label: "Form (docs)"},
	{Value: "table", Label: "Table (docs)"},
	{Value: "rtl", Label: "RTL Skeleton"},
	{Value: "create-avatar", Label: "Create: Avatar Skeleton"},
	{Value: "create-card", Label: "Create: Card Skeleton"},
	{Value: "create-text", Label: "Create: Text Skeleton"},
	{Value: "create-form", Label: "Create: Form Skeleton"},
	{Value: "create-table", Label: "Create: Table Skeleton"},
}

func (p *skeletonCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool, static *bool) {
	p.loadingCompositionPicker.view(c, h, native, "source-skeleton", "Skeleton compositions", "Skeleton configuration", "Skeleton direction", "Pause source skeleton animations", skeletonCompositionRecipes, static, p.draw)
}

func (p *skeletonCompositionPreviewState) draw(c *ui.Context, static bool) {
	switch p.recipe {
	case "form", "create-form":
		name := tr(c, "Form loading preview")
		if p.recipe == "create-form" {
			skeletonForm(c, name, static, 40, 36)
		} else {
			skeletonForm(c, name, static, 32, 32)
		}
	case "table", "create-table":
		rows := 5
		if p.recipe == "create-table" {
			rows = 3
		}
		skeletonTable(c, tr(c, "Table loading preview"), static, rows)
	default:
		ui.Column(c).Role(ui.RoleGroup).Label(tr(c, "Loading placeholders")).Busy(true).FillWidth().MinWidth(0).MaxWidth(320).AlignSelf(ui.Center).Children(func() {
			switch p.recipe {
			case "usage":
				skeletonShape(c, static, 100, 20).Radius(10).AlignSelf(ui.Center)
			case "demo", "rtl":
				skeletonProfile(c, static, 48, 250, 200)
			case "avatar", "create-avatar":
				skeletonProfile(c, static, 40, 150, 100)
			case "text", "create-text":
				skeletonText(c, static)
			case "card", "create-card":
				ratio := float32(16.0 / 9)
				if p.recipe == "create-card" {
					ratio = 1
				}
				skeletonCard(c, static, ratio)
			}
		})
	}
}

func skeletonShape(c *ui.Context, static bool, width, height float32) ui.Element {
	return display.Skeleton(c, display.SkeletonProps{Width: width, Height: height, Static: static}).AccessHidden(true)
}

func skeletonProfile(c *ui.Context, static bool, diameter, first, second float32) {
	ui.Row(c).AlignSelf(ui.Center).Gap(16).AlignItems(ui.Center).MinWidth(0).Children(func() {
		display.Skeleton(c, display.SkeletonProps{Circle: true, Height: diameter, Static: static}).AccessHidden(true)
		ui.Column(c).Width(first).MinWidth(0).Gap(8).Children(func() {
			skeletonShape(c, static, 0, 16)
			skeletonShape(c, static, 0, 16).WidthPercent(100 * second / first)
		})
	})
}

func skeletonText(c *ui.Context, static bool) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
		skeletonShape(c, static, 0, 16)
		skeletonShape(c, static, 0, 16)
		skeletonShape(c, static, 0, 16).WidthPercent(75)
	})
}

func skeletonCard(c *ui.Context, static bool, ratio float32) {
	display.CardWith(c, display.CardProps{}, display.CardSlots{
		Header: func(child *ui.Context) {
			ui.Column(child).FillWidth().MinWidth(0).Gap(8).Children(func() {
				skeletonShape(child, static, 0, 16).WidthPercent(200.0 / 3)
				skeletonShape(child, static, 0, 16).WidthPercent(50)
			})
		},
		Content: func(child *ui.Context) {
			display.AspectRatioWith(child, display.AspectRatioProps{Ratio: ratio}, func(current *ui.Context) {
				skeletonShape(current, static, 0, 16).Absolute().Fill()
			})
		},
	})
}

func skeletonForm(c *ui.Context, label string, static bool, fieldHeight, submitHeight float32) {
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(320).AlignSelf(ui.Center).Gap(28).Role(ui.RoleGroup).Label(label).Busy(true).Children(func() {
		for _, labelWidth := range []float32{80, 96} {
			ui.Column(c).FillWidth().Gap(12).Children(func() {
				skeletonShape(c, static, labelWidth, 16)
				skeletonShape(c, static, 0, fieldHeight)
			})
		}
		skeletonShape(c, static, 96, submitHeight)
	})
}

func skeletonTable(c *ui.Context, label string, static bool, rows int) {
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(384).AlignSelf(ui.Center).Gap(8).Role(ui.RoleGroup).Label(label).Busy(true).Children(func() {
		for range rows {
			ui.Row(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
				skeletonShape(c, static, 0, 16).Basis(0).Grow(1).MinWidth(0)
				skeletonShape(c, static, 96, 16).MaxWidthPercent(40)
				skeletonShape(c, static, 80, 16).MaxWidthPercent(33)
			})
		}
	})
}
