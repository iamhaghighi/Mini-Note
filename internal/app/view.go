package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	s := tea.NewView("")

	s.AltScreen = true

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		m.note.View(),
	)

	s.SetContent(content)

	return s
}
