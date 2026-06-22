package checker

import (
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

var contentHubPaths = map[string][]string{
	"blog":         {"/blog", "/articles"},
	"news":         {"/news", "/press"},
	"resources":    {"/resources", "/learn", "/guides"},
	"docs":         {"/docs", "/documentation", "/developer"},
	"help":         {"/help", "/support"},
	"case_studies": {"/case-studies", "/customers", "/cases"},
}

func AnalyzeContentHub(extracts []model.PageExtract, discoveredURLs []string) model.DiagnosticResult {
	// 提取博客、文档、FAQ、资源中心等内容入口信号，判断和建议交给 LLM。
	detected := map[string][]string{}
	for _, rawURL := range discoveredURLs {
		lower := strings.ToLower(rawURL)
		for section, patterns := range contentHubPaths {
			for _, pattern := range patterns {
				if strings.Contains(lower, pattern) {
					detected[section] = append(detected[section], rawURL)
					break
				}
			}
		}
	}

	return model.DiagnosticResult{
		ID:       "content_hub_detection",
		Category: model.CategoryContentQualityAndEntity,
		Title:    "语料中心监测",
		Status:   model.DiagnosticSkipped,
		Severity: "info",
		Data: map[string]any{
			"content_hub_detected": len(detected) > 0,
			"detected_sections":    detected,
			"pages_scanned":        len(extracts),
		},
	}
}
