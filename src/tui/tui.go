package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/cloudwalksolutions/gopherlings/src/plan"
)

func Run(lessonPlan *plan.LessonPlan) error {
	model := NewModel(lessonPlan)

	p := tea.NewProgram(model, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
