package plan

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type LessonGoal struct {
	Type  string   `json:"type"`
	Tests []string `json:"tests"`
}

type LessonLimits struct {
	EditableLines   []string `json:"editable_lines"`
	ForbiddenTokens []string `json:"forbidden_tokens"`
}

type LessonSummary struct {
	ID              string       `yaml:"id" json:"id"`
	Title           string       `yaml:"title" json:"title"`
	Description     string       `yaml:"description" json:"description"`
	LongDescription string       `yaml:"-" json:"long_description"`
	Difficulty      int          `yaml:"-" json:"difficulty"`
	Topics          []string     `yaml:"-" json:"topics"`
	Dependencies    []string     `yaml:"-" json:"dependencies"`
	Hint            string       `yaml:"-" json:"hint"`
	ProverbID       string       `yaml:"-" json:"proverb_id"`
	Goal            LessonGoal   `yaml:"-" json:"goal"`
	Constraints     LessonLimits `yaml:"-" json:"constraints"`
}

type LessonPlan struct {
	Lessons            []LessonSummary `yaml:"lessons"`
	CompletedLessons   []string        `yaml:"-" json:"completed_lessons"`
	CurrentLessonID    string          `yaml:"-" json:"current_lesson"`
	CurrentLessonIndex string          `yaml:"-" json:"-"`
}

func LoadPlan(path string) (*LessonPlan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var plan LessonPlan
	if err = yaml.Unmarshal(data, &plan); err != nil {
		return nil, err
	}

	return &plan, nil
}

func (lp *LessonPlan) SaveState(path string) error {
	data, err := json.MarshalIndent(lp, "", "  ")
	if err != nil {
		return fmt.Errorf("unable to marshal lesson plan json: %w", err)
	}

	_ = os.MkdirAll(filepath.Dir(path), 0o755)

	if err = os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("unable to write to state file: %w", err)
	}

	return nil
}

func (p *LessonPlan) LoadState(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return errors.New("state file not found")
	}

	if err = json.Unmarshal(data, p); err != nil {
		return fmt.Errorf("unable to marshal lesson plan state: %w", err)
	}

	return nil
}

func (lp *LessonPlan) CurrentIndex() int {
	for i, lesson := range lp.Lessons {
		if lesson.ID == lp.CurrentLessonID {
			return i
		}
	}
	return 0
}

func (lp *LessonPlan) NextLessonID() string {
	i := lp.CurrentIndex()
	if i < len(lp.Lessons)-1 {
		return lp.Lessons[i+1].ID
	}
	return lp.CurrentLessonID
}

func (lp *LessonPlan) PrevLessonID() string {
	i := lp.CurrentIndex()
	if i > 0 {
		return lp.Lessons[i-1].ID
	}
	return lp.CurrentLessonID
}

func (lp *LessonPlan) GoForward() {
	next := lp.NextLessonID()
	if next != lp.CurrentLessonID {
		lp.CompletedLessons = append(lp.CompletedLessons, lp.CurrentLessonID)
		lp.CurrentLessonID = next
	}
}

func (lp *LessonPlan) GoBack() {
	prev := lp.PrevLessonID()
	if prev != lp.CurrentLessonID {
		lp.CurrentLessonID = prev
	}
}
