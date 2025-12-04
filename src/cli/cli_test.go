package cli_test

import (
	"bytes"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/cloudwalksolutions/gopherlings/src/cli"
)

var _ = Describe("CLI", func() {
	Context("NewExecutor", func() {
		var tempDir string

		BeforeEach(func() {
			var err error
			tempDir, err = os.MkdirTemp("", "cli-test")
			Expect(err).NotTo(HaveOccurred())
		})

		AfterEach(func() {
			_ = os.RemoveAll(tempDir)
		})

		It("creates executor with empty lesson plan filename", func() {
			config := cli.Config{
				OutputWriter:       &bytes.Buffer{},
				HomeDir:            tempDir,
				LessonPlanFilename: "",
				LessonsDir:         tempDir + "/lessons",
				TemplatesDir:       tempDir + "/templates",
			}

			executor, err := cli.NewExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			Expect(executor).NotTo(BeNil())
		})

		It("creates executor with valid lesson plan file", func() {
			// Create a valid lesson plan file
			planFile := tempDir + "/valid-plan.yaml"
			planContent := `lessons:
  - id: test_lesson
    title: Test Lesson
    description: A test lesson`
			Expect(os.WriteFile(planFile, []byte(planContent), 0o644)).To(Succeed())

			config := cli.Config{
				OutputWriter:       &bytes.Buffer{},
				HomeDir:            tempDir,
				LessonPlanFilename: planFile,
				LessonsDir:         tempDir + "/lessons",
				TemplatesDir:       tempDir + "/templates",
			}

			executor, err := cli.NewExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			Expect(executor).NotTo(BeNil())
		})

		It("returns error for invalid lesson plan file", func() {
			config := cli.Config{
				OutputWriter:       &bytes.Buffer{},
				HomeDir:            tempDir,
				LessonPlanFilename: "/nonexistent/invalid.yaml",
				LessonsDir:         tempDir + "/lessons",
				TemplatesDir:       tempDir + "/templates",
			}

			executor, err := cli.NewExecutor(config)
			Expect(err).To(HaveOccurred())
			Expect(executor).To(BeNil())
		})

		It("handles buffer output correctly", func() {
			buffer := &bytes.Buffer{}
			config := cli.Config{
				OutputWriter:       buffer,
				HomeDir:            tempDir,
				LessonPlanFilename: "",
				LessonsDir:         tempDir + "/lessons",
				TemplatesDir:       tempDir + "/templates",
			}

			executor, err := cli.NewExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			Expect(executor).NotTo(BeNil())
		})

		It("handles file-based output correctly", func() {
			tmpFile, err := os.CreateTemp("", "test-output")
			Expect(err).NotTo(HaveOccurred())
			defer os.Remove(tmpFile.Name())
			defer tmpFile.Close()

			config := cli.Config{
				OutputWriter:       tmpFile,
				HomeDir:            tempDir,
				LessonPlanFilename: "",
				LessonsDir:         tempDir + "/lessons",
				TemplatesDir:       tempDir + "/templates",
			}

			executor, err := cli.NewExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			Expect(executor).NotTo(BeNil())
		})
	})
})
