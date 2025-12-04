package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/cloudwalksolutions/gopherlings/src/plan"
)

func (e *Executor) GeneratePlan() error {
	return e.GeneratePlanWithGenerator(nil)
}

func (e *Executor) GeneratePlanWithGenerator(contentGenerator plan.LessonPlanContentGenerator) error {
	return e.generatePlanWithUserInput(contentGenerator, "")
}

func (e *Executor) generatePlanWithUserInput(contentGenerator plan.LessonPlanContentGenerator, userDescription string) error {
	// If a custom generator is provided, skip user input
	if contentGenerator != nil {
		e.config.OutputWriter.Write([]byte("Generating plan with AI...\n"))
	} else {
		// Only prompt for user input if no generator is provided
		if userDescription == "" {
			fmt.Fprint(e.config.OutputWriter, "What lesson would you like to create? Describe the Go concept or topic: ")

			var reader *bufio.Reader
			if e.config.InputReader != nil {
				reader = bufio.NewReader(e.config.InputReader)
			} else {
				reader = bufio.NewReader(os.Stdin)
			}
			description, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("failed to read user input: %w", err)
			}
			userDescription = strings.TrimSpace(description)

			if userDescription == "" {
				return fmt.Errorf("lesson description cannot be empty")
			}

			fmt.Fprintf(e.config.OutputWriter, "\nGenerating lesson about: %s\n", userDescription)
		} else {
			e.config.OutputWriter.Write([]byte("Generating plan with AI...\n"))
		}

		// Create an AI generator based on user input
		if userDescription != "" {
			contentGenerator = plan.NewAIContentGeneratorWithPrompt(userDescription)
		} else {
			contentGenerator = plan.NewAIContentGenerator()
		}
	}

	// Generate a single lesson
	ctx := context.Background()
	lesson, err := contentGenerator.GenerateLessonSummary(ctx)
	if err != nil {
		return fmt.Errorf("failed to generate lesson: %w", err)
	}

	// Display the generated lesson
	fmt.Fprintf(e.config.OutputWriter, "\nGenerated lesson:\n")
	fmt.Fprintf(e.config.OutputWriter, "ID: %s\n", lesson.ID)
	fmt.Fprintf(e.config.OutputWriter, "Title: %s\n", lesson.Title)
	fmt.Fprintf(e.config.OutputWriter, "Description: %s\n", lesson.Description)

	// Prompt for confirmation
	fmt.Fprint(e.config.OutputWriter, "\nAccept this lesson? (y/n): ")

	// Read user input
	var reader *bufio.Reader
	if e.config.InputReader != nil {
		reader = bufio.NewReader(e.config.InputReader)
	} else {
		reader = bufio.NewReader(os.Stdin)
	}
	response, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read user input: %w", err)
	}

	response = strings.TrimSpace(strings.ToLower(response))
	if response == "y" || response == "yes" {
		fmt.Fprintf(e.config.OutputWriter, "Lesson accepted! Writing to lessons directory...\n")
		// TODO: Implement lesson writing logic
		return e.writeLessonToDirectory(lesson)
	} else {
		fmt.Fprintf(e.config.OutputWriter, "Lesson rejected.\n")
	}

	return nil
}

func (e *Executor) writeLessonToDirectory(lesson *plan.LessonSummary) error {
	lessonDir := fmt.Sprintf("%s/%s", e.config.LessonsDir, lesson.ID)

	// Create lesson directory
	if err := os.MkdirAll(lessonDir, 0755); err != nil {
		return fmt.Errorf("failed to create lesson directory: %w", err)
	}

	// Write main.go (broken code for students to fix)
	mainContent := `package main

import "fmt"

func main() {
    // TODO: Fix the code below based on the lesson description
    fmt.Println("TODO")
}
`
	if err := os.WriteFile(fmt.Sprintf("%s/main.go", lessonDir), []byte(mainContent), 0644); err != nil {
		return fmt.Errorf("failed to write main.go: %w", err)
	}

	// Write main_test.go (test that students need to make pass)
	testContent := `package main

import (
	"testing"
	"strings"
	"os"
	"io"
)

func TestMain(t *testing.T) {
	output := captureOutput(main)
	if !strings.Contains(output, "Hello") {
		t.Errorf("Expected output to include 'Hello', got: %s", output)
	}
}

// captureOutput runs a function and returns everything it printed to stdout.
func captureOutput(f func()) string {
	r, w, _ := os.Pipe()
	stdout := os.Stdout
	os.Stdout = w

	f()

	w.Close()
	var buf strings.Builder
	io.Copy(&buf, r)
	os.Stdout = stdout

	return buf.String()
}
`
	if err := os.WriteFile(fmt.Sprintf("%s/main_test.go", lessonDir), []byte(testContent), 0644); err != nil {
		return fmt.Errorf("failed to write main_test.go: %w", err)
	}

	// Write README.md
	readmeContent := fmt.Sprintf(`# %s

## Description

%s

---

## Instructions

Edit the main.go file to make the test pass.

Run the test with:
` + "```bash" + `
go test -v
` + "```" + `
`, lesson.Title, lesson.Description)

	if err := os.WriteFile(fmt.Sprintf("%s/README.md", lessonDir), []byte(readmeContent), 0644); err != nil {
		return fmt.Errorf("failed to write README.md: %w", err)
	}

	fmt.Fprintf(e.config.OutputWriter, "Successfully wrote lesson files to %s\n", lessonDir)
	return nil
}
