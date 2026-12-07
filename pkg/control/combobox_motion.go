package control

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Fixed Base/Vega content utilities: duration-100, CSS ease, fade/zoom-95,
// and side-specific slide-in-*-2. The closed target has no translation.
const comboMotionDuration = 100 * time.Millisecond

var comboMotionEase = ui.CubicBezier(.25, .1, .25, 1)
