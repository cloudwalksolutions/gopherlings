package plan

import (
	"context"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type LessonPlanContentGenerator interface {
	GenerateLessonSummary(ctx context.Context) (*LessonSummary, error)
}

type LessonPlanGenerator struct {
	contentGenerator LessonPlanContentGenerator
	lessonPlan       *LessonPlan
}

func NewLessonPlanGenerator(contentGenerator LessonPlanContentGenerator) *LessonPlanGenerator {
	return &LessonPlanGenerator{
		contentGenerator: contentGenerator,
	}
}

func (lpg *LessonPlanGenerator) GeneratePlan(ctx context.Context, filename string, numLessons int) (*LessonPlan, error) {
	var lessons []LessonSummary
	for i := 0; i < numLessons; i++ {
		newLesson, err := lpg.contentGenerator.GenerateLessonSummary(ctx)
		if err != nil {
			return nil, fmt.Errorf("unable to generate lesson content: %w", err)
		}
		lessons = append(lessons, *newLesson)
	}

	content, err := yaml.Marshal(LessonPlan{Lessons: lessons})
	if err != nil {
		return nil, fmt.Errorf("unable to marshal lesson plan: %w", err)
	}

	if err = os.WriteFile(filename, content, 0o755); err != nil {
		return nil, fmt.Errorf("unable to write to lesson plan file: %w", err)
	}

	lessonPlan, err := LoadPlan(filename)
	if err != nil {
		return nil, fmt.Errorf("unable to load generated plan: %w", err)
	}

	lpg.lessonPlan = lessonPlan
	return lessonPlan, nil
}

type ArrayContentGenerator struct {
	lessons            []LessonSummary
	currentLessonIndex int
}

func NewArrayContentGenerator(lessons []LessonSummary) *ArrayContentGenerator {
	return &ArrayContentGenerator{lessons: lessons}
}

func (s *ArrayContentGenerator) GenerateLessonSummary(ctx context.Context) (*LessonSummary, error) {
	lesson := s.lessons[s.currentLessonIndex]
	if s.currentLessonIndex < len(s.lessons)-1 {
		s.currentLessonIndex += 1
	}
	return &lesson, nil
}

func NewSimplePlanGenerator() *LessonPlanGenerator {
	lessons := []LessonSummary{
		{
			ID:          "00_hello_world",
			Title:       "Hello World",
			Description: "Introduce printing to console",
		},
		{
			ID:          "01_variables",
			Title:       "Variables",
			Description: "Introduce variables",
		},
		{
			ID:          "02_functions",
			Title:       "Functions",
			Description: "Introduce functions",
		},
	}
	contentGenerator := NewArrayContentGenerator(lessons)
	planGenerator := NewLessonPlanGenerator(contentGenerator)

	return planGenerator
}

