package control

import "github.com/pylogmon/shadcn-ui-mygo/pkg/theme"

type buttonStyleSize struct {
	height, padding, leading, gap float32
	font, lineHeight, icon        float32
	radiusScale, radiusMax        float32
}

type buttonStyleProfile struct {
	sizes                [8]buttonStyleSize
	groupRadius          float32
	ringWidth, ringAlpha float32
	iconSmall            float32
	uppercase            bool
}

func buttonStyleSizes(xs, sm, normal, lg buttonStyleSize) [8]buttonStyleSize {
	icon := func(m buttonStyleSize) buttonStyleSize {
		m.padding, m.leading, m.gap = 0, 0, 6
		return m
	}
	return [8]buttonStyleSize{
		DefaultSize: normal, Small: sm, Large: lg, Icon: icon(normal),
		ExtraSmall: xs, IconExtraSmall: icon(xs), IconSmall: icon(sm), IconLarge: icon(lg),
	}
}

// Metrics are DIPs derived from the fixed style-* .cn-button selectors.
var buttonStyleProfiles = map[theme.ButtonStyle]buttonStyleProfile{
	theme.ButtonVega: {groupRadius: .8, ringWidth: 3, ringAlpha: .5, sizes: buttonStyleSizes(
		buttonStyleSize{24, 8, 6, 4, 12, 4.0 / 3, 12, .8, 8},
		buttonStyleSize{32, 10, 6, 4, 14, 20.0 / 14, 16, .8, 10},
		buttonStyleSize{36, 10, 8, 6, 14, 20.0 / 14, 16, .8, 0},
		buttonStyleSize{40, 10, 8, 6, 14, 20.0 / 14, 16, .8, 0},
	)},
	theme.ButtonNova: {groupRadius: 1, ringWidth: 3, ringAlpha: .5, iconSmall: 16, sizes: buttonStyleSizes(
		buttonStyleSize{24, 8, 6, 4, 12, 4.0 / 3, 12, .8, 10},
		buttonStyleSize{28, 10, 6, 4, 12.8, 20.0 / 14, 14, .8, 12},
		buttonStyleSize{32, 10, 8, 6, 14, 20.0 / 14, 16, 1, 0},
		buttonStyleSize{36, 10, 8, 6, 14, 20.0 / 14, 16, 1, 0},
	)},
	theme.ButtonLyra: {ringWidth: 1, ringAlpha: .5, iconSmall: 16, sizes: buttonStyleSizes(
		buttonStyleSize{24, 8, 6, 4, 12, 4.0 / 3, 12, 0, 0},
		buttonStyleSize{28, 10, 6, 4, 12, 4.0 / 3, 14, 0, 0},
		buttonStyleSize{32, 10, 8, 6, 12, 4.0 / 3, 16, 0, 0},
		buttonStyleSize{36, 10, 8, 6, 12, 4.0 / 3, 16, 0, 0},
	)},
	theme.ButtonMira: {groupRadius: .8, ringWidth: 2, ringAlpha: .3, sizes: buttonStyleSizes(
		buttonStyleSize{20, 8, 6, 4, 10, 1.625, 10, .6, 0},
		buttonStyleSize{24, 8, 6, 4, 12, 1.625, 12, .8, 0},
		buttonStyleSize{28, 8, 6, 4, 12, 1.625, 14, .8, 0},
		buttonStyleSize{32, 10, 8, 4, 12, 1.625, 16, .8, 0},
	)},
	theme.ButtonMaia: {groupRadius: 2.6, ringWidth: 3, ringAlpha: .5, sizes: buttonStyleSizes(
		buttonStyleSize{24, 10, 8, 4, 12, 4.0 / 3, 12, 2.6, 0},
		buttonStyleSize{32, 12, 8, 4, 14, 20.0 / 14, 16, 2.6, 0},
		buttonStyleSize{36, 12, 10, 6, 14, 20.0 / 14, 16, 2.6, 0},
		buttonStyleSize{40, 16, 12, 6, 14, 20.0 / 14, 16, 2.6, 0},
	)},
	theme.ButtonLuma: {groupRadius: 2.6, ringWidth: 3, ringAlpha: .3, sizes: buttonStyleSizes(
		buttonStyleSize{24, 10, 8, 4, 12, 4.0 / 3, 12, 2.6, 0},
		buttonStyleSize{32, 12, 8, 4, 14, 20.0 / 14, 16, 2.6, 0},
		buttonStyleSize{36, 12, 10, 6, 14, 20.0 / 14, 16, 2.6, 0},
		buttonStyleSize{40, 16, 12, 6, 14, 20.0 / 14, 16, 2.6, 0},
	)},
	theme.ButtonRhea: {groupRadius: 1.8, ringWidth: 3, ringAlpha: .3, sizes: buttonStyleSizes(
		buttonStyleSize{24, 10, 8, 4, 12, 4.0 / 3, 12, 1.8, 0},
		buttonStyleSize{28, 12, 8, 4, 14, 20.0 / 14, 16, 1.8, 0},
		buttonStyleSize{32, 12, 10, 6, 14, 20.0 / 14, 16, 1.8, 0},
		buttonStyleSize{36, 16, 12, 6, 14, 20.0 / 14, 16, 1.8, 0},
	)},
	theme.ButtonSera: {ringWidth: 2, ringAlpha: .3, uppercase: true, sizes: buttonStyleSizes(
		buttonStyleSize{28, 12, 8, 4, 12, 4.0 / 3, 12, 0, 0},
		buttonStyleSize{36, 16, 12, 4, 12, 4.0 / 3, 14, 0, 0},
		buttonStyleSize{40, 24, 16, 6, 12, 4.0 / 3, 14, 0, 0},
		buttonStyleSize{44, 32, 20, 6, 12, 4.0 / 3, 14, 0, 0},
	)},
}

func (profile buttonStyleProfile) size(size Size) buttonStyleSize {
	if int(size) >= len(profile.sizes) {
		return profile.sizes[DefaultSize]
	}
	m := profile.sizes[size]
	// Nova and Lyra keep a 16-DIP icon in standalone icon-small buttons.
	if size == IconSmall && profile.iconSmall > 0 {
		m.icon = profile.iconSmall
	}
	return m
}
