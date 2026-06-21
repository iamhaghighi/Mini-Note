package ti

import (
	"charm.land/bubbles/v2/textinput"
)

type Model struct {
	textinput.Model
}

func New() Model {
	ti := textinput.New()
	ti.Placeholder = "input your title note"
	ti.SetWidth(200)
	ti.CharLimit = 73

	return Model{
		ti,
	}
}
