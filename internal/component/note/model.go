package note

import (
	"log"
	"note_cli/internal/domain"
	"note_cli/internal/service"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
)

const (
	ListView uint = iota
	TitleView
	BodyView
	bodyViewInListView
)

type Model struct {
	State     uint
	cursor    int
	notes     []domain.Note
	currNote  domain.Note
	Textinput textinput.Model
	Textarea  textarea.Model
	Service   *service.NoteService
}

func New(service *service.NoteService) Model {
	notes, err := service.GetAll()
	if err != nil {
		log.Fatalf("🐛 unable to get notes: %v", err)
	}

	ti := textinput.New()
	ti.CharLimit = 73
	ti.Placeholder = "..."

	ta := textarea.New()
	ta.Placeholder = "..."
	ta.SetHeight(10)

	return Model{
		State:     ListView,
		notes:     notes,
		Textinput: ti,
		Textarea:  ta,
		Service:   service,
	}
}

func (m *Model) cursorMoveUp() {
	if m.cursor > 0 {
		m.cursor--
	}
}

func (m *Model) cursorMoveDown() {
	if m.cursor < len(m.notes)-1 {
		m.cursor++
	}
}
