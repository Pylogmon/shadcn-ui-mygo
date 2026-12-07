package gallery

import (
	s "github.com/egoist/mygo/style"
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

func (p *skeletonCompositionPreviewState) view(h *desktop.Host, native bool, static *ui.Signal[bool]) {
	p.loadingCompositionPicker.view(h, native, "source-skeleton", "Skeleton compositions", "Skeleton configuration", "Skeleton direction", "Pause source skeleton animations", skeletonCompositionRecipes, static, p.draw)
}

func (p *skeletonCompositionPreviewState) draw(static func() bool) {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Get() {
	case "form", "create-form":
		name := tr("Form loading preview")
		if signalField(&p.recipe).Get() == "create-form" {
			skeletonForm(name, static, 40, 36)
		} else {
			skeletonForm(name, static, 32, 32)
		}
	case "table", "create-table":
		rows := 5
		if signalField(&p.recipe).Get() == "create-table" {
			rows = 3
		}
		skeletonTable(tr("Table loading preview"), static, rows)
	default:
		ui.Column().Role(ui.RoleGroup).Label(tr("Loading placeholders")).Busy(true).Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(320), s.AlignSelf(s.Center)).Children(func() {
			switch signalField(&p.recipe).Get() {
			case "usage":
				skeletonShape(static, 100, 20).Style(s.Radius(10), s.AlignSelf(s.Center))
			case "demo", "rtl":
				skeletonProfile(static, 48, 250, 200)
			case "avatar", "create-avatar":
				skeletonProfile(static, 40, 150, 100)
			case "text", "create-text":
				skeletonText(static)
			case "card", "create-card":
				ratio := float32(16.0 / 9)
				if signalField(&p.recipe).Get() == "create-card" {
					ratio = 1
				}
				skeletonCard(static, ratio)
			}
		})
	}
}

func skeletonShape(static func() bool, width, height float32) ui.Element {
	return display.Skeleton(display.SkeletonProps{Width: width, Height: height, StaticSource: static}).AccessHidden(true)
}

func skeletonProfile(static func() bool, diameter, first, second float32) {
	ui.Row().Style(s.AlignSelf(s.Center), s.Gap(16), s.Align(s.Center), s.MinWidth(0)).Children(func() {
		display.Skeleton(display.SkeletonProps{Circle: true, Height: diameter, StaticSource: static}).AccessHidden(true)
		ui.Column().Style(s.Width(first), s.MinWidth(0), s.Gap(8)).Children(func() {
			skeletonShape(static, 0, 16)
			skeletonShape(static, 0, 16).Style(s.Width(s.Percent(100 * second / first)))
		})
	})
}

func skeletonText(static func() bool) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
		skeletonShape(static, 0, 16)
		skeletonShape(static, 0, 16)
		skeletonShape(static, 0, 16).Style(s.Width(s.Percent(75)))
	})
}

func skeletonCard(static func() bool, ratio float32) {
	display.CardWith(display.CardProps{}, display.CardSlots{
		Header: func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
				skeletonShape(static, 0, 16).Style(s.Width(s.Percent(200.0 / 3)))
				skeletonShape(static, 0, 16).Style(s.Width(s.Percent(50)))
			})
		},
		Content: func() {
			display.AspectRatioWith(display.AspectRatioProps{Ratio: ratio}, func() {
				skeletonShape(static, 0, 16).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))
			})
		},
	})
}

func skeletonForm(label string, static func() bool, fieldHeight, submitHeight float32) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(320), s.AlignSelf(s.Center), s.Gap(28)).Role(ui.RoleGroup).Label(label).Busy(true).Children(func() {
		for _, labelWidth := range []float32{80, 96} {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				skeletonShape(static, labelWidth, 16)
				skeletonShape(static, 0, fieldHeight)
			})
		}
		skeletonShape(static, 96, submitHeight)
	})
}

func skeletonTable(label string, static func() bool, rows int) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(384), s.AlignSelf(s.Center), s.Gap(8)).Role(ui.RoleGroup).Label(label).Busy(true).Children(func() {
		for range rows {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(16)).Children(func() {
				skeletonShape(static, 0, 16).Style(s.Basis(0), s.Grow(1), s.MinWidth(0))
				skeletonShape(static, 96, 16).Style(s.MaxWidth(s.Percent(40)))
				skeletonShape(static, 80, 16).Style(s.MaxWidth(s.Percent(33)))
			})
		}
	})
}
