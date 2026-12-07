package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
)

func modalSourceField(label string, value *ui.Signal[string]) {
	control.FieldWith(control.FieldProps{}, func(field *control.FieldScope) {
		field.Label(control.FieldLabelProps{Text: label}, nil)
		field.Control(func() ui.Element { return control.Input(value, control.InputProps{}) })
	})
}
