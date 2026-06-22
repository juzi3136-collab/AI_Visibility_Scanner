package workflow

import (
	"context"
	"fmt"
	"time"

	"AI_Visibility_Scanner/internal/model"
)

type Options struct {
	LLMAPIKey  string // LLM API 密钥
	LLMBaseURL string // LLM 基础地址
	LLMEnabled bool   // 是否启用 LLM 审计和联网搜索
	LLMModel   string // LLM 模型名
}

type Scanner struct {
	Planner  Planner  // 生成扫描计划，这里是固定流程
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
		ScanID:          newScanID(),
		Input:           request,
		Status:          model.ScanStatusRunning, //扫描状态
		CurrentStep:     model.StepCreated,       //扫描步骤
		StartedAt:       time.Now(),
		DimensionScores: map[string]model.DimensionScore{},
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
