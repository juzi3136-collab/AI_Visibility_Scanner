package checker

import (
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeAICrawlerProtocol(robots model.RobotsResult) model.DiagnosticResult {
	// 只提取 robots.txt 和 AI crawler 访问结构化信号，判断和建议交给 LLM。
	var blocked []string
	var allowed []string
	var unknown []string
	for agent, agentStatus := range robots.AIAgents {
		switch agentStatus.Status {
		case "blocked":
			blocked = append(blocked, agent)
		case "allowed":
			allowed = append(allowed, agent)
		default:
			unknown = append(unknown, agent)
		}
	}

	return model.DiagnosticResult{
		ID:       "ai_crawler_protocol",
		Category: model.CategoryCrawlabilityAndAIProtocols,
		Title:    "AI 专属爬虫协议监测",
		Status:   model.DiagnosticSkipped,
		Severity: "info",
		Data: map[string]any{
			"robots_txt_exists":        robots.Exists,
			"robots_txt_url":           robots.URL,
			"robots_txt_status_code":   robots.StatusCode,
			"robots_txt_error":         strings.TrimSpace(robots.Error),
			"general_crawling_allowed": robots.AllowsGeneralCrawling,
			"sitemaps":                 robots.Sitemaps,
			"ai_agents":                robots.AIAgents,
			"allowed_agents":           allowed,
			"blocked_agents":           blocked,
			"unknown_agents":           unknown,
		},
	}
}
