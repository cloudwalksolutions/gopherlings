package cli_test

import (
	"context"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/cloudwalksolutions/gopherlings/src/plan"
	. "github.com/cloudwalksolutions/gopherlings/testutils"
)

var _ = Describe("List", func() {
	var (
		ctx           = context.Background()
		planGenerator *plan.LessonPlanGenerator
		executor      *TestExecutor
	)

	BeforeEach(func() {
		planGenerator = plan.NewSimplePlanGenerator()
		var err error
		executor, err = NewTestExecutor()
		Expect(err).NotTo(HaveOccurred())
	})

	AfterEach(func() {
		executor.Cleanup()
	})

	It("returns an error if the plan can't be loaded", func() {
		Expect(os.Remove(executor.Config.LessonPlanFilename)).To(Succeed())

		err := executor.List()

		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("unable to load plan: "))
		Expect(executor.Output.String()).To(BeEmpty())
	})

	It("can print all lessons from the plan", func() {
		planGenerator.GeneratePlan(ctx, executor.Config.LessonPlanFilename, 2)

		err := executor.List()

		Expect(err).NotTo(HaveOccurred())
		Expect(executor.Output.String()).To(ContainSubstring("00_hello_world"))
		Expect(executor.Output.String()).To(ContainSubstring("Hello World"))
		Expect(executor.Output.String()).To(ContainSubstring("01_variables"))
		Expect(executor.Output.String()).To(ContainSubstring("Variables"))
	})
})
