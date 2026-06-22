package checker

import (
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

var contentHubPaths = map[string][]string{
	"blog":         {"/blog", "/articles"},
	"news":         {"/news", "/press"},
	"resources":    {"/resources", "/learn", "/guides"},
	"docs":         {"/docs", "/documentation", "/developer"},
	"help":         {"/help", "/support"},
	"case_studies": {"/case-studies", "/customers", "/cases"},
}

func AnalyzeContentHub(extracts []model.PageExtract, discoveredURLs []string) model.ReportItem {
	detected := map[string][]string{}
	for _, rawURL := range discoveredURLs {
		lower := strings.ToLower(rawURL)
		for section, patterns := range contentHubPaths {
			for _, pattern := range patterns {
				if strings.Contains(lower, pattern) {
					detected[section] = append(detected[section], rawURL)
					break
				}
			}
		}
	}

	score := 35
	result := "未检测到博客、文档、资源、帮助中心等语料中心入口。"
	recommendation := "建设 /blog、/resources、/docs、/help 等内容模块，沉淀可被 AI 引用的主题内容。"
	if len(detected) >= 2 {
		score = 88
		result = "检测到多个语料中心或内容模块入口。"
		recommendation = "保持内容中心持续更新，并加强主题聚合与内链。"
	} else if len(detected) == 1 {
		score = 68
		result = "检测到单一内容模块入口，但内容中心覆盖仍偏窄。"
		recommendation = "扩展更多内容栏目，例如资源、帮助中心、案例或文档。"
	}

	return model.ReportItem{
		ID:             "content_hub_detection",
		Name:           "语料中心监测",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}
