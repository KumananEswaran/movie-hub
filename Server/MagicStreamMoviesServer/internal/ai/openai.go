// Package ai talks to the language model.
package ai

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

type OpenAI struct {
	apiKey   string
	template string
}

func NewOpenAI(apiKey, template string) *OpenAI {
	return &OpenAI{apiKey: apiKey, template: template}
}

// Classify asks the model which of the labels best describes the review.
func (o *OpenAI) Classify(ctx context.Context, review string, labels []string) (string, error) {
	if o.apiKey == "" {
		return "", errors.New("OPENAI_API_KEY is not set")
	}

	llm, err := openai.New(openai.WithToken(o.apiKey), openai.WithModel("gpt-4o-mini"))
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	prompt := strings.Replace(o.template, "{rankings}", strings.Join(labels, ","), 1)
	return llms.GenerateFromSinglePrompt(ctx, llm, prompt+review)
}
