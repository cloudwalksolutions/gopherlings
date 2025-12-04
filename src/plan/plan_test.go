package plan_test

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/cloudwalksolutions/gopherlings/src/plan"
)

var _ = Describe("LessonPlan", func() {
	filename := "testdata/lesson_plan.yaml"

	AfterEach(func() {
		_ = os.RemoveAll("testdata")
	})

	Context("LoadLessonPlan", func() {
		It("returns an error for missing file", func() {
			plan, err := LoadPlan("testdata/not_found.yaml")
			Expect(err).To(HaveOccurred())
			Expect(plan).To(BeNil())
		})

		It("returns an error for malformed YAML", func() {
			_ = os.MkdirAll("testdata", 0o755)
			content := `
lessons:
  - id: "missing_title"
    description "missing colon"
`
			_ = os.WriteFile(filename, []byte(content), 0o644)
			_, err := LoadPlan(filename)
			Expect(err).To(HaveOccurred())
		})

		It("parses a valid lesson plan", func() {
			_ = os.MkdirAll("testdata", 0o755)
			content := `
lessons:
  - id: 99_dummy
    title: Dummy
    description: A dummy lesson.
`
			_ = os.WriteFile(filename, []byte(content), 0o644)

			plan, err := LoadPlan(filename)

			Expect(err).To(BeNil())
			Expect(plan.Lessons).To(HaveLen(1))
			Expect(plan.Lessons[0].ID).To(Equal("99_dummy"))
		})
	})

	Context("LoadState / SaveState", func() {
		var (
			statePath = "testdata/state.json"
			plan      *LessonPlan
		)

		BeforeEach(func() {
			_ = os.MkdirAll("testdata", 0o755)
			content := `
lessons:
  - id: 99_dummy
    title: Dummy
    description: A dummy lesson.
`
			_ = os.WriteFile(filename, []byte(content), 0o644)

			var err error
			plan, err = LoadPlan(filename)
			Expect(err).NotTo(HaveOccurred())
			Expect(plan).NotTo(BeNil())
		})

		It("returns an error when state file is missing", func() {
			err := plan.LoadState("testdata/does_not_exist.json")
			Expect(err).To(MatchError("state file not found"))
		})

		It("returns an error for malformed JSON", func() {
			_ = os.WriteFile(statePath, []byte("{invalid json}"), 0o644)

			err := plan.LoadState(statePath)

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("unable to marshal"))
		})

		It("returns an error for invalid save path", func() {
			invalidPath := string([]byte{0})

			err := plan.SaveState(invalidPath)

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("unable to write to state file: "))
		})

		It("saves and loads current lesson state", func() {
			state := LessonPlan{
				CurrentLessonID:  "02_functions",
				CompletedLessons: []string{"00_hello_world", "01_variables"},
			}
			err := state.SaveState(statePath)
			Expect(err).To(BeNil())

			err = plan.LoadState(statePath)
			Expect(err).To(BeNil())
			Expect(plan.CurrentLessonID).To(Equal("02_functions"))
			Expect(plan.CompletedLessons).To(ContainElement("00_hello_world"))
		})
	})

	Context("Navigation", func() {
		It("returns correct current, next, and previous lesson IDs", func() {
			plan := LessonPlan{
				Lessons: []LessonSummary{
					{ID: "00_hello_world"},
					{ID: "01_variables"},
					{ID: "02_functions"},
				},
				CurrentLessonID: "01_variables",
			}
			Expect(plan.CurrentIndex()).To(Equal(1))
			Expect(plan.NextLessonID()).To(Equal("02_functions"))
			Expect(plan.PrevLessonID()).To(Equal("00_hello_world"))
		})

		It("defaults to first lesson if current is unset", func() {
			plan := LessonPlan{
				Lessons: []LessonSummary{
					{ID: "00_hello_world"},
					{ID: "01_variables"},
				},
				CurrentLessonID: "",
			}
			Expect(plan.CurrentIndex()).To(Equal(0))
			Expect(plan.NextLessonID()).To(Equal("01_variables"))
		})

		It("does not go past the end", func() {
			plan := LessonPlan{
				Lessons: []LessonSummary{
					{ID: "00_hello_world"},
					{ID: "01_variables"},
				},
				CurrentLessonID: "01_variables",
			}
			Expect(plan.NextLessonID()).To(Equal("01_variables"))
		})

		It("does not go before the beginning", func() {
			plan := LessonPlan{
				Lessons: []LessonSummary{
					{ID: "00_hello_world"},
					{ID: "01_variables"},
				},
				CurrentLessonID: "00_hello_world",
			}
			Expect(plan.PrevLessonID()).To(Equal("00_hello_world"))
		})
	})
})

var _ = Describe("AIContentGenerator", func() {
	It("should create generator with default provider", func() {
		generator := NewAIContentGenerator()
		
		Expect(generator).NotTo(BeNil())
	})

	It("should create generator with custom provider", func() {
		generator := NewAIContentGeneratorWithProvider("ollama", "test-model")
		
		Expect(generator).NotTo(BeNil())
	})

	It("should create generator with custom prompt", func() {
		generator := NewAIContentGeneratorWithPrompt("goroutines")
		
		Expect(generator).NotTo(BeNil())
	})

	It("should allow setting custom prompt", func() {
		generator := NewAIContentGenerator()
		generator.SetPrompt("custom prompt")
		
		Expect(generator).NotTo(BeNil())
	})
})
