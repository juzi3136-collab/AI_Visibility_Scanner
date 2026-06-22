package checker

import (
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeQADensity(extracts []model.PageExtract) model.DiagnosticResult {
	// 统计问答式表达密度，判断和建议交给 LLM。
	questionSignals := 0
	faqPageDetected := false
	faqSchemaDetected := false
	for _, extract := range extracts {
		lowerURL := strings.ToLower(extract.URL)
		if strings.Contains(lowerURL, "faq") || strings.Contains(lowerURL, "help") || strings.Contains(lowerURL, "support") {
			faqPageDetected = true
		}
		for _, schemaType := range extract.SchemaTypes {
			if strings.EqualFold(schemaType, "FAQPage") {
				faqSchemaDetected = true
			}
		}
		text := strings.ToLower(extract.BodyText)
		questionSignals += strings.Count(text, "?")
		questionSignals += strings.Count(text, "faq")
		questionSignals += strings.Count(text, "frequently asked")
		questionSignals += strings.Count(text, "常见问题")
		questionSignals += strings.Count(text, "问：")
		questionSignals += strings.Count(text, "答：")
	}

	return model.DiagnosticResult{
		ID:       "qa_format_density",
		Category: model.CategoryContentQualityAndEntity,
		Title:    "QA 格式密度",
		Status:   model.DiagnosticSkipped,
		Severity: "info",
		Data: map[string]any{
			"pages_scanned":       len(extracts),
			"faq_page_detected":   faqPageDetected,
			"faq_schema_detected": faqSchemaDetected,
			"question_signals":    questionSignals,
		},
	}
}
