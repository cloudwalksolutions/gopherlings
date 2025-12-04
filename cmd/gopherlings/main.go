package main

import (
	"fmt"
	"os"

	"github.com/cloudwalksolutions/gopherlings/src/cli"
	"github.com/spf13/cobra"
)

var executor *cli.Executor

func main() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Unable to read home directory", err.Error())
		os.Exit(1)
	}

	executor, err = cli.NewExecutor(cli.Config{
		OutputWriter:       os.Stdout,
		InputReader:        os.Stdin,
		HomeDir:            homeDir,
		LessonPlanFilename: "lesson-plan.yaml",
		LessonsDir:         "lessons",
		TemplatesDir:       "templates",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error initializing executor:", err)
		os.Exit(1)
	}

	rootCmd := &cobra.Command{
		Use:   "gopherlings",
		Short: "Interactive Go learning exercises",
		Long:  "A Go learning platform inspired by Rustlings that provides interactive coding exercises.",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "Show all available lessons",
		RunE: func(cmd *cobra.Command, args []string) error {
			return executor.List()
		},
	}

	doctorCmd := &cobra.Command{
		Use:   "doctor",
		Short: "Verify environment and dependencies",
		RunE: func(cmd *cobra.Command, args []string) error {
			return executor.Doctor()
		},
	}

	runCmd := &cobra.Command{
		Use:   "run",
		Short: "Run a specific lesson with hot reload TUI",
		RunE: func(cmd *cobra.Command, args []string) error {
			return executor.RunLesson()
		},
	}

	generateCmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate lessons from lesson-plan.yaml",
		RunE: func(cmd *cobra.Command, args []string) error {
			return executor.GeneratePlan()
		},
	}

	rootCmd.AddCommand(listCmd, doctorCmd, runCmd, generateCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error executing command:", err)
		os.Exit(1)
	}
}
