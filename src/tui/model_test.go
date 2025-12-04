package tui_test

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/cloudwalksolutions/gopherlings/src/plan"
	. "github.com/cloudwalksolutions/gopherlings/src/tui"

	tea "github.com/charmbracelet/bubbletea"
)

var _ = Describe("TUI Model", func() {
	var m *Model

	BeforeEach(func() {
		simplePlanGenerator := plan.NewSimplePlanGenerator()
		Expect(simplePlanGenerator).NotTo(BeNil())

		filename := fmt.Sprintf("testdata/test-plan-%d", rand.Intn(1000000))
		_ = os.Mkdir("testdata", 0o755)
		lp, err := simplePlanGenerator.GeneratePlan(context.Background(), filename, 3)
		Expect(err).NotTo(HaveOccurred())

		m = NewModel(lp)
		m.LastRun = time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	})

	AfterEach(func() {
		_ = os.Remove("testdata")
	})

	It("runs tests on init", func() {
		cmd := m.Init()
		Expect(cmd).NotTo(BeNil())
		msg := cmd().(TestOutputMsg)
		Expect(msg.Status).To(ContainSubstring("✘ Tests failed"))
	})

	It("renders error output in view", func() {
		m.ErrorText = "something went wrong"
		view := m.View()
		Expect(view).To(ContainSubstring("something went wrong"))
	})

	It("clears the view on quit", func() {
		m.Quit = true
		Expect(m.View()).To(BeEmpty())
	})

	It("can render the view", func() {
		m.Status = "✔ passed"
		m.Output = "Test output"

		view := m.View()

		Expect(view).To(ContainSubstring("✔ passed"))
		Expect(view).To(ContainSubstring("Lesson 1 of 3"))
		Expect(view).To(ContainSubstring("Test output"))
		Expect(view).To(ContainSubstring("[r]erun"))
	})

	It("updates the model on test result", func() {
		msg := TestOutputMsg{
			Output:    "ok",
			Status:    "✔ pass",
			ErrorText: "",
		}

		updated, _ := m.Update(msg)

		m2 := updated.(Model)
		Expect(m2.Output).To(Equal("ok"))
		Expect(m2.Status).To(Equal("✔ pass"))
		Expect(m2.ErrorText).To(BeEmpty())
		Expect(m2.LastRun).To(BeTemporally("~", time.Now(), time.Second))
	})

	It("sets quit state on 'q' key", func() {
		updated, cmd := m.Update(teaKey("q"))

		m2 := updated.(Model)
		Expect(m2.Quit).To(BeTrue())
		Expect(cmd()).To(Equal(tea.Quit()))
	})

	It("triggers test rerun on 'r' key", func() {
		_, cmd := m.Update(teaKey("r"))
		Expect(cmd).NotTo(BeNil())
	})

	Context("lesson navigation", func() {
		lessonPlan := plan.LessonPlan{
			Lessons: []plan.LessonSummary{
				{ID: "00_hello_world"},
				{ID: "01_variables"},
				{ID: "02_functions"},
			},
		}

		It("navigates to the next lesson with 'n'", func() {
			lessonPlan.CurrentLessonID = "01_variables"
			m := NewModel(&lessonPlan)
			m.Status = "✔ Tests passed"

			updated, _ := m.Update(teaKey("n"))

			Expect(updated.(Model).LessonPlan.CurrentLessonID).To(Equal("02_functions"))
			Expect(updated.(Model).LessonPlan.CompletedLessons).To(HaveLen(1))
		})

		It("navigates to the previous lesson with 'p'", func() {
			lessonPlan.CurrentLessonID = "01_variables"
			m := NewModel(&lessonPlan)

			updated, _ := m.Update(teaKey("p"))

			Expect(updated.(Model).LessonPlan.CurrentLessonID).To(Equal("00_hello_world"))
		})

		It("does not navigate beyond final lesson", func() {
			lessonPlan.CurrentLessonID = "02_functions"
			m := NewModel(&lessonPlan)

			updated, _ := m.Update(teaKey("n"))

			Expect(updated.(Model).LessonPlan.CurrentLessonID).To(Equal("02_functions"))
		})

		It("does not navigate before first lesson", func() {
			lessonPlan.CurrentLessonID = "00_hello_world"
			m := NewModel(&lessonPlan)

			updated, _ := m.Update(teaKey("p"))

			Expect(updated.(Model).LessonPlan.CurrentLessonID).To(Equal("00_hello_world"))
		})

		It("shows [p] but not [n] if test failed", func() {
			m := NewModel(
				&plan.LessonPlan{
					Lessons: []plan.LessonSummary{
						{ID: "00"},
						{ID: "01"},
					},
					CurrentLessonID: "01",
				},
			)
			m.Status = "✘ Tests failed"

			view := m.View()

			Expect(view).To(ContainSubstring("[p]rev"))
			Expect(view).NotTo(ContainSubstring("[n]ext"))
		})

		It("shows [n] but not [p] if first lesson passes", func() {
			m := NewModel(
				&plan.LessonPlan{
					Lessons: []plan.LessonSummary{
						{ID: "00"},
						{ID: "01"},
					},
					CurrentLessonID: "00",
				},
			)
			m.Status = "✔ Tests passed"

			view := m.View()

			Expect(view).NotTo(ContainSubstring("[p]rev"))
			Expect(view).To(ContainSubstring("[n]ext"))
		})

		It("ignores 'n' if test not passed", func() {
			m := NewModel(
				&plan.LessonPlan{
					Lessons:         []plan.LessonSummary{{ID: "00"}, {ID: "01"}},
					CurrentLessonID: "00",
				},
			)
			m.Status = "✘ Tests failed"

			updated, _ := m.Update(teaKey("n"))

			Expect(updated.(Model).LessonPlan.CurrentLessonID).To(Equal("00"))
		})

		It("renders lesson progress header if plan is present", func() {
			m := NewModel(
				&plan.LessonPlan{
					Lessons: []plan.LessonSummary{
						{ID: "00_hello_world"},
						{ID: "01_variables"},
					},
					CurrentLessonID: "01_variables",
				},
			)
			m.Status = "✔ passed"
			m.LastRun = time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)

			view := m.View()

			Expect(view).To(ContainSubstring("Lesson 2 of 2"))
			Expect(view).To(ContainSubstring("✔ passed"))
			Expect(view).To(ContainSubstring("01_variables"))
		})
	})
})

func teaKey(k string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
}
