package checker

import (
	"fmt"
	"sort"
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeAICrawlerProtocol(robots model.RobotsResult, sitemap model.SitemapResult) model.ReportItem {
	var blocked []string
	for agent, agentStatus := range robots.AIAgents {
		if agentStatus.Status == "blocked" {
			blocked = append(blocked, agent)
		}
	}
	sort.Strings(blocked)

	result := "未发现 robots.txt，默认视为允许主流 AI crawler 读取公开页面。"
	recommendation := "如需精细控制 AI crawler 访问范围，可补充 robots.txt；如果希望开放收录，避免添加全站 Disallow。"
	robotsScore := 40
	if robots.Exists && len(blocked) == len(robots.AIAgents) && len(robots.AIAgents) > 0 {
		robotsScore = 10
		result = "robots.txt 中主流 AI crawler 均被禁止读取，AI 可见性会明显受限。"
		recommendation = "检查 GPTBot、ClaudeBot、Google-Extended、PerplexityBot 等 User-agent 规则，按业务需要开放核心公开页面。"
	} else if robots.Exists && len(blocked) > 0 {
		robotsScore = 30
		result = fmt.Sprintf("robots.txt 中部分主流 AI crawler 被限制读取，受限对象包括：%s。", strings.Join(blocked, "、"))
		recommendation = "确认被禁止的 AI crawler 是否符合预期；若希望提升 AI 可见性，建议开放核心内容页并保留敏感路径限制。"
	} else if robots.Exists {
		robotsScore = 50
		result = "robots.txt 可访问，主流 AI crawler 未被明确禁止读取公开页面。"
		recommendation = "保持 robots.txt 中 AI crawler 规则清晰，并同步声明 sitemap。"
	}

	score := robotsScore + sitemapScore(sitemap)

	result = strings.Join([]string{
		result,
		sitemapProtocolSummary(robots, sitemap),
	}, " ")
	recommendation = strings.Join([]string{
		recommendation,
		sitemapProtocolRecommendation(sitemap),
	}, " ")

	return model.ReportItem{
		ID:             "ai_crawler_protocol",
		Name:           "AI 专属爬虫协议监测",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}

func sitemapProtocolSummary(robots model.RobotsResult, sitemap model.SitemapResult) string {
	totalSitemaps := sitemapAttemptCount(robots, sitemap)
	accessibleSitemaps := sitemapAccessibleCount(sitemap)
	firstAccessible := firstAccessibleSitemapItem(sitemap)
	lastAttempt := lastSitemapItem(sitemap)

	if sitemap.Exists {
		return fmt.Sprintf(
			"Sitemap 可读：robot中声明了 %d 个 sitemap URL，实际可访问 %d 个；首个可读地址为 %s（%s），合计解析出 %d 个候选 URL，可作为 AI crawler 和搜索引擎发现深层页面、内容页与业务详情页的补充入口。",
			totalSitemaps,
			accessibleSitemaps,
			firstAccessible.URL,
			httpStatusText(firstAccessible.StatusCode),
			len(sitemap.DiscoveredURLs),
		)
	}

	if len(robots.Sitemaps) > 0 {
		return fmt.Sprintf(
			"robots.txt 已声明 Sitemap，robot中声明了 %d 个 sitemap URL，实际可访问 0 个；最后确认地址为 %s（%s），页面发现能力会退回到首页链接和常见路径兜底。",
			totalSitemaps,
			lastAttempt.URL,
			sitemapItemFailureText(lastAttempt, sitemap),
		)
	}

	return fmt.Sprintf(
		"robots.txt 未声明 Sitemap，系统已按约定尝试默认地址 %s，但该地址不可读（%s）；共尝试 %d 个 sitemap URL，实际可访问 0 个。这不会阻止首页被抓取，但会降低深层页面、内容页和业务详情页被稳定发现的概率。",
		lastAttempt.URL,
		sitemapItemFailureText(lastAttempt, sitemap),
		totalSitemaps,
	)
}

func sitemapProtocolRecommendation(sitemap model.SitemapResult) string {
	if sitemap.Exists {
		return "建议持续维护 sitemap.xml 或 sitemap_index.xml，确保其中包含首页、核心业务页、品牌内容页、文章页和重要详情页；当内容更新频繁时，可按页面类型拆分 sitemap 并保持更新时间准确。"
	}
	return "建议在 robots.txt 中明确声明 Sitemap 地址，并确保 sitemap.xml 或 sitemap_index.xml 返回 200 且包含核心公开页面；敏感路径仍可通过 Disallow 控制，但公开内容入口应保持清晰，便于 AI crawler 建立完整页面索引。"
}

func sitemapScore(sitemap model.SitemapResult) int {
	if !sitemap.Exists {
		return 0
	}
	if sitemap.TotalCount <= 0 {
		return 50
	}
	return 50 * sitemap.AccessibleCount / sitemap.TotalCount
}

func sitemapItemFailureText(item model.SitemapItemResult, sitemap model.SitemapResult) string {
	if item.StatusCode > 0 {
		return httpStatusText(item.StatusCode)
	}
	if item.Error != "" {
		return item.Error
	}
	if sitemap.Error != "" {
		return sitemap.Error
	}
	return "未获得有效响应"
}

func sitemapAttemptCount(robots model.RobotsResult, sitemap model.SitemapResult) int {
	if sitemap.TotalCount > 0 {
		return sitemap.TotalCount
	}
	if len(sitemap.Items) > 0 {
		return len(sitemap.Items)
	}
	if len(robots.Sitemaps) > 0 {
		return len(robots.Sitemaps)
	}
	return 0
}

func sitemapAccessibleCount(sitemap model.SitemapResult) int {
	if sitemap.AccessibleCount > 0 {
		return sitemap.AccessibleCount
	}
	if len(sitemap.Items) == 0 {
		if sitemap.Exists {
			return 1
		}
		return 0
	}
	count := 0
	for _, item := range sitemap.Items {
		if item.Exists {
			count++
		}
	}
	return count
}

func firstAccessibleSitemapItem(sitemap model.SitemapResult) model.SitemapItemResult {
	for _, item := range sitemap.Items {
		if item.Exists {
			return item
		}
	}
	return model.SitemapItemResult{}
}

func lastSitemapItem(sitemap model.SitemapResult) model.SitemapItemResult {
	if len(sitemap.Items) == 0 {
		return model.SitemapItemResult{}
	}
	return sitemap.Items[len(sitemap.Items)-1]
}

func httpStatusText(statusCode int) string {
	if statusCode <= 0 {
		return "无 HTTP 状态码"
	}
	return fmt.Sprintf("HTTP %d", statusCode)
}
