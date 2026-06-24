package model

import "time"

type FetchedPage struct {
	URL        string            `json:"url"`                 // 请求 URL
	FinalURL   string            `json:"final_url,omitempty"` // 重定向后的最终 URL
	StatusCode int               `json:"status_code"`         // HTTP 状态码
	Headers    map[string]string `json:"headers,omitempty"`   // 响应头
	Body       string            `json:"-"`                   // HTML 原文，不输出到 JSON
	Error      string            `json:"error,omitempty"`     // 抓取错误
	FetchedAt  time.Time         `json:"fetched_at"`          // 抓取时间
}

type RobotsResult struct {
	URL                   string                      `json:"url"`                     // robots.txt URL
	Exists                bool                        `json:"exists"`                  // 是否存在
	StatusCode            int                         `json:"status_code,omitempty"`   // HTTP 状态码
	Content               string                      `json:"-"`                       // robots 原文
	AllowsGeneralCrawling bool                        `json:"allows_general_crawling"` // 是否允许通用爬虫
	Sitemaps              []string                    `json:"sitemaps,omitempty"`      // robots 声明的 sitemap
	AIAgents              map[string]RobotAgentStatus `json:"ai_agents,omitempty"`     // AI crawler 状态
	Error                 string                      `json:"error,omitempty"`         // 抓取错误
}

type RobotAgentStatus struct {
	Agent       string `json:"agent"`                  // AI crawler 名称
	Status      string `json:"status"`                 // 访问状态：allowed 或 blocked
	MatchedRule string `json:"matched_rule,omitempty"` // 命中的 robots.txt 规则
	Reason      string `json:"reason,omitempty"`       // 状态判断原因
}

type SitemapResult struct {
	Exists          bool                `json:"exists"`                    // 是否至少有一个 sitemap 可读
	TotalCount      int                 `json:"total_count"`               // robot中声明的sitemap
	AccessibleCount int                 `json:"accessible_count"`          // 实际可访问的 sitemap 数量
	DiscoveredURLs  []string            `json:"discovered_urls,omitempty"` // 所有可读 sitemap 中的 URL
	Items           []SitemapItemResult `json:"items,omitempty"`           // 每个 sitemap 的抓取明细
	Error           string              `json:"error,omitempty"`           // 汇总抓取错误
}

type SitemapItemResult struct {
	URL            string   `json:"url"`                       // sitemap URL
	Exists         bool     `json:"exists"`                    // 当前 sitemap 是否可读
	StatusCode     int      `json:"status_code,omitempty"`     // HTTP 状态码
	DiscoveredURLs []string `json:"discovered_urls,omitempty"` // sitemap中解析出来真正共ai_crewler的知识URL
	Error          string   `json:"error,omitempty"`           // 当前 sitemap 抓取错误
}

type PageExtract struct {
	URL               string            `json:"url"`                           // 页面 URL
	FinalURL          string            `json:"final_url,omitempty"`           // 最终 URL
	Title             string            `json:"title,omitempty"`               // title
	MetaDescription   string            `json:"meta_description,omitempty"`    // meta description
	MetaKeywords      string            `json:"meta_keywords,omitempty"`       // meta keywords
	H1                []string          `json:"h1,omitempty"`                  // H1 标题
	H2                []string          `json:"h2,omitempty"`                  // H2 标题
	BodyText          string            `json:"-"`                             // 可见正文
	WordCount         int               `json:"word_count"`                    // 词数
	HTMLBytes         int               `json:"html_bytes"`                    // HTML 字节数
	TextBytes         int               `json:"text_bytes"`                    // 正文字节数
	ScriptCount       int               `json:"script_count"`                  // script 数量
	DivCount          int               `json:"div_count"`                     // div 数量
	SemanticTagCounts map[string]int    `json:"semantic_tag_counts,omitempty"` // 语义标签计数
	JSONLDBlocks      []string          `json:"-"`                             // JSON-LD 原文
	SchemaTypes       []string          `json:"schema_types,omitempty"`        // Schema 类型
	MicrodataTypes    []string          `json:"microdata_types,omitempty"`     // Microdata 类型
	RDFaTypes         []string          `json:"rdfa_types,omitempty"`          // RDFa 类型
	Links             []string          `json:"links,omitempty"`               // 页面链接
	OpenGraphTags     map[string]string `json:"open_graph_tags,omitempty"`     // OpenGraph 标签
}

type RenderingSnapshot struct {
	URL       string `json:"url"`        // 抓取 URL
	FinalURL  string `json:"final_url"`  // 浏览器最终 URL
	HTML      string `json:"-"`          // 浏览器 DOM HTML，不输出到 JSON
	HTMLBytes int    `json:"html_bytes"` // DOM HTML 字节数
	TextBytes int    `json:"text_bytes"` // DOM 正文字节数
	WordCount int    `json:"word_count"` // DOM 正文词数
	Error     string `json:"error,omitempty"`
}

type RenderingComparison struct {
	URL                string            `json:"url"`                            // 对比页面 URL
	JSEnabled          RenderingSnapshot `json:"js_enabled"`                     // 正常执行 JS 后的页面
	JSDisabled         RenderingSnapshot `json:"js_disabled"`                    // 禁用 JS 后的页面
	HTMLRetentionRatio float64           `json:"html_retention_ratio,omitempty"` // 禁用 JS 后保留的 HTML 比例
	TextRetentionRatio float64           `json:"text_retention_ratio,omitempty"` // 禁用 JS 后保留的正文比例
	Error              string            `json:"error,omitempty"`                // 对比抓取错误
}
