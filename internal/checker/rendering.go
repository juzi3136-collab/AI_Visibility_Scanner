package checker

import (
	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeRendering(extracts []model.PageExtract) model.DiagnosticResult {
	// 提取 CSR/SSR 判断所需的静态 HTML 信号，判断和建议交给 LLM。
	if len(extracts) == 0 {
		return model.DiagnosticResult{
			ID:       "csr_ssr_detection",
			Category: model.CategoryCrawlabilityAndAIProtocols,
			Title:    "客户端渲染 CSR vs 服务端渲染 SSR 检测",
			Status:   model.DiagnosticSkipped,
			Severity: "info",
			Data: map[string]any{
				"page_available": false,
			},
		}
	}

	homepage := extracts[0]
	textRatio := 0.0
	if homepage.HTMLBytes > 0 {
		textRatio = float64(homepage.TextBytes) / float64(homepage.HTMLBytes)
	}

	renderMode := "likely_ssr"
	if homepage.WordCount < 80 || (homepage.ScriptCount >= 25 && textRatio < 0.02) {
		renderMode = "likely_csr"
	} else if homepage.WordCount < 180 || textRatio < 0.03 {
		renderMode = "partial_ssr"
	}

	return model.DiagnosticResult{
		ID:       "csr_ssr_detection",
		Category: model.CategoryCrawlabilityAndAIProtocols,
		Title:    "客户端渲染 CSR vs 服务端渲染 SSR 检测",
		Status:   model.DiagnosticSkipped,
		Severity: "info",
		Data: map[string]any{
			"page_available":     true,
			"url":                homepage.URL,
			"render_mode":        renderMode,
			"html_bytes":         homepage.HTMLBytes,
			"visible_text_bytes": homepage.TextBytes,
			"word_count":         homepage.WordCount,
			"script_count":       homepage.ScriptCount,
			"text_to_html_ratio": textRatio,
		},
	}
}

func RenderingMode(extract model.PageExtract) string {
	// 给报告页面分析复用的渲染模式判断。
	textRatio := 0.0
	if extract.HTMLBytes > 0 {
		textRatio = float64(extract.TextBytes) / float64(extract.HTMLBytes)
	}
	if extract.WordCount < 80 || (extract.ScriptCount >= 25 && textRatio < 0.02) {
		return "likely_csr"
	}
	if extract.WordCount < 180 || textRatio < 0.03 {
		return "partial_ssr"
	}
	return "likely_ssr"
}
