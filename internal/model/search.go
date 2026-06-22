package model

type SearchIndexResult struct {
	Provider              string              `json:"provider"`                   // 收录校验来源
	Query                 string              `json:"query"`                      // 实际查询语句
	WebSearchConfigured   bool                `json:"web_search_configured"`      // 是否配置 Kimi web-search
	WebSearchTriggered    bool                `json:"web_search_triggered"`       // 是否触发 Kimi web-search
	Indexed               bool                `json:"indexed"`                    // 是否观察到收录结果
	EstimatedIndexedPages int                 `json:"estimated_indexed_pages"`    // 估算收录量
	CountConfidence       string              `json:"count_confidence,omitempty"` // exact/estimated/unknown
	SearchResultCountSeen int                 `json:"search_result_count_seen"`   // 本次返回中观察到的结果数
	SampleResults         []SearchIndexSample `json:"sample_results,omitempty"`   // 搜索结果样例
	Summary               string              `json:"summary,omitempty"`          // 结构化摘要
	RawResponse           string              `json:"raw_response,omitempty"`     // LLM 原始 JSON 响应
}

type SearchIndexSample struct {
	Title   string `json:"title,omitempty"`   // 搜索结果标题
	URL     string `json:"url,omitempty"`     // 搜索结果 URL
	Snippet string `json:"snippet,omitempty"` // 搜索结果摘要
}
