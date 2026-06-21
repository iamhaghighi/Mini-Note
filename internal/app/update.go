package app

import (
	"note_cli/internal/component/note"

	tea "charm.land/bubbletea/v2"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmds []tea.Cmd
		cmd  tea.Cmd
	)
	m.note.Textinput, cmd = m.note.Textinput.Update(msg)
	cmds = append(cmds, cmd)
	m.note.Textarea, cmd = m.note.Textarea.Update(msg)
	cmds = append(cmds, cmd)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()
		switch m.note.State {
		case note.ListView:
			switch key {
			case "q":
				return m, tea.Quit
			}
		}
	}
	m.note.Update(msg)
	return m, cmd
}
