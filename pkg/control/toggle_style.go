package control

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type toggleStyle struct {
	size                                      buttonStyleSize
	joinedPadding, joinedRadius, groupRadius  float32
	groupRadiusMax, ringAlpha                 float32
	uppercase, outlineShadow, joinedGroupOnly bool
	transition                                ui.Transition
}

func toggleStyleOf(profile theme.Style, size Size) toggleStyle {
	profile = profile.Normalized()
	base := buttonStyleProfiles[profile]
	s := toggleStyle{
		size: base.size(size), joinedPadding: 8, joinedRadius: base.groupRadius, groupRadius: base.groupRadius,
		ringAlpha: .5, uppercase: base.uppercase,
		transition: ui.Transition{Animation: ui.Animation{Duration: motion.Normal, Ease: ui.CubicBezier(.4, 0, .2, 1)}, Colors: true},
	}
	s.size.gap = 4
	switch profile {
	case theme.StyleVega:
		s.outlineShadow = true
		s.transition.Colors, s.transition.Shadow = false, true
		if size == Small {
			s.size.radiusMax = 0
		}
	case theme.StyleNova, theme.StyleLyra, theme.StyleMira:
		s.transition.Shadow = true
		switch profile {
		case theme.StyleNova:
			if size == Small || size == IconSmall {
				s.groupRadius, s.groupRadiusMax = .8, 10
			}
		case theme.StyleLyra:
			if size == Small {
				s.size.icon = 16
			}
		case theme.StyleMira:
			switch size {
			case DefaultSize:
				s.size.icon = 16
			case Small:
				s.size.font, s.size.radiusMax = 10, 8
			}
			if size == Small || size == IconSmall {
				s.groupRadiusMax = 8
			}
		}
	case theme.StyleMaia, theme.StyleLuma:
		s.joinedGroupOnly = true
		s.joinedPadding, s.joinedRadius = 12, 2.2
		if profile == theme.StyleLuma {
			s.size.radiusScale, s.groupRadius, s.ringAlpha = 2.2, 2.2, .3
		}
	case theme.StyleRhea:
		s.joinedGroupOnly, s.ringAlpha = true, .3
		switch size {
		case DefaultSize, Large:
			s.size.padding, s.size.leading = 10, 8
		case Small:
			s.size.padding, s.size.leading = 10, 6
		}
	case theme.StyleSera:
		s.joinedGroupOnly, s.ringAlpha = true, .3
		s.size.gap, s.joinedPadding = 6, 24
	}
	return s
}

func (s toggleStyle) radius(t *theme.Tokens) float32 {
	radius := t.Radius * s.size.radiusScale
	if s.size.radiusMax > 0 {
		radius = min(radius, s.size.radiusMax)
	}
	return radius
}
