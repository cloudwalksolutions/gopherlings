package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"gopkg.in/yaml.v3"

	"github.com/cloudwalksolutions/gopherlings/src/plan"
)

func main() {
	data, err := os.ReadFile("lesson-plan.yaml")
	if err != nil {
		fmt.Printf("Error reading lesson-plan.yaml: %v\n", err)
		os.Exit(1)
	}

	var p plan.LessonPlan
	if err := yaml.Unmarshal(data, &p); err != nil {
		fmt.Printf("Error parsing YAML: %v\n", err)
		os.Exit(1)
	}

	for _, lesson := range p.Lessons {
		dir := filepath.Join("lessons", lesson.ID)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Printf("Error creating lesson dir %s: %v\n", dir, err)
			continue
		}

		// Template files
		createFileFromTemplate("templates/main.go.tpl", filepath.Join(dir, "main.go"), lesson)
		createFileFromTemplate("templates/main_test.go.tpl", filepath.Join(dir, "main_test.go"), struct {
			Goal plan.LessonGoal
		}{
			Goal: plan.LessonGoal{
				Type:  "test_pass",
				Tests: []string{"Test" + toCamel(lesson.ID)},
			},
		})
		createFileFromTemplate("templates/readme.md.tpl", filepath.Join(dir, "README.md"), lesson)

		// Config file
		configPath := filepath.Join(dir, ".config.json")
		if _, err := os.Stat(configPath); err == nil {
			fmt.Println("Skipping .config.json (already exists):", lesson.ID)
			continue
		}

		cfg := plan.LessonSummary{
			ID:              lesson.ID,
			Title:           lesson.Title,
			Description:     lesson.Description,
			LongDescription: "",
			Difficulty:      1,
			Topics:          []string{},
			Dependencies:    []string{},
			Hint:            "",
			ProverbID:       "",
			Goal: plan.LessonGoal{
				Type:  "test_pass",
				Tests: []string{"Test" + toCamel(lesson.ID)},
			},
			Constraints: plan.LessonLimits{
				EditableLines:   []string{},
				ForbiddenTokens: []string{},
			},
		}
		jsonBytes, _ := json.MarshalIndent(cfg, "", "  ")
		os.WriteFile(configPath, jsonBytes, 0o644)
		fmt.Println("Created lesson:", lesson.ID)
	}
}

func createFileFromTemplate(tplPath string, outPath string, data any) {
	if _, err := os.Stat(outPath); err == nil {
		fmt.Println("Skipping", outPath)
		return
	}
	raw, err := os.ReadFile(tplPath)
	if err != nil {
		fmt.Printf("Error reading template %s: %v\n", tplPath, err)
		return
	}
	t := template.Must(template.New("").Parse(string(raw)))
	f, err := os.Create(outPath)
	if err != nil {
		fmt.Printf("Error creating %s: %v\n", outPath, err)
		return
	}
	defer f.Close()
	t.Execute(f, data)
}

func toCamel(s string) string {
	var out []byte
	capNext := true
	for i := 0; i < len(s); i++ {
		if s[i] == '_' || s[i] == '-' {
			capNext = true
			continue
		}
		if capNext {
			out = append(out, byte(toUpper(s[i])))
			capNext = false
		} else {
			out = append(out, s[i])
		}
	}
	return string(out)
}

func toUpper(b byte) byte {
	if b >= 'a' && b <= 'z' {
		return b - 32
	}
	return b
}
