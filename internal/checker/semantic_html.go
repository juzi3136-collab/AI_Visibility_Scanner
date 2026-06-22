package checker

import "AI_Visibility_Scanner/internal/model"

func AnalyzeSemanticHTML(extracts []model.PageExtract) model.DiagnosticResult {
	// 提取 H1 和 header/main/footer/section 等语义结构信号，判断和建议交给 LLM。
	if len(extracts) == 0 {
		return model.DiagnosticResult{
			ID:       "semantic_html_structure",
			Category: model.CategoryAIReadabilityAndStructure,
			Title:    "语义化 HTML 标签分析",
			Status:   model.DiagnosticSkipped,
			Severity: "info",
			Data: map[string]any{
				"page_available": false,
			},
		}
	}

	home := extracts[0]
	missing := []string{}
	for _, tag := range []string{"header", "main", "footer"} {
		if home.SemanticTagCounts[tag] == 0 {
			missing = append(missing, tag)
		}
	}

	return model.DiagnosticResult{
		ID:       "semantic_html_structure",
		Category: model.CategoryAIReadabilityAndStructure,
		Title:    "语义化 HTML 标签分析",
		Status:   model.DiagnosticSkipped,
		Severity: "info",
		Data: map[string]any{
			"page_available":      true,
			"url":                 home.URL,
			"semantic_tag_counts": home.SemanticTagCounts,
			"h1":                  home.H1,
			"h2_count":            len(home.H2),
			"div_count":           home.DivCount,
			"missing_core_tags":   missing,
		},
	}
}
