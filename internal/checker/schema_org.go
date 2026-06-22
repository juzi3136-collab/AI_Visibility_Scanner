package checker

import "AI_Visibility_Scanner/internal/model"

func AnalyzeSchemaOrg(extracts []model.PageExtract) model.ReportItem {
	detected := map[string]bool{}
	microdataDetected := false
	rdfaDetected := false
	for _, extract := range extracts {
		for _, schemaType := range extract.SchemaTypes {
			detected[schemaType] = true
		}
		if len(extract.MicrodataTypes) > 0 {
			microdataDetected = true
		}
		if len(extract.RDFaTypes) > 0 {
			rdfaDetected = true
		}
	}

	recommended := []string{"Organization", "Product", "FAQPage"}
	var missing []string
	for _, item := range recommended {
		if !detected[item] {
			missing = append(missing, item)
		}
	}

	score := 88
	result := "检测到 Schema.org 结构化数据。"
	recommendation := "继续覆盖 Organization、Product、FAQPage、Article 等与页面类型匹配的 Schema。"
	if len(detected) == 0 && !microdataDetected && !rdfaDetected {
		score = 25
		result = "未检测到 JSON-LD、Microdata 或 RDFa 结构化数据。"
		recommendation = "为首页和核心页面补充 JSON-LD，优先覆盖 Organization、Product、FAQPage。"
	} else if len(missing) > 0 {
		score = 68
		result = "已检测到部分结构化数据，但推荐类型覆盖不完整。"
		recommendation = "补齐缺失的推荐 Schema 类型，并确保字段完整。"
	}

	return model.ReportItem{
		ID:             "schema_org_structured_data",
		Name:           "Schema.org 结构化数据校验",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}
