package overlay

import (
	mygostyle "github.com/egoist/mygo/style"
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

func (s drawerStyle) frame(t *theme.Tokens, side Placement, inset float32) (mygostyle.Attr, [4]float32) {
	radius := t.Radius * s.radius
	if s.radiusCap > 0 {
		radius = min(radius, s.radiusCap)
	}
	var edges, borderWidth mygostyle.Attr
	var radii [4]float32
	switch side {
	case Top:
		edges = mygostyle.Of(mygostyle.Top(inset), mygostyle.Left(inset), mygostyle.Right(inset))
		borderWidth = mygostyle.BorderWidth(0, 0, 1, 0)
		radii = [4]float32{0, 0, radius, radius}
	case Left:
		edges = mygostyle.Of(mygostyle.Left(inset), mygostyle.Top(inset), mygostyle.Bottom(inset))
		borderWidth = mygostyle.BorderWidth(0, 1, 0, 0)
		radii = [4]float32{0, radius, radius, 0}
	case Right:
		edges = mygostyle.Of(mygostyle.Right(inset), mygostyle.Top(inset), mygostyle.Bottom(inset))
		borderWidth = mygostyle.BorderWidth(0, 0, 0, 1)
		radii = [4]float32{radius, 0, 0, radius}
	default:
		edges = mygostyle.Of(mygostyle.Bottom(inset), mygostyle.Left(inset), mygostyle.Right(inset))
		borderWidth = mygostyle.BorderWidth(1, 0, 0, 0)
		radii = [4]float32{radius, radius, 0, 0}
	}
	border := t.Border
	if s.inset > 0 {
		if !t.Dark {
			border = t.Popover
		}
		borderWidth = mygostyle.BorderWidth(1)
		radii = [4]float32{radius, radius, radius, radius}
	}
	return mygostyle.Of(edges, borderWidth, mygostyle.BorderColor(border),
		mygostyle.Radius(radii[0], radii[1], radii[2], radii[3])), radii
}

func (s drawerStyle) grip(side Placement, muted func() mygostyle.Color) (handle ui.Element, glyph func() ui.Element) {
	handle = ui.Box().Style(mygostyle.Direction(mygostyle.Vertical), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center))
	switch side {
	case Top:
		handle.Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Bottom(0), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Height(20), mygostyle.Justify(mygostyle.Start))
	case Left, Right:
		handle.Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Width(20)).Direction(ui.LeftToRight)
		if side == Left {
			handle.Style(mygostyle.Right(0), mygostyle.Justify(mygostyle.Start))
		} else {
			handle.Style(mygostyle.Left(0), mygostyle.Justify(mygostyle.End))
		}
	default:
		handle.Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(20), mygostyle.Justify(mygostyle.End))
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
		return ui.Box().Style(mygostyle.Width(w), mygostyle.Height(h), mygostyle.Radius(radius), mygostyle.Background(muted)).PassThrough(true).AccessHidden(true)
	}
	return handle, glyph
}
