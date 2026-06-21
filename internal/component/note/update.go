package note

import (
	"log"
	"note_cli/internal/domain"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) Update(msg tea.Msg) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()
		switch m.State {
		case ListView:
			switch key {
			case "up", "k":
				m.cursorMoveUp()

			case "down", "j":
				m.cursorMoveDown()

			case "n":
				m.State = TitleView
				m.Textinput.Focus()
				m.Textinput.SetValue("")
			case "enter":
				m.currNote = m.notes[m.cursor]
				m.Textarea.SetValue(m.currNote.Body)
				m.State = bodyViewInListView
			}
		case TitleView:
			switch key {
			case "esc":
				m.Textarea.Blur()
				m.State = ListView
			case "enter":
				title := m.Textinput.Value()
				if title != "" {
					m.currNote.Title = title

					m.Textarea.Focus()
					m.Textarea.SetValue("")

					m.State = BodyView
				}
			}
		case BodyView:
			switch key {
			case "esc":
				m.Textarea.Blur()

			case "ctrl+s":
				body := m.Textarea.Value()

				if body != "" {
					m.currNote.Body = body
					var err error
					if err = m.Service.Create(domain.Note{
						Title: m.currNote.Title,
						Body:  m.currNote.Body,
					}); err != nil {
						log.Fatalf("unable to create note: %v", err)
					}

					notes, err := m.Service.GetAll()
					if err != nil {
						log.Fatalf("unable to get notes: %v", m.notes)
					}

					m.notes = notes
					m.State = ListView

					m.Textarea.Blur()
				}
			}
		case bodyViewInListView:
			switch key {
			// TODO: fix scroll
			case "]":
				m.Textarea.PageUp()
			case "[":
				m.Textarea.PageDown()

			case "esc":
				m.Textarea.Blur()
				m.State = ListView
			case "tab":
				if m.Textarea.Focused() {
					m.Textarea.Blur()
				} else {
					m.Textarea.Focus()
				}

			case "ctrl+s":
				body := m.Textarea.Value()
				err := m.Service.Update(m.currNote.Id, body)
				if err != nil {
					log.Fatalf("unable to update note %v ", err)
				}
				m.notes, err = m.Service.GetAll()
				if err != nil {
					log.Fatalf("unable to update note %v ", err)
				}
				m.Textarea.Blur()
				m.State = ListView

			case "delete":
				var err error
				if err := m.Service.Delete(m.currNote.Id); err != nil {
					log.Fatalf("unable to delete notes %v", err)
				}

				m.notes, err = m.Service.GetAll()
				if err != nil {
					log.Fatalf("unable to get notes: %v", m.notes)
				}

				m.State = ListView
			}

		}
	}
}
