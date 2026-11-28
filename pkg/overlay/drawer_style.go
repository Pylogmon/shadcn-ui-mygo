package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type drawerStyle struct {
	heading                  modalHeadingStyle
	wideGap, bodyLine        float32
	inset, radius, radiusCap float32
	gripLength, gripWidth    float32
	squareGrip, shadow       bool
}

func drawerStyleOf(t *theme.Tokens) drawerStyle {
	s := drawerStyle{
		heading: modalHeadingStyle{titleFont: 14, titleLine: 20.0 / 14, font: 14, line: 20.0 / 14, gap: 2, weight: 500},
		wideGap: 6, bodyLine: 20.0 / 14, radius: 1.4, gripLength: 100, gripWidth: 6,
	}
	switch style := t.Style.Normalized(); style {
	case theme.StyleNova:
		s.heading.titleFont, s.heading.titleLine = 16, 1.5
		s.wideGap, s.gripLength, s.gripWidth = 2, 96, 4
	case theme.StyleLyra:
		s.heading.font, s.heading.line = 12, 1.625
		s.bodyLine = 1.625
		s.wideGap, s.radius, s.gripLength, s.gripWidth, s.squareGrip = 2, 0, 48, 4, true
	case theme.StyleMira:
		s.heading.font, s.heading.line, s.heading.gap = 12, 1.625, 4
		s.bodyLine = 1.625
		s.inset, s.wideGap, s.gripLength, s.gripWidth = 8, 4, 48, 4
	case theme.StyleMaia, theme.StyleLuma, theme.StyleRhea:
		s.heading.titleFont, s.heading.titleLine = 16, 1.5
		s.inset, s.radius, s.shadow = 8, 2.6, style != theme.StyleMaia
		if style == theme.StyleRhea {
			s.radiusCap = 24
		}
	case theme.StyleSera:
		s.heading = modalHeadingStyle{
			titleFont: 18, titleLine: 28.0 / 18, font: 14, line: 1.625,
			gap: 4, descriptionTop: 2, weight: 600, uppercase: true,
		}
		s.wideGap, s.radius, s.squareGrip = 8, 0, true
	}
	return s
}

func (s drawerStyle) frame(panel ui.Element, t *theme.Tokens, side Placement, inset, size float32) [4]float32 {
	radius := t.Radius * s.radius
	if s.radiusCap > 0 {
		radius = min(radius, s.radiusCap)
	}
	var radii [4]float32
	switch side {
	case Top:
		panel.Top(inset).Left(inset).Right(inset).BorderWidth(0, 0, 1, 0)
		radii = [4]float32{0, 0, radius, radius}
	case Left:
		panel.Left(inset).Top(inset).Bottom(inset).Width(size).BorderWidth(0, 1, 0, 0)
		radii = [4]float32{0, radius, radius, 0}
	case Right:
		panel.Right(inset).Top(inset).Bottom(inset).Width(size).BorderWidth(0, 0, 0, 1)
		radii = [4]float32{radius, 0, 0, radius}
	default:
		panel.Bottom(inset).Left(inset).Right(inset).BorderWidth(1, 0, 0, 0)
		radii = [4]float32{radius, radius, 0, 0}
	}
	if s.inset > 0 {
		border := t.Popover
		if t.Dark {
			border = t.Border
		}
		panel.Border(1, border).BorderWidth(1, 1, 1, 1)
		radii = [4]float32{radius, radius, radius, radius}
	}
	panel.Radius(radii[:]...)
	return radii
}

func (s drawerStyle) grip(c *ui.Context, t *theme.Tokens, side Placement) (handle ui.Element, glyph func() ui.Element) {
	handle = ui.Box(c).Column().Shrink(0).AlignItems(ui.Center)
	switch side {
	case Top:
		handle.Absolute().Bottom(0).Left(0).Right(0).Height(20).Justify(ui.Start)
	case Left, Right:
		handle.Row().Absolute().Top(0).Bottom(0).Width(20).Direction(ui.LeftToRight)
		if side == Left {
			handle.Right(0).Justify(ui.Start)
		} else {
			handle.Left(0).Justify(ui.End)
		}
	default:
		handle.FillWidth().Height(20).Justify(ui.End)
	}
	w, h := s.gripLength, s.gripWidth
	if side == Left || side == Right {
		w, h = h, w
	}
	radius := s.gripWidth / 2
	if s.squareGrip {
		radius = 0
	}
	glyph = func() ui.Element {
		return ui.Box(c).Size(w, h).Radius(radius).Background(t.Muted).PassThrough().AccessHidden(true)
	}
	return handle, glyph
}
