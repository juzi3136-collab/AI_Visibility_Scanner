package model

import "time"

type ScanRequest struct {
	WebsiteURL  string `json:"website_url"`            // 待扫描官网地址
	CompanyName string `json:"company_name,omitempty"` // 公司/品牌名
	MaxPages    int    `json:"max_pages,omitempty"`    // 最多扫描页面数
}

type ScanStatus string

const (
	ScanStatusRunning   ScanStatus = "running"
	ScanStatusCompleted ScanStatus = "completed"
	ScanStatusFailed    ScanStatus = "failed"
)

type ScanStep string

const (
	StepCreated               ScanStep = "created"
	StepValidateURL           ScanStep = "validate_url"
	StepFetchRobots           ScanStep = "fetch_robots_txt"
	StepFetchSitemap          ScanStep = "fetch_sitemap_xml"
	StepDiscoverPages         ScanStep = "discover_pages"
	StepFetchPages            ScanStep = "fetch_pages"
	StepExtractPages          ScanStep = "extract_pages"
	StepAnalyzeCrawlability   ScanStep = "analyze_crawlability_and_ai_protocols"
	StepAnalyzeReadability    ScanStep = "analyze_ai_readability_and_structure"
	StepAnalyzeContentQuality ScanStep = "analyze_content_quality_and_entity_relevance"
	StepOptionalLLMEvaluation ScanStep = "optional_llm_evaluation"
	StepScoring               ScanStep = "scoring"
	StepBuildReport           ScanStep = "build_report"
	StepCompleted             ScanStep = "completed"
	StepFailed                ScanStep = "failed"
)

type ScanContext struct {
	ScanID           string      // 本次扫描 ID
	Input            ScanRequest // 原始请求
	Status           ScanStatus  // 当前扫描状态
	CurrentStep      ScanStep    // 当前执行步骤
	StartedAt        time.Time   // 开始时间
	CompletedAt      time.Time   // 完成时间
	NormalizedURL    string      // 规范化后的官网 URL
	Domain           string      // 官网域名
	WebSearchEnabled bool        // 是否启用 Kimi web-search
	LLMEnabled       bool        // 是否启用 LLM

	Robots   RobotsResult  // robots.txt 抓取结果
	Sitemap  SitemapResult // sitemap 抓取结果
	Homepage FetchedPage   // 首页抓取结果

	DiscoveredURLs  []string                  // 发现的待扫描 URL
	FetchedPages    []FetchedPage             // 已抓取页面
	PageExtracts    []PageExtract             // 页面抽取结果
	Diagnostics     []DiagnosticResult        // 结构化诊断结果
	DimensionScores map[string]DimensionScore // 维度分数
	Issues          []Issue                   // 问题列表
	Recommendations []Recommendation          // 建议列表
	Errors          []ScanError               // 执行错误
	Report          *Report                   // 最终报告
}

type ScanError struct {
	Step    ScanStep `json:"step"`    // 出错步骤
	Message string   `json:"message"` // 错误信息
	Fatal   bool     `json:"fatal"`   // 是否中断扫描
}
