package checker

import (
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

var productSignals = []string{
	"ai", "platform", "software", "service", "solution", "product", "automation",
	"智能", "平台", "软件", "服务", "解决方案", "产品", "自动化",
}

func AnalyzeBrandProductCooccurrence(extracts []model.PageExtract, companyName string) model.ReportItem {
	brandTerms := inferBrandTerms(extracts, companyName)
	sameParagraph := 0
	pagesWithBinding := 0

	for _, extract := range extracts {
		pageHit := false
		for _, paragraph := range splitParagraphs(extract.BodyText) {
			lower := strings.ToLower(paragraph)
			if containsAny(lower, brandTerms) && containsAny(lower, productSignals) {
				sameParagraph++
				pageHit = true
			}
		}
		if pageHit {
			pagesWithBinding++
		}
	}

	score := 30
	result := "未检测到明显的品牌词与产品/服务词同段落绑定。"
	recommendation := "在核心页面中用同一段落说明品牌、产品、服务场景和目标用户，增强实体关联。"
	if len(extracts) == 0 {
		score = 0
		result = "没有可用页面，无法判断品牌词与产品词共现率。"
		recommendation = "确认首页和核心页面可访问后重新扫描。"
	} else if len(brandTerms) == 0 {
		score = 35
		result = "未能从页面或输入中识别清晰品牌词，品牌与产品绑定难以判断。"
		recommendation = "在首页标题、H1 和正文中明确出现品牌名，并与核心产品或服务同段描述。"
	} else if pagesWithBinding >= 2 || sameParagraph >= 3 {
		score = 85
		result = "检测到较明确的品牌词与产品/服务词同段落共现。"
		recommendation = "继续围绕核心产品、客户场景和差异化能力补充实体化表达。"
	} else if pagesWithBinding >= 1 {
		score = 65
		result = "检测到部分品牌词与产品/服务词共现，但覆盖页面和密度偏低。"
		recommendation = "在更多核心页面中增加品牌与产品、服务、解决方案的同段落表达。"
	}

	return model.ReportItem{
		ID:             "brand_product_cooccurrence",
		Name:           "品牌词与产品词共现率",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}

func inferBrandTerms(extracts []model.PageExtract, companyName string) []string {
	// 优先使用用户传入公司名，否则从标题/H1 推断品牌词。
	var terms []string
	if strings.TrimSpace(companyName) != "" {
		terms = append(terms, strings.ToLower(strings.TrimSpace(companyName)))
	}
	if len(extracts) > 0 && extracts[0].Title != "" {
		title := extracts[0].Title
		for _, sep := range []string{"|", "-", "–", "—", "_"} {
			if strings.Contains(title, sep) {
				title = strings.Split(title, sep)[0]
				break
			}
		}
		title = strings.ToLower(strings.TrimSpace(title))
		if title != "" {
			terms = append(terms, title)
		}
	}
	return uniqueStrings(terms)
}

func splitParagraphs(text string) []string {
	return strings.Split(text, ".")
}

func containsAny(text string, values []string) bool {
	for _, value := range values {
		if value != "" && strings.Contains(text, strings.ToLower(value)) {
			return true
		}
	}
	return false
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	var result []string
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}
