package checker

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

type WebSearchJSONCompleter interface {
	CompleteWebSearchJSON(ctx context.Context, systemPrompt string, userPrompt string) (content string, webSearchTriggered bool, err error)
}

type SearchIndexInput struct {
	Domain              string                 // 待查询域名
	WebSearch           WebSearchJSONCompleter // Kimi web-search 调用器
	WebSearchConfigured bool                   // 是否配置 Kimi web-search 能力
}

func AnalyzeSearchIndex(ctx context.Context, input SearchIndexInput) model.DiagnosticResult {
	// 用 Kimi 内置 web-search 执行 site:domain 查询，提取传统搜索引擎可见收录信号。
	domain := strings.TrimSpace(input.Domain)
	query := "site:" + domain
	provider := "kimi_web_search"

	if domain == "" {
		return model.DiagnosticResult{
			ID:       "search_engine_indexing",
			Category: model.CategoryCrawlabilityAndAIProtocols,
			Title:    "传统搜索引擎收录校验",
			Status:   model.DiagnosticSkipped,
			Severity: "info",
			Data: map[string]any{
				"enabled":  false,
				"provider": provider,
				"query":    query,
				"reason":   "empty_domain",
			},
		}
	}

	if input.WebSearch == nil || !input.WebSearchConfigured {
		return model.DiagnosticResult{
			ID:       "search_engine_indexing",
			Category: model.CategoryCrawlabilityAndAIProtocols,
			Title:    "传统搜索引擎收录校验",
			Status:   model.DiagnosticSkipped,
			Severity: "info",
			Data: map[string]any{
				"enabled":  false,
				"provider": provider,
				"query":    query,
				"reason":   "kimi_web_search_not_configured",
			},
		}
	}

	result, rawResponse, triggered, err := queryKimiWebSearch(ctx, input.WebSearch, domain, query)
	if err != nil {
		return model.DiagnosticResult{
			ID:       "search_engine_indexing",
			Category: model.CategoryCrawlabilityAndAIProtocols,
			Title:    "传统搜索引擎收录校验",
			Status:   model.DiagnosticSkipped,
			Severity: "info",
			Data: map[string]any{
				"enabled":  true,
				"provider": provider,
				"query":    query,
				"method":   "$web_search",
				"error":    err.Error(),
			},
		}
	}

	return model.DiagnosticResult{
		ID:       "search_engine_indexing",
		Category: model.CategoryCrawlabilityAndAIProtocols,
		Title:    "传统搜索引擎收录校验",
		Status:   model.DiagnosticSkipped,
		Severity: "info",
		Data: map[string]any{
			"enabled":                  true,
			"provider":                 result.Provider,
			"query":                    result.Query,
			"method":                   "$web_search",
			"web_search_triggered":     triggered,
			"indexed":                  result.Indexed,
			"estimated_indexed_pages":  result.EstimatedIndexedPages,
			"count_confidence":         result.CountConfidence,
			"search_result_count_seen": result.SearchResultCountSeen,
			"sample_results":           result.SampleResults,
			"summary":                  result.Summary,
			"raw_response":             rawResponse,
		},
	}
}

func queryKimiWebSearch(ctx context.Context, webSearch WebSearchJSONCompleter, domain string, query string) (model.SearchIndexResult, string, bool, error) {
	systemPrompt := `你是一个传统搜索引擎收录校验助手。你必须使用可用的联网搜索能力查询用户给出的 site:domain 语句，然后只基于联网搜索结果返回严格 JSON。不要输出 Markdown，不要输出解释性前后缀。`

	userPrompt := fmt.Sprintf(`请使用联网搜索查询：%s

目标域名：%s

请判断搜索结果中是否能看到该域名被传统搜索引擎收录，并尽量估算收录页面数量。
如果搜索结果没有展示明确总量，可以根据看到的结果数量和摘要给出保守估算，并把 count_confidence 设为 "estimated" 或 "unknown"。

必须返回严格 JSON object：
{
  "indexed": true,
  "estimated_indexed_pages": 0,
  "count_confidence": "exact|estimated|unknown",
  "search_result_count_seen": 0,
  "sample_results": [
    {
      "title": "搜索结果标题",
      "url": "搜索结果 URL",
      "snippet": "搜索结果摘要"
    }
  ],
  "summary": "中文摘要，说明能否观察到收录，以及估算依据"
}`, query, domain)

	rawResponse, triggered, err := webSearch.CompleteWebSearchJSON(ctx, systemPrompt, userPrompt)
	if err != nil {
		return model.SearchIndexResult{}, "", triggered, err
	}

	var result model.SearchIndexResult
	if err := json.Unmarshal([]byte(rawResponse), &result); err != nil {
		return model.SearchIndexResult{}, rawResponse, triggered, fmt.Errorf("Kimi web-search 返回 JSON 格式无效：%w；原始内容=%s", err, rawResponse)
	}

	result.Provider = "kimi_web_search"
	result.Query = query
	result.WebSearchTriggered = triggered
	result.RawResponse = rawResponse
	if result.CountConfidence == "" {
		result.CountConfidence = "unknown"
	}
	if result.EstimatedIndexedPages < 0 {
		result.EstimatedIndexedPages = 0
	}
	if result.SearchResultCountSeen < 0 {
		result.SearchResultCountSeen = 0
	}
	if !result.Indexed && (result.EstimatedIndexedPages > 0 || len(result.SampleResults) > 0 || result.SearchResultCountSeen > 0) {
		result.Indexed = true
	}
	if result.SearchResultCountSeen == 0 && len(result.SampleResults) > 0 {
		result.SearchResultCountSeen = len(result.SampleResults)
	}
	if len(result.SampleResults) > 5 {
		result.SampleResults = result.SampleResults[:5]
	}
	return result, rawResponse, triggered, nil
}
