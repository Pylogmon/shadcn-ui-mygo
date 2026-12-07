package theme

import (
	"math"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Composite returns foreground over background in display sRGB, including
// source alpha. Contrast must be measured after composition, not on tint RGB.
func Composite(foreground, background style.Color) style.Color {
	f, b := foreground.SRGB(), background.SRGB()
	fa, ba := float64(f.A)/255, float64(b.A)/255
	a := fa + ba*(1-fa)
	if a == 0 {
		return style.Transparent
	}
	ch := func(x, y uint8) uint8 {
		return uint8(math.Round((float64(x)*fa + float64(y)*ba*(1-fa)) / a))
	}
	return style.RGBA(ch(f.R, b.R), ch(f.G, b.G), ch(f.B, b.B), float32(a))
}

// EnsureContrast is a native extension, not a shadcn token. It preserves a
// readable color exactly, otherwise chooses the shortest sRGB blend towards
// black or white that meets minimum on the opaque background. This also raises
// translucent text's alpha as needed. It never changes the source accent.
// Zero/invalid minimum means 4.5. If the requested ratio is unattainable (e.g.
// 7 on middle gray), the higher-contrast black/white endpoint is returned.
func EnsureContrast(color, background style.Color, minimum float64) style.Color {
	return ensureContrast(color, []style.Color{background}, minimum, false)
}

func ensureContrast(color style.Color, backgrounds []style.Color, minimum float64, roundoff bool) style.Color {
	color = color.SRGB()
	if minimum <= 0 || math.IsNaN(minimum) || math.IsInf(minimum, 0) {
		minimum = 4.5
	}
	quality := func(candidate style.Color) float64 {
		ratio := float64(21)
		for _, background := range backgrounds {
			background = background.SRGB()
			background.A = 255
			if !roundoff {
				ratio = min(ratio, Contrast(Composite(candidate, background), background))
				continue
			}
			// Raster source-over can differ by one display step from repeated
			// CPU composition. Check both luminance extremes rather than adding
			// an arbitrary contrast cushion to every color.
			for _, delta := range []int{-1, 1} {
				bg := shiftRGB(background, delta)
				fg := Composite(candidate, bg)
				if candidate.A == 255 {
					ratio = min(ratio, Contrast(fg, bg))
				} else {
					ratio = min(ratio, Contrast(shiftRGB(fg, -1), bg), Contrast(shiftRGB(fg, 1), bg))
				}
			}
		}
		return ratio
	}
	if quality(color) >= minimum {
		return color
	}
	best, distance, bestRatio := color, float32(2), float64(0)
	for _, target := range []style.Color{style.RGB(0, 0, 0), style.RGB(255, 255, 255)} {
		ratio := quality(target)
		if ratio > bestRatio && distance == 2 {
			best, bestRatio = target, ratio
		}
		if ratio < minimum {
			continue
		}
		lo, hi := float32(0), float32(1)
		// Search the actual quantized display colors; hi always passes.
		for range 24 {
			mid := (lo + hi) / 2
			if quality(Mix(color, target, mid)) >= minimum {
				hi = mid
			} else {
				lo = mid
			}
		}
		if hi < distance {
			best, distance = Mix(color, target, hi), hi
		}
	}
	if distance == 2 && len(backgrounds) > 1 {
		// No single color can cover backgrounds of opposite polarity. Use
		// the actual state; the component suppresses its color interpolation.
		return ensureContrast(color, backgrounds[:1], minimum, roundoff)
	}
	return best
}

func shiftRGB(color style.Color, delta int) style.Color {
	channel := func(value uint8) uint8 { return uint8(max(0, min(255, int(value)+delta))) }
	return style.RGBA(channel(color.R), channel(color.G), channel(color.B), float32(color.A)/255)
}

var surfaces sync.Map // map[*ui.Context]func() style.Color, scoped to WithSurfaceFrom

// SurfaceOf returns the current composited carrying surface. Outside an
// explicit/library surface scope it defaults to the theme page background.
func SurfaceOf() style.Color {
	return SurfaceOr(TokensOf().Background)
}

// SurfaceOr is SurfaceOf with a component-specific fallback when no enclosing
// carrying surface has been declared (e.g. a standalone sidebar action).
func SurfaceOr(fallback style.Color) style.Color {
	if value, ok := surfaces.Load(ui.Current()); ok {
		return ui.Untrack(value.(func() style.Color))
	}
	return Composite(fallback, style.RGB(255, 255, 255))
}

// ResolveSurface resolves a per-control surface override over its enclosing
// surface. Nil inherits. This describes the carrying surface, not the control's
// own fill, which must subsequently be composited on top.
func ResolveSurface(override *style.Color) style.Color {
	background := SurfaceOf()
	if override != nil {
		background = Composite(*override, background)
	}
	return background
}

// ResolveSurfaceFrom captures the carrying surface for retained style bindings.
func ResolveSurfaceFrom(override *style.Color) func() style.Color {
	tokens := TokensReader()
	background := SurfaceOrFrom(func() style.Color { return tokens().Background })
	if override == nil {
		return background
	}
	return func() style.Color { return Composite(*override, background()) }
}

// SurfaceOrFrom captures the scoped surface or a live component fallback.
func SurfaceOrFrom(fallback func() style.Color) func() style.Color {
	if value, ok := surfaces.Load(ui.Current()); ok {
		return value.(func() style.Color)
	}
	return func() style.Color { return Composite(fallback(), style.RGB(255, 255, 255)) }
}

// WithSurface supplies a composited carrying color while building content.
func WithSurface(background style.Color, content func()) {
	WithSurfaceFrom(func() style.Color { return background }, content)
}

// WithSurfaceFrom supplies a live carrying color to styles inside content.
func WithSurfaceFrom(background func() style.Color, content func()) {
	if content == nil {
		return
	}
	c := ui.Current()
	parent := ResolveSurfaceFrom(nil)
	resolved := func() style.Color { return Composite(background(), parent()) }
	previous, nested := surfaces.Swap(c, resolved)
	defer func() {
		if nested {
			surfaces.Store(c, previous)
		} else {
			surfaces.Delete(c)
		}
	}()
	content()
}

// ReadableForeground resolves small colored text on its actual backgrounds.
// It targets 4.5:1, or 7:1 where attainable with the desktop HighContrast
// preference, accounting for one display step of compositing roundoff.
// Supply all interactive fills to keep foreground stable during background
// animation; the first is the actual state if no common foreground is possible.
// Backgrounds may be translucent over the current surface scope; none inherits.
// Primary/PrimaryForeground and official presets remain untouched.
func ReadableForeground(color style.Color, backgrounds ...style.Color) style.Color {
	c := ui.Current()
	surface := SurfaceOf()
	resolved := make([]style.Color, 0, max(1, len(backgrounds)))
	for _, background := range backgrounds {
		resolved = append(resolved, Composite(background, surface))
	}
	if len(resolved) == 0 {
		resolved = append(resolved, surface)
	}
	return ReadableForegroundOn(color, c.Preferences().HighContrast, resolved...)
}

// ReadableForegroundOn computes a readable color for opaque, already composited
// backgrounds. It can be used in a retained style binding outside a UI event.
func ReadableForegroundOn(color style.Color, highContrast bool, backgrounds ...style.Color) style.Color {
	minimum := 4.5
	if highContrast {
		minimum = 7
	}
	return ensureContrast(color, backgrounds, minimum, true)
}
