package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/cloudwalksolutions/gopherlings/src/plan"
)

func (e *Executor) List() error {
	lp, err := plan.LoadPlan(e.config.LessonPlanFilename)
	if err != nil {
		return fmt.Errorf("unable to load plan: %w", err)
	}

	w := tabwriter.NewWriter(e.config.OutputWriter, 0, 4, 2, ' ', 0)
	for _, l := range lp.Lessons {
		fmt.Fprintf(w, "%s\t%s\n", l.ID, l.Title)
	}

	return w.Flush()
}
