package tui

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/cloudwalksolutions/gopherlings/src/plan"
)

type Model struct {
	Output     string
	Status     string
	LastRun    time.Time
	Running    bool
	Quit       bool
	ErrorText  string
	LessonPlan *plan.LessonPlan
}

func NewModel(lp *plan.LessonPlan) *Model {
	return &Model{
		LessonPlan: lp,
	}
}

func (m Model) Init() tea.Cmd {
	return m.runTests()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.Quit = true
			return m, tea.Quit
		case "r":
			return m, m.runTests()
		case "n":
			if m.Status == "✔ Tests passed" {
				next := m.LessonPlan.NextLessonID()
				if next != m.LessonPlan.CurrentLessonID {
					m.LessonPlan.GoForward()
					return m, tea.ClearScreen
				}
			}
		case "p":
			if m.LessonPlan.CurrentIndex() > 0 {
				prev := m.LessonPlan.PrevLessonID()
				if prev != m.LessonPlan.CurrentLessonID {
					m.LessonPlan.GoBack()
					return m, tea.ClearScreen
				}
			}

		}
	case TestOutputMsg:
		m.Running = false
		m.LastRun = time.Now()
		m.Output = msg.Output
		m.Status = msg.Status
		m.ErrorText = msg.ErrorText
	}
	return m, nil
}

func (m Model) View() string {
	if m.Quit {
		return ""
	}

	progress := ""
	if len(m.LessonPlan.Lessons) > 0 {
		progress = fmt.Sprintf("Lesson %d of %d: ",
			m.LessonPlan.CurrentIndex()+1,
			len(m.LessonPlan.Lessons),
		)
	}

	header := fmt.Sprintf("[%s%s] (last run: %s)\n%s\n\n",
		progress,
		m.LessonPlan.CurrentLessonID,
		m.LastRun.Format("15:04:05"),
		m.Status,
	)

	body := m.Output
	if m.ErrorText != "" {
		body += "\n\nError: " + m.ErrorText
	}

	footer := "\n[r]erun"
	if m.LessonPlan.CurrentIndex() > 0 {
		footer += "  [p]rev"
	}
	if m.Status == "✔ Tests passed" {
		footer += "  [n]ext"
	}
	footer += "  [q]uit"

	return header + strings.TrimSpace(body) + footer
}

func (m Model) runTests() tea.Cmd {
	return func() tea.Msg {
		m.Running = true
		path := filepath.Join("lessons", m.LessonPlan.CurrentLessonID)
		cmd := exec.Command("go", "test", "-v")
		cmd.Dir = path
		out, err := cmd.CombinedOutput()

		status := "✔ Tests passed"
		errText := ""
		if err != nil {
			status = "✘ Tests failed"
			errText = err.Error()
		}

		return TestOutputMsg{
			Output:    string(out),
			Status:    status,
			ErrorText: errText,
		}
	}
}

type TestOutputMsg struct {
	Output    string
	Status    string
	ErrorText string
}
