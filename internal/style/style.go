package style

import "charm.land/lipgloss/v2"

var (
	AppNameStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#744577")).
			Padding(0, 1)

	CursorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ACCFA3")).
			MarginRight(1)

	TextNormalColor = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ebebeb")).
			MarginRight(1)

	Faint = lipgloss.NewStyle().
		Foreground(lipgloss.Color("255")).
		Faint(true)
)
