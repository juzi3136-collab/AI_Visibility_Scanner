package checker

import (
	"fmt"
	"net/url"
	"strings"
	"time"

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

func AnalyzeContentHub(extracts []model.PageExtract, sitemap model.SitemapResult, discoveredURLs []string) model.ReportItem {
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

	freshness := analyzeContentHubFreshness(sitemap.URLRecords)
	score = contentHubScore(score, freshness)
	result = strings.TrimSpace(result + " " + freshness.Result)
	if freshness.Recommendation != "" {
		recommendation = strings.TrimSpace(recommendation + " " + freshness.Recommendation)
	}

	return model.ReportItem{
		ID:             "content_hub_detection",
		Name:           "语料中心监测",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}

type contentHubFreshness struct {
	Score          int
	Result         string
	Recommendation string
}

func analyzeContentHubFreshness(records []model.SitemapURLRecord) contentHubFreshness {
	latest, foundLastMod, hasContentHubURL := latestContentHubLastMod(records)
	if !hasContentHubURL {
		return contentHubFreshness{
			Score:          35,
			Result:         "未在 sitemap.xml 中检测到语料中心 URL 的更新时间。",
			Recommendation: "在 sitemap.xml 中为语料中心内容页补充 lastmod，便于判断内容更新频率。",
		}
	}
	if !foundLastMod {
		return contentHubFreshness{
			Score:          35,
			Result:         "未监测到语料中心的更新，sitemap.xml 中的语料中心 URL 缺少 lastmod。",
			Recommendation: "为语料中心页面补充 lastmod，并保持内容持续更新。",
		}
	}

	ageDays := int(time.Since(latest).Hours() / 24)
	dateText := latest.Format("2006-01-02")
	switch {
	case ageDays <= 15:
		return contentHubFreshness{
			Score:          92,
			Result:         fmt.Sprintf("语料中心最近更新时间为 %s，15 天内有更新。", dateText),
			Recommendation: "保持当前内容更新节奏，继续沉淀可被 AI 引用的主题语料。",
		}
	case ageDays <= 30:
		return contentHubFreshness{
			Score:          65,
			Result:         fmt.Sprintf("语料中心最近更新时间为 %s，约一个月内有更新。", dateText),
			Recommendation: "建议提升更新频率，尽量保持 15 天内有新增或修订内容。",
		}
	case ageDays <= 60:
		return contentHubFreshness{
			Score:          45,
			Result:         fmt.Sprintf("语料中心最近更新时间为 %s，已超过一个月未更新。", dateText),
			Recommendation: "尽快补充近期行业问题、产品指南、案例或 FAQ 内容。",
		}
	default:
		return contentHubFreshness{
			Score:          25,
			Result:         fmt.Sprintf("语料中心最近更新时间为 %s，已超过两个月未更新。", dateText),
			Recommendation: "建立固定更新机制，优先补齐近期可被 AI 检索和引用的专题内容。",
		}
	}
}

func latestContentHubLastMod(records []model.SitemapURLRecord) (time.Time, bool, bool) {
	var latest time.Time
	foundLastMod := false
	hasContentHubURL := false
	now := time.Now()
	for _, record := range records {
		if !isContentHubURL(record.URL) {
			continue
		}
		hasContentHubURL = true
		lastMod, ok := parseSitemapLastMod(record.LastMod)
		if !ok {
			continue
		}
		if lastMod.After(now) {
			lastMod = now
		}
		if !foundLastMod || lastMod.After(latest) {
			latest = lastMod
			foundLastMod = true
		}
	}
	return latest, foundLastMod, hasContentHubURL
}

func parseSitemapLastMod(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02",
		"2006-01-02T15:04:05-07:00",
		"2006-01-02T15:04:05Z07:00",
	}
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, raw)
		if err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func isContentHubURL(rawURL string) bool {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	path := strings.ToLower(rawURL)
	if err == nil && parsed.Path != "" {
		path = strings.ToLower(parsed.Path)
	}
	for _, patterns := range contentHubPaths {
		for _, pattern := range patterns {
			if strings.Contains(path, pattern) {
				return true
			}
		}
	}
	return false
}

func contentHubScore(existenceScore int, freshness contentHubFreshness) int {
	if existenceScore < 60 {
		return existenceScore
	}
	if freshness.Score < existenceScore {
		return freshness.Score
	}
	return existenceScore
}
