package main

import (
	"log"
	"note_cli/internal/app"
	tea "charm.land/bubbletea/v2"
)

func main() {
	
	p := tea.NewProgram(app.New())
	if _, err := p.Run(); err != nil {
		log.Fatalf("unable to run program: %v", err)
	}
}
