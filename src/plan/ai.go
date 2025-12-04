package plan

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/firebase/genkit/go/plugins/ollama"
)

func NewAIPlanGenerator() *LessonPlanGenerator {
	return NewLessonPlanGenerator(NewAIContentGenerator())
}

type AIContentGenerator struct {
	provider string
	model    string
	prompt   string
}

func NewAIContentGenerator() *AIContentGenerator {
	return &AIContentGenerator{
		provider: "googleai",
		model:    "googleai/gemini-2.0-flash",
		prompt:   "Generate a single lesson summary for a rustlings-style Go programming course. Create an educational coding lesson that teaches a specific Go concept. Include an ID (like '25_new_concept'), title, and description.",
	}
}

func NewAIContentGeneratorWithProvider(provider, model string) *AIContentGenerator {
	return &AIContentGenerator{
		provider: provider,
		model:    model,
		prompt:   "Generate a single lesson summary for a rustlings-style Go programming course. Create an educational coding lesson that teaches a specific Go concept. Include an ID (like '25_new_concept'), title, and description.",
	}
}

func NewAIContentGeneratorWithPrompt(userPrompt string) *AIContentGenerator {
	enhancedPrompt := fmt.Sprintf("Generate a single lesson summary for a rustlings-style Go programming course about: %s. Create an educational coding lesson that teaches this specific Go concept. Include an ID (like '25_new_concept'), title, and description.", userPrompt)
	return &AIContentGenerator{
		provider: "googleai",
		model:    "googleai/gemini-2.0-flash",
		prompt:   enhancedPrompt,
	}
}

func (a *AIContentGenerator) SetPrompt(prompt string) {
	a.prompt = prompt
}

func (a *AIContentGenerator) GenerateLessonSummary(ctx context.Context) (*LessonSummary, error) {
	var g *genkit.Genkit
	var err error

	switch a.provider {
	case "ollama":
		g, err = genkit.Init(ctx,
			genkit.WithPlugins(&ollama.Ollama{
				ServerAddress: "http://127.0.0.1:11434",
			}),
		)
	default:
		g, err = genkit.Init(ctx,
			genkit.WithPlugins(&googlegenai.GoogleAI{}),
			genkit.WithDefaultModel(a.model),
		)
	}

	if err != nil {
		return nil, fmt.Errorf("could not initialize genkit: %w", err)
	}

	var lesson LessonSummary

	var resp *ai.ModelResponse
	if a.provider == "ollama" {
		resp, err = genkit.Generate(ctx, g,
			ai.WithModelName(a.model),
			ai.WithPrompt(a.prompt),
			ai.WithOutputType(&lesson),
		)
	} else {
		resp, err = genkit.Generate(ctx, g,
			ai.WithPrompt(a.prompt),
			ai.WithOutputType(&lesson),
		)
	}

	if err != nil {
		return nil, fmt.Errorf("could not generate lesson: %w", err)
	}

	log.Printf("AI Response: %s\n", resp.Text())

	if err := json.Unmarshal([]byte(resp.Text()), &lesson); err != nil {
		return nil, fmt.Errorf("could not parse lesson JSON: %w", err)
	}

	log.Printf("Generated lesson: %+v\n", lesson)

	return &lesson, nil
}
