package workflow

import (
	"context"

	"AI_Visibility_Scanner/internal/evaluator"
)

type webSearchCompleter interface {
	CompleteWebSearchJSON(ctx context.Context, systemPrompt string, userPrompt string) (content string, webSearchTriggered bool, err error)
}

type WebSearchRunner struct {
	client webSearchCompleter
}

func NewWebSearchRunner(options Options) WebSearchRunner {
	if !options.WebSearchEnabled ||
		options.WebSearchAPIKey == "" ||
		options.WebSearchBaseURL == "" ||
		options.WebSearchModel == "" {
		return WebSearchRunner{}
	}

	return WebSearchRunner{
		client: evaluator.NewClient(evaluator.ClientOptions{
			APIKey:  options.WebSearchAPIKey,
			BaseURL: options.WebSearchBaseURL,
			Model:   options.WebSearchModel,
			Timeout: options.WebSearchTimeout,
		}),
	}
}

func (r WebSearchRunner) Enabled() bool {
	return r.client != nil
}

func (r WebSearchRunner) CompleteWebSearchJSON(ctx context.Context, systemPrompt string, userPrompt string) (string, bool, error) {
	if !r.Enabled() {
		return "", false, nil
	}
	return r.client.CompleteWebSearchJSON(ctx, systemPrompt, userPrompt)
}
