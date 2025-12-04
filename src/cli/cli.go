package cli

import (
	"io"

	"github.com/cloudwalksolutions/gopherlings/src/plan"
)

type Config struct {
	OutputWriter       io.Writer
	InputReader        io.Reader
	HomeDir            string
	LessonPlanFilename string
	LessonsDir         string
	TemplatesDir       string
}

type Executor struct {
	config     Config
	lessonPlan plan.LessonPlan
}

func NewExecutor(config Config) (*Executor, error) {
	var lessonPlan plan.LessonPlan
	if config.LessonPlanFilename != "" {
		lp, err := plan.LoadPlan(config.LessonPlanFilename)
		if err != nil {
			return nil, err
		}
		lessonPlan = *lp
	}

	return &Executor{
		config:     config,
		lessonPlan: lessonPlan,
	}, nil
}
