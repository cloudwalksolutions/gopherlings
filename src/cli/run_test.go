package cli_test

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/cloudwalksolutions/gopherlings/src/cli"
	"github.com/cloudwalksolutions/gopherlings/src/plan"
	. "github.com/cloudwalksolutions/gopherlings/testutils"
)

var _ = Describe("Run", func() {
	var (
		ctx           = context.Background()
		lessonDir     string
		planGenerator *plan.LessonPlanGenerator
		executor      *TestExecutor
	)

	BeforeEach(func() {
		var err error
		executor, err = NewTestExecutor()
		Expect(err).NotTo(HaveOccurred())

		planGenerator = plan.NewSimplePlanGenerator()
		lpg, err := planGenerator.GeneratePlan(ctx, executor.Config.LessonPlanFilename, 3)
		Expect(err).NotTo(HaveOccurred())

		lessonDir = filepath.Join(executor.Config.LessonsDir, lpg.Lessons[0].ID)
		Expect(os.MkdirAll(lessonDir, 0o755)).To(Succeed())

		Expect(os.WriteFile(filepath.Join(lessonDir, "main.go"), []byte(`package main
func main() {}
`), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(lessonDir, "main_test.go"), []byte(`
package main

import "testing"

func TestHello(t *testing.T) {
	// nothing fails
}
`), 0o644)).To(Succeed())
	})

	AfterEach(func() {
		executor.Cleanup()
	})

	It("can run tests in the current lesson directory", func() {
		err := executor.RunLesson()
		Expect(err).NotTo(HaveOccurred())
		Expect(executor.Output.String()).To(ContainSubstring("PASS"))
	})

	It("sets current lesson to first lesson when empty", func() {
		planGenerator := plan.NewSimplePlanGenerator()
		lpg, err := planGenerator.GeneratePlan(ctx, executor.Config.LessonPlanFilename, 3)
		Expect(err).NotTo(HaveOccurred())

		lpg.CurrentLessonID = ""

		err = executor.RunLesson()
		Expect(err).NotTo(HaveOccurred())
	})

	It("handles empty lesson plan correctly", func() {
		emptyPlanGenerator := plan.NewSimplePlanGenerator()
		_, err := emptyPlanGenerator.GeneratePlan(ctx, executor.Config.LessonPlanFilename, 0)
		Expect(err).NotTo(HaveOccurred())

		newExecutor, err := cli.NewExecutor(executor.Config)
		Expect(err).NotTo(HaveOccurred())

		err = newExecutor.RunLesson()
		Expect(err).To(HaveOccurred())
	})

	It("handles nonexistent lesson directory gracefully", func() {
		planGenerator := plan.NewSimplePlanGenerator()
		lpg, err := planGenerator.GeneratePlan(ctx, executor.Config.LessonPlanFilename, 1)
		Expect(err).NotTo(HaveOccurred())

		lpg.CurrentLessonID = "nonexistent_lesson"

		_ = executor.RunLesson()
	})
})
