package evaluator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

type JSONCompleter interface {
	// CompleteJSON 调用 LLM，并要求返回 JSON 字符串。
	CompleteJSON(ctx context.Context, systemPrompt string, userPrompt string) (string, error)
}

type LLMVisibilityAuditInput struct {
	Domain         string                   // 官网域名
	CompanyName    string                   // 公司/品牌名
	Robots         model.RobotsResult       // robots 抓取结果
	Sitemap        model.SitemapResult      // sitemap 抓取结果
	DiscoveredURLs []string                 // 发现的 URL
	FetchedPages   []model.FetchedPage      // 抓取结果
	PageExtracts   []model.PageExtract      // 页面抽取结果
	Diagnostics    []model.DiagnosticResult // 所有规则诊断
	LLM            JSONCompleter            // LLM 调用接口
	LLMModel       string                   // 模型名
}

type llmAuditResponse struct {
	Status          string                       `json:"status"`
	Severity        string                       `json:"severity"`
	OverallScore    int                          `json:"overall_score"`
	LegacyScore     int                          `json:"score,omitempty"`
	Summary         string                       `json:"summary"`
	Diagnosis       string                       `json:"diagnosis"`
	DimensionScores map[string]llmDimensionScore `json:"dimension_scores"`
	Themes          []llmThemeAudit              `json:"themes"`
	KeyFindings     []llmAuditFinding            `json:"key_findings"`
	Recommendations []llmAuditRecommendation     `json:"recommendations"`
}

type llmDimensionScore struct {
	Score     int    `json:"score"`
	Weight    int    `json:"weight"`
	Level     string `json:"level"`
	Rationale string `json:"rationale,omitempty"`
}

type llmThemeAudit struct {
	Key             string                   `json:"key"`
	Title           string                   `json:"title"`
	Category        string                   `json:"category"`
	Status          string                   `json:"status"`
	Severity        string                   `json:"severity"`
	Score           int                      `json:"score"`
	Evidence        []string                 `json:"evidence"`
	Findings        []string                 `json:"findings"`
	Recommendations []llmAuditRecommendation `json:"recommendations"`
}

type llmAuditFinding struct {
	Title          string `json:"title"`
	Status         string `json:"status"`
	Evidence       string `json:"evidence"`
	Recommendation string `json:"recommendation"`
}

type llmAuditRecommendation struct {
	Priority    int    `json:"priority"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Impact      string `json:"impact"`
	Effort      string `json:"effort"`
}

type structuredResultsForLLM struct {
	Website       websiteToolResult       `json:"website"`
	Robots        robotsToolResult        `json:"robots_txt"`
	Sitemap       sitemapToolResult       `json:"sitemap_xml"`
	Discovery     discoveryToolResult     `json:"discovery"`
	FetchedPages  []fetchedPageToolResult `json:"fetched_pages"`
	PageExtracts  []pageExtractToolResult `json:"page_extracts"`
	ModuleSignals []moduleSignalResult    `json:"module_signals"`
}

type websiteToolResult struct {
	Domain      string `json:"domain"`
	CompanyName string `json:"company_name,omitempty"`
}

type robotsToolResult struct {
	URL                   string                            `json:"url,omitempty"`
	Exists                bool                              `json:"exists"`
	StatusCode            int                               `json:"status_code,omitempty"`
	RawContentSample      string                            `json:"raw_content_sample,omitempty"`
	AllowsGeneralCrawling bool                              `json:"allows_general_crawling"`
	Sitemaps              []string                          `json:"sitemaps,omitempty"`
	AIAgents              map[string]model.RobotAgentStatus `json:"ai_agents,omitempty"`
	Error                 string                            `json:"error,omitempty"`
}

type sitemapToolResult struct {
	URL                  string   `json:"url,omitempty"`
	Exists               bool     `json:"exists"`
	StatusCode           int      `json:"status_code,omitempty"`
	DiscoveredURLCount   int      `json:"discovered_url_count"`
	SampleDiscoveredURLs []string `json:"sample_discovered_urls,omitempty"`
	Error                string   `json:"error,omitempty"`
}

type discoveryToolResult struct {
	DiscoveredURLCount int      `json:"discovered_url_count"`
	SampleURLs         []string `json:"sample_urls,omitempty"`
}

type fetchedPageToolResult struct {
	URL           string            `json:"url"`
	FinalURL      string            `json:"final_url,omitempty"`
	StatusCode    int               `json:"status_code"`
	HeaderSignals map[string]string `json:"header_signals,omitempty"`
	Error         string            `json:"error,omitempty"`
}

type pageExtractToolResult struct {
	URL               string            `json:"url"`
	FinalURL          string            `json:"final_url,omitempty"`
	Title             string            `json:"title,omitempty"`
	MetaDescription   string            `json:"meta_description,omitempty"`
	MetaKeywords      string            `json:"meta_keywords,omitempty"`
	H1                []string          `json:"h1,omitempty"`
	H2                []string          `json:"h2,omitempty"`
	WordCount         int               `json:"word_count"`
	HTMLBytes         int               `json:"html_bytes"`
	TextBytes         int               `json:"text_bytes"`
	ScriptCount       int               `json:"script_count"`
	DivCount          int               `json:"div_count"`
	SemanticTagCounts map[string]int    `json:"semantic_tag_counts,omitempty"`
	SchemaTypes       []string          `json:"schema_types,omitempty"`
	JSONLDSamples     []string          `json:"json_ld_samples,omitempty"`
	LinksCount        int               `json:"links_count"`
	OpenGraphTags     map[string]string `json:"open_graph_tags,omitempty"`
	BodyTextSample    string            `json:"body_text_sample,omitempty"`
}

type moduleSignalResult struct {
	ID       string                   `json:"id"`
	Category model.DiagnosticCategory `json:"category"`
	Title    string                   `json:"title"`
	Data     map[string]any           `json:"data,omitempty"`
}

func AnalyzeVisibilityWithLLM(ctx context.Context, input LLMVisibilityAuditInput) (model.DiagnosticResult, error) {
	// 把全部结构化扫描结果注入 prompt，并解析 LLM 返回的严格 JSON。
	if input.LLM == nil {
		return model.DiagnosticResult{}, fmt.Errorf("LLM 客户端为空")
	}

	structuredResults := buildStructuredResultsForLLM(input)
	structuredResultsJSON, err := json.MarshalIndent(structuredResults, "", "  ")
	if err != nil {
		return model.DiagnosticResult{}, err
	}

	systemPrompt, userPrompt := buildVisibilityAuditPrompt(input, string(structuredResultsJSON))
	content, err := input.LLM.CompleteJSON(ctx, systemPrompt, userPrompt)
	if err != nil {
		return model.DiagnosticResult{}, err
	}

	var parsed llmAuditResponse
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return model.DiagnosticResult{}, fmt.Errorf("LLM 返回的 JSON 格式无效：%w；原始内容=%s", err, content)
	}
	normalizeLLMAuditResponse(&parsed)

	return llmAuditDiagnostic(input, parsed, string(structuredResultsJSON), content), nil
}

func DimensionScoresFromLLM(diagnostics []model.DiagnosticResult) (map[string]model.DimensionScore, bool) {
	// LLM 成功返回时，最终维度分数以 LLM 的 dimension_scores 为准。
	for _, diagnostic := range diagnostics {
		if diagnostic.ID != "llm_ai_visibility_audit" || diagnostic.Status == model.DiagnosticSkipped {
			continue
		}
		rawScores, ok := diagnostic.Data["dimension_scores"]
		if !ok {
			continue
		}
		scores := normalizeDimensionScores(rawScores)
		if len(scores) > 0 {
			return scores, true
		}
	}
	return nil, false
}

func buildVisibilityAuditPrompt(input LLMVisibilityAuditInput, structuredResultsJSON string) (string, string) {
	// 固定角色、证据约束和输出 JSON schema。
	systemPrompt := `你是一个评估网站被 AI 检索、理解和引用能力的助手。你的任务是只基于用户提供的 structured_results 做判断、打分和建议，不允许编造未在结构化结果中出现的事实，不允许假设你访问了外部网站或搜索引擎。

你必须严格输出一个 JSON object，不要输出 Markdown，不要输出解释性前后缀。JSON 必须符合用户消息里的 schema。`

	userPrompt := fmt.Sprintf(`请基于下面全部结构化扫描结果生成 AI 可见性综合审计 JSON 文档。

structured_results 字段说明：
- website.domain：被扫描网站域名。
- website.company_name：用户提供的公司/品牌名，可能为空；为空时不要假设品牌名。
- robots_txt.exists：robots.txt 是否可访问。
- robots_txt.raw_content_sample：robots.txt 原文样本，用于判断 User-agent、Allow、Disallow、Sitemap 等规则。
- robots_txt.allows_general_crawling：User-agent: * 是否允许通用爬虫抓取。
- robots_txt.ai_agents：主流 AI crawler 的解析状态；status 为 allowed/blocked/unknown 等，matched_rule 是命中的 robots 规则。
- sitemap_xml.exists：sitemap 是否可读。
- sitemap_xml.discovered_url_count：sitemap 中发现的 URL 数量。
- discovery.discovered_url_count：扫描器从 sitemap 和首页链接发现的 URL 数量。
- fetched_pages：实际 HTTP 抓取结果；status_code 表示页面可访问性，header_signals 只保留与 crawler/indexing 相关的响应头。
- page_extracts.title/meta_description/meta_keywords：页面 TDK 信号。
- page_extracts.h1/h2：标题层级信号。
- page_extracts.word_count/text_bytes/html_bytes/script_count/div_count：静态 HTML 中可见文本、脚本和结构复杂度，用于判断 CSR/SSR 风险。
- page_extracts.semantic_tag_counts：header/nav/main/article/section/footer 等语义标签计数。
- page_extracts.schema_types/json_ld_samples：页面 JSON-LD / Schema.org 类型和样本。
- page_extracts.body_text_sample：正文样本，只能作为证据样本，不能代表完整页面。
- module_signals：各检测模块提取的结构化指标，仅包含 id、category、title、data；不要把它当成最终判断文案。

硬性规则：
1. 只能使用 structured_results 中的事实和证据。
2. 不要引用模块层的文字反馈作为结论；module_signals 中只有结构化指标可用。
3. 如果某项结构化结果为 error、空数组、缺少 API 或数据不足，必须说明“不确定”或“无法确认”，不要自行补全。
4. themes[].evidence 和 key_findings[].evidence 必须引用 structured_results 中可见字段，例如 robots_txt.raw_content_sample、ai_agents、sitemap_xml.discovered_url_count、page_extracts.title、h1、schema_types、word_count、script_count、module_signals.data 等。
5. recommendations 必须是可执行的工程建议。
6. 每个主题都必须返回一个 themes 项，不能遗漏。
7. 所有 score 必须是 0 到 100 的整数。
8. status 只能是 "pass"、"warning"、"fail"。
9. severity 只能是 "low"、"medium"、"high"。
10. level 只能是 "good"、"medium"、"weak"、"pending"。
11. impact 和 effort 只能是 "low"、"medium"、"high"。
12. 所有自然语言字段必须使用中文。
13. 输出必须是严格 JSON object，不能包含 Markdown 代码块。

评分规则：
- 总分 overall_score 是三大维度加权结果，四舍五入为整数。
- crawlability_and_ai_protocols 权重 35，包含：
  - ai_crawler_protocol，主题标题：AI专属爬虫协议监测。
  - search_engine_indexing，主题标题：传统搜索引擎收录校验。
  - csr_ssr_detection，主题标题：客户端渲染(CSR)vs服务端渲染(SSR)检测。
- ai_readability_and_structure 权重 35，包含：
  - schema_org_structured_data，主题标题：Schema.org 结构化数据校验。
  - semantic_html_structure，主题标题：语义化HTML标签分析。
  - tdk_alignment，主题标题：TDK匹配度。
- content_quality_and_entity_relevance 权重 30，包含：
  - qa_format_density，主题标题：QA格式密度。
  - brand_product_cooccurrence，主题标题：品牌词与产品词的“共现率”。
  - content_hub_detection，主题标题：语料中心监测。
- 每个 dimension_scores 的 score 应综合该维度下主题分数。若某主题证据缺失，不要直接给高分；可给 pending 或中低分，并解释原因。
- level 规则：score >= 85 为 good，65-84 为 medium，1-64 为 weak；完全无法判断可为 pending。

输出 JSON schema：
{
  "status": "pass|warning|fail",
  "severity": "low|medium|high",
  "overall_score": 0,
  "summary": "一句话总结",
  "diagnosis": "综合诊断，说明哪些结构化结果支持该判断",
  "dimension_scores": {
    "crawlability_and_ai_protocols": {
      "score": 0,
      "weight": 35,
      "level": "good|medium|weak|pending",
      "rationale": "该维度打分依据"
    },
    "ai_readability_and_structure": {
      "score": 0,
      "weight": 35,
      "level": "good|medium|weak|pending",
      "rationale": "该维度打分依据"
    },
    "content_quality_and_entity_relevance": {
      "score": 0,
      "weight": 30,
      "level": "good|medium|weak|pending",
      "rationale": "该维度打分依据"
    }
  },
  "themes": [
    {
      "key": "ai_crawler_protocol",
      "title": "AI专属爬虫协议监测",
      "category": "crawlability_and_ai_protocols",
      "status": "pass|warning|fail",
      "severity": "low|medium|high",
      "score": 0,
      "evidence": ["必须引用 structured_results 中的证据"],
      "findings": ["该主题下的判断"],
      "recommendations": [
        {
          "priority": 1,
          "title": "建议标题",
          "description": "具体做法",
          "impact": "low|medium|high",
          "effort": "low|medium|high"
        }
      ]
    }
  ],
  "key_findings": [
    {
      "title": "跨主题关键发现",
      "status": "pass|warning|fail",
      "evidence": "必须引用 structured_results 中的证据",
      "recommendation": "对应建议"
    }
  ],
  "recommendations": [
    {
      "priority": 1,
      "title": "建议标题",
      "description": "具体做法",
      "impact": "low|medium|high",
      "effort": "low|medium|high"
    }
  ]
}

必须覆盖的 themes.key 与 themes.title：
- ai_crawler_protocol：AI专属爬虫协议监测
- search_engine_indexing：传统搜索引擎收录校验
- csr_ssr_detection：客户端渲染(CSR)vs服务端渲染(SSR)检测
- schema_org_structured_data：Schema.org 结构化数据校验
- semantic_html_structure：语义化HTML标签分析
- tdk_alignment：TDK匹配度
- qa_format_density：QA格式密度
- brand_product_cooccurrence：品牌词与产品词的“共现率”
- content_hub_detection：语料中心监测

structured_results:
%s`, structuredResultsJSON)

	return systemPrompt, userPrompt
}

func buildStructuredResultsForLLM(input LLMVisibilityAuditInput) structuredResultsForLLM {
	// 将 ScanContext 中的大对象裁剪成适合 prompt 的 structured_results。
	return structuredResultsForLLM{
		Website: websiteToolResult{
			Domain:      input.Domain,
			CompanyName: input.CompanyName,
		},
		Robots: robotsToolResult{
			URL:                   input.Robots.URL,
			Exists:                input.Robots.Exists,
			StatusCode:            input.Robots.StatusCode,
			RawContentSample:      truncateString(input.Robots.Content, 2000),
			AllowsGeneralCrawling: input.Robots.AllowsGeneralCrawling,
			Sitemaps:              input.Robots.Sitemaps,
			AIAgents:              input.Robots.AIAgents,
			Error:                 input.Robots.Error,
		},
		Sitemap: sitemapToolResult{
			URL:                  input.Sitemap.URL,
			Exists:               input.Sitemap.Exists,
			StatusCode:           input.Sitemap.StatusCode,
			DiscoveredURLCount:   len(input.Sitemap.DiscoveredURLs),
			SampleDiscoveredURLs: firstStrings(input.Sitemap.DiscoveredURLs, 20),
			Error:                input.Sitemap.Error,
		},
		Discovery: discoveryToolResult{
			DiscoveredURLCount: len(input.DiscoveredURLs),
			SampleURLs:         firstStrings(input.DiscoveredURLs, 20),
		},
		FetchedPages:  fetchedPagesForLLM(input.FetchedPages),
		PageExtracts:  pageExtractsForLLM(input.PageExtracts),
		ModuleSignals: moduleSignalsForLLM(input.Diagnostics),
	}
}

func fetchedPagesForLLM(pages []model.FetchedPage) []fetchedPageToolResult {
	results := make([]fetchedPageToolResult, 0, minInt(len(pages), 20))
	for _, page := range pages {
		results = append(results, fetchedPageToolResult{
			URL:           page.URL,
			FinalURL:      page.FinalURL,
			StatusCode:    page.StatusCode,
			HeaderSignals: crawlerHeaderSignals(page.Headers),
			Error:         page.Error,
		})
		if len(results) >= 20 {
			break
		}
	}
	return results
}

func pageExtractsForLLM(extracts []model.PageExtract) []pageExtractToolResult {
	results := make([]pageExtractToolResult, 0, minInt(len(extracts), 10))
	for _, extract := range extracts {
		results = append(results, pageExtractToolResult{
			URL:               extract.URL,
			FinalURL:          extract.FinalURL,
			Title:             extract.Title,
			MetaDescription:   extract.MetaDescription,
			MetaKeywords:      extract.MetaKeywords,
			H1:                firstStrings(extract.H1, 5),
			H2:                firstStrings(extract.H2, 8),
			WordCount:         extract.WordCount,
			HTMLBytes:         extract.HTMLBytes,
			TextBytes:         extract.TextBytes,
			ScriptCount:       extract.ScriptCount,
			DivCount:          extract.DivCount,
			SemanticTagCounts: extract.SemanticTagCounts,
			SchemaTypes:       extract.SchemaTypes,
			JSONLDSamples:     truncateStrings(extract.JSONLDBlocks, 3, 1000),
			LinksCount:        len(extract.Links),
			OpenGraphTags:     extract.OpenGraphTags,
			BodyTextSample:    truncateString(extract.BodyText, 700),
		})
		if len(results) >= 10 {
			break
		}
	}
	return results
}

func moduleSignalsForLLM(diagnostics []model.DiagnosticResult) []moduleSignalResult {
	results := make([]moduleSignalResult, 0, len(diagnostics))
	for _, diagnostic := range diagnostics {
		if diagnostic.ID == "llm_ai_visibility_audit" {
			continue
		}
		results = append(results, moduleSignalResult{
			ID:       diagnostic.ID,
			Category: diagnostic.Category,
			Title:    diagnostic.Title,
			Data:     diagnostic.Data,
		})
	}
	return results
}

func llmAuditDiagnostic(input LLMVisibilityAuditInput, parsed llmAuditResponse, structuredResultsJSON string, rawResponse string) model.DiagnosticResult {
	// 将 LLM JSON 输出转换成标准 DiagnosticResult。
	score := parsed.OverallScore
	var structuredResultsData any
	if err := json.Unmarshal([]byte(structuredResultsJSON), &structuredResultsData); err != nil {
		structuredResultsData = structuredResultsJSON
	}
	var rawResponseData any
	if err := json.Unmarshal([]byte(rawResponse), &rawResponseData); err != nil {
		rawResponseData = rawResponse
	}
	evidence := make([]model.Evidence, 0, len(parsed.KeyFindings))
	for _, finding := range parsed.KeyFindings {
		if strings.TrimSpace(finding.Evidence) == "" {
			continue
		}
		evidence = append(evidence, model.Evidence{Snippet: finding.Evidence})
		if len(evidence) >= 8 {
			break
		}
	}

	recommendation := ""
	if len(parsed.Recommendations) > 0 {
		recommendation = parsed.Recommendations[0].Description
	}

	return model.DiagnosticResult{
		ID:             "llm_ai_visibility_audit",
		Category:       model.CategoryLLMVisibilityAudit,
		Title:          "LLM 综合可见性审计",
		Status:         model.DiagnosticStatus(parsed.Status),
		Severity:       parsed.Severity,
		Score:          &score,
		Description:    parsed.Diagnosis,
		Evidence:       evidence,
		Recommendation: recommendation,
		Data: map[string]any{
			"enabled":            true,
			"model":              input.LLMModel,
			"overall_score":      parsed.OverallScore,
			"dimension_scores":   parsed.DimensionScores,
			"summary":            parsed.Summary,
			"themes":             parsed.Themes,
			"key_findings":       parsed.KeyFindings,
			"recommendations":    parsed.Recommendations,
			"structured_results": structuredResultsData,
			"raw_response":       rawResponseData,
		},
	}
}

func normalizeLLMAuditResponse(response *llmAuditResponse) {
	response.Status = normalizeStatus(response.Status)
	response.Severity = normalizeSeverity(response.Severity)
	if response.OverallScore == 0 && response.LegacyScore > 0 {
		response.OverallScore = response.LegacyScore
	}
	response.OverallScore = clampScore(response.OverallScore)
	response.DimensionScores = normalizeLLMDimensionScoreMap(response.DimensionScores)
	for idx := range response.Themes {
		response.Themes[idx].Status = normalizeStatus(response.Themes[idx].Status)
		response.Themes[idx].Severity = normalizeSeverity(response.Themes[idx].Severity)
		response.Themes[idx].Score = clampScore(response.Themes[idx].Score)
		for recIdx := range response.Themes[idx].Recommendations {
			if response.Themes[idx].Recommendations[recIdx].Priority <= 0 {
				response.Themes[idx].Recommendations[recIdx].Priority = recIdx + 1
			}
			response.Themes[idx].Recommendations[recIdx].Impact = normalizeImpact(response.Themes[idx].Recommendations[recIdx].Impact)
			response.Themes[idx].Recommendations[recIdx].Effort = normalizeImpact(response.Themes[idx].Recommendations[recIdx].Effort)
		}
	}
	if strings.TrimSpace(response.Summary) == "" {
		response.Summary = "LLM 已基于结构化扫描结果完成综合审计。"
	}
	if strings.TrimSpace(response.Diagnosis) == "" {
		response.Diagnosis = response.Summary
	}
	for idx := range response.KeyFindings {
		response.KeyFindings[idx].Status = normalizeStatus(response.KeyFindings[idx].Status)
	}
	for idx := range response.Recommendations {
		if response.Recommendations[idx].Priority <= 0 {
			response.Recommendations[idx].Priority = idx + 1
		}
		response.Recommendations[idx].Impact = normalizeImpact(response.Recommendations[idx].Impact)
		response.Recommendations[idx].Effort = normalizeImpact(response.Recommendations[idx].Effort)
	}
}

func normalizeDimensionScores(raw any) map[string]model.DimensionScore {
	bytes, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var parsed map[string]llmDimensionScore
	if err := json.Unmarshal(bytes, &parsed); err != nil {
		return nil
	}
	parsed = normalizeLLMDimensionScoreMap(parsed)
	scores := make(map[string]model.DimensionScore, len(parsed))
	for key, value := range parsed {
		scores[key] = model.DimensionScore{
			Score:  value.Score,
			Weight: value.Weight,
			Level:  value.Level,
		}
	}
	return scores
}

func normalizeLLMDimensionScoreMap(scores map[string]llmDimensionScore) map[string]llmDimensionScore {
	if scores == nil {
		scores = map[string]llmDimensionScore{}
	}
	defaults := map[string]int{
		string(model.CategoryCrawlabilityAndAIProtocols): 35,
		string(model.CategoryAIReadabilityAndStructure):  35,
		string(model.CategoryContentQualityAndEntity):    30,
	}
	for key, weight := range defaults {
		score := scores[key]
		score.Score = clampScore(score.Score)
		if score.Weight <= 0 {
			score.Weight = weight
		}
		score.Level = normalizeLevel(score.Level, score.Score)
		scores[key] = score
	}
	return scores
}

func normalizeLevel(level string, score int) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "good", "medium", "weak", "pending":
		return strings.ToLower(strings.TrimSpace(level))
	default:
		switch {
		case score >= 85:
			return "good"
		case score >= 65:
			return "medium"
		case score > 0:
			return "weak"
		default:
			return "pending"
		}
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

func normalizeStatus(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "pass", "warning", "fail":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return string(model.DiagnosticWarning)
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

func normalizeImpact(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "low", "medium", "high":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "medium"
	}
}

func crawlerHeaderSignals(headers map[string]string) map[string]string {
	signals := map[string]string{}
	for key, value := range headers {
		lowerKey := strings.ToLower(key)
		switch lowerKey {
		case "x-robots-tag", "content-type", "cache-control", "location":
			signals[key] = value
		default:
			if strings.Contains(lowerKey, "robots") || strings.Contains(lowerKey, "canonical") {
				signals[key] = value
			}
		}
	}
	if len(signals) == 0 {
		return nil
	}
	return signals
}

func firstStrings(values []string, limit int) []string {
	if len(values) <= limit {
		return values
	}
	return values[:limit]
}

func truncateStrings(values []string, limit int, maxLen int) []string {
	if len(values) == 0 || limit <= 0 {
		return nil
	}
	result := make([]string, 0, minInt(len(values), limit))
	for _, value := range values {
		result = append(result, truncateString(value, maxLen))
		if len(result) >= limit {
			break
		}
	}
	return result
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
