package workflow

import (
	"context"
	"fmt"
	"time"

	"AI_Visibility_Scanner/internal/model"
)

type Options struct {
	LLMAPIKey  string        // LLM API 密钥
	LLMBaseURL string        // LLM 基础地址
	LLMEnabled bool          // 是否启用 Kimi web-search 和语义判断
	LLMModel   string        // LLM 模型名
	LLMTimeout time.Duration // LLM 请求超时时间
}

type Scanner struct {
	Planner  Planner  // 生成扫描计划，这里是固定流程
	Executor Executor // 执行器
	Options  Options  // 配置项
}

func NewScanner(options Options) Scanner {
	// 将外部配置注入执行器。
	executor := NewExecutor()
	executor.LLMAPIKey = options.LLMAPIKey   // KimiAPI key。
	executor.LLMBaseURL = options.LLMBaseURL // OpenAI-compatible endpoint。
	executor.LLMEnabled = options.LLMEnabled // 控制 Kimi web-search 和语义判断。
	executor.LLMModel = options.LLMModel     // Kimi 模型。
	executor.LLMTimeout = options.LLMTimeout // Kimi 调用可能较慢。

	return Scanner{
		Planner:  NewPlanner(),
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
		ScanID:      newScanID(),             // 用于串起本次扫描的所有结果。
		Input:       request,                 // 保留原始请求，后续报告会用到。
		Status:      model.ScanStatusRunning, // 扫描状态。
		CurrentStep: model.StepCreated,       // 当前步骤。
		StartedAt:   time.Now(),              // 用于计算扫描耗时。
	}

	// Planner 决定步骤，Executor 负责按步骤推进上下文。
	plan := s.Planner.BuildPlan(request)
	if err := s.Executor.Execute(ctx, scanCtx, plan); err != nil {
		return scanCtx.Report, err
	}
	if scanCtx.Report == nil {
		return nil, fmt.Errorf("扫描已完成，但未生成报告")
	}
	return scanCtx.Report, nil
}

func newScanID() string {
	return "scan_" + time.Now().Format("20060102150405")
}
