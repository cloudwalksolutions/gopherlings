package testutils

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwalksolutions/gopherlings/src/plan"

	"github.com/cloudwalksolutions/gopherlings/src/cli"
)

type TestExecutor struct {
	*cli.Executor
	TestID  string
	RootDir string
	Config  cli.Config
	Output  *bytes.Buffer
}

func NewTestExecutor(configs ...cli.Config) (*TestExecutor, error) {
	var config cli.Config

	out := bytes.NewBufferString("")
	testID := fmt.Sprintf("test-executor-%d", rand.Intn(100000000))
	if err := os.MkdirAll(testID, 0o755); err != nil {
		return nil, fmt.Errorf("unable to create directory: %w", err)
	}

	defaultConfig := cli.Config{
		OutputWriter:       out,
		InputReader:        bytes.NewReader([]byte("y\n")), // Default to accepting (mock bypasses lesson prompt)
		HomeDir:            testID,
		LessonPlanFilename: filepath.Join(testID, "test-plan.yaml"),
		LessonsDir:         filepath.Join(testID, "test-lessons"),
		TemplatesDir:       filepath.Join(testID, "test-templates"),
	}

	if len(configs) == 0 {
		config = defaultConfig
	} else {
		config = configs[0]
	}

	if config.OutputWriter == nil {
		config.OutputWriter = defaultConfig.OutputWriter
	}

	if config.InputReader == nil {
		config.InputReader = defaultConfig.InputReader
	}

	if config.HomeDir == "" {
		config.HomeDir = defaultConfig.HomeDir
	}

	if config.LessonPlanFilename == "" {
		config.LessonPlanFilename = defaultConfig.LessonPlanFilename
	}

	if config.LessonsDir == "" {
		config.LessonsDir = defaultConfig.LessonsDir
	}

	if _, err := plan.LoadPlan(config.LessonPlanFilename); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			_ = os.Remove(config.LessonPlanFilename)
			lpg := plan.NewSimplePlanGenerator()
			if _, err = lpg.GeneratePlan(context.Background(), config.LessonPlanFilename, 3); err != nil {
				return nil, fmt.Errorf("unable to generate plan file: %w", err)
			}
		} else {
			return nil, fmt.Errorf("unable to load plan file: %w", err)
		}
	}

	if config.TemplatesDir == "" {
		config.TemplatesDir = defaultConfig.TemplatesDir
	}

	mkdir := func(dir string) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			panic(fmt.Sprintf("Failed to create directory %s: %v", dir, err))
		}
	}

	mkdir(config.HomeDir)
	mkdir(config.LessonsDir)
	mkdir(config.TemplatesDir)

	executor, err := cli.NewExecutor(config)
	if err != nil {
		return nil, fmt.Errorf("unable to create executor: %w", err)
	}

	return &TestExecutor{
		TestID:   testID,
		RootDir:  testID,
		Config:   config,
		Output:   out,
		Executor: executor,
	}, nil
}

func (t *TestExecutor) GeneratePlan() error {
	return t.Executor.GeneratePlan()
}

func (t *TestExecutor) GeneratePlanWithGenerator(contentGenerator plan.LessonPlanContentGenerator) error {
	return t.Executor.GeneratePlanWithGenerator(contentGenerator)
}

func (t *TestExecutor) GeneratePlanWithMock() error {
	mockGenerator := plan.NewArrayContentGenerator([]plan.LessonSummary{
		{
			ID:          "25_test_lesson",
			Title:       "Test Lesson",
			Description: "A test lesson for automated testing",
		},
	})
	
	// For mock tests, bypass user input by calling the internal method directly
	ctx := context.Background()
	lesson, err := mockGenerator.GenerateLessonSummary(ctx)
	if err != nil {
		return fmt.Errorf("failed to generate lesson: %w", err)
	}

	// Display the generated lesson
	fmt.Fprintf(t.Config.OutputWriter, "Generating plan with AI...\n")
	fmt.Fprintf(t.Config.OutputWriter, "\nGenerated lesson:\n")
	fmt.Fprintf(t.Config.OutputWriter, "ID: %s\n", lesson.ID)
	fmt.Fprintf(t.Config.OutputWriter, "Title: %s\n", lesson.Title)
	fmt.Fprintf(t.Config.OutputWriter, "Description: %s\n", lesson.Description)

	// Prompt for confirmation
	fmt.Fprint(t.Config.OutputWriter, "\nAccept this lesson? (y/n): ")

	// Read user input
	var reader *bufio.Reader
	if t.Config.InputReader != nil {
		reader = bufio.NewReader(t.Config.InputReader)
	} else {
		reader = bufio.NewReader(os.Stdin)
	}
	response, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read user input: %w", err)
	}

	response = strings.TrimSpace(strings.ToLower(response))
	if response == "y" || response == "yes" {
		fmt.Fprintf(t.Config.OutputWriter, "Lesson accepted! Writing to lessons directory...\n")
		return t.writeLessonToDirectory(lesson)
	} else {
		fmt.Fprintf(t.Config.OutputWriter, "Lesson rejected.\n")
	}

	return nil
}

func (t *TestExecutor) writeLessonToDirectory(lesson *plan.LessonSummary) error {
	lessonDir := fmt.Sprintf("%s/%s", t.Config.LessonsDir, lesson.ID)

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
`+"```bash"+`
go test -v
`+"```"+`
`, lesson.Title, lesson.Description)

	if err := os.WriteFile(fmt.Sprintf("%s/README.md", lessonDir), []byte(readmeContent), 0644); err != nil {
		return fmt.Errorf("failed to write README.md: %w", err)
	}

	fmt.Fprintf(t.Config.OutputWriter, "Successfully wrote lesson files to %s\n", lessonDir)
	return nil
}

func (t *TestExecutor) Cleanup() {
	_ = os.RemoveAll(t.RootDir)
	_ = os.Remove(t.Config.LessonPlanFilename)
	_ = os.Remove(t.Config.LessonsDir)
	_ = os.Remove(t.Config.TemplatesDir)
}
