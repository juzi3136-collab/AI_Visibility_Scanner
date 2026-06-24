package checker

import (
	"fmt"
	"sort"
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeSchemaOrg(extracts []model.PageExtract) model.ReportItem {
	detected := map[string]bool{}
	jsonLDCount := 0
	microdataDetected := false
	rdfaDetected := false
	for _, extract := range extracts {
		jsonLDCount += len(extract.JSONLDBlocks)
		for _, schemaType := range extract.SchemaTypes {
			if normalized := normalizeSchemaType(schemaType); normalized != "" {
				detected[normalized] = true
			}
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

	detectedTypes := sortedSchemaTypes(detected)
	coverage := schemaCoverage(recommended, missing)
	formatText := schemaFormatText(jsonLDCount, microdataDetected, rdfaDetected)
	recommendedText := strings.Join(recommended, "、")

	score := 88
	result := fmt.Sprintf(
		"已检测到 Schema.org 结构化数据，当前结构化数据格式包括：%s；已识别类型：%s。以官网常用的 %s 作为推荐覆盖基线，当前覆盖 %d/%d，达成率 %.0f%%。这说明页面已经向搜索引擎和 AI crawler 提供了一部分机器可读实体信息，但仍需继续确认类型是否与页面业务角色匹配，以及关键字段是否完整。",
		formatText,
		schemaTypeText(detectedTypes),
		recommendedText,
		len(recommended)-len(missing),
		len(recommended),
		coverage*100,
	)
	recommendation := "建议继续维护标准 JSON-LD，并按页面类型补充 Organization、Product、FAQPage、Article、BreadcrumbList 等 Schema；其中 Organization 应描述公司主体信息，Product/Service 应描述产品或服务参数，FAQPage 应承载常见问答，字段内容需与页面可见正文保持一致。"
	if len(detected) == 0 && !microdataDetected && !rdfaDetected {
		score = 25
		result = fmt.Sprintf(
			"未检测到 JSON-LD、Microdata 或 RDFa 结构化数据。当前页面主要依赖普通 HTML 文本向 AI crawler 传递公司、产品和问答信息，缺少标准 Schema.org 标签后，搜索引擎和生成式 AI 需要自行从正文中推断实体关系，理解成本更高，也更容易遗漏关键业务信息。以官网常用的 %s 作为推荐覆盖基线，当前覆盖 0/%d，达成率 0%%。",
			recommendedText,
			len(recommended),
		)
		recommendation = "建议优先在首页和核心落地页补充 JSON-LD 结构化数据：使用 Organization 描述公司名称、官网 URL、Logo、联系方式和官方账号；使用 Product 或 Service 描述核心产品/服务、服务对象、适用场景和参数；使用 FAQPage 承载用户常见问题与答案。上线后应使用结构化数据测试工具校验 JSON-LD 是否可解析，并确保 Schema 内容与页面可见正文一致。"
	} else if len(missing) > 0 {
		score = 68
		result = fmt.Sprintf(
			"已检测到部分 Schema.org 结构化数据，当前结构化数据格式包括：%s；已识别类型：%s。以官网常用的 %s 作为推荐覆盖基线，当前覆盖 %d/%d，达成率 %.0f%%，缺失类型包括：%s。说明页面已经具备一定机器可读基础，但公司主体、产品/服务参数或问答内容的标准化表达仍不完整，AI crawler 仍需要从普通正文中补充推断页面含义。",
			formatText,
			schemaTypeText(detectedTypes),
			recommendedText,
			len(recommended)-len(missing),
			len(recommended),
			coverage*100,
			strings.Join(missing, "、"),
		)
		recommendation = fmt.Sprintf(
			"建议优先补齐缺失的 %s，并尽量采用 JSON-LD 放在页面 head 或主体 HTML 中。Organization 用于明确公司实体、官网、Logo、联系方式、地址和 sameAs 官方渠道；Product/Service 用于描述产品或服务名称、参数、适用场景、服务区域和提供方；FAQPage 用于把页面中的常见问题转成标准问答对。补充后需检查 Schema 字段是否与 Title、Description、正文、产品说明和 FAQ 文案一致，避免结构化数据与页面可见内容口径冲突。",
			strings.Join(missing, "、"),
		)
	}

	return model.ReportItem{
		ID:             "schema_org_structured_data",
		Name:           "Schema.org 结构化数据校验",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}

func normalizeSchemaType(schemaType string) string {
	schemaType = strings.TrimSpace(schemaType)
	if schemaType == "" {
		return ""
	}
	schemaType = strings.TrimSuffix(schemaType, "/")
	if idx := strings.LastIndex(schemaType, "/"); idx >= 0 {
		schemaType = schemaType[idx+1:]
	}
	if idx := strings.LastIndex(schemaType, "#"); idx >= 0 {
		schemaType = schemaType[idx+1:]
	}
	return strings.TrimSpace(schemaType)
}

func sortedSchemaTypes(detected map[string]bool) []string {
	values := make([]string, 0, len(detected))
	for value := range detected {
		values = append(values, value)
	}
	sort.Strings(values)
	return values
}

func schemaCoverage(recommended []string, missing []string) float64 {
	if len(recommended) == 0 {
		return 0
	}
	return float64(len(recommended)-len(missing)) / float64(len(recommended))
}

func schemaTypeText(types []string) string {
	if len(types) == 0 {
		return "未识别到明确 Schema 类型"
	}
	return strings.Join(types, "、")
}

func schemaFormatText(jsonLDCount int, microdataDetected bool, rdfaDetected bool) string {
	var formats []string
	if jsonLDCount > 0 {
		formats = append(formats, fmt.Sprintf("JSON-LD %d 处", jsonLDCount))
	}
	if microdataDetected {
		formats = append(formats, "Microdata")
	}
	if rdfaDetected {
		formats = append(formats, "RDFa")
	}
	if len(formats) == 0 {
		return "未检测到标准结构化数据格式"
	}
	return strings.Join(formats, "、")
}
