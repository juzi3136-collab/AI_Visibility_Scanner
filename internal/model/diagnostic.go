package model

type DiagnosticCategory string

const (
	CategoryCrawlabilityAndAIProtocols DiagnosticCategory = "crawlability_and_ai_protocols"
	CategoryAIReadabilityAndStructure  DiagnosticCategory = "ai_readability_and_structure"
	CategoryContentQualityAndEntity    DiagnosticCategory = "content_quality_and_entity_relevance"
	CategoryLLMVisibilityAudit         DiagnosticCategory = "llm_ai_visibility_audit"
)

type DiagnosticStatus string

const (
	DiagnosticPass    DiagnosticStatus = "pass"
	DiagnosticWarning DiagnosticStatus = "warning"
	DiagnosticFail    DiagnosticStatus = "fail"
	DiagnosticSkipped DiagnosticStatus = "skipped"
)

type DiagnosticResult struct {
	ID             string             `json:"id"`                       // 诊断项唯一 ID
	Category       DiagnosticCategory `json:"category"`                 // 诊断维度
	Title          string             `json:"title"`                    // 展示标题
	Status         DiagnosticStatus   `json:"status"`                   // pass/warning/fail/skipped
	Severity       string             `json:"severity"`                 // 风险级别
	Score          *int               `json:"score,omitempty"`          // 单项分数
	Description    string             `json:"description"`              // 诊断说明
	Evidence       []Evidence         `json:"evidence,omitempty"`       // 证据片段
	Recommendation string             `json:"recommendation,omitempty"` // 修复建议
	Data           map[string]any     `json:"data,omitempty"`           // 结构化原始数据
}

type Evidence struct {
	URL     string `json:"url,omitempty"` // 证据来源 URL
	Snippet string `json:"snippet"`       // 证据文本
}

type DimensionScore struct {
	Score  int    `json:"score"`  // 维度分数
	Weight int    `json:"weight"` // 维度权重
	Level  string `json:"level"`  // good/medium/weak
}

type Issue struct {
	ID              string   `json:"id"`                      // 问题 ID
	Severity        string   `json:"severity"`                // 严重程度
	Category        string   `json:"category"`                // 所属维度
	Title           string   `json:"title"`                   // 问题标题
	Description     string   `json:"description"`             // 问题描述
	AffectedURLs    []string `json:"affected_urls,omitempty"` // 影响页面
	Recommendation  string   `json:"recommendation"`          // 修复建议
	EstimatedImpact string   `json:"estimated_impact"`        // 预计影响
	Effort          string   `json:"effort"`                  // 修复成本
}

type Recommendation struct {
	Priority    int    `json:"priority"`    // 优先级
	Title       string `json:"title"`       // 建议标题
	Description string `json:"description"` // 建议描述
	Impact      string `json:"impact"`      // 影响程度
	Effort      string `json:"effort"`      // 执行成本
}
