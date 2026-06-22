package checker

import (
	"strings"
	"unicode/utf8"

	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeTDK(extracts []model.PageExtract, companyName string) model.DiagnosticResult {
	if len(extracts) == 0 {
		return model.DiagnosticResult{
			ID:             "tdk_alignment",
			Category:       model.CategoryAIReadabilityAndStructure,
			Title:          "TDK 匹配度",
			Status:         model.DiagnosticSkipped,
			Severity:       "info",
			Description:    "没有可用页面，无法判断 TDK 匹配度。",
			Recommendation: "确认首页可访问后重新扫描。",
			Data: map[string]any{
				"page_available": false,
			},
		}
	}

	home := extracts[0]
	titleLen := utf8.RuneCountInString(home.Title)
	descLen := utf8.RuneCountInString(home.MetaDescription)
	titleContainsBrand := companyName == "" || strings.Contains(strings.ToLower(home.Title), strings.ToLower(companyName))
	return model.DiagnosticResult{
		ID:             "tdk_alignment",
		Category:       model.CategoryAIReadabilityAndStructure,
		Title:          "TDK 匹配度",
		Status:         model.DiagnosticSkipped,
		Severity:       "info",
		Description:    "TDK 已提取，将由 LLM 判断是否符合品牌定位和页面语义。",
		Recommendation: "结合品牌名、标题、描述和正文样本优化 TDK 表达。",
		Data: map[string]any{
			"page_available":       true,
			"url":                  home.URL,
			"title":                home.Title,
			"description":          home.MetaDescription,
			"keywords":             home.MetaKeywords,
			"title_length":         titleLen,
			"description_length":   descLen,
			"title_contains_brand": titleContainsBrand,
			"judgement_source":     "llm",
		},
	}
}
