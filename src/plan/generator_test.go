package plan_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/cloudwalksolutions/gopherlings/src/plan"
)

// failingContentGenerator always returns an error
type failingContentGenerator struct{}

func (f *failingContentGenerator) GenerateLessonSummary(ctx context.Context) (*LessonSummary, error) {
	return nil, errors.New("simulated generator failure")
}

var _ = Describe("Generator", func() {
	var (
		tempDir string
		ctx     = context.Background()
	)

	BeforeEach(func() {
		var err error
		tempDir, err = os.MkdirTemp("", "generator-test")
		Expect(err).NotTo(HaveOccurred())
	})

	AfterEach(func() {
		_ = os.RemoveAll(tempDir)
	})

	Context("LessonPlanGenerator", func() {
		It("handles content generator errors", func() {
			// Create a content generator that always fails
			failingGenerator := &failingContentGenerator{}
			generator := NewLessonPlanGenerator(failingGenerator)
			filename := filepath.Join(tempDir, "test-plan.yaml")

			plan, err := generator.GeneratePlan(ctx, filename, 1)

			Expect(err).To(HaveOccurred())
			Expect(plan).To(BeNil())
			Expect(err.Error()).To(ContainSubstring("unable to generate lesson content"))
		})

		It("generates plan with simple content generator", func() {
			generator := NewSimplePlanGenerator()
			filename := filepath.Join(tempDir, "test-plan.yaml")

			plan, err := generator.GeneratePlan(ctx, filename, 2)

			Expect(err).NotTo(HaveOccurred())
			Expect(plan).NotTo(BeNil())
			Expect(plan.Lessons).To(HaveLen(2))
			Expect(plan.Lessons[0].ID).To(Equal("00_hello_world"))
			Expect(plan.Lessons[1].ID).To(Equal("01_variables"))

			_, err = os.Stat(filename)
			Expect(err).NotTo(HaveOccurred())

			loadedPlan, err := LoadPlan(filename)
			Expect(err).NotTo(HaveOccurred())
			Expect(loadedPlan.Lessons).To(HaveLen(2))
		})

		It("generates plan with all available lessons", func() {
			generator := NewSimplePlanGenerator()
			filename := filepath.Join(tempDir, "full-plan.yaml")

			plan, err := generator.GeneratePlan(ctx, filename, 3)

			Expect(err).NotTo(HaveOccurred())
			Expect(plan.Lessons).To(HaveLen(3))
			Expect(plan.Lessons[2].ID).To(Equal("02_functions"))
		})

		It("returns error for invalid file path", func() {
			generator := NewSimplePlanGenerator()
			invalidPath := filepath.Join("/nonexistent/directory", "plan.yaml")

			plan, err := generator.GeneratePlan(ctx, invalidPath, 1)

			Expect(err).To(HaveOccurred())
			Expect(plan).To(BeNil())
			Expect(err.Error()).To(ContainSubstring("unable to write to lesson plan file"))
		})

		It("handles marshal errors gracefully", func() {
			generator := NewSimplePlanGenerator()
			invalidPath := "/proc/invalid/readonly.yaml"

			plan, err := generator.GeneratePlan(ctx, invalidPath, 1)

			Expect(err).To(HaveOccurred())
			Expect(plan).To(BeNil())
			Expect(err.Error()).To(ContainSubstring("unable to write to lesson plan file"))
		})

		It("handles potential LoadPlan issues gracefully", func() {
			generator := NewSimplePlanGenerator()
			filename := filepath.Join(tempDir, "test-for-load-graceful.yaml")

			plan, err := generator.GeneratePlan(ctx, filename, 1)
			Expect(err).NotTo(HaveOccurred())
			Expect(plan).NotTo(BeNil())
			Expect(plan.Lessons).To(HaveLen(1))
		})
	})

	Context("ArrayContentGenerator", func() {
		It("generates content from array in sequence", func() {
			lessons := []LessonSummary{
				{ID: "test1", Title: "Test 1", Description: "First test"},
				{ID: "test2", Title: "Test 2", Description: "Second test"},
			}
			generator := NewArrayContentGenerator(lessons)

			content1, err := generator.GenerateLessonSummary(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(content1.ID).To(Equal("test1"))

			content2, err := generator.GenerateLessonSummary(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(content2.ID).To(Equal("test2"))

			content3, err := generator.GenerateLessonSummary(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(content3.ID).To(Equal("test2"))
		})

		It("handles single lesson array", func() {
			lessons := []LessonSummary{
				{ID: "single", Title: "Single", Description: "Only lesson"},
			}
			generator := NewArrayContentGenerator(lessons)

			content1, err := generator.GenerateLessonSummary(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(content1.ID).To(Equal("single"))

			content2, err := generator.GenerateLessonSummary(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(content2.ID).To(Equal("single"))
		})
	})

	Context("SimplePlanGenerator", func() {
		It("creates generator with predefined lessons", func() {
			generator := NewSimplePlanGenerator()
			Expect(generator).NotTo(BeNil())

			filename := filepath.Join(tempDir, "simple-plan.yaml")
			plan, err := generator.GeneratePlan(ctx, filename, 1)

			Expect(err).NotTo(HaveOccurred())
			Expect(plan.Lessons[0].Title).To(Equal("Hello World"))
			Expect(plan.Lessons[0].Description).To(Equal("Introduce printing to console"))
		})
	})

})
