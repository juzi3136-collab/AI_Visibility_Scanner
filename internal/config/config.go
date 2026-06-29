package config

import (
	"AI_Visibility_Scanner/internal/ai/workflow"
	"os"
	"time"
)

type Config struct {
	LLMAPIKey        string
	LLMBaseURL       string
	LLMModel         string
	LLMTimeout       time.Duration
	WebSearchAPIKey  string
	WebSearchBaseURL string
	WebSearchModel   string
	WebSearchTimeout time.Duration
}

func Load() Config {
	webAearchAPIKey := os.Getenv("KIMI_API_KEY") //目前只适配了kimi_web_serch
	webSearchBaseURL := "https://api.moonshot.cn/v1"
	webSearchModel := "kimi-k2.6"
	webSearchTimeout := 40 * time.Second
	//llmAPIKey := os.Getenv("AVS_LLM_API_KEY")
	//llmBaseURL := os.Getenv("AVS_LLM_BASE_URL")
	//llmModel := os.Getenv("AVS_LLM_MODEL")
	llmAPIKey := webAearchAPIKey
	llmBaseURL := webSearchBaseURL
	llmModel := webSearchModel
	llmTimeout := 300 * time.Second

	return Config{
		LLMAPIKey:        llmAPIKey,
		LLMBaseURL:       llmBaseURL,
		LLMModel:         llmModel,
		LLMTimeout:       llmTimeout,
		WebSearchAPIKey:  webAearchAPIKey,
		WebSearchBaseURL: webSearchBaseURL,
		WebSearchModel:   webSearchModel,
		WebSearchTimeout: webSearchTimeout,
	}
}

func (c Config) WorkflowOptions() workflow.Options {
	return workflow.Options{
		LLMAPIKey:        c.LLMAPIKey,
		LLMBaseURL:       c.LLMBaseURL,
		LLMEnabled:       true,
		LLMModel:         c.LLMModel,
		LLMTimeout:       c.LLMTimeout,
		WebSearchAPIKey:  c.WebSearchAPIKey,
		WebSearchBaseURL: c.WebSearchBaseURL,
		WebSearchEnabled: true,
		WebSearchModel:   c.WebSearchModel,
		WebSearchTimeout: c.WebSearchTimeout,
		FetchConcurrency: 4,
	}
}
