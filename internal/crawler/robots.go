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
	robotsURL := *site
	robotsURL.Path = "/robots.txt"
	robotsURL.RawQuery = ""
	robotsURL.Fragment = ""

	page := fetcher.Fetch(ctx, &robotsURL) //抓取robot.txt
	result := model.RobotsResult{
		URL:                   robotsURL.String(),
		StatusCode:            page.StatusCode,
		Content:               page.Body, //页面内容
		AllowsGeneralCrawling: true,
		AIAgents:              map[string]model.RobotAgentStatus{},
	}
	if page.Error != "" {
		result.Error = page.Error
	}
	if page.StatusCode >= 200 && page.StatusCode < 300 && strings.TrimSpace(page.Body) != "" {
		result.Exists = true
		result.Sitemaps = extractSitemaps(page.Body) // 读取所有 Sitemap: 后面的 sitemap 文件地址。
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
	groups := parseRobotsGroups(content) // 解析robot并分组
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
	// 拼出类似 User-agent: GPTBot / disallow: /
}

// 解析robot
func parseRobotsGroups(content string) []robotsGroup {
	var groups []robotsGroup
	current := robotsGroup{}
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// 空行 = 一个group结束
		if line == "" {
			if len(current.Agents) > 0 {
				groups = append(groups, current)
			}
			current = robotsGroup{}
			continue
		}
		// User-agent
		if strings.HasPrefix(
			strings.ToLower(line),
			"user-agent:",
		) {
			agent := strings.TrimSpace(
				strings.SplitN(line, ":", 2)[1],
			)
			current.Agents = append(
				current.Agents,
				agent,
			)
			continue
		}
		// Allow
		if strings.HasPrefix(
			strings.ToLower(line),
			"allow:",
		) {
			value := strings.TrimSpace(
				strings.SplitN(line, ":", 2)[1],
			)
			current.Rules = append(
				current.Rules,
				robotsRule{
					Directive: "allow",
					Value:     value,
				},
			)

			continue
		}
		// Disallow
		if strings.HasPrefix(
			strings.ToLower(line),
			"disallow:",
		) {

			value := strings.TrimSpace(
				strings.SplitN(line, ":", 2)[1],
			)

			current.Rules = append(
				current.Rules,
				robotsRule{
					Directive: "disallow",
					Value:     value,
				},
			)

			continue
		}
	}

	return groups
}

func extractSitemaps(content string) []string {
	var sitemaps []string
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine) // 去行首行尾空白
		if !strings.Contains(line, ":") {
			continue
		}
		parts := strings.SplitN(line, ":", 2) // 只按第一个冒号切分，保留 https:// 里的冒号。
		if strings.EqualFold(strings.TrimSpace(parts[0]), "sitemap") {
			sitemaps = append(sitemaps, strings.TrimSpace(parts[1])) // 取出 Sitemap: 后面的 URL。
		}
	}
	return sitemaps
}
