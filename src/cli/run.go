package cli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/term"

	"github.com/cloudwalksolutions/gopherlings/src/tui"
)

func (e *Executor) RunLesson() error {
	if e.lessonPlan.CurrentLessonID == "" && len(e.lessonPlan.Lessons) > 0 {
		e.lessonPlan.CurrentLessonID = e.lessonPlan.Lessons[0].ID
	}

	if isTerminal(e.config.OutputWriter) {
		return tui.Run(&e.lessonPlan)
	}
	return e.runTestsDirectly()
}

func (e *Executor) runTestsDirectly() error {
	execPath := filepath.Join(e.config.LessonsDir, e.lessonPlan.CurrentLessonID)
	fmt.Printf("Running tests in %s\n", execPath)
	cmd := exec.Command("go", "test", "-v")
	cmd.Dir = execPath
	cmd.Stdout = e.config.OutputWriter
	cmd.Stderr = e.config.OutputWriter
	return cmd.Run()
}

func isTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(file.Fd()))
}
