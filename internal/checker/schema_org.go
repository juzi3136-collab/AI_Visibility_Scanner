package checker

import "AI_Visibility_Scanner/internal/model"

func AnalyzeSchemaOrg(extracts []model.PageExtract) model.DiagnosticResult {
	// 提取 JSON-LD / Schema.org 类型信号，判断和建议交给 LLM。
	detected := map[string]bool{}
	for _, extract := range extracts {
		for _, schemaType := range extract.SchemaTypes {
			detected[schemaType] = true
		}
	}

	recommended := []string{"Organization", "Product", "FAQPage"}
	var missing []string
	for _, item := range recommended {
		if !detected[item] {
			missing = append(missing, item)
		}
	}

	return model.DiagnosticResult{
		ID:       "schema_org_structured_data",
		Category: model.CategoryAIReadabilityAndStructure,
		Title:    "Schema.org 结构化数据校验",
		Status:   model.DiagnosticSkipped,
		Severity: "info",
		Data: map[string]any{
			"pages_scanned":             len(extracts),
			"detected_types":            keys(detected),
			"missing_recommended_types": missing,
		},
	}
}

func keys(values map[string]bool) []string {
	result := make([]string, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	return result
}
