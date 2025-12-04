package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func (e *Executor) Doctor() error {
	status := func(ok bool, label string) {
		if ok {
			fmt.Fprintf(e.config.OutputWriter, "✔ %s\n", label)
		} else {
			fmt.Fprintf(e.config.OutputWriter, "✘ %s\n", label)
		}
	}

	goVersion, err := exec.Command("go", "version").Output()
	status(err == nil, fmt.Sprintf("Go installed (%s)", strings.TrimSpace(string(goVersion))))

	_, err = os.Stat(e.config.LessonPlanFilename)
	status(err == nil, fmt.Sprintf("%s found", e.config.LessonPlanFilename))

	_, err = os.Stat(e.config.LessonsDir)
	status(err == nil, fmt.Sprintf("%s/ directory exists", e.config.LessonsDir))

	_, err = os.Stat(e.config.TemplatesDir)
	status(err == nil, fmt.Sprintf("%s/ directory exists", e.config.TemplatesDir))

	stateFile := filepath.Join(e.config.HomeDir, ".gopherlings", "state.json")

	gopherlingsDir := filepath.Join(e.config.HomeDir, ".gopherlings")
	if err = os.MkdirAll(filepath.Dir(stateFile), 0o755); err != nil {
		status(false, fmt.Sprintf("%s directory writable", gopherlingsDir))
	} else {
		f, err := os.CreateTemp(filepath.Dir(stateFile), "test")
		if err != nil {
			status(false, fmt.Sprintf("%s writable", gopherlingsDir))
		} else {
			status(true, fmt.Sprintf("%s writable", gopherlingsDir))
			_ = os.Remove(f.Name())
		}
	}

	return nil
}
