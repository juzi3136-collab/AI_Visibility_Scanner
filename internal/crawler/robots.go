package crawler

import (
	"context"
	"net/url"
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

var AIAgentNames = []string{
	"GPTBot",
	"ChatGPT-User",
	"OAI-SearchBot",
	"Google-Extended",
	"ClaudeBot",
	"anthropic-ai",
	"PerplexityBot",
	"Applebot",
	"CCBot",
	"Bytespider",
}

func FetchRobots(ctx context.Context, fetcher *Fetcher, site *url.URL) model.RobotsResult {
	// 抓取 /robots.txt，并判断主流 AI crawler 是否被屏蔽。
	robotsURL := *site
	robotsURL.Path = "/robots.txt"
	robotsURL.RawQuery = ""
	robotsURL.Fragment = ""

	page := fetcher.Fetch(ctx, &robotsURL)
	result := model.RobotsResult{
		URL:                   robotsURL.String(),
		StatusCode:            page.StatusCode,
		Content:               page.Body,
		AllowsGeneralCrawling: true,
		AIAgents:              map[string]model.RobotAgentStatus{},
	}
	if page.Error != "" {
		result.Error = page.Error
	}
	if page.StatusCode >= 200 && page.StatusCode < 300 && strings.TrimSpace(page.Body) != "" {
		result.Exists = true
		result.Sitemaps = extractSitemaps(page.Body)
		result.AllowsGeneralCrawling = allowsAgent(page.Body, "*").Allowed
		for _, agent := range AIAgentNames {
			match := allowsAgent(page.Body, agent)
			status := "allowed"
			if !match.Allowed {
				status = "blocked"
			}
			result.AIAgents[agent] = model.RobotAgentStatus{
				Agent:       agent,
				Status:      status,
				MatchedRule: match.Rule,
				Reason:      match.Reason,
			}
		}
		return result
	}

	for _, agent := range AIAgentNames {
		result.AIAgents[agent] = model.RobotAgentStatus{
			Agent:  agent,
			Status: "allowed",
			Reason: "robots.txt 不可用，默认允许读取公开页面",
		}
	}
	return result
}

type robotsMatch struct {
	Allowed bool
	Rule    string
	Reason  string
}

func allowsAgent(content string, agent string) robotsMatch {
	// 只处理当前项目关心的全站 allow/disallow 规则。
	groups := parseRobotsGroups(content)
	best := robotsMatch{Allowed: true, Reason: "未匹配到 disallow 规则"}
	for _, group := range groups {
		if !group.matches(agent) {
			continue
		}
		for _, rule := range group.Rules {
			if rule.Directive == "disallow" && (rule.Value == "/" || rule.Value == "/*") {
				return robotsMatch{Allowed: false, Rule: group.ruleText(rule), Reason: "匹配到全站 disallow 规则"}
			}
			if rule.Directive == "allow" && (rule.Value == "/" || rule.Value == "/*") {
				best = robotsMatch{Allowed: true, Rule: group.ruleText(rule), Reason: "匹配到 allow 规则"}
			}
		}
	}
	return best
}

type robotsGroup struct {
	Agents []string
	Rules  []robotsRule
}

type robotsRule struct {
	Directive string
	Value     string
}

func (g robotsGroup) matches(agent string) bool {
	agent = strings.ToLower(agent)
	for _, candidate := range g.Agents {
		candidate = strings.ToLower(candidate)
		if candidate == "*" || candidate == agent {
			return true
		}
	}
	return false
}

func (g robotsGroup) ruleText(rule robotsRule) string {
	return "User-agent: " + strings.Join(g.Agents, ", ") + " / " + rule.Directive + ": " + rule.Value
}

func parseRobotsGroups(content string) []robotsGroup {
	// 按空行切分 robots.txt group。
	var groups []robotsGroup
	current := robotsGroup{}
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			if len(current.Agents) > 0 || len(current.Rules) > 0 {
				groups = append(groups, current)
				current = robotsGroup{}
			}
			continue
		}
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" || !strings.Contains(line, ":") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		key := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])
		switch key {
		case "user-agent":
			if len(current.Rules) > 0 {
				groups = append(groups, current)
				current = robotsGroup{}
			}
			current.Agents = append(current.Agents, value)
		case "allow", "disallow":
			current.Rules = append(current.Rules, robotsRule{Directive: key, Value: value})
		}
	}
	if len(current.Agents) > 0 || len(current.Rules) > 0 {
		groups = append(groups, current)
	}
	return groups
}

func extractSitemaps(content string) []string {
	var sitemaps []string
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if !strings.Contains(line, ":") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if strings.EqualFold(strings.TrimSpace(parts[0]), "sitemap") {
			sitemaps = append(sitemaps, strings.TrimSpace(parts[1]))
		}
	}
	return sitemaps
}
