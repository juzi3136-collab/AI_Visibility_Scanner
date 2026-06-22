package checker

import (
	"strings"
	"unicode/utf8"

	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeTDK(extracts []model.PageExtract, companyName string) model.DiagnosticResult {
	// 提取 title、description 和品牌词匹配信号，判断和建议交给 LLM。
	if len(extracts) == 0 {
		return model.DiagnosticResult{
			ID:       "tdk_alignment",
			Category: model.CategoryAIReadabilityAndStructure,
			Title:    "TDK 匹配度",
			Status:   model.DiagnosticSkipped,
			Severity: "info",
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
		ID:       "tdk_alignment",
		Category: model.CategoryAIReadabilityAndStructure,
		Title:    "TDK 匹配度",
		Status:   model.DiagnosticSkipped,
		Severity: "info",
		Data: map[string]any{
			"page_available":       true,
			"url":                  home.URL,
			"title":                home.Title,
			"description":          home.MetaDescription,
			"keywords":             home.MetaKeywords,
			"title_length":         titleLen,
			"description_length":   descLen,
			"title_contains_brand": titleContainsBrand,
		},
	}
}
