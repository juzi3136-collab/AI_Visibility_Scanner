package checker

import (
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

var productSignals = []string{
	"ai", "platform", "software", "service", "solution", "product", "automation",
	"智能", "平台", "软件", "服务", "解决方案", "产品", "自动化",
}

func AnalyzeBrandProductCooccurrence(extracts []model.PageExtract, companyName string) model.DiagnosticResult {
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

	return model.DiagnosticResult{
		ID:             "brand_product_cooccurrence",
		Category:       model.CategoryContentQualityAndEntity,
		Title:          "品牌词与产品词共现率",
		Status:         model.DiagnosticSkipped,
		Severity:       "info",
		Description:    "已统计初步共现信号，将由 LLM 抽取品牌词和产品词后判断语义绑定强度。",
		Recommendation: "围绕品牌实体、产品实体和核心场景补充同段落表达。",
		Data: map[string]any{
			"pages_scanned":            len(extracts),
			"brand_terms":              brandTerms,
			"product_terms":            productSignals,
			"same_paragraph_count":     sameParagraph,
			"pages_with_clear_binding": pagesWithBinding,
			"judgement_source":         "llm",
		},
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
