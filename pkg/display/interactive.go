package display

import (
	"github.com/egoist/mygo/ui"
)

func Direction(dir ui.Direction, content func()) ui.Element {
	return ui.Column().Direction(dir).Children(content)
}
