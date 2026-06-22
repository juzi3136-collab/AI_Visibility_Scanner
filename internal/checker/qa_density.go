package checker

import (
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeQADensity(extracts []model.PageExtract) model.ReportItem {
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

	score := 30
	result := "未检测到明显 FAQ 或问答格式信号。"
	recommendation := "为核心产品、服务或帮助页面补充 FAQ 区块，并使用 FAQPage Schema。"
	if faqSchemaDetected || questionSignals >= 8 {
		score = 88
		result = "检测到较明确的 FAQ Schema 或问答格式内容。"
		recommendation = "保持问答内容和 FAQPage Schema 一致，覆盖用户常见搜索问题。"
	} else if faqPageDetected || questionSignals >= 3 {
		score = 65
		result = "检测到部分 FAQ/问答信号，但密度偏低或结构化不足。"
		recommendation = "增加问答条目数量，并用清晰的问/答结构组织内容。"
	}

	return model.ReportItem{
		ID:             "qa_format_density",
		Name:           "QA 格式密度",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}
