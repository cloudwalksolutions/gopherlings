package cli_test

import (
	"bytes"
	"fmt"
	"os"
	
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/cloudwalksolutions/gopherlings/src/plan"
	. "github.com/cloudwalksolutions/gopherlings/testutils"
)

var _ = Describe("Plan", func() {
	var executor *TestExecutor

	BeforeEach(func() {
		var err error
		executor, err = NewTestExecutor()
		Expect(err).NotTo(HaveOccurred())
	})

	AfterEach(func() {
		executor.Cleanup()
	})

	Describe("GeneratePlan", func() {
		It("should call GeneratePlan and expect AI failure", func() {
			// Test the basic GeneratePlan method - it will fail because AI isn't set up
			// but this will give us coverage of the method call
			outputBuffer := bytes.NewBufferString("")
			inputReader := bytes.NewReader([]byte("test lesson\ny\n"))
			config := executor.Config
			config.InputReader = inputReader
			config.OutputWriter = outputBuffer
			
			testExecutor, err := NewTestExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			defer testExecutor.Cleanup()
			
			err = testExecutor.GeneratePlan()
			// We expect this to fail because AI isn't configured, but that's ok for coverage
			Expect(err).To(HaveOccurred())
		})

		It("should generate AI lesson summary", func() {
			err := executor.GeneratePlanWithMock()
			Expect(err).NotTo(HaveOccurred())
			
			output := executor.Output.String()
			Expect(output).To(ContainSubstring("Generated lesson:"))
			Expect(output).To(ContainSubstring("Title:"))
			Expect(output).To(ContainSubstring("Description:"))
		})

		It("should prompt for user confirmation", func() {
			err := executor.GeneratePlanWithMock()
			Expect(err).NotTo(HaveOccurred())
			
			output := executor.Output.String()
			Expect(output).To(ContainSubstring("Accept this lesson? (y/n):"))
		})

		It("should write lesson to directory when accepted", func() {
			// Create executor with "yes" input
			outputBuffer := bytes.NewBufferString("")
			inputReader := bytes.NewReader([]byte("y\n"))
			config := executor.Config
			config.InputReader = inputReader
			config.OutputWriter = outputBuffer
			
			testExecutor, err := NewTestExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			defer testExecutor.Cleanup()
			
			err = testExecutor.GeneratePlanWithMock()
			Expect(err).NotTo(HaveOccurred())
			
			output := outputBuffer.String()
			Expect(output).To(ContainSubstring("Lesson accepted!"))
			Expect(output).To(ContainSubstring("Writing to lessons directory"))
			Expect(output).To(ContainSubstring("Successfully wrote lesson files"))
			
			// Verify lesson files were created with the mock lesson ID
			lessonDir := fmt.Sprintf("%s/25_test_lesson", testExecutor.Config.LessonsDir)
			Expect(lessonDir + "/main.go").To(BeAnExistingFile())
			Expect(lessonDir + "/main_test.go").To(BeAnExistingFile())
			Expect(lessonDir + "/README.md").To(BeAnExistingFile())
		})

		It("should not write lesson when rejected", func() {
			// Create executor with "no" input
			outputBuffer := bytes.NewBufferString("")
			inputReader := bytes.NewReader([]byte("n\n"))
			config := executor.Config
			config.InputReader = inputReader
			config.OutputWriter = outputBuffer
			
			testExecutor, err := NewTestExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			defer testExecutor.Cleanup()
			
			err = testExecutor.GeneratePlanWithMock()
			Expect(err).NotTo(HaveOccurred())
			
			output := outputBuffer.String()
			Expect(output).To(ContainSubstring("Lesson rejected"))
			Expect(output).NotTo(ContainSubstring("Writing to lessons directory"))
		})

		It("should handle input reading errors gracefully", func() {
			// Create executor with an input reader that will cause an error
			inputReader := bytes.NewReader([]byte{}) // Empty reader will cause EOF (intentional for error test)
			config := executor.Config
			config.InputReader = inputReader
			config.OutputWriter = bytes.NewBufferString("")
			
			testExecutor, err := NewTestExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			defer testExecutor.Cleanup()
			
			err = testExecutor.GeneratePlanWithMock()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("failed to read user input"))
		})

		It("should create all lesson files with correct content", func() {
			outputBuffer := bytes.NewBufferString("")
			inputReader := bytes.NewReader([]byte("y\n"))
			config := executor.Config
			config.InputReader = inputReader
			config.OutputWriter = outputBuffer
			
			testExecutor, err := NewTestExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			defer testExecutor.Cleanup()
			
			err = testExecutor.GeneratePlanWithMock()
			Expect(err).NotTo(HaveOccurred())
			
			// Check main.go content using the known mock lesson values
			lessonDir := fmt.Sprintf("%s/25_test_lesson", testExecutor.Config.LessonsDir)
			mainContent, err := os.ReadFile(lessonDir + "/main.go")
			Expect(err).NotTo(HaveOccurred())
			Expect(string(mainContent)).To(ContainSubstring("package main"))
			Expect(string(mainContent)).To(ContainSubstring("TODO"))
			
			// Check test content
			testContent, err := os.ReadFile(lessonDir + "/main_test.go")
			Expect(err).NotTo(HaveOccurred())
			Expect(string(testContent)).To(ContainSubstring("func TestMain"))
			Expect(string(testContent)).To(ContainSubstring("captureOutput"))
			
			// Check README content
			readmeContent, err := os.ReadFile(lessonDir + "/README.md")
			Expect(err).NotTo(HaveOccurred())
			Expect(string(readmeContent)).To(ContainSubstring("# Test Lesson"))
			Expect(string(readmeContent)).To(ContainSubstring("go test -v"))
		})

		It("should work with custom content generator", func() {
			outputBuffer := bytes.NewBufferString("")
			inputReader := bytes.NewReader([]byte("y\n"))
			config := executor.Config
			config.InputReader = inputReader
			config.OutputWriter = outputBuffer
			
			testExecutor, err := NewTestExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			defer testExecutor.Cleanup()
			
			// Use a custom content generator with different lesson details
			customLessons := []plan.LessonSummary{
				{
					ID:          "26_custom_lesson",
					Title:       "Custom Test Lesson",
					Description: "A custom lesson for testing purposes",
				},
			}
			customGenerator := plan.NewArrayContentGenerator(customLessons)
			
			err = testExecutor.GeneratePlanWithGenerator(customGenerator)
			Expect(err).NotTo(HaveOccurred())
			
			output := outputBuffer.String()
			Expect(output).To(ContainSubstring("Custom Test Lesson"))
			Expect(output).To(ContainSubstring("26_custom_lesson"))
			
			// Verify the custom lesson was created
			lessonDir := fmt.Sprintf("%s/26_custom_lesson", testExecutor.Config.LessonsDir)
			Expect(lessonDir + "/main.go").To(BeAnExistingFile())
		})

		It("should test lesson generation flow completely", func() {
			outputBuffer := bytes.NewBufferString("")
			inputReader := bytes.NewReader([]byte("y\n"))
			config := executor.Config
			config.InputReader = inputReader
			config.OutputWriter = outputBuffer
			
			testExecutor, err := NewTestExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			defer testExecutor.Cleanup()
			
			// Test successful lesson generation
			err = testExecutor.GeneratePlanWithMock()
			Expect(err).NotTo(HaveOccurred())
			
			output := outputBuffer.String()
			Expect(output).To(ContainSubstring("Generating plan with AI..."))
			Expect(output).To(ContainSubstring("Generated lesson:"))
			Expect(output).To(ContainSubstring("Accept this lesson? (y/n):"))
			Expect(output).To(ContainSubstring("Lesson accepted!"))
			Expect(output).To(ContainSubstring("Successfully wrote lesson files"))
		})

		It("should handle lesson rejection gracefully", func() {
			outputBuffer := bytes.NewBufferString("")
			inputReader := bytes.NewReader([]byte("n\n")) // Reject the lesson
			config := executor.Config
			config.InputReader = inputReader
			config.OutputWriter = outputBuffer
			
			testExecutor, err := NewTestExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			defer testExecutor.Cleanup()
			
			err = testExecutor.GeneratePlanWithMock()
			Expect(err).NotTo(HaveOccurred())
			
			output := outputBuffer.String()
			Expect(output).To(ContainSubstring("Generated lesson:"))
			Expect(output).To(ContainSubstring("Accept this lesson? (y/n):"))
			Expect(output).To(ContainSubstring("Lesson rejected"))
			Expect(output).NotTo(ContainSubstring("Successfully wrote lesson files"))
		})

		It("should return error for empty lesson description", func() {
			outputBuffer := bytes.NewBufferString("")
			inputReader := bytes.NewReader([]byte("\n")) // Empty description
			config := executor.Config
			config.InputReader = inputReader
			config.OutputWriter = outputBuffer
			
			testExecutor, err := NewTestExecutor(config)
			Expect(err).NotTo(HaveOccurred())
			defer testExecutor.Cleanup()
			
			err = testExecutor.GeneratePlan()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("lesson description cannot be empty"))
		})
	})
})
