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
	StepValidateURL           ScanStep = "validate_url"                                 // 校验并规范化 URL
	StepFetchRobots           ScanStep = "fetch_robots_txt"                             // 抓取 robots.txt
	StepFetchSitemap          ScanStep = "fetch_sitemap_xml"                            // 抓取 sitemap.xml
	StepDiscoverPages         ScanStep = "discover_pages"                               // 发现待扫描页面
	StepFetchPages            ScanStep = "fetch_pages"                                  // 抓取页面 HTML
	StepExtractPages          ScanStep = "extract_pages"                                // 抽取页面结构化信息
	StepAnalyzeReadability    ScanStep = "analyze_ai_readability_and_structure"         // 分析 AI 可读性
	StepAnalyzeContentQuality ScanStep = "analyze_content_quality_and_entity_relevance" // 分析内容质量
	StepOptionalLLMEvaluation ScanStep = "optional_llm_evaluation"                      // 调用 LLM 语义判断
	StepBuildReport           ScanStep = "build_report"                                 // 生成最终报告
	StepCompleted             ScanStep = "completed"                                    // 扫描完成
	StepFailed                ScanStep = "failed"                                       // 扫描失败
)

type ScanContext struct {
	ScanID           string        // 本次扫描 ID
	Input            ScanRequest   // 原始请求
	Status           ScanStatus    // 当前扫描状态
	CurrentStep      ScanStep      // 当前执行步骤
	StartedAt        time.Time     // 开始时间
	CompletedAt      time.Time     // 完成时间
	NormalizedURL    string        // 规范化后的官网 URL
	Domain           string        // 官网域名
	WebSearchEnabled bool          // 是否启用 Kimi web-search
	LLMEnabled       bool          // 是否启用 LLM
	Robots           RobotsResult  // robots.txt 抓取结果
	Sitemap          SitemapResult // sitemap 抓取结果
	Homepage         FetchedPage   // 首页抓取结果
	DiscoveredURLs   []string      // 发现的待扫描 URL
	FetchedPages     []FetchedPage // 已抓取页面
	PageExtracts     []PageExtract // 页面抽取结果
	Errors           []ScanError   // 执行错误
	Report           *Report       // 最终报告
}

type ScanError struct {
	Step    ScanStep `json:"step"`    // 出错步骤
	Message string   `json:"message"` // 错误信息
	Fatal   bool     `json:"fatal"`   // 是否中断扫描
}
