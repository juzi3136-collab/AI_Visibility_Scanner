package evaluator

import (
	"context"
	"strings"
)

type JSONCompleter interface {
	// CompleteJSON 调用 LLM，并要求返回 JSON 字符串。
	CompleteJSON(ctx context.Context, systemPrompt string, userPrompt string) (string, error)
}

func normalizeStatus(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "pass", "warning", "fail":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "warning"
	}
}

func normalizeSeverity(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "low", "medium", "high":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "medium"
	}
}

func clampScore(score int) int {
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}

func firstStrings(values []string, limit int) []string {
	if len(values) <= limit {
		return values
	}
	return values[:limit]
}

func truncateString(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) <= limit {
		return value
	}
	return value[:limit] + "..."
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}
