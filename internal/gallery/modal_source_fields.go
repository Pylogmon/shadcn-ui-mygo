package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
)

func modalSourceField(c *ui.Context, label string, value *string) {
	control.FieldWith(c, control.FieldProps{}, func(field *control.FieldScope) {
		field.Label(c, control.FieldLabelProps{Text: label}, nil)
		field.Control(c, func() ui.Element { return control.Input(c, value, control.InputProps{}) })
	})
}
