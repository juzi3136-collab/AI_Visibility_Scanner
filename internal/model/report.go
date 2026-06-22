package model

import (
	"strings"
	"time"
)

const ReportSchemaVersion = "2.0.0"

type Report struct {
	ScanID              string         `json:"scan_id"`               // 扫描 ID
	ReportSchemaVersion string         `json:"report_schema_version"` // 报告结构版本
	WebsiteURL          string         `json:"website_url"`           // 原始官网地址
	NormalizedURL       string         `json:"normalized_url"`        // 规范化后的官网地址
	Domain              string         `json:"domain"`                // 官网域名
	ScannedAt           time.Time      `json:"scanned_at"`            // 报告生成时间
	Status              ScanStatus     `json:"status"`                // 扫描状态
	Stages              []ReportStage  `json:"stages"`                // 三个诊断阶段
	Diagnostics         []ReportItem   `json:"diagnostics"`           // 9 个诊断项
	Metadata            ReportMetadata `json:"metadata"`              // 扫描元信息
}

type ReportStage struct {
	Name        string       `json:"name"`        // 阶段名称
	Diagnostics []ReportItem `json:"diagnostics"` // 当前阶段的诊断项
}

type ReportStageItems struct {
	Name        string       `json:"name"`        // 阶段名称
	Diagnostics []ReportItem `json:"diagnostics"` // 当前阶段的诊断项
}

type ReportItem struct {
	ID             string `json:"id"`                       // 诊断项唯一 ID
	Name           string `json:"name"`                     // 诊断名称
	Score          int    `json:"score"`                    // 诊断分数
	Result         string `json:"result"`                   // 诊断结果
	Recommendation string `json:"recommendation,omitempty"` // 优化建议
}

type ReportMetadata struct {
	PagesScanned     int      `json:"pages_scanned"`             // 实际分析页数
	MaxPages         int      `json:"max_pages"`                 // 页面数上限
	ScanDurationMS   int64    `json:"scan_duration_ms"`          // 扫描耗时
	WebSearchEnabled bool     `json:"web_search_enabled"`        // 是否启用 Kimi web-search
	LLMEnabled       bool     `json:"llm_enabled"`               // 是否启用 LLM
	CompletedSteps   []string `json:"completed_steps,omitempty"` // 已完成步骤
}

func NewReport(ctx *ScanContext) *Report {
	report := &Report{
		ReportSchemaVersion: ReportSchemaVersion,
		ScannedAt:           time.Now(),
	}
	report.UpdateScanInfo(ctx, nil)
	return report
}

func (ctx *ScanContext) EnsureReport() *Report {
	if ctx.Report == nil {
		ctx.Report = NewReport(ctx)
	}
	return ctx.Report
}

func (r *Report) UpdateScanInfo(ctx *ScanContext, completedSteps []string) {
	if r == nil || ctx == nil {
		return
	}
	r.ScanID = ctx.ScanID
	r.WebsiteURL = ctx.Input.WebsiteURL
	r.NormalizedURL = ctx.NormalizedURL
	r.Domain = ctx.Domain
	r.ScannedAt = time.Now()
	r.Status = ctx.Status

	metadata := r.Metadata
	metadata.PagesScanned = len(ctx.PageExtracts)
	metadata.MaxPages = ctx.Input.MaxPages
	metadata.ScanDurationMS = time.Since(ctx.StartedAt).Milliseconds()
	metadata.WebSearchEnabled = ctx.WebSearchEnabled
	metadata.LLMEnabled = ctx.LLMEnabled
	if completedSteps != nil {
		metadata.CompletedSteps = append([]string(nil), completedSteps...)
	}
	r.Metadata = metadata
}

func (r *Report) UpsertStage(stage ReportStageItems) {
	if r == nil {
		return
	}
	for idx := range r.Stages {
		if r.Stages[idx].Name == stage.Name {
			r.Stages[idx].Diagnostics = mergeReportItems(r.Stages[idx].Diagnostics, stage.Diagnostics)
			r.rebuildDiagnostics()
			return
		}
	}
	r.Stages = append(r.Stages, ReportStage{
		Name:        stage.Name,
		Diagnostics: stage.Diagnostics,
	})
	r.rebuildDiagnostics()
}

func (r *Report) RefreshDiagnostics(diagnostics []DiagnosticResult) {
	if r == nil {
		return
	}
	byID := make(map[string]ReportItem, len(diagnostics))
	for _, diagnostic := range diagnostics {
		byID[diagnostic.ID] = ReportItemFromDiagnostic(diagnostic)
	}
	for stageIdx := range r.Stages {
		for itemIdx := range r.Stages[stageIdx].Diagnostics {
			id := r.Stages[stageIdx].Diagnostics[itemIdx].ID
			if item, ok := byID[id]; ok {
				r.Stages[stageIdx].Diagnostics[itemIdx] = item
			}
		}
	}
	r.rebuildDiagnostics()
}

func ReportItemFromDiagnostic(diagnostic DiagnosticResult) ReportItem {
	return ReportItem{
		ID:             diagnostic.ID,
		Name:           diagnostic.Title,
		Score:          scoreValue(diagnostic.Score),
		Result:         reportResult(diagnostic),
		Recommendation: strings.TrimSpace(diagnostic.Recommendation),
	}
}

func mergeReportItems(existing []ReportItem, next []ReportItem) []ReportItem {
	positions := make(map[string]int, len(existing))
	for idx, item := range existing {
		positions[item.ID] = idx
	}
	merged := append([]ReportItem(nil), existing...)
	for _, item := range next {
		if idx, ok := positions[item.ID]; ok {
			merged[idx] = item
			continue
		}
		positions[item.ID] = len(merged)
		merged = append(merged, item)
	}
	return merged
}

func (r *Report) rebuildDiagnostics() {
	diagnostics := make([]ReportItem, 0, 9)
	for _, stage := range r.Stages {
		diagnostics = append(diagnostics, stage.Diagnostics...)
	}
	r.Diagnostics = diagnostics
}

func scoreValue(score *int) int {
	if score == nil {
		return 0
	}
	return *score
}

func reportResult(diagnostic DiagnosticResult) string {
	description := strings.TrimSpace(diagnostic.Description)
	if description != "" {
		return description
	}
	return string(diagnostic.Status)
}
