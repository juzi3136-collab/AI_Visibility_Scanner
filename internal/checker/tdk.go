package checker

import (
	"strings"
	"unicode/utf8"

	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeTDK(extracts []model.PageExtract, companyName string) model.ReportItem {
	if len(extracts) == 0 {
		return model.ReportItem{
			ID:             "tdk_alignment",
			Name:           "TDK 匹配度",
			Score:          0,
			Result:         "没有可用页面，无法判断 TDK 匹配度。",
			Recommendation: "确认首页可访问后重新扫描。",
		}
	}

	home := extracts[0]
	titleLen := utf8.RuneCountInString(home.Title)
	descLen := utf8.RuneCountInString(home.MetaDescription)
	titleContainsBrand := strings.TrimSpace(companyName) == "" || strings.Contains(strings.ToLower(home.Title), strings.ToLower(companyName))

	score := 85
	result := "首页 TDK 信息完整，标题和描述具备基础可读性。"
	recommendation := "继续保持标题、描述与品牌和核心业务一致，并覆盖主要产品或服务词。"
	if strings.TrimSpace(home.Title) == "" {
		score -= 30
	}
	if strings.TrimSpace(home.MetaDescription) == "" {
		score -= 25
	}
	if titleLen > 0 && (titleLen < 8 || titleLen > 70) {
		score -= 10
	}
	if descLen > 0 && (descLen < 40 || descLen > 180) {
		score -= 10
	}
	if !titleContainsBrand {
		score -= 10
	}
	if score < 0 {
		score = 0
	}

	if score < 50 {
		result = "首页 TDK 不完整或与品牌关联偏弱，AI 可能难以快速理解页面主题。"
		recommendation = "补齐 title 和 meta description，并在标题或描述中自然加入品牌名和核心业务。"
	} else if score < 75 {
		result = "首页 TDK 已具备基础信息，但长度、品牌关联或描述完整度仍可优化。"
		recommendation = "调整标题和描述长度，让品牌、产品和页面主题表达更清晰。"
	}

	return model.ReportItem{
		ID:             "tdk_alignment",
		Name:           "TDK 匹配度",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}
