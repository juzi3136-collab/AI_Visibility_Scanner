package model

import "time"

type Report struct {
	ScanID              string                    `json:"scan_id"`               // 扫描 ID
	ReportSchemaVersion string                    `json:"report_schema_version"` // 报告结构版本
	WebsiteURL          string                    `json:"website_url"`           // 原始官网地址
	ScannedAt           time.Time                 `json:"scanned_at"`            // 报告生成时间
	Status              ScanStatus                `json:"status"`                // 扫描状态
	Summary             Summary                   `json:"summary"`               // 摘要
	Scores              map[string]DimensionScore `json:"scores"`                // 维度分数
	Diagnostics         []DiagnosticResult        `json:"diagnostics"`           // 诊断详情
	Issues              []Issue                   `json:"issues"`                // 问题列表
	Recommendations     []Recommendation          `json:"recommendations"`       // 建议列表
	PageAnalysis        []PageAnalysis            `json:"page_analysis"`         // 页面分析
	TechnicalChecks     TechnicalChecks           `json:"technical_checks"`      // 技术检查原始结果
	Metadata            Metadata                  `json:"metadata"`              // 扫描元信息
}

type Summary struct {
	OverallScore         int      `json:"overall_score"`           // 总分
	Grade                string   `json:"grade"`                   // 等级
	OneSentenceDiagnosis string   `json:"one_sentence_diagnosis"`  // 一句话诊断
	AIVisibilityLevel    string   `json:"ai_visibility_level"`     // AI 可见性水平
	TopStrengths         []string `json:"top_strengths,omitempty"` // 主要优势
	TopRisks             []string `json:"top_risks,omitempty"`     // 主要风险
}

type PageAnalysis struct {
	URL                 string         `json:"url"`
	FinalURL            string         `json:"final_url,omitempty"`
	PageType            string         `json:"page_type"`
	StatusCode          int            `json:"status_code"`
	Title               string         `json:"title,omitempty"`
	MetaDescription     string         `json:"meta_description,omitempty"`
	H1                  []string       `json:"h1,omitempty"`
	WordCount           int            `json:"word_count"`
	HTMLBytes           int            `json:"html_bytes"`
	TextBytes           int            `json:"text_bytes"`
	ScriptCount         int            `json:"script_count"`
	RenderMode          string         `json:"render_mode"`
	StructuredDataTypes []string       `json:"structured_data_types,omitempty"`
	SemanticTags        map[string]int `json:"semantic_tags,omitempty"`
}

type TechnicalChecks struct {
	RobotsTXT   RobotsResult   `json:"robots_txt"`   // robots 检查
	SitemapXML  SitemapResult  `json:"sitemap_xml"`  // sitemap 检查
	SearchIndex map[string]any `json:"search_index"` // Kimi web-search 收录检查
	Rendering   map[string]any `json:"rendering"`    // 渲染检查
}

type Metadata struct {
	PagesScanned     int      `json:"pages_scanned"`             // 实际分析页数
	MaxPages         int      `json:"max_pages"`                 // 页面数上限
	ScanDurationMS   int64    `json:"scan_duration_ms"`          // 扫描耗时
	WebSearchEnabled bool     `json:"web_search_enabled"`        // 是否启用 Kimi web-search
	LLMEnabled       bool     `json:"llm_enabled"`               // 是否启用 LLM
	CompletedSteps   []string `json:"completed_steps,omitempty"` // 已完成步骤
}
