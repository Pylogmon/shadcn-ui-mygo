package display

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func avatarCountFont(style theme.Style) (size, line float32) {
	switch style.Normalized() {
	case theme.StyleLyra:
		return 12, 16.0 / 12
	case theme.StyleMira:
		return 12, 1.625
	default:
		return 14, 20.0 / 14
	}
}

func avatarCountIconSize(diameter float32) float32 {
	if diameter <= 24 {
		return 12
	}
	if diameter >= 40 {
		return 20
	}
	return 16
}

// The source blends the one-DIP edge with the image under it. The shader
// samples the already-painted avatar and leaves its interior untouched.
var avatarEdgeShader = sync.OnceValue(func() *shader.Shader {
	return shader.MustCompile(`package main
var Border vec4
var Dark bool

func Fragment(dst vec4, pos vec2) vec4 {
	halfSize := rectSize() * .5
	radius := min(halfSize.x, halfSize.y)
	fromCenter := length(pos - halfSize)
	aa := .5 / pixelScale()
	outer := 1.0 - smoothstep(radius-aa, radius+aa, fromCenter)
	inner := 0.0
	if radius > 1.0 {
		innerRadius := radius - 1.0
		inner = 1.0 - smoothstep(innerRadius-aa, innerRadius+aa, fromCenter)
	}
	alpha := (outer-inner) * Border.a
	if alpha <= 0.0 {
		return vec4(0)
	}
	base := backdropAt(pos)
	color := Border.rgb
	if base.a > 0.0 {
		under := base.rgb / base.a
		mixed := min(under, color)
		if Dark {
			mixed = max(under, color)
		}
		color = mix(color, mixed, base.a)
	}
	return vec4(color * alpha, alpha)
}`)
})

func avatarEdge(border s.Color, dark bool) {
	uniforms := map[string]any{"Border": border, "Dark": dark}
	ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill)).IgnoreInput(true).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		avatarEdgeShader().Draw(p, r, shader.Options{Uniforms: uniforms})
	})
}
