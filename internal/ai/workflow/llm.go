package workflow

import (
	"context"

	"AI_Visibility_Scanner/internal/evaluator"
)

type SemanticLLMRunner struct {
	client evaluator.JSONCompleter
}

func NewSemanticLLMRunner(options Options) SemanticLLMRunner {
	if !options.LLMEnabled ||
		options.LLMAPIKey == "" ||
		options.LLMBaseURL == "" ||
		options.LLMModel == "" {
		return SemanticLLMRunner{}
	}

	return SemanticLLMRunner{
		client: evaluator.NewClient(evaluator.ClientOptions{
			APIKey:  options.LLMAPIKey,
			BaseURL: options.LLMBaseURL,
			Model:   options.LLMModel,
			Timeout: options.LLMTimeout,
		}),
	}
}

func (r SemanticLLMRunner) Enabled() bool {
	return r.client != nil
}

func (r SemanticLLMRunner) CompleteJSON(ctx context.Context, systemPrompt string, userPrompt string) (string, error) {
	if !r.Enabled() {
		return "", nil
	}
	return r.client.CompleteJSON(ctx, systemPrompt, userPrompt)
}
