package workflow

import (
	"context"
	"time"

	"AI_Visibility_Scanner/internal/model"
)

type Options struct {
	LLMAPIKey        string
	LLMBaseURL       string
	LLMEnabled       bool
	LLMModel         string
	LLMTimeout       time.Duration
	WebSearchAPIKey  string
	WebSearchBaseURL string
	WebSearchEnabled bool
	WebSearchModel   string
	WebSearchTimeout time.Duration
	FetchConcurrency int
}

type Scanner struct {
	Executor Executor // 执行器
	Options  Options  // 配置项
}

func NewScanner(options Options) Scanner {
	// 将外部配置注入执行器。
	executor := NewExecutor()
	executor.LLMAPIKey = options.LLMAPIKey
	executor.LLMBaseURL = options.LLMBaseURL
	executor.LLMEnabled = options.LLMEnabled
	executor.LLMModel = options.LLMModel
	executor.LLMTimeout = options.LLMTimeout
	executor.WebSearchAPIKey = options.WebSearchAPIKey
	executor.WebSearchBaseURL = options.WebSearchBaseURL
	executor.WebSearchEnabled = options.WebSearchEnabled
	executor.WebSearchModel = options.WebSearchModel
	executor.WebSearchTimeout = options.WebSearchTimeout
	executor.FetchConcurrency = options.FetchConcurrency

	return Scanner{
		Executor: executor,
		Options:  options,
	}
}

func (s Scanner) Scan(ctx context.Context, request model.ScanRequest) (*model.Report, error) {
	// MaxPages 不传时给默认值，避免无限制抓取。
	if request.MaxPages <= 0 {
		request.MaxPages = 10
	}

	scanCtx := &model.ScanContext{
		Input: request, // 保留原始请求，后续报告会用到。
	}

	if err := s.Executor.Execute(ctx, scanCtx); err != nil {
		return scanCtx.Report, err
	}
	return scanCtx.Report, nil
}
