package report

import (
	"fmt"
	"strings"
	"time"

	"AI_Visibility_Scanner/internal/checker"
	"AI_Visibility_Scanner/internal/evaluator"
	"AI_Visibility_Scanner/internal/model"
)

const SchemaVersion = "1.0.0"

func Build(ctx *model.ScanContext, completedSteps []string) model.Report {
	// 结构化扫描结果直接进入报告；判断、建议和评分优先采用 LLM 审计结果。
	llmDiagnostic := findLLMAudit(ctx.Diagnostics)
	overall := evaluator.OverallScore(ctx.DimensionScores)
	issues := buildIssues(llmDiagnostic)
	recommendations := buildRecommendations(llmDiagnostic)

	return model.Report{
		ScanID:              ctx.ScanID,
		ReportSchemaVersion: SchemaVersion,
		WebsiteURL:          ctx.Input.WebsiteURL,
		ScannedAt:           time.Now(),
		Status:              ctx.Status,
		Summary: model.Summary{
			OverallScore:         overall,
			Grade:                evaluator.Grade(overall),
			OneSentenceDiagnosis: diagnosisSentence(llmDiagnostic),
			AIVisibilityLevel:    evaluator.VisibilityLevel(overall),
			TopStrengths:         topStrengths(llmDiagnostic),
			TopRisks:             topRisks(llmDiagnostic),
		},
		Scores:          ctx.DimensionScores,
		Diagnostics:     ctx.Diagnostics,
		Issues:          issues,
		Recommendations: recommendations,
		PageAnalysis:    pageAnalysis(ctx.PageExtracts, ctx.FetchedPages),
		TechnicalChecks: model.TechnicalChecks{
			RobotsTXT:   ctx.Robots,
			SitemapXML:  ctx.Sitemap,
			SearchIndex: diagnosticData(ctx.Diagnostics, "search_engine_indexing"),
			Rendering:   diagnosticData(ctx.Diagnostics, "csr_ssr_detection"),
		},
		Metadata: model.Metadata{
			PagesScanned:     len(ctx.PageExtracts),
			MaxPages:         ctx.Input.MaxPages,
			ScanDurationMS:   time.Since(ctx.StartedAt).Milliseconds(),
			WebSearchEnabled: ctx.WebSearchEnabled,
			LLMEnabled:       ctx.LLMEnabled,
			CompletedSteps:   completedSteps,
		},
	}
}

func findLLMAudit(diagnostics []model.DiagnosticResult) *model.DiagnosticResult {
	for idx := range diagnostics {
		if diagnostics[idx].ID == "llm_ai_visibility_audit" && diagnostics[idx].Status != model.DiagnosticSkipped {
			return &diagnostics[idx]
		}
	}
	return nil
}

func buildIssues(llmDiagnostic *model.DiagnosticResult) []model.Issue {
	if llmDiagnostic == nil {
		return nil
	}

	var issues []model.Issue
	for _, finding := range llmKeyFindings(llmDiagnostic) {
		status := stringValue(finding, "status")
		if status != string(model.DiagnosticWarning) && status != string(model.DiagnosticFail) {
			continue
		}
		title := stringValue(finding, "title")
		issues = append(issues, model.Issue{
			ID:              issueID(title, len(issues)+1),
			Severity:        llmDiagnostic.Severity,
			Category:        string(model.CategoryLLMVisibilityAudit),
			Title:           title,
			Description:     stringValue(finding, "evidence"),
			Recommendation:  stringValue(finding, "recommendation"),
			EstimatedImpact: impactFromSeverity(llmDiagnostic.Severity),
			Effort:          "medium",
		})
	}
	return issues
}

func buildRecommendations(llmDiagnostic *model.DiagnosticResult) []model.Recommendation {
	if llmDiagnostic == nil {
		return nil
	}
	items, ok := llmDiagnostic.Data["recommendations"].([]any)
	if !ok {
		return nil
	}

	recommendations := make([]model.Recommendation, 0, len(items))
	for idx, item := range items {
		rec, ok := item.(map[string]any)
		if !ok {
			continue
		}
		recommendations = append(recommendations, model.Recommendation{
			Priority:    intValue(rec, "priority", idx+1),
			Title:       stringValue(rec, "title"),
			Description: stringValue(rec, "description"),
			Impact:      stringValueOrDefault(rec, "impact", "medium"),
			Effort:      stringValueOrDefault(rec, "effort", "medium"),
		})
	}
	return recommendations
}

func pageAnalysis(extracts []model.PageExtract, fetched []model.FetchedPage) []model.PageAnalysis {
	statusByURL := map[string]int{}
	for _, page := range fetched {
		statusByURL[page.URL] = page.StatusCode
	}
	analysis := make([]model.PageAnalysis, 0, len(extracts))
	for idx, extract := range extracts {
		pageType := "page"
		if idx == 0 {
			pageType = "homepage"
		}
		analysis = append(analysis, model.PageAnalysis{
			URL:                 extract.URL,
			FinalURL:            extract.FinalURL,
			PageType:            pageType,
			StatusCode:          statusByURL[extract.URL],
			Title:               extract.Title,
			MetaDescription:     extract.MetaDescription,
			H1:                  extract.H1,
			WordCount:           extract.WordCount,
			HTMLBytes:           extract.HTMLBytes,
			TextBytes:           extract.TextBytes,
			ScriptCount:         extract.ScriptCount,
			RenderMode:          checker.RenderingMode(extract),
			StructuredDataTypes: extract.SchemaTypes,
			SemanticTags:        extract.SemanticTagCounts,
		})
	}
	return analysis
}

func diagnosticData(diagnostics []model.DiagnosticResult, id string) map[string]any {
	for _, diagnostic := range diagnostics {
		if diagnostic.ID == id {
			return diagnostic.Data
		}
	}
	return map[string]any{}
}

func diagnosisSentence(llmDiagnostic *model.DiagnosticResult) string {
	if llmDiagnostic == nil {
		return "已完成结构化扫描，等待 LLM 综合审计生成判断、评分和建议。"
	}
	if summary := stringFromData(llmDiagnostic.Data, "summary"); summary != "" {
		return summary
	}
	return llmDiagnostic.Description
}

func topStrengths(llmDiagnostic *model.DiagnosticResult) []string {
	var strengths []string
	if llmDiagnostic == nil {
		return strengths
	}
	for _, finding := range llmKeyFindings(llmDiagnostic) {
		if stringValue(finding, "status") == string(model.DiagnosticPass) {
			strengths = append(strengths, stringValue(finding, "title"))
		}
	}
	return strengths
}

func topRisks(llmDiagnostic *model.DiagnosticResult) []string {
	var risks []string
	if llmDiagnostic == nil {
		return risks
	}
	for _, finding := range llmKeyFindings(llmDiagnostic) {
		status := stringValue(finding, "status")
		if status == string(model.DiagnosticWarning) || status == string(model.DiagnosticFail) {
			risks = append(risks, stringValue(finding, "title"))
		}
	}
	return risks
}

func llmKeyFindings(llmDiagnostic *model.DiagnosticResult) []map[string]any {
	rawFindings, ok := llmDiagnostic.Data["key_findings"].([]any)
	if !ok {
		return nil
	}
	findings := make([]map[string]any, 0, len(rawFindings))
	for _, item := range rawFindings {
		finding, ok := item.(map[string]any)
		if ok {
			findings = append(findings, finding)
		}
	}
	return findings
}

func stringFromData(data map[string]any, key string) string {
	if data == nil {
		return ""
	}
	value, _ := data[key].(string)
	return strings.TrimSpace(value)
}

func stringValue(data map[string]any, key string) string {
	value, _ := data[key].(string)
	return strings.TrimSpace(value)
}

func stringValueOrDefault(data map[string]any, key string, fallback string) string {
	value := stringValue(data, key)
	if value == "" {
		return fallback
	}
	return value
}

func intValue(data map[string]any, key string, fallback int) int {
	switch value := data[key].(type) {
	case int:
		return value
	case int64:
		return int(value)
	case float64:
		return int(value)
	default:
		return fallback
	}
}

func issueID(title string, index int) string {
	if title == "" {
		return fmt.Sprintf("issue_%d", index)
	}
	return "issue_" + strings.NewReplacer(" ", "_", "/", "_", "\\", "_").Replace(strings.ToLower(title))
}

func impactFromSeverity(severity string) string {
	switch severity {
	case "high":
		return "high"
	case "medium":
		return "medium"
	default:
		return "low"
	}
}
