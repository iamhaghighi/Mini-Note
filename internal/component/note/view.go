package note

import (
	"note_cli/internal/style"
	"strings"

	"charm.land/lipgloss/v2"
)

func (m Model) View() string {
	s := ""
	title := style.AppNameStyle.Render("note app")

	if m.State == ListView {
		for i, note := range m.notes {
			cursor := " "
			normalColor := style.TextNormalColor

			if m.cursor == i {
				cursor = ">"
				normalColor = style.CursorStyle
			}

			oneLine := strings.ReplaceAll(note.Body, "\n", " ")
			snippet := oneLine
			if len(snippet) > 15 {
				snippet = snippet[:15]
			}
			spaced := strings.Join(strings.Split(snippet, ""), " ")
			if len(oneLine) > 15 {
				spaced = spaced + " …"
			}
			shortBody := spaced

			s += lipgloss.JoinHorizontal(
				lipgloss.Center,
				"\n",
				style.CursorStyle.Render(cursor),
				normalColor.Render(note.Title),
				" | ",
				style.Faint.Render(shortBody),
			)
		}
		s += style.Faint.Render("\n\nn - new note, enter - select, q - quit")
	}

	if m.State == TitleView {
		s += "\n" + m.Textinput.View() + " \n\n"
		s += style.Faint.Render("enter - save, esc - discard")
	}

	if m.State == BodyView {
		s += lipgloss.JoinVertical(
			lipgloss.Left,
			"",
			"> "+style.CursorStyle.Render(m.currNote.Title),
			"",
			m.Textarea.View(),
			"\n",
			style.Faint.Render("[ctrl+s] - save, [esc] - discard"),
		)
	}

	if m.State == bodyViewInListView {
		s += lipgloss.JoinVertical(
			lipgloss.Left,
			"",
			"> "+style.CursorStyle.Render(m.currNote.Title),
			"",
			m.Textarea.View(),
			"\n",
			style.Faint.Render("[ctrl+s] - save, [tab] - edit, [delete] - delete, [esc] - discard - `]` - page up - `[` page down"),
		)
	}

	return title + "\n" + s
}
