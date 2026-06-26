package workflow

import (
	"context"
	"time"

	"AI_Visibility_Scanner/internal/model"
)

type Options struct {
	LLMAPIKey        string        // LLM API 密钥
	LLMBaseURL       string        // LLM 基础地址
	LLMEnabled       bool          // 是否启用系统大脑的 LLM 语义判断
	LLMModel         string        // LLM 模型名
	LLMTimeout       time.Duration // LLM 请求超时时间
	WebSearchAPIKey  string        // Kimi web-search API 密钥
	WebSearchBaseURL string        // Kimi web-search 基础地址
	WebSearchEnabled bool          // 是否启用独立搜索能力
	WebSearchModel   string        // Kimi web-search 模型名
	WebSearchTimeout time.Duration // Kimi web-search 请求超时时间
	FetchConcurrency int           // 页面抓取并发数
}

type Scanner struct {
	Executor Executor // 执行器
	Options  Options  // 配置项
}

func NewScanner(options Options) Scanner {
	// 将外部配置注入执行器。
	executor := NewExecutor()
	executor.LLMAPIKey = options.LLMAPIKey   // KimiAPI key。
	executor.LLMBaseURL = options.LLMBaseURL // OpenAI-compatible endpoint。
	executor.LLMEnabled = options.LLMEnabled // 控制系统大脑的语义判断。
	executor.LLMModel = options.LLMModel     // Kimi 模型。
	executor.LLMTimeout = options.LLMTimeout // Kimi 调用可能较慢。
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
