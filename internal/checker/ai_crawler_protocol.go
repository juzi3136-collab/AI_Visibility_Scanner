package checker

import "AI_Visibility_Scanner/internal/model"

func AnalyzeAICrawlerProtocol(robots model.RobotsResult) model.ReportStageItems {
	var blocked []string
	for agent, agentStatus := range robots.AIAgents {
		if agentStatus.Status == "blocked" {
			blocked = append(blocked, agent)
		}
	}

	score := 95
	result := "未发现 robots.txt，默认视为允许主流 AI crawler 读取公开页面。"
	recommendation := "如需精细控制 AI crawler 访问范围，可补充 robots.txt；如果希望开放收录，避免添加全站 Disallow。"
	if robots.Exists && len(blocked) == len(robots.AIAgents) && len(robots.AIAgents) > 0 {
		score = 20
		result = "robots.txt 中主流 AI crawler 均被禁止读取，AI 可见性会明显受限。"
		recommendation = "检查 GPTBot、ClaudeBot、Google-Extended、PerplexityBot 等 User-agent 规则，按业务需要开放核心公开页面。"
	} else if robots.Exists && len(blocked) > 0 {
		score = 60
		result = "robots.txt 中部分主流 AI crawler 被限制读取。"
		recommendation = "确认被禁止的 AI crawler 是否符合预期；若希望提升 AI 可见性，建议开放核心内容页并保留敏感路径限制。"
	} else if robots.Exists {
		result = "robots.txt 可访问，主流 AI crawler 未被明确禁止读取公开页面。"
		recommendation = "保持 robots.txt 中 AI crawler 规则清晰，并同步声明 sitemap。"
	}

	return CrawlabilityReport(model.ReportItem{
		ID:             "ai_crawler_protocol",
		Name:           "AI 专属爬虫协议监测",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	})
}

func CrawlabilityReport(items ...model.ReportItem) model.ReportStageItems {
	return model.ReportStageItems{
		Name:        "可抓取性与 AI 协议",
		Diagnostics: items,
	}
}
