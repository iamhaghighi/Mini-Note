package app

import (
	"log"
	"note_cli/internal/component/note"
	"note_cli/internal/repository/sqlite"
	"note_cli/internal/service"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type model struct {
	note note.Model
}

func New() model {
	var err error
	repo, err := sqlite.Init(`notes.db`)
	if err != nil {
		log.Fatalf("unable to init sql: %v: ", err)
	}

	service := service.New(repo)

	return model{
		note: note.New(service),
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}
